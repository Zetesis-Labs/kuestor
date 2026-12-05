package servidor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

const prefix = "/archivo/"

var registryFiles = []string{"datos/fuentes.json", "asistencia/fuentes.json"}

// Handler sirve el panel y los archivos registrados; además calcula la cola de trabajo (GET /archivo/cola),
// desarrolla el calendario de obligaciones (GET /archivo/calendario), registra tratamientos (POST /archivo/tratar, que escribe asistencia/tratamientos.json), lanza una importación
// (POST /archivo/importar, que escribe lo mismo que `archivo importar`), guarda el certificado del LROE fuera del
// repositorio (/archivo/lroe/certificado) y consulta el LROE con la contraseña recibida para guardarlo en
// originales/lroe/servicio/ e importar (POST /archivo/lroe/sincronizar), y lista lo que las reglas recurrentes esperan y no está
// (GET /archivo/lroe/pendientes). Prepara expedientes de escritura (POST /archivo/lroe/preparar), los envía al entorno de pruebas o al LROE real con la contraseña recibida (POST /archivo/lroe/enviar), igual que «kuestor lroe preparar|enviar» desde la terminal, da cada expediente con sus hechos aplicados (GET /archivo/lroe/envio/<carpeta>) y lee y guarda los ajustes del 2.1 de un ejercicio (GET y POST /archivo/lroe/ajustes/<ejercicio>).
func Handler(root string) http.Handler {
	return handler(root, time.Now, defaultImport)
}

// Opciones parametriza el servidor para una instancia: sus secretos, reloj y conexión al LROE.
type Opciones struct {
	ConfirmarIntencionIVA func(context.Context) error
	IdentidadIVA          borradoriva.Persona
	ClienteIVA            func(string, string) (*http.Client, error)
	ComprobarVIES         func(context.Context, string, string) (vies.Resultado, error)
	Raiz                  string
	Identidad349          Identidad349
	DirCertificado        func() (string, error)
	ClaveHolded           string
	ConectarLROE          func(dir, password, url string) (lroeapi.Envio, error)
	ConsultaLROE          string
	Ahora                 func() time.Time
}

type Identidad349 struct {
	NIF    string
	Nombre string
}

// Nuevo sirve una raíz con el certificado y la clave indicados, sin tocar la configuración personal del usuario.
func Nuevo(o Opciones) http.Handler {
	now := o.Ahora
	if now == nil {
		now = time.Now
	}
	connect := o.ConectarLROE
	if connect == nil {
		connect = lroeapi.ConectarA
	}
	consulta := o.ConsultaLROE
	if consulta == "" {
		consulta = lroeapi.Consulta
	}
	run := func(root string) (string, error) {
		return importar.RunConOpciones(root, importar.Opciones{Holded: o.ClaveHolded != "", Hoy: now().Format(time.DateOnly), ClaveHolded: o.ClaveHolded})
	}
	lroe := lroeConfig{dir: o.DirCertificado, consulta: consulta, connect: func(dir, password string) (lroeapi.Envio, error) {
		return connect(dir, password, consulta)
	}, connectTo: connect, regenerar: regenerateData, run: func(root string) (string, error) {
		return importar.RunConOpciones(root, importar.Opciones{Hoy: now().Format(time.DateOnly), ClaveHolded: o.ClaveHolded})
	}}
	return handlerWithVIES(o.Raiz, now, run, lroe, o.Identidad349, o.ComprobarVIES, ivaConfig{confirmarIntencion: o.ConfirmarIntencionIVA, persona: o.IdentidadIVA, dir: o.DirCertificado, cliente: o.ClienteIVA})
}

func handler(root string, now func() time.Time, run Importador) http.Handler {
	return handlerWith(root, now, run, defaultLroe())
}

func handlerWith(root string, now func() time.Time, run Importador, lroe lroeConfig, identidades ...Identidad349) http.Handler {
	identidad := Identidad349{}
	if len(identidades) > 0 {
		identidad = identidades[0]
	}
	return handlerWithVIES(root, now, run, lroe, identidad, nil)
}

func handlerWithVIES(root string, now func() time.Time, run Importador, lroe lroeConfig, identidad Identidad349,
	consultar func(context.Context, string, string) (vies.Resultado, error), opcionesIVA ...ivaConfig) http.Handler {
	iva := ivaConfig{dir: lroe.dir}
	if len(opcionesIVA) > 0 {
		iva = opcionesIVA[0]
	}
	if consultar == nil {
		consultar = vies.Nuevo(nil, "").Consultar
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case prefix + "configuracion-fiscal":
			serveConfiguracionFiscal(w, r, root, identidad, now)
			return
		case prefix + "asistencia/perfil-fiscal.json":
			serveFuenteConfiguracion(w, r, root, true)
			return
		case prefix + "asistencia/obligaciones.json":
			serveFuenteConfiguracion(w, r, root, false)
			return
		case prefix + "iva/borrador", prefix + "iva/borrador/solicitar", prefix + "iva/borrador/recoger", prefix + "iva/borrador/original", prefix + "iva/borrador/resolver":
			serveBorradorIVA(w, r, root, iva, now)
			return
		case prefix + "modelos/349/vies":
			serveVIES349(w, r, root, identidad, consultar)
			return
		case prefix + "modelos/349":
			serveModelo349(w, r, root, identidad, now)
			return
		case prefix + "modelos/349/exportar":
			serveExportar349(w, r, root, identidad, now)
			return
		case prefix + "modelos/iva":
			servePreparacionIVA(w, r, root, identidad)
			return
		case prefix + "lroe/certificado":
			serveLroeCertificate(w, r, lroe, now)
			return
		case prefix + "lroe/pendientes":
			serveLroePending(w, r, root, now)
			return
		case prefix + "lroe/sincronizar":
			serveLroeSync(w, r, root, lroe, now)
			return
		case prefix + "lroe/preparar":
			serveLroePrepare(w, r, root, lroe, now)
			return
		case prefix + "lroe/recibidas":
			serveRecibidas(w, r, root, lroe, now, identidad)
			return
		case prefix + "lroe/enviar":
			serveLroeSend(w, r, root, lroe, now)
			return
		case prefix + "lroe/retirar":
			serveLroeWithdraw(w, r, root, lroe, now)
			return
		case prefix + "lroe/conciliar":
			serveLroeReconcile(w, r, root, lroe, now)
			return
		case prefix + "cola":
			serveQueue(w, r, root, now)
			return
		case prefix + "calendario":
			serveCalendar(w, r, root, now)
			return
		case prefix + "expedientes/detalle", prefix + "expedientes/preparar", prefix + "expedientes/documento", prefix + "expedientes/presentacion", prefix + "expedientes/pago", prefix + "expedientes/resolucion":
			serveDeclaracion(w, r, root, identidad, now)
			return
		case prefix + "expedientes":
			serveExpedientes(w, r, root, now)
			return
		case prefix + "expedientes/decidir":
			serveDecide(w, r, root, now)
			return
		case prefix + "expedientes/decidir-bloque":
			serveDecideBlock(w, r, root, now)
			return
		case prefix + "interpretaciones":
			serveInterpretaciones(w, r, root, now)
			return
		case prefix + "tratar":
			serveTreat(w, r, root, now)
			return
		case prefix + "tratar-bloque":
			serveTreatBlock(w, r, root, now)
			return
		case prefix + "importar":
			serveImport(w, r, root, run)
			return
		}
		if ejercicio, ok := strings.CutPrefix(r.URL.EscapedPath(), prefix+"lroe/gastos-sin-factura/"); ok {
			serveGastosSinFactura(w, r, root, ejercicio)
			return
		}
		if ejercicio, ok := strings.CutPrefix(r.URL.EscapedPath(), prefix+"lroe/bienes/"); ok {
			serveBienes(w, r, root, ejercicio)
			return
		}
		if ejercicio, ok := strings.CutPrefix(r.URL.EscapedPath(), prefix+"lroe/ajustes/"); ok {
			serveLroeAdjustments(w, r, root, ejercicio)
			return
		}
		if nombre, ok := strings.CutPrefix(r.URL.EscapedPath(), prefix+"lroe/envio/"); ok {
			serveLroeRecord(w, r, root, nombre)
			return
		}
		if strings.HasPrefix(r.URL.Path, prefix+lroeapi.CarpetaRecibidas+"/") {
			serveDocumentoRecibido(w, r, root)
			return
		}
		if encoded, ok := strings.CutPrefix(r.URL.EscapedPath(), prefix); ok {
			serveFile(w, r, root, encoded)
			return
		}
		servePanel(w, r, filepath.Join(root, "panel", "dist"))
	})
}

func serveFile(w http.ResponseWriter, r *http.Request, root, encoded string) {
	registries, err := readRegistries(root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	relative, ok := ResolveRequest(encoded, RegisteredPaths(registries))
	file, err := openRegular(filepath.Join(root, filepath.FromSlash(relative)))
	if !ok || err != nil {
		reply(w, http.StatusNotFound, "Ruta no registrada en las fuentes del archivo")
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", ContentType(relative))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, "", time.Time{}, file)
}

func servePanel(w http.ResponseWriter, r *http.Request, dist string) {
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		reply(w, http.StatusNotFound, "Panel sin compilar: cd panel && pnpm build")
		return
	}
	name := path.Clean("/" + r.URL.Path)
	if name == "/" {
		name = "/index.html"
	}
	file, err := openRegular(filepath.Join(dist, filepath.FromSlash(name)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, _ := file.Stat()
	http.ServeContent(w, r, name, info.ModTime(), file)
}

func readRegistries(root string) ([]Registry, error) {
	var registries []Registry
	for _, name := range registryFiles {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return nil, err
		}
		var registry Registry
		if err := json.Unmarshal(data, &registry); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		registries = append(registries, registry)
	}
	return registries, nil
}

func openRegular(name string) (*os.File, error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("%s no es un archivo", name)
	}
	return file, nil
}

func reply(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	io.WriteString(w, message)
}
