// Package inventario lee y escribe inventarios/importaciones.json: qué exportaciones del LROE forman
// cada importación, con su huella. Lo escribe archivo importar; extraer y estructurar solo lo leen.
package inventario

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
)

const Ruta = "inventarios/importaciones.json"

type Entrada struct {
	Ruta             string   `json:"ruta"`
	Tipo             string   `json:"tipo"`
	FechaExportacion string   `json:"fecha_exportacion"`
	SHA256           string   `json:"sha256"`
	Bytes            int64    `json:"bytes"`
	Filas            *int     `json:"filas,opcional"`
	Ejercicios       []string `json:"ejercicios,opcional"`
	Origen           *string  `json:"origen,opcional"`
}

type Importacion struct {
	Fecha    string    `json:"fecha"`
	Anterior *string   `json:"anterior"`
	Archivos []Entrada `json:"archivos"`
	Informe  string    `json:"informe"`
}

type Importaciones struct {
	Version       int           `json:"version"`
	Criterio      string        `json:"criterio"`
	Importaciones []Importacion `json:"importaciones"`
}

// Leer carga el inventario; si no existe devuelve uno vacío y existe en false.
func Leer(root string) (inventario Importaciones, existe bool, err error) {
	path := filepath.Join(root, Ruta)
	if _, statErr := os.Stat(path); statErr != nil {
		if errors.Is(statErr, fs.ErrNotExist) {
			return Importaciones{}, false, nil
		}
		return Importaciones{}, false, fmt.Errorf("%s: %w", Ruta, statErr)
	}
	if err := archivos.ReadJSON(path, &inventario); err != nil {
		return Importaciones{}, true, fmt.Errorf("%s: %w", Ruta, err)
	}
	return inventario, true, nil
}

func Escribir(root string, inventario Importaciones) error {
	return archivos.WriteJSON(filepath.Join(root, Ruta), inventario, 0o644)
}

// PorTipo da las entradas de un tipo, en el orden del inventario.
func (i Importacion) PorTipo(tipo string) []Entrada {
	var selected []Entrada
	for _, entry := range i.Archivos {
		if entry.Tipo == tipo {
			selected = append(selected, entry)
		}
	}
	return selected
}
