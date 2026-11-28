// Package importaciones decide qué exportaciones del LROE forman una importación y qué anotaciones cambiaron respecto a
// la anterior: nuevas, desaparecidas y modificadas. Desde el 23/10/2026 Holded no aporta exportaciones (ADR 0010): las
// de importaciones anteriores quedan en el inventario como historia.
package importaciones

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	LroeGastos   = "lroe_gastos"
	LroeIngresos = "lroe_ingresos"
	LroeBienes   = "lroe_bienes"
)

// Tipos enumera los tipos de exportación que necesita una importación, en el orden del inventario.
var Tipos = []string{LroeGastos, LroeIngresos, LroeBienes}

// Criterio explica cómo se forma una importación y qué compara.
const Criterio = "Una importación toma las exportaciones del LROE de gastos, ingresos y bienes según la fecha de su " +
	"nombre. Van por ejercicio, así que de cada " +
	"tipo se toma la más reciente que cubra cada ejercicio y una nueva solo sustituye a las que cubre por completo; " +
	"de los CSV sin filas se conservan los del día más reciente. Una consulta al servicio del LROE " +
	"(originales/lroe/servicio/<fecha>T<hora>/) es una sola exportación con todas sus páginas y subcapítulos, cubre el " +
	"ejercicio consultado y, entre consultas del mismo día, gana la de hora posterior. " +
	"Los tipos sin exportación nueva se heredan de la anterior. Las anotaciones del LROE se comparan con las de la " +
	"importación anterior por clave de negocio, no por identificador: tipo, emisor, destinatario, serie, número, " +
	"referencia del bien y fecha. El LROE es lo que consta en Hacienda."

var (
	lroeFile  = regexp.MustCompile(`^(\d{4}) (\d{2}) (\d{2}) (Bienes|Gastos y facturas recibidas|Ingresos y facturas emitidas).*\.csv$`)
	lroeKinds = map[string]string{"Bienes": LroeBienes, "Gastos y facturas recibidas": LroeGastos, "Ingresos y facturas emitidas": LroeIngresos}
)

// Archivo es una exportación candidata con su tipo y la fecha de exportación que lleva en el nombre; las del LROE
// llevan además los ejercicios de sus filas, que solo se conocen leyendo el archivo.
type Archivo struct {
	Ruta       string   `json:"ruta"`
	Tipo       string   `json:"tipo"`
	Fecha      string   `json:"fecha_exportacion"`
	Ejercicios []string `json:"ejercicios,opcional"`
}

// Lote es la importación resuelta: su fecha es la más reciente de sus archivos.
type Lote struct {
	Fecha    string
	Archivos []Archivo
}

// Clasificar reconoce una exportación del LROE por el nombre del archivo: un CSV descargado de la sede o una página
// de una consulta al servicio.
func Clasificar(ruta string) (Archivo, bool) {
	name := path.Base(ruta)
	if match := lroeFile.FindStringSubmatch(name); match != nil {
		return dated(ruta, lroeKinds[match[4]], match[1]+"-"+match[2]+"-"+match[3])
	}
	if match := serviceFile.FindStringSubmatch(ruta); match != nil {
		file, ok := dated(ruta, serviceKinds[match[3]], match[1])
		file.Ejercicios = []string{match[2]}
		return file, ok
	}
	return Archivo{}, false
}

var (
	serviceFile  = regexp.MustCompile(`^(?:.*/)?originales/lroe/servicio/(\d{4}-\d{2}-\d{2})T\d{6}/140-(\d{4})-([123])\.\d-p\d+\.xml$`)
	serviceKinds = map[string]string{"1": LroeIngresos, "2": LroeGastos, "3": LroeBienes}
)

// consultation es la carpeta de la consulta al servicio del LROE a la que pertenece un archivo; vacía si es un CSV.
// Las páginas y subcapítulos de una misma consulta forman una sola exportación.
func consultation(ruta string) string {
	if !serviceFile.MatchString(ruta) {
		return ""
	}
	return path.Dir(ruta)
}

func dated(ruta, kind, date string) (Archivo, bool) {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return Archivo{}, false
	}
	return Archivo{Ruta: ruta, Tipo: kind, Fecha: date}, true
}

// Seleccionar forma el lote. Como las exportaciones del LROE van por ejercicio, toma de cada tipo la más reciente que
// cubra cada ejercicio: una nueva sustituye a las anteriores cuyos ejercicios cubre por completo; si solo solapa en
// parte, o dos del mismo día cubren un ejercicio, es un error. Los CSV sin filas se conservan los del día más reciente.
func Seleccionar(candidatos []Archivo) (Lote, error) {
	lote := Lote{}
	for _, kind := range Tipos {
		var ofKind []Archivo
		for _, candidate := range candidatos {
			if candidate.Tipo == kind {
				ofKind = append(ofKind, candidate)
			}
		}
		if len(ofKind) == 0 {
			return Lote{}, fmt.Errorf("falta una exportación de tipo %s", kind)
		}
		chosen, err := newestPerYear(ofKind)
		if err != nil {
			return Lote{}, err
		}
		slices.SortFunc(chosen, func(a, b Archivo) int { return strings.Compare(a.Ruta, b.Ruta) })
		lote.Archivos = append(lote.Archivos, chosen...)
		for _, file := range chosen {
			lote.Fecha = max(lote.Fecha, file.Fecha)
		}
	}
	return lote, nil
}

func newestPerYear(candidates []Archivo) ([]Archivo, error) {
	type unit struct {
		fecha, consulta string
		files           []Archivo
		years           []string
	}
	var units []*unit
	byConsultation := map[string]*unit{}
	for _, candidate := range candidates {
		key := consultation(candidate.Ruta)
		if current, ok := byConsultation[key]; ok && key != "" {
			current.files = append(current.files, candidate)
			for _, year := range candidate.Ejercicios {
				if !slices.Contains(current.years, year) {
					current.years = append(current.years, year)
				}
			}
			continue
		}
		created := &unit{candidate.Fecha, key, []Archivo{candidate}, slices.Clone(candidate.Ejercicios)}
		byConsultation[key] = created
		units = append(units, created)
	}
	slices.SortFunc(units, func(a, b *unit) int {
		return cmp.Or(strings.Compare(b.fecha, a.fecha), strings.Compare(b.consulta, a.consulta),
			strings.Compare(a.files[0].Ruta, b.files[0].Ruta))
	})
	type coverage struct{ fecha, consulta string }
	covered := map[string]coverage{}
	emptyDate := ""
	var chosen []Archivo
	for _, candidate := range units {
		if len(candidate.years) == 0 {
			if emptyDate == "" || candidate.fecha == emptyDate {
				emptyDate = candidate.fecha
				chosen = append(chosen, candidate.files...)
			}
			continue
		}
		var novel []string
		for _, year := range candidate.years {
			if previous, ok := covered[year]; !ok {
				novel = append(novel, year)
			} else if previous.fecha == candidate.fecha && (previous.consulta == "" || candidate.consulta == "") {
				return nil, fmt.Errorf("dos exportaciones del %s cubren el ejercicio %s: %s", previous.fecha, year, candidate.files[0].Ruta)
			}
		}
		if len(novel) == 0 {
			continue
		}
		if len(novel) != len(candidate.years) {
			return nil, fmt.Errorf("%s solapa ejercicios con una exportación más reciente", candidate.files[0].Ruta)
		}
		for _, year := range novel {
			covered[year] = coverage{candidate.fecha, candidate.consulta}
		}
		chosen = append(chosen, candidate.files...)
	}
	return chosen, nil
}

// Fila es un registro reducido a su clave de negocio y a los campos que se comparan entre importaciones.
type Fila struct {
	Clave  string
	Campos []Campo
}

type Campo struct{ Nombre, Valor string }

type Cambio struct {
	Campo   string `json:"campo"`
	Antes   string `json:"antes"`
	Despues string `json:"despues"`
}

type Modificado struct {
	Clave   string   `json:"clave"`
	Cambios []Cambio `json:"cambios"`
}

type Diferencias struct {
	Nuevos        []string     `json:"nuevos"`
	Desaparecidos []string     `json:"desaparecidos"`
	Modificados   []Modificado `json:"modificados"`
}

// Comparar enfrenta dos poblaciones por clave; las claves repetidas se numeran «#2», «#3»… en el orden de llegada.
func Comparar(anteriores, actuales []Fila) Diferencias {
	before, beforeOrder := indexed(anteriores)
	after, afterOrder := indexed(actuales)
	result := Diferencias{Nuevos: []string{}, Desaparecidos: []string{}, Modificados: []Modificado{}}
	for _, key := range afterOrder {
		previous, ok := before[key]
		if !ok {
			result.Nuevos = append(result.Nuevos, key)
			continue
		}
		if changes := changes(previous, after[key]); len(changes) > 0 {
			result.Modificados = append(result.Modificados, Modificado{key, changes})
		}
	}
	for _, key := range beforeOrder {
		if _, ok := after[key]; !ok {
			result.Desaparecidos = append(result.Desaparecidos, key)
		}
	}
	return result
}

func indexed(rows []Fila) (map[string]Fila, []string) {
	seen := map[string]int{}
	byKey := map[string]Fila{}
	var order []string
	for _, row := range rows {
		seen[row.Clave]++
		key := row.Clave
		if seen[row.Clave] > 1 {
			key = fmt.Sprintf("%s#%d", row.Clave, seen[row.Clave])
		}
		byKey[key] = row
		order = append(order, key)
	}
	return byKey, order
}

func changes(before, after Fila) []Cambio {
	values := func(row Fila) (map[string]string, []string) {
		m, order := map[string]string{}, []string{}
		for _, field := range row.Campos {
			if _, ok := m[field.Nombre]; !ok {
				order = append(order, field.Nombre)
			}
			m[field.Nombre] = field.Valor
		}
		return m, order
	}
	old, oldOrder := values(before)
	current, currentOrder := values(after)
	var result []Cambio
	for _, name := range oldOrder {
		if current[name] != old[name] {
			result = append(result, Cambio{name, old[name], current[name]})
		}
	}
	for _, name := range currentOrder {
		if _, ok := old[name]; !ok && current[name] != "" {
			result = append(result, Cambio{name, "", current[name]})
		}
	}
	return result
}
