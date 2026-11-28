package recurrentes

import (
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func amount(value string) *string { return &value }

var reta = Regla{ID: "reta", Descripcion: "Cuota de autónomos", Subcapitulo: "2.2", Epigrafe: "276300", Concepto: "64201",
	Importe: "431.37", Periodicidad: "mensual", Dia: "ultimo", Desde: "2026-01"}

func TestUnaReglaMensualEsperaUnGastoPorMesCerradoHastaHoy(t *testing.T) {
	expected, err := Esperadas([]Regla{reta}, "2026-10-21")
	if err != nil {
		t.Fatal(err)
	}
	if len(expected) != 9 {
		t.Fatalf("%d esperadas, se esperaban 9 (enero a septiembre; octubre no ha cerrado): %+v", len(expected), expected)
	}
	first, last := expected[0], expected[8]
	if first.Regla != "reta" || first.Mes != "2026-01" || first.Gasto != (lroe.GastoSinFactura{FechaOperacion: "2026-01-31",
		Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "431.37"}) {
		t.Errorf("primera %+v", first)
	}
	if last.Mes != "2026-09" || last.Gasto.FechaOperacion != "2026-09-30" {
		t.Errorf("última %+v", last)
	}
	for _, item := range expected {
		if item.Gasto.FechaOperacion == "2026-02-28" {
			return
		}
	}
	t.Error("febrero no acaba el 28")
}

func TestElUltimoDiaDelMesCuentaCuandoHoyEsEseDia(t *testing.T) {
	expected, _ := Esperadas([]Regla{reta}, "2026-10-31")
	if len(expected) != 10 {
		t.Errorf("%d esperadas el 31 de octubre", len(expected))
	}
	fixed := reta
	fixed.Dia = "5"
	expected, _ = Esperadas([]Regla{fixed}, "2026-10-04")
	if len(expected) != 9 || expected[8].Gasto.FechaOperacion != "2026-09-05" {
		t.Errorf("día fijo: %d, última %+v", len(expected), expected[len(expected)-1])
	}
}

func TestHastaYExcepcionesAcotanLaRegla(t *testing.T) {
	rule := reta
	rule.Hasta = "2026-03"
	rule.Excepciones = map[string]*string{"2026-02": nil, "2026-03": amount("500.00")}
	expected, err := Esperadas([]Regla{rule}, "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(expected) != 2 || expected[0].Mes != "2026-01" || expected[1].Mes != "2026-03" || expected[1].Gasto.Importe != "500.00" {
		t.Errorf("%+v", expected)
	}
}

func TestRechazaReglasQueNoSePuedenCumplir(t *testing.T) {
	cases := map[string]func(r *Regla){
		"sin id":               func(r *Regla) { r.ID = "" },
		"otro subcapítulo":     func(r *Regla) { r.Subcapitulo = "2.1" },
		"periodicidad":         func(r *Regla) { r.Periodicidad = "semanal" },
		"día 31 fijo":          func(r *Regla) { r.Dia = "31" },
		"desde mal formado":    func(r *Regla) { r.Desde = "2026" },
		"hasta antes":          func(r *Regla) { r.Hasta = "2025-12" },
		"importe con coma":     func(r *Regla) { r.Importe = "431,37" },
		"concepto inventado":   func(r *Regla) { r.Concepto = "1" },
		"excepción mal mes":    func(r *Regla) { r.Excepciones = map[string]*string{"enero": nil} },
		"excepción importe":    func(r *Regla) { r.Excepciones = map[string]*string{"2026-02": amount("x")} },
		"id repetido con otra": func(r *Regla) {},
	}
	for name, change := range cases {
		rule := reta
		change(&rule)
		rules := []Regla{rule}
		if name == "id repetido con otra" {
			rules = append(rules, reta)
		}
		if _, err := Esperadas(rules, "2026-10-21"); err == nil {
			t.Errorf("%s: aceptada", name)
		}
	}
}

func gasto(date, importe string) lroe.GastoSinFactura {
	return lroe.GastoSinFactura{FechaOperacion: date, Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: importe}
}

func TestComparaLoEsperadoConLoQueHayEnElLibro(t *testing.T) {
	expected, _ := Esperadas([]Regla{reta}, "2026-04-30")
	existing := []Existente{
		{Gasto: gasto("2026-01-31", "431.37"), Estado: "Correcto"},
		{Gasto: gasto("2026-02-28", "431.37"), Estado: "Anulado"},
		{Gasto: gasto("2026-03-31", "400.00"), Estado: "Correcto"},
		{Gasto: gasto("2026-12-31", "431.37"), Estado: "Correcto"},
	}
	compared := Comparar(expected, existing)
	states := make([]string, len(compared))
	for i, item := range compared {
		states[i] = item.Mes + ":" + item.Estado
	}
	if got := strings.Join(states, " "); got != "2026-01:cuadra 2026-02:anulada 2026-03:difiere 2026-04:falta" {
		t.Errorf("%s", got)
	}
	if compared[2].Existente == nil || compared[2].Existente.Importe != "400.00" || compared[1].EstadoLroe != "Anulado" {
		t.Errorf("existentes %+v %+v", compared[1], compared[2])
	}
	pending := Pendientes(compared)
	if len(pending) != 3 || Operacion(pending[0]) != lroe.Modificacion || Operacion(pending[1]) != lroe.Modificacion || Operacion(pending[2]) != lroe.Alta {
		t.Errorf("pendientes %+v", pending)
	}
}
