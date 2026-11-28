package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type almacenConFallo struct {
	instancia.Almacen
	fallar atomic.Bool
}

func (a *almacenConFallo) Guardar(ctx context.Context, clave string, datos io.Reader, longitud int64, tipo string) error {
	if a.fallar.CompareAndSwap(true, false) {
		return errors.New("almacén de pruebas temporalmente indisponible")
	}
	return a.Almacen.Guardar(ctx, clave, datos, longitud, tipo)
}

type escenarioWeb struct {
	base      *bd.BD
	instancia *instancia.Servicio
	acceso    *acceso.Servicio
	almacen   *almacenConFallo
	dsn       string
	obligado  uuid.UUID
	correo    string
	lector    string
	ajeno     string
	carpeta   string
	trabajo   string
	respuesta []byte
	llamadas  atomic.Int32
	cerrarBD  atomic.Bool
	espera    chan struct{}
}

func nuevoEscenarioWeb(t *testing.T) *escenarioWeb {
	t.Helper()
	dsn := os.Getenv("KUESTOR_TEST_BD_URL")
	endpoint := os.Getenv("KUESTOR_TEST_S3_ENDPOINT")
	if dsn == "" || endpoint == "" || os.Getenv("KUESTOR_TEST_S3_CLAVE") == "" || os.Getenv("KUESTOR_TEST_S3_SECRETO") == "" {
		t.Skip("requiere PostgreSQL y S3 de pruebas")
	}
	bdURL, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(bdURL.Path, "_test") {
		t.Fatal("KUESTOR_TEST_BD_URL no termina en _test")
	}
	if bdURL.Hostname() != "postgres" && bdURL.Hostname() != "localhost" && bdURL.Hostname() != "127.0.0.1" {
		t.Fatal("PostgreSQL de pruebas no es local")
	}
	s3URL, err := url.Parse(endpoint)
	if err != nil || s3URL.Scheme != "http" || (s3URL.Hostname() != "rustfs" && s3URL.Hostname() != "localhost" && s3URL.Hostname() != "127.0.0.1") {
		t.Fatal("S3 de pruebas no es RustFS local")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	esquema := "web_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{esquema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+pgx.Identifier{esquema}.Sanitize()+" CASCADE"); err != nil {
			t.Error(err)
		}
		if err := admin.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	q := bdURL.Query()
	q.Set("search_path", esquema)
	bdURL.RawQuery = q.Encode()
	base, err := bd.Abrir(ctx, bdURL.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Cerrar)
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	cubo := "kuestor-web-" + uuid.NewString()
	credenciales := credentials.NewStaticCredentialsProvider(os.Getenv("KUESTOR_TEST_S3_CLAVE"), os.Getenv("KUESTOR_TEST_S3_SECRETO"), "")
	clienteS3 := s3.New(s3.Options{Region: "us-east-1", Credentials: credenciales, UsePathStyle: true, BaseEndpoint: aws.String(endpoint), RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired, ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired})
	real, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: cubo, Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"), Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := real.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for {
			lista, err := clienteS3.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(cubo)})
			if err != nil {
				t.Error(err)
				return
			}
			if len(lista.Contents) == 0 {
				if _, err := clienteS3.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(cubo)}); err != nil {
					t.Error(err)
				}
				return
			}
			var objetosS3 []types.ObjectIdentifier
			for _, item := range lista.Contents {
				objetosS3 = append(objetosS3, types.ObjectIdentifier{Key: item.Key})
			}
			if _, err := clienteS3.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String(cubo), Delete: &types.Delete{Objects: objetosS3, Quiet: aws.Bool(true)}}); err != nil {
				t.Error(err)
				return
			}
		}
	})
	almacen := &almacenConFallo{Almacen: real}
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{9}, 32)}
	acc := &acceso.Servicio{BD: base}
	obligado, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "12345678Z", Nombre: "ANA", Apellido1: "PRUEBA", Apellido2: "GOMEZ"})
	if err != nil {
		t.Fatal(err)
	}
	s := &escenarioWeb{base: base, instancia: inst, acceso: acc, almacen: almacen, dsn: bdURL.String(), obligado: obligado.ID,
		correo: "titular-" + uuid.NewString()[:8] + "@ejemplo.test", lector: "lector-" + uuid.NewString()[:8] + "@ejemplo.test",
		ajeno: "ajeno-" + uuid.NewString()[:8] + "@ejemplo.test", trabajo: t.TempDir()}
	for _, usuario := range []struct{ correo, rol string }{{s.correo, "titular"}, {s.lector, "lectura"}} {
		cuenta, err := acc.CrearUsuario(ctx, usuario.correo, usuario.rol, "clave-de-prueba")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: cuenta.ID, ObligadoID: obligado.ID, Rol: usuario.rol}); err != nil {
			t.Fatal(err)
		}
	}
	otro, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "T" + uuid.NewString()[:8], Nombre: "Otro"})
	if err != nil {
		t.Fatal(err)
	}
	usuarioAjeno, err := acc.CrearUsuario(ctx, s.ajeno, "Ajeno", "clave-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuarioAjeno.ID, ObligadoID: otro.ID, Rol: "titular"}); err != nil {
		t.Fatal(err)
	}
	origen := t.TempDir()
	ficheros := map[string]string{
		"datos/indice.json":                              `{"version":1,"fuentes":"datos/fuentes.json"}`,
		"datos/fuentes.json":                             `{"version":1,"fuentes":{}}`,
		"originales/bizkaia/escenario.txt":               "Prueba pública de persistencia.\n",
		"inventarios/facturas-lote-usuario.csv":          "ruta,sha256\n",
		"inventarios/descargas-verificadas.json":         "[]",
		"inventarios/smb-clasificacion.json":             `{"inventario":"inventarios/smb.csv","reglas":[]}`,
		"inventarios/smb.csv":                            "ruta\n",
		"asistencia/fuentes.json":                        `{"version":1,"fuentes":{}}`,
		"asistencia/perfil-fiscal.json":                  `{"version":1}`,
		"asistencia/estado-fiscal.json":                  `{"version":1}`,
		"asistencia/recurrentes.json":                    `{"version":1,"reglas":[]}`,
		"asistencia/tratamientos.json":                   `{"version":1,"tratamientos":[]}`,
		"asistencia/obligaciones.json":                   `{"version":1,"obligaciones":[]}`,
		"extracciones/bizkaia/declaraciones-resumen.csv": "ruta,ejercicio,modelo,periodo\n",
	}
	for ruta, contenido := range ficheros {
		destino := filepath.Join(origen, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(destino), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destino, []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ahora := time.Date(2026, 10, 22, 18, 0, 0, 0, time.UTC)
	titular := lroe.Obligado{NIF: "12345678Z", Nombre: "ANA", Apellido1: "PRUEBA", Apellido2: "GOMEZ"}
	gasto := lroe.GastoSinFactura{FechaOperacion: "2026-01-28", Epigrafe: "276300", Concepto: "631", Linea: 1, Importe: "371.51"}
	expediente, err := lroeapi.Preparar(origen, ahora, "cuota-http", titular, "2026", lroe.Alta, []lroe.GastoSinFactura{gasto}, map[string]string{gasto.ID(): "Cuota de prueba"})
	if err != nil {
		t.Fatal(err)
	}
	s.carpeta = expediente.Carpeta()
	fuente := fmt.Sprintf(`{"version":1,"fuentes":{"peticion":{"ruta":%q}}}`, s.carpeta+"/peticion.xml")
	if err := os.WriteFile(filepath.Join(origen, "datos", "fuentes.json"), []byte(fuente), 0600); err != nil {
		t.Fatal(err)
	}
	s.respuesta, err = os.ReadFile("../../nucleo/lroe/testdata/respuesta-alta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(origen, expediente, ahora.Add(time.Second), func(string, []byte) (lroeapi.Respuesta, error) {
		return lroeapi.Respuesta{Tipo: "Correcto", XML: s.respuesta}, nil
	}, true); err != nil {
		t.Fatal(err)
	}
	if expediente.Pruebas == nil || len(expediente.Pruebas.Registros) != 1 ||
		expediente.Pruebas.Registros[0].Estado != "Correcto" || expediente.Pruebas.Registros[0].ID != gasto.ID() {
		t.Fatalf("ensayo local no coincide con %s: %+v", gasto.ID(), expediente.Pruebas)
	}
	if _, err := inst.Sincronizar(ctx, obligado.ID, origen); err != nil {
		t.Fatal(err)
	}
	if err := inst.GuardarSecreto(ctx, obligado.ID, instancia.SecretoCertificado, []byte("certificado-sintetico")); err != nil {
		t.Fatal(err)
	}
	holder, err := json.Marshal(lroeapi.Titular{Obligado: titular, Sujeto: "Prueba", Caduca: "2027-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	if err := inst.GuardarSecreto(ctx, obligado.ID, instancia.SecretoTitular, holder); err != nil {
		t.Fatal(err)
	}
	return s
}

func (s *escenarioWeb) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	app := &Servidor{Acceso: s.acceso, Instancia: s.instancia, Trabajo: s.trabajo, Registro: log.New(io.Discard, "", 0),
		Regenerar: func(string) (int, error) { return 0, nil },
		Ahora:     func() time.Time { return time.Date(2026, 10, 22, 18, 0, 3, 0, time.UTC) },
		ConectarLROE: func(_, password, destino string) (lroeapi.Envio, error) {
			if password != "clave-local" {
				return nil, errors.New("clave local inválida")
			}
			if destino == lroeapi.Consulta {
				return func(string, []byte) (lroeapi.Respuesta, error) {
					return lroeapi.Respuesta{}, errors.New("consulta no disponible en este caso de recuperación")
				}, nil
			}
			if destino != lroeapi.Presentacion {
				return nil, errors.New("destino inesperado")
			}
			return func(string, []byte) (lroeapi.Respuesta, error) {
				s.llamadas.Add(1)
				if s.espera != nil {
					<-s.espera
				}
				if s.cerrarBD.CompareAndSwap(true, false) {
					s.base.Cerrar()
				}
				return lroeapi.Respuesta{Tipo: "Correcto", XML: s.respuesta}, nil
			}, nil
		}}
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func clienteWeb(t *testing.T, ts *httptest.Server, correo string) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	cliente := &http.Client{Jar: jar, Timeout: 20 * time.Second}
	respuesta := peticionWeb(t, cliente, ts, http.MethodPost, "/acceso/entrar", fmt.Sprintf(`{"correo":%q,"contrasena":"clave-de-prueba"}`, correo))
	if respuesta != http.StatusOK {
		t.Fatalf("entrar %s: %d", correo, respuesta)
	}
	return cliente
}

func peticionWeb(t *testing.T, cliente *http.Client, ts *httptest.Server, metodo, ruta, cuerpo string) int {
	t.Helper()
	estado, err := solicitarWeb(cliente, ts, metodo, ruta, cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	return estado
}

func solicitarWeb(cliente *http.Client, ts *httptest.Server, metodo, ruta, cuerpo string) (int, error) {
	peticion, err := http.NewRequest(metodo, ts.URL+ruta, strings.NewReader(cuerpo))
	if err != nil {
		return 0, err
	}
	peticion.Header.Set("X-Archivo-Panel", "1")
	peticion.Header.Set("Content-Type", "application/json")
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return 0, err
	}
	defer respuesta.Body.Close()
	_, _ = io.Copy(io.Discard, respuesta.Body)
	return respuesta.StatusCode, nil
}

func (s *escenarioWeb) envio() string {
	return fmt.Sprintf(`{"carpeta":%q,"pruebas":false,"contrasena":"clave-local"}`, s.carpeta)
}

func TestEnvioRealNoSeRepiteTrasFalloDeS3YReinicio(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	primero := s.servidor(t)
	cliente := clienteWeb(t, primero, s.correo)
	s.almacen.fallar.Store(true)
	if estado := peticionWeb(t, cliente, primero, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusInternalServerError {
		t.Fatalf("fallo de S3 tras el envío: %d", estado)
	}
	if llamadas := s.llamadas.Load(); llamadas != 1 {
		t.Fatalf("presentaciones tras el error: %d", llamadas)
	}
	primero.Close()
	segundo := s.servidor(t)
	if estado := peticionWeb(t, cliente, segundo, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(s.carpeta), ""); estado != http.StatusOK {
		t.Fatalf("recuperar expediente del árbol tras reiniciar: %d", estado)
	}
	if estado := peticionWeb(t, cliente, segundo, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusConflict {
		t.Fatalf("reenvío real tras recuperar: %d", estado)
	}
	if llamadas := s.llamadas.Load(); llamadas != 1 {
		t.Fatalf("el servicio recibió %d envíos", llamadas)
	}
	ruta := s.carpeta + "/real-inicio.json"
	if _, err := s.base.Consultas.FicheroPorRuta(context.Background(), consultas.FicheroPorRutaParams{ObligadoID: s.obligado, Ruta: ruta}); err != nil {
		t.Fatalf("el inicio real no quedó en PostgreSQL/S3: %v", err)
	}
	ficheros, err := s.base.Consultas.FicherosDeObligado(context.Background(), s.obligado)
	if err != nil {
		t.Fatal(err)
	}
	var respuestas int
	for _, fichero := range ficheros {
		if strings.HasPrefix(fichero.Ruta, s.carpeta+"/") && strings.HasSuffix(fichero.Ruta, "-real-respuesta.xml") {
			respuestas++
			lector, err := s.almacen.Abrir(context.Background(), fichero.ClaveObjeto)
			if err != nil {
				t.Fatal(err)
			}
			datos, err := io.ReadAll(lector)
			lector.Close()
			if err != nil || !bytes.Equal(datos, s.respuesta) {
				t.Fatal("el acuse exacto no quedó en S3")
			}
		}
	}
	if respuestas != 1 {
		t.Fatalf("acuses reales registrados: %d", respuestas)
	}
	s.trabajo = t.TempDir()
	tercero := s.servidor(t)
	if estado := peticionWeb(t, cliente, tercero, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(s.carpeta), ""); estado != http.StatusOK {
		t.Fatalf("expediente desde PostgreSQL/S3 con caché vacía: %d", estado)
	}
}

func TestEnvioRealNoSeRepiteTrasFalloDeBDYReinicio(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	primero := s.servidor(t)
	cliente := clienteWeb(t, primero, s.correo)
	s.cerrarBD.Store(true)
	if estado := peticionWeb(t, cliente, primero, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusInternalServerError {
		t.Fatalf("fallo de PostgreSQL tras el envío: %d", estado)
	}
	if s.llamadas.Load() != 1 {
		t.Fatalf("envíos tras fallo de BD: %d", s.llamadas.Load())
	}
	primero.Close()
	nuevaBD, err := bd.Abrir(context.Background(), s.dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nuevaBD.Cerrar)
	s.base, s.instancia.BD, s.acceso.BD = nuevaBD, nuevaBD, nuevaBD
	segundo := s.servidor(t)
	if estado := peticionWeb(t, cliente, segundo, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(s.carpeta), ""); estado != http.StatusOK {
		t.Fatalf("recuperación tras BD caída: %d", estado)
	}
	if estado := peticionWeb(t, cliente, segundo, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusConflict {
		t.Fatalf("reenvío tras BD caída: %d", estado)
	}
	if s.llamadas.Load() != 1 {
		t.Fatalf("servicio recibió %d envíos tras BD caída", s.llamadas.Load())
	}
	s.trabajo = t.TempDir()
	tercero := s.servidor(t)
	if estado := peticionWeb(t, cliente, tercero, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(s.carpeta), ""); estado != http.StatusOK {
		t.Fatalf("expediente desde BD/S3 tras recuperación: %d", estado)
	}
}

func TestDosPeticionesConcurrentesSoloPresentanUnaVez(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	s.espera = make(chan struct{})
	ts := s.servidor(t)
	cliente := clienteWeb(t, ts, s.correo)
	var wg sync.WaitGroup
	type resultado struct {
		estado int
		err    error
	}
	resultados := make(chan resultado, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			estado, err := solicitarWeb(cliente, ts, http.MethodPost, "/archivo/lroe/enviar", s.envio())
			resultados <- resultado{estado: estado, err: err}
		}()
	}
	limite := time.Now().Add(5 * time.Second)
	for s.llamadas.Load() == 0 && time.Now().Before(limite) {
		time.Sleep(time.Millisecond)
	}
	close(s.espera)
	wg.Wait()
	if s.llamadas.Load() == 0 {
		t.Fatal("la primera petición nunca llegó al conector")
	}
	close(resultados)
	var conflictos int
	for item := range resultados {
		if item.err != nil {
			t.Error(item.err)
		} else if item.estado == http.StatusConflict {
			conflictos++
		} else if item.estado != http.StatusBadGateway && item.estado != http.StatusOK {
			t.Errorf("primer envío: %d", item.estado)
		}
	}
	if conflictos != 1 || s.llamadas.Load() != 1 {
		t.Fatalf("dos peticiones: %d conflictos, %d presentaciones", conflictos, s.llamadas.Load())
	}
}

func TestLectorNoPuedeEnviarNiLeerOtroObligado(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	ts := s.servidor(t)
	lector := clienteWeb(t, ts, s.lector)
	if estado := peticionWeb(t, lector, ts, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(s.carpeta), ""); estado != http.StatusOK {
		t.Fatalf("lector lee su expediente: %d", estado)
	}
	if estado := peticionWeb(t, lector, ts, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusForbidden {
		t.Fatalf("lector presenta: %d", estado)
	}
	if s.llamadas.Load() != 0 {
		t.Fatal("la denegación al lector llegó al conector")
	}
	ajeno := clienteWeb(t, ts, s.ajeno)
	if estado := peticionWeb(t, ajeno, ts, http.MethodGet, "/archivo/lroe/envio/"+filepath.Base(s.carpeta), ""); estado != http.StatusNotFound {
		t.Fatalf("otro obligado ve el expediente: %d", estado)
	}
	if estado := peticionWeb(t, ajeno, ts, http.MethodPost, "/archivo/lroe/enviar", s.envio()); estado != http.StatusNotFound {
		t.Fatalf("otro obligado presenta el expediente: %d", estado)
	}
}

func TestOriginalNoSeSustituyePorHTTPNiTrasReinicio(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	primero := s.servidor(t)
	cliente := clienteWeb(t, primero, s.correo)
	ruta := "/archivo/" + s.carpeta + "/peticion.xml"
	leer := func(ts *httptest.Server) []byte {
		t.Helper()
		respuesta, err := cliente.Get(ts.URL + ruta)
		if err != nil {
			t.Fatal(err)
		}
		defer respuesta.Body.Close()
		datos, err := io.ReadAll(respuesta.Body)
		if err != nil || respuesta.StatusCode != http.StatusOK {
			t.Fatalf("leer original: %d %v %s", respuesta.StatusCode, err, datos)
		}
		return datos
	}
	original := leer(primero)
	var cuerpo bytes.Buffer
	tipo := multipartWriter(&cuerpo, s.carpeta+"/peticion.xml", "peticion.xml", "<cambiado/>")
	peticion, err := http.NewRequest(http.MethodPost, primero.URL+"/ficheros/subir", &cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	peticion.Header.Set("X-Archivo-Panel", "1")
	peticion.Header.Set("Content-Type", tipo)
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, respuesta.Body)
	respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusBadRequest {
		t.Fatalf("sustituir original: %d", respuesta.StatusCode)
	}
	primero.Close()
	s.trabajo = t.TempDir()
	segundo := s.servidor(t)
	if despues := leer(segundo); !bytes.Equal(despues, original) {
		t.Fatal("el original cambió tras reiniciar desde PostgreSQL/S3")
	}
}
