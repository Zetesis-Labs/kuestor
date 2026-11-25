package servidor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/ivaborrador"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/perfilfiscal"
)

type modeloConfiguracion struct {
	Modelo         string   `json:"modelo"`
	Nombre         string   `json:"nombre"`
	Periodicidades []string `json:"periodicidades"`
}

var modelosConfiguracion = []modeloConfiguracion{
	{"303", "IVA trimestral", []string{"trimestral"}}, {"390", "IVA anual", []string{"anual"}},
	{"349", "Operaciones intracomunitarias", []string{"mensual", "trimestral", "bimestre_truncado"}},
	{"110", "Retenciones del trabajo y actividades", []string{"trimestral"}}, {"130", "Pago fraccionado IRPF", []string{"trimestral"}},
	{"190", "Resumen de retenciones", []string{"anual"}}, {"IRPF", "Renta", []string{"anual"}}, {"140", "Libro de operaciones económicas", []string{"anual"}},
}

type vistaConfiguracion struct {
	Huella    string `json:"huella"`
	Identidad struct {
		NIF        string `json:"nif"`
		Nombre     string `json:"nombre"`
		Territorio string `json:"territorio"`
	} `json:"identidad"`
	Perfil       []perfilfiscal.Seccion           `json:"perfil"`
	Campos       []perfilfiscal.DefinicionSeccion `json:"campos"`
	Obligaciones []calendario.Obligacion          `json:"obligaciones"`
	Calendarios  []calendario.CalendarioEjercicio `json:"calendarios"`
	Avisos       []string                         `json:"avisos"`
	Historial    []configuracionfiscal.Referencia `json:"historial"`
	Modelos      []modeloConfiguracion            `json:"modelos"`
}

func vistaConfiguracionActual(e configuracionfiscal.Estado, identidad Identidad349, hoy string) (vistaConfiguracion, error) {
	v := vistaConfiguracion{Huella: e.Huella, Campos: perfilfiscal.CatalogoSecciones(), Calendarios: e.Datos.Calendarios, Avisos: []string{}, Historial: e.Historial, Modelos: modelosConfiguracion}
	agenda, err := e.Datos.Obligaciones()
	if err != nil {
		return v, err
	}
	v.Identidad.NIF = identidad.NIF
	v.Identidad.Nombre = identidad.Nombre
	v.Identidad.Territorio = agenda.Territorio
	v.Obligaciones = agenda.Obligaciones
	v.Perfil, err = perfilfiscal.Leer(e.Datos.Perfil)
	if err != nil {
		return v, err
	}
	if v.Calendarios == nil {
		v.Calendarios = []calendario.CalendarioEjercicio{}
	}
	if err := calendario.ValidarObligaciones(agenda.Territorio, agenda.Obligaciones, hoy); err != nil {
		v.Avisos = append(v.Avisos, err.Error())
	}
	if len(v.Obligaciones) == 0 {
		v.Avisos = append(v.Avisos, "No hay obligaciones configuradas. Añade únicamente las que hayas comprobado para tu actividad.")
	}
	for _, o := range v.Obligaciones {
		if o.Fuente == "" {
			v.Avisos = append(v.Avisos, "La obligación "+o.Modelo+" conserva una configuración anterior sin fuente; documéntala al modificarla.")
		}
	}
	for _, s := range v.Perfil {
		if s.Desde == "" && s.Fuente != "" {
			v.Avisos = append(v.Avisos, "El perfil de "+s.Clave+" conserva evidencia histórica sin fecha de vigencia.")
		}
	}
	v.Avisos = append(v.Avisos, "Configurar una obligación organiza la agenda de Kuestor; no modifica el censo. ROI y VIES no determinan por sí solos qué modelos corresponden.")
	return v, nil
}

func serveConfiguracionFiscal(w http.ResponseWriter, r *http.Request, root string, identidad Identidad349, now func() time.Time) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		reply(w, 405, "Método no admitido")
		return
	}
	if r.Method == http.MethodPost {
		if !fromPanel(r) {
			reply(w, 403, "Solo el panel puede modificar la configuración")
			return
		}
		if !importing.TryLock() {
			reply(w, 409, "Hay otra operación en curso")
			return
		}
		defer importing.Unlock()
	}
	e, err := configuracionfiscal.Leer(root)
	if err != nil {
		reply(w, 500, err.Error())
		return
	}
	hoy := now().Format(time.DateOnly)
	if r.Method == http.MethodPost {
		var p struct {
			Huella       string                           `json:"huella"`
			Perfil       []perfilfiscal.Seccion           `json:"perfil"`
			Obligaciones []calendario.Obligacion          `json:"obligaciones"`
			Calendarios  []calendario.CalendarioEjercicio `json:"calendarios"`
			Motivo       string                           `json:"motivo"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&p); err != nil {
			reply(w, 400, "Configuración inválida")
			return
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			reply(w, 400, "Se admite una sola configuración")
			return
		}
		if p.Huella == "" || p.Huella != e.Huella {
			reply(w, 409, configuracionfiscal.ErrConflicto.Error())
			return
		}
		if p.Obligaciones == nil || p.Calendarios == nil {
			reply(w, 400, "Incluye las obligaciones y calendarios revisados")
			return
		}
		datos := e.Datos
		datos.Perfil, err = perfilfiscal.Aplicar(e.Datos.Perfil, p.Perfil, hoy)
		if err != nil {
			reply(w, 400, err.Error())
			return
		}
		agenda, err := e.Datos.Obligaciones()
		if err != nil {
			reply(w, 500, err.Error())
			return
		}
		if err := calendario.ValidarObligaciones(agenda.Territorio, p.Obligaciones, hoy); err != nil {
			reply(w, 400, err.Error())
			return
		}
		for _, o := range p.Obligaciones {
			conservada := false
			for _, vieja := range agenda.Obligaciones {
				if reflect.DeepEqual(o, vieja) {
					conservada = true
					break
				}
			}
			if !conservada && (strings.TrimSpace(o.Fuente) == "" || len(o.Fuente) > 2000) {
				reply(w, 400, "Cada obligación nueva o modificada necesita una fuente de hasta 2000 caracteres")
				return
			}
		}
		datos, err = datos.ConObligaciones(p.Obligaciones)
		if err != nil {
			reply(w, 400, err.Error())
			return
		}
		datos.Calendarios = p.Calendarios
		if _, err := calendario.VencimientosConCalendarios(agenda.Territorio, p.Obligaciones, nil, hoy, datos.Calendarios); err != nil {
			reply(w, 400, err.Error())
			return
		}
		actor := ivaborrador.Actor(r.Context())
		if actor == "" {
			actor = "operador-local"
		}
		e, err = configuracionfiscal.Guardar(root, p.Huella, datos, now().UTC().Format(time.RFC3339Nano), actor, p.Motivo)
		if err != nil {
			status := 400
			if errors.Is(err, configuracionfiscal.ErrConflicto) {
				status = 409
			}
			reply(w, status, err.Error())
			return
		}
	}
	v, err := vistaConfiguracionActual(e, identidad, hoy)
	if err != nil {
		reply(w, 500, err.Error())
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		reply(w, 500, "No se pudo serializar la configuración")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func serveFuenteConfiguracion(w http.ResponseWriter, r *http.Request, root string, perfil bool) {
	if r.Method != http.MethodGet {
		reply(w, 405, "Esta fuente solo se consulta")
		return
	}
	e, err := configuracionfiscal.Leer(root)
	if err != nil {
		reply(w, 500, fmt.Sprintf("No se pudo leer la configuración: %v", err))
		return
	}
	data := e.Datos.Agenda
	if perfil {
		data = e.Datos.Perfil
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}
