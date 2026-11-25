// Package sandbox monta una instancia efímera conectada solo al LROE oficial de pruebas.
package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Zetesis-Labs/kuestor/internal/arbol"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/web"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const correo = "titular@ejemplo.test"
const contrasenaPanel = "prueba-vertical-segura"
const lector = "lector@ejemplo.test"

// Entorno conserva una instancia de prueba y permite reconstruir solo su caché web.
type Entorno struct {
	mu               sync.RWMutex
	panel            string
	admin            *pgx.Conn
	base             *bd.BD
	s3               *s3.Client
	instancia        *instancia.Servicio
	acceso           *acceso.Servicio
	raiz             string
	evidencia        string
	esquema          string
	cubo             string
	ejercicio        string
	facturaEjercicio string
	obligadoID       uuid.UUID
	numero           string
	serie            string
	semilla          string
	cuotaFecha       string
	cuotaClave       string
	handler          http.Handler
}

// Numero identifica la factura única sembrada en el sandbox de esta ejecución.
func (e *Entorno) Numero() string { return e.numero }

// Nuevo exige configuración explícita de pruebas, siembra una factura única y crea el panel aislado.
func Nuevo(panel string) (_ *Entorno, fallo error) {
	if os.Getenv("KUESTOR_TEST_LROE_REMOTO") != "1" {
		return nil, errors.New("el sandbox oficial requiere KUESTOR_TEST_LROE_REMOTO=1")
	}
	if os.Getenv("KUESTOR_TEST_LROE_ARTEFACTOS") == "" {
		return nil, errors.New("falta KUESTOR_TEST_LROE_ARTEFACTOS")
	}
	dsn := os.Getenv("KUESTOR_TEST_BD_URL")
	bdURL, err := url.Parse(dsn)
	if err != nil || (bdURL.Scheme != "postgres" && bdURL.Scheme != "postgresql") || !strings.HasSuffix(bdURL.Path, "_test") {
		return nil, errors.New("KUESTOR_TEST_BD_URL debe apuntar a una base terminada en _test")
	}
	if bdURL.Hostname() != "postgres" && bdURL.Hostname() != "localhost" && bdURL.Hostname() != "127.0.0.1" {
		return nil, errors.New("KUESTOR_TEST_BD_URL debe apuntar a PostgreSQL local de pruebas")
	}
	endpoint, err := url.Parse(os.Getenv("KUESTOR_TEST_S3_ENDPOINT"))
	if err != nil || endpoint.Scheme != "http" || (endpoint.Hostname() != "rustfs" && endpoint.Hostname() != "localhost" && endpoint.Hostname() != "127.0.0.1") {
		return nil, errors.New("KUESTOR_TEST_S3_ENDPOINT debe apuntar a RustFS local de pruebas")
	}
	for _, nombre := range []string{"KUESTOR_TEST_S3_CLAVE", "KUESTOR_TEST_S3_SECRETO", "KUESTOR_TEST_LROE_CERTIFICADO", "KUESTOR_TEST_LROE_CONTRASENA_FICHERO", "KUESTOR_TEST_LROE_NIF"} {
		if os.Getenv(nombre) == "" {
			return nil, fmt.Errorf("falta %s", nombre)
		}
	}
	clave, err := os.ReadFile(os.Getenv("KUESTOR_TEST_LROE_CONTRASENA_FICHERO"))
	if err != nil {
		return nil, fmt.Errorf("leer contraseña del certificado: %w", err)
	}
	password := strings.TrimRight(string(clave), "\r\n")
	if password == "" {
		return nil, errors.New("contraseña del certificado vacía")
	}
	p12, err := os.ReadFile(os.Getenv("KUESTOR_TEST_LROE_CERTIFICADO"))
	if err != nil {
		return nil, fmt.Errorf("leer certificado: %w", err)
	}
	e := &Entorno{panel: panel, esquema: "sandbox_" + strings.ReplaceAll(uuid.NewString(), "-", ""), cubo: "kuestor-sandbox-" + uuid.NewString()}
	if err = os.MkdirAll(os.Getenv("KUESTOR_TEST_LROE_ARTEFACTOS"), 0700); err != nil {
		return nil, err
	}
	e.evidencia, err = os.MkdirTemp(os.Getenv("KUESTOR_TEST_LROE_ARTEFACTOS"), "navegador-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if fallo != nil {
			fallo = errors.Join(fallo, e.Cerrar())
		}
	}()
	ctx := context.Background()
	e.admin, err = pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if _, err = e.admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{e.esquema}.Sanitize()); err != nil {
		return nil, err
	}
	q := bdURL.Query()
	q.Set("search_path", e.esquema)
	bdURL.RawQuery = q.Encode()
	e.base, err = bd.Abrir(ctx, bdURL.String())
	if err != nil {
		return nil, err
	}
	if err = e.base.Migrar(ctx); err != nil {
		return nil, err
	}
	e.raiz, err = os.MkdirTemp("", "kuestor-sandbox-")
	if err != nil {
		return nil, err
	}
	e.s3 = s3.New(s3.Options{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider(os.Getenv("KUESTOR_TEST_S3_CLAVE"), os.Getenv("KUESTOR_TEST_S3_SECRETO"), ""), UsePathStyle: true, BaseEndpoint: aws.String(endpoint.String()), RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired, ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired})
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint.String(), Cubo: e.cubo, Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"), Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		return nil, err
	}
	if err = almacen.AsegurarCubo(ctx); err != nil {
		return nil, err
	}
	e.instancia = &instancia.Servicio{BD: e.base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{7}, 32)}
	e.acceso = &acceso.Servicio{BD: e.base}
	dir := filepath.Join(e.raiz, "certificado")
	holder, err := lroeapi.Guardar(dir, p12, password, time.Now())
	if err != nil {
		return nil, err
	}
	if holder.Obligado.NIF != os.Getenv("KUESTOR_TEST_LROE_NIF") {
		return nil, errors.New("el NIF del certificado no coincide con KUESTOR_TEST_LROE_NIF; el panel prepara a nombre del titular del certificado")
	}
	obligado, err := e.base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: holder.Obligado.NIF, Nombre: holder.Obligado.Nombre, Apellido1: holder.Obligado.Apellido1, Apellido2: holder.Obligado.Apellido2})
	if err != nil {
		return nil, err
	}
	e.obligadoID = obligado.ID
	usuario, err := e.acceso.CrearUsuario(ctx, correo, "Prueba vertical", contrasenaPanel)
	if err != nil {
		return nil, err
	}
	if _, err = e.base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
		return nil, err
	}
	lectura, err := e.acceso.CrearUsuario(ctx, lector, "Lector de prueba", contrasenaPanel)
	if err != nil {
		return nil, err
	}
	if _, err = e.base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: lectura.ID, ObligadoID: obligado.ID, Rol: "lectura"}); err != nil {
		return nil, err
	}
	ficha, err := json.Marshal(holder)
	if err != nil {
		return nil, err
	}
	for clase, datos := range map[string][]byte{instancia.SecretoCertificado: p12, instancia.SecretoTitular: ficha} {
		if err = e.instancia.GuardarSecreto(ctx, obligado.ID, clase, datos); err != nil {
			return nil, err
		}
	}
	origen := filepath.Join(e.raiz, "semilla")
	if err = e.sembrar(origen, dir, password, holder.Obligado, obligado.ID); err != nil {
		return nil, err
	}
	if err = e.reiniciar(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Entorno) conectar(dir, password, destino string) (lroeapi.Envio, error) {
	switch destino {
	case lroeapi.PresentacionPruebas:
		return lroeapi.ConectarA(dir, password, lroeapi.PresentacionPruebas)
	case lroeapi.ConsultaPruebas:
		return lroeapi.ConectarA(dir, password, lroeapi.ConsultaPruebas)
	default:
		return nil, errors.New("destino fiscal prohibido: esta instancia solo usa el sandbox de pruebas")
	}
}

func (e *Entorno) reiniciar() error {
	trabajo, err := os.MkdirTemp(e.raiz, "trabajo-")
	if err != nil {
		return err
	}
	app := &web.Servidor{Acceso: e.acceso, Instancia: e.instancia, Trabajo: trabajo, Panel: e.panel, ConectarLROE: e.conectar, ConsultaLROE: lroeapi.ConsultaPruebas, Registro: log.New(io.Discard, "", 0)}
	e.handler = app.Handler()
	return nil
}

// Reiniciar cambia el árbol de caché y conserva PostgreSQL, S3 y el libro del sandbox.
func (e *Entorno) Reiniciar() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.reiniciar()
}

// Handler expone el panel y dos controles locales sin aceptar una fase de envío real.
func (e *Entorno) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__sandbox/reiniciar" && r.Method == http.MethodPost {
			if err := e.Reiniciar(); err != nil {
				http.Error(w, "no se pudo reiniciar la caché", 500)
			} else {
				w.WriteHeader(204)
			}
			return
		}
		e.mu.RLock()
		defer e.mu.RUnlock()
		if r.URL.Path == "/__sandbox/contexto" && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"correo": correo, "contrasena": contrasenaPanel, "lector": lector, "ejercicio": e.ejercicio, "factura_ejercicio": e.facturaEjercicio, "numero": e.numero, "serie": e.serie, "semilla": e.semilla, "cuota_fecha": e.cuotaFecha, "cuota_clave": e.cuotaClave})
			return
		}
		if r.URL.Path == "/archivo/lroe/enviar" && r.Method == http.MethodPost {
			cuerpo, err := io.ReadAll(io.LimitReader(r.Body, 16<<10))
			if err != nil {
				http.Error(w, "petición inválida", 400)
				return
			}
			var pedido struct {
				Pruebas bool `json:"pruebas"`
			}
			if json.Unmarshal(cuerpo, &pedido) != nil || !pedido.Pruebas {
				http.Error(w, "esta instancia solo permite ensayos en el sandbox", 403)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(cuerpo))
		}
		e.handler.ServeHTTP(w, r)
	})
}

// Cerrar retira únicamente el esquema, cubo y ficheros locales creados por este entorno.
func (e *Entorno) Cerrar() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.conservarEvidencia(); err != nil {
		return fmt.Errorf("evidencia no exportada; se conserva %s: %w", e.raiz, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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
			var keys []types.ObjectIdentifier
			for _, objeto := range lista.Contents {
				keys = append(keys, types.ObjectIdentifier{Key: objeto.Key})
			}
			salida, err := e.s3.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String(e.cubo), Delete: &types.Delete{Objects: keys, Quiet: aws.Bool(true)}})
			if err != nil {
				errs = append(errs, err)
				break
			}
			if len(salida.Errors) > 0 {
				errs = append(errs, fmt.Errorf("no se retiraron %d objetos de pruebas", len(salida.Errors)))
				break
			}
		}
		e.s3 = nil
	}
	if e.raiz != "" {
		errs = append(errs, os.RemoveAll(e.raiz))
		e.raiz = ""
	}
	return errors.Join(errs...)
}

func (e *Entorno) conservarEvidencia() error {
	if e.raiz == "" {
		return nil
	}
	entradas, err := os.ReadDir(e.raiz)
	if err != nil {
		return err
	}
	for _, entrada := range entradas {
		var relativa string
		switch {
		case entrada.Name() == "semilla":
			relativa = entrada.Name()
		case strings.HasPrefix(entrada.Name(), "trabajo-") && e.obligadoID != uuid.Nil:
			relativa = filepath.Join(entrada.Name(), e.obligadoID.String())
		default:
			continue
		}
		for _, sub := range []string{"originales", "asistencia"} {
			origen := filepath.Join(e.raiz, relativa, sub)
			if _, err := os.Stat(origen); errors.Is(err, os.ErrNotExist) {
				continue
			} else if err != nil {
				return err
			}
			destino := filepath.Join(e.evidencia, relativa, sub)
			if err := copiarEvidencia(origen, destino); err != nil {
				return err
			}
		}
	}
	return nil
}

func copiarEvidencia(origen, destino string) error {
	return filepath.WalkDir(origen, func(ruta string, entrada os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relativa, err := filepath.Rel(origen, ruta)
		if err != nil {
			return err
		}
		salida := filepath.Join(destino, relativa)
		if entrada.IsDir() {
			return os.MkdirAll(salida, 0700)
		}
		if !entrada.Type().IsRegular() {
			return fmt.Errorf("evidencia no regular: %s", ruta)
		}
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		return os.WriteFile(salida, datos, 0600)
	})
}

func (e *Entorno) sembrar(raiz, dir, password string, obligado lroe.Obligado, id uuid.UUID) error {
	ctx := context.Background()
	ahora := time.Now()
	e.ejercicio = ahora.Format("2006")
	e.facturaEjercicio = ahora.AddDate(-1, 0, 0).Format("2006")
	e.serie = "KUESTOR-PRUEBA"
	consultar, err := e.conectar(dir, password, lroeapi.ConsultaPruebas)
	if err != nil {
		return err
	}
	e.cuotaFecha, err = escogerFechaCuota(consultar, obligado, ahora, e.evidencia)
	if err != nil {
		return err
	}
	cuota := lroe.GastoSinFactura{FechaOperacion: e.cuotaFecha, Epigrafe: "164500", Concepto: "64201", Linea: 1, Importe: "371.51"}
	e.cuotaClave = cuota.ID()
	mesCuota := e.cuotaFecha[:7]
	reglas := recurrentes.Archivo{Version: 1, Reglas: []recurrentes.Regla{{ID: "cuota-sandbox", Descripcion: "Cuota mensual en el sandbox", Subcapitulo: "2.2", Epigrafe: cuota.Epigrafe, Concepto: cuota.Concepto, Importe: cuota.Importe, Periodicidad: "mensual", Dia: e.cuotaFecha[8:], Desde: mesCuota, Hasta: mesCuota}}}
	reglasJSON, err := json.Marshal(reglas)
	if err != nil {
		return err
	}
	ficheros := map[string]string{
		"originales/bizkaia/escenario.txt":               "Instancia aislada del contrato con el sandbox oficial.\n",
		"inventarios/facturas-lote-usuario.csv":          "ruta,sha256\n",
		"inventarios/descargas-verificadas.json":         "[]",
		"inventarios/smb-clasificacion.json":             `{"inventario":"inventarios/smb.csv","reglas":[]}`,
		"inventarios/smb.csv":                            "ruta\n",
		"asistencia/recurrentes.json":                    string(reglasJSON),
		"extracciones/bizkaia/declaraciones-resumen.csv": "ruta,ejercicio,modelo,periodo\n",
	}
	for ruta, contenido := range ficheros {
		p := filepath.Join(raiz, ruta)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(contenido), 0600); err != nil {
			return err
		}
	}
	if _, err := arbol.Inicializar(raiz); err != nil {
		return err
	}
	e.numero = "OFICINA-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
	factura := lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: e.serie, Numero: e.numero, FechaExpedicion: e.facturaEjercicio + "-01-15", FechaRecepcion: e.facturaEjercicio + "-04-15", FechaOperacion: e.facturaEjercicio + "-04-15", TipoFactura: "F1", Descripcion: "Material de oficina, caso KA-01716 adaptado", Clave: "01", ImporteTotal: "1210.00", Lineas: []map[string]string{{"Epigrafe": "164500", "BienAfectoIRPFYOIVA": "N", "Concepto": "602", "InversionSujetoPasivo": "N", "BaseImponible": "1000.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "210.00", "CuotaIVADeducible": "210.00", "ImporteGastoIRPF": "1000.00"}}}
	identidad, err := json.MarshalIndent(map[string]string{"nif": obligado.NIF, "ejercicio": e.facturaEjercicio, "serie": e.serie, "numero": e.numero, "fecha": factura.FechaExpedicion, "adaptacion_factura": "fecha de expedición 15 de enero y recepción/operación 15 de abril del año anterior; corrección de fechas al primer trimestre", "clave": strings.Join([]string{"2.1", factura.EmisorNIF, factura.Serie, factura.Numero, factura.FechaExpedicion}, "|"), "cuota_clave": e.cuotaClave, "cuota_fecha": e.cuotaFecha, "adaptacion_cuota": "primer día libre entre 1 y 28 del mes previo", "limpieza": "sin anulación automática; registros conservados en el sandbox"}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(e.evidencia, "identificadores.json"), identidad, 0600); err != nil {
		return err
	}
	if err := comprobarClaveVacante(consultar, obligado, factura, e.facturaEjercicio, e.evidencia); err != nil {
		return err
	}
	expediente, err := lroeapi.PrepararAltaGastos(raiz, ahora, "oficina-"+strings.ToLower(uuid.NewString()[:8]), obligado, lroeapi.AltasGastos{Ejercicio: e.facturaEjercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		return err
	}
	e.semilla = expediente.Nombre
	presentar, err := e.conectar(dir, password, lroeapi.PresentacionPruebas)
	if err != nil {
		return err
	}
	if err := lroeapi.Enviar(raiz, expediente, time.Now(), presentar, true); err != nil {
		return fmt.Errorf("alta de factura en sandbox incierta; número %s: %w", e.numero, err)
	}
	if expediente.Pruebas == nil || expediente.Pruebas.Tipo != "Correcto" || len(expediente.Pruebas.Registros) != 1 || expediente.Pruebas.Registros[0].Estado != "Correcto" {
		return fmt.Errorf("alta de factura no aceptada en sandbox; número %s", e.numero)
	}
	ejercicios := []string{e.ejercicio, e.facturaEjercicio}
	if _, _, err = lroeapi.SincronizarEn(raiz, time.Now(), lroeapi.Titular{Obligado: obligado}, ejercicios, consultar, lroeapi.ConsultaPruebas); err != nil {
		return err
	}
	if _, err = importar.RunConOpciones(raiz, importar.Opciones{Hoy: time.Now().Format(time.DateOnly)}); err != nil {
		return err
	}
	_, err = e.instancia.Sincronizar(ctx, id, raiz)
	return err
}

func escogerFechaCuota(consultar lroeapi.Envio, obligado lroe.Obligado, ahora time.Time, evidencia string) (string, error) {
	mes := time.Date(ahora.Year(), ahora.Month(), 1, 0, 0, 0, 0, ahora.Location()).AddDate(0, -1, 0)
	ejercicio := mes.Format("2006")
	ocupadas := map[string]bool{}
	for pagina := 1; pagina <= 100; pagina++ {
		respuesta, err := consultar(lroe.Cabecera(obligado, lroe.GastosSinFactura, ejercicio), lroe.Peticion(obligado, lroe.GastosSinFactura, ejercicio, pagina))
		if len(respuesta.XML) != 0 {
			ruta := filepath.Join(evidencia, fmt.Sprintf("antes-cuota-22-p%d.xml", pagina))
			if guardado := os.WriteFile(ruta, respuesta.XML, 0600); guardado != nil {
				return "", guardado
			}
		}
		if err != nil {
			return "", err
		}
		if respuesta.Tipo != "Correcto" {
			return "", fmt.Errorf("consulta previa 2.2 rechazada: %s %s", respuesta.Tipo, respuesta.Codigo)
		}
		info, filas, err := lroe.Leer(lroe.GastosSinFactura, respuesta.XML)
		if err != nil {
			return "", err
		}
		for _, fila := range filas {
			gasto, err := lroe.GastoSinFacturaDeFila(fila)
			if err != nil {
				return "", err
			}
			ocupadas[gasto.ID()] = true
		}
		if !info.Mas {
			for dia := 1; dia <= 28; dia++ {
				fecha := mes.AddDate(0, 0, dia-1).Format(time.DateOnly)
				candidato := lroe.GastoSinFactura{FechaOperacion: fecha, Epigrafe: "164500", Concepto: "64201", Linea: 1, Importe: "371.51"}
				if !ocupadas[candidato.ID()] {
					return fecha, nil
				}
			}
			return "", errors.New("sin fecha libre para una cuota 2.2 en el mes anterior")
		}
	}
	return "", errors.New("consulta previa 2.2 supera cien páginas")
}

func comprobarClaveVacante(consultar lroeapi.Envio, obligado lroe.Obligado, factura lroe.FacturaRecibida, ejercicio, evidencia string) error {
	var paginas [][]byte
	for pagina := 1; pagina <= 100; pagina++ {
		respuesta, err := consultar(lroe.Cabecera(obligado, lroe.Gastos, ejercicio), lroe.Peticion(obligado, lroe.Gastos, ejercicio, pagina))
		if len(respuesta.XML) != 0 {
			ruta := filepath.Join(evidencia, fmt.Sprintf("antes-alta-21-p%d.xml", pagina))
			if guardado := os.WriteFile(ruta, respuesta.XML, 0600); guardado != nil {
				return guardado
			}
		}
		if err != nil {
			return err
		}
		if respuesta.Tipo != "Correcto" {
			return fmt.Errorf("consulta previa 2.1 rechazada: %s %s", respuesta.Tipo, respuesta.Codigo)
		}
		info, _, err := lroe.Leer(lroe.Gastos, respuesta.XML)
		if err != nil {
			return err
		}
		paginas = append(paginas, respuesta.XML)
		if !info.Mas {
			gastos, err := lroe.LeerGastosRecibidos(paginas...)
			if err != nil {
				return err
			}
			clave := strings.Join([]string{"2.1", factura.EmisorNIF, factura.Serie, factura.Numero, factura.FechaExpedicion}, "|")
			for _, gasto := range gastos {
				if gasto.Clave == clave {
					return fmt.Errorf("la factura %s ya existe en el sandbox; no se enviará un alta", clave)
				}
			}
			return nil
		}
	}
	return errors.New("consulta previa 2.1 supera cien páginas")
}
