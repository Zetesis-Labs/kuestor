package extraccion

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/lectorpdf"
)

func object(pairs ...any) *jsonorden.Object {
	o := &jsonorden.Object{}
	for i := 0; i < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

// Bizkaia extrae el texto de los PDF de Hacienda que aún no lo tienen y los inventaría en
// extracciones/fuentes-extraidas.json.
func Bizkaia(root string) (string, error) {
	pdfs, err := bizkaiaTexts(root)
	if err != nil {
		return "", err
	}
	if err := archivos.WriteJSON(filepath.Join(root, "extracciones/fuentes-extraidas.json"), pdfs, 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("Textos de Hacienda: %d PDF.", len(pdfs)), nil
}

var pagesLine = regexp.MustCompile(`(?m)^Pages:\s+(\d+)`)

// bizkaiaTexts inventaría los PDF de Hacienda y extrae con `pdftotext -layout` el texto de los que aún no lo
// tienen; los textos ya extraídos no se reescriben.
func bizkaiaTexts(root string) ([]any, error) {
	folder, out := filepath.Join(root, "originales/bizkaia"), filepath.Join(root, "extracciones/bizkaia/textos")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(folder)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var inventory []any
	for _, entry := range entries {
		if strings.ToLower(archivos.Suffix(entry.Name())) != ".pdf" {
			continue
		}
		path := filepath.Join(folder, entry.Name())
		info, err := lectorpdf.Ejecutar(context.Background(), "pdfinfo", 1<<20, nil, path)
		match := pagesLine.FindSubmatch(info)
		if err != nil || match == nil {
			return nil, fmt.Errorf("pdfinfo %s: %v", entry.Name(), err)
		}
		pages, _ := strconv.Atoi(string(match[1]))
		relative := archivos.Relative(root, path)
		stem := filepath.Join(out, archivos.Stem(entry.Name()))
		if err := writeText(path, relative, stem, pages); err != nil {
			return nil, err
		}
		inventory = append(inventory, object("archivo", relative, "sha256", archivos.Digest(path), "tipo", "pdf", "paginas", pages))
	}
	return inventory, nil
}

func writeText(path, relative, stem string, pages int) error {
	_, jsonErr := os.Stat(stem + ".json")
	_, textErr := os.Stat(stem + ".txt")
	if jsonErr == nil && textErr == nil {
		return nil
	}
	var described []any
	var blocks []string
	for page := 1; page <= pages; page++ {
		output, err := lectorpdf.Ejecutar(context.Background(), "pdftotext", 8<<20, nil, "-layout", "-f", strconv.Itoa(page), "-l", strconv.Itoa(page), path, "-")
		if err != nil {
			return fmt.Errorf("pdftotext %s: %w", relative, err)
		}
		text := strings.TrimSuffix(string(output), "\f")
		described = append(described, object("pagina", page, "texto", text))
		blocks = append(blocks, fmt.Sprintf("=== Página %d ===\n%s", page, text))
	}
	if jsonErr != nil {
		if err := archivos.WriteJSON(stem+".json", object("archivo", relative, "paginas", described), 0o644); err != nil {
			return err
		}
	}
	if textErr != nil {
		return os.WriteFile(stem+".txt", []byte(strings.Join(blocks, "\n\n")), 0o644)
	}
	return nil
}
