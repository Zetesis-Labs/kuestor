package modelos

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func s(value string) *string { return &value }

func fields(pairs ...string) *jsonorden.Object {
	object := &jsonorden.Object{}
	for i := 0; i < len(pairs); i += 2 {
		object.Set(pairs[i], pairs[i+1])
	}
	return object
}

func sale(id, date, base, rate, vat string) *registros.Lroe {
	return &registros.Lroe{ID: id, Tipo: "ingreso", EstadoLroe: s("Correcto"), Fecha: date, CamposOrigen: fields(
		"Importe total", "0,00 €", "D.Fact.: Sujeta no exenta.Base imponible 1", base,
		"D.Fact.: Sujeta no exenta.Tipo impositivo 1", rate, "D.Fact.: Sujeta no exenta.Cuota impuesto 1", vat)}
}

func purchase(id, date, base, rate, supported, deductible string) *registros.Lroe {
	return &registros.Lroe{ID: id, Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: date, CamposOrigen: fields(
		"Importe total", "0,00 €", "Base imponible 1", base, "Tipo impositivo 1", rate,
		"Cuota IVA soportada 1", supported, "Cuota IVA deducible 1", deductible)}
}

func amounts(simulation Simulacion) map[string]string {
	result := map[string]string{}
	for _, box := range simulation.Casillas {
		result[box.Casilla] = box.Importe
	}
	return result
}

func codes(warnings []Aviso) []string {
	var result []string
	for _, warning := range warnings {
		result = append(result, warning.Codigo)
	}
	return result
}

// Primer trimestre de 2026: una venta al 21 % y compras al 21 % y al 10 %.
func firstQuarter() []*registros.Lroe {
	return []*registros.Lroe{
		sale("v1", "2026-02-01", "21.384,00 €", "21,00 %", "4.490,64 €"),
		purchase("c1", "2026-03-28", "312,40 €", "21,00 %", "65,60 €", "65,60 €"),
		purchase("c2", "2026-03-14", "497,10 €", "21,00 %", "104,39 €", "104,39 €"),
		purchase("c3", "2026-03-26", "18,60 €", "10,00 %", "1,86 €", "1,86 €"),
		purchase("c4", "2026-01-28", "131,20 €", "0,00 %", "0,00 €", "0,00 €"),
	}
}

func TestRecomponeEl303DesdeElLibro(t *testing.T) {
	simulation := Simular303(firstQuarter(), 0, "")
	got := amounts(simulation)
	want := map[string]string{"07": "21384.00", "08": "4490.64", "23": "4490.64", "24": "171.85", "30": "171.85",
		"31": "4318.79", "32": "100.00", "33": "4318.79", "34": "0.00", "36": "4318.79", "40": "4318.79",
		"98": "828.10", "99": "171.85", "100": "171.85"}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("casilla %s: %s, se esperaba %s", key, got[key], value)
		}
	}
	if _, ok := got["38"]; ok {
		t.Error("un resultado positivo no lleva casilla 38")
	}
	if len(simulation.Avisos) != 0 {
		t.Errorf("%v", codes(simulation.Avisos))
	}
}

func TestCadaCasillaRemiteALosRegistrosQueLaComponen(t *testing.T) {
	simulation := Simular303(firstQuarter(), 0, "")
	for _, box := range simulation.Casillas {
		switch box.Casilla {
		case "07", "08":
			if !reflect.DeepEqual(box.Registros, []string{"v1"}) {
				t.Errorf("%s: %v", box.Casilla, box.Registros)
			}
		case "24":
			if !reflect.DeepEqual(box.Registros, []string{"c1", "c2", "c3", "c4"}) {
				t.Errorf("%s: %v", box.Casilla, box.Registros)
			}
		case "32", "34":
			if box.Registros != nil {
				t.Errorf("%s: %v", box.Casilla, box.Registros)
			}
		}
	}
}

func TestLasRectificativasVanAModificacionDeBases(t *testing.T) {
	rectifying := sale("r1", "2026-06-24", "-480,20 €", "21,00 %", "-100,84 €")
	rectifying.CamposOrigen.Set("Código rectificativa", "R1 - Fact. rectif.")
	simulation := Simular303([]*registros.Lroe{
		sale("v1", "2026-05-01", "6.120,40 €", "21,00 %", "1.285,28 €"), rectifying,
		purchase("c1", "2026-05-05", "510,30 €", "21,00 %", "107,16 €", "107,16 €")}, 0, "")
	got := amounts(simulation)
	for key, value := range map[string]string{"07": "6120.40", "08": "1285.28", "21": "-480.20", "22": "-100.84",
		"23": "1184.44", "36": "1077.28"} {
		if got[key] != value {
			t.Errorf("casilla %s: %s, se esperaba %s", key, got[key], value)
		}
	}
	if !reflect.DeepEqual(codes(simulation.Avisos), []string{"rectificativas"}) {
		t.Errorf("%v", codes(simulation.Avisos))
	}
}

func TestResultadoNegativoYCompensacionDelTrimestreAnterior(t *testing.T) {
	negative := Simular303([]*registros.Lroe{purchase("c1", "2026-08-07", "260,00 €", "21,00 %", "54,60 €", "54,60 €")}, 0, "")
	got := amounts(negative)
	if got["31"] != "-54.60" || got["36"] != "-54.60" || got["38"] != "54.60" {
		t.Errorf("%v", got)
	}
	if _, ok := got["40"]; ok {
		t.Error("un resultado negativo no lleva casilla 40")
	}
	compensated := Simular303([]*registros.Lroe{sale("v1", "2026-09-01", "4.300,00 €", "21,00 %", "903,00 €"),
		purchase("c1", "2026-09-02", "72,50 €", "21,00 %", "15,23 €", "15,23 €")}, 13335, "303 2T")
	got = amounts(compensated)
	if got["33"] != "887.77" || got["34"] != "133.35" || got["36"] != "754.42" || got["40"] != "754.42" {
		t.Errorf("%v", got)
	}
}

func TestAnuladosFueraYDeducibleACeroAvisado(t *testing.T) {
	voided := purchase("c0", "2026-03-01", "10,00 €", "21,00 %", "2,10 €", "2,10 €")
	voided.EstadoLroe = s("Anulado")
	simulation := Simular303([]*registros.Lroe{voided,
		purchase("c1", "2026-05-05", "640,00 €", "21,00 %", "134,40 €", "0,00 €")}, 0, "")
	got := amounts(simulation)
	if got["24"] != "0.00" || got["99"] != "134.40" || got["100"] != "0.00" {
		t.Errorf("%v", got)
	}
	if !reflect.DeepEqual(codes(simulation.Avisos), []string{"deducible_por_debajo_de_soportada", "anulados"}) {
		t.Errorf("%v", codes(simulation.Avisos))
	}
	if !reflect.DeepEqual(simulation.Avisos[1].Registros, []string{"c0"}) {
		t.Errorf("%v", simulation.Avisos[1])
	}
}

func asset(id, reference string) *registros.Lroe {
	return &registros.Lroe{ID: id, Tipo: "bien", EstadoLroe: s("Correcto"), Fecha: "2026-02-01", CamposOrigen: fields("Referencia bien", reference)}
}

func TestRegularizacionesDeBienesAfectanCasilla28Y390SinInvertirSigno(t *testing.T) {
	baja := &registros.Lroe{ID: "baja", Tipo: "bien", EstadoLroe: s("Correcto"), Fecha: "2026-03-20", CamposOrigen: fields("Tipo operación", "Baja", "Referencia bien", "A", "Regularización transmisión/otros", "12,00 €")}
	anual := &registros.Lroe{ID: "anual", Tipo: "bien", EstadoLroe: s("Correcto"), FechaIva: "2026-12-31", CamposOrigen: fields("Tipo operación", "Regularización anual", "Referencia bien", "A", "Regularización anual deducción", "-5,00 €")}
	anulada := &registros.Lroe{ID: "anulada", Tipo: "bien", EstadoLroe: s("Anulado"), Fecha: "2026-03-20", CamposOrigen: fields("Tipo operación", "Baja", "Regularización transmisión/otros", "100,00 €")}
	conErrores := &registros.Lroe{ID: "errores", Tipo: "bien", EstadoLroe: s("AceptadoConErrores"), Fecha: "2026-03-20", CamposOrigen: fields("Tipo operación", "Baja", "Regularización transmisión/otros", "200,00 €")}
	primero := Simular303([]*registros.Lroe{baja, anulada, conErrores}, 0, "")
	cuarto := Simular303([]*registros.Lroe{anual}, 0, "")
	if got := amounts(primero); got["28"] != "12.00" || got["30"] != "12.00" || got["31"] != "-12.00" {
		t.Fatalf("303 primer trimestre: %v", got)
	}
	if got := amounts(cuarto); got["28"] != "-5.00" || got["30"] != "-5.00" || got["31"] != "5.00" {
		t.Fatalf("303 cuarto trimestre: %v", got)
	}
	anual390 := Simular390([]Simulacion{primero, cuarto}, nil)
	if got := amounts(anual390); got["65"] != "7.00" || got["66"] != "7.00" || got["95"] != "-7.00" {
		t.Fatalf("390: %v", got)
	}
}

func purchaseOfAsset(id, base, supported, reference string) *registros.Lroe {
	record := purchase(id, "2026-02-01", base, "21,00 %", supported, supported)
	record.CamposOrigen.Set("Referencia del bien/agrupación 1", reference)
	return record
}

func TestTipoImpositivoSinCasillaVerificadaYBienSinFactura(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{sale("v1", "2026-02-01", "100,00 €", "10,00 %", "10,00 €"), asset("b1", "SIN")}, 0, "")
	got := amounts(simulation)
	if got["05"] != "100.00" || got["06"] != "10.00" || got["23"] != "10.00" {
		t.Errorf("%v", got)
	}
	if !reflect.DeepEqual(codes(simulation.Avisos), []string{"bien_sin_referencia"}) {
		t.Errorf("%v", codes(simulation.Avisos))
	}
}

func TestSoloAvisaDeLosBienesQueLleganATresMilCincoEurosOSinFactura(t *testing.T) {
	small := Simular303([]*registros.Lroe{purchaseOfAsset("c1", "400,00 €", "84,00 €", "PLACA"), asset("b1", "PLACA")}, 0, "")
	if len(small.Avisos) != 0 || amounts(small)["24"] != "84.00" {
		t.Errorf("un bien por debajo de 3.005,06 € es corriente para el IVA: %v %v", codes(small.Avisos), amounts(small))
	}
	rows := []*registros.Lroe{purchaseOfAsset("c2", "3.005,06 €", "631,06 €", "EQUIPO"), asset("b2", "EQUIPO"),
		purchaseOfAsset("c3", "3.005,05 €", "631,06 €", "CASI"), asset("b3", "CASI"), asset("b4", "OTRO")}
	simulation := Simular303(rows, 0, "")
	if !reflect.DeepEqual(codes(simulation.Avisos), []string{"bienes_de_inversion", "bien_sin_referencia"}) {
		t.Fatalf("%v", codes(simulation.Avisos))
	}
	if !reflect.DeepEqual(simulation.Avisos[0].Registros, []string{"b2"}) || !reflect.DeepEqual(simulation.Avisos[1].Registros, []string{"b4"}) {
		t.Errorf("%+v", simulation.Avisos)
	}
	if !strings.Contains(simulation.Avisos[0].Texto, "1 bien de inversión") || !strings.Contains(simulation.Avisos[0].Texto, "van en la 24") ||
		!strings.Contains(simulation.Avisos[1].Texto, "1 bien del 3.1") || simulation.Avisos[1].Gravedad != "baja" {
		t.Errorf("%s / %+v", simulation.Avisos[0].Texto, simulation.Avisos[1])
	}
}

func TestAltaAnualConFechaOriginalAnteriorNoFingeCompraNueva(t *testing.T) {
	continuidad := asset("alta-2025", "PORTATIL-1")
	continuidad.Fecha = "2024-11-03"
	continuidad.EjercicioDerivadoFecha = 2025
	simulacion := Simular303([]*registros.Lroe{continuidad}, 0, "")
	if avisoDe(simulacion, "bien_sin_referencia") != nil || avisoDe(simulacion, "bien_sin_factura") != nil {
		t.Fatalf("un alta anual con fecha original anterior no implica otra compra: %+v", simulacion.Avisos)
	}
}

func markedLine(id, base, mark, reference string) *registros.Lroe {
	record := purchase(id, "2023-12-20", base, "21,00 %", "0,00 €", "0,00 €")
	record.Numero = s(id)
	record.CamposOrigen.Set("Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF 1", mark)
	if reference != "" {
		record.CamposOrigen.Set("Referencia del bien/agrupación 1", reference)
	}
	return record
}

// El bien del 3.1 se busca en las facturas de todo el ejercicio; si su factura no lleva la referencia, solo se puede
// dudar de que sea bien de inversión cuando alguna línea de bien sin referencia llega a 3.005,06 €.
func TestElBienSeBuscaEnLasFacturasDelEjercicio(t *testing.T) {
	invoice := markedLine("c1", "500,00 €", "R - Bien afecto al IRPF", "PLACA")
	invoice.Fecha = "2026-03-30"
	quarter := []*registros.Lroe{asset("b1", "PLACA")}
	if simulation := Simular303(quarter, 0, "", invoice, quarter[0]); len(simulation.Avisos) != 0 {
		t.Errorf("la factura del trimestre anterior vale: %v", codes(simulation.Avisos))
	}
	large := markedLine("c2", "3.200,00 €", "R - Bien afecto al IRPF", "")
	simulation := Simular303([]*registros.Lroe{asset("b2", "RATON")}, 0, "", large)
	if aviso := avisoDe(simulation, "bien_sin_factura"); aviso == nil || aviso.Gravedad != "media" || !strings.Contains(aviso.Texto, "referencia") {
		t.Errorf("con una línea de bien grande sin referencia no se sabe: %+v", simulation.Avisos)
	}
}

// NF-IVA art. 108.Dos.5: por debajo de 3.005,06 € no es bien de inversión; la marca «I» del 2.1 lo contradice.
func TestAvisaDeLaMarcaDeBienDeInversionQueNoCuadraConElUmbral(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{
		markedLine("SL1", "412,30 €", "I - Adquisición de un bien de inversión a efectos del IVA y afecto a la actividad en el IRPF", "SILLA"),
		markedLine("EQ1", "3.200,00 €", "R - Bien afecto al IRPF, pero que no es bien de inversión a efectos del IVA", "EQUIPO"),
		markedLine("OK1", "900,00 €", "R - Bien afecto al IRPF, pero que no es bien de inversión a efectos del IVA", "MESA")}, 0, "")
	var marks []Aviso
	for _, aviso := range simulation.Avisos {
		if aviso.Codigo == "marca_bien_de_inversion" {
			marks = append(marks, aviso)
		}
	}
	if len(marks) != 1 || marks[0].Gravedad != "media" || !strings.Contains(marks[0].Texto, "SL1") || !strings.Contains(marks[0].Texto, "412,30") ||
		!strings.Contains(marks[0].Texto, "EQ1") || strings.Contains(marks[0].Texto, "OK1") || len(marks[0].Registros) != 2 ||
		!reflect.DeepEqual(marks[0].Fondo[:4], []string{"SL1", "1", "I", "412.30"}) {
		t.Errorf("un solo aviso por periodo con las dos líneas: %+v", marks)
	}
}

func TestComparaConLoDeclaradoYAvisaCasillaACasilla(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{sale("v1", "2025-05-01", "1.800,00 €", "21,00 %", "378,00 €"),
		purchase("c1", "2025-05-05", "640,00 €", "21,00 %", "134,40 €", "0,00 €")}, 0, "")
	declared := fields("07", "1800.00", "08", "378.00", "23", "378.00", "24", "90.00", "30", "90.00", "31", "288.00",
		"32", "100.00", "33", "288.00", "36", "288.00", "40", "288.00", "98", "640.00", "99", "90.00", "100", "90.00", "74", "640.00", "75", "134.40", "80", "640.00", "81", "134.40")
	compared := Comparar(simulation, declared)
	var differing []string
	for _, difference := range compared.Diferencias {
		if difference.Diferencia == nil {
			t.Fatalf("sin importe declarado: %+v", difference)
		}
		differing = append(differing, difference.Casilla+"="+*difference.Diferencia)
	}
	want := []string{"24=90.00", "30=90.00", "31=-90.00", "33=-90.00", "36=-90.00", "40=-90.00", "99=-44.40", "100=90.00"}
	if !reflect.DeepEqual(differing, want) {
		t.Errorf("%v", differing)
	}
	if compared.Diferencias[0].Clase != "difiere" || *compared.Diferencias[0].Declarado != "90.00" || compared.Diferencias[0].Simulado != "0.00" {
		t.Errorf("%+v", compared.Diferencias[0])
	}
	var classes []string
	for _, difference := range compared.Diferencias {
		classes = append(classes, difference.Clase)
	}
	if !reflect.DeepEqual(classes, []string{"difiere", "arrastre", "arrastre", "arrastre", "arrastre", "arrastre", "desglose", "arrastre"}) {
		t.Errorf("%v", classes)
	}
	got := codes(compared.Avisos)
	if got[0] != "deducible_por_debajo_de_soportada" || got[1] != "casilla_difiere" || got[2] != "casilla_arrastre" || len(got) != 1+len(want) {
		t.Errorf("%v", got)
	}
	if compared.Avisos[1].Gravedad != "alta" || compared.Avisos[8].Gravedad != "media" || compared.Avisos[8].Codigo != "diferencia_desglose" {
		t.Errorf("la 99 es informativa: %+v %+v", compared.Avisos[1], compared.Avisos[8])
	}
	if !strings.Contains(compared.Avisos[1].Texto, "24") || !strings.Contains(compared.Avisos[1].Texto, "90,00") {
		t.Errorf("%s", compared.Avisos[1].Texto)
	}
	if !reflect.DeepEqual(compared.Avisos[1].Fondo, []string{"90.00", "0.00"}) || !reflect.DeepEqual(compared.Avisos[0].Fondo, []string{"134.40", "0.00"}) {
		t.Errorf("el fondo lleva lo declarado y lo del libro: %v %v", compared.Avisos[1].Fondo, compared.Avisos[0].Fondo)
	}
}

func TestUnaCasillaNoDeclaradaVaEnLaComparacionPendienteYNoComoDiferencia(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{sale("v1", "2025-05-01", "100,00 €", "21,00 %", "21,00 €")}, 0, "")
	compared := Comparar(simulation, fields("07", "100.00"))
	for _, aviso := range compared.Avisos {
		if aviso.Casilla != nil && *aviso.Casilla == "08" {
			t.Errorf("la 08 no se declaró: no es una casilla distinta: %+v", aviso)
		}
	}
	last := compared.Avisos[len(compared.Avisos)-1]
	if last.Codigo != "comparacion_pendiente" || !slices.Contains(last.Fondo, "08") {
		t.Errorf("la 08 queda en la comparación pendiente: %+v", compared.Avisos)
	}
}

func TestUnCentimoEsRedondeo(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{sale("v1", "2025-05-01", "100,00 €", "21,00 %", "21,01 €")}, 0, "")
	compared := Comparar(simulation, fields("07", "100.00", "08", "21.00", "23", "21.00", "31", "21.00", "32", "100.00",
		"33", "21.00", "36", "21.00", "40", "21.00", "24", "0.00", "30", "0.00", "34", "0.00", "98", "0.00", "99", "0.00", "100", "0.00"))
	for _, difference := range compared.Diferencias {
		if difference.Clase != "redondeo" || difference.Diferencia == nil || *difference.Diferencia != "-0.01" {
			t.Errorf("%+v", difference)
		}
	}
	if len(compared.Diferencias) != 6 {
		t.Errorf("%d diferencias", len(compared.Diferencias))
	}
	for _, warning := range compared.Avisos {
		if warning.Codigo != "redondeo" || warning.Gravedad != "baja" {
			t.Errorf("%+v", warning)
		}
	}
}

func TestLaCasillaDeclaradaQueFaltaQuedaPendiente(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{purchase("c1", "2026-08-07", "260,00 €", "21,00 %", "54,60 €", "54,60 €")}, 0, "")
	compared := Comparar(simulation, fields("24", "54.60", "30", "54.60", "31", "-54.60", "32", "100.00", "33", "-54.60",
		"36", "-54.60", "38", "54.60", "98", "260.00", "99", "54.60", "100", "54.60", "74", "260.00", "75", "54.60", "76", "54.60", "80", "260.00", "81", "54.60", "82", "54.60"))
	if len(compared.Diferencias) != 0 {
		t.Errorf("%+v", compared.Diferencias)
	}
	compared = Comparar(simulation, fields("32", "100.00", "36", "0.00", "37", "X"))
	var boxes []string
	for _, difference := range compared.Diferencias {
		boxes = append(boxes, difference.Casilla)
		if difference.Declarado != nil && difference.Casilla != "36" {
			t.Errorf("%+v", difference)
		}
		if difference.Casilla != "36" && (difference.Diferencia != nil || difference.Clase != "sin_dato") {
			t.Errorf("casilla ausente con diferencia calculada: %+v", difference)
		}
	}
	if !reflect.DeepEqual(boxes, []string{"24", "30", "31", "33", "36", "38", "98", "99", "100", "74", "75", "76", "80", "81", "82"}) {
		t.Errorf("%v", boxes)
	}
}

func TestEl390SumaLosCuatroTrimestresYDescuentaLoIngresado(t *testing.T) {
	rectifying := sale("r1", "2025-02-02", "-1.000,00 €", "21,00 %", "-210,00 €")
	rectifying.CamposOrigen.Set("Código rectificativa", "R1 - Fact. rectif.")
	quarters := []Simulacion{
		Simular303([]*registros.Lroe{sale("v1", "2025-02-01", "1.000,00 €", "21,00 %", "210,00 €"), rectifying,
			sale("v1b", "2025-02-03", "1.000,00 €", "21,00 %", "210,00 €")}, 0, ""),
		Simular303([]*registros.Lroe{sale("v2", "2025-05-01", "1.800,00 €", "21,00 %", "378,00 €"),
			purchase("c1", "2025-05-05", "150,00 €", "10,00 %", "15,00 €", "15,00 €"),
			purchase("c2", "2025-05-06", "400,00 €", "21,00 %", "84,00 €", "84,00 €")}, 0, ""),
		Simular303([]*registros.Lroe{purchase("c3", "2025-08-07", "100,00 €", "21,00 %", "21,00 €", "21,00 €")}, 0, ""),
		Simular303([]*registros.Lroe{sale("v3", "2025-11-01", "500,00 €", "21,00 %", "105,00 €")}, 2100, "303 3T"),
	}
	annual := Simular390(quarters, []string{"210.00", "279.00", "-21.00"})
	got := amounts(annual)
	want := map[string]string{"24": "4300.00", "25": "903.00", "44": "-1000.00", "45": "-210.00", "48": "693.00", "60": "120.00", "66": "120.00", "95": "573.00",
		"99": "489.00", "110": "84.00", "163": "150.00", "164": "15.00", "165": "15.00", "166": "500.00", "167": "105.00",
		"168": "105.00", "190": "650.00", "191": "120.00", "192": "120.00", "200": "3300.00"}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("casilla %s: %s, se esperaba %s", key, got[key], value)
		}
	}
	if annual.Modelo != "390" || !reflect.DeepEqual(codes(annual.Avisos), []string{"rectificativas"}) {
		t.Errorf("%s %v", annual.Modelo, codes(annual.Avisos))
	}
}

func avisoDe(simulation Simulacion, code string) *Aviso {
	for i := range simulation.Avisos {
		if simulation.Avisos[i].Codigo == code {
			return &simulation.Avisos[i]
		}
	}
	return nil
}

func substitution(id, base, vat, rectifiedBase, rectifiedVat string) *registros.Lroe {
	record := sale(id, "2026-06-24", base, "21,00 %", vat)
	record.Numero = s(id)
	record.CamposOrigen.Set("Código rectificativa", "R1 - Factura rectificativa: error fundado en derecho")
	record.CamposOrigen.Set("Tipo rectificativa", "S - Factura rectificativa por sustitución")
	record.CamposOrigen.Set("Base rectificada", rectifiedBase)
	record.CamposOrigen.Set("Cuota rectificada", rectifiedVat)
	return record
}

// Gure Gida, ficha 8280, y reglas del borrador del 303 (casillas 21 y 22): en la rectificativa por sustitución la
// modificación es lo nuevo menos lo rectificado.
func TestLaRectificativaPorSustitucionRestaLoRectificado(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{substitution("r1", "800,00 €", "168,00 €", "1.000,00 €", "210,00 €")}, 0, "")
	got := amounts(simulation)
	if got["21"] != "-200.00" || got["22"] != "-42.00" || got["23"] != "-42.00" {
		t.Errorf("21 = %s, 22 = %s, 23 = %s; se esperaba -200,00, -42,00 y -42,00", got["21"], got["22"], got["23"])
	}
	if avisoDe(simulation, "rectificativa_mal_anotada") != nil {
		t.Error("una sustitución con el importe nuevo en positivo está bien anotada")
	}
	if aviso := avisoDe(simulation, "rectificativas"); aviso == nil || !strings.Contains(aviso.Texto, "1 rectificativa resta 200,00 €") {
		t.Errorf("%+v", aviso)
	}
}

// Ficha 8280, opción 2: una factura en negativo como rectificativa por sustitución lleva base y cuota rectificadas a 0.
// Si lleva las dos cosas, Hacienda resta dos veces.
func TestAvisaDeLaSustitucionEnNegativoConBaseRectificada(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{substitution("0001", "-1.000,00 €", "-210,00 €", "1.000,00 €", "210,00 €"),
		sale("v1", "2026-05-02", "1.000,00 €", "21,00 %", "210,00 €")}, 0, "")
	if got := amounts(simulation); got["21"] != "-2000.00" || got["22"] != "-420.00" {
		t.Errorf("21 = %s, 22 = %s: el libro dice lo que lee Hacienda", got["21"], got["22"])
	}
	aviso := avisoDe(simulation, "rectificativa_mal_anotada")
	if aviso == nil || aviso.Gravedad != "alta" || !strings.Contains(aviso.Texto, "0001") || !strings.Contains(aviso.Texto, "-2.000,00") ||
		!strings.Contains(aviso.Texto, "-1.000,00") {
		t.Fatalf("%+v", aviso)
	}
	if !reflect.DeepEqual(aviso.Fondo, []string{"0001", "-1000.00", "1000.00"}) || len(aviso.Registros) != 1 {
		t.Errorf("%+v", aviso)
	}
}

// Reglas del borrador del 303, casillas 50 a 97 (y con ellas 98 a 100): «Cuota soportada o cuota rectificada distinta
// de 0» y tipo de factura F1, F3, F4, F5, F6 o LC; la F2 queda fuera.
func TestLas98y99SinLineasSinCuotaNiFacturasSimplificadas(t *testing.T) {
	ticket := purchase("c1", "2024-06-22", "110,00 €", "21,00 %", "23,10 €", "0,00 €")
	ticket.CamposOrigen.Set("Tipo factura", "F2 - Factura sin identificación del destinatario o de la destinataria")
	simulation := Simular303([]*registros.Lroe{ticket,
		purchase("c2", "2024-06-08", "635,00 €", "21,00 %", "133,35 €", "133,35 €"),
		purchase("c3", "2024-06-15", "230,00 €", "0,00 %", "0,00 €", "0,00 €")}, 0, "")
	got := amounts(simulation)
	if got["98"] != "635.00" || got["99"] != "133.35" || got["100"] != "133.35" || got["24"] != "133.35" {
		t.Errorf("98 = %s, 99 = %s, 100 = %s, 24 = %s", got["98"], got["99"], got["100"], got["24"])
	}
	if len(simulation.GastosPorTipo) != 1 || simulation.GastosPorTipo[0].Tipo != "21" || simulation.GastosPorTipo[0].Base != "635.00" {
		t.Errorf("el desglose por tipo sigue la misma regla: %+v", simulation.GastosPorTipo)
	}
	if avisoDe(simulation, "deducible_por_debajo_de_soportada") != nil {
		t.Error("la F2 no deducible no es IVA soportado que se deje de deducir")
	}
}

// 2024: la 190 difiere en +924,03 € y sus casillas de origen (163, 166) en -150,18 €: no es un arrastre.
func TestArrastreSoloSiLaDiferenciaSaleDeLasDeOrigen(t *testing.T) {
	quarter := Simular303([]*registros.Lroe{
		purchase("c1", "2024-11-01", "244,32 €", "10,00 %", "24,43 €", "24,43 €"),
		purchase("c2", "2024-11-02", "6.481,52 €", "21,00 %", "1.361,10 €", "1.328,73 €")}, 0, "")
	compared := Comparar(Simular390([]Simulacion{quarter}, nil), fields("163", "244.50", "164", "24.45", "165", "24.45",
		"166", "6631.52", "167", "1392.62", "168", "1392.62", "190", "7800.05"))
	classes := map[string]string{}
	for _, difference := range compared.Diferencias {
		classes[difference.Casilla] = difference.Clase
	}
	if classes["190"] != "desglose" || classes["166"] != "desglose" {
		t.Errorf("190 y 166 son informativas: difieren como desglose, no como arrastre: %v", classes)
	}
	same := Comparar(Simular390([]Simulacion{quarter}, nil), fields("163", "244.50", "164", "24.45", "165", "24.45",
		"166", "6631.52", "167", "1392.62", "168", "1392.62", "190", "6876.02"))
	for _, difference := range same.Diferencias {
		if difference.Casilla == "190" && difference.Clase != "arrastre" {
			t.Errorf("si la 190 difiere justo lo que suman 163 y 166, es arrastre: %+v", difference)
		}
	}
}

// Instrucciones del 390: «Modificaciones de bases y cuotas, general, casillas 44 y 45»; reglas del borrador del 390.
func TestEl390LlevaLasRectificativasA44y45(t *testing.T) {
	rectifying := sale("r1", "2026-06-24", "-480,20 €", "21,00 %", "-100,84 €")
	rectifying.CamposOrigen.Set("Código rectificativa", "R1 - Fact. rectif.")
	quarter := Simular303([]*registros.Lroe{sale("v1", "2026-05-01", "6.120,40 €", "21,00 %", "1.285,28 €"), rectifying}, 0, "")
	got := amounts(Simular390([]Simulacion{quarter}, nil))
	if got["24"] != "6120.40" || got["25"] != "1285.28" || got["44"] != "-480.20" || got["45"] != "-100.84" || got["48"] != "1184.44" ||
		got["200"] != "5640.20" {
		t.Errorf("%v", got)
	}
}

// Formulario del 390: «Gastos 160 4% 161 162» y «196 5% 197 198».
func TestEl390TieneCasillasParaLosGastosAlCuatroYAlCinco(t *testing.T) {
	quarter := Simular303([]*registros.Lroe{purchase("c1", "2025-02-01", "100,00 €", "4,00 %", "4,00 €", "4,00 €"),
		purchase("c2", "2025-02-02", "200,00 €", "5,00 %", "10,00 €", "10,00 €")}, 0, "")
	annual := Simular390([]Simulacion{quarter}, nil)
	got := amounts(annual)
	if avisoDe(annual, "tipo_sin_casilla_verificada") != nil || got["160"] != "100.00" || got["162"] != "4.00" || got["196"] != "200.00" ||
		got["198"] != "10.00" {
		t.Errorf("%v %v", got, codes(annual.Avisos))
	}
}

// Modelo 303 de Bizkaia: «03 4% 04» y «05 10% 06» están en el impreso; no hace falta contrastarlas con una declaración.
func TestLasVentasAlCuatroYAlDiezTienenCasillaVerificada(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{sale("v1", "2026-02-01", "100,00 €", "10,00 %", "10,00 €"),
		sale("v2", "2026-02-02", "100,00 €", "4,00 %", "4,00 €")}, 0, "")
	if aviso := avisoDe(simulation, "tipo_sin_casilla_verificada"); aviso != nil {
		t.Errorf("%s", aviso.Texto)
	}
}

func TestLaAdquisicionIntracomunitariaRecomponeDevengoYDeduccion303(t *testing.T) {
	factura := purchase("ue1", "2026-06-15", "1.000,00 €", "21,00 %", "210,00 €", "210,00 €")
	factura.CamposOrigen.Set("Tipo ID Emisor", "02 - NIF-IVA")
	factura.CamposOrigen.Set("ID Emisor", "FR11123456782")
	factura.CamposOrigen.Set("Tipo factura", "F1 - Factura")
	factura.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
	factura.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
	factura.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	simulacion := Simular303([]*registros.Lroe{factura}, 0, "")
	got := amounts(simulacion)
	for clave, esperado := range map[string]string{"17": "1000.00", "18": "210.00", "23": "210.00", "24": "0.00",
		"26": "210.00", "30": "210.00", "31": "0.00", "36": "0.00"} {
		if got[clave] != esperado {
			t.Errorf("casilla %s = %q; esperado %s", clave, got[clave], esperado)
		}
	}
	if aviso := avisoDe(simulacion, "operacion_no_recompuesta"); aviso != nil {
		t.Errorf("adquisición intracomunitaria válida sin recomponer: %+v", aviso)
	}
	anual := amounts(Simular390([]Simulacion{simulacion}, nil))
	for clave, esperado := range map[string]string{"40": "1000.00", "41": "210.00", "48": "210.00", "60": "0.00",
		"63": "210.00", "66": "210.00", "95": "0.00", "110": "0.00"} {
		if anual[clave] != esperado {
			t.Errorf("390, casilla %s = %q; esperado %s", clave, anual[clave], esperado)
		}
	}
}

func TestLaClave09ParcialYAbonoNoSeTratanComoOperacionesInteriores(t *testing.T) {
	parcial := purchase("ue-parcial", "2026-06-15", "1.000,00 €", "21,00 %", "210,00 €", "105,00 €")
	parcial.CamposOrigen.Set("Tipo ID Emisor", "02 - NIF-IVA")
	parcial.CamposOrigen.Set("ID Emisor", "FR11123456782")
	parcial.CamposOrigen.Set("Tipo factura", "F1 - Factura")
	parcial.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
	parcial.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
	parcial.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	abono := purchase("ue-abono", "2026-06-20", "-200,00 €", "21,00 %", "-42,00 €", "-42,00 €")
	abono.CamposOrigen.Set("Tipo ID Emisor", "02 - NIF-IVA")
	abono.CamposOrigen.Set("ID Emisor", "FR11123456782")
	abono.CamposOrigen.Set("Tipo factura", "F1 - Factura")
	abono.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
	abono.CamposOrigen.Set("Código rectificativa", "R1 - Rectificativa")
	abono.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
	abono.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	trimestral := Simular303([]*registros.Lroe{parcial, abono}, 0, "")
	casillas := amounts(trimestral)
	if casillas["24"] != "0.00" || casillas["30"] != "63.00" || casillas["36"] != "105.00" || casillas["26"] != "63.00" {
		t.Errorf("303 intra parcial: %v", casillas)
	}
	if trimestre := avisoDe(trimestral, "operacion_no_recompuesta"); trimestre != nil {
		t.Errorf("operaciones ahora admitidas: %+v", trimestre)
	}
	anual := Simular390([]Simulacion{trimestral}, nil)
	if casillas := amounts(anual); casillas["60"] != "0.00" || casillas["66"] != "63.00" || casillas["110"] != "105.00" {
		t.Errorf("390 intra parcial: %v", casillas)
	}
	if anual.Incompleta {
		t.Error("intra parcial y abono están soportados")
	}
}

// Reglas del borrador del 303, casillas 17 a 20, 25 y 26: lo que va por inversión del sujeto pasivo, con clave 09 o en
// facturas F5 o LC no se recompone y no puede sumarse en silencio a la 24.
func TestAvisaDeLasOperacionesQueNoSeRecomponen(t *testing.T) {
	service := purchase("c1", "2024-11-15", "230,00 €", "21,00 %", "48,30 €", "48,30 €")
	service.Numero = s("K1")
	service.CamposOrigen.Set("Inversión sujeto pasivo 1", "S - Sí")
	imported := purchase("c2", "2024-11-16", "100,00 €", "21,00 %", "21,00 €", "21,00 €")
	imported.Numero = s("DUA1")
	imported.CamposOrigen.Set("Tipo factura", "F5 - Importaciones (DUA)")
	unidentified := purchase("c4", "2024-11-18", "100,00 €", "21,00 %", "21,00 €", "21,00 €")
	unidentified.Numero = s("UE-SIN-ID")
	unidentified.CamposOrigen.Set("Tipo factura", "F1 - Factura")
	unidentified.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
	mixta := purchase("c5", "2024-11-19", "100,00 €", "21,00 %", "21,00 €", "21,00 €")
	mixta.Numero = s("UE-MIXTA")
	mixta.CamposOrigen.Set("Tipo ID Emisor", "02 - NIF-IVA")
	mixta.CamposOrigen.Set("ID Emisor", "FR11123456782")
	mixta.CamposOrigen.Set("Tipo factura", "F1 - Factura")
	mixta.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
	mixta.CamposOrigen.Set("Clave régimen de IVA 2", "01 - Régimen general")
	mixta.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
	mixta.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	simulation := Simular303([]*registros.Lroe{service, imported, unidentified, mixta,
		purchase("c3", "2024-11-17", "10,00 €", "21,00 %", "2,10 €", "2,10 €")}, 0, "")
	aviso := avisoDe(simulation, "operacion_no_recompuesta")
	if aviso == nil || aviso.Gravedad != "alta" || !strings.Contains(aviso.Texto, "K1") || !strings.Contains(aviso.Texto, "DUA1") ||
		!strings.Contains(aviso.Texto, "UE-SIN-ID") || !strings.Contains(aviso.Texto, "UE-MIXTA") ||
		!reflect.DeepEqual(aviso.Registros, []string{"c1", "c2", "c4", "c5"}) {
		t.Errorf("%+v", aviso)
	}
	if anual := avisoDe(Simular390([]Simulacion{simulation}, nil), "operacion_no_recompuesta"); anual == nil ||
		anual.Gravedad != "alta" || !reflect.DeepEqual(anual.Registros, []string{"c1", "c2", "c4", "c5"}) {
		t.Errorf("el 390 no advierte de operaciones sin recomponer: %+v", anual)
	}
}

// Una casilla de liquidación declarada con importe que el libro no recompone tiene que avisar: si no, la comparación
// solo mira lo que Kuestor sabe calcular.
func TestAvisaDeLaCasillaDeclaradaQueNoSeRecompone(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{sale("v1", "2025-05-01", "100,00 €", "21,00 %", "21,00 €")}, 0, "")
	compared := Comparar(simulation, fields("07", "100.00", "08", "21.00", "19", "50.00", "20", "10.50", "23", "31.50", "56", "77.50",
		"28", "0.00"))
	aviso := avisoDe(compared, "casilla_sin_recomponer")
	if aviso == nil || aviso.Gravedad != "alta" || !strings.Contains(aviso.Texto, "19") || !strings.Contains(aviso.Texto, "20") ||
		strings.Contains(aviso.Texto, "56") || strings.Contains(aviso.Texto, "28") {
		t.Errorf("%+v", aviso)
	}
}

// Instrucciones del 303, casilla 32: «porcentaje de tributación correspondiente al Territorio Histórico de Bizkaia»;
// impreso: «Cuota atribuible a Bizkaia (31 + 45) x 32» e «IVA deducible en operaciones interiores».
func TestLosRotulosSonLosDelImpreso(t *testing.T) {
	if concepts["32"] != "Porcentaje de tributación en Bizkaia" || concepts["33"] != "Cuota atribuible a Bizkaia" ||
		concepts["24"] != "IVA deducible en operaciones interiores" || annualConcepts["60"] != "IVA deducible en operaciones interiores" {
		t.Errorf("32 = %q, 33 = %q, 24 = %q, 60 = %q", concepts["32"], concepts["33"], concepts["24"], annualConcepts["60"])
	}
}

// Dos avisos con el mismo código y casilla en un periodo tendrían la misma clave en la cola: van juntos.
func TestDosRectificativasMalAnotadasVanEnUnSoloAviso(t *testing.T) {
	simulation := Simular303([]*registros.Lroe{substitution("0001", "-1.000,00 €", "-210,00 €", "1.000,00 €", "210,00 €"),
		substitution("0002", "-500,00 €", "-105,00 €", "500,00 €", "105,00 €")}, 0, "")
	var found []Aviso
	for _, aviso := range simulation.Avisos {
		if aviso.Codigo == "rectificativa_mal_anotada" {
			found = append(found, aviso)
		}
	}
	if len(found) != 1 || !strings.Contains(found[0].Texto, "0001") || !strings.Contains(found[0].Texto, "0002") ||
		!strings.Contains(found[0].Texto, "-3.000,00") || len(found[0].Registros) != 2 {
		t.Errorf("%+v", found)
	}
}

func TestEl390ConservaVentasDeTodosLosTiposYVolumen(t *testing.T) {
	trimestre := Simular303([]*registros.Lroe{
		sale("v4", "2026-01-01", "100,00 €", "4,00 %", "4,00 €"),
		sale("v10", "2026-01-02", "200,00 €", "10,00 %", "20,00 €"),
		sale("v21", "2026-01-03", "300,00 €", "21,00 %", "63,00 €"),
	}, 0, "")
	anual := amounts(Simular390([]Simulacion{trimestre}, nil))
	for casilla, esperado := range map[string]string{"20": "100.00", "21": "4.00", "22": "200.00", "23": "20.00", "24": "300.00", "25": "63.00", "48": "87.00", "200": "600.00"} {
		if anual[casilla] != esperado {
			t.Errorf("casilla %s = %s, esperado %s", casilla, anual[casilla], esperado)
		}
	}
}

func TestIntracomunitariasConTiposParcialYAbonoConservanSignos(t *testing.T) {
	filas := []*registros.Lroe{
		purchase("reducida", "2026-06-15", "1.000,00 €", "10,00 %", "100,00 €", "50,00 €"),
		purchase("abono", "2026-06-20", "-200,00 €", "10,00 %", "-20,00 €", "-10,00 €"),
	}
	for _, fila := range filas {
		fila.CamposOrigen.Set("Tipo ID Emisor", "02 - NIF-IVA")
		fila.CamposOrigen.Set("ID Emisor", "FR11123456782")
		fila.CamposOrigen.Set("Tipo factura", "F1 - Factura")
		fila.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
		fila.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
		fila.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	}
	filas[1].CamposOrigen.Set("Código rectificativa", "R1 - Rectificativa")
	filas[1].CamposOrigen.Set("Tipo rectificativa", "I - Diferencias")
	trimestre := Simular303(filas, 0, "")
	for casilla, esperado := range map[string]string{"17": "800.00", "18": "80.00", "26": "40.00", "24": "0.00", "36": "40.00"} {
		if actual := amounts(trimestre)[casilla]; actual != esperado {
			t.Errorf("%s = %s, esperado %s", casilla, actual, esperado)
		}
	}
}

func TestInversionEImportacionSeparanDevengoYDeduccion(t *testing.T) {
	servicio := purchase("isp", "2026-06-15", "1.000,00 €", "21,00 %", "210,00 €", "105,00 €")
	aduana := purchase("dua", "2026-06-15", "500,00 €", "10,00 %", "50,00 €", "25,00 €")
	for _, fila := range []*registros.Lroe{servicio, aduana} {
		fila.CamposOrigen.Set("Tipo factura", "F1 - Factura")
		fila.CamposOrigen.Set("Clave régimen de IVA 1", "01 - General")
		fila.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
		fila.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	}
	servicio.CamposOrigen.Set("Inversión sujeto pasivo 1", "S - Sí")
	aduana.CamposOrigen.Set("Tipo factura", "F5 - DUA")
	trimestre := Simular303([]*registros.Lroe{servicio, aduana}, 0, "")
	for casilla, esperado := range map[string]string{"19": "1000.00", "20": "210.00", "24": "105.00", "25": "25.00", "30": "130.00", "36": "80.00"} {
		if actual := amounts(trimestre)[casilla]; actual != esperado {
			t.Errorf("303 %s = %s, esperado %s", casilla, actual, esperado)
		}
	}
	anual := Simular390([]Simulacion{trimestre}, nil)
	for casilla, esperado := range map[string]string{"42": "1000.00", "43": "210.00", "60": "105.00", "62": "25.00", "66": "130.00", "110": "80.00"} {
		if actual := amounts(anual)[casilla]; actual != esperado {
			t.Errorf("390 %s = %s, esperado %s", casilla, actual, esperado)
		}
	}
}

func TestIntracomunitariaParcialDevengaAntesDeRecibirSinAdelantarDeduccion(t *testing.T) {
	factura := purchase("parcial", "2026-03-20", "1.000,00 €", "21,00 %", "210,00 €", "105,00 €")
	factura.CamposOrigen.Set("Fecha operación", "20/03/2026")
	factura.CamposOrigen.Set("Fecha recepción", "02/04/2026")
	factura.CamposOrigen.Set("Tipo ID Emisor", "02 - NIF-IVA")
	factura.CamposOrigen.Set("ID Emisor", "FR11123456782")
	factura.CamposOrigen.Set("Tipo factura", "F1 - Factura")
	factura.CamposOrigen.Set("Clave régimen de IVA 1", "09 - Adquisiciones intracomunitarias")
	factura.CamposOrigen.Set("Inversión sujeto pasivo 1", "N - No")
	factura.CamposOrigen.Set("Recargo de equivalencia o Régimen simplificado 1", "N - No")
	primero := amounts(Simular303Periodo([]*registros.Lroe{factura}, 2026, 1, 0, ""))
	segundo := amounts(Simular303Periodo([]*registros.Lroe{factura}, 2026, 2, 0, ""))
	if primero["18"] != "210.00" || primero["30"] != "0.00" || primero["36"] != "210.00" {
		t.Errorf("devengo 1T: %v", primero)
	}
	if segundo["23"] != "0.00" || segundo["26"] != "105.00" || segundo["36"] != "-105.00" {
		t.Errorf("deducción 2T: %v", segundo)
	}
}

func TestRegimenCajaNoSeLiquidaComoGeneralYElAnualEsIncompleto(t *testing.T) {
	factura := purchase("caja", "2026-06-15", "100,00 €", "21,00 %", "21,00 €", "21,00 €")
	factura.CamposOrigen.Set("Clave régimen de IVA 1", "07 - Criterio de caja")
	trimestre := Simular303([]*registros.Lroe{factura}, 0, "")
	if !trimestre.Incompleta || amounts(trimestre)["30"] != "0.00" {
		t.Errorf("caja liquidada sin pagos: %+v", trimestre)
	}
	aviso := avisoDe(trimestre, "operacion_no_recompuesta")
	if aviso == nil || aviso.Fuente == "" {
		t.Errorf("falta regla oficial: %+v", aviso)
	}
	if anual := Simular390([]Simulacion{trimestre}, nil); !anual.Incompleta {
		t.Error("390 oculta la limitación del trimestre")
	}
}

func TestRectificativaPorConcursoUsaLasCasillasEspecificas(t *testing.T) {
	fila := sale("r2", "2026-06-10", "-100,00 €", "21,00 %", "-21,00 €")
	fila.CamposOrigen.Set("Código rectificativa", "R2 - Concurso")
	trimestre := Simular303([]*registros.Lroe{fila}, 0, "")
	if actual := amounts(trimestre); actual["46"] != "-100.00" || actual["47"] != "-21.00" || actual["22"] != "" || actual["23"] != "-21.00" {
		t.Errorf("rectificación art80: %v", actual)
	}
	if actual := amounts(Simular390([]Simulacion{trimestre}, nil)); actual["46"] != "-100.00" || actual["47"] != "-21.00" || actual["48"] != "-21.00" {
		t.Errorf("390 art80: %v", actual)
	}
}

func TestSustitucionRecibidaRestaLaCuotaRectificada(t *testing.T) {
	factura := purchase("rectifica", "2026-05-01", "800,00 €", "21,00 %", "168,00 €", "168,00 €")
	factura.CamposOrigen.Set("Código rectificativa", "R1 - Error")
	factura.CamposOrigen.Set("Tipo rectificativa", "S - Sustitución")
	factura.CamposOrigen.Set("Base rectificada", "1.000,00 €")
	factura.CamposOrigen.Set("Cuota rectificada", "210,00 €")
	resultado := amounts(Simular303([]*registros.Lroe{factura}, 0, ""))
	for casilla, esperado := range map[string]string{"24": "-42.00", "30": "-42.00", "98": "-200.00", "99": "-42.00", "100": "-42.00", "36": "42.00"} {
		if resultado[casilla] != esperado {
			t.Errorf("%s = %s; esperado %s", casilla, resultado[casilla], esperado)
		}
	}
}

func TestTiposTemporalesSeAgrupanSinDuplicarCasillas(t *testing.T) {
	trimestre := Simular303([]*registros.Lroe{
		sale("cero", "2024-10-01", "100,00 €", "0,00 %", "0,00 €"),
		sale("dos", "2024-10-02", "100,00 €", "2,00 %", "2,00 €"),
		sale("cuatro", "2024-10-03", "100,00 €", "4,00 %", "4,00 €"),
		sale("cinco", "2024-10-04", "100,00 €", "5,00 %", "5,00 €"),
		sale("siete", "2024-10-05", "100,00 €", "7,50 %", "7,50 €"),
	}, 0, "")
	for casilla, esperado := range map[string]string{"48": "100.00", "03": "200.00", "04": "6.00", "110": "100.00", "111": "5.00", "05": "100.00", "06": "7.50", "23": "18.50"} {
		if actual := amounts(trimestre)[casilla]; actual != esperado {
			t.Errorf("%s = %s; esperado %s", casilla, actual, esperado)
		}
	}
	if anual := amounts(Simular390([]Simulacion{trimestre}, nil)); anual["49"] != "100.00" || anual["51"] != "100.00" || anual["52"] != "5.00" || anual["200"] != "500.00" {
		t.Errorf("390: %v", anual)
	}
}

func TestDesgloseDistingueMercanciasServiciosYBienesDeInversion(t *testing.T) {
	mercancia := purchase("mercancia", "2026-02-01", "100,00 €", "21,00 %", "21,00 €", "21,00 €")
	mercancia.CamposOrigen.Set("Concepto 1", "600 - Mercaderías")
	servicio := purchase("servicio", "2026-02-01", "200,00 €", "10,00 %", "20,00 €", "20,00 €")
	servicio.CamposOrigen.Set("Concepto 1", "629 - Otros servicios")
	bien := purchase("bien", "2026-02-01", "4.000,00 €", "21,00 %", "840,00 €", "420,00 €")
	bien.CamposOrigen.Set("Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF 1", "I - Inversión")
	trimestre := Simular303([]*registros.Lroe{mercancia, servicio, bien}, 0, "")
	for casilla, esperado := range map[string]string{"56": "100.00", "57": "21.00", "71": "200.00", "72": "20.00", "89": "4000.00", "90": "840.00", "91": "420.00", "98": "4300.00", "100": "461.00"} {
		if amounts(trimestre)[casilla] != esperado {
			t.Errorf("303 %s = %s, esperado %s", casilla, amounts(trimestre)[casilla], esperado)
		}
	}
	anual := amounts(Simular390([]Simulacion{trimestre}, nil))
	for casilla, esperado := range map[string]string{"148": "100.00", "149": "21.00", "163": "200.00", "164": "20.00", "181": "4000.00", "182": "840.00", "183": "420.00", "190": "4300.00", "192": "461.00"} {
		if anual[casilla] != esperado {
			t.Errorf("390 %s = %s, esperado %s", casilla, anual[casilla], esperado)
		}
	}
}

func TestBienAfectoIRPFSinConceptoVaAlDesgloseDeGastosDel303(t *testing.T) {
	factura := purchase("bien-afecto", "2026-08-07", "100,00 €", "21,00 %", "21,00 €", "10,00 €")
	factura.CamposOrigen.Set("Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF 1",
		"R - Bien afecto al IRPF, pero que no es bien de inversión a efectos del IVA")
	actual := amounts(Simular303([]*registros.Lroe{factura}, 0, ""))
	for casilla, esperado := range map[string]string{
		"74": "100.00", "75": "21.00", "76": "10.00",
		"80": "100.00", "81": "21.00", "82": "10.00",
		"24": "10.00", "30": "10.00", "36": "-10.00",
	} {
		if actual[casilla] != esperado {
			t.Errorf("casilla %s = %s; esperada %s", casilla, actual[casilla], esperado)
		}
	}
	for _, casilla := range []string{"56", "57", "58", "65", "66", "67", "89", "90", "91"} {
		if _, existe := actual[casilla]; existe {
			t.Errorf("casilla %s no corresponde a R sin concepto: %s", casilla, actual[casilla])
		}
	}
}

func TestDeclaracionConProrrataNoPuedeParecerCompleta(t *testing.T) {
	calculado := Simular303(nil, 0, "")
	comparado := Comparar(calculado, fields("32", "100.00", "101", "X", "103", "70.00"))
	if !comparado.Incompleta {
		t.Error("la prorrata declarada requiere cálculo y regularización propios")
	}
	if aviso := avisoDe(comparado, "regimen_no_soportado"); aviso == nil || aviso.Fuente == "" {
		t.Errorf("falta explicar prorrata: %+v", aviso)
	}
}

func TestVentasDesglosadasPorTipoDeOperacionSeLiquidan(t *testing.T) {
	fila := &registros.Lroe{ID: "servicio", Tipo: "ingreso", Fecha: "2026-06-01", EstadoLroe: s("Correcto"), CamposOrigen: fields(
		"D.Prest.Servicios: Sujeta no exenta.Base imponible 1", "100,00 €", "D.Prest.Servicios: Sujeta no exenta.Tipo impositivo 1", "21,00 %", "D.Prest.Servicios: Sujeta no exenta.Cuota impuesto 1", "21,00 €")}
	calculado := Simular303([]*registros.Lroe{fila}, 0, "")
	if amounts(calculado)["08"] != "21.00" || calculado.Incompleta {
		t.Errorf("servicio normal excluido: %+v", calculado)
	}
}

func TestVentaNoSujetaConSuCausaQuedaFueraSinRomperElCalculo(t *testing.T) {
	fila := &registros.Lroe{ID: "localizada", Tipo: "ingreso", Fecha: "2026-06-01", EstadoLroe: s("Correcto"), CamposOrigen: fields(
		"D.Prest.Servicios: No sujeta.Causa no sujeción 1", "RL - No sujeto por reglas de localización",
		"D.Prest.Servicios: No sujeta.Importe 1", "1.800,00 €")}
	calculado := Simular303([]*registros.Lroe{fila}, 0, "")
	if !calculado.Incompleta || avisoDe(calculado, "operacion_no_recompuesta") == nil {
		t.Errorf("la venta no sujeta debe quedar fuera y avisarse: %+v", calculado)
	}
}

func TestSinCalculoNoSePublicanCerosComoCifrasDelLibro(t *testing.T) {
	casillas := []Casilla{{Casilla: "23", Importe: "0.00"}, {Casilla: "24", Importe: "10.00"}, {Casilla: "36", Importe: "0.00"}}
	quedan := sinCasillasCalculadas(casillas, "23", "30", "31", "33", "36")
	if len(quedan) != 1 || quedan[0].Casilla != "24" || len(casillas) != 3 {
		t.Fatalf("%+v (original %+v)", quedan, casillas)
	}
}
