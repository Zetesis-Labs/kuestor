// Package extraccion saca de los originales lo que puede leerse mecánicamente, sin interpretarlo ni validarlo:
// eso lo hace estructurar.
package extraccion

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/lectorpdf"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/nas"
)

var wordPattern = regexp.MustCompile(`<word xMin="([\d.]+)" yMin="([\d.]+)" xMax="([\d.]+)" yMax="([\d.]+)">(.*)</word>`)

type boxExtraction struct {
	Archivo     string           `json:"archivo"`
	SHA256      string           `json:"sha256"`
	Herramienta string           `json:"herramienta"`
	AlturaDatos *float64         `json:"altura_datos"`
	Valores     []casillas.Value `json:"valores"`
}

// Boxes extrae de los PDF de Hacienda y del NAS cada valor rellenado con su casilla y el concepto de su fila,
// leyendo las coordenadas con `pdftotext -bbox`.
func Boxes(root string) (string, error) {
	tool, err := popplerVersion()
	if err != nil {
		return "", err
	}
	originals, out := filepath.Join(root, "originales/bizkaia"), filepath.Join(root, "extracciones/bizkaia/casillas")
	entries, err := os.ReadDir(originals)
	if err != nil {
		return "", err
	}
	var bizkaia []string
	for _, entry := range entries {
		if strings.ToLower(archivos.Suffix(entry.Name())) == ".pdf" {
			bizkaia = append(bizkaia, filepath.Join(originals, entry.Name()))
		}
	}
	slices.Sort(bizkaia)
	for _, path := range bizkaia {
		if err := saveBoxes(root, path, filepath.Join(out, archivos.Stem(filepath.Base(path))+".json"), tool); err != nil {
			return "", err
		}
	}
	targets, err := nasPDFs(root)
	if err != nil {
		return "", err
	}
	for _, target := range targets {
		if err := saveBoxes(root, target[0], target[1], tool); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%d PDF de Hacienda en extracciones/bizkaia/casillas; %d PDF del NAS en extracciones/smb/valores",
		len(bizkaia), len(targets)), nil
}

func popplerVersion() (string, error) {
	var stderr bytes.Buffer
	if _, err := lectorpdf.Ejecutar(context.Background(), "pdftotext", 8<<10, &stderr, "-v"); err != nil && stderr.Len() == 0 {
		return "", fmt.Errorf("pdftotext -v: %w", err)
	}
	return strings.TrimSpace(archivos.SplitLines(stderr.String())[0]), nil
}

func readWords(path string) ([]casillas.Word, error) {
	output, err := lectorpdf.Ejecutar(context.Background(), "pdftotext", 32<<20, nil, "-bbox", path, "-")
	if err != nil {
		return nil, fmt.Errorf("pdftotext -bbox %s: %w", path, err)
	}
	return parseWords(output)
}

func parseWords(output []byte) ([]casillas.Word, error) {
	page, words := 0, []casillas.Word{}
	var err error
	for _, line := range archivos.SplitLines(string(output)) {
		if strings.Contains(line, "<page ") {
			page++
		}
		match := wordPattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		var bounds [4]float64
		for i := range bounds {
			if bounds[i], err = strconv.ParseFloat(match[i+1], 64); err != nil {
				return nil, err
			}
		}
		x0, y0, x1, y1 := bounds[0], bounds[1], bounds[2], bounds[3]
		words = append(words, casillas.Word{Pagina: page, X: x0, X1: x1, Y: (y0 + y1) / 2, Alto: archivos.Round(y1-y0, 1),
			Texto: html.UnescapeString(match[5])})
	}
	return words, nil
}

func saveBoxes(root, path, target, tool string) error {
	words, err := readWords(path)
	if err != nil {
		return err
	}
	height := casillas.DataHeight(words)
	result := boxExtraction{Archivo: archivos.Relative(root, path), SHA256: archivos.Digest(path), Herramienta: "pdftotext -bbox (" + tool + ")",
		AlturaDatos: height, Valores: casillas.PairValues(words, height)}
	return archivos.WriteJSON(target, result, 0o644)
}

// nasPDFs devuelve, para cada PDF conservado del NAS que la clasificación no excluye, su ruta y la de sus valores.
func nasPDFs(root string) ([][2]string, error) {
	var classification struct {
		Inventario string     `json:"inventario"`
		Reglas     []nas.Rule `json:"reglas"`
	}
	if err := archivos.ReadJSON(filepath.Join(root, "inventarios/smb-clasificacion.json"), &classification); err != nil {
		return nil, err
	}
	rows, err := archivos.ReadCSV(filepath.Join(root, classification.Inventario), ',')
	if err != nil {
		return nil, err
	}
	base, out := filepath.Join(root, "originales/smb"), filepath.Join(root, "extracciones/smb/valores")
	var targets [][2]string
	for _, row := range rows {
		path := row.Get("destino")
		relative := norm.NFC.String(archivos.Relative(base, path))
		if nas.Classify(relative, classification.Reglas).Excluir || strings.ToLower(archivos.Suffix(path)) != ".pdf" {
			continue
		}
		targets = append(targets, [2]string{path, filepath.Join(out, archivos.WithSuffix(relative, ".json"))})
	}
	return targets, nil
}
