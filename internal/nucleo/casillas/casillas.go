// Package casillas empareja cada valor rellenado de un formulario con su casilla a partir de las palabras y sus
// coordenadas.
//
// Un número es casilla cuando su letra difiere de la de los datos, no forma parte de una fórmula y el siguiente
// elemento de su fila es un valor. Lo que no tiene casilla se conserva con el concepto de su fila.
package casillas

import (
	"math"
	"regexp"
	"slices"
	"strings"
)

var (
	amount        = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})*,\d{2}€?$`)
	percent       = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})*,\d{2}%$`)
	integer       = regexp.MustCompile(`^\d+$`)
	code          = regexp.MustCompile(`^\d{2,4}$`)
	iban          = regexp.MustCompile(`^ES\d{2}`)
	longReference = regexp.MustCompile(`^\d{6,}$`)
	formula       = map[string]bool{"(": true, ")": true, "+": true, "-": true, "–": true, "±": true, "x": true, "X": true, "*": true, "=": true}
)

const (
	rowTolerance  = 4
	maxLineHeight = 20
	fontTolerance = 0.15
)

type Word struct {
	Pagina         int
	X, X1, Y, Alto float64
	Texto          string
}

type Value struct {
	Pagina   int     `json:"pagina"`
	Casilla  *string `json:"casilla"`
	Tipo     string  `json:"tipo"`
	Valor    string  `json:"valor"`
	Texto    string  `json:"texto"`
	Concepto *string `json:"concepto"`
	X        int     `json:"x"`
	Y        int     `json:"y"`
}

// DataHeight da la altura de la letra de los datos rellenados: la más frecuente entre los importes o, si no
// hay, entre las referencias largas.
func DataHeight(words []Word) *float64 {
	for _, pattern := range []*regexp.Regexp{amount, longReference} {
		counts, order := map[float64]int{}, []float64{}
		for _, w := range words {
			if pattern.MatchString(w.Texto) {
				if counts[w.Alto] == 0 {
					order = append(order, w.Alto)
				}
				counts[w.Alto]++
			}
		}
		if len(order) > 0 {
			best := order[0]
			for _, h := range order[1:] {
				if counts[h] > counts[best] {
					best = h
				}
			}
			return &best
		}
	}
	return nil
}

// Rows agrupa por línea y descarta los textos verticales del margen, más altos que cualquier renglón.
func Rows(words []Word) [][]Word {
	var sorted []Word
	for _, w := range words {
		if w.Alto <= maxLineHeight {
			sorted = append(sorted, w)
		}
	}
	slices.SortStableFunc(sorted, func(a, b Word) int {
		if a.Pagina != b.Pagina {
			return a.Pagina - b.Pagina
		}
		return compare(a.Y, b.Y)
	})
	var grouped [][]Word
	for _, w := range sorted {
		if n := len(grouped); n > 0 && grouped[n-1][0].Pagina == w.Pagina && math.Abs(meanY(grouped[n-1])-w.Y) <= rowTolerance {
			grouped[n-1] = append(grouped[n-1], w)
		} else {
			grouped = append(grouped, []Word{w})
		}
	}
	for _, row := range grouped {
		slices.SortStableFunc(row, func(a, b Word) int { return compare(a.X, b.X) })
	}
	return grouped
}

func compare(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func meanY(row []Word) float64 {
	ys := make([]float64, len(row))
	for i, w := range row {
		ys[i] = w.Y
	}
	return pythonSum(ys) / float64(len(row))
}

// pythonSum suma como sum() de Python 3.12+, con la compensación de Neumaier.
func pythonSum(values []float64) float64 {
	total, compensation := 0.0, 0.0
	for _, x := range values {
		t := total + x
		if math.Abs(total) >= math.Abs(x) {
			compensation += (total - t) + x
		} else {
			compensation += (x - t) + total
		}
		total = t
	}
	if compensation != 0 && !math.IsInf(compensation, 0) && !math.IsNaN(compensation) {
		total += compensation
	}
	return total
}

func sameFont(w Word, height *float64) bool {
	return height != nil && math.Abs(w.Alto-*height) <= fontTolerance
}

func kind(w Word, height *float64) string {
	switch text := w.Texto; {
	case amount.MatchString(text):
		return "importe"
	case percent.MatchString(text):
		if sameFont(w, height) {
			return "porcentaje"
		}
		return "texto"
	case text == "X" && sameFont(w, height):
		return "marca"
	case integer.MatchString(text):
		if sameFont(w, height) || !code.MatchString(text) {
			return "entero"
		}
		return "codigo"
	}
	return "texto"
}

func normalize(text, valueKind string) string {
	if valueKind == "importe" || valueKind == "porcentaje" {
		return strings.ReplaceAll(strings.ReplaceAll(strings.TrimRight(text, "€%"), ".", ""), ",", ".")
	}
	return text
}

func boxFor(row []Word, kinds []string, index int) *string {
	previous := index - 1
	if previous < 0 || kinds[previous] != "codigo" {
		return nil
	}
	before := ""
	if previous >= 1 {
		before = row[previous-1].Texto
	}
	depth := 0
	for _, w := range row[:previous] {
		switch w.Texto {
		case "(":
			depth++
		case ")":
			depth--
		}
	}
	if depth != 0 || (before != ")" && formula[before]) {
		return nil
	}
	return &row[previous].Texto
}

func PairValues(words []Word, height *float64) []Value {
	var kept []Word
	for _, w := range words {
		if !iban.MatchString(w.Texto) {
			kept = append(kept, w)
		}
	}
	var values []Value
	for _, row := range Rows(kept) {
		kinds := make([]string, len(row))
		for i, w := range row {
			kinds[i] = kind(w, height)
		}
		start := 0
		for index, w := range row {
			if k := kinds[index]; k != "importe" && k != "porcentaje" && k != "entero" && k != "marca" {
				continue
			}
			following := ""
			if index+1 < len(row) {
				following = row[index+1].Texto
			}
			valueKind := kinds[index]
			if strings.HasPrefix(following, "%") {
				valueKind = "porcentaje"
			}
			if valueKind == "porcentaje" && height != nil && !sameFont(w, height) {
				continue
			}
			box := boxFor(row, kinds, index)
			if kinds[index] == "entero" && box == nil {
				continue
			}
			var label []string
			for i := start; i < index; i++ {
				if kinds[i] == "texto" && !formula[row[i].Texto] {
					label = append(label, row[i].Texto)
				}
			}
			var concept *string
			if joined := strings.Join(label, " "); joined != "" {
				concept = &joined
			}
			values = append(values, Value{Pagina: w.Pagina, Casilla: box, Tipo: valueKind, Valor: normalize(w.Texto, valueKind),
				Texto: w.Texto, Concepto: concept, X: int(math.RoundToEven(w.X)), Y: int(math.RoundToEven(w.Y))})
			start = index + 1
		}
	}
	return values
}
