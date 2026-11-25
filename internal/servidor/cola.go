package servidor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/revision"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
)

// RutaTratamientos es el único archivo que el servidor escribe.
const RutaTratamientos = "asistencia/tratamientos.json"

type indexFile struct {
	Fuentes    string `json:"fuentes"`
	Ejercicios []struct {
		Ejercicio int `json:"ejercicio"`
		Archivos  struct {
			Iva  string `json:"iva"`
			Lroe string `json:"lroe"`
		} `json:"archivos"`
	} `json:"ejercicios"`
	Facturas struct {
		SinAnotacion []string `json:"sin_anotacion_lroe"`
	} `json:"facturas_pdf"`
}

type sourcesFile struct {
	Fuentes map[string]struct {
		Ruta   string `json:"ruta"`
		SHA256 string `json:"sha256"`
	} `json:"fuentes"`
}

type vatFile struct {
	Ejercicio  int `json:"ejercicio"`
	Trimestres []struct {
		Trimestre     string              `json:"trimestre"`
		Simulacion303 *modelos.Simulacion `json:"simulacion_303"`
	} `json:"trimestres"`
	Anual struct {
		Simulacion390 *modelos.Simulacion `json:"simulacion_390"`
	} `json:"anual"`
}

func readJSON(root, relative string, target any) error {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", relative, err)
	}
	return nil
}

func readTreatments(root string) ([]tratamientos.Tratamiento, error) {
	var file tratamientos.Archivo
	err := readJSON(root, RutaTratamientos, &file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return file.Tratamientos, err
}

type queueData struct {
	queue       revision.Revision
	treatments  []tratamientos.Tratamiento
	annotations []*registros.Lroe
}

func loadQueue(root string, hoy string) (queueData, error) {
	return cargarRevision(root, hoy, true)
}

// cargarRevision compone la revisión; sin cierres sirve para pasar las huellas de todos los tratamientos, también los
// de avisos que un cierre cubre.
func cargarRevision(root string, hoy string, conCierres bool) (queueData, error) {
	var index indexFile
	if err := readJSON(root, "datos/indice.json", &index); err != nil {
		return queueData{}, err
	}
	var withoutEntry []revision.FacturaSinAnotacion
	if len(index.Facturas.SinAnotacion) > 0 {
		var sources sourcesFile
		if err := readJSON(root, index.Fuentes, &sources); err != nil {
			return queueData{}, err
		}
		for _, key := range index.Facturas.SinAnotacion {
			source := sources.Fuentes[key]
			withoutEntry = append(withoutEntry, revision.FacturaSinAnotacion{Ruta: source.Ruta, SHA256: source.SHA256})
		}
	}
	var warnings []revision.AvisoPeriodo
	var annotations []*registros.Lroe
	for _, year := range index.Ejercicios {
		if year.Archivos.Lroe != "" {
			var declared struct {
				Registros []*registros.Lroe `json:"registros"`
			}
			if err := readJSON(root, year.Archivos.Lroe, &declared); err != nil {
				return queueData{}, err
			}
			annotations = append(annotations, declared.Registros...)
		}
		var vat vatFile
		if err := readJSON(root, year.Archivos.Iva, &vat); err != nil {
			return queueData{}, err
		}
		for _, quarter := range vat.Trimestres {
			if quarter.Simulacion303 == nil {
				continue
			}
			for _, aviso := range quarter.Simulacion303.Avisos {
				warnings = append(warnings, revision.AvisoPeriodo{Ejercicio: year.Ejercicio, Periodo: quarter.Trimestre, Modelo: "303", Aviso: aviso})
			}
		}
		if vat.Anual.Simulacion390 != nil {
			for _, aviso := range vat.Anual.Simulacion390.Avisos {
				warnings = append(warnings, revision.AvisoPeriodo{Ejercicio: year.Ejercicio, Periodo: "390", Modelo: "390", Aviso: aviso})
			}
		}
	}
	treatments, err := readTreatments(root)
	if err != nil {
		return queueData{}, err
	}
	missing, err := lroeapi.Comparadas(root, hoy)
	if err != nil {
		return queueData{}, err
	}
	calendar, err := loadCalendar(root, hoy)
	if err != nil {
		return queueData{}, err
	}
	var closures, confirmed []revision.Cierre
	if conCierres {
		if closures, err = cierresVigentes(root, hoy); err != nil {
			return queueData{}, err
		}
		if confirmed, err = expedientesConfirmados(root); err != nil {
			return queueData{}, err
		}
	}
	queue := revision.Revisar(revision.Entradas{Avisos: warnings, Faltas: missing, Anotaciones: annotations,
		FacturasSinAnotacion: withoutEntry, Presentaciones: calendar.Vencimientos, Tratamientos: treatments, Cierres: closures,
		Confirmadas: confirmed})
	return queueData{queue, treatments, annotations}, nil
}

func writeTreatments(root string, items []tratamientos.Tratamiento) error {
	path := filepath.Join(root, filepath.FromSlash(RutaTratamientos))
	data := jsonorden.Marshal(tratamientos.Archivo{Version: tratamientos.Version, Criterio: tratamientos.Criterio, Tratamientos: items})
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// Regenerar rehace datos/ con el criterio del código en marcha (importar.Regenerar) y pasa los tratamientos guardados
// con una huella anterior a la vigente; devuelve cuántos ficheros cambian.
func Regenerar(root string) (int, error) {
	changed, err := importar.Regenerar(root)
	if err != nil {
		return changed, err
	}
	var file tratamientos.Archivo
	switch err := readJSON(root, RutaTratamientos, &file); {
	case errors.Is(err, os.ErrNotExist):
		return changed, nil
	case err != nil:
		return changed, err
	case file.Version >= tratamientos.Version:
		return changed, nil
	}
	loaded, err := cargarRevision(root, time.Now().Format("2006-01-02"), false)
	if err != nil {
		return changed, fmt.Errorf("pasando las huellas de los tratamientos: %w", err)
	}
	updated, _ := revision.ActualizarHuellas(file.Tratamientos, loaded.queue)
	if err := writeTreatments(root, updated); err != nil {
		return changed, err
	}
	return changed + 1, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(jsonorden.Marshal(value))
}

func serveQueue(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "La cola solo se consulta con GET")
		return
	}
	loaded, err := loadQueue(root, now().Format("2006-01-02"))
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, loaded.queue)
}

func find(queue revision.Revision, objeto, clave string) *revision.Elemento {
	for i := range queue.Elementos {
		if queue.Elementos[i].Objeto == objeto && queue.Elementos[i].Clave == clave {
			return &queue.Elementos[i]
		}
	}
	return nil
}

// serveTreat registra el tratamiento de un elemento de la cola y devuelve el elemento actualizado.
func serveTreat(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Tratar requiere POST")
		return
	}
	var request tratamientos.Peticion
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	today := now().Format("2006-01-02")
	loaded, err := loadQueue(root, today)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	var huella string
	if element := find(loaded.queue, request.Objeto, request.Clave); element != nil {
		huella = element.Huella
	} else if record := tratamientos.Anotacion(loaded.annotations, request.Clave); request.Objeto == "anotacion" && record != nil {
		huella = tratamientos.HuellaAnotacion(record)
	} else {
		reply(w, http.StatusNotFound, "Ese elemento no está en la cola de trabajo")
		return
	}
	updated, err := tratamientos.Registrar(loaded.treatments, request, huella, today)
	if err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := writeTreatments(root, updated); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if loaded, err = loadQueue(root, today); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, find(loaded.queue, request.Objeto, request.Clave))
}

type peticionEnBloque struct {
	Elementos []struct {
		Objeto string `json:"objeto"`
		Clave  string `json:"clave"`
	} `json:"elementos"`
	Estado string `json:"estado"`
	Nota   string `json:"nota"`
}

type respuestaEnBloque struct {
	Tratados  int                 `json:"tratados"`
	Omitidos  []string            `json:"omitidos"`
	Elementos []revision.Elemento `json:"elementos"`
}

// serveTreatBlock aplica el mismo tratamiento a varios elementos de la cola con una sola lectura y una sola escritura.
func serveTreatBlock(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Tratar en bloque requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Tratar en bloque solo se admite desde el panel")
		return
	}
	var request peticionEnBloque
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	if len(request.Elementos) == 0 {
		reply(w, http.StatusBadRequest, "El bloque no contiene elementos")
		return
	}
	if !slices.Contains(tratamientos.Estados, request.Estado) {
		reply(w, http.StatusBadRequest, fmt.Sprintf("estado desconocido: %q (válidos: %s)", request.Estado, strings.Join(tratamientos.Estados, ", ")))
		return
	}
	today := now().Format("2006-01-02")
	loaded, err := loadQueue(root, today)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	type referencia struct{ objeto, clave string }
	seen := map[referencia]bool{}
	var applied []referencia
	omitted := []string{}
	updated := loaded.treatments
	for _, item := range request.Elementos {
		ref := referencia{item.Objeto, item.Clave}
		if seen[ref] {
			continue
		}
		seen[ref] = true
		var huella string
		if element := find(loaded.queue, item.Objeto, item.Clave); element != nil {
			huella = element.Huella
		} else if record := tratamientos.Anotacion(loaded.annotations, item.Clave); item.Objeto == "anotacion" && record != nil {
			huella = tratamientos.HuellaAnotacion(record)
		} else {
			omitted = append(omitted, item.Clave)
			continue
		}
		updated, err = tratamientos.Registrar(updated, tratamientos.Peticion{Objeto: item.Objeto, Clave: item.Clave, Estado: request.Estado, Nota: request.Nota}, huella, today)
		if err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
		applied = append(applied, ref)
	}
	elements := []revision.Elemento{}
	if len(applied) > 0 {
		if err := writeTreatments(root, updated); err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		if loaded, err = loadQueue(root, today); err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		for _, ref := range applied {
			if element := find(loaded.queue, ref.objeto, ref.clave); element != nil {
				elements = append(elements, *element)
			}
		}
	}
	writeJSON(w, http.StatusOK, respuestaEnBloque{Tratados: len(applied), Omitidos: omitted, Elementos: elements})
}
