// Package nas reúne las reglas del catálogo del NAS: categoría, año, modelo y texto que corresponde a cada
// original.
package nas

import (
	"regexp"
	"strconv"
)

type Rule struct {
	Patron    string `json:"patron"`
	Categoria string `json:"categoria"`
	Excluir   bool   `json:"excluir"`
}

var (
	year   = regexp.MustCompile(`20[12]\d`)
	models = []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{"303", regexp.MustCompile(`(^|\D)303(\D|$)`)},
		{"390", regexp.MustCompile(`(^|\D)390(\D|$)`)},
		{"IRPF", regexp.MustCompile(`^declaracion_`)},
	}
)

// Classify devuelve la primera regla cuyo patrón aparece en la ruta relativa a originales/smb/, en NFC.
func Classify(relative string, rules []Rule) Rule {
	for _, rule := range rules {
		if regexp.MustCompile(rule.Patron).MatchString(relative) {
			return rule
		}
	}
	panic("ninguna regla de clasificación cubre " + relative)
}

func YearInPath(relative string) *int {
	match := year.FindString(relative)
	if match == "" {
		return nil
	}
	number, _ := strconv.Atoi(match)
	return &number
}

func ModelOf(name string) *string {
	for _, model := range models {
		if model.pattern.MatchString(name) {
			return &model.name
		}
	}
	return nil
}

// TakesText decide si el texto extraído es de este archivo: los textos salen de los PDF, y otro formato solo lo
// recibe si no tiene PDF hermano.
func TakesText(stem string, isPDF bool, texts, pdfStems map[string]bool) bool {
	return texts[stem] && (isPDF || !pdfStems[stem])
}
