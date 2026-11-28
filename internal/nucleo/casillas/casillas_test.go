package casillas

import (
	"reflect"
	"testing"
)

const (
	data    = 6.3
	printed = 8.4
	label   = 9.7
)

func word(texto string, x, alto float64) Word {
	return Word{Pagina: 1, X: x, Y: 100, Alto: alto, Texto: texto}
}

func at(w Word, y float64, pagina int) Word {
	w.Y, w.Pagina = y, pagina
	return w
}

func height(value float64) *float64 { return &value }

type pair struct{ Box, Value, Kind string }

func pairs(words []Word, h *float64) []pair {
	var found []pair
	for _, v := range PairValues(words, h) {
		box := "-"
		if v.Casilla != nil {
			box = *v.Casilla
		}
		found = append(found, pair{box, v.Valor, v.Tipo})
	}
	return found
}

func expect(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %#v\nwant %#v", got, want)
	}
}

func TestBaseYCuotaDeLaMismaFila(t *testing.T) {
	line := []Word{word("07", 236, printed), word("21.384,00", 339, data), word("21%", 401, label),
		word("08", 430, printed), word("4.490,64", 510, data)}
	expect(t, pairs(line, height(data)), []pair{{"07", "21384.00", "importe"}, {"08", "4490.64", "importe"}})
}

func TestCasillaTrasUnaFormulaCerrada(t *testing.T) {
	line := []Word{word("Total", 59, label), word("cuota", 76, label), word("(", 133, label), word("49", 139, printed),
		word("+", 150, label), word("47", 370, printed), word(")", 381, label), word("23", 430, printed),
		word("4.490,64", 510, data)}
	values := PairValues(line, height(data))
	expect(t, pairs(line, height(data)), []pair{{"23", "4490.64", "importe"}})
	expect(t, *values[0].Concepto, "Total cuota")
}

func TestReferenciaDentroDeFormulaNoEsCasilla(t *testing.T) {
	line := []Word{word("Importe", 179, 7.2), word("(", 337, 8.3), word("5%", 339, 7.2), word("01", 352, 7.2),
		word(")", 362, 8.3), word("5,00", 432, 6.6), word("%", 445, 7.2), word("02", 472, 7.2), word("0,00", 548, 8.9)}
	expect(t, pairs(line, height(8.9)), []pair{{"02", "0.00", "importe"}})
}

func TestCasillasVaciasContiguasNoSeEmparejanEntreSi(t *testing.T) {
	line := []Word{word("Adquisiciones", 59, label), word("17", 300, printed), word("18", 430, printed)}
	expect(t, pairs(line, height(data)), []pair(nil))
}

func TestEnteroConLaLetraDeLosDatos(t *testing.T) {
	line := []Word{word("operaciones", 300, 6.5), word("01", 418, 6.5), word("11", 530, data)}
	expect(t, pairs(line, height(data)), []pair{{"01", "11", "entero"}})
}

func TestPorcentajeImpresoEnElFormularioNoEsDato(t *testing.T) {
	line := []Word{word("15", 236, printed), word("1,75%", 401, label), word("16", 430, printed)}
	expect(t, pairs(line, height(data)), []pair(nil))
}

func TestPorcentajeRellenado(t *testing.T) {
	line := []Word{word("Porcentaje", 59, label), word("32", 340, printed), word("100,00", 379, data), word("%", 410, label)}
	expect(t, pairs(line, height(data)), []pair{{"32", "100.00", "porcentaje"}})
}

func TestImporteConEuroSinCasillaConservaElConcepto(t *testing.T) {
	line := []Word{word("Ventas", 40, label), word("e", 70, label), word("ingresos", 80, label), word("19.470,15€", 475, data)}
	values := PairValues(line, height(data))
	expect(t, len(values), 1)
	expect(t, []any{values[0].Casilla, values[0].Valor, *values[0].Concepto}, []any{(*string)(nil), "19470.15", "Ventas e ingresos"})
}

func TestConceptoSoloDesdeElValorAnterior(t *testing.T) {
	line := []Word{word("Base", 60, label), word("del", 90, label), word("ahorro", 110, label), word("13.747,41", 250, data),
		word("Suma", 330, label), word("deducciones", 360, label), word("3.150,22", 514, data)}
	var concepts []string
	for _, v := range PairValues(line, height(data)) {
		concepts = append(concepts, *v.Concepto)
	}
	expect(t, concepts, []string{"Base del ahorro", "Suma deducciones"})
}

func TestIbanExcluido(t *testing.T) {
	line := []Word{word("Código", 40, label), word("IBAN", 70, label), word("ES15", 200, data), word("3008", 230, data)}
	expect(t, pairs(line, height(data)), []pair(nil))
}

func TestTextoVerticalDelMargenNoParteLaFila(t *testing.T) {
	words := []Word{at(word("Verificación", 16, 37.0), 565.4, 1), at(word("Total", 74, label), 568.7, 1),
		at(word("(", 123, label), 568.7, 1), at(word("24", 129, printed), 569.0, 1), at(word(")", 235, label), 568.7, 1),
		at(word("30", 430, printed), 568.5, 1), at(word("54,60", 525, data), 569.4, 1)}
	expect(t, pairs(words, height(data)), []pair{{"30", "54.60", "importe"}})
}

func TestFilasPorPaginaYAltura(t *testing.T) {
	words := []Word{at(word("a", 10, label), 100, 1), at(word("b", 20, label), 103, 1), at(word("c", 30, label), 110, 1),
		at(word("d", 5, label), 100, 2)}
	var texts [][]string
	for _, row := range Rows(words) {
		var line []string
		for _, w := range row {
			line = append(line, w.Texto)
		}
		texts = append(texts, line)
	}
	expect(t, texts, [][]string{{"a", "b"}, {"c"}, {"d"}})
}

func TestAlturaModalDeLosImportes(t *testing.T) {
	expect(t, *DataHeight([]Word{word("1,00", 0, 6.3), word("2,00", 0, 6.3), word("3,00", 0, 8.9)}), 6.3)
}

func TestSinImportesUsaLasReferenciasLargas(t *testing.T) {
	expect(t, *DataHeight([]Word{word("014581062", 0, 6.3), word("01", 0, 6.5)}), 6.3)
}

func TestSinDatos(t *testing.T) {
	expect(t, DataHeight([]Word{word("Hola", 0, label)}), (*float64)(nil))
}

func TestMediaDeLaFilaConSumaCompensadaComoPython(t *testing.T) {
	expect(t, pythonSum([]float64{0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1}), 1.0)
}
