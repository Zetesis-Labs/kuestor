// Package revision decide qué pide una decisión del titular: junta los avisos de los modelos recompuestos, las
// anotaciones esperadas que no cuadran, las anotaciones del LROE sin PDF, con el número repetido o marcadas, las
// facturas sin anotar y las presentaciones sin justificante o fuera de plazo, con sus tratamientos, y señala lo que
// sigue sin tratar y lo que cambió desde que se trató.
package revision

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
)

// FacturaSinAnotacion es una factura PDF del archivo que no se enlazó con ninguna anotación del LROE.
type FacturaSinAnotacion struct {
	Ruta   string
	SHA256 string
}

// AvisoPeriodo es un aviso de iva.json con el período del que viene.
type AvisoPeriodo struct {
	Ejercicio int
	Periodo   string
	Modelo    string
	Aviso     modelos.Aviso
}

type Elemento struct {
	Objeto           string                    `json:"objeto"`
	Clave            string                    `json:"clave"`
	Gravedad         string                    `json:"gravedad"`
	Impacto          string                    `json:"impacto,omitempty"`
	GrupoComparacion string                    `json:"grupo_comparacion,omitempty"`
	Ejercicio        int                       `json:"ejercicio"`
	Periodo          string                    `json:"periodo"`
	Modelo           string                    `json:"modelo"`
	Casilla          *string                   `json:"casilla,opcional"`
	Titulo           string                    `json:"titulo"`
	Detalle          string                    `json:"detalle"`
	Fecha            string                    `json:"fecha"`
	Estado           string                    `json:"estado"`
	Diferencias      []string                  `json:"diferencias,opcional"`
	Indicios         []string                  `json:"indicios,opcional"`
	Desde            string                    `json:"desde"`
	Huella           string                    `json:"huella"`
	Tratamiento      *tratamientos.Tratamiento `json:"tratamiento"`
	Desfasado        bool                      `json:"desfasado"`
	anterior         string
}

type Resumen struct {
	SinTratar          int `json:"sin_tratar"`
	Corregir           int `json:"corregir"`
	Pendiente          int `json:"pendiente"`
	Aceptada           int `json:"aceptada"`
	Desfasadas         int `json:"desfasadas"`
	CubiertosPorCierre int `json:"cubiertos_por_cierre"`
}

// Cierre es un expediente que el titular cerró y cuyo cierre sigue vigente; el periodo del 390 es ANUAL.
type Cierre struct {
	Modelo    string
	Ejercicio int
	Periodo   string
}

type Revision struct {
	Criterio  string                     `json:"criterio"`
	Resumen   Resumen                    `json:"resumen"`
	Elementos []Elemento                 `json:"elementos"`
	Resueltas []tratamientos.Tratamiento `json:"resueltas"`
	Periodos  []EstadoPeriodo            `json:"periodos"`
}

// EstadoPeriodo resume lo que la revisión pide de los avisos del cálculo de un expediente: cuántos siguen pendientes
// (sin tratar, por corregir, en espera o desfasados) y de qué gravedad, cuántos están aceptados, cuántos cubre un cierre
// vigente y el texto del primero pendiente. El periodo del 390 es ANUAL.
type EstadoPeriodo struct {
	Modelo     string `json:"modelo"`
	Ejercicio  int    `json:"ejercicio"`
	Periodo    string `json:"periodo"`
	Pendientes int    `json:"pendientes"`
	Altas      int    `json:"altas"`
	Medias     int    `json:"medias"`
	Aceptados  int    `json:"aceptados"`
	Cubiertos  int    `json:"cubiertos"`
	Cerrado    bool   `json:"cerrado"`
	Primero    string `json:"primero"`
}

var (
	// raices son los avisos que entran en la cola; los de arrastre, redondeo y los de gravedad baja solo repiten
	// o informan.
	raices = map[string]bool{"casilla_difiere": true, "sin_declaracion": true,
		"solo_borrador": true, "tipo_sin_casilla_verificada": true, "bienes_de_inversion": true, "bien_sin_factura": true,
		"rectificativa_mal_anotada": true, "marca_bien_de_inversion": true, "operacion_no_recompuesta": true,
		"casilla_sin_recomponer": true}
)

// esFactura dice si la anotación es una factura emitida o recibida que sigue en vigor: no un bien, no un gasto sin
// factura y no anulada.
func esFactura(record *registros.Lroe) bool {
	return record.Tipo != "bien" && strings.TrimSpace(text(record.Numero)) != "" && text(record.EstadoLroe) != "Anulado"
}

func sinPDF(record *registros.Lroe) bool {
	return esFactura(record) && len(record.DocumentosOriginales) == 0
}

func invoiceNumber(record *registros.Lroe) string {
	return importes.Strip(importes.NFC(text(record.Serie) + text(record.Numero)))
}

func total(record *registros.Lroe) importes.Cents {
	return importes.Of(importes.SpanishMoney(field(record, "Importe total")))
}

// anulaciones da, de cada rectificativa que anula exactamente otra factura en vigor, esa factura: mismo tipo y
// emisor, importe total opuesto y un número que empieza por el suyo. Es como corrige Holded, que no deja repetir número.
func anulaciones(annotations []*registros.Lroe) map[*registros.Lroe]*registros.Lroe {
	result := map[*registros.Lroe]*registros.Lroe{}
	taken := map[*registros.Lroe]bool{}
	for _, rect := range annotations {
		if !esFactura(rect) || field(rect, "Código rectificativa") == "" || total(rect) >= 0 {
			continue
		}
		for _, original := range annotations {
			if original == rect || taken[original] || !esFactura(original) || field(original, "Código rectificativa") != "" ||
				original.Tipo != rect.Tipo || field(original, "ID Emisor") != field(rect, "ID Emisor") || total(original) != -total(rect) ||
				!mismoNumero(invoiceNumber(rect), invoiceNumber(original)) {
				continue
			}
			result[rect], taken[original] = original, true
			break
		}
	}
	return result
}

// mismoNumero dice si el número de una rectificativa es el de la factura o ese número seguido de un sufijo separado
// («000111-r», «T2-101_v2»), no otro número que empiece igual.
func mismoNumero(rect, original string) bool {
	rest, ok := strings.CutPrefix(rect, original)
	return ok && (rest == "" || strings.ContainsRune("-_ /.", rune(rest[0])))
}

// repetidas agrupa las facturas en vigor con el mismo tipo, emisor y número de factura (serie y número). Una factura
// anulada por su rectificativa no cuenta: solo hay repetición si quedan dos vivas.
func repetidas(annotations []*registros.Lroe, annulled map[*registros.Lroe]*registros.Lroe) map[*registros.Lroe][]*registros.Lroe {
	cancelled := map[*registros.Lroe]bool{}
	for rect, original := range annulled {
		cancelled[rect], cancelled[original] = true, true
	}
	groups := map[string][]*registros.Lroe{}
	for _, record := range annotations {
		if !esFactura(record) {
			continue
		}
		key := strings.Join([]string{record.Tipo, field(record, "ID Emisor"), invoiceNumber(record)}, "|")
		groups[key] = append(groups[key], record)
	}
	result := map[*registros.Lroe][]*registros.Lroe{}
	for _, group := range groups {
		alive := 0
		for _, record := range group {
			if !cancelled[record] {
				alive++
			}
		}
		if alive < 2 {
			continue
		}
		for _, record := range group {
			result[record] = group
		}
	}
	return result
}

func tituloAnotacion(record *registros.Lroe) string {
	kind := map[string]string{"gasto": "Gasto", "ingreso": "Ingreso", "bien": "Bien"}[record.Tipo]
	number := strings.TrimSpace(strings.Join([]string{text(record.Serie), text(record.Numero)}, " "))
	counterpart := field(record, "Apellidos y Nombre o Razón Social Emisor")
	if counterpart == "" {
		counterpart = field(record, "Apellidos y Nombre o Razón Social Destinatario")
	}
	return fmt.Sprintf("%s %s · %s", kind, number, counterpart)
}

func fecha(iso string) string {
	if len(iso) != 10 {
		return iso
	}
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[:4]
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func field(record *registros.Lroe, key string) string {
	if record.CamposOrigen == nil {
		return ""
	}
	value, _ := record.CamposOrigen.Get(key)
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

// EntraEnCola dice si un aviso es de los que la cola presenta como elemento propio: raíz y no de gravedad baja.
func EntraEnCola(aviso modelos.Aviso) bool {
	return aviso.Codigo != "comparacion_propuesta_pendiente" && raices[aviso.Codigo] && aviso.Gravedad != "baja"
}

func ClaveAviso(item AvisoPeriodo) string {
	box := ""
	if item.Aviso.Casilla != nil {
		box = *item.Aviso.Casilla
	}
	return fmt.Sprintf("%d|%s|%s|%s|%s", item.Ejercicio, item.Periodo, item.Modelo, item.Aviso.Codigo, box)
}

// AvisosAceptados dice de cada aviso si el titular lo aceptó y su aceptación sigue vigente: la huella guardada es la del
// aviso actual. Es la misma regla con que la cola marca lo desfasado.
func AvisosAceptados(treatments []tratamientos.Tratamiento) func(AvisoPeriodo) bool {
	index := map[string]string{}
	for _, item := range treatments {
		if item.Objeto == "aviso" && item.Estado == "aceptada" {
			index[item.Clave] = item.Huella
		}
	}
	return func(item AvisoPeriodo) bool {
		huella, ok := index[ClaveAviso(item)]
		return ok && huella == tratamientos.HuellaAviso(item.Aviso)
	}
}

func describeFalta(item recurrentes.Comparada) string {
	switch item.Estado {
	case recurrentes.Anulada:
		return fmt.Sprintf("Está anulada en el LROE: hay que modificarla para reactivarla con %s €", item.Gasto.Importe)
	case recurrentes.Difiere:
		return fmt.Sprintf("En el LROE figura con %s € y la regla espera %s €: hay que modificarla", item.Existente.Importe, item.Gasto.Importe)
	}
	return fmt.Sprintf("No está en el LROE: hay que darla de alta con %s €", item.Gasto.Importe)
}

// Entradas es lo que la cola cruza con los tratamientos guardados.
type Entradas struct {
	Avisos               []AvisoPeriodo
	Faltas               []recurrentes.Comparada
	Anotaciones          []*registros.Lroe
	FacturasSinAnotacion []FacturaSinAnotacion
	Presentaciones       []calendario.Vencimiento
	Tratamientos         []tratamientos.Tratamiento
	Cierres              []Cierre
	// Confirmadas son los expedientes que el titular cerró, esté o no vigente el cierre: confirman que la
	// declaración se presentó y dejan de pedir su justificante (ADR 0014).
	Confirmadas []Cierre
}

func presentationTitle(due calendario.Vencimiento) string {
	switch {
	case due.Modelo == "IRPF":
		return fmt.Sprintf("Renta %d", due.Ejercicio)
	case due.Periodo == "ANUAL":
		return fmt.Sprintf("%s %d", due.Modelo, due.Ejercicio)
	}
	return fmt.Sprintf("%s %d · %s", due.Modelo, due.Ejercicio, due.Periodo)
}

// Revisar junta los avisos raíz, las anotaciones esperadas que no cuadran, las anotaciones del LROE sin PDF, con el
// número repetido o marcadas por el titular, las facturas del archivo sin anotación y las declaraciones presentadas
// sin justificante o fuera de plazo, con sus tratamientos. Los avisos del cálculo de un expediente con un cierre
// vigente no entran: se cuentan en CubiertosPorCierre y sus tratamientos pasan a resueltas. Un expediente que el
// titular cerró no pide justificante: el cierre confirma que se presentó.
func Revisar(in Entradas) Revision {
	warnings, missing, annotations, withoutEntry, treatments := in.Avisos, in.Faltas, in.Anotaciones, in.FacturasSinAnotacion, in.Tratamientos
	index := map[string]tratamientos.Tratamiento{}
	for _, item := range treatments {
		index[item.Objeto+"\x1f"+item.Clave] = item
	}
	seen := map[string]bool{}
	queue := Revision{Criterio: tratamientos.Criterio, Elementos: []Elemento{}, Resueltas: []tratamientos.Tratamiento{}}
	attach := func(element Elemento) {
		key := element.Objeto + "\x1f" + element.Clave
		if seen[key] {
			return
		}
		seen[key] = true
		if treatment, ok := index[key]; ok {
			copied := treatment
			element.Tratamiento = &copied
			element.Desfasado = treatment.Huella != element.Huella
			switch treatment.Estado {
			case "corregir":
				queue.Resumen.Corregir++
			case "pendiente":
				queue.Resumen.Pendiente++
			case "aceptada":
				queue.Resumen.Aceptada++
			}
			if element.Desfasado {
				queue.Resumen.Desfasadas++
			}
		} else {
			queue.Resumen.SinTratar++
		}
		queue.Elementos = append(queue.Elementos, element)
	}
	periodos := map[Cierre]*EstadoPeriodo{}
	estadoDe := func(clave Cierre) *EstadoPeriodo {
		if periodos[clave] == nil {
			periodos[clave] = &EstadoPeriodo{Modelo: clave.Modelo, Ejercicio: clave.Ejercicio, Periodo: clave.Periodo}
		}
		return periodos[clave]
	}
	cerrados := map[Cierre]bool{}
	for _, item := range in.Cierres {
		cerrados[item] = true
		estadoDe(item).Cerrado = true
	}
	confirmadas := map[Cierre]bool{}
	for _, item := range in.Confirmadas {
		confirmadas[item] = true
	}
	for _, item := range warnings {
		if !EntraEnCola(item.Aviso) {
			continue
		}
		periodo := item.Periodo
		if item.Modelo == "390" {
			periodo = "ANUAL"
		}
		if cerrados[Cierre{Modelo: item.Modelo, Ejercicio: item.Ejercicio, Periodo: periodo}] {
			queue.Resumen.CubiertosPorCierre++
			estadoDe(Cierre{Modelo: item.Modelo, Ejercicio: item.Ejercicio, Periodo: periodo}).Cubiertos++
			continue
		}
		title := fmt.Sprintf("%s %d · %s", item.Modelo, item.Ejercicio, item.Periodo)
		if item.Modelo == "390" {
			title = fmt.Sprintf("390 %d", item.Ejercicio)
		}
		attach(Elemento{Objeto: "aviso", Clave: ClaveAviso(item), Gravedad: item.Aviso.Gravedad, Impacto: item.Aviso.Impacto, GrupoComparacion: item.Aviso.GrupoComparacion, Ejercicio: item.Ejercicio,
			Periodo: item.Periodo, Modelo: item.Modelo, Casilla: item.Aviso.Casilla, Titulo: title, Detalle: item.Aviso.Texto,
			Estado: item.Aviso.Codigo, Huella: tratamientos.HuellaAviso(item.Aviso), anterior: tratamientos.HuellaAvisoV1(item.Aviso)})
	}
	for _, item := range missing {
		if item.Estado == recurrentes.Cuadra {
			continue
		}
		year, _ := strconv.Atoi(item.Gasto.FechaOperacion[:4])
		attach(Elemento{Objeto: "falta", Clave: item.Gasto.ID(), Gravedad: "media", Ejercicio: year, Periodo: item.Mes,
			Titulo: item.Descripcion + " · " + item.Mes, Detalle: describeFalta(item), Fecha: item.Gasto.FechaOperacion, Estado: item.Estado,
			Huella: tratamientos.HuellaFalta(item)})
	}
	annulled := anulaciones(annotations)
	repeated := repetidas(annotations, annulled)
	for _, record := range annotations {
		key := tratamientos.ClaveAnotacion(record)
		title := tituloAnotacion(record)
		if original, ok := annulled[record]; sinPDF(record) && !(ok && len(original.DocumentosOriginales) > 0) {
			attach(Elemento{Objeto: "justificante", Clave: key, Gravedad: "media", Ejercicio: record.EjercicioDerivadoFecha, Titulo: title,
				Detalle: "Sin PDF: no hay justificante en el archivo para esta anotación.", Fecha: record.Fecha, Estado: "sin_pdf",
				Huella: tratamientos.Huella("justificante", tratamientos.HuellaAnotacion(record)), anterior: tratamientos.Huella("justificante", tratamientos.HuellaAnotacionV1(record))})
		}
		if group := repeated[record]; len(group) > 1 {
			var dates []string
			for _, other := range group {
				dates = append(dates, fecha(other.Fecha))
			}
			attach(Elemento{Objeto: "numero", Clave: key, Gravedad: "media", Ejercicio: record.EjercicioDerivadoFecha, Titulo: title,
				Detalle: fmt.Sprintf("El número figura en %d anotaciones del LROE del mismo emisor (%s): comprobar que no está anotada dos veces.",
					len(group), strings.Join(dates, ", ")),
				Fecha: record.Fecha, Estado: "numero_repetido", Huella: tratamientos.Huella("numero", tratamientos.HuellaAnotacion(record), strings.Join(dates, ",")),
				anterior: tratamientos.Huella("numero", tratamientos.HuellaAnotacionV1(record), strings.Join(dates, ","))})
		}
		if _, ok := index["anotacion\x1f"+key]; ok {
			attach(Elemento{Objeto: "anotacion", Clave: key, Gravedad: "baja", Ejercicio: record.EjercicioDerivadoFecha, Titulo: title,
				Detalle: "Anotación del LROE marcada por el titular", Fecha: record.Fecha, Estado: "anotacion", Huella: tratamientos.HuellaAnotacion(record),
				anterior: tratamientos.HuellaAnotacionV1(record)})
		}
	}
	for _, due := range in.Presentaciones {
		if due.Estado != "presentada" {
			continue
		}
		key := strings.Join([]string{due.Modelo, strconv.Itoa(due.Ejercicio), due.Periodo}, "|")
		element := Elemento{Objeto: "presentacion", Gravedad: "media", Ejercicio: due.Ejercicio, Periodo: due.Periodo, Modelo: due.Modelo,
			Titulo: presentationTitle(due), Fecha: due.PlazoFin}
		confirmada := confirmadas[Cierre{Modelo: due.Modelo, Ejercicio: due.Ejercicio, Periodo: due.Periodo}]
		if due.Justificante == "" && confirmada {
			queue.Resumen.CubiertosPorCierre++
		}
		if due.Justificante == "" && !confirmada {
			missingProof := element
			missingProof.Clave, missingProof.Estado, missingProof.Huella = key+"|sin_justificante", "sin_justificante", tratamientos.Huella("presentacion", "sin_justificante")
			missingProof.Detalle = "Presentada, pero sin justificante de presentación en el archivo: bájalo de la sede (Mi carpeta) " +
				"y súbelo para poder verificarla."
			attach(missingProof)
		}
		if due.FueraDePlazo {
			late := element
			late.Clave, late.Estado, late.Huella = key+"|fuera_de_plazo", "fuera_de_plazo", tratamientos.Huella("presentacion", "fuera_de_plazo", due.FechaPresentacion)
			late.Fecha = due.FechaPresentacion
			if len(late.Fecha) >= 10 {
				late.Fecha = late.Fecha[:10]
			}
			hora := ""
			if len(due.FechaPresentacion) >= 16 && (due.FechaPresentacion[10] == ' ' || due.FechaPresentacion[10] == 'T') {
				hora = " a las " + due.FechaPresentacion[11:16]
			}
			late.Detalle = fmt.Sprintf("Presentada el %s%s, después del fin de plazo (%s): comprobar en la sede si hay "+
				"recargo o sanción notificados.", fecha(late.Fecha), hora, fecha(due.PlazoFin))
			attach(late)
		}
	}
	for _, item := range withoutEntry {
		name := strings.TrimSuffix(path.Base(item.Ruta), path.Ext(item.Ruta))
		attach(Elemento{Objeto: "factura", Clave: item.Ruta, Gravedad: "alta", Titulo: "Factura " + strings.TrimSpace(name),
			Detalle: "Hay factura en el archivo y no consta en el LROE: darla de alta o comprobar su número.", Estado: "sin_anotacion",
			Huella: tratamientos.Huella("factura", item.SHA256)})
	}
	for _, item := range treatments {
		if !seen[item.Objeto+"\x1f"+item.Clave] {
			queue.Resueltas = append(queue.Resueltas, item)
		}
	}
	for _, element := range queue.Elementos {
		if element.Objeto != "aviso" {
			continue
		}
		periodo := element.Periodo
		if element.Modelo == "390" {
			periodo = "ANUAL"
		}
		estado := estadoDe(Cierre{Modelo: element.Modelo, Ejercicio: element.Ejercicio, Periodo: periodo})
		if element.Tratamiento != nil && element.Tratamiento.Estado == "aceptada" && !element.Desfasado {
			estado.Aceptados++
			continue
		}
		estado.Pendientes++
		switch element.Gravedad {
		case "alta":
			estado.Altas++
		case "media":
			estado.Medias++
		}
		if estado.Primero == "" {
			estado.Primero = element.Detalle
		}
	}
	queue.Periodos = []EstadoPeriodo{}
	for _, estado := range periodos {
		queue.Periodos = append(queue.Periodos, *estado)
	}
	slices.SortFunc(queue.Periodos, func(a, b EstadoPeriodo) int {
		return cmp.Or(cmp.Compare(a.Ejercicio, b.Ejercicio), cmp.Compare(ordenPeriodo(a.Periodo), ordenPeriodo(b.Periodo)), strings.Compare(a.Modelo, b.Modelo))
	})
	return queue
}

func ordenPeriodo(periodo string) int {
	return map[string]int{"1T": 1, "2T": 2, "3T": 3, "4T": 4, "ANUAL": 5}[periodo]
}

// ActualizarHuellas pasa a la huella vigente los tratamientos guardados con la de la versión 1 cuyo elemento no ha
// cambiado desde entonces: siguen valiendo igual. Los que no coinciden se quedan como estaban y salen desfasados. No es
// una decisión del titular y no toca el historial; devuelve cuántos cambió.
func ActualizarHuellas(treatments []tratamientos.Tratamiento, queue Revision) ([]tratamientos.Tratamiento, int) {
	current := map[string]Elemento{}
	for _, element := range queue.Elementos {
		current[element.Objeto+"\x1f"+element.Clave] = element
	}
	result := slices.Clone(treatments)
	changed := 0
	for i, item := range result {
		element, ok := current[item.Objeto+"\x1f"+item.Clave]
		if ok && element.anterior != "" && item.Huella == element.anterior && item.Huella != element.Huella {
			result[i].Huella = element.Huella
			changed++
		}
	}
	return result, changed
}
