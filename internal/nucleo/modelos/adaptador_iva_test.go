package modelos

import (
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
	"reflect"
	"testing"
)

func TestDeclaracionDesdeSimulacionConservaCuotasYAnoReal(t *testing.T) {
	s := Simulacion{Modelo: "303", Casillas: []Casilla{{Casilla: "07", Importe: "100.00"}, {Casilla: "08", Importe: "21.01"}, {Casilla: "24", Importe: "5.00"}, {Casilla: "32", Importe: "100.00", Unidad: "porcentaje"}}}
	d, err := Declaracion303DesdeSimulacion(s, 2024, "1T")
	if err != nil {
		t.Fatal(err)
	}
	if d.Ejercicio != 2024 || d.Casillas["08"].Centimos != 2101 || d.Casillas["36"].Centimos != 1601 || len(d.Manuales) != 0 {
		t.Fatalf("declaración alterada: %+v", d)
	}
	s.Casillas[1].Importe = "no consta"
	if _, err = Declaracion303DesdeSimulacion(s, 2024, "1T"); err == nil {
		t.Fatal("acepta importe ausente como cero")
	}
}

func TestDeclaracionAnualConservaEjercicioYPropuestaSinAcreditarPago(t *testing.T) {
	s := Simulacion{Modelo: "390", Casillas: []Casilla{{Casilla: "24", Importe: "100.00"}, {Casilla: "25", Importe: "21.01"}, {Casilla: "60", Importe: "5.00"}, {Casilla: "99", Importe: "10.00"}}}
	d, err := Declaracion390DesdeSimulacion(s, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if d.Ejercicio != 2026 || d.Periodo != "0A" || d.Casillas["110"].Centimos != 601 || len(d.Antecedentes) != 0 || len(d.Manuales) != 0 {
		t.Fatalf("declaración alterada: %+v", d)
	}
}

func TestCicloLibroDeclaracionPreparadaConservaInformacionClasificada(t *testing.T) {
	s := Simular303([]*registros.Lroe{sale("v1", "2026-01-01", "100,00 €", "21,00 %", "21,01 €"), purchase("c1", "2026-01-02", "10,00 €", "21,00 %", "2,11 €", "1,00 €")}, 0, "")
	d, err := Declaracion303DesdeSimulacion(s, 2026, "1T")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"98", "99", "100"} {
		v, _ := amount(s, k)
		if int64(v) != int64(d.Casillas[k].Centimos) {
			t.Fatalf("total %s alterado", k)
		}
	}
	b, err := modelo303.GenerarIntercambio(d)
	if err != nil {
		t.Fatal(err)
	}
	leida, err := modelo303.LeerIntercambio(b)
	if err != nil {
		t.Fatal(err)
	}
	recalculada, err := modelo303.Preparar(leida)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d, recalculada) {
		t.Fatal("el ciclo303 cambia la declaración")
	}
	anual := Simular390([]Simulacion{s}, nil)
	a, err := Declaracion390DesdeSimulacion(anual, 2025)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"190", "191", "192"} {
		v, _ := amount(anual, k)
		if int64(v) != int64(a.Casillas[k].Centimos) {
			t.Fatalf("total %s alterado", k)
		}
	}
	b, err = modelo390.GenerarIntercambio(a)
	if err != nil {
		t.Fatal(err)
	}
	al, err := modelo390.LeerIntercambio(b)
	if err != nil {
		t.Fatal(err)
	}
	ar, err := modelo390.Preparar(al)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, ar) {
		t.Fatal("el ciclo390 cambia la declaración")
	}
}

func TestTotalesDelLibroNoDesglosadosPermanecenVisiblesYBloqueanPreparacion(t *testing.T) {
	trimestre := Simulacion{Modelo: "303", Casillas: []Casilla{{Casilla: "98", Importe: "100.00"}, {Casilla: "99", Importe: "21.00"}, {Casilla: "100", Importe: "10.00"}}}
	if _, err := Declaracion303DesdeSimulacion(trimestre, 2026, "1T"); err == nil {
		t.Fatal("mapper303 pierde totales sin avisar")
	}
	anual := Simular390([]Simulacion{trimestre}, nil)
	if !anual.Incompleta || avisoDe(anual, "informacion_sin_desglosar") == nil {
		t.Fatalf("no señala información no representable: %+v", anual)
	}
	if amounts(anual)["190"] != "100.00" || amounts(anual)["192"] != "10.00" {
		t.Fatal("perdió los totales del libro")
	}
	if _, err := Declaracion390DesdeSimulacion(anual, 2025); err == nil {
		t.Fatal("el mapper público permite pérdida de totales observados")
	}

}

func TestMapperRechazaDuplicadosDesbordamientoYPorcentajesInvalidos(t *testing.T) {
	for _, casillas := range [][]Casilla{
		{{Casilla: "07", Importe: "1.00"}, {Casilla: "07", Importe: "2.00"}},
		{{Casilla: "07", Importe: "92233720368547758.08"}},
		{{Casilla: "32", Importe: "92233720368547758.07", Unidad: "porcentaje"}},
	} {
		if _, err := Declaracion303DesdeSimulacion(Simulacion{Modelo: "303", Casillas: casillas}, 2026, "1T"); err == nil {
			t.Fatalf("acepta datos ambiguos: %+v", casillas)
		}
	}
}

func TestCompararNoConvierteIngresoPropuestoEnDiscrepanciaAcreditada(t *testing.T) {
	anual := Simular390([]Simulacion{Simular303([]*registros.Lroe{sale("v1", "2025-01-01", "100,00 €", "21,00 %", "21,00 €")}, 0, "")}, []string{"21.00"})
	comparada := Comparar(anual, fields("48", "22.00", "99", "0.00", "110", "21.00"))
	for _, k := range []string{"99", "110"} {
		var encontrada bool
		for _, d := range comparada.Diferencias {
			if d.Casilla == k {
				encontrada = true
				if d.Clase != "sin_dato" || d.Diferencia != nil {
					t.Fatalf("propuesta tomada por hecho: %+v", d)
				}
			}
		}
		if !encontrada {
			t.Fatalf("no señala comparación pendiente %s", k)
		}
	}
	var cuota bool
	for _, d := range comparada.Diferencias {
		cuota = cuota || d.Casilla == "48" && d.Diferencia != nil
	}
	if !cuota {
		t.Fatal("dejó de comparar devengo acreditado")
	}
	aviso := avisoDe(comparada, "comparacion_propuesta_pendiente")
	if aviso == nil || aviso.Gravedad != "baja" {
		t.Fatal("falta explicación informativa de los pagos pendientes")
	}
	for _, a := range comparada.Avisos {
		if a.Casilla != nil && (*a.Casilla == "99" || *a.Casilla == "110") && a.Codigo == "casilla_difiere" {
			t.Fatal("generó una discrepancia falsa")
		}
	}

}
