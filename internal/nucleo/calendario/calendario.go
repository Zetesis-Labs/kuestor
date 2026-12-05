// Package calendario convierte las obligaciones censales de un obligado (qué modelos presenta y desde cuándo) en
// vencimientos con plazo y estado, cruzados con las declaraciones que constan en el archivo. Los plazos son los de
// cada territorio; no se infiere ninguna obligación: solo se desarrollan las declaradas.
package calendario

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const Criterio = "Cada obligación configurada (modelo, periodicidad y primer periodo) produce un " +
	"vencimiento por periodo hasta el periodo en curso, con el plazo de presentación del territorio. Un vencimiento está " +
	"presentado si el archivo tiene una declaración o justificante de ese modelo, ejercicio y periodo; si no, está en curso " +
	"mientras el periodo no termina, pendiente hasta que abre el plazo, en plazo dentro de él y vencido después. En Bizkaia " +
	"el cuarto trimestre del IVA se liquida en el 390, así que el 303 solo tiene tres vencimientos al año. Es un calendario " +
	"de plazos, no una validación de la obligación de presentar. Un plazo que acaba en sábado, domingo o día inhábil " +
	"acaba el siguiente día hábil (Ley 39/2015, art. 30.5, supletoria por la NF 2/2005, art. 6.4; nota del calendario " +
	"fiscal de Bizkaia); con los días inhábiles del año sin publicar, o la campaña de la renta sin orden foral, el plazo " +
	"es provisional. Las periódicas que vencerían en enero acaban el 31 (DF 112/2009, disposición adicional primera). " +
	"La fecha de presentación sale del justificante; si es posterior al fin de plazo, la presentación fue fuera de plazo."

// Obligacion es lo que el titular declara que le toca presentar.
type Obligacion struct {
	Modelo       string `json:"modelo"`
	Nombre       string `json:"nombre"`
	Periodicidad string `json:"periodicidad"`
	Desde        string `json:"primer_periodo"`
	Hasta        string `json:"ultimo_periodo,opcional"`
	Fuente       string `json:"fuente,opcional"`
}

// Presentada es una declaración o justificante que consta en el archivo.
type Presentada struct {
	Modelo       string
	Ejercicio    int
	Periodo      string
	Documento    string
	Justificante string
	Registro     string
	Presentacion string
}

// Vencimiento es un periodo de una obligación con su plazo y su estado a una fecha.
type Vencimiento struct {
	Modelo            string   `json:"modelo"`
	Nombre            string   `json:"nombre"`
	Ejercicio         int      `json:"ejercicio"`
	Periodo           string   `json:"periodo"`
	PlazoInicio       string   `json:"plazo_inicio"`
	PlazoFin          string   `json:"plazo_fin"`
	Estado            string   `json:"estado"`
	Documento         string   `json:"documento"`
	Justificante      string   `json:"justificante"`
	Registro          string   `json:"registro"`
	Dias              int      `json:"dias"`
	PlazoProvisional  bool     `json:"plazo_provisional,opcional"`
	Notas             []string `json:"notas,opcional"`
	FechaPresentacion string   `json:"fecha_presentacion,opcional"`
	FueraDePlazo      bool     `json:"fuera_de_plazo,opcional"`
	BimestreTruncado  bool     `json:"bimestre_truncado,opcional"`
	PlazoFuente       string   `json:"plazo_fuente,opcional"`
	CalendarioFuente  string   `json:"calendario_fuente,opcional"`
}

// CalendarioEjercicio aporta días inhábiles y plazos publicados para el año de vencimiento.
type CalendarioEjercicio struct {
	Territorio       string          `json:"territorio"`
	Ejercicio        int             `json:"ejercicio"`
	DiasInhabiles    []string        `json:"dias_inhabiles"`
	Fuente           string          `json:"fuente"`
	Confirmado       bool            `json:"confirmado"`
	PlazosEspeciales []PlazoEspecial `json:"plazos_especiales"`
}

// PlazoEspecial sustituye el plazo de un modelo y período de declaración concreto.
type PlazoEspecial struct {
	Modelo               string `json:"modelo"`
	EjercicioDeclaracion int    `json:"ejercicio_declaracion"`
	Periodo              string `json:"periodo"`
	PlazoInicio          string `json:"plazo_inicio"`
	PlazoFin             string `json:"plazo_fin"`
	Fuente               string `json:"fuente"`
	Confirmado           bool   `json:"confirmado"`
}

type plazo struct {
	mesInicio, diaInicio, mesFin, diaFin int
	anioSiguiente                        bool
}

type plazos struct {
	trimestral       map[string]map[int]plazo
	anual            map[string]plazo
	porAnio          map[string]map[int]plazo
	inhabiles        map[int][]string
	fuentesInhabiles map[int]string
	notas            map[string]string
	liquidados       map[string]map[int]string
}

var territorios = map[string]plazos{
	"bizkaia": {
		trimestral: map[string]map[int]plazo{
			"303": {1: {4, 1, 4, 25, false}, 2: {7, 1, 7, 25, false}, 3: {10, 1, 10, 25, false}},
			"110": {1: {4, 1, 4, 25, false}, 2: {7, 1, 7, 25, false}, 3: {10, 1, 10, 25, false}, 4: {1, 1, 1, 31, true}},
			"349": {1: {4, 1, 4, 25, false}, 2: {7, 1, 7, 25, false}, 3: {10, 1, 10, 25, false}, 4: {1, 1, 1, 31, true}},
			"130": {1: {4, 1, 4, 25, false}, 2: {7, 1, 7, 25, false}, 3: {10, 1, 10, 25, false}, 4: {1, 1, 1, 31, true}},
		},
		liquidados: map[string]map[int]string{"303": {4: "390"}},
		anual: map[string]plazo{
			"390":  {1, 1, 1, 31, true},
			"190":  {1, 1, 1, 31, true},
			"IRPF": {4, 1, 6, 30, true},
			"140":  {1, 1, 1, 31, true},
		},
		porAnio: map[string]map[int]plazo{
			"IRPF": {2025: {4, 10, 6, 30, true}, 2026: {4, 15, 6, 30, true}},
		},
		inhabiles: map[int][]string{
			2026: {"2026-01-01", "2026-01-06", "2026-03-19", "2026-04-02", "2026-04-03", "2026-04-06", "2026-05-01",
				"2026-07-25", "2026-07-31", "2026-08-15", "2026-08-28", "2026-10-12", "2026-12-08", "2026-12-24",
				"2026-12-25", "2026-12-31"},
			2027: {"2027-01-01", "2027-01-06", "2027-03-25", "2027-03-26", "2027-03-29", "2027-05-01",
				"2027-07-31", "2027-08-27", "2027-10-07", "2027-10-12", "2027-11-01", "2027-12-06",
				"2027-12-08", "2027-12-24", "2027-12-25", "2027-12-31"},
		},
		fuentesInhabiles: map[int]string{
			2026: "https://www.bizkaia.eus/lehendakaritza/Bao_bob/2025/10/14/I-1066_cas.pdf",
			2027: "https://www.bizkaia.eus/lehendakaritza/Bao_bob/2026/10/06/I-1132_cas.pdf",
		},
		notas: map[string]string{
			"303": "Antes de presentarlo, las operaciones del trimestre tienen que estar anotadas en el LROE (DF 205/2008, art. 39 nonies).",
			"IRPF": "El borrador de la renta toma lo que conste en el LROE a principios de marzo (preguntas frecuentes de Batuz, n.º " +
				"284): conviene tener el libro del ejercicio completo antes del 01/03/%d.",
		},
	},
}

// Vencimientos desarrolla las obligaciones hasta el periodo que contiene hoy y las cruza con lo presentado.
func Vencimientos(territorio string, obligaciones []Obligacion, presentadas []Presentada, hoy string) ([]Vencimiento, error) {
	return VencimientosConCalendarios(territorio, obligaciones, presentadas, hoy, nil)
}

// VencimientosConCalendarios calcula vencimientos usando los calendarios publicados que se le entregan.
func VencimientosConCalendarios(territorio string, obligaciones []Obligacion, presentadas []Presentada, hoy string, calendarios []CalendarioEjercicio) ([]Vencimiento, error) {
	rules, ok := territorios[strings.ToLower(territorio)]
	if !ok {
		return nil, fmt.Errorf("sin plazos para el territorio %q", territorio)
	}
	today, err := time.Parse(time.DateOnly, hoy)
	if err != nil {
		return nil, fmt.Errorf("hoy %q: %w", hoy, err)
	}
	if err := ValidarObligaciones(territorio, obligaciones, hoy); err != nil {
		return nil, err
	}
	rules.inhabiles = cloneInhabiles(rules.inhabiles)
	rules.fuentesInhabiles = cloneFuentes(rules.fuentesInhabiles)
	seenCalendars := map[int]bool{}
	seenSpecials := map[string]bool{}
	for _, calendar := range calendarios {
		if calendar.Territorio != strings.ToLower(territorio) {
			return nil, fmt.Errorf("calendario %d: territorio %q no coincide con %q", calendar.Ejercicio, calendar.Territorio, territorio)
		}
		if err := validarCalendario(calendar); err != nil {
			return nil, err
		}
		if seenCalendars[calendar.Ejercicio] {
			return nil, fmt.Errorf("calendario %d duplicado", calendar.Ejercicio)
		}
		seenCalendars[calendar.Ejercicio] = true
		for _, special := range calendar.PlazosEspeciales {
			key := clave(special.Modelo, special.EjercicioDeclaracion, special.Periodo)
			if seenSpecials[key] {
				return nil, fmt.Errorf("plazo especial %s duplicado", key)
			}
			seenSpecials[key] = true
		}
		if len(calendar.DiasInhabiles) > 0 {
			if calendar.Confirmado {
				rules.inhabiles[calendar.Ejercicio] = slices.Clone(calendar.DiasInhabiles)
			} else {
				delete(rules.inhabiles, calendar.Ejercicio)
			}
			rules.fuentesInhabiles[calendar.Ejercicio] = calendar.Fuente
		}
	}
	filed := map[string]Presentada{}
	for _, item := range presentadas {
		key := clave(item.Modelo, item.Ejercicio, item.Periodo)
		current, ok := filed[key]
		if !ok {
			filed[key] = item
			continue
		}
		if current.Documento == "" || (item.Justificante == "" && item.Documento != "" && current.Justificante != "") {
			current.Documento = item.Documento
		}
		if item.Justificante != "" && (current.Justificante == "" || (current.Registro == "" && item.Registro != "")) {
			current.Justificante, current.Registro, current.Presentacion = item.Justificante, item.Registro, item.Presentacion
		}
		filed[key] = current
	}
	var result []Vencimiento
	for _, obligation := range obligaciones {
		items, err := desarrollar(rules, obligation, today)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			deadline, _ := time.Parse(time.DateOnly, item.PlazoFin)
			item.CalendarioFuente = rules.fuentesInhabiles[deadline.Year()]
			for _, calendar := range calendarios {
				if calendar.Territorio != strings.ToLower(territorio) {
					continue
				}
				for _, special := range calendar.PlazosEspeciales {
					if special.Modelo != item.Modelo || special.EjercicioDeclaracion != item.Ejercicio || special.Periodo != item.Periodo {
						continue
					}
					item.PlazoInicio, item.PlazoFin = special.PlazoInicio, special.PlazoFin
					item.PlazoProvisional = !special.Confirmado || !calendar.Confirmado
					item.PlazoFuente = special.Fuente
					item.CalendarioFuente = rules.fuentesInhabiles[calendar.Ejercicio]
					if special.Fuente != "" {
						item.Notas = append(item.Notas, "Plazo aportado: "+special.Fuente+". Compruebe la publicación oficial antes de actuar.")
					}
					end, _ := time.Parse(time.DateOnly, item.PlazoFin)
					item.Dias = int(end.Sub(today).Hours() / 24)
					item.Estado = estado(item.PlazoInicio, item.PlazoFin, today, item.Ejercicio, item.Periodo)
				}
			}
			if hit, ok := filed[clave(item.Modelo, item.Ejercicio, item.Periodo)]; ok {
				item.Estado, item.Documento, item.Justificante, item.Registro = "presentada", hit.Documento, hit.Justificante, hit.Registro
				item.FechaPresentacion = hit.Presentacion
				item.FueraDePlazo = len(hit.Presentacion) >= 10 && hit.Presentacion[:10] > item.PlazoFin
			}
			result = append(result, item)
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].PlazoFin != result[j].PlazoFin {
			return result[i].PlazoFin < result[j].PlazoFin
		}
		return result[i].Modelo < result[j].Modelo
	})
	return result, nil
}

func desarrollar(rules plazos, o Obligacion, today time.Time) ([]Vencimiento, error) {
	switch o.Periodicidad {
	case "mensual", "bimestre_truncado":
		fromYear, fromMonth, _ := mes(o.Desde)
		toYear, toMonth := today.Year(), int(today.Month())
		if o.Hasta != "" {
			toYear, toMonth, _ = mes(o.Hasta)
		}
		if toYear > today.Year() || toYear == today.Year() && toMonth > int(today.Month()) {
			toYear, toMonth = today.Year(), int(today.Month())
		}
		var result []Vencimiento
		for year := fromYear; year <= toYear; year++ {
			for month := 1; month <= 12; month++ {
				if year == fromYear && month < fromMonth || year == toYear && month > toMonth {
					continue
				}
				if o.Periodicidad == "bimestre_truncado" && month != 2 && month != 5 && month != 8 && month != 11 {
					continue
				}
				period := fmt.Sprintf("%02d", month)
				deadlineMonth, deadlineYear := month+1, year
				if deadlineMonth == 13 {
					deadlineMonth, deadlineYear = 1, year+1
				}
				if month == 7 || month == 8 {
					deadlineMonth = 9
				}
				deadlineDay := 25
				if month == 12 {
					deadlineDay = 31
				}
				startMonth := deadlineMonth
				if month == 7 {
					startMonth = 8
				}
				rule := plazo{startMonth, 1, deadlineMonth, deadlineDay, deadlineYear > year}
				end := time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC)
				item := rules.vencimiento(o, year, period, rule, end, today)
				item.BimestreTruncado = o.Periodicidad == "bimestre_truncado"
				if item.BimestreTruncado {
					item.Notas = append(item.Notas, fmt.Sprintf("Trimestre truncado: meses %02d y %02d.", month-1, month))
				}
				result = append(result, item)
			}
		}
		return result, nil
	case "trimestral":
		table, ok := rules.trimestral[o.Modelo]
		if !ok {
			return nil, fmt.Errorf("modelo %s: sin plazo trimestral conocido", o.Modelo)
		}
		fromYear, fromQuarter, err := trimestre(o.Desde)
		if err != nil {
			return nil, fmt.Errorf("obligación %s: desde %q: %w", o.Modelo, o.Desde, err)
		}
		toYear, toQuarter := today.Year(), (int(today.Month())-1)/3+1
		if o.Hasta != "" {
			if toYear, toQuarter, err = trimestre(o.Hasta); err != nil {
				return nil, fmt.Errorf("obligación %s: hasta %q: %w", o.Modelo, o.Hasta, err)
			}
		}
		if toYear > today.Year() || toYear == today.Year() && toQuarter > (int(today.Month())-1)/3+1 {
			toYear, toQuarter = today.Year(), (int(today.Month())-1)/3+1
		}
		var result []Vencimiento
		for year := fromYear; year <= toYear; year++ {
			for quarter := 1; quarter <= 4; quarter++ {
				if (year == fromYear && quarter < fromQuarter) || (year == toYear && quarter > toQuarter) {
					continue
				}
				rule, ok := table[quarter]
				if !ok {
					continue
				}
				end := time.Date(year, time.Month(quarter*3+1), 0, 0, 0, 0, 0, time.UTC)
				result = append(result, rules.vencimiento(o, year, fmt.Sprintf("%dT", quarter), rule, end, today))
			}
		}
		return result, nil
	case "anual":
		rule, ok := rules.anual[o.Modelo]
		if !ok {
			return nil, fmt.Errorf("modelo %s: sin plazo anual conocido", o.Modelo)
		}
		fromYear, err := strconv.Atoi(o.Desde)
		if err != nil {
			return nil, fmt.Errorf("obligación %s: desde %q debe ser un año", o.Modelo, o.Desde)
		}
		toYear := today.Year()
		if o.Hasta != "" {
			if toYear, err = strconv.Atoi(o.Hasta); err != nil {
				return nil, fmt.Errorf("obligación %s: hasta %q debe ser un año", o.Modelo, o.Hasta)
			}
		}
		if toYear > today.Year() {
			toYear = today.Year()
		}
		var result []Vencimiento
		for year := fromYear; year <= toYear; year++ {
			end := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
			result = append(result, rules.vencimiento(o, year, "ANUAL", rule, end, today))
		}
		return result, nil
	}
	return nil, fmt.Errorf("obligación %s: periodicidad %q desconocida (trimestral o anual)", o.Modelo, o.Periodicidad)
}

func (rules plazos) vencimiento(o Obligacion, year int, periodo string, rule plazo, periodEnd, today time.Time) Vencimiento {
	deadlineYear := year
	if rule.anioSiguiente {
		deadlineYear++
	}
	provisional := false
	if yearly, ok := rules.porAnio[o.Modelo]; ok {
		if fixed, published := yearly[deadlineYear]; published {
			rule = fixed
		} else {
			provisional = true
		}
	}
	start := time.Date(deadlineYear, time.Month(rule.mesInicio), rule.diaInicio, 0, 0, 0, 0, time.UTC)
	end, known := rules.habil(time.Date(deadlineYear, time.Month(rule.mesFin), rule.diaFin, 0, 0, 0, 0, time.UTC))
	provisional = provisional || !known
	var notes []string
	if note, ok := rules.notas[o.Modelo]; ok {
		if strings.Contains(note, "%d") {
			note = fmt.Sprintf(note, year+1)
		}
		notes = append(notes, note)
	}
	estado := "en_curso"
	switch {
	case today.After(end):
		estado = "vencida"
	case !today.Before(start):
		estado = "en_plazo"
	case today.After(periodEnd):
		estado = "pendiente"
	}
	return Vencimiento{Modelo: o.Modelo, Nombre: o.Nombre, Ejercicio: year, Periodo: periodo,
		PlazoInicio: start.Format(time.DateOnly), PlazoFin: end.Format(time.DateOnly), Estado: estado,
		Dias: int(end.Sub(today).Hours() / 24), PlazoProvisional: provisional, Notas: notes,
		PlazoFuente: fuentePlazo(o.Modelo)}
}

// habil corre un fin de plazo que cae en sábado, domingo o día inhábil al siguiente día hábil; dice además si los días
// inhábiles de ese año están publicados.
func (rules plazos) habil(day time.Time) (time.Time, bool) {
	for {
		holidays, known := rules.inhabiles[day.Year()]
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday && !slices.Contains(holidays, day.Format(time.DateOnly)) {
			return day, known
		}
		day = day.AddDate(0, 0, 1)
	}
}

// LiquidadoEn da el modelo anual en el que se liquida un trimestre («1T» a «4T») que en el territorio no tiene
// declaración propia, como el cuarto del 303 en Bizkaia, que va en el 390; falso si la tiene o no se conoce.
func LiquidadoEn(territorio, modelo, periodo string) (string, bool) {
	if len(periodo) != 2 || periodo[1] != 'T' {
		return "", false
	}
	anual, ok := territorios[strings.ToLower(territorio)].liquidados[modelo][int(periodo[0]-'0')]
	return anual, ok
}

// FinDePlazo da el último día para presentar un modelo de un periodo («1T» a «4T» o «ANUAL») en un territorio, ya
// corrido al siguiente día hábil; falso si el territorio o el modelo no tienen plazo conocido.
func FinDePlazo(territorio, modelo string, ejercicio int, periodo string) (string, bool) {
	rules, ok := territorios[strings.ToLower(territorio)]
	if !ok {
		return "", false
	}
	var rule plazo
	if periodo == "ANUAL" {
		rule, ok = rules.anual[modelo]
	} else if len(periodo) == 2 && periodo[1] == 'T' {
		rule, ok = rules.trimestral[modelo][int(periodo[0]-'0')]
	} else if modelo == "349" && len(periodo) == 2 {
		month, err := strconv.Atoi(periodo)
		if err != nil || month < 1 || month > 12 || fmt.Sprintf("%02d", month) != periodo {
			return "", false
		}
		deadlineMonth, nextYear := month+1, false
		if month == 12 {
			deadlineMonth, nextYear = 1, true
		}
		if month == 7 || month == 8 {
			deadlineMonth = 9
		}
		day := 25
		if month == 12 {
			day = 31
		}
		startMonth := deadlineMonth
		if month == 7 {
			startMonth = 8
		}
		rule, ok = plazo{startMonth, 1, deadlineMonth, day, nextYear}, true
	} else {
		ok = false
	}
	if !ok {
		return "", false
	}
	return rules.vencimiento(Obligacion{Modelo: modelo}, ejercicio, periodo, rule, time.Time{}, time.Time{}).PlazoFin, true
}

func trimestre(value string) (int, int, error) {
	year, quarter, ok := strings.Cut(value, "-")
	if !ok || len(year) != 4 || len(quarter) != 2 || quarter[1] != 'T' || quarter[0] < '1' || quarter[0] > '4' {
		return 0, 0, fmt.Errorf("se espera AAAA-nT")
	}
	y, err := strconv.Atoi(year)
	if err != nil {
		return 0, 0, fmt.Errorf("se espera AAAA-nT")
	}
	return y, int(quarter[0] - '0'), nil
}

func clave(modelo string, ejercicio int, periodo string) string {
	return modelo + "|" + strconv.Itoa(ejercicio) + "|" + periodo
}

// ValidarObligaciones comprueba modelos, intervalos y meses cubiertos sin duplicidades.
func ValidarObligaciones(territorio string, obligaciones []Obligacion, hoy string) error {
	if strings.ToLower(territorio) != "bizkaia" {
		return fmt.Errorf("sin plazos para el territorio %q", territorio)
	}
	_, err := time.Parse(time.DateOnly, hoy)
	if err != nil {
		return fmt.Errorf("hoy %q: %w", hoy, err)
	}
	covered := map[string]bool{}
	for _, o := range obligaciones {
		allowed := map[string]string{"303": "trimestral", "390": "anual", "110": "trimestral", "130": "trimestral", "190": "anual", "IRPF": "anual", "140": "anual"}
		if o.Modelo == "349" {
			if o.Periodicidad != "trimestral" && o.Periodicidad != "mensual" && o.Periodicidad != "bimestre_truncado" {
				return fmt.Errorf("modelo 349: periodicidad %q no admitida", o.Periodicidad)
			}
		} else if allowed[o.Modelo] == "" || allowed[o.Modelo] != o.Periodicidad {
			return fmt.Errorf("modelo %s: periodicidad %q no admitida", o.Modelo, o.Periodicidad)
		}
		var start, end int
		parse := func(s string) (int, error) {
			switch o.Periodicidad {
			case "anual":
				if len(s) != 4 {
					return 0, fmt.Errorf("se espera AAAA")
				}
				y, err := strconv.Atoi(s)
				if err != nil || y < 1900 || y > 2099 {
					return 0, fmt.Errorf("se espera AAAA")
				}
				return y*12 + 1, nil
			case "trimestral":
				y, q, err := trimestre(s)
				if err != nil || y < 1900 || y > 2099 {
					return 0, fmt.Errorf("se espera AAAA-nT")
				}
				return y*12 + (q-1)*3 + 1, nil
			default:
				y, m, err := mes(s)
				if err != nil {
					return 0, err
				}
				if o.Periodicidad == "bimestre_truncado" && m != 2 && m != 5 && m != 8 && m != 11 {
					return 0, fmt.Errorf("el trimestre truncado termina en 02, 05, 08 u 11")
				}
				return y*12 + m, nil
			}
		}
		if start, err = parse(o.Desde); err != nil {
			return fmt.Errorf("obligación %s: desde %q: %w", o.Modelo, o.Desde, err)
		}
		end = 2099*12 + 12
		if o.Hasta != "" {
			if end, err = parse(o.Hasta); err != nil {
				return fmt.Errorf("obligación %s: hasta %q: %w", o.Modelo, o.Hasta, err)
			}
		}
		if o.Periodicidad == "bimestre_truncado" && (o.Hasta == "" || start != end) {
			return fmt.Errorf("modelo 349: trimestre truncado requiere desde y hasta iguales")
		}
		if start > end {
			return fmt.Errorf("obligación %s: desde posterior a hasta", o.Modelo)
		}
		for marker := start; marker <= end; marker++ {
			month := (marker-1)%12 + 1
			if o.Periodicidad == "anual" && month != 1 || o.Periodicidad == "trimestral" && (month-1)%3 != 0 || o.Periodicidad == "bimestre_truncado" && month != 2 && month != 5 && month != 8 && month != 11 {
				continue
			}
			if o.Modelo == "303" && o.Periodicidad == "trimestral" && month == 10 {
				continue
			}
			first, last := marker, marker
			if o.Periodicidad == "anual" {
				last = marker + 11
			}
			if o.Periodicidad == "trimestral" {
				last = marker + 2
			}
			if o.Periodicidad == "bimestre_truncado" {
				first = marker - 1
			}
			for m := first; m <= last; m++ {
				key := fmt.Sprintf("%s|%d", o.Modelo, m)
				if covered[key] {
					return fmt.Errorf("modelo %s: obligaciones solapadas en %04d-%02d", o.Modelo, (m-1)/12, (m-1)%12+1)
				}
				covered[key] = true
			}
		}
	}
	return nil
}

func mes(value string) (int, int, error) {
	if len(value) != 7 || value[4] != '-' {
		return 0, 0, fmt.Errorf("se espera AAAA-MM")
	}
	y, err := strconv.Atoi(value[:4])
	if err != nil || y < 1900 || y > 2099 {
		return 0, 0, fmt.Errorf("se espera AAAA-MM")
	}
	m, err := strconv.Atoi(value[5:])
	if err != nil || m < 1 || m > 12 {
		return 0, 0, fmt.Errorf("se espera AAAA-MM")
	}
	return y, m, nil
}

func validarCalendario(c CalendarioEjercicio) error {
	if c.Ejercicio < 1900 || c.Ejercicio > 2100 {
		return fmt.Errorf("calendario: ejercicio inválido")
	}
	if c.Confirmado && strings.TrimSpace(c.Fuente) == "" {
		return fmt.Errorf("calendario %d confirmado sin fuente", c.Ejercicio)
	}
	for _, day := range c.DiasInhabiles {
		d, err := time.Parse(time.DateOnly, day)
		if err != nil || d.Year() != c.Ejercicio {
			return fmt.Errorf("calendario %d: día inhábil %q inválido", c.Ejercicio, day)
		}
	}
	for _, p := range c.PlazosEspeciales {
		if p.Confirmado && strings.TrimSpace(p.Fuente) == "" {
			return fmt.Errorf("calendario %d: plazo confirmado sin fuente", c.Ejercicio)
		}
		start, e1 := time.Parse(time.DateOnly, p.PlazoInicio)
		end, e2 := time.Parse(time.DateOnly, p.PlazoFin)
		if e1 != nil || e2 != nil || end.Before(start) || start.Year() != c.Ejercicio || end.Year() != c.Ejercicio || !plazoEspecialValido(p) || (p.EjercicioDeclaracion != c.Ejercicio && p.EjercicioDeclaracion+1 != c.Ejercicio) {
			return fmt.Errorf("calendario %d: plazo especial inválido", c.Ejercicio)
		}
	}
	return nil
}

func plazoEspecialValido(p PlazoEspecial) bool {
	if p.EjercicioDeclaracion < 1900 || p.EjercicioDeclaracion > 2099 {
		return false
	}
	if p.Periodo == "ANUAL" {
		return p.Modelo == "390" || p.Modelo == "190" || p.Modelo == "IRPF" || p.Modelo == "140"
	}
	if len(p.Periodo) == 2 && p.Periodo[1] == 'T' {
		quarter := p.Periodo[0]
		if quarter < '1' || quarter > '4' {
			return false
		}
		if p.Modelo == "303" {
			return quarter <= '3'
		}
		return p.Modelo == "110" || p.Modelo == "130" || p.Modelo == "349"
	}
	if p.Modelo == "349" && len(p.Periodo) == 2 {
		month, err := strconv.Atoi(p.Periodo)
		return err == nil && month >= 1 && month <= 12 && fmt.Sprintf("%02d", month) == p.Periodo
	}
	return false
}

func cloneInhabiles(source map[int][]string) map[int][]string {
	copy := make(map[int][]string, len(source))
	for year, days := range source {
		copy[year] = slices.Clone(days)
	}
	return copy
}

func cloneFuentes(source map[int]string) map[int]string {
	copy := make(map[int]string, len(source))
	for year, src := range source {
		copy[year] = src
	}
	return copy
}

func fuentePlazo(modelo string) string {
	if modelo == "349" {
		return "https://www.bizkaia.eus/ogasuna/Faq/faq_detalle.asp?N1=25&N2=618&N3=1319&Nivel4=1336&Tem_Codigo=4935&idioma=ca&idregistro=900002801&pant=listado"
	}
	return ""
}

func estado(inicio, fin string, today time.Time, ejercicio int, periodo string) string {
	if today.Format(time.DateOnly) > fin {
		return "vencida"
	}
	if today.Format(time.DateOnly) >= inicio {
		return "en_plazo"
	}
	last := 12
	if len(periodo) == 2 && periodo[1] == 'T' {
		last = int(periodo[0]-'0') * 3
	}
	if len(periodo) == 2 && periodo[0] >= '0' && periodo[0] <= '1' {
		last, _ = strconv.Atoi(periodo)
	}
	if today.Year() > ejercicio || today.Year() == ejercicio && int(today.Month()) > last {
		return "pendiente"
	}
	return "en_curso"
}
