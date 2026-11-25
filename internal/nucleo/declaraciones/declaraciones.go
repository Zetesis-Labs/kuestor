// Package declaraciones comprueba las casillas declaradas (las sumas que imprime cada modelo) y compara el IVA de
// cada trimestre con el LROE.
package declaraciones

import (
	"cmp"
	"fmt"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

var (
	resultBox         = map[string]string{"303": "36", "390": "110"}
	bases303          = []string{"48", "03", "110", "05", "07", "09", "11", "13", "15", "17", "19", "21", "46"}
	bases390          = []string{"20", "51", "22", "24", "26", "55", "28", "30", "32", "57", "34", "36", "38", "40", "42", "44", "46"}
	declarationModels = map[string]bool{"303": true, "390": true, "IRPF": true, "130": true, "140": true, "621": true}
	deductible        = regexp.MustCompile(`^Cuota IVA deducible \d+$`)
	priority          = map[string]int{"justificante": 0, "justificante_presentacion": 0, "declaracion": 1, "documento_original": 1}
)

const VatCriteria = "Cada trimestre compara las casillas declaradas con el cálculo propuesto del LROE. En Bizkaia el cuarto trimestre se liquida mediante el 390 anual. Los borradores no acreditan presentación. La fecha de devengo y la fecha de deducción se determinan por separado; la comparación resumida utiliza las mismas cifras que las casillas. Los importes conservan su signo y no usan coma flotante. "

func CatalogRole(status, model string) string {
	switch {
	case strings.Contains(status, "BORRADOR"):
		return "borrador"
	case strings.Contains(status, "JUSTIFICANTE"):
		return "justificante"
	case declarationModels[model]:
		return "declaracion"
	}
	return "administrativo"
}

// DeclaredBoxes da el valor de cada casilla; si el PDF la repite con otro valor, conserva los dos primeros.
func DeclaredBoxes(values []casillas.Value) *jsonorden.Object {
	boxes := &jsonorden.Object{}
	for _, value := range values {
		if value.Casilla == nil || *value.Casilla == "" {
			continue
		}
		current, ok := boxes.Get(*value.Casilla)
		if !ok {
			boxes.Set(*value.Casilla, value.Valor)
		} else if first, single := current.(string); single && first != value.Valor {
			page := value.Pagina
			boxes.Set(*value.Casilla, []registros.BoxConflict{{Valor: first}, {Pagina: &page, Valor: value.Valor}})
		}
	}
	return boxes
}

func has(boxes *jsonorden.Object, key string) bool {
	_, ok := boxes.Get(key)
	return ok
}

func box(boxes *jsonorden.Object, key string) importes.Cents {
	value, _ := boxes.Get(key)
	if conflict, ok := value.([]registros.BoxConflict); ok {
		value = conflict[0].Valor
	}
	text, _ := value.(string)
	if text == "" {
		return 0
	}
	return importes.Parse(text)
}

func porcentajeObservado(boxes *jsonorden.Object, codigo string, inciertas map[string]bool) (int64, bool) {
	valor, existe := boxes.Get(codigo)
	if !existe {
		return 0, false
	}
	texto, ok := valor.(string)
	if !ok || texto == "" {
		inciertas[codigo] = true
		return 0, false
	}
	numero, ok := new(big.Rat).SetString(texto)
	if !ok {
		inciertas[codigo] = true
		return 0, false
	}
	numero.Mul(numero, big.NewRat(1000, 1))
	if !numero.IsInt() || !numero.Num().IsInt64() {
		inciertas[codigo] = true
		return 0, false
	}
	return numero.Num().Int64(), true
}

func importesObservados(boxes *jsonorden.Object, codigos []string, inciertas map[string]bool) map[string]importes.Cents {
	valores := map[string]importes.Cents{}
	for _, codigo := range codigos {
		valor, existe := boxes.Get(codigo)
		if !existe {
			continue
		}
		texto, ok := valor.(string)
		if !ok || texto == "" {
			inciertas[codigo] = true
			continue
		}
		normalizado, err := importes.Money(texto)
		if err != nil || normalizado == nil {
			inciertas[codigo] = true
			continue
		}
		valores[codigo] = importes.Parse(*normalizado)
	}
	return valores
}

func comprobaciones303(boxes *jsonorden.Object) ([]registros.Rule, error) {
	inciertas := map[string]bool{}
	valores := importesObservados(boxes, modelo303.CodigosComprobacionObservada(), inciertas)
	d := modelo303.Declaracion{Casillas: map[string]modelo303.Importe{}, Porcentajes: map[string]modelo303.Milesimas{}}
	for codigo, valor := range valores {
		d.Casillas[codigo] = modelo303.Importe{Centimos: modelo303.Centimos(valor), Presente: true}
	}
	if porcentaje, ok := porcentajeObservado(boxes, "32", inciertas); ok {
		d.Porcentajes["32"] = modelo303.Milesimas(porcentaje)
	}
	comprobaciones, err := modelo303.ComprobarCasillasObservadas(d, modelo303.OpcionesComprobacionObservada{OmitidasComoCero: true, Inciertas: inciertas})
	if err != nil {
		return nil, err
	}
	reglas := make([]registros.Rule, 0, len(comprobaciones))
	for _, c := range comprobaciones {
		declarado, calculado := importes.Cents(c.Declarado.Centimos).String(), importes.Cents(c.Calculado.Centimos).String()
		reglas = append(reglas, registros.Rule{Regla: c.Regla, Declarado: &declarado, Calculado: calculado, Cumple: c.Cumple})
	}
	return reglas, nil
}

func comprobaciones390(boxes *jsonorden.Object) ([]registros.Rule, error) {
	inciertas := map[string]bool{}
	valores := importesObservados(boxes, modelo390.CodigosComprobacionObservada(), inciertas)
	d := modelo390.Declaracion{Casillas: map[string]modelo390.Importe{}, Porcentajes: map[string]modelo390.Milesimas{}}
	for codigo, valor := range valores {
		d.Casillas[codigo] = modelo390.Importe{Centimos: modelo390.Centimos(valor), Presente: true}
	}
	if porcentaje, ok := porcentajeObservado(boxes, "88", inciertas); ok {
		d.Porcentajes["88"] = modelo390.Milesimas(porcentaje)
	}
	if d.Casillas["61"].Presente {
		d.GrupoEntidades = true
	}
	comprobaciones, err := modelo390.ComprobarCasillasObservadas(d, modelo390.OpcionesComprobacionObservada{OmitidasComoCero: true, Inciertas: inciertas})
	if err != nil {
		return nil, err
	}
	reglas := make([]registros.Rule, 0, len(comprobaciones))
	for _, c := range comprobaciones {
		declarado, calculado := importes.Cents(c.Declarado.Centimos).String(), importes.Cents(c.Calculado.Centimos).String()
		reglas = append(reglas, registros.Rule{Regla: c.Regla, Declarado: &declarado, Calculado: calculado, Cumple: c.Cumple})
	}
	return reglas, nil
}

func Validate(model *string, boxes *jsonorden.Object, catalog *registros.CatalogAmounts) *registros.Validation {
	if model == nil {
		return nil
	}
	rules := []registros.Rule{}
	var err error
	switch *model {
	case "303":
		rules, err = comprobaciones303(boxes)
	case "390":
		rules, err = comprobaciones390(boxes)
	}
	if err != nil {
		rules = append(rules, registros.Rule{Regla: "Comprobación aritmética no disponible: " + err.Error(), Cumple: false})
	}
	result, known := resultBox[*model]
	if known && has(boxes, result) && *model == "303" && !valorIncierto(boxes, result) {
		var outcome string
		for _, key := range []string{"38", "39", "40"} {
			if has(boxes, key) {
				outcome = key
				break
			}
		}
		mark, _ := boxes.Get("37")
		inactive := box(boxes, "36") == 0 && mark == "X"
		var declared *string
		switch {
		case outcome != "" && !valorIncierto(boxes, outcome):
			declared = box(boxes, outcome).Ptr()
		case inactive:
			text := "sin actividad"
			declared = &text
		}
		if declared != nil {
			rules = append(rules, registros.Rule{Regla: "casilla de resultado (38, 39 o 40) = |36|, o 37 «Sin actividad» si 36 es cero",
				Declarado: declared, Calculado: box(boxes, "36").Abs().String(),
				Cumple: inactive || (outcome != "" && box(boxes, outcome) == box(boxes, "36").Abs())})
		}
	}
	if known && has(boxes, result) && !valorIncierto(boxes, result) && catalog != nil && catalog.Resultado != nil {
		rules = append(rules, registros.Rule{Regla: fmt.Sprintf("|%s| = resultado del catálogo documental", result),
			Declarado: catalog.Resultado, Calculado: box(boxes, result).Abs().String(),
			Cumple: importes.Parse(*catalog.Resultado).Abs() == box(boxes, result).Abs()})
	}
	if len(rules) == 0 {
		return nil
	}
	passed := true
	for _, rule := range rules {
		passed = passed && rule.Cumple
	}
	return &registros.Validation{Modelo: *model, Cumple: passed, Reglas: rules}
}

func valorIncierto(boxes *jsonorden.Object, codigo string) bool {
	valor, ok := boxes.Get(codigo)
	if !ok {
		return true
	}
	texto, ok := valor.(string)
	return !ok || texto == ""
}

type Figure struct {
	Declarado          *string `json:"declarado"`
	Lroe               string  `json:"lroe"`
	LroeCuotaSoportada *string `json:"lroe_cuota_soportada,opcional"`
	CuadraConLroe      *bool   `json:"cuadra_con_lroe"`
}

func (f *Figure) settle() {
	f.CuadraConLroe = nil
	if f.Declarado != nil {
		matches := (importes.Parse(*f.Declarado) - importes.Parse(f.Lroe)).Abs() <= modelos.Redondeo
		f.CuadraConLroe = &matches
	}
}

type Figures struct {
	BaseDevengada  Figure `json:"base_devengada"`
	CuotaDevengada Figure `json:"cuota_devengada"`
	IvaDeducible   Figure `json:"iva_deducible"`
}

func (f *Figures) all() []*Figure {
	return []*Figure{&f.BaseDevengada, &f.CuotaDevengada, &f.IvaDeducible}
}

func (f *Figures) squared() bool {
	for _, figure := range f.all() {
		if figure.CuadraConLroe == nil || !*figure.CuadraConLroe {
			return false
		}
	}
	return true
}

type Quarter struct {
	DeclaracionAmbigua bool                `json:"declaracion_ambigua,omitempty"`
	Trimestre          string              `json:"trimestre"`
	Estado             string              `json:"estado"`
	Declaracion        *string             `json:"declaracion"`
	Liquidacion        *string             `json:"liquidacion"`
	OtrasVersiones     []string            `json:"otras_versiones"`
	Resultado303       *string             `json:"resultado_303"`
	Importes           Figures             `json:"importes"`
	Resultado390       *string             `json:"resultado_390,opcional"`
	FinTrimestre       string              `json:"fin_trimestre"`
	CasillasDeclaradas *jsonorden.Object   `json:"casillas_declaradas,opcional"`
	Simulacion303      *modelos.Simulacion `json:"simulacion_303"`
}

type Paid struct {
	Declarado390     *string `json:"declarado_390"`
	Suma303AIngresar string  `json:"suma_303_a_ingresar"`
}

type Totals struct {
	BaseDevengada  string `json:"base_devengada"`
	CuotaDevengada string `json:"cuota_devengada"`
	IvaDeducible   string `json:"iva_deducible"`
}

type Annual struct {
	Antecedentes303         []modelo390.Antecedente303 `json:"antecedentes_303"`
	Declaracion390          *string                    `json:"declaracion_390"`
	CuotaDevengada390       *string                    `json:"cuota_devengada_390"`
	IvaDeducible390         *string                    `json:"iva_deducible_390"`
	Resultado390            *string                    `json:"resultado_390"`
	IngresadoEn303Casilla99 Paid                       `json:"ingresado_en_303_casilla_99"`
	Suma303                 Totals                     `json:"suma_303"`
	Lroe                    Totals                     `json:"lroe"`
	CasillasDeclaradas      *jsonorden.Object          `json:"casillas_declaradas,opcional"`
	Simulacion390           *modelos.Simulacion        `json:"simulacion_390"`
}

type Year struct {
	Version    int       `json:"version"`
	Ejercicio  int       `json:"ejercicio"`
	Criterio   string    `json:"criterio"`
	Trimestres []Quarter `json:"trimestres"`
	Anual      Annual    `json:"anual"`
}

func quarter(date string) int {
	month, _ := strconv.Atoi(date[5:7])
	return (month-1)/3 + 1
}

var dayMonthYear = regexp.MustCompile(`^(\d{2})/(\d{2})/(\d{4})$`)

// FechaIVA es la fecha que decide el periodo del IVA de una anotación (AAAA-MM-DD). Un gasto con factura se imputa
// cuando se recibe, o en la fecha de la operación si es posterior (NF-IVA art. 99.Cuatro; reglas del borrador del
// 303, casilla 24), y su libro es el del año de recepción; la regularización anual 3.4 se imputa a diciembre
// por el ejercicio del libro, sin inventar una fecha de operación; lo demás, por la fecha de la anotación.
func FechaIVA(record *registros.Lroe) string {
	return modelos.FechaDeduccion(record)
}

func total(values ...*string) string {
	var sum importes.Cents
	for _, value := range values {
		if value != nil {
			sum += importes.Parse(*value)
		}
	}
	return sum.String()
}

func rank(kind string) int {
	if value, ok := priority[kind]; ok {
		return value
	}
	return 2
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

var lineasLroe = map[string]struct{ base, cuota *regexp.Regexp }{
	"gasto": {regexp.MustCompile(`^Base imponible \d+$`), regexp.MustCompile(`^Cuota IVA soportada \d+$`)},
	"ingreso": {regexp.MustCompile(`^D\.Fact\.: Sujeta no exenta\.Base imponible \d+$`),
		regexp.MustCompile(`^D\.Fact\.: Sujeta no exenta\.Cuota impuesto \d+$`)},
}

// baseYCuota suma la base y la cuota de IVA de las líneas de una anotación de gasto o ingreso del LROE; nil si no
// tiene ninguna.
func baseYCuota(record *registros.Lroe) (base, cuota *string) {
	sum := func(pattern *regexp.Regexp) *string {
		var total importes.Cents
		found := false
		for _, key := range record.CamposOrigen.Keys() {
			if pattern.MatchString(key) {
				value, _ := record.CamposOrigen.Get(key)
				text, _ := value.(string)
				total += importes.Of(importes.SpanishMoney(text))
				found = true
			}
		}
		if !found {
			return nil
		}
		return total.Ptr()
	}
	lines := lineasLroe[record.Tipo]
	base, cuota = sum(lines.base), sum(lines.cuota)
	if rectifiedBase, rectifiedQuota := modelos.Rectificado(record); base != nil && (rectifiedBase != 0 || rectifiedQuota != 0) {
		base = (importes.Parse(*base) - rectifiedBase).Ptr()
		if cuota != nil {
			cuota = (importes.Parse(*cuota) - rectifiedQuota).Ptr()
		}
	}
	return base, cuota
}

// VatYear compara cada trimestre con el LROE y recompone el 303 y el 390 desde el LROE; corte es la fecha
// de la última exportación, que decide si un trimestre sin declaración está vencido o en curso, y desde, el primer
// trimestre del 303 («aaaa-nT»; vacío si no se sabe), antes del cual no se pide declaración.
type ContextoIVA struct {
	CompensacionAnterior         importes.Cents
	FuenteCompensacionAnterior   string
	CompensacionAnteriorConocida bool
	RegimenNoSoportado           string
}

func VatYear(year int, corte string, documents []*registros.Document, lroe []*registros.Lroe, desde string) Year {
	return VatYearConContexto(year, corte, documents, lroe, desde, ContextoIVA{CompensacionAnteriorConocida: true})
}

// VatYearConContexto incorpora el saldo documentado anterior y las limitaciones del régimen fiscal.
func VatYearConContexto(year int, corte string, documents []*registros.Document, lroe []*registros.Lroe, desde string, contexto ContextoIVA) Year {
	if !contexto.CompensacionAnteriorConocida && strings.HasPrefix(desde, fmt.Sprintf("%04d-", year)) {
		contexto.CompensacionAnteriorConocida = true
	}
	if contexto.CompensacionAnterior != 0 && contexto.FuenteCompensacionAnterior == "" {
		contexto.CompensacionAnteriorConocida = false
	}
	if !contexto.CompensacionAnteriorConocida {
		contexto.CompensacionAnterior = 0
	}
	var quarters []Quarter
	var simulations []modelos.Simulacion
	var rowsByQuarter []int
	for number := 1; number <= 4; number++ {
		var candidates []*registros.Document
		for _, d := range documents {
			if text(d.ModeloCatalogado) == "303" && text(d.PeriodoCatalogado) == fmt.Sprintf("%dT", number) && d.Boxes() != nil {
				candidates = append(candidates, d)
			}
		}
		slices.SortStableFunc(candidates, func(a, b *registros.Document) int {
			return cmp.Or(cmp.Compare(rank(a.ClaseDocumental), rank(b.ClaseDocumental)), strings.Compare(a.ID, b.ID))
		})
		var chosen *registros.Document
		boxes := &jsonorden.Object{}
		if len(candidates) > 0 {
			chosen, boxes = candidates[0], candidates[0].Boxes()
		}
		var sales, purchases, rows []*registros.Lroe
		for _, r := range lroe {
			fechaDeduccion, fechaDevengo := FechaIVA(r), modelos.FechaDevengo(r)
			if !(strings.HasPrefix(fechaDeduccion, fmt.Sprintf("%04d-", year)) && quarter(fechaDeduccion) == number) && !(strings.HasPrefix(fechaDevengo, fmt.Sprintf("%04d-", year)) && quarter(fechaDevengo) == number) {
				continue
			}
			rows = append(rows, r)
			if text(r.EstadoLroe) != "Correcto" {
				continue
			}
			switch r.Tipo {
			case "ingreso":
				sales = append(sales, r)
			case "gasto":
				purchases = append(purchases, r)
			}
		}
		var salesBase, salesVat, deducted, supported []*string
		for _, r := range sales {
			base, cuota := baseYCuota(r)
			salesBase, salesVat = append(salesBase, base), append(salesVat, cuota)
		}
		for _, r := range purchases {
			for _, key := range r.CamposOrigen.Keys() {
				if deductible.MatchString(key) {
					value, _ := r.CamposOrigen.Get(key)
					deducted = append(deducted, importes.SpanishMoney(value.(string)))
				}
			}
			_, cuota := baseYCuota(r)
			supported = append(supported, cuota)
		}
		figures := Figures{
			BaseDevengada:  Figure{Lroe: total(salesBase...)},
			CuotaDevengada: Figure{Lroe: total(salesVat...)},
			IvaDeducible:   Figure{Lroe: total(deducted...), LroeCuotaSoportada: ptr(total(supported...))},
		}
		if chosen != nil {
			var base importes.Cents
			for _, key := range bases303 {
				base += box(boxes, key)
			}
			figures.BaseDevengada.Declarado = base.Ptr()
			figures.CuotaDevengada.Declarado = box(boxes, "23").Ptr()
			figures.IvaDeducible.Declarado = box(boxes, "30").Ptr()
		}
		for _, figure := range figures.all() {
			figure.settle()
		}
		q := Quarter{Trimestre: fmt.Sprintf("%dT", number), Importes: figures, OtrasVersiones: []string{}}
		switch {
		case chosen == nil:
			q.Estado = "sin_303"
		case rank(chosen.ClaseDocumental) == 2:
			q.Estado = "solo_borrador"
		case figures.squared():
			q.Estado = "cuadra"
		default:
			q.Estado = "difiere"
		}
		if chosen != nil {
			q.Declaracion, q.Liquidacion = &chosen.ID, ptr("303")
			for _, d := range candidates[1:] {
				q.OtrasVersiones = append(q.OtrasVersiones, d.ID)
			}
		}
		if has(boxes, "36") {
			q.Resultado303 = box(boxes, "36").Ptr()
		}
		q.FinTrimestre = quarterEnd(year, number)
		compensation, origin := carried(quarters, simulations)
		if number == 1 {
			compensation, origin = contexto.CompensacionAnterior, contexto.FuenteCompensacionAnterior
		}
		simulation := modelos.Simular303Periodo(lroe, year, number, compensation, origin)
		aplicarContexto(&simulation, contexto, year, number == 1)
		if number > 1 && simulations[len(simulations)-1].Incompleta && (len(quarters) == 0 || quarters[len(quarters)-1].Declaracion == nil || quarters[len(quarters)-1].Resultado303 == nil || quarters[len(quarters)-1].Estado == "solo_borrador") {
			simulation.Incompleta = true
			simulation.Avisos = append(simulation.Avisos, modelos.Aviso{Codigo: "arrastre_incompleto", Gravedad: "alta", Texto: "El saldo procede de una simulación anterior incompleta y necesita revisión.", Fuente: modelos.Fuente303})
		}
		var baseRecompuesta importes.Cents
		for _, casilla := range simulation.Casillas {
			if slices.Contains(bases303, casilla.Casilla) {
				baseRecompuesta += importes.Parse(casilla.Importe)
			}
			switch casilla.Casilla {
			case "23":
				q.Importes.CuotaDevengada.Lroe = casilla.Importe
			case "30":
				q.Importes.IvaDeducible.Lroe = casilla.Importe
			}
		}
		q.Importes.BaseDevengada.Lroe = baseRecompuesta.String()
		for _, figure := range q.Importes.all() {
			figure.settle()
			if simulation.Incompleta {
				figure.CuadraConLroe = nil
			}
		}
		if chosen != nil && rank(chosen.ClaseDocumental) != 2 {
			q.Estado = "difiere"
			if !simulation.Incompleta && q.Importes.squared() {
				q.Estado = "cuadra"
			}
		}
		if chosen != nil {
			q.CasillasDeclaradas = boxes
			simulation = modelos.Comparar(simulation, boxes)
			if fuentes := versionesIncompatibles(chosen, candidates); len(fuentes) > 0 {
				marcarAmbigua(&simulation, fuentes)
				q.Resultado303 = nil
				q.DeclaracionAmbigua = true
			}
			if simulation.Incompleta {
				if q.Estado == "cuadra" {
					q.Estado = "difiere"
				}
				for _, figure := range q.Importes.all() {
					figure.CuadraConLroe = nil
				}
			}
		}
		simulations = append(simulations, simulation)
		rowsByQuarter = append(rowsByQuarter, len(rows))
		quarters = append(quarters, q)
	}
	var annual *registros.Document
	var anuales []*registros.Document
	for _, d := range documents {
		if text(d.ModeloCatalogado) == "390" && d.Boxes().Len() > 0 {
			anuales = append(anuales, d)
			if annual == nil || rank(d.ClaseDocumental) < rank(annual.ClaseDocumental) {
				annual = d
			}
		}
	}
	var prior []*Quarter
	for i := range quarters[:3] {
		if quarters[i].Declaracion != nil && quarters[i].Estado != "solo_borrador" {
			prior = append(prior, &quarters[i])
		}
	}
	last := &quarters[3]
	if annual != nil && last.Declaracion == nil {
		boxes390 := annual.Boxes()
		var base importes.Cents
		for _, key := range bases390 {
			base += box(boxes390, key)
		}
		totals := []importes.Cents{base, box(boxes390, "48"), box(boxes390, "66")}
		for i, figure := range last.Importes.all() {
			value := totals[i]
			for _, q := range prior {
				value -= importes.Parse(*q.Importes.all()[i].Declarado)
			}
			figure.Declarado = value.Ptr()
			figure.settle()
		}
		last.Declaracion, last.Liquidacion = &annual.ID, ptr("390, descontados los 303 del 1T al 3T")
		last.Resultado303, last.Resultado390 = nil, box(boxes390, "110").Ptr()
		last.Estado = "difiere"
		if !simulations[3].Incompleta && (last.Importes.squared() || annualSquared(totals, quarters)) {
			last.Estado = "cuadra"
		}
		if rank(annual.ClaseDocumental) == 2 {
			last.Estado = "solo_borrador"
		}
	}
	var paid importes.Cents
	for _, q := range prior {
		if q.Resultado303 != nil && *q.Resultado303 != "" {
			paid += max(importes.Parse(*q.Resultado303), 0)
		}
	}
	sums := func(pick func(q *Quarter) *Figure, declaredOnly bool) string {
		var values []*string
		for i := range quarters {
			if declaredOnly {
				if quarters[i].Declaracion != nil {
					values = append(values, pick(&quarters[i]).Declarado)
				}
			} else {
				values = append(values, &pick(&quarters[i]).Lroe)
			}
		}
		return total(values...)
	}
	base := func(q *Quarter) *Figure { return &q.Importes.BaseDevengada }
	vat := func(q *Quarter) *Figure { return &q.Importes.CuotaDevengada }
	deductibleVat := func(q *Quarter) *Figure { return &q.Importes.IvaDeducible }
	result := Year{Version: 3, Ejercicio: year, Criterio: VatCriteria + " " + modelos.Criterio, Trimestres: quarters, Anual: Annual{
		IngresadoEn303Casilla99: Paid{Suma303AIngresar: paid.String()},
		Suma303:                 Totals{sums(base, true), sums(vat, true), sums(deductibleVat, true)},
		Lroe:                    Totals{sums(base, false), sums(vat, false), sums(deductibleVat, false)},
	}}
	var paid303 []string
	result.Anual.Antecedentes303 = antecedentesDeclarados303(year, quarters[:3])
	for _, q := range prior {
		if q.Resultado303 != nil {
			paid303 = append(paid303, *q.Resultado303)
		}
	}
	simulation390 := modelos.Simular390(simulations, paid303, contexto.CompensacionAnterior)
	if desde >= fmt.Sprintf("%04d-4T", year) && len(prior) == 0 {
		simulation390.CasillasPropuestas = nil
	}
	aplicarContexto(&simulation390, contexto, year, true)
	var pendientes []string
	for i, trimestre := range quarters[:3] {
		if desde != "" && fmt.Sprintf("%04d-%dT", year, i+1) < desde {
			continue
		}
		if trimestre.Declaracion == nil || trimestre.Estado == "solo_borrador" || trimestre.Resultado303 == nil {
			pendientes = append(pendientes, trimestre.Trimestre)
		}
	}
	if len(pendientes) > 0 {
		simulation390.Incompleta = true
		simulation390.Avisos = append(simulation390.Avisos, modelos.Aviso{Codigo: "pagos_303_pendientes", Gravedad: "alta", Texto: "Faltan resultados declarados del " + strings.Join(pendientes, ", ") + " para completar la casilla 99. Cero provisional no acredita ausencia de ingresos.", Fuente: modelos.Fuente390, Fondo: pendientes})
	}
	if annual != nil {
		result.Anual.CasillasDeclaradas = annual.Boxes()
		simulation390 = modelos.Comparar(modelos.ConIngresosDeclarados(simulation390, annual.Boxes()), annual.Boxes())
		if fuentes := versionesIncompatibles(annual, anuales); len(fuentes) > 0 {
			marcarAmbigua(&simulation390, fuentes)
		}
	} else if deadline, ok := calendario.FinDePlazo("bizkaia", "390", year, "ANUAL"); ok && corte > deadline &&
		(desde == "" || strconv.Itoa(year) >= desde[:4]) {
		simulation390.Avisos = append([]modelos.Aviso{{Codigo: "sin_declaracion", Gravedad: "alta",
			Texto: "El plazo del 390 terminó el " + spanishDate(deadline) + " y no hay 390 en el archivo."}}, simulation390.Avisos...)
	}
	if simulation390.Incompleta || slices.Contains(simulation390.CasillasPropuestas, "110") {
		if last.Estado == "cuadra" {
			last.Estado = "comparacion_pendiente"
		}
		if simulation390.Incompleta {
			for _, figure := range last.Importes.all() {
				figure.CuadraConLroe = nil
			}
		}
	}
	result.Anual.Simulacion390 = &simulation390
	moved := movedPurchases(year, lroe)
	for i := range quarters {
		simulations[i].Avisos = append(periodWarnings(quarters[i], year, i+1, corte, desde, annual != nil, rowsByQuarter[i]), simulations[i].Avisos...)
		simulations[i].Avisos = append(simulations[i].Avisos, moved[i+1]...)
		quarters[i].Simulacion303 = &simulations[i]
	}
	if annual != nil {
		boxes390 := annual.Boxes()
		result.Anual.Declaracion390 = &annual.ID
		result.Anual.CuotaDevengada390 = box(boxes390, "48").Ptr()
		result.Anual.IvaDeducible390 = box(boxes390, "66").Ptr()
		result.Anual.Resultado390 = box(boxes390, "110").Ptr()
		result.Anual.IngresadoEn303Casilla99.Declarado390 = box(boxes390, "99").Ptr()
	}
	return result
}

func ptr(value string) *string { return &value }

// annualSquared dice si la base, la cuota devengada (48) y lo deducible (66) del 390 cuadran con el libro del año: el
// 390 es la autoliquidación final y regulariza lo que los 303 dejaron de más o de menos.
func annualSquared(declared []importes.Cents, quarters []Quarter) bool {
	for i, declaredValue := range declared {
		var book importes.Cents
		for q := range quarters {
			book += importes.Parse(quarters[q].Importes.all()[i].Lroe)
		}
		if (declaredValue - book).Abs() > modelos.Redondeo {
			return false
		}
	}
	return true
}

func spanishDate(iso string) string {
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[:4]
}

// movedPurchases avisa, en el trimestre de expedición y en el de recepción, de cada gasto que se imputa a un trimestre
// distinto del de su factura.
func movedPurchases(year int, lroe []*registros.Lroe) map[int][]modelos.Aviso {
	result := map[int][]modelos.Aviso{}
	for _, r := range lroe {
		vat := FechaIVA(r)
		if r.Tipo != "gasto" || text(r.EstadoLroe) != "Correcto" || vat[:4] != strconv.Itoa(year) ||
			(r.Fecha[:4] == vat[:4] && quarter(r.Fecha) == quarter(vat)) {
			continue
		}
		var amount importes.Cents
		for _, key := range r.CamposOrigen.Keys() {
			if deductible.MatchString(key) {
				value, _ := r.CamposOrigen.Get(key)
				text, _ := value.(string)
				amount += importes.Of(importes.SpanishMoney(text))
			}
		}
		number := strings.TrimSpace(text(r.Serie) + " " + text(r.Numero))
		target := fmt.Sprintf("%dT", quarter(vat))
		received := modelos.Aviso{Codigo: "imputado_por_recepcion", Gravedad: "media", Registros: []string{r.ID},
			Fondo: []string{number, r.Fecha, vat}, Texto: fmt.Sprintf("La factura %s se expidió el %s y se recibió el %s: sus %s € "+
				"deducibles van en este trimestre (NF-IVA art. 99.Cuatro).", number, spanishDate(r.Fecha), spanishDate(vat), amount.Euros())}
		result[quarter(vat)] = append(result[quarter(vat)], received)
		if r.Fecha[:4] == vat[:4] {
			issued := received
			issued.Texto = fmt.Sprintf("La factura %s se expidió en este trimestre y se recibió el %s: sus %s € deducibles van "+
				"en el %s, no en este.", number, spanishDate(vat), amount.Euros(), target)
			result[quarter(r.Fecha)] = append(result[quarter(r.Fecha)], issued)
		}
	}
	return result
}

func quarterEnd(year, number int) string {
	last := time.Date(year, time.Month(number*3+1), 0, 0, 0, 0, 0, time.UTC)
	return last.Format("2006-01-02")
}

// carried da el saldo a compensar que entra en la casilla 34: el del 303 presentado del trimestre anterior y, si no
// lo hay, el del 303 recompuesto.
func carried(previous []Quarter, simulations []modelos.Simulacion) (importes.Cents, string) {
	if len(previous) == 0 {
		return 0, ""
	}
	last := previous[len(previous)-1]
	if last.Declaracion != nil && last.Estado != "solo_borrador" && last.Resultado303 != nil {
		if last.CasillasDeclaradas != nil {
			if box(last.CasillasDeclaradas, "39") != 0 {
				return 0, "el 303 anterior solicita devolución"
			}
			if has(last.CasillasDeclaradas, "38") {
				return max(0, box(last.CasillasDeclaradas, "38")), fmt.Sprintf("el 303 del %s presentado", last.Trimestre)
			}
		}
		return max(0, -importes.Parse(*last.Resultado303)), fmt.Sprintf("el 303 del %s presentado", last.Trimestre)
	}
	for _, item := range simulations[len(simulations)-1].Casillas {
		if item.Casilla == "36" {
			return max(0, -importes.Parse(item.Importe)), fmt.Sprintf("el 303 del %s recompuesto", last.Trimestre)
		}
	}
	return 0, ""
}

// periodWarnings avisa del trimestre sin 303 presentado cuando ya venció su plazo; el cuarto se liquida en el 390
// cuando lo hay, y antes del primer trimestre de la obligación no se pide nada.
func periodWarnings(q Quarter, year, number int, corte, desde string, annual bool, rows int) []modelos.Aviso {
	if desde != "" && fmt.Sprintf("%d-%dT", year, number) < desde {
		return nil
	}
	deadline, known := calendario.FinDePlazo("bizkaia", "303", year, fmt.Sprintf("%dT", number))
	expired := known && corte > deadline
	switch {
	case number == 4 && annual:
		return nil
	case q.Estado == "solo_borrador":
		return []modelos.Aviso{{Codigo: "solo_borrador", Gravedad: "media", Texto: "Solo hay un borrador del 303: las diferencias se " +
			"miden contra él, no contra una declaración presentada."}}
	case q.Estado == "sin_303" && number < 4 && expired && rows == 0:
		return []modelos.Aviso{{Codigo: "sin_declaracion", Gravedad: "media", Texto: "Sin registros en el LROE ni 303 en el archivo: " +
			"comprobar si había actividad."}}
	case q.Estado == "sin_303" && number < 4 && expired:
		return []modelos.Aviso{{Codigo: "sin_declaracion", Gravedad: "alta", Texto: "El plazo terminó el " + spanishDate(deadline) +
			" y no hay 303 en el archivo."}}
	case q.Estado == "sin_303" && number < 4 && known && corte > q.FinTrimestre:
		return []modelos.Aviso{{Codigo: "en_curso", Gravedad: "baja", Texto: "Trimestre terminado: el 303 se presenta hasta el " +
			spanishDate(deadline) + "; el recompuesto es provisional."}}
	case q.Estado == "sin_303":
		return []modelos.Aviso{{Codigo: "en_curso", Gravedad: "baja", Texto: "Trimestre en curso o pendiente del 390: el 303 recompuesto es provisional."}}
	}
	return nil
}

var (
	registroJustificante = regexp.MustCompile(`Número de registro:\s*([A-Z0-9]+)`)
	fechaJustificante    = regexp.MustCompile(`Fecha y hora de presentación:\s*(\d{2})[/-](\d{2})[/-](\d{4}) (\d{2}:\d{2}:\d{2})`)
)

// Justificante lee del texto de un justificante de registro de la sede su número de registro y la fecha y hora de
// presentación (AAAA-MM-DD hh:mm:ss); vacíos si no los trae.
func Justificante(text string) (registro, presentacion string) {
	if match := registroJustificante.FindStringSubmatch(text); match != nil {
		registro = match[1]
	}
	if match := fechaJustificante.FindStringSubmatch(text); match != nil {
		presentacion = match[3] + "-" + match[2] + "-" + match[1] + " " + match[4]
	}
	return registro, presentacion
}

// AssistanceDocument indica si una fuente de asistencia de ese tipo documenta un PDF de Hacienda.
func AssistanceDocument(kind string) bool {
	return kind == "documento_original" || kind == "justificante_presentacion" || kind == "borrador_sin_presentar"
}

// PendingCatalog da los PDF que no están en el catálogo ni documentados en asistencia, y cuántos están solo en
// asistencia.
func PendingCatalog(pdfs []string, catalogued, documented map[string]bool) ([]string, int) {
	var pending []string
	onlyDocumented := 0
	for _, pdf := range pdfs {
		switch {
		case catalogued[pdf]:
		case documented[pdf]:
			onlyDocumented++
		default:
			pending = append(pending, pdf)
		}
	}
	return pending, onlyDocumented
}

func aplicarContexto(simulacion *modelos.Simulacion, contexto ContextoIVA, year int, usaSaldoAnterior bool) {
	if usaSaldoAnterior && !contexto.CompensacionAnteriorConocida {
		simulacion.Incompleta = true
		simulacion.Avisos = append(simulacion.Avisos, modelos.Aviso{Codigo: "saldo_anterior_desconocido", Gravedad: "alta", Texto: fmt.Sprintf("Falta acreditar "+
			"el saldo a compensar de %d: hace falta el justificante del 390 de %d con su resultado. Se muestra cero provisional y "+
			"el resultado está incompleto.", year-1, year-1), Fuente: modelos.Fuente390})
	}
	if contexto.RegimenNoSoportado != "" {
		simulacion.Incompleta = true
		simulacion.Avisos = append(simulacion.Avisos, modelos.Aviso{Codigo: "regimen_no_soportado", Gravedad: "alta", Texto: contexto.RegimenNoSoportado, Fuente: modelos.Fuente303})
	}
}

func versionesIncompatibles(elegida *registros.Document, versiones []*registros.Document) []string {
	if elegida == nil || rank(elegida.ClaseDocumental) == 2 {
		return nil
	}
	datos := func(documento *registros.Document) map[string]any {
		resultado := map[string]any{}
		for _, clave := range documento.Boxes().Keys() {
			valor, _ := documento.Boxes().Get(clave)
			resultado[clave] = valor
		}
		return resultado
	}
	referencia := datos(elegida)
	fuentes := []string{}
	for _, documento := range versiones {
		if documento.ID != elegida.ID && rank(documento.ClaseDocumental) == rank(elegida.ClaseDocumental) && !reflect.DeepEqual(referencia, datos(documento)) {
			fuentes = append(fuentes, documento.ID)
		}
	}
	if len(fuentes) > 0 {
		fuentes = append(fuentes, elegida.ID)
		slices.Sort(fuentes)
	}
	return fuentes
}

func marcarAmbigua(simulacion *modelos.Simulacion, fuentes []string) {
	simulacion.Incompleta = true
	simulacion.Avisos = append(simulacion.Avisos, modelos.Aviso{Codigo: "declaracion_ambigua", Gravedad: "alta", Texto: "Hay presentaciones del mismo rango con casillas incompatibles. Falta acreditar cuál está vigente; la comparación es provisional y no determina el saldo declarado.", Fondo: fuentes, Fuente: strings.Join(fuentes, ", ")})
}
