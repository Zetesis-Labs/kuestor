// Package recurrentes describe lo que debe existir en el LROE cada periodo sin que nadie lo facture, como la cuota
// de autónomos, y lo compara con lo que el libro tiene. Cada regla produce las anotaciones esperadas hasta hoy; la
// comparación dice cuáles cuadran, cuáles faltan, cuáles están anuladas y cuáles tienen otro importe.
package recurrentes

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const Ruta = "asistencia/recurrentes.json"

const Criterio = "Una regla recurrente es un gasto sin factura del subcapítulo 2.2 que se repite cada mes con el mismo " +
	"epígrafe, concepto e importe; el día es «ultimo» o un número del 1 al 28. Produce una anotación esperada por cada " +
	"mes desde «primer_mes» hasta «ultimo_mes» (o hasta hoy) cuya fecha de operación ya haya llegado. Una excepción por mes cambia " +
	"el importe o, con nulo, lo suprime. La identidad es la del LROE: fecha, epígrafe, concepto y línea 1. Frente al " +
	"libro, una esperada cuadra si existe correcta con el mismo importe, falta si no existe (se da de alta), está " +
	"anulada si existe anulada (se modifica, porque una anotación anulada no admite un alta nueva) y difiere si el " +
	"importe es otro (se modifica). Las reglas no anotan nada: lo decide el titular al preparar y enviar."

type Regla struct {
	ID           string             `json:"id"`
	Descripcion  string             `json:"descripcion"`
	Subcapitulo  string             `json:"subcapitulo"`
	Epigrafe     string             `json:"epigrafe"`
	Concepto     string             `json:"concepto"`
	Importe      string             `json:"importe"`
	Periodicidad string             `json:"periodicidad"`
	Dia          string             `json:"dia"`
	Desde        string             `json:"primer_mes"`
	Hasta        string             `json:"ultimo_mes"`
	Excepciones  map[string]*string `json:"excepciones,opcional"`
	Fuentes      []string           `json:"fuentes,opcional"`
}

type Archivo struct {
	Version  int     `json:"version"`
	Criterio string  `json:"criterio"`
	Reglas   []Regla `json:"reglas"`
}

// Esperada es la anotación que una regla espera en un mes.
type Esperada struct {
	Regla       string               `json:"regla"`
	Descripcion string               `json:"descripcion"`
	Mes         string               `json:"mes"`
	Gasto       lroe.GastoSinFactura `json:"gasto"`
}

var month = regexp.MustCompile(`^(\d{4})-(\d{2})$`)

func parseMonth(text string) (time.Time, error) {
	match := month.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, fmt.Errorf("mes %q no es aaaa-mm", text)
	}
	year, _ := strconv.Atoi(match[1])
	number, _ := strconv.Atoi(match[2])
	if number < 1 || number > 12 {
		return time.Time{}, fmt.Errorf("mes %q fuera de 01 a 12", text)
	}
	return time.Date(year, time.Month(number), 1, 0, 0, 0, 0, time.UTC), nil
}

func (r Regla) validate() error {
	switch {
	case strings.TrimSpace(r.ID) == "":
		return fmt.Errorf("regla sin id")
	case r.Subcapitulo != lroe.GastosSinFactura.Codigo:
		return fmt.Errorf("regla %s: subcapítulo %q; solo se generan gastos sin factura (%s)", r.ID, r.Subcapitulo, lroe.GastosSinFactura.Codigo)
	case r.Periodicidad != "mensual":
		return fmt.Errorf("regla %s: periodicidad %q; solo mensual", r.ID, r.Periodicidad)
	}
	if r.Dia != "ultimo" {
		day, err := strconv.Atoi(r.Dia)
		if err != nil || day < 1 || day > 28 {
			return fmt.Errorf("regla %s: día %q; «ultimo» o de 1 a 28", r.ID, r.Dia)
		}
	}
	from, err := parseMonth(r.Desde)
	if err != nil {
		return fmt.Errorf("regla %s: desde: %w", r.ID, err)
	}
	if r.Hasta != "" {
		until, err := parseMonth(r.Hasta)
		if err != nil {
			return fmt.Errorf("regla %s: hasta: %w", r.ID, err)
		}
		if until.Before(from) {
			return fmt.Errorf("regla %s: hasta %s anterior a desde %s", r.ID, r.Hasta, r.Desde)
		}
	}
	sample := lroe.GastoSinFactura{FechaOperacion: r.Desde + "-01", Epigrafe: r.Epigrafe, Concepto: r.Concepto, Linea: 1, Importe: r.Importe}
	if err := sample.Validar(r.Desde[:4]); err != nil {
		return fmt.Errorf("regla %s: %w", r.ID, err)
	}
	for key, value := range r.Excepciones {
		if _, err := parseMonth(key); err != nil {
			return fmt.Errorf("regla %s: excepción: %w", r.ID, err)
		}
		if value != nil {
			sample.Importe = *value
			if err := sample.Validar(r.Desde[:4]); err != nil {
				return fmt.Errorf("regla %s: excepción %s: %w", r.ID, key, err)
			}
		}
	}
	return nil
}

func (r Regla) day(first time.Time) time.Time {
	if r.Dia == "ultimo" {
		return first.AddDate(0, 1, -1)
	}
	day, _ := strconv.Atoi(r.Dia)
	return first.AddDate(0, 0, day-1)
}

// Esperadas son las anotaciones que las reglas esperan hasta hoy (aaaa-mm-dd), por regla y mes.
func Esperadas(reglas []Regla, hoy string) ([]Esperada, error) {
	today, err := time.Parse(time.DateOnly, hoy)
	if err != nil {
		return nil, fmt.Errorf("hoy: %w", err)
	}
	ids := map[string]bool{}
	var expected []Esperada
	for _, rule := range reglas {
		if err := rule.validate(); err != nil {
			return nil, err
		}
		if ids[rule.ID] {
			return nil, fmt.Errorf("regla %s repetida", rule.ID)
		}
		ids[rule.ID] = true
		from, _ := parseMonth(rule.Desde)
		for first := from; ; first = first.AddDate(0, 1, 0) {
			key := first.Format("2006-01")
			if rule.Hasta != "" && key > rule.Hasta {
				break
			}
			date := rule.day(first)
			if date.After(today) {
				break
			}
			importe := rule.Importe
			if exception, ok := rule.Excepciones[key]; ok {
				if exception == nil {
					continue
				}
				importe = *exception
			}
			expected = append(expected, Esperada{Regla: rule.ID, Descripcion: rule.Descripcion, Mes: key,
				Gasto: lroe.GastoSinFactura{FechaOperacion: date.Format(time.DateOnly), Epigrafe: rule.Epigrafe, Concepto: rule.Concepto,
					Linea: 1, Importe: importe}})
		}
	}
	return expected, nil
}

// Existente es un gasto sin factura tal como está en el libro, con su estado en el LROE.
type Existente struct {
	Gasto  lroe.GastoSinFactura
	Estado string
}

// Estados de una esperada frente al libro.
const (
	Cuadra  = "cuadra"
	Falta   = "falta"
	Anulada = "anulada"
	Difiere = "difiere"
)

type Comparada struct {
	Esperada
	Estado     string                `json:"estado"`
	Existente  *lroe.GastoSinFactura `json:"existente,opcional"`
	EstadoLroe string                `json:"estado_lroe"`
}

// Comparar dice de cada esperada si cuadra, falta, está anulada o difiere en importe.
func Comparar(esperadas []Esperada, existentes []Existente) []Comparada {
	index := map[string]Existente{}
	for _, item := range existentes {
		index[item.Gasto.ID()] = item
	}
	result := make([]Comparada, 0, len(esperadas))
	for _, expected := range esperadas {
		compared := Comparada{Esperada: expected, Estado: Falta}
		if found, ok := index[expected.Gasto.ID()]; ok {
			gasto := found.Gasto
			compared.Existente, compared.EstadoLroe = &gasto, found.Estado
			switch {
			case found.Estado == "Anulado":
				compared.Estado = Anulada
			case found.Gasto.Importe != expected.Gasto.Importe:
				compared.Estado = Difiere
			default:
				compared.Estado = Cuadra
			}
		}
		result = append(result, compared)
	}
	return result
}

// Pendientes son las comparadas que no cuadran.
func Pendientes(comparadas []Comparada) []Comparada {
	return slices.DeleteFunc(slices.Clone(comparadas), func(item Comparada) bool { return item.Estado == Cuadra })
}

// Operacion es cómo se lleva una pendiente al LROE: alta si falta, modificación si existe anulada o con otro importe.
func Operacion(item Comparada) string {
	if item.Estado == Falta {
		return lroe.Alta
	}
	return lroe.Modificacion
}
