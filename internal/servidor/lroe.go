package servidor

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
)

// lroeConfig es lo que necesitan las rutas del LROE; los tests sustituyen la conexión y la importación.
type lroeConfig struct {
	dir       func() (string, error)
	connect   func(dir, password string) (lroeapi.Envio, error)
	connectTo func(dir, password, url string) (lroeapi.Envio, error)
	consulta  string
	run       Importador
	regenerar func(root string) error
}

func defaultLroe() lroeConfig {
	return lroeConfig{dir: lroeapi.Directorio, connect: lroeapi.Conectar, connectTo: lroeapi.ConectarA, consulta: lroeapi.Consulta, regenerar: regenerateData, run: func(root string) (string, error) {
		return importar.RunConOpciones(root, importar.Opciones{Hoy: time.Now().Format(time.DateOnly)})
	}}
}

func (c lroeConfig) destinoConsulta() string {
	if c.consulta == "" {
		return lroeapi.Consulta
	}
	return c.consulta
}

// fromPanel exige la cabecera que solo pone el panel: un formulario de otra web no puede añadirla sin permiso CORS,
// así que no puede subir un certificado ni lanzar una consulta con la contraseña.
func fromPanel(r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host != r.Host {
			return false
		}
	}
	return r.Header.Get("X-Archivo-Panel") == "1"
}

type certificateState struct {
	Certificado *lroeapi.Titular `json:"certificado"`
}

func serveLroeCertificate(w http.ResponseWriter, r *http.Request, config lroeConfig, now func() time.Time) {
	dir, err := config.dir()
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	switch r.Method {
	case http.MethodGet:
		holder, err := lroeapi.Leer(dir)
		if err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, certificateState{holder})
	case http.MethodPost:
		if !fromPanel(r) {
			reply(w, http.StatusForbidden, "Solo el panel puede subir el certificado")
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			reply(w, http.StatusBadRequest, "Formulario inválido: "+err.Error())
			return
		}
		file, _, err := r.FormFile("archivo")
		if err != nil {
			reply(w, http.StatusBadRequest, "Falta el archivo .p12")
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, 1<<20))
		if err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
		holder, err := lroeapi.Guardar(dir, data, r.FormValue("contrasena"), now())
		if err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, certificateState{&holder})
	default:
		reply(w, http.StatusMethodNotAllowed, "El certificado se consulta con GET y se sube con POST")
	}
}

// serveLroeSync consulta el LROE con la contraseña recibida, de los ejercicios en uso y, si llega «desde», de los que
// van de ese al actual; guarda lo consultado como original e importa.
func serveLroeSync(w http.ResponseWriter, r *http.Request, root string, config lroeConfig, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Sincronizar requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede sincronizar el LROE")
		return
	}
	var request struct {
		Contrasena string `json:"contrasena"`
		Desde      int    `json:"desde"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	if _, err := lroeapi.ConEjerciciosDesde(nil, request.Desde, now().Year()); err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	dir, err := config.dir()
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	holder, err := lroeapi.Leer(dir)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if holder == nil {
		reply(w, http.StatusConflict, "Sube antes el certificado")
		return
	}
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación en marcha")
		return
	}
	defer importing.Unlock()
	send, err := config.connect(dir, request.Contrasena)
	if err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	years, err := lroeapi.Ejercicios(root, now())
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if years, err = lroeapi.ConEjerciciosDesde(years, request.Desde, now().Year()); err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	message, written, err := lroeapi.SincronizarEn(root, now(), *holder, years, send, config.destinoConsulta())
	if err != nil {
		reply(w, http.StatusBadGateway, err.Error())
		return
	}
	lines := []string{message}
	if written {
		summary, err := config.run(root)
		if err != nil {
			reply(w, http.StatusInternalServerError, message+"\n"+err.Error())
			return
		}
		lines = append(lines, strings.Split(strings.TrimSpace(summary), "\n")...)
	}
	writeJSON(w, http.StatusOK, importResult{Resumen: lines})
}

// serveLroePending lista las anotaciones que las reglas recurrentes esperan en el LROE y faltan, están anuladas o
// difieren a fecha de hoy.
func serveLroePending(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "Las pendientes solo se consultan con GET")
		return
	}
	compared, err := lroeapi.Comparadas(root, now().Format("2006-01-02"))
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Criterio   string                  `json:"criterio"`
		Esperadas  int                     `json:"esperadas"`
		Pendientes []recurrentes.Comparada `json:"pendientes"`
	}{recurrentes.Criterio, len(compared), recurrentes.Pendientes(compared)})
}
