// Package modelos recompone los modelos de IVA de Bizkaia (303 por trimestre y 390 anual) a partir de las filas
// del LROE, casilla a casilla y con los registros que componen cada una, y los compara con lo declarado.
package modelos

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

const Criterio = "Alcance: cálculo propuesto de régimen general trimestral, tributación íntegra en Bizkaia, sobre registros Correcto. " +
	"Ventas sujetas no exentas al 0, 4, 5, 10 y 21 %; los tipos transitorios 2 y 7,5 % se agrupan con 4 y 10 %. " +
	"Las rectificaciones emitidas generales van en 21/22 (390:44/45); concurso e incobrables en 46/47. La sustitución resta lo rectificado. " +
	"La clave 09 con NIF-IVA va en 17/18 y 26 (390:40/41 y63), con cuotas registradas, deducción parcial y abonos. La inversión del sujeto pasivo admitida va en 19/20 y24 (390:42/43 y60); F5/LC en25 (390:62). " +
	"En intracomunitarias e inversión, si la deducción es íntegra, el devengo sigue recepción/operación; en otro caso sigue operación o expedición. La deducción sigue recepción o la operación posterior. " +
	"Compras, gastos y bienes se desglosan según concepto IRPF y marca I de cada línea. Las simplificadas no entran en la información soportada. Las regularizaciones 3.3/3.4 conservan su signo en28 y65. " +
	"El 303 arrastra compensación del período previo; el saldo inicial documentado procede del390 anterior. El390 suma el ejercicio, resta ese saldo una vez en97 y los resultados positivos de los303 presentados en99. Una devolución solicitada no se arrastra como compensación. " +
	"La casilla200 recoge operaciones en régimen general, no acredita por sí sola el volumen total del artículo121. Criterio de caja, cálculo de prorrata, regímenes especiales, operaciones exentas/no sujetas, recargos y datos insuficientes requieren revisión; incompleta identifica las limitaciones detectadas. " +
	"El cálculo no acredita cobertura documental exhaustiva, situación censal, pago ni presentación. Hasta dos céntimos se clasifican como redondeo."

// Casilla es una casilla recompuesta; Unidad es «porcentaje» en las de porcentaje de tributación y vacía en las de
// importe en euros.
type Casilla struct {
	Casilla   string   `json:"casilla"`
	Concepto  string   `json:"concepto"`
	Importe   string   `json:"importe"`
	Unidad    string   `json:"unidad,opcional"`
	Registros []string `json:"registros,opcional"`
}

func cifra(casilla Casilla, value importes.Cents) string {
	if casilla.Unidad == "porcentaje" {
		return euros(value) + " %"
	}
	return euros(value) + " €"
}

type Diferencia struct {
	Casilla    string  `json:"casilla"`
	Concepto   string  `json:"concepto"`
	Simulado   string  `json:"simulado"`
	Declarado  *string `json:"declarado"`
	Diferencia *string `json:"diferencia"`
	Clase      string  `json:"clase"`
}

// Aviso es una observación sobre un modelo recompuesto. Fondo son las cifras o referencias que el aviso afirma: lo que
// el titular juzga al tratarlo, sin el texto con que se explica.
type Aviso struct {
	Fuente           string   `json:"fuente,omitempty"`
	Codigo           string   `json:"codigo"`
	Gravedad         string   `json:"gravedad"`
	Impacto          string   `json:"impacto,omitempty"`
	GrupoComparacion string   `json:"grupo_comparacion,omitempty"`
	Texto            string   `json:"texto"`
	Casilla          *string  `json:"casilla,opcional"`
	Registros        []string `json:"registros,opcional"`
	Fondo            []string `json:"fondo,opcional"`
}

type GastosPorTipo struct {
	Tipo      string   `json:"tipo"`
	Base      string   `json:"base"`
	Soportada string   `json:"soportada"`
	Deducible string   `json:"deducible"`
	Registros []string `json:"registros"`
}

type Simulacion struct {
	CasillasPropuestas []string        `json:"casillas_propuestas,omitempty"`
	Incompleta         bool            `json:"incompleta"`
	Modelo             string          `json:"modelo"`
	Casillas           []Casilla       `json:"casillas"`
	GastosPorTipo      []GastosPorTipo `json:"gastos_por_tipo"`
	Diferencias        []Diferencia    `json:"diferencias"`
	Avisos             []Aviso         `json:"avisos"`
}

// Redondeo es la diferencia que se tiene por redondeo y no por error: la cuota del impreso sale de la base total y la
// del libro, factura a factura.
const Redondeo = importes.Cents(2)

type rateBoxes struct{ base, quota string }

var (
	salesBoxes = map[string]rateBoxes{"0": {"48", "49"}, "5": {"110", "111"}, "21": {"07", "08"}, "10": {"05", "06"}, "4": {"03", "04"}}
	rateOrder  = []string{"0", "4", "5", "10", "21"}
	lineIndex  = regexp.MustCompile(` (\d+)$`)
	umbralBien = importes.Cents(300506)
	concepts   = map[string]string{
		"48": "Base imponible al 0 %", "49": "Cuota devengada al 0 %", "110": "Base imponible al 5 %", "111": "Cuota devengada al 5 %",
		"03": "Base imponible al 4 %", "04": "Cuota devengada al 4 %", "05": "Base imponible al 10 %",
		"06": "Cuota devengada al 10 %", "07": "Base imponible al 21 %", "08": "Cuota devengada al 21 %",
		"21": "Modificación de bases (rectificativas)", "22": "Modificación de cuotas (rectificativas)",
		"17": "Adquisiciones intracomunitarias: base imponible", "18": "Adquisiciones intracomunitarias: cuota",
		"19": "Inversión del sujeto pasivo: base imponible", "20": "Inversión del sujeto pasivo: cuota", "25": "IVA deducible importaciones",
		"46": "Modificación de bases por concurso o créditos incobrables", "47": "Modificación de cuotas por concurso o créditos incobrables",
		"23": "Total cuota devengada", "24": "IVA deducible en operaciones interiores",
		"26": "IVA deducible en adquisiciones intracomunitarias", "28": "Regularización de deducciones por bienes de inversión", "30": "Total a deducir",
		"31": "Diferencia (23 - 30)", "32": "Porcentaje de tributación en Bizkaia", "33": "Cuota atribuible a Bizkaia",
		"34": "Cuotas a compensar de períodos anteriores", "36": "Resultado de la liquidación",
		"38": "A compensar", "40": "A ingresar", "98": "Base imponible soportada", "99": "Cuota soportada",
		"100": "Cuota deducible",
	}
	upstream = map[string]map[string]int64{
		"23": {"49": 1, "111": 1, "04": 1, "06": 1, "08": 1, "18": 1, "20": 1, "22": 1, "47": 1},
		"30": {"24": 1, "25": 1, "26": 1, "28": 1}, "31": {"23": 1, "30": -1}, "33": {"31": 1}, "36": {"33": 1, "34": -1}, "38": {"36": 0}, "40": {"36": 0},
		"100": {"24": 1, "25": 1, "26": 1}, "48": {"50": 1, "52": 1, "21": 1, "23": 1, "25": 1, "41": 1, "43": 1, "45": 1, "47": 1}, "66": {"60": 1, "62": 1, "63": 1, "65": 1}, "95": {"48": 1, "66": -1}, "96": {"95": 1}, "98": {"96": 1, "97": -1}, "110": {"98": 1, "99": -1},
		"190": {"160": 1, "163": 1, "166": 1, "196": 1}, "191": {"161": 1, "164": 1, "167": 1, "197": 1},
		"192": {"162": 1, "165": 1, "168": 1, "198": 1},
	}
	informative = map[string]map[string]bool{
		"303": {"98": true, "99": true, "100": true},
		"390": {"190": true, "191": true, "192": true, "200": true},
	}
	// liquidation son las casillas de base, cuota y deducción de cada modelo; una declarada con importe que el libro no
	// recompone tiene que avisar.
	liquidation = map[string][]string{
		"303": {"03", "04", "05", "06", "07", "08", "09", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21",
			"22", "25", "26", "27", "28", "29", "35", "44", "46", "47", "48", "49", "110", "111"},
		"390": {"20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31", "32", "33", "34", "35", "36", "37", "38",
			"39", "40", "41", "42", "43", "44", "45", "46", "47", "51", "52", "55", "56", "57", "58", "61", "62", "63", "64", "65"},
	}
	annualConcepts = map[string]string{
		"49": "Base imponible al 0 %", "50": "Cuota devengada al 0 %", "51": "Base imponible al 5 %", "52": "Cuota devengada al 5 %",
		"46": "Modificación de bases por concurso o créditos incobrables", "47": "Modificación de cuotas por concurso o créditos incobrables",
		"42": "Inversión del sujeto pasivo: base imponible", "43": "Inversión del sujeto pasivo: cuota", "62": "IVA deducible importaciones",
		"20": "Base imponible al 4 %", "21": "Cuota devengada al 4 %", "22": "Base imponible al 10 %", "23": "Cuota devengada al 10 %",
		"24": "Base imponible al 21 %", "25": "Cuota devengada al 21 %",
		"40": "Adquisiciones intracomunitarias: base imponible", "41": "Adquisiciones intracomunitarias: cuota",
		"44": "Modificación de bases (rectificativas)",
		"45": "Modificación de cuotas (rectificativas)", "48": "Total cuota devengada",
		"160": "Base soportada al 4 %", "161": "Cuota soportada al 4 %", "162": "Cuota deducible al 4 %",
		"196": "Base soportada al 5 %", "197": "Cuota soportada al 5 %", "198": "Cuota deducible al 5 %",
		"60": "IVA deducible en operaciones interiores", "63": "IVA deducible en adquisiciones intracomunitarias", "65": "Regularización de deducciones por bienes de inversión",
		"66": "Total a deducir", "95": "Diferencia (48 - 66)",
		"99": "Ingresado en los 303 del ejercicio", "110": "Resultado de la liquidación anual",
		"163": "Base soportada al 10 %", "164": "Cuota soportada al 10 %", "165": "Cuota deducible al 10 %",
		"166": "Base soportada al 21 %", "167": "Cuota soportada al 21 %", "168": "Cuota deducible al 21 %",
		"190": "Total base soportada", "191": "Total cuota soportada", "192": "Total cuota deducible",
		"200": "Operaciones en régimen general",
		"88":  "Porcentaje de tributación en Bizkaia", "96": "Cuota atribuible a Bizkaia", "97": "Cuotas a compensar de ejercicios anteriores", "98": "Diferencia (96 - 97)",
	}
)

type line struct {
	rate, index                 string
	base, supported, deductible importes.Cents
}

type sum struct {
	amount  importes.Cents
	records []string
}

func (s *sum) add(amount importes.Cents, id string) {
	s.amount += amount
	if id != "" && !slices.Contains(s.records, id) {
		s.records = append(s.records, id)
	}
}

func field(record *registros.Lroe, key string) string {
	if record.CamposOrigen == nil {
		return ""
	}
	value, _ := record.CamposOrigen.Get(key)
	text, _ := value.(string)
	return text
}

func money(record *registros.Lroe, key string) importes.Cents {
	return importes.Of(importes.SpanishMoney(field(record, key)))
}

func rate(text string) string {
	text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "%"))
	text = strings.ReplaceAll(text, ",", ".")
	if dot := strings.Index(text, "."); dot >= 0 {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
		if text == "" {
			text = "0"
		}
	}
	return text
}

// bienes da, por referencia de bien, la base de las líneas de la factura que la llevan.
func bienes(record *registros.Lroe) map[string]importes.Cents {
	result := map[string]importes.Cents{}
	if record.CamposOrigen == nil {
		return result
	}
	for _, key := range record.CamposOrigen.Keys() {
		index := lineIndex.FindStringSubmatch(key)
		if index == nil || !strings.HasPrefix(key, "Referencia del bien/agrupación ") {
			continue
		}
		if reference := strings.TrimSpace(field(record, key)); reference != "" {
			result[reference] += money(record, "Base imponible "+index[1])
		}
	}
	return result
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// lines separa las líneas de IVA de una fila (base 1, base 2…) con su tipo y sus cuotas.
func lines(record *registros.Lroe) []line {
	prefix, quota := "", "Cuota IVA soportada"
	if record.Tipo == "ingreso" {
		prefix, quota = "D.Fact.: Sujeta no exenta.", "D.Fact.: Sujeta no exenta.Cuota impuesto"
	}
	var result []line
	if record.CamposOrigen == nil {
		return result
	}
	for _, key := range record.CamposOrigen.Keys() {
		if record.Tipo == "ingreso" {
			indice := strings.Index(key, ": Sujeta no exenta.Base imponible ")
			if indice < 0 {
				continue
			}
			prefix = key[:indice] + ": Sujeta no exenta."
			quota = prefix + "Cuota impuesto"
		}
		if !strings.HasPrefix(key, prefix+"Base imponible ") {
			continue
		}
		index := lineIndex.FindStringSubmatch(key)
		if index == nil {
			continue
		}
		item := line{index: index[1], rate: rate(field(record, prefix+"Tipo impositivo "+index[1])), base: money(record, key),
			supported: money(record, quota+" "+index[1])}
		if item.rate == "" && item.base != 0 {
			item.rate = fmt.Sprint((int64(item.supported)*200/int64(item.base) + 1) / 2)
		}
		if record.Tipo == "gasto" {
			item.deductible = money(record, "Cuota IVA deducible "+index[1])
		} else {
			item.deductible = item.supported
		}
		result = append(result, item)
	}
	if record.Tipo == "gasto" && Sustitucion(record) {
		base, cuota := Rectificado(record)
		if base != 0 || cuota != 0 {
			tipo := "OT"
			if base != 0 {
				for _, candidato := range []struct {
					texto      string
					porcentaje int64
				}{{"0", 0}, {"4", 4}, {"5", 5}, {"10", 10}, {"21", 21}} {
					diferencia := int64(cuota)*100 - int64(base)*candidato.porcentaje
					if diferencia < 0 {
						diferencia = -diferencia
					}
					if diferencia*10 <= int64(base.Abs()) {
						tipo = candidato.texto
						break
					}
				}
			}
			result = append(result, line{index: "1", rate: tipo, base: -base, supported: -cuota, deductible: -cuota})
		}
	}
	return result
}

// Computa dice si una anotación cuenta en el IVA y en los modelos: está correcta en el LROE y no es una factura emitida
// en sustitución de una simplificada.
func Computa(record *registros.Lroe) bool {
	return correct(record)
}

func correct(record *registros.Lroe) bool {
	return record.EstadoLroe != nil && *record.EstadoLroe == "Correcto" && codigo(field(record, "Fact. emitida en sustitución de fact. simplificada")) != "S"
}

func rectifying(record *registros.Lroe) bool {
	return field(record, "Código rectificativa") != ""
}

// Sustitucion dice si una rectificativa emitida lo es por sustitución: lleva el importe nuevo y, en «Base rectificada»
// y «Cuota rectificada», lo que sustituye.
func Sustitucion(record *registros.Lroe) bool {
	return rectifying(record) && strings.HasPrefix(strings.TrimSpace(field(record, "Tipo rectificativa")), "S")
}

// Rectificado da la base y la cuota rectificadas de una rectificativa por sustitución (cero en las demás).
func Rectificado(record *registros.Lroe) (importes.Cents, importes.Cents) {
	if !Sustitucion(record) {
		return 0, 0
	}
	return money(record, "Base rectificada"), money(record, "Cuota rectificada")
}

func intra(record *registros.Lroe) bool {
	if record.CamposOrigen == nil {
		return false
	}
	kind := strings.TrimSpace(field(record, "Tipo factura"))
	if !strings.HasPrefix(field(record, "Tipo ID Emisor"), "02") || strings.TrimSpace(field(record, "ID Emisor")) == "" ||
		!slices.Contains([]string{"F1", "F3", "F4", "F6"}, codigo(kind)) {
		return false
	}
	claves := 0
	for _, key := range record.CamposOrigen.Keys() {
		value := strings.TrimSpace(field(record, key))
		switch {
		case strings.HasPrefix(key, "Clave régimen de IVA "):
			claves++
			codigo, _, _ := strings.Cut(value, "-")
			if strings.TrimSpace(codigo) != "09" {
				return false
			}
		case strings.HasPrefix(key, "Inversión sujeto pasivo ") && strings.HasPrefix(value, "S"):
			return false
		case strings.HasPrefix(key, "Recargo de equivalencia o Régimen simplificado ") && strings.HasPrefix(value, "S"):
			return false
		}
	}
	if claves != 1 {
		return false
	}
	items := lines(record)
	if len(items) == 0 {
		return false
	}
	for _, item := range items {
		if item.deductible.Abs() > item.supported.Abs() || (item.deductible != 0 && (item.deductible < 0) != (item.supported < 0)) ||
			!strings.HasPrefix(field(record, "Inversión sujeto pasivo "+item.index), "N") ||
			!strings.HasPrefix(field(record, "Recargo de equivalencia o Régimen simplificado "+item.index), "N") {
			return false
		}
	}
	return true
}

func clave09(record *registros.Lroe) bool {
	if record.CamposOrigen == nil {
		return false
	}
	for _, key := range record.CamposOrigen.Keys() {
		if strings.HasPrefix(key, "Clave régimen de IVA ") {
			codigo, _, _ := strings.Cut(field(record, key), "-")
			if strings.TrimSpace(codigo) == "09" {
				return true
			}
		}
	}
	return false
}

// unsupported dice si una factura recibida lleva algo que el 303 recompuesto no sabe llevar a su casilla: inversión
// del sujeto pasivo, clave 09 no identificada como adquisición intracomunitaria válida o factura F5 o LC.
func unsupported(record *registros.Lroe) bool {
	if regimenNoAdmitido(record) {
		return true
	}
	if codigo(field(record, "Código rectificativa")) == "R2" || codigo(field(record, "Código rectificativa")) == "R3" {
		return true
	}
	if codigo(field(record, "Tipo factura")) == "F2" {
		for _, item := range lines(record) {
			if item.deductible != 0 {
				return true
			}
		}
	}
	if intra(record) || importacion(record) || inversion(record) {
		return false
	}
	kind := strings.TrimSpace(field(record, "Tipo factura"))
	if strings.HasPrefix(kind, "F5") || strings.HasPrefix(kind, "LC") {
		return true
	}
	for _, key := range record.CamposOrigen.Keys() {
		value := strings.TrimSpace(field(record, key))
		switch {
		case strings.HasPrefix(key, "Inversión sujeto pasivo ") && strings.HasPrefix(value, "S"):
			return true
		case strings.HasPrefix(key, "Clave régimen de IVA ") && strings.HasPrefix(value, "09"):
			return true
		}
	}
	return false
}

func number(record *registros.Lroe) string {
	value := ""
	for _, part := range []*string{record.Serie, record.Numero} {
		if part != nil && strings.TrimSpace(*part) != "" {
			value = strings.TrimSpace(value + " " + strings.TrimSpace(*part))
		}
	}
	return value
}

func box(code string, amount importes.Cents, records []string) Casilla {
	item := Casilla{Casilla: code, Concepto: concepts[code], Importe: amount.String(), Registros: records}
	if code == "32" {
		item.Unidad = "porcentaje"
	}
	return item
}

func warn(code, severity, text string) Aviso {
	return Aviso{Codigo: code, Gravedad: severity, Texto: text}
}

func euros(amount importes.Cents) string {
	return amount.Euros()
}

// finding es lo que un aviso dice de una anotación; los de un mismo código y periodo van en un solo aviso.
type finding struct {
	record string
	text   string
	fondo  []string
	amount importes.Cents
}

func joinFindings(items []finding) string {
	var texts []string
	for _, item := range items {
		texts = append(texts, item.text)
	}
	return strings.Join(texts, "; ")
}

func combined(code, severity string, casilla *string, text string, items []finding) Aviso {
	aviso := warn(code, severity, text)
	aviso.Casilla = casilla
	for _, item := range items {
		if !slices.Contains(aviso.Registros, item.record) {
			aviso.Registros = append(aviso.Registros, item.record)
		}
		aviso.Fondo = append(aviso.Fondo, item.fondo...)
	}
	return aviso
}

type bienLine struct {
	number, line, mark, reference string
	base                          importes.Cents
}

// bienLines da las líneas de una factura recibida con su marca de bien («I» o «R»), su referencia y su base.
func bienLines(record *registros.Lroe) []bienLine {
	var result []bienLine
	if record.CamposOrigen == nil {
		return result
	}
	for _, key := range record.CamposOrigen.Keys() {
		index := lineIndex.FindStringSubmatch(key)
		if index == nil || !strings.HasPrefix(key, "Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF ") {
			continue
		}
		mark, _, _ := strings.Cut(strings.TrimSpace(field(record, key)), " ")
		if mark != "I" && mark != "R" {
			continue
		}
		result = append(result, bienLine{number: number(record), line: index[1], mark: mark,
			reference: strings.TrimSpace(field(record, "Referencia del bien/agrupación "+index[1])),
			base:      money(record, "Base imponible "+index[1])})
	}
	return result
}

// Simular303 recompone el 303 de un trimestre con sus filas del LROE (de cualquier estado) y el saldo a compensar
// que viene del trimestre anterior; origen describe de dónde sale ese saldo. Las facturas de los bienes del 3.1 se
// buscan en delEjercicio, las anotaciones de todo el ejercicio; sin ellas, en las del trimestre.
func Simular303(rows []*registros.Lroe, compensation importes.Cents, origin string, delEjercicio ...*registros.Lroe) Simulacion {
	return simular303(rows, compensation, origin, delEjercicio, nil)
}

func simular303(rows []*registros.Lroe, compensation importes.Cents, origin string, delEjercicio []*registros.Lroe, periodo *periodo) Simulacion {
	sales := map[string]*[2]sum{}
	var rectified, insolvencia [2]sum
	var importDeductible, inversionBase, inversionQuota sum
	var interior, intraBase, intraQuota, intraDeductible, regularizacion, supportedBase, supported, informativeDeductible sum
	purchases := map[string]*[3]sum{}
	desglose := map[string]*sum{}
	var voided, rectifyingIDs []string
	var misannotated, marks []finding
	var notRecomposed, notRecomposedNumbers []string
	var assets []*registros.Lroe
	unverified := map[string]bool{}
	for _, record := range rows {
		devenga, deduce := periodo.incluye(FechaDevengo(record)), periodo.incluye(FechaDeduccion(record))
		if !devenga && !deduce {
			continue
		}
		if !correct(record) {
			if record.EstadoLroe != nil && *record.EstadoLroe == "Anulado" {
				voided = append(voided, record.ID)
			}
			continue
		}
		switch record.Tipo {
		case "ingreso":
			if ingresoNoAdmitido(record) {
				notRecomposed = append(notRecomposed, record.ID)
				notRecomposedNumbers = append(notRecomposedNumbers, number(record))
				continue
			}
			if !devenga {
				continue
			}
			if rectifying(record) {
				if codigo(field(record, "Código rectificativa")) == "R2" || codigo(field(record, "Código rectificativa")) == "R3" {
					for _, item := range lines(record) {
						insolvencia[0].add(item.base, record.ID)
						insolvencia[1].add(item.supported, record.ID)
					}
					base, cuota := Rectificado(record)
					insolvencia[0].add(-base, record.ID)
					insolvencia[1].add(-cuota, record.ID)
					continue
				}
				var issued importes.Cents
				for _, item := range lines(record) {
					rectified[0].add(item.base, record.ID)
					rectified[1].add(item.supported, record.ID)
					issued += item.base
				}
				base, quota := Rectificado(record)
				rectified[0].add(-base, record.ID)
				rectified[1].add(-quota, record.ID)
				rectifyingIDs = append(rectifyingIDs, record.ID)
				if base != 0 && issued < 0 {
					misannotated = append(misannotated, finding{record: record.ID,
						text:  fmt.Sprintf("%s (%s € de base y %s € de base rectificada)", number(record), euros(issued), euros(base)),
						fondo: []string{number(record), issued.String(), base.String()}, amount: issued - base})
				}
				continue
			}
			for _, item := range lines(record) {
				if item.rate == "2" {
					item.rate = "4"
				}
				if item.rate == "7.5" {
					item.rate = "10"
				}
				if _, ok := salesBoxes[item.rate]; !ok {
					unverified[item.rate] = true
					continue
				}
				if sales[item.rate] == nil {
					sales[item.rate] = &[2]sum{}
				}
				sales[item.rate][0].add(item.base, record.ID)
				sales[item.rate][1].add(item.supported, record.ID)
			}
		case "gasto":
			intracomunitaria := intra(record)
			sinCasilla := unsupported(record)
			importada, invertida := importacion(record), inversion(record)
			if unsupported(record) {
				notRecomposed = append(notRecomposed, record.ID)
				notRecomposedNumbers = append(notRecomposedNumbers, number(record))
			}
			simplified := strings.HasPrefix(strings.TrimSpace(field(record, "Tipo factura")), "F2")
			for _, item := range lines(record) {
				if intracomunitaria {
					if devenga {
						intraBase.add(item.base, record.ID)
						intraQuota.add(item.supported, record.ID)
					}
					if deduce {
						intraDeductible.add(item.deductible, record.ID)
					}
				} else if !sinCasilla {
					if importada && deduce {
						importDeductible.add(item.deductible, record.ID)
					} else if !importada && deduce {
						interior.add(item.deductible, record.ID)
					}
					if devenga && invertida && codigo(field(record, "Inversión sujeto pasivo "+item.index)) == "S" {
						inversionBase.add(item.base, record.ID)
						inversionQuota.add(item.supported, record.ID)
					}
				}
				if sinCasilla || !deduce || simplified || item.supported == 0 {
					continue
				}
				acumularCompra(desglose, record, item)
				supportedBase.add(item.base, record.ID)
				supported.add(item.supported, record.ID)
				informativeDeductible.add(item.deductible, record.ID)
				if purchases[item.rate] == nil {
					purchases[item.rate] = &[3]sum{}
				}
				purchases[item.rate][0].add(item.base, record.ID)
				purchases[item.rate][1].add(item.supported, record.ID)
				purchases[item.rate][2].add(item.deductible, record.ID)
			}
		case "bien":
			switch field(record, "Tipo operación") {
			case "Baja":
				if field(record, "Regularización transmisión/otros") != "" {
					regularizacion.add(money(record, "Regularización transmisión/otros"), record.ID)
				}
			case "Regularización anual":
				if field(record, "Regularización anual deducción") != "" {
					regularizacion.add(money(record, "Regularización anual deducción"), record.ID)
				}
			case "Alta", "":
				if record.EjercicioDerivadoFecha == 0 || strings.HasPrefix(record.Fecha, fmt.Sprintf("%04d-", record.EjercicioDerivadoFecha)) {
					assets = append(assets, record)
				}
			}
		}
	}
	var boxes []Casilla
	var registrosDevengo []string
	for _, key := range rateOrder {
		if sales[key] == nil {
			continue
		}
		boxes = append(boxes, box(salesBoxes[key].base, sales[key][0].amount, sales[key][0].records),
			box(salesBoxes[key].quota, sales[key][1].amount, sales[key][1].records))
		registrosDevengo = append(registrosDevengo, sales[key][1].records...)
	}
	if len(insolvencia[0].records) > 0 {
		boxes = append(boxes, box("46", insolvencia[0].amount, insolvencia[0].records), box("47", insolvencia[1].amount, insolvencia[1].records))
		registrosDevengo = merge(registrosDevengo, insolvencia[1].records)
	}
	if len(rectifyingIDs) > 0 {
		boxes = append(boxes, box("21", rectified[0].amount, rectified[0].records), box("22", rectified[1].amount, rectified[1].records))
		registrosDevengo = append(registrosDevengo, rectified[1].records...)
	}
	if len(intraBase.records) > 0 || len(intraDeductible.records) > 0 {
		boxes = append(boxes, box("17", intraBase.amount, intraBase.records), box("18", intraQuota.amount, intraQuota.records),
			box("26", intraDeductible.amount, intraDeductible.records))
		registrosDevengo = merge(registrosDevengo, intraQuota.records)
	}
	if len(inversionBase.records) > 0 {
		boxes = append(boxes, box("19", inversionBase.amount, inversionBase.records), box("20", inversionQuota.amount, inversionQuota.records))
		registrosDevengo = merge(registrosDevengo, inversionQuota.records)
	}
	if len(importDeductible.records) > 0 {
		boxes = append(boxes, box("25", importDeductible.amount, importDeductible.records))
	}
	if len(regularizacion.records) > 0 {
		boxes = append(boxes, box("28", regularizacion.amount, regularizacion.records))
	}
	boxes = append(boxes, box("23", 0, registrosDevengo), box("24", interior.amount, interior.records),
		box("30", 0, merge(interior.records, importDeductible.records, intraDeductible.records, regularizacion.records)), box("31", 0, nil), box("32", 10000, nil),
		box("33", 0, nil), box("34", compensation, nil), box("36", 0, nil))

	boxes = append(boxes, box("98", supportedBase.amount, supportedBase.records), box("99", supported.amount, supported.records),
		box("100", informativeDeductible.amount, informativeDeductible.records))

	boxes = append(boxes, casillasDesglose(desglose, false)...)
	informacionIncompleta := false
	preparada, errorCalculo := declaracion303DesdeSimulacion(Simulacion{Modelo: "303", Casillas: boxes}, 0, "")
	if errorCalculo == nil {
		for _, c := range boxes {
			if c.Casilla == "98" || c.Casilla == "99" || c.Casilla == "100" {
				informacionIncompleta = informacionIncompleta || importes.Parse(c.Importe) != importes.Cents(preparada.Casillas[c.Casilla].Centimos)
			}
		}
		for i := range boxes {
			if v, ok := preparada.Casillas[boxes[i].Casilla]; ok && boxes[i].Unidad != "porcentaje" && boxes[i].Casilla != "32" && boxes[i].Casilla != "98" && boxes[i].Casilla != "99" && boxes[i].Casilla != "100" {
				boxes[i].Importe = importes.Cents(v.Centimos).String()
			}
		}
		for _, codigo := range []string{"38", "40"} {
			if v := preparada.Casillas[codigo]; v.Centimos != 0 {
				pos := slices.IndexFunc(boxes, func(c Casilla) bool { return c.Casilla == "36" }) + 1
				boxes = slices.Insert(boxes, pos, box(codigo, importes.Cents(v.Centimos), nil))
			}
		}
	}
	if errorCalculo != nil {
		boxes = sinCasillasCalculadas(boxes, "23", "30", "31", "33", "36")
	}
	avisos := []Aviso{}
	if informacionIncompleta {
		avisos = append(avisos, warn("informacion_sin_desglosar", "alta", "Los totales informativos del libro incluyen importes sin filas representables en la declaración. Requieren clasificación antes de exportar."))
	}
	if errorCalculo != nil {
		avisos = append(avisos, warn("calculo_no_disponible", "alta", errorCalculo.Error()))
	}
	if informativeDeductible.amount < supported.amount {
		aviso := warn("deducible_por_debajo_de_soportada", "baja", fmt.Sprintf("El LROE registra %s € de cuota soportada y solo %s € deducible: "+
			"la 30 incluye solo las cuotas que Kuestor recompone; revisa por separado las operaciones no recompuestas.", euros(supported.amount), euros(informativeDeductible.amount)))
		aviso.Casilla, aviso.Registros = ptr("30"), supported.records
		aviso.Fondo = []string{supported.amount.String(), informativeDeductible.amount.String()}
		avisos = append(avisos, aviso)
	}
	if n := len(misannotated); n > 0 {
		var total importes.Cents
		for _, item := range misannotated {
			total += item.amount
		}
		text := fmt.Sprintf("La rectificativa %s es por sustitución, lleva el importe en negativo y además la base rectificada: "+
			"Hacienda resta las dos cosas, %s € de base en total. Hay que corregir la anotación en el LROE: por diferencias con "+
			"el importe en negativo, o por sustitución con el importe nuevo.", misannotated[0].text, euros(total))
		if n > 1 {
			text = fmt.Sprintf("%d rectificativas por sustitución llevan el importe en negativo y además la base rectificada: %s. "+
				"Hacienda resta las dos cosas, %s € de base en total. Hay que corregir esas anotaciones en el LROE: por diferencias "+
				"con el importe en negativo, o por sustitución con el importe nuevo.", n, joinFindings(misannotated), euros(total))
		}
		avisos = append(avisos, combined("rectificativa_mal_anotada", "alta", ptr("21"), text, misannotated))
	}
	if n := len(notRecomposed); n > 0 {
		aviso := warn("operacion_no_recompuesta", "alta", fmt.Sprintf("%s fuera del alcance del régimen general o sin datos suficientes: %s. Se excluyen de la liquidación; el resultado está incompleto. Revisar claves IVA, identidad, tipo de factura, inversión del sujeto pasivo, exenciones, recargos y criterio de caja. La prorrata y los cobros/pagos de caja no se calculan.", plural(n, "1 operación", fmt.Sprintf("%d operaciones", n)), strings.Join(notRecomposedNumbers, ", ")))
		aviso.Fuente = Fuente303
		aviso.Registros, aviso.Fondo = notRecomposed, notRecomposedNumbers
		avisos = append(avisos, aviso)
	}
	if n := len(rectifyingIDs); n > 0 {
		aviso := warn("rectificativas", "baja", fmt.Sprintf("%d %s %s € de base y %s € de cuota en 21/22.", n,
			plural(n, "rectificativa resta", "rectificativas restan"), euros(-rectified[0].amount), euros(-rectified[1].amount)))
		aviso.Casilla, aviso.Registros = ptr("21"), rectifyingIDs
		aviso.Fondo = []string{rectified[0].amount.String(), rectified[1].amount.String()}
		avisos = append(avisos, aviso)
	}
	if rates := slices.Sorted(maps.Keys(unverified)); len(rates) > 0 {
		aviso := warn("tipo_sin_casilla_verificada", "alta", fmt.Sprintf("Ventas al %s %% sin casilla conocida: no entran en el "+
			"303 recompuesto.", strings.Join(rates, " %, al ")))
		aviso.Fondo = rates
		avisos = append(avisos, aviso)
	}
	pool := rows
	if len(delEjercicio) > 0 {
		pool = delEjercicio
	}
	yearBases := map[string]importes.Cents{}
	unreferencedLarge := false
	for _, record := range pool {
		if record.Tipo != "gasto" || !correct(record) {
			continue
		}
		for reference, base := range bienes(record) {
			yearBases[reference] += base
		}
		for _, item := range bienLines(record) {
			unreferencedLarge = unreferencedLarge || (item.reference == "" && item.base >= umbralBien)
		}
	}
	var investment, withoutInvoice, withoutReference, investmentRefs, withoutInvoiceRefs, withoutReferenceRefs []string
	for _, record := range assets {
		reference := strings.TrimSpace(field(record, "Referencia bien"))
		base, ok := yearBases[reference]
		switch {
		case !ok && unreferencedLarge:
			withoutInvoice = append(withoutInvoice, record.ID)
			withoutInvoiceRefs = append(withoutInvoiceRefs, reference)
		case !ok:
			withoutReference = append(withoutReference, record.ID)
			withoutReferenceRefs = append(withoutReferenceRefs, reference)
		case base >= umbralBien:
			investment = append(investment, record.ID)
			investmentRefs = append(investmentRefs, reference+"="+base.String())
		}
	}
	slices.Sort(investmentRefs)
	slices.Sort(withoutInvoiceRefs)
	slices.Sort(withoutReferenceRefs)
	if n := len(investment); n > 0 {
		aviso := warn("bienes_de_inversion", "media", fmt.Sprintf("%d %s de 3.005,06 € o más en el trimestre: %s van en la 24 "+
			"como el resto del IVA deducible; el desglose informativo sigue la marca I de cada línea del 2.1.", n, plural(n, "bien de inversión", "bienes de inversión"), plural(n, "su IVA y su base", "su IVA y sus bases")))
		aviso.Registros, aviso.Fondo = investment, investmentRefs
		avisos = append(avisos, aviso)
	}
	if n := len(withoutInvoice); n > 0 {
		aviso := warn("bien_sin_factura", "media", fmt.Sprintf("%d %s sin la referencia en ninguna factura del 2.1 del ejercicio, y "+
			"hay líneas de bien sin referencia de 3.005,06 € o más: no se sabe si %s bien de inversión del IVA. Falta poner la "+
			"referencia del bien en la línea de su factura.", n, plural(n, "bien del 3.1", "bienes del 3.1"), plural(n, "es", "son")))
		aviso.Registros, aviso.Fondo = withoutInvoice, withoutInvoiceRefs
		avisos = append(avisos, aviso)
	}
	if n := len(withoutReference); n > 0 {
		aviso := warn("bien_sin_referencia", "baja", fmt.Sprintf("%d %s sin la referencia en la línea de su factura del 2.1. "+
			"Ninguna línea de bien sin referencia del ejercicio llega a 3.005,06 €, así que no %s bien de inversión del IVA; "+
			"falta la referencia en el 2.1.", n, plural(n, "bien del 3.1", "bienes del 3.1"), plural(n, "es", "son")))
		aviso.Registros, aviso.Fondo = withoutReference, withoutReferenceRefs
		avisos = append(avisos, aviso)
	}
	for _, record := range rows {
		if record.Tipo != "gasto" || !correct(record) || !periodo.incluye(FechaDeduccion(record)) {
			continue
		}
		for _, item := range bienLines(record) {
			var text string
			switch {
			case item.mark == "I" && item.base < umbralBien:
				text = fmt.Sprintf("la factura %s marca la línea %s como bien de inversión del IVA («I») con %s € de base, por "+
					"debajo de 3.005,06 €: debería ser «R» si es un bien afecto al IRPF", item.number, item.line, euros(item.base))
			case item.mark == "R" && item.base >= umbralBien:
				text = fmt.Sprintf("la factura %s marca la línea %s como bien que no es de inversión del IVA («R») con %s € de "+
					"base, que llega a 3.005,06 €: comprobar si es bien de inversión («I»)", item.number, item.line, euros(item.base))
			default:
				continue
			}
			marks = append(marks, finding{record: record.ID, text: text, fondo: []string{item.number, item.line, item.mark, item.base.String()}})
		}
	}
	if len(marks) > 0 {
		avisos = append(avisos, combined("marca_bien_de_inversion", "media", nil, fmt.Sprintf("Marca de bien del 2.1 que no cuadra con "+
			"el umbral del bien de inversión del IVA (NF-IVA art. 108.Dos.5): %s.", joinFindings(marks)), marks))
	}
	if len(voided) > 0 {
		aviso := warn("anulados", "baja", fmt.Sprintf("%d %s en el LROE %s fuera.", len(voided),
			plural(len(voided), "registro anulado", "registros anulados"), plural(len(voided), "queda", "quedan")))
		aviso.Registros, aviso.Fondo = voided, []string{fmt.Sprint(len(voided))}
		avisos = append(avisos, aviso)
	}
	if compensation > 0 {
		aviso := warn("compensacion_arrastrada", "baja", fmt.Sprintf("La casilla 34 arrastra %s € a compensar %s.", euros(compensation),
			strings.Replace("de "+origin, "de el ", "del ", 1)))
		aviso.Casilla, aviso.Fondo = ptr("34"), []string{compensation.String()}
		avisos = append(avisos, aviso)
	}
	byRate := []GastosPorTipo{}
	for _, key := range slices.Sorted(maps.Keys(purchases)) {
		group := purchases[key]
		byRate = append(byRate, GastosPorTipo{Tipo: key, Base: group[0].amount.String(), Soportada: group[1].amount.String(),
			Deducible: group[2].amount.String(), Registros: group[0].records})
	}
	return Simulacion{Incompleta: informacionIncompleta || errorCalculo != nil || len(notRecomposed) > 0 || len(unverified) > 0, Modelo: "303", Casillas: boxes, GastosPorTipo: byRate, Diferencias: []Diferencia{}, Avisos: avisos}
}

func ptr(value string) *string { return &value }

// declaradaInequivoca devuelve el importe declarado y si la lectura es contradictoria (varias lecturas del PDF).
func declaradaInequivoca(boxes *jsonorden.Object, key string) (*string, bool) {
	if boxes == nil {
		return nil, false
	}
	value, ok := boxes.Get(key)
	if !ok {
		return nil, false
	}
	if conflict, isConflict := value.([]registros.BoxConflict); isConflict {
		for _, lectura := range conflict[1:] {
			if lectura.Valor != conflict[0].Valor {
				return nil, true
			}
		}
	}
	return declared(boxes, key), false
}

func declared(boxes *jsonorden.Object, key string) *string {
	if boxes == nil {
		return nil
	}
	value, ok := boxes.Get(key)
	if !ok {
		return nil
	}
	if conflict, isConflict := value.([]registros.BoxConflict); isConflict {
		value = conflict[0].Valor
	}
	text, _ := value.(string)
	if text == "" {
		return nil
	}
	parsed := importes.Parse(text).String()
	return &parsed
}

// Comparar contrasta cada casilla recompuesta con la declarada; las casillas sin importe extraído no son diferencias:
// dan un solo aviso de comparación pendiente.
func Comparar(simulation Simulacion, boxes *jsonorden.Object) Simulacion {
	simulation.Diferencias = []Diferencia{}
	var warnings []Aviso
	if limitaciones := limitacionesDeclaradas(simulation.Modelo, boxes); len(limitaciones) > 0 {
		simulation.Incompleta = true
		fuente := Fuente303
		if simulation.Modelo == "390" {
			fuente = Fuente390
		}
		warnings = append(warnings, Aviso{Codigo: "regimen_no_soportado", Gravedad: "alta", Texto: "La declaración incluye condiciones fuera del cálculo soportado: " + strings.Join(limitaciones, ", ") + ".", Fuente: fuente, Fondo: limitaciones})
	}
	differences := map[string]importes.Cents{}
	var pendientes, propuestasPendientes, registrosPendientes, desglose, registrosDesglose []string
	for _, item := range simulation.Casillas {
		if slices.Contains(simulation.CasillasPropuestas, item.Casilla) {
			simulation.Diferencias = append(simulation.Diferencias, Diferencia{Casilla: item.Casilla, Concepto: item.Concepto, Simulado: item.Importe, Declarado: declared(boxes, item.Casilla), Clase: "sin_dato"})
			propuestasPendientes = append(propuestasPendientes, item.Casilla)
			continue
		}
		declaredValue := declared(boxes, item.Casilla)
		simulated := importes.Parse(item.Importe)
		if declaredValue == nil {
			if simulated == 0 {
				continue
			}
			simulation.Diferencias = append(simulation.Diferencias, Diferencia{Casilla: item.Casilla, Concepto: item.Concepto,
				Simulado: item.Importe, Clase: "sin_dato"})
			pendientes = append(pendientes, item.Casilla)
			registrosPendientes = merge(registrosPendientes, item.Registros)
			continue
		}
		var declaredCents importes.Cents
		declaredCents = importes.Parse(*declaredValue)
		difference := declaredCents - simulated
		if difference == 0 {
			continue
		}
		class, code, severity := "difiere", "casilla_difiere", "alta"
		differences[item.Casilla] = difference
		switch {
		case difference.Abs() <= Redondeo:
			class, code, severity = "redondeo", "redondeo", "baja"
		case explained(item.Casilla, difference, differences):
			class, code, severity = "arrastre", "casilla_arrastre", "media"
		case esInformativa(simulation.Modelo, item.Casilla):
			simulation.Diferencias = append(simulation.Diferencias, Diferencia{Casilla: item.Casilla, Concepto: item.Concepto,
				Simulado: item.Importe, Declarado: declaredValue, Diferencia: ptr(difference.String()), Clase: "desglose"})
			desglose = append(desglose, item.Casilla)
			registrosDesglose = merge(registrosDesglose, item.Registros)
			continue
		}
		simulation.Diferencias = append(simulation.Diferencias, Diferencia{Casilla: item.Casilla, Concepto: item.Concepto,
			Simulado: item.Importe, Declarado: declaredValue, Diferencia: ptr(difference.String()), Clase: class})
		text := fmt.Sprintf("Casilla %s (%s): declarado %s, según el libro %s.", item.Casilla, item.Concepto, cifra(item, declaredCents), cifra(item, simulated))
		aviso := warn(code, severity, text)
		aviso.Impacto = "liquidacion"
		if esInformativa(simulation.Modelo, item.Casilla) {
			aviso.Impacto = "desglose"
		}
		aviso.GrupoComparacion = familiaDesglose(simulation.Modelo, item.Casilla)
		aviso.Casilla, aviso.Registros = ptr(item.Casilla), item.Registros
		aviso.Fondo = []string{*declaredValue, simulated.String()}
		warnings = append(warnings, aviso)
	}
	if len(desglose) > 0 {
		warnings = append(warnings, diferenciaDesglose(simulation.Modelo, desglose, registrosDesglose))
	}
	if len(pendientes) > 0 {
		warnings = append(warnings, comparacionPendiente(pendientes, registrosPendientes))
	}
	if len(propuestasPendientes) > 0 {
		texto := "El ingreso de los 303 no se acredita con el libro; el resultado anual se contrasta con los ingresos y devoluciones que declara el propio 390."
		if slices.Contains(propuestasPendientes, "110") {
			texto = "El ingreso de los 303 y el resultado anual son provisionales hasta comprobar los pagos y devoluciones. No constituyen una diferencia acreditada con la declaración."
		}
		aviso := warn("comparacion_propuesta_pendiente", "baja", texto)
		aviso.Impacto = "sin_determinar"
		aviso.Fondo = propuestasPendientes
		warnings = append(warnings, aviso)
	}

	produced := map[string]bool{}
	for _, item := range simulation.Casillas {
		produced[item.Casilla] = true
	}
	var missing []string
	for _, code := range liquidation[simulation.Modelo] {
		if value := declared(boxes, code); value != nil && !produced[code] && importes.Parse(*value) != 0 {
			missing = append(missing, code+"="+*value)
		}
	}
	if len(missing) > 0 {
		simulation.Incompleta = true
		var shown []string
		for _, item := range missing {
			code, value, _ := strings.Cut(item, "=")
			shown = append(shown, fmt.Sprintf("%s (%s €)", code, euros(importes.Parse(value))))
		}
		aviso := warn("casilla_sin_recomponer", "alta", fmt.Sprintf("%s con importe que el libro no recompone: %s. "+
			"Kuestor no la calcula y no puede contrastarla; hay que revisarla a mano.", plural(len(missing), "Casilla declarada",
			"Casillas declaradas"), strings.Join(shown, ", ")))
		aviso.Fondo = missing
		warnings = append(warnings, aviso)
	}
	simulation.Avisos = append(slices.Clone(simulation.Avisos), warnings...)
	return simulation
}

func esInformativa(modelo, casilla string) bool {
	return informative[modelo][casilla] || familiaDesglose(modelo, casilla) != ""
}

func listaCasillas(casillas []string) string {
	lista := casillas[len(casillas)-1]
	if len(casillas) > 1 {
		lista = strings.Join(casillas[:len(casillas)-1], ", ") + " y " + lista
	}
	return plural(len(casillas), "la casilla ", "las casillas ") + lista
}

func comparacionPendiente(casillas, registros []string) Aviso {
	aviso := warn("comparacion_pendiente", "baja", fmt.Sprintf("Comparación pendiente en %s: el libro %s y no consta el importe "+
		"declarado. No es una diferencia.", listaCasillas(casillas), plural(len(casillas), "la calcula", "las calcula")))
	aviso.Impacto, aviso.Registros, aviso.Fondo = "sin_determinar", registros, casillas
	return aviso
}

func diferenciaDesglose(modelo string, casillas, registros []string) Aviso {
	aviso := warn("diferencia_desglose", "media", fmt.Sprintf("Diferencia de desglose en %s: %s y no cambian el resultado de la "+
		"liquidación. El detalle está en la comparación de casillas.", listaCasillas(casillas), plural(len(casillas), "es informativa",
		"son informativas")))
	aviso.Impacto, aviso.Registros, aviso.Fondo = "desglose", registros, casillas
	familia := familiaDesglose(modelo, casillas[0])
	for _, casilla := range casillas[1:] {
		if familiaDesglose(modelo, casilla) != familia {
			familia = ""
		}
	}
	aviso.GrupoComparacion = familia
	return aviso
}

// explained dice si la diferencia de la casilla es la que le llega de sus casillas de origen por su fórmula; 38 y 40
// son el valor absoluto de la 36 y basta con que esta difiera.
func explained(code string, difference importes.Cents, differences map[string]importes.Cents) bool {
	var propagated importes.Cents
	moved, absolute := false, false
	for source, sign := range upstream[code] {
		moved = moved || differences[source].Abs() > Redondeo
		absolute = absolute || sign == 0
		propagated += importes.Cents(sign) * differences[source]
	}
	return moved && (absolute || (difference-propagated).Abs() <= Redondeo)
}

func amount(simulation Simulacion, code string) (importes.Cents, []string) {
	for _, item := range simulation.Casillas {
		if item.Casilla == code {
			return importes.Parse(item.Importe), item.Registros
		}
	}
	return 0, nil
}

func merge(records ...[]string) []string {
	var result []string
	for _, group := range records {
		for _, id := range group {
			if !slices.Contains(result, id) {
				result = append(result, id)
			}
		}
	}
	return result
}

// Simular390 agrega el ejercicio y propone la casilla 99 desde resultados declarados positivos.
// Esos resultados no acreditan pagos; los antecedentes de exportación requieren hechos separados.
func Simular390(quarters []Simulacion, resultadosDeclarados []string, saldoAnterior ...importes.Cents) Simulacion {
	var compensacion importes.Cents
	if len(saldoAnterior) > 0 {
		compensacion = saldoAnterior[0]
	}
	totals := map[string]*sum{}
	for _, code := range []string{"48", "49", "110", "111", "03", "04", "05", "06", "07", "08", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "28", "46", "47", "98", "99", "100"} {
		totals[code] = &sum{}
	}
	purchases := map[string]*[3]sum{}
	desglose := map[string]*sum{}
	codigos := codigosDesglose()
	var rectifying bool
	var incompletas []Aviso
	incompleta := false
	for _, quarter := range quarters {
		incompleta = incompleta || quarter.Incompleta
		for _, casilla := range quarter.Casillas {
			if codigos[casilla.Casilla] {
				if desglose[casilla.Casilla] == nil {
					desglose[casilla.Casilla] = &sum{}
				}
				desglose[casilla.Casilla].amount += importes.Parse(casilla.Importe)
				desglose[casilla.Casilla].records = merge(desglose[casilla.Casilla].records, casilla.Registros)
			}
		}
		for code, total := range totals {
			value, records := amount(quarter, code)
			total.amount += value
			total.records = merge(total.records, records)
		}
		for _, group := range quarter.GastosPorTipo {
			if purchases[group.Tipo] == nil {
				purchases[group.Tipo] = &[3]sum{}
			}
			purchases[group.Tipo][0].amount += importes.Parse(group.Base)
			purchases[group.Tipo][1].amount += importes.Parse(group.Soportada)
			purchases[group.Tipo][2].amount += importes.Parse(group.Deducible)
			for i := range 3 {
				purchases[group.Tipo][i].records = merge(purchases[group.Tipo][i].records, group.Registros)
			}
		}
		for _, aviso := range quarter.Avisos {
			if aviso.Codigo == "rectificativas" {
				rectifying = true
			}
			if aviso.Codigo == "operacion_no_recompuesta" || aviso.Codigo == "tipo_sin_casilla_verificada" || aviso.Codigo == "casilla_sin_recomponer" {
				incompletas = append(incompletas, aviso)
			}
		}
	}
	var ingresoPropuesto importes.Cents
	for _, value := range resultadosDeclarados {
		if cents := importes.Parse(value); cents > 0 {
			ingresoPropuesto += cents
		}
	}
	annual := func(code string, value importes.Cents, records []string) Casilla {
		item := Casilla{Casilla: code, Concepto: annualConcepts[code], Importe: value.String(), Registros: records}
		if code == "88" {
			item.Unidad = "porcentaje"
		}
		return item
	}
	boxes := []Casilla{}
	for _, par := range [][2]string{{"48", "49"}, {"49", "50"}, {"110", "51"}, {"111", "52"}, {"03", "20"}, {"04", "21"}, {"05", "22"}, {"06", "23"}, {"07", "24"}, {"08", "25"}} {
		if len(totals[par[0]].records) > 0 || par[0] == "07" || par[0] == "08" {
			boxes = append(boxes, annual(par[1], totals[par[0]].amount, totals[par[0]].records))
		}
	}
	if len(totals["17"].records) > 0 || len(totals["26"].records) > 0 || totals["26"].amount != 0 {
		boxes = append(boxes, annual("40", totals["17"].amount, totals["17"].records),
			annual("41", totals["18"].amount, totals["18"].records), annual("63", totals["26"].amount, totals["26"].records))
	}
	if len(totals["19"].records) > 0 {
		boxes = append(boxes, annual("42", totals["19"].amount, totals["19"].records), annual("43", totals["20"].amount, totals["20"].records))
	}
	if len(totals["25"].records) > 0 {
		boxes = append(boxes, annual("62", totals["25"].amount, totals["25"].records))
	}
	if rectifying {
		boxes = append(boxes, annual("44", totals["21"].amount, totals["21"].records), annual("45", totals["22"].amount, totals["22"].records))
	}
	if len(totals["46"].records) > 0 {
		boxes = append(boxes, annual("46", totals["46"].amount, totals["46"].records), annual("47", totals["47"].amount, totals["47"].records))
	}
	if len(totals["28"].records) > 0 {
		boxes = append(boxes, annual("65", totals["28"].amount, totals["28"].records))
	}
	boxes = append(boxes, annual("48", 0, totals["23"].records), annual("60", totals["24"].amount, totals["24"].records),
		annual("66", 0, merge(totals["24"].records, totals["25"].records, totals["26"].records, totals["28"].records)), annual("95", 0, nil), annual("99", ingresoPropuesto, nil),
		annual("88", 10000, nil), annual("96", 0, nil), annual("97", compensacion, nil), annual("98", 0, nil), annual("110", 0, nil))
	boxes = append(boxes, casillasDesglose(desglose, true)...)
	boxes = append(boxes, annual("190", totals["98"].amount, totals["98"].records), annual("191", totals["99"].amount, totals["99"].records),
		annual("192", totals["100"].amount, totals["100"].records), annual("200", totals["48"].amount+totals["110"].amount+totals["03"].amount+totals["05"].amount+totals["07"].amount+totals["21"].amount+totals["46"].amount, merge(totals["48"].records, totals["110"].records, totals["03"].records, totals["05"].records, totals["07"].records, totals["21"].records, totals["46"].records)))
	informacionIncompleta := false
	preparada, errorCalculo := declaracion390DesdeSimulacion(Simulacion{Modelo: "390", Casillas: boxes}, 0)
	if errorCalculo == nil {
		for _, c := range boxes {
			if c.Casilla == "190" || c.Casilla == "191" || c.Casilla == "192" {
				informacionIncompleta = informacionIncompleta || importes.Parse(c.Importe) != importes.Cents(preparada.Casillas[c.Casilla].Centimos)
			}
		}
		for i := range boxes {
			if v, ok := preparada.Casillas[boxes[i].Casilla]; ok && boxes[i].Casilla != "88" && boxes[i].Casilla != "190" && boxes[i].Casilla != "191" && boxes[i].Casilla != "192" {
				boxes[i].Importe = importes.Cents(v.Centimos).String()
			}
		}
	}
	if errorCalculo != nil {
		boxes = sinCasillasCalculadas(boxes, "48", "66", "95", "96", "98", "110")
	}
	avisos := []Aviso{}
	if informacionIncompleta {
		avisos = append(avisos, warn("informacion_sin_desglosar", "alta", "Los totales informativos del libro incluyen importes sin filas representables en la declaración. Requieren clasificación antes de exportar."))
	}
	if errorCalculo != nil {
		avisos = append(avisos, warn("calculo_no_disponible", "alta", errorCalculo.Error()))
	}
	if len(incompletas) > 0 {
		aviso := warn("operacion_no_recompuesta", "alta", "El 390 arrastra operaciones que el 303 no recompone: sus casillas y el resultado anual requieren revisión.")
		aviso.Fuente = Fuente390
		for _, incompleta := range incompletas {
			aviso.Registros = merge(aviso.Registros, incompleta.Registros)
			aviso.Fondo = append(aviso.Fondo, incompleta.Fondo...)
		}
		avisos = append(avisos, aviso)
	}
	if rectifying {
		avisos = append(avisos, warn("rectificativas", "baja", "Hay rectificativas en el ejercicio: van en 44/45 y restan en el 200."))
	}
	byRate := []GastosPorTipo{}
	for _, key := range slices.Sorted(maps.Keys(purchases)) {
		group := purchases[key]
		byRate = append(byRate, GastosPorTipo{Tipo: key, Base: group[0].amount.String(), Soportada: group[1].amount.String(), Deducible: group[2].amount.String(), Registros: group[0].records})
	}
	return Simulacion{CasillasPropuestas: []string{"99", "110"}, Incompleta: informacionIncompleta || errorCalculo != nil || incompleta || len(incompletas) > 0, Modelo: "390", Casillas: boxes, GastosPorTipo: byRate, Diferencias: []Diferencia{}, Avisos: avisos}
}

// ConIngresosDeclarados contrasta el resultado anual de un 390 presentado con los ingresos y devoluciones que
// declara él mismo en la 99 y la 100: el libro no puede acreditarlos, pero la 110 sí se compara con ellos. Sin
// 390 presentado, sin 99 declarada o con lecturas contradictorias de la 99 o la 100, la simulación queda como
// estaba, con la 99 y la 110 propuestas. Una 100 ausente no es un cero: deja el resultado propuesto y avisa.
func ConIngresosDeclarados(s Simulacion, boxes *jsonorden.Object) Simulacion {
	if s.Modelo != "390" || !slices.Contains(s.CasillasPropuestas, "110") {
		return s
	}
	ingresado, ambiguo := declaradaInequivoca(boxes, "99")
	if ingresado == nil || ambiguo {
		return s
	}
	valorDevuelto, ambiguoDevuelto := declaradaInequivoca(boxes, "100")
	if ambiguoDevuelto {
		return s
	}
	if valorDevuelto == nil {
		aviso := warn("devoluciones_no_leidas", "baja", "La casilla 100 no figura en la lectura de la declaración; el resultado anual sigue propuesto hasta leerla o confirmarla.")
		aviso.Impacto = "sin_determinar"
		aviso.Casilla = ptr("100")
		s.Avisos = append(slices.Clone(s.Avisos), aviso)
		return s
	}
	devuelto := importes.Parse(*valorDevuelto)
	var diferencia importes.Cents
	for _, c := range s.Casillas {
		if c.Casilla == "98" {
			diferencia = importes.Parse(c.Importe)
		}
	}
	resultado := diferencia - importes.Parse(*ingresado) + devuelto
	s.Casillas = slices.Clone(s.Casillas)
	for i := range s.Casillas {
		if s.Casillas[i].Casilla == "110" {
			s.Casillas[i].Importe = resultado.String()
		}
	}
	s.CasillasPropuestas = slices.DeleteFunc(slices.Clone(s.CasillasPropuestas), func(c string) bool { return c == "110" })
	return s
}

// sinCasillasCalculadas retira las casillas que el paquete fiscal no ha podido calcular: un cero no es un dato del libro.
func sinCasillasCalculadas(boxes []Casilla, codigos ...string) []Casilla {
	return slices.DeleteFunc(slices.Clone(boxes), func(c Casilla) bool { return slices.Contains(codigos, c.Casilla) })
}
