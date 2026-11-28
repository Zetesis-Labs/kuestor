package declaraciones

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func s(value string) *string { return &value }

func boxes(pairs ...string) *jsonorden.Object {
	object := &jsonorden.Object{}
	for i := 0; i < len(pairs); i += 2 {
		object.Set(pairs[i], pairs[i+1])
	}
	return object
}

func q1() *jsonorden.Object {
	return boxes("07", "21384.00", "08", "4490.64", "23", "4490.64", "24", "171.85", "30", "171.85", "31", "4318.79",
		"32", "100.00", "33", "4318.79", "36", "4318.79", "40", "4318.79", "74", "818.33", "75", "171.85", "76", "171.85", "80", "818.33", "81", "171.85", "82", "171.85")
}

func with(base *jsonorden.Object, pairs ...string) *jsonorden.Object {
	copied := &jsonorden.Object{}
	for _, key := range base.Keys() {
		value, _ := base.Get(key)
		copied.Set(key, value)
	}
	for i := 0; i < len(pairs); i += 2 {
		copied.Set(pairs[i], pairs[i+1])
	}
	return copied
}

func failing(validation *registros.Validation) []string {
	var rules []string
	for _, rule := range validation.Reglas {
		if !rule.Cumple {
			rules = append(rules, rule.Regla)
		}
	}
	return rules
}

func TestClaseSegunEstadoYModelo(t *testing.T) {
	for _, c := range [][3]string{{"BORRADOR NO PRESENTADO", "303", "borrador"}, {"JUSTIFICANTE no segunda declaracion", "036", "justificante"},
		{"historico descargado", "390", "declaracion"}, {"documento adicional", "solicitud", "administrativo"}} {
		if got := CatalogRole(c[0], c[1]); got != c[2] {
			t.Errorf("%v: %s", c, got)
		}
	}
}

func TestRepetidaConElMismoValorYConOtro(t *testing.T) {
	one, two, three := 1, 2, 3
	values := []casillas.Value{{Pagina: one, Casilla: s("24"), Valor: "54.60"}, {Pagina: three, Casilla: s("24"), Valor: "54.60"},
		{Pagina: one, Casilla: s("99"), Valor: "1.00"}, {Pagina: two, Casilla: s("99"), Valor: "2.00"}, {Pagina: one, Valor: "5.00"}}
	got := string(jsonorden.Marshal(DeclaredBoxes(values)))
	want := string(jsonorden.Marshal(boxesWithConflict()))
	if got != want {
		t.Errorf("\n%s\n%s", got, want)
	}
}

func boxesWithConflict() *jsonorden.Object {
	two := 2
	object := boxes("24", "54.60")
	object.Set("99", []registros.BoxConflict{{Valor: "1.00"}, {Pagina: &two, Valor: "2.00"}})
	return object
}

func Test303QueCumpleSusSumas(t *testing.T) {
	validation := Validate(s("303"), q1(), nil)
	if !validation.Cumple || len(validation.Reglas) != 6 {
		t.Errorf("%s", jsonorden.Marshal(validation))
	}
}

func Test303ConUnaCasillaAlteradaFallaEllaYLaQueDependeDeElla(t *testing.T) {
	if got := failing(Validate(s("303"), with(q1(), "31", "4318.70"), nil)); !reflect.DeepEqual(got, []string{"31 = 23 - 30", "33 = (31 + 45) x 32%"}) {
		t.Errorf("%v", got)
	}
}

func TestConflictoPDFNoEligePrimeraLecturaParaComprobar(t *testing.T) {
	d := q1()
	d.Set("31", []registros.BoxConflict{{Valor: "4318.79"}, {Valor: "4318.70"}})
	validacion := Validate(s("303"), d, nil)
	if validacion == nil || len(validacion.Reglas) != 4 || !validacion.Cumple {
		t.Fatalf("conflicto no debe convertirse en resultado aritmético: %+v", validacion)
	}
}

func TestComprobacionDocumental390UsaSumaDelPaquete(t *testing.T) {
	d := boxes("21", "21.00", "48", "21.00", "60", "10.00", "66", "10.00", "95", "11.00", "88", "100.00", "96", "11.00")
	v := Validate(s("390"), d, nil)
	if v == nil || len(v.Reglas) != 4 || len(failing(v)) != 0 {
		t.Fatalf("casillas anuales: %+v", v)
	}
}

func TestCasilla61ConDosLecturasNoValidaSuma66(t *testing.T) {
	d := boxes("60", "10.00", "66", "10.00")
	d.Set("61", []registros.BoxConflict{{Valor: "0.00"}, {Valor: "1.00"}})
	if v := Validate(s("390"), d, nil); v != nil {
		t.Fatalf("la 66 depende de una casilla 61 ambigua: %+v", v)
	}
}

func TestSinActividad(t *testing.T) {
	if !Validate(s("303"), boxes("32", "100.00", "36", "0.00", "37", "X"), &registros.CatalogAmounts{Resultado: s("0.00")}).Cumple {
		t.Error("sin actividad")
	}
}

func TestResultadoDistintoDelCatalogo(t *testing.T) {
	if got := failing(Validate(s("303"), q1(), &registros.CatalogAmounts{Resultado: s("1.00")})); !reflect.DeepEqual(got, []string{"|36| = resultado del catálogo documental"}) {
		t.Errorf("%v", got)
	}
}

func TestModeloSinReglas(t *testing.T) {
	if got := Validate(s("130"), boxes("01", "0.00"), nil); got != nil {
		t.Errorf("%v", got)
	}
}

func document(id, model, period, kind string, casillas *jsonorden.Object) *registros.Document {
	return &registros.Document{ID: id, ModeloCatalogado: s(model), PeriodoCatalogado: s(period), ClaseDocumental: kind,
		BoxesExtraction: &registros.BoxesExtraction{Casillas: casillas}}
}

func fixture() ([]*registros.Document, []*registros.Lroe) {
	documents := []*registros.Document{
		document("borrador", "303", "1T", "borrador", with(q1(), "24", "1.00")),
		document("justificante", "303", "1T", "justificante", q1()),
		document("390", "390", "ANUAL", "declaracion", boxes("24", "22384.00", "25", "4700.64", "48", "4700.64", "66", "197.32",
			"99", "4318.79", "110", "161.85")),
	}
	lroe := []*registros.Lroe{
		{Tipo: "ingreso", EstadoLroe: s("Correcto"), Fecha: "2026-02-01", CamposOrigen: boxes("Importe total", "25.874,64 €",
			"D.Fact.: Sujeta no exenta.Base imponible 1", "21.384,00 €", "D.Fact.: Sujeta no exenta.Cuota impuesto 1", "4.490,64 €")},
		{Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: "2026-03-01", CamposOrigen: boxes("Importe total", "990,18 €",
			"Base imponible 1", "818,33 €", "Cuota IVA soportada 1", "171,85 €", "Cuota IVA deducible 1", "171,85 €")},
		{Tipo: "gasto", EstadoLroe: s("Anulado"), Fecha: "2026-03-01", CamposOrigen: boxes("Importe total", "10,00 €",
			"Base imponible 1", "10,00 €", "Cuota IVA deducible 1", "2,10 €")},
	}
	return documents, lroe
}

func TestEligeElJustificanteYApartaElBorrador(t *testing.T) {
	documents, lroe := fixture()
	first := VatYear(2026, "2026-10-18", documents, lroe, "").Trimestres[0]
	if *first.Declaracion != "justificante" || !reflect.DeepEqual(first.OtrasVersiones, []string{"borrador"}) || first.Estado != "cuadra" ||
		first.Importes.IvaDeducible.Lroe != "171.85" {
		t.Errorf("%s", jsonorden.Marshal(first))
	}
}

func TestElCuartoTrimestreSaleDel390(t *testing.T) {
	documents, lroe := fixture()
	result := VatYear(2026, "2026-10-18", documents, lroe, "")
	fourth := result.Trimestres[3]
	got := []string{*fourth.Declaracion, *fourth.Importes.BaseDevengada.Declarado, *fourth.Importes.CuotaDevengada.Declarado,
		*fourth.Importes.IvaDeducible.Declarado, *result.Anual.IngresadoEn303Casilla99.Declarado390, result.Anual.IngresadoEn303Casilla99.Suma303AIngresar}
	if !reflect.DeepEqual(got, []string{"390", "1000.00", "210.00", "25.47", "4318.79", "4318.79"}) {
		t.Errorf("%v", got)
	}
}

func TestTrimestreSinDeclaracion(t *testing.T) {
	documents, lroe := fixture()
	second := VatYear(2026, "2026-10-18", documents, lroe, "").Trimestres[1]
	if second.Estado != "sin_303" || second.Declaracion != nil {
		t.Errorf("%s", jsonorden.Marshal(second))
	}
}

func TestTiposDeAsistenciaQueDocumentanUnPDF(t *testing.T) {
	for kind, want := range map[string]bool{"documento_original": true, "justificante_presentacion": true,
		"borrador_sin_presentar": true, "criterio": false, "": false} {
		if got := AssistanceDocument(kind); got != want {
			t.Errorf("%q: %v", kind, got)
		}
	}
}

func TestPendientesDeCatalogarSinContarDosVecesLoCatalogadoYDocumentado(t *testing.T) {
	pending, documented := PendingCatalog([]string{"a.pdf", "b.pdf", "c.pdf", "d.pdf"},
		map[string]bool{"a.pdf": true, "b.pdf": true}, map[string]bool{"b.pdf": true, "c.pdf": true})
	if !reflect.DeepEqual(pending, []string{"d.pdf"}) || documented != 1 {
		t.Errorf("%v %d", pending, documented)
	}
}

func TestElSaldoNegativoDeUnTrimestrePasaALaCasilla34DelSiguiente(t *testing.T) {
	documents, lroe := fixture()
	lroe = append(lroe, &registros.Lroe{ID: "c2", Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: "2026-05-01", CamposOrigen: boxes(
		"Importe total", "121,00 €", "Base imponible 1", "100,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", "21,00 €",
		"Cuota IVA deducible 1", "21,00 €")})
	result := VatYear(2026, "2026-10-18", documents, lroe, "")
	second, third := result.Trimestres[1].Simulacion303, result.Trimestres[2].Simulacion303
	if got := boxValue(second, "36"); got != "-21.00" {
		t.Errorf("36 del 2T: %s", got)
	}
	if got := boxValue(third, "34"); got != "21.00" {
		t.Errorf("34 del 3T: %s", got)
	}
	if second.Avisos[0].Codigo != "sin_declaracion" || second.Avisos[0].Gravedad != "alta" {
		t.Errorf("%s", jsonorden.Marshal(second.Avisos))
	}
	if third.Avisos[0].Codigo != "en_curso" || third.Avisos[0].Gravedad != "baja" {
		t.Errorf("el 18/10 el 3T aún está en plazo (hasta el 26/10): %s", jsonorden.Marshal(third.Avisos))
	}
	fourth := result.Trimestres[3].Simulacion303
	if fourth.Avisos[0].Codigo != "compensacion_arrastrada" || result.Trimestres[3].FinTrimestre != "2026-12-31" {
		t.Errorf("%s", jsonorden.Marshal(fourth.Avisos))
	}
	first := result.Trimestres[0].Simulacion303
	for _, difference := range first.Diferencias {
		if difference.Casilla != "98" && difference.Casilla != "99" && difference.Casilla != "100" {
			t.Errorf("%s", jsonorden.Marshal(difference))
		}
	}
	if result.Trimestres[0].CasillasDeclaradas == nil || boxValue(first, "36") != "4318.79" {
		t.Errorf("%s", jsonorden.Marshal(first))
	}
	annual := result.Anual.Simulacion390
	if annual == nil || boxValue(annual, "99") != "4318.79" || boxValue(annual, "110") != "-21.00" || len(annual.Diferencias) == 0 {
		t.Errorf("%s", jsonorden.Marshal(annual))
	}
}

func boxValue(simulation *modelos.Simulacion, code string) string {
	for _, item := range simulation.Casillas {
		if item.Casilla == code {
			return item.Importe
		}
	}
	return ""
}

func TestLaBaseDevengadaRestaLoRectificadoPorSustitucion(t *testing.T) {
	substitution := &registros.Lroe{ID: "r1", Tipo: "ingreso", EstadoLroe: s("Correcto"), Fecha: "2026-06-24", CamposOrigen: boxes(
		"Código rectificativa", "R1 - Factura rectificativa", "Tipo rectificativa", "S - Factura rectificativa por sustitución",
		"Base rectificada", "1.000,00 €", "Cuota rectificada", "210,00 €", "Importe total", "968,00 €",
		"D.Fact.: Sujeta no exenta.Base imponible 1", "800,00 €", "D.Fact.: Sujeta no exenta.Tipo impositivo 1", "21,00 %",
		"D.Fact.: Sujeta no exenta.Cuota impuesto 1", "168,00 €")}
	result := VatYear(2026, "2026-10-18", nil, []*registros.Lroe{substitution}, "")
	if got := result.Trimestres[1].Importes; got.BaseDevengada.Lroe != "-200.00" || got.CuotaDevengada.Lroe != "-42.00" {
		t.Errorf("base %s, cuota %s", got.BaseDevengada.Lroe, got.CuotaDevengada.Lroe)
	}
}

// NF-IVA art. 99.Cuatro y reglas del borrador del 303 (casilla 24): la cuota se soporta al recibir la factura; el
// borrador toma la fecha de recepción, o la de operación si es posterior.
func TestElGastoSeImputaAlTrimestreEnQueSeRecibe(t *testing.T) {
	late := &registros.Lroe{ID: "c1", Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: "2026-05-05", CamposOrigen: boxes(
		"Fecha expedición", "05/05/2026", "Fecha recepción", "06/07/2026", "Fecha operación", "06/07/2026", "Número factura", "A1",
		"Importe total", "169,40 €", "Base imponible 1", "140,00 €", "Tipo impositivo 1", "21,00 %",
		"Cuota IVA soportada 1", "29,40 €", "Cuota IVA deducible 1", "29,40 €")}
	result := VatYear(2026, "2026-10-18", nil, []*registros.Lroe{late}, "")
	if result.Trimestres[1].Importes.IvaDeducible.Lroe != "0.00" || result.Trimestres[2].Importes.IvaDeducible.Lroe != "29.40" {
		t.Errorf("2T %s, 3T %s", result.Trimestres[1].Importes.IvaDeducible.Lroe, result.Trimestres[2].Importes.IvaDeducible.Lroe)
	}
	for _, box := range result.Trimestres[2].Simulacion303.Casillas {
		if box.Casilla == "24" && box.Importe != "29.40" {
			t.Errorf("24 del 3T = %s", box.Importe)
		}
	}
}

func TestFechaDelIVA(t *testing.T) {
	gasto := func(pairs ...string) *registros.Lroe {
		return &registros.Lroe{Tipo: "gasto", Fecha: "2026-05-05", CamposOrigen: boxes(append([]string{"Número factura", "A1"}, pairs...)...)}
	}
	for name, c := range map[string]struct {
		record *registros.Lroe
		want   string
	}{
		"recepción posterior":             {gasto("Fecha recepción", "06/07/2026"), "2026-07-06"},
		"operación posterior a recepción": {gasto("Fecha recepción", "06/05/2026", "Fecha operación", "01/08/2026"), "2026-08-01"},
		"operación anterior":              {gasto("Fecha recepción", "06/05/2026", "Fecha operación", "01/04/2026"), "2026-05-06"},
		"sin recepción":                   {gasto(), "2026-05-05"},
		"gasto sin factura":               {&registros.Lroe{Tipo: "gasto", Fecha: "2026-05-31", CamposOrigen: boxes("Fecha operación", "31/05/2026")}, "2026-05-31"},
		"ingreso":                         {&registros.Lroe{Tipo: "ingreso", Fecha: "2026-05-05", CamposOrigen: boxes("Fecha recepción", "06/07/2026")}, "2026-05-05"},
	} {
		if got := FechaIVA(c.record); got != c.want {
			t.Errorf("%s: %s, se esperaba %s", name, got, c.want)
		}
	}
}

func TestAvisaEnLosDosTrimestresDelGastoRecibidoMasTarde(t *testing.T) {
	late := &registros.Lroe{ID: "c1", Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: "2026-05-05", Numero: s("A1"), CamposOrigen: boxes(
		"Fecha recepción", "06/07/2026", "Número factura", "A1", "Base imponible 1", "140,00 €", "Tipo impositivo 1", "21,00 %",
		"Cuota IVA soportada 1", "29,40 €", "Cuota IVA deducible 1", "29,40 €")}
	result := VatYear(2026, "2026-10-18", nil, []*registros.Lroe{late}, "")
	find := func(q int) *modelos.Aviso {
		for i, aviso := range result.Trimestres[q].Simulacion303.Avisos {
			if aviso.Codigo == "imputado_por_recepcion" {
				return &result.Trimestres[q].Simulacion303.Avisos[i]
			}
		}
		return nil
	}
	issued, received := find(1), find(2)
	if issued == nil || received == nil || issued.Gravedad != "media" || !strings.Contains(issued.Texto, "A1") ||
		!strings.Contains(issued.Texto, "3T") || !strings.Contains(received.Texto, "05/05/2026") || !strings.Contains(received.Texto, "29,40") {
		t.Errorf("2T %+v, 3T %+v", issued, received)
	}
}

// Comparar trata hasta dos céntimos como redondeo; el estado del trimestre tampoco se pone en rojo por uno.
func TestUnCentimoNoPoneElTrimestreEnRojo(t *testing.T) {
	sale := &registros.Lroe{ID: "v1", Tipo: "ingreso", EstadoLroe: s("Correcto"), Fecha: "2025-11-01", CamposOrigen: boxes(
		"Importe total", "1.210,01 €", "D.Fact.: Sujeta no exenta.Base imponible 1", "1.000,00 €",
		"D.Fact.: Sujeta no exenta.Tipo impositivo 1", "21,00 %", "D.Fact.: Sujeta no exenta.Cuota impuesto 1", "210,01 €")}
	annual := document("390", "390", "ANUAL", "declaracion", boxes("24", "1000.00", "25", "210.00", "48", "210.00",
		"66", "0.00", "95", "210.00", "110", "210.00"))
	result := VatYear(2025, "2026-02-01", []*registros.Document{annual}, []*registros.Lroe{sale}, "2025-4T")
	if result.Trimestres[3].Estado != "cuadra" {
		t.Errorf("4T %s: cuota declarada %s, libro %s", result.Trimestres[3].Estado,
			*result.Trimestres[3].Importes.CuotaDevengada.Declarado, result.Trimestres[3].Importes.CuotaDevengada.Lroe)
	}
}

// La regularización anual conserva sus cifras, pero resultados303 cero no acreditan pagos.
func TestEl4TConPagosDesconocidosConservaLaRegularizacionYQuedaPendiente(t *testing.T) {
	purchase := func(id, fecha, cuota string) *registros.Lroe {
		return &registros.Lroe{ID: id, Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: fecha, CamposOrigen: boxes(
			"Base imponible 1", "100,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", cuota, "Cuota IVA deducible 1", cuota)}
	}
	first := document("303-1T", "303", "1T", "declaracion", boxes("07", "0.00", "23", "0.00", "24", "0.00", "30", "0.00", "36", "0.00"))
	annual := document("390", "390", "ANUAL", "declaracion", boxes("48", "0.00", "60", "42.00", "66", "42.00", "95", "-42.00", "110", "-42.00"))
	result := VatYear(2025, "2026-02-01", []*registros.Document{first, annual,
		document("303-2T", "303", "2T", "declaracion", boxes("36", "0.00")),
		document("303-3T", "303", "3T", "declaracion", boxes("36", "0.00"))},
		[]*registros.Lroe{purchase("c1", "2025-02-01", "21,00 €"), purchase("c2", "2025-11-01", "21,00 €")}, "")
	if result.Trimestres[3].Estado != "comparacion_pendiente" {
		t.Errorf("4T %s: deducible declarado %s, libro %s", result.Trimestres[3].Estado,
			*result.Trimestres[3].Importes.IvaDeducible.Declarado, result.Trimestres[3].Importes.IvaDeducible.Lroe)
	}
	if *result.Trimestres[3].Importes.IvaDeducible.Declarado != "42.00" || result.Trimestres[3].Importes.IvaDeducible.Lroe != "21.00" {
		t.Fatal("se perdió la regularización anual")
	}
	if len(result.Anual.Simulacion390.CasillasPropuestas) != 2 {
		t.Fatal("faltan pagos por comprobar")
	}
	if result.Trimestres[0].Estado != "difiere" {
		t.Errorf("el 1T sigue difiriendo de su 303: %s", result.Trimestres[0].Estado)
	}
}

func TestLeeElRegistroYLaFechaDelJustificante(t *testing.T) {
	for text, want := range map[string][2]string{
		"Erregistro zenbakia / Número de registro: G00000000000001E\nAurkezpenaren eguna eta ordua / Fecha y hora de presentación: 28/04/2025 10:00:00": {"G00000000000001E", "2025-04-28 10:00:00"},
		"   Número de registro: G00000000000002E\n   Fecha y hora de presentación: 18-10-2026 11:00:00":                                                 {"G00000000000002E", "2026-10-18 11:00:00"},
		"Modelo 303 sin justificante": {"", ""},
	} {
		registro, fecha := Justificante(text)
		if registro != want[0] || fecha != want[1] {
			t.Errorf("%q: %q %q", text, registro, fecha)
		}
	}
}

func warningCodes(simulation *modelos.Simulacion) []string {
	var result []string
	for _, aviso := range simulation.Avisos {
		result = append(result, aviso.Codigo+":"+aviso.Gravedad)
	}
	return result
}

// Antes del primer periodo de la obligación no hay 303 que pedir, y un trimestre terminado solo está sin declarar
// cuando acaba su plazo (OF 362/2023, art. 3.Dos), ya corrido al día hábil.
func TestElTrimestreSinDeclaracionRespetaElAltaYElPlazo(t *testing.T) {
	result := VatYear(2026, "2026-10-23", nil, nil, "2026-2T")
	if got := warningCodes(result.Trimestres[0].Simulacion303); len(got) != 0 {
		t.Errorf("1T, anterior al alta: %v", got)
	}
	if got := warningCodes(result.Trimestres[1].Simulacion303); !reflect.DeepEqual(got, []string{"sin_declaracion:media"}) {
		t.Errorf("2T, vencido el 27/07/2026 sin registros: %v", got)
	}
	third := result.Trimestres[2].Simulacion303
	if got := warningCodes(third); !reflect.DeepEqual(got, []string{"en_curso:baja"}) || !strings.Contains(third.Avisos[0].Texto, "26/10/2026") {
		t.Errorf("3T, en plazo hasta el 26/10/2026: %v %+v", got, third.Avisos)
	}
	late := VatYear(2026, "2026-10-27", nil, []*registros.Lroe{{ID: "v1", Tipo: "ingreso", EstadoLroe: s("Correcto"), Fecha: "2026-08-01",
		CamposOrigen: boxes("D.Fact.: Sujeta no exenta.Base imponible 1", "100,00 €")}}, "")
	if got := warningCodes(late.Trimestres[2].Simulacion303); len(got) == 0 || got[0] != "sin_declaracion:alta" {
		t.Errorf("3T con ventas y el plazo vencido: %v", got)
	}
	annual := VatYear(2025, "2026-01-20", nil, nil, "")
	for _, aviso := range annual.Anual.Simulacion390.Avisos {
		if aviso.Codigo == "sin_declaracion" {
			t.Errorf("el 390 se presenta hasta el 02/02/2026: %+v", aviso)
		}
	}
}

func TestArrastreDeEjercicioAnteriorSeDescuentaUnaVezEnEl390(t *testing.T) {
	resultado := VatYearConContexto(2026, "2026-12-31", nil, nil, "", ContextoIVA{
		CompensacionAnterior: 12500, FuenteCompensacionAnterior: "390 anterior, casilla 112", CompensacionAnteriorConocida: true,
	})
	if actual := boxValue(resultado.Trimestres[0].Simulacion303, "34"); actual != "125.00" {
		t.Errorf("1T arrastra %s", actual)
	}
	anual := resultado.Anual.Simulacion390
	if boxValue(anual, "97") != "125.00" || boxValue(anual, "110") != "-125.00" {
		t.Errorf("anual: %+v", anual.Casillas)
	}
}

func TestElSaldoAnteriorDesconocidoSoloSeAvisaDondeEntra(t *testing.T) {
	resultado := VatYearConContexto(2026, "2026-12-31", nil, nil, "", ContextoIVA{})
	tiene := func(simulation *modelos.Simulacion) bool {
		for _, aviso := range simulation.Avisos {
			if aviso.Codigo == "saldo_anterior_desconocido" {
				return true
			}
		}
		return false
	}
	if !tiene(resultado.Trimestres[0].Simulacion303) || !resultado.Trimestres[0].Simulacion303.Incompleta {
		t.Error("el 1T es donde entra el saldo del ejercicio anterior")
	}
	for _, trimestre := range resultado.Trimestres[1:] {
		if tiene(trimestre.Simulacion303) {
			t.Errorf("%s: el saldo anterior no entra aquí; si arrastra un 1T incompleto lo dice su propio aviso", trimestre.Trimestre)
		}
	}
	if !tiene(resultado.Anual.Simulacion390) {
		t.Error("el 390 descuenta el saldo anterior en la 97")
	}
}

func TestResumenTrimestralIncluyeAutorrepercusionYRegularizacion(t *testing.T) {
	factura := &registros.Lroe{ID: "intra", Tipo: "gasto", Fecha: "2026-03-01", EstadoLroe: s("Correcto"), CamposOrigen: boxes(
		"Base imponible 1", "1.000,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", "210,00 €", "Cuota IVA deducible 1", "105,00 €",
		"Tipo factura", "F1 - Factura", "Tipo ID Emisor", "02 - NIF-IVA", "ID Emisor", "FR11123456782", "Clave régimen de IVA 1", "09 - Intracomunitarias",
		"Inversión sujeto pasivo 1", "N - No", "Recargo de equivalencia o Régimen simplificado 1", "N - No")}
	resultado := VatYear(2026, "2026-03-31", nil, []*registros.Lroe{factura}, "")
	primero := resultado.Trimestres[0]
	if primero.Importes.BaseDevengada.Lroe != "1000.00" || primero.Importes.CuotaDevengada.Lroe != "210.00" || primero.Importes.IvaDeducible.Lroe != "105.00" {
		t.Errorf("resumen no coincide con casillas: %+v", primero.Importes)
	}
}

func TestAnualSin303PreviosNoAfirmaIngresosCeroAcreditados(t *testing.T) {
	resultado := VatYear(2026, "2027-01-31", nil, nil, "2026-1T")
	if !resultado.Anual.Simulacion390.Incompleta {
		t.Error("faltan los tres resultados declarados que determinan la casilla 99")
	}
	if !strings.Contains(strings.Join(warningCodes(resultado.Anual.Simulacion390), ","), "pagos_303_pendientes") {
		t.Error("falta identificar la evidencia pendiente")
	}
}

func TestUnaDevolucionSolicitadaNoSeArrastraComoCompensacion(t *testing.T) {
	devuelta := document("devolucion", "303", "1T", "justificante", boxes("36", "-100.00", "39", "100.00"))
	resultado := VatYear(2026, "2026-06-30", []*registros.Document{devuelta}, nil, "")
	if actual := boxValue(resultado.Trimestres[1].Simulacion303, "34"); actual != "0.00" {
		t.Errorf("devolución indebidamente arrastrada: %s", actual)
	}
	if !resultado.Anual.Simulacion390.Incompleta {
		t.Error("faltan las devoluciones practicadas para determinar la liquidación anual")
	}
}

func TestCuartoTrimestreNoAfirmaCuadreCuandoElAnualEstaIncompleto(t *testing.T) {
	anual := document("390", "390", "ANUAL", "declaracion", boxes("48", "0.00", "66", "0.00", "99", "0.00", "110", "0.00"))
	resultado := VatYear(2026, "2027-01-31", []*registros.Document{anual}, nil, "2026-1T")
	if resultado.Trimestres[3].Estado == "cuadra" {
		t.Error("el 390 aparenta validar el 4T pese a carecer de 303 previos")
	}
}

func TestPresentadasIncompatiblesNoEligenVigenciaPorOrdenDeArchivo(t *testing.T) {
	for _, modelo := range []string{"303", "390"} {
		t.Run(modelo, func(t *testing.T) {
			periodo, casilla := "1T", "36"
			if modelo == "390" {
				periodo, casilla = "ANUAL", "110"
			}
			docs := []*registros.Document{document("a", modelo, periodo, "justificante", boxes(casilla, "0.00")), document("b", modelo, periodo, "justificante", boxes(casilla, "100.00"))}
			resultado := VatYear(2026, "2027-01-31", docs, nil, "2026-4T")
			simulacion := resultado.Anual.Simulacion390
			if modelo == "303" {
				simulacion = resultado.Trimestres[0].Simulacion303
				siguiente := resultado.Trimestres[1].Simulacion303
				if !siguiente.Incompleta || !strings.Contains(strings.Join(warningCodes(siguiente), ","), "arrastre_incompleto") {
					t.Errorf("el período siguiente oculta el arrastre ambiguo: %+v", siguiente)
				}
			}
			if !simulacion.Incompleta || !strings.Contains(strings.Join(warningCodes(simulacion), ","), "declaracion_ambigua") {
				t.Errorf("vigencia decidida sin evidencia: %+v", simulacion)
			}
		})
	}
}

// Con el 390 presentado, la 99 y la 100 se toman de la propia declaración: el 4T cuadra y la 110 se contrasta.
// Sin la 100 leída no hay cero que valga: el resultado sigue propuesto.
func TestEl4TCuadraSiEl390DeclaraSusIngresosYCuadraConElLibro(t *testing.T) {
	purchase := func(id, fecha, cuota string) *registros.Lroe {
		return &registros.Lroe{ID: id, Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: fecha, CamposOrigen: boxes(
			"Base imponible 1", "100,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", cuota, "Cuota IVA deducible 1", cuota)}
	}
	trimestres := []*registros.Document{
		document("303-1T", "303", "1T", "declaracion", boxes("07", "0.00", "23", "0.00", "24", "21.00", "30", "21.00", "36", "-21.00")),
		document("303-2T", "303", "2T", "declaracion", boxes("36", "0.00")),
		document("303-3T", "303", "3T", "declaracion", boxes("36", "0.00"))}
	libro := []*registros.Lroe{purchase("c1", "2025-02-01", "21,00 €"), purchase("c2", "2025-11-01", "21,00 €")}
	sinCien := document("390", "390", "ANUAL", "declaracion", boxes("48", "0.00", "60", "42.00", "66", "42.00", "95", "-42.00", "99", "0.00", "110", "-42.00"))
	result := VatYear(2025, "2026-02-01", append(trimestres, sinCien), libro, "")
	if result.Trimestres[3].Estado != "comparacion_pendiente" || !slices.Contains(result.Anual.Simulacion390.CasillasPropuestas, "110") {
		t.Fatalf("sin la 100 leída el resultado sigue propuesto: 4T %s, propuestas %v", result.Trimestres[3].Estado, result.Anual.Simulacion390.CasillasPropuestas)
	}
	avisado := false
	for _, aviso := range result.Anual.Simulacion390.Avisos {
		avisado = avisado || aviso.Codigo == "devoluciones_no_leidas"
	}
	if !avisado {
		t.Fatal("una 100 ausente debe avisarse")
	}
	annual := document("390", "390", "ANUAL", "declaracion", boxes("48", "0.00", "60", "42.00", "66", "42.00", "95", "-42.00", "99", "0.00", "100", "0.00", "110", "-42.00"))
	result = VatYear(2025, "2026-02-01", append(trimestres, annual), libro, "")
	if result.Trimestres[3].Estado != "cuadra" {
		t.Fatalf("4T %s con el 390 presentado y la 99 y la 100 declaradas", result.Trimestres[3].Estado)
	}
	for _, aviso := range result.Anual.Simulacion390.Avisos {
		if aviso.Codigo == "devoluciones_no_leidas" {
			t.Fatal("una 100 declarada a cero no es una ausencia")
		}
	}
	if propuestas := result.Anual.Simulacion390.CasillasPropuestas; len(propuestas) != 1 || propuestas[0] != "99" {
		t.Fatalf("solo la 99 queda propuesta: %v", propuestas)
	}
	for _, aviso := range result.Anual.Simulacion390.Avisos {
		if aviso.Codigo == "casilla_difiere" {
			t.Fatalf("la 110 declarada coincide con el libro: %+v", aviso)
		}
	}
	equivocado := document("390", "390", "ANUAL", "declaracion", boxes("48", "0.00", "60", "42.00", "66", "42.00", "95", "-42.00", "99", "10.00", "100", "0.00", "110", "-42.00"))
	result = VatYear(2025, "2026-02-01", append(trimestres, equivocado), libro, "")
	var difiere []string
	for _, aviso := range result.Anual.Simulacion390.Avisos {
		if aviso.Codigo == "casilla_difiere" && aviso.Casilla != nil {
			difiere = append(difiere, *aviso.Casilla)
		}
	}
	if len(difiere) != 1 || difiere[0] != "110" {
		t.Fatalf("una 110 que no resta la 99 declarada debe diferir: %v", difiere)
	}
}

// Dos lecturas distintas de la 99 o de la 100 dejan la comparación del resultado anual pendiente, en cualquier orden.
func TestLaAmbiguedadDeLa99OLa100MantieneElResultadoAnualPendiente(t *testing.T) {
	purchase := func(id, fecha, cuota string) *registros.Lroe {
		return &registros.Lroe{ID: id, Tipo: "gasto", EstadoLroe: s("Correcto"), Fecha: fecha, CamposOrigen: boxes(
			"Base imponible 1", "100,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", cuota, "Cuota IVA deducible 1", cuota)}
	}
	trimestres := []*registros.Document{
		document("303-1T", "303", "1T", "declaracion", boxes("36", "-21.00")),
		document("303-2T", "303", "2T", "declaracion", boxes("36", "0.00")),
		document("303-3T", "303", "3T", "declaracion", boxes("36", "0.00"))}
	libro := []*registros.Lroe{purchase("c1", "2025-02-01", "21,00 €"), purchase("c2", "2025-11-01", "21,00 €")}
	for _, caso := range []struct {
		casilla  string
		lecturas []string
	}{{"99", []string{"0.00", "10.00"}}, {"99", []string{"10.00", "0.00"}}, {"100", []string{"0.00", "10.00"}}, {"100", []string{"10.00", "0.00"}}} {
		anual := boxes("48", "0.00", "60", "42.00", "66", "42.00", "95", "-42.00", "99", "0.00", "100", "0.00", "110", "-42.00")
		var conflicto []registros.BoxConflict
		for _, lectura := range caso.lecturas {
			conflicto = append(conflicto, registros.BoxConflict{Valor: lectura})
		}
		anual.Set(caso.casilla, conflicto)
		result := VatYear(2025, "2026-02-01", append(trimestres, document("390", "390", "ANUAL", "declaracion", anual)), libro, "")
		if result.Trimestres[3].Estado != "comparacion_pendiente" || !slices.Contains(result.Anual.Simulacion390.CasillasPropuestas, "110") {
			t.Fatalf("%s %v: 4T %s, propuestas %v", caso.casilla, caso.lecturas, result.Trimestres[3].Estado, result.Anual.Simulacion390.CasillasPropuestas)
		}
	}
	iguales := boxes("48", "0.00", "60", "42.00", "66", "42.00", "95", "-42.00", "100", "0.00", "110", "-42.00")
	iguales.Set("99", []registros.BoxConflict{{Valor: "0.00"}, {Valor: "0.00"}})
	result := VatYear(2025, "2026-02-01", append(trimestres, document("390", "390", "ANUAL", "declaracion", iguales)), libro, "")
	if result.Trimestres[3].Estado != "cuadra" {
		t.Fatalf("dos lecturas iguales no son contradicción: %s", result.Trimestres[3].Estado)
	}
}
