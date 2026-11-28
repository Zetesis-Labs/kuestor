package modelo390

import (
	"strings"
	"testing"
)

func TestAntecedentes390DistinguenResultadoPagadoYSaldo(t *testing.T) {
	periodos := []Antecedente303{
		{Ejercicio: 2025, Periodo: "1T", Resultado: Importe{10000, true}, Ingresado: Importe{6000, true}, Devuelto: Importe{0, true}, SaldoACompensar: Importe{0, true}, Procedencia: Procedencia{"303-1T", "Declaración y pago parcial"}},
		{Ejercicio: 2025, Periodo: "2T", Resultado: Importe{-5000, true}, Ingresado: Importe{0, true}, Devuelto: Importe{1000, true}, SaldoACompensar: Importe{4000, true}, Procedencia: Procedencia{"303-2T", "Declaración y devolución"}},
		{Ejercicio: 2025, Periodo: "3T", Resultado: Importe{-2000, true}, Ingresado: Importe{0, true}, Devuelto: Importe{0, true}, SaldoACompensar: Importe{6000, true}, Procedencia: Procedencia{"303-3T", "Declaración"}},
	}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA"}, Casillas: map[string]Importe{"97": {3000, true}, "115": {2500, true}}}
	r, err := AplicarAntecedentes(d, periodos)
	if err != nil {
		t.Fatal(err)
	}
	if r.Casillas["99"].Centimos != 6000 || r.Casillas["100"].Centimos != 1000 || r.Casillas["97"].Centimos != 3000 || r.Casillas["115"].Centimos != 2500 {
		t.Fatalf("se confundieron hechos: %+v", r.Casillas)
	}
	if len(r.Antecedentes) != 3 || r.Antecedentes[2].SaldoACompensar.Centimos != 6000 {
		t.Fatal("se perdió detalle por período")
	}
	periodos[0].Ingresado.Centimos = 99999
	if r.Antecedentes[0].Ingresado.Centimos != 6000 {
		t.Fatal("antecedentes alias de entrada")
	}
	if _, ok := d.Casillas["99"]; ok {
		t.Fatal("mutó declaración de entrada")
	}
}

func TestAntecedentes390NoInventanPagoNiAceptanPeriodosDuplicados(t *testing.T) {
	d := Declaracion{Ejercicio: 2025}
	a := Antecedente303{Ejercicio: 2025, Periodo: "1T", Resultado: Importe{10000, true}, Procedencia: Procedencia{"303", "Resultado declarado"}}
	if _, err := AplicarAntecedentes(d, []Antecedente303{a}); err == nil {
		t.Fatal("infirió pago del resultado")
	}
	a.Ingresado = Importe{0, true}
	a.Devuelto = Importe{0, true}
	for _, caso := range []struct {
		nombre string
		lista  []Antecedente303
	}{
		{"duplicado", []Antecedente303{a, a}},
		{"solapamiento", []Antecedente303{a, {Ejercicio: 2025, Periodo: "01M", Ingresado: Importe{0, true}, Devuelto: Importe{0, true}, Procedencia: a.Procedencia}}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := AplicarAntecedentes(d, caso.lista); err == nil {
				t.Fatal("aceptó antecedente inválido")
			}
		})
	}
	a.Ingresado = Importe{-1, true}
	if _, err := AplicarAntecedentes(d, []Antecedente303{a}); err == nil {
		t.Fatal("aceptó ingreso negativo")
	}
}

func TestAntecedentes390Rechazan4TYMezclaDePeriodicidades(t *testing.T) {
	antecedente := func(periodo string) Antecedente303 {
		return Antecedente303{Ejercicio: 2025, Periodo: periodo, Ingresado: Importe{0, true}, Devuelto: Importe{0, true}, Procedencia: Procedencia{"303-" + periodo, "Declaración"}}
	}
	codigos := func(lista []Antecedente303) map[string]bool {
		r := map[string]bool{}
		for _, incidencia := range validarAntecedentes(2025, lista) {
			r[incidencia.Codigo] = true
		}
		return r
	}
	if c := codigos([]Antecedente303{antecedente("1T"), antecedente("2T"), antecedente("3T"), antecedente("4T")}); !c["antecedente_periodo"] {
		t.Fatalf("aceptó un 303 de 4T, que en Bizkaia se liquida en el propio 390: %v", c)
	}
	if _, err := AplicarAntecedentes(Declaracion{Ejercicio: 2025}, []Antecedente303{antecedente("4T")}); err == nil || !strings.Contains(err.Error(), "MT_SIN4T") {
		t.Fatalf("la incidencia del 4T no nombra el catálogo: %v", err)
	}
	if c := codigos([]Antecedente303{antecedente("1T"), antecedente("04M")}); !c["antecedente_periodicidad"] || c["antecedente_solapado"] {
		t.Fatalf("no detectó la mezcla de 303 trimestrales y mensuales: %v", c)
	}
	for nombre, lista := range map[string][]Antecedente303{
		"trimestrales completos":  {antecedente("1T"), antecedente("2T"), antecedente("3T")},
		"alta a mitad de año":     {antecedente("2T"), antecedente("3T")},
		"mensuales con huecos":    {antecedente("01M"), antecedente("03M"), antecedente("11M")},
		"un solo período mensual": {antecedente("12M")},
	} {
		if c := codigos(lista); len(c) != 0 {
			t.Fatalf("%s: rechazó antecedentes válidos: %v", nombre, c)
		}
	}
}
