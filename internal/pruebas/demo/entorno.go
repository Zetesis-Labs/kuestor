// Package demo monta una instancia efímera de Kuestor conectada a una Hacienda simulada: el producto real, con su base
// y su almacén, que no habla nunca con el LROE, VIES ni Holded, y que se deja como la de alguien que lleva dos años
// usándola para poder recorrer todas las pantallas y capturar las respuestas del servidor.
package demo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/web"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/hacienda"
)

// Credenciales públicas de la demostración: solo existe en loopback y con datos inventados.
const (
	CorreoTitular  = "ane@demo.test"
	CorreoLectura  = "lectura@demo.test"
	Contrasena     = "demostracion"
	contrasenaCert = "certificado-demostracion"
)

const esperaDeCierre = 5 * time.Minute

// Obligada es la persona inventada de la demostración.
var Obligada = lroe.Obligado{NIF: "00000000T", Nombre: "Ane", Apellido1: "Etxebarria", Apellido2: "Ejemplo"}

// Entorno es una instancia de demostración viva: su esquema de base, su cubo y su árbol de trabajo duran hasta Cerrar.
type Entorno struct {
	app        *web.Servidor
	mu         sync.Mutex
	panel      string
	hoy        time.Time
	reloj      *reloj
	admin      *pgx.Conn
	base       *bd.BD
	s3         *s3.Client
	acceso     *acceso.Servicio
	instancia  *instancia.Servicio
	simulador  *hacienda.Simulador
	bizkaia    *bizkaia
	raiz       string
	esquema    string
	cubo       string
	obligadoID uuid.UUID
	handler    http.Handler
	entorno    map[string]*string
}

// Hoy es el día, a las 10:00 de Madrid, en que vive la instancia: KUESTOR_DEMO_HOY o el 25/11/2026.
func Hoy() (time.Time, error) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return time.Time{}, err
	}
	texto := os.Getenv("KUESTOR_DEMO_HOY")
	if texto == "" {
		texto = "2026-11-25"
	}
	dia, err := time.ParseInLocation(time.DateOnly, texto, madrid)
	if err != nil {
		return time.Time{}, fmt.Errorf("KUESTOR_DEMO_HOY debe ser AAAA-MM-DD: %w", err)
	}
	return dia.Add(10 * time.Hour), nil
}

func configuracion() (dsn string, bdURL *url.URL, endpoint *url.URL, err error) {
	dsn = os.Getenv("KUESTOR_TEST_BD_URL")
	bdURL, err = url.Parse(dsn)
	if err != nil || (bdURL.Scheme != "postgres" && bdURL.Scheme != "postgresql") || !strings.HasSuffix(bdURL.Path, "_test") {
		return "", nil, nil, errors.New("KUESTOR_TEST_BD_URL debe apuntar a una base terminada en _test")
	}
	if h := bdURL.Hostname(); h != "postgres" && h != "localhost" && h != "127.0.0.1" {
		return "", nil, nil, errors.New("KUESTOR_TEST_BD_URL debe apuntar a PostgreSQL local de pruebas")
	}
	endpoint, err = url.Parse(os.Getenv("KUESTOR_TEST_S3_ENDPOINT"))
	if err != nil || endpoint.Scheme != "http" || (endpoint.Hostname() != "rustfs" && endpoint.Hostname() != "localhost" && endpoint.Hostname() != "127.0.0.1") {
		return "", nil, nil, errors.New("KUESTOR_TEST_S3_ENDPOINT debe apuntar a RustFS local de pruebas")
	}
	for _, nombre := range []string{"KUESTOR_TEST_S3_CLAVE", "KUESTOR_TEST_S3_SECRETO"} {
		if os.Getenv(nombre) == "" {
			return "", nil, nil, fmt.Errorf("falta %s", nombre)
		}
	}
	return dsn, bdURL, endpoint, nil
}

// Configurado dice si el entorno tiene lo necesario para construir una instancia.
func Configurado() bool {
	_, _, _, err := configuracion()
	return err == nil
}

// Nuevo crea el esquema y el cubo, deja el producto conectado a la Hacienda simulada y ejecuta el guion que lo
// convierte en la instancia de alguien que lleva dos años usándola. panel es la carpeta del panel compilado.
func Nuevo(panel string) (_ *Entorno, fallo error) {
	dsn, bdURL, endpoint, err := configuracion()
	if err != nil {
		return nil, err
	}
	hoy, err := Hoy()
	if err != nil {
		return nil, err
	}
	e := &Entorno{panel: panel, hoy: hoy, reloj: &reloj{actual: hoy.Add(-time.Second)}, esquema: "demo_" + strings.ReplaceAll(uuid.NewString(), "-", ""), cubo: "kuestor-demo-" + uuid.NewString()}
	e.aislar()
	defer func() {
		if fallo != nil {
			fallo = errors.Join(fallo, e.Cerrar())
		}
	}()
	ctx := context.Background()
	if e.admin, err = pgx.Connect(ctx, dsn); err != nil {
		return nil, err
	}
	if _, err = e.admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{e.esquema}.Sanitize()); err != nil {
		return nil, err
	}
	q := bdURL.Query()
	q.Set("search_path", e.esquema)
	bdURL.RawQuery = q.Encode()
	if e.base, err = bd.Abrir(ctx, bdURL.String()); err != nil {
		return nil, err
	}
	if err = e.base.Migrar(ctx); err != nil {
		return nil, err
	}
	if e.raiz, err = os.MkdirTemp("", "kuestor-demo-"); err != nil {
		return nil, err
	}
	clave, secreto := os.Getenv("KUESTOR_TEST_S3_CLAVE"), os.Getenv("KUESTOR_TEST_S3_SECRETO")
	e.s3 = s3.New(s3.Options{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider(clave, secreto, ""), UsePathStyle: true, BaseEndpoint: aws.String(endpoint.String()),
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired, ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired})
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint.String(), Cubo: e.cubo, Clave: clave, Secreto: secreto, EstiloRuta: true})
	if err != nil {
		return nil, err
	}
	if err = almacen.AsegurarCubo(ctx); err != nil {
		return nil, err
	}
	e.instancia = &instancia.Servicio{BD: e.base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{5}, 32)}
	e.acceso = &acceso.Servicio{BD: e.base, OAuth: &acceso.OAuth{Emisor: direccionPorDefecto, Clave: acceso.ClaveDeClientes(bytes.Repeat([]byte{5}, 32))}}
	e.simulador = hacienda.Nuevo(contrasenaCert, e.reloj.Ahora)
	e.bizkaia = nuevoBizkaia(e.reloj.hoy, contrasenaCert)
	if err = e.altaDeUsuarios(ctx); err != nil {
		return nil, err
	}
	trabajo := filepath.Join(e.raiz, "trabajo")
	app := &web.Servidor{Acceso: e.acceso, Instancia: e.instancia, Trabajo: trabajo, Panel: e.panel, ConectarLROE: e.simulador.Conectar, ConsultaLROE: lroeapi.Consulta,
		Ahora: e.reloj.Ahora, Registro: log.New(io.Discard, "", 0),
		ClienteIVA: e.bizkaia.cliente, ComprobarVIES: e.comprobarVIES}
	app.URLPublica = direccionPorDefecto
	e.app = app
	e.handler = app.Handler()
	if err = e.guion(); err != nil {
		return nil, fmt.Errorf("guion de la demostración: %w", err)
	}
	return e, nil
}

func (e *Entorno) aislar() {
	e.entorno = map[string]*string{}
	for _, nombre := range []string{"HOME", "HOLDED_API_KEY"} {
		if valor, ok := os.LookupEnv(nombre); ok {
			copia := valor
			e.entorno[nombre] = &copia
		} else {
			e.entorno[nombre] = nil
		}
	}
	os.Unsetenv("HOLDED_API_KEY")
	if casa, err := os.MkdirTemp("", "kuestor-demo-casa-"); err == nil {
		os.Setenv("HOME", casa)
		e.entorno["casa"] = &casa
	}
}

func (e *Entorno) restaurarEntorno() {
	for nombre, valor := range e.entorno {
		switch {
		case nombre == "casa":
			os.RemoveAll(*valor)
		case valor == nil:
			os.Unsetenv(nombre)
		default:
			os.Setenv(nombre, *valor)
		}
	}
	e.entorno = nil
}

func idFijo(nombre string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("kuestor-demo/"+nombre))
}

func (e *Entorno) altaDeUsuarios(ctx context.Context) error {
	obligado, err := e.base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: idFijo("obligado"), Territorio: "bizkaia", Nif: Obligada.NIF,
		Nombre: Obligada.Nombre, Apellido1: Obligada.Apellido1, Apellido2: Obligada.Apellido2})
	if err != nil {
		return err
	}
	if _, err = e.instancia.CompletarMinimo(ctx, obligado.ID); err != nil {
		return err
	}
	e.obligadoID = obligado.ID
	hash, err := acceso.HashContrasena(Contrasena)
	if err != nil {
		return err
	}
	for _, u := range []struct{ correo, nombre, rol string }{{CorreoTitular, "Ane", "titular"}, {CorreoLectura, "Lectura", "lectura"}} {
		usuario, err := e.base.Consultas.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: idFijo("usuario/" + u.rol), Correo: u.correo, Nombre: u.nombre, HashContrasena: pgtype.Text{String: hash, Valid: true}})
		if err != nil {
			return err
		}
		if _, err = e.base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: u.rol}); err != nil {
			return err
		}
	}
	return nil
}

// Handler es el servidor del producto sin más añadidos.
func (e *Entorno) Handler() http.Handler { return e.handler }

const direccionPorDefecto = "http://127.0.0.1:5189"

// Publicar fija la dirección en la que se sirve la demostración, para las direcciones de un solo uso del MCP y su
// entrada OAuth. Se llama antes de servir.
func (e *Entorno) Publicar(direccion string) {
	e.app.URLPublica = direccion
	e.acceso.OAuth.Emisor = direccion
}

// TokenDeAgente abre una sesión de agente para un usuario de la demostración, como si la hubiera autorizado en el panel,
// y devuelve su token para el MCP.
func (e *Entorno) TokenDeAgente(correo string) (string, error) {
	estado, _, err := e.acceso.Entrar(context.Background(), correo, Contrasena)
	if err != nil {
		return "", err
	}
	return e.acceso.AbrirAgenteLocal(context.Background(), estado.Usuario.ID)
}

// Hoy es el día en que vive la instancia.
func (e *Entorno) Hoy() time.Time { return e.hoy }

// Cerrar retira el esquema, el cubo y los ficheros creados por este entorno y devuelve el entorno del proceso a como estaba.
func (e *Entorno) Cerrar() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), esperaDeCierre)
	defer cancel()
	var errs []error
	if e.base != nil {
		e.base.Cerrar()
		e.base = nil
	}
	if e.admin != nil {
		_, err := e.admin.Exec(ctx, "DROP SCHEMA IF EXISTS "+pgx.Identifier{e.esquema}.Sanitize()+" CASCADE")
		errs = append(errs, err, e.admin.Close(ctx))
		e.admin = nil
	}
	if e.s3 != nil {
		for {
			lista, err := e.s3.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(e.cubo)})
			if err != nil {
				errs = append(errs, err)
				break
			}
			if len(lista.Contents) == 0 {
				_, err = e.s3.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(e.cubo)})
				errs = append(errs, err)
				break
			}
			var claves []types.ObjectIdentifier
			for _, objeto := range lista.Contents {
				claves = append(claves, types.ObjectIdentifier{Key: objeto.Key})
			}
			salida, err := e.s3.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String(e.cubo), Delete: &types.Delete{Objects: claves, Quiet: aws.Bool(true)}})
			if err != nil {
				errs = append(errs, err)
				break
			}
			if len(salida.Errors) > 0 {
				errs = append(errs, fmt.Errorf("no se retiraron %d objetos de la demostración", len(salida.Errors)))
				break
			}
		}
		e.s3 = nil
	}
	if e.raiz != "" {
		errs = append(errs, os.RemoveAll(e.raiz))
		e.raiz = ""
	}
	e.restaurarEntorno()
	return errors.Join(errs...)
}
