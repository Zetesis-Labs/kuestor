package extraccion

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
)

type receipt struct {
	Modelo    string `json:"modelo"`
	Ejercicio string `json:"ejercicio"`
	Periodo   string `json:"periodo"`
	Nota      string `json:"nota"`
}

type catalogData struct {
	Documentos []struct {
		Fichero string `json:"fichero"`
		Campos  []struct {
			Campo string `json:"campo"`
			Valor string `json:"valor"`
		} `json:"campos"`
	} `json:"documentos"`
	Justificantes map[string]receipt `json:"justificantes"`
}

var (
	receiptNumber = regexp.MustCompile(`JUSTIFICANTE_(\d+)`)
	receiptFields = [][2]string{{"fecha_presentacion", `Fecha y hora de presentación:\s*([^\n]+)`}, {"registro", `Número de registro:\s*([^\n]+)`}}
)

func loadCatalogData(root string) (catalogData, bool, error) {
	var data catalogData
	err := archivos.ReadJSON(filepath.Join(root, "asistencia/catalogo-documentos.json"), &data)
	if errors.Is(err, fs.ErrNotExist) {
		return catalogData{}, false, nil
	}
	return data, err == nil, err
}

// Catalog añade a extracciones/bizkaia/declaraciones-resumen.csv los PDF de Hacienda que no figuran en él ni están
// documentados en asistencia/fuentes.json, con su modelo, ejercicio y periodo; los justificantes deben estar en
// asistencia/catalogo-documentos.json.
func Catalog(root string) (string, error) {
	path := filepath.Join(root, "extracciones/bizkaia/declaraciones-resumen.csv")
	existing, err := archivos.ReadCSV(path, ',')
	if err != nil {
		return "", err
	}
	data, loaded, err := loadCatalogData(root)
	if err != nil {
		return "", err
	}
	special := map[string][]struct{ Campo, Valor string }{}
	for _, document := range data.Documentos {
		for _, field := range document.Campos {
			special[document.Fichero] = append(special[document.Fichero], struct{ Campo, Valor string }{field.Campo, field.Valor})
		}
	}
	var rows []*jsonorden.Object
	known := map[string]bool{}
	for _, row := range existing {
		rows = append(rows, row.Object())
		known[row.Get("archivo")] = true
	}
	documented, err := assistanceDocuments(root)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(filepath.Join(root, "originales/bizkaia"))
	if err != nil {
		return "", err
	}
	var pdfs []string
	for _, entry := range entries {
		if strings.ToLower(archivos.Suffix(entry.Name())) == ".pdf" {
			pdfs = append(pdfs, entry.Name())
		}
	}
	pending, onlyDocumented := declaraciones.PendingCatalog(pdfs, known, documented)
	for _, name := range pending {
		var content struct {
			Paginas []struct {
				Texto string `json:"texto"`
			} `json:"paginas"`
		}
		raw, err := os.ReadFile(filepath.Join(root, "extracciones/bizkaia/textos", archivos.Stem(name)+".json"))
		if err != nil {
			return "", fmt.Errorf("falta el texto extraído de %s: ejecutar antes archivo extraer", name)
		}
		if err := json.Unmarshal(raw, &content); err != nil {
			return "", err
		}
		var pages []string
		for _, page := range content.Paginas {
			pages = append(pages, page.Texto)
		}
		text := strings.Join(pages, "\n")
		row := object("archivo", name, "pagina_referencia", "1")
		for _, pair := range special[name] {
			row.Set(pair.Campo, pair.Valor)
		}
		if strings.Contains(name, "JUSTIFICANTE") {
			identifier := receiptNumber.FindStringSubmatch(name)[1]
			known, ok := data.Justificantes[identifier]
			if !ok {
				return "", fmt.Errorf("justificante %s sin modelo, ejercicio ni periodo en asistencia/catalogo-documentos.json", identifier)
			}
			row.Set("modelo", known.Modelo)
			row.Set("ejercicio", known.Ejercicio)
			row.Set("periodo", known.Periodo)
			row.Set("estado_documento", "JUSTIFICANTE no segunda declaracion")
			row.Set("observaciones", known.Nota)
			for _, field := range receiptFields {
				value := ""
				if match := regexp.MustCompile(field[1]).FindStringSubmatch(text); match != nil {
					value = match[1]
				}
				row.Set(field[0], value)
			}
		}
		rows = append(rows, row)
	}
	if err := archivos.WriteCSV(path, rows); err != nil {
		return "", err
	}
	if len(rows)+onlyDocumented != len(pdfs) {
		return "", fmt.Errorf("el catálogo tiene %d filas y asistencia documenta otros %d, para %d PDF", len(rows),
			onlyDocumented, len(pdfs))
	}
	receiptsCount := 0
	for _, row := range rows {
		if name, _ := row.Get("archivo"); strings.Contains(fmt.Sprint(name), "JUSTIFICANTE") {
			receiptsCount++
		}
	}
	summary := fmt.Sprintf("%d PDFs catalogados; %d justificantes; %d documentados en asistencia", len(rows), receiptsCount,
		onlyDocumented)
	if !loaded {
		summary += "; sin asistencia/catalogo-documentos.json: filas especiales y justificantes conocidos vacíos"
	}
	return summary, nil
}

// assistanceDocuments da los PDF de originales/bizkaia que asistencia/fuentes.json registra como documentos.
func assistanceDocuments(root string) (map[string]bool, error) {
	data, err := os.ReadFile(filepath.Join(root, "asistencia/fuentes.json"))
	if err != nil {
		return nil, err
	}
	var registry struct {
		Fuentes map[string]struct {
			Tipo string `json:"tipo"`
			Ruta string `json:"ruta"`
		} `json:"fuentes"`
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		return nil, err
	}
	documented := map[string]bool{}
	for _, source := range registry.Fuentes {
		if declaraciones.AssistanceDocument(source.Tipo) && filepath.Dir(source.Ruta) == "originales/bizkaia" {
			documented[filepath.Base(source.Ruta)] = true
		}
	}
	return documented, nil
}
