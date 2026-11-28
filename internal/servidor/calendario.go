package servidor

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
)

type calendarData struct {
	Criterio     string                   `json:"criterio"`
	Hoy          string                   `json:"hoy"`
	Avisos       []string                 `json:"avisos"`
	Vencimientos []calendario.Vencimiento `json:"vencimientos"`
}

type indexYears struct {
	Ejercicios []struct {
		Ejercicio int               `json:"ejercicio"`
		Archivos  map[string]string `json:"archivos"`
	} `json:"ejercicios"`
}

type documentRecords struct {
	Registros []struct {
		ID        string  `json:"id"`
		Modelo    string  `json:"modelo_catalogado"`
		Ejercicio int     `json:"ejercicio_catalogado"`
		Periodo   string  `json:"periodo_catalogado"`
		Clase     string  `json:"clase_documental"`
		Estado    *string `json:"estado_segun_catalogo"`
		Registro  *string `json:"registro_segun_catalogo"`
		Leido     *string `json:"registro_justificante"`
		Fecha     *string `json:"fecha_presentacion"`
	} `json:"registros"`
}

var filedClasses = map[string]bool{"declaracion": true, "justificante": true, "justificante_presentacion": true}

func loadCalendar(root, hoy string) (calendarData, error) {
	data := calendarData{Criterio: calendario.Criterio, Hoy: hoy, Avisos: []string{}, Vencimientos: []calendario.Vencimiento{}}
	config, err := configuracionfiscal.Leer(root)
	if err != nil {
		return data, err
	}
	obligations, err := config.Datos.Obligaciones()
	if err != nil {
		return data, err
	}
	if len(obligations.Obligaciones) == 0 {
		data.Avisos = append(data.Avisos, "Sin obligaciones configuradas. Revísalas en Situación fiscal → Perfil fiscal.")
	}
	filed, err := filedDeclarations(root)
	if err != nil {
		return data, err
	}
	items, err := calendario.VencimientosConCalendarios(obligations.Territorio, obligations.Obligaciones, filed, hoy, config.Datos.Calendarios)
	if err != nil {
		return data, err
	}
	data.Vencimientos = items
	return data, nil
}

func filedDeclarations(root string) ([]calendario.Presentada, error) {
	var index indexYears
	if err := archivos.ReadJSON(filepath.Join(root, "datos", "indice.json"), &index); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var result []calendario.Presentada
	for _, year := range index.Ejercicios {
		path := year.Archivos["documentos"]
		if path == "" {
			continue
		}
		var documents documentRecords
		if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(path)), &documents); err != nil {
			return nil, err
		}
		for _, record := range documents.Registros {
			if !filedClasses[record.Clase] || record.Modelo == "" || record.Periodo == "" {
				continue
			}
			if record.Estado != nil && strings.Contains(strings.ToUpper(*record.Estado), "BORRADOR") {
				continue
			}
			ejercicio := record.Ejercicio
			if ejercicio == 0 {
				ejercicio = year.Ejercicio
			}
			item := calendario.Presentada{Modelo: record.Modelo, Ejercicio: ejercicio, Periodo: record.Periodo}
			if record.Clase == "declaracion" {
				item.Documento = record.ID
			} else {
				item.Justificante = record.ID
			}
			switch {
			case record.Registro != nil:
				item.Registro = *record.Registro
			case record.Leido != nil:
				item.Registro = *record.Leido
			}
			if record.Fecha != nil {
				item.Presentacion = *record.Fecha
			}
			result = append(result, item)
		}
	}
	claves, err := expedientedeclaracion.ListarClaves(root)
	if err != nil {
		return nil, err
	}
	for _, clave := range claves {
		detalle, err := expedientedeclaracion.Leer(root, clave, nil)
		if err != nil {
			return nil, err
		}
		if detalle.VigenteID == "" {
			continue
		}
		for _, version := range detalle.Versiones {
			if version.Version.ID != detalle.VigenteID || version.Estado.Presentacion == nil {
				continue
			}
			h := version.Estado.Presentacion
			item := calendario.Presentada{Modelo: clave.Modelo, Ejercicio: clave.Ejercicio, Periodo: clave.Periodo}
			if h.Declaracion != nil {
				item.Documento = h.Declaracion.Ruta
			}
			if h.Justificante != nil {
				item.Justificante = h.Justificante.Ruta
				if h.Justificante.Observado != nil {
					item.Registro = h.Justificante.Observado.Registro
					item.Presentacion = h.Justificante.Observado.FechaPresentacion
				}
			}
			restantes := result[:0]
			for _, anterior := range result {
				if anterior.Modelo != clave.Modelo || anterior.Ejercicio != clave.Ejercicio || anterior.Periodo != clave.Periodo {
					restantes = append(restantes, anterior)
				}
			}
			result = append(restantes, item)
		}
	}
	return result, nil
}

func serveCalendar(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "El calendario solo se consulta con GET")
		return
	}
	data, err := loadCalendar(root, now().Format(time.DateOnly))
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data)
}
