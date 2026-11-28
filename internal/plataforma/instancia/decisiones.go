package instancia

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

// Decisiones son las proyecciones de los JSON de asistencia/ a sus tablas: lo que el titular marcó o configuró.
type Decisiones struct {
	Tratamientos   []consultas.InsertarTratamientoParams
	Reglas         []consultas.InsertarReglaParams
	Confirmaciones []consultas.InsertarConfirmacionParams
}

// LeerDecisiones lee asistencia/tratamientos.json, asistencia/recurrentes.json y asistencia/historial/*.json de la
// raíz; lo que no exista se devuelve vacío.
func LeerDecisiones(raiz string, obligado uuid.UUID) (Decisiones, error) {
	var d Decisiones
	var err error
	if d.Tratamientos, err = leerTratamientos(filepath.Join(raiz, "asistencia", "tratamientos.json"), obligado); err != nil {
		return d, err
	}
	if d.Reglas, err = leerReglas(filepath.Join(raiz, "asistencia", "recurrentes.json"), obligado); err != nil {
		return d, err
	}
	if d.Confirmaciones, err = leerConfirmaciones(filepath.Join(raiz, "asistencia", "historial"), obligado); err != nil {
		return d, err
	}
	return d, nil
}

func leerJSON(path string, target any) (bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return true, nil
}

func leerTratamientos(path string, obligado uuid.UUID) ([]consultas.InsertarTratamientoParams, error) {
	var file struct {
		Tratamientos []struct {
			Objeto        string          `json:"objeto"`
			Clave         string          `json:"clave"`
			Estado        string          `json:"estado"`
			Nota          string          `json:"nota"`
			Huella        string          `json:"huella"`
			ActualizadoEl string          `json:"actualizado_el"`
			Historial     json.RawMessage `json:"historial"`
		} `json:"tratamientos"`
	}
	if ok, err := leerJSON(path, &file); !ok || err != nil {
		return nil, err
	}
	var result []consultas.InsertarTratamientoParams
	for _, item := range file.Tratamientos {
		historial := []byte(item.Historial)
		if len(historial) == 0 {
			historial = []byte("[]")
		}
		updated, err := fecha(item.ActualizadoEl)
		if err != nil {
			return nil, fmt.Errorf("%s: tratamiento %s %s: %w", path, item.Objeto, item.Clave, err)
		}
		result = append(result, consultas.InsertarTratamientoParams{ObligadoID: obligado, Objeto: item.Objeto, Clave: item.Clave,
			Huella: item.Huella, Estado: item.Estado, Nota: item.Nota, ActualizadoEl: updated, Historial: historial})
	}
	return result, nil
}

func leerReglas(path string, obligado uuid.UUID) ([]consultas.InsertarReglaParams, error) {
	var file struct {
		Reglas []struct {
			ID           string          `json:"id"`
			Descripcion  string          `json:"descripcion"`
			Subcapitulo  string          `json:"subcapitulo"`
			Epigrafe     string          `json:"epigrafe"`
			Concepto     string          `json:"concepto"`
			Importe      string          `json:"importe"`
			Periodicidad string          `json:"periodicidad"`
			Dia          json.RawMessage `json:"dia"`
			PrimerMes    string          `json:"primer_mes"`
			UltimoMes    string          `json:"ultimo_mes"`
			Excepciones  json.RawMessage `json:"excepciones"`
			Fuentes      json.RawMessage `json:"fuentes"`
		} `json:"reglas"`
	}
	if ok, err := leerJSON(path, &file); !ok || err != nil {
		return nil, err
	}
	var result []consultas.InsertarReglaParams
	for _, item := range file.Reglas {
		importe, err := bd.Numero(item.Importe)
		if err != nil {
			return nil, fmt.Errorf("regla %s: importe %q: %w", item.ID, item.Importe, err)
		}
		dia := strings.Trim(string(item.Dia), `"`)
		if dia == "" {
			dia = "ultimo"
		}
		result = append(result, consultas.InsertarReglaParams{ObligadoID: obligado, ID: item.ID, Descripcion: item.Descripcion,
			Subcapitulo: item.Subcapitulo, Epigrafe: item.Epigrafe, Concepto: item.Concepto, Importe: importe,
			Periodicidad: item.Periodicidad, Dia: dia, PrimerMes: item.PrimerMes,
			UltimoMes:   pgtype.Text{String: item.UltimoMes, Valid: item.UltimoMes != ""},
			Excepciones: oVacio(item.Excepciones, "{}"), Fuentes: oVacio(item.Fuentes, "[]")})
	}
	return result, nil
}

func leerConfirmaciones(dir string, obligado uuid.UUID) ([]consultas.InsertarConfirmacionParams, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []consultas.InsertarConfirmacionParams
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		var file struct {
			Fecha          string `json:"fecha"`
			Origen         string `json:"origen"`
			Confirmaciones []struct {
				ID    string `json:"id"`
				Hecho string `json:"hecho"`
			} `json:"confirmaciones"`
		}
		if _, err := leerJSON(filepath.Join(dir, entry.Name()), &file); err != nil {
			return nil, err
		}
		day, err := fecha(file.Fecha)
		if err != nil || !day.Valid {
			return nil, fmt.Errorf("%s: fecha %q inválida", filepath.Join(dir, entry.Name()), file.Fecha)
		}
		for _, item := range file.Confirmaciones {
			result = append(result, consultas.InsertarConfirmacionParams{ObligadoID: obligado, Fecha: day, ID: item.ID,
				Hecho: item.Hecho, Origen: file.Origen})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if !result[i].Fecha.Time.Equal(result[j].Fecha.Time) {
			return result[i].Fecha.Time.Before(result[j].Fecha.Time)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func fecha(value string) (pgtype.Date, error) {
	if value == "" {
		return pgtype.Date{}, nil
	}
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return pgtype.Date{}, fmt.Errorf("fecha %q: se espera aaaa-mm-dd", value)
	}
	return pgtype.Date{Time: parsed, Valid: true}, nil
}

func oVacio(raw json.RawMessage, fallback string) []byte {
	if len(raw) == 0 || string(raw) == "null" {
		return []byte(fallback)
	}
	return []byte(raw)
}
