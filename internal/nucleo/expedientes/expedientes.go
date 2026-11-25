// Package expedientes compone el estado derivado de cada vencimiento y conserva mediante funciones puras
// versiones de preparación, decisiones del titular y hechos de presentación, pago y resolución.
package expedientes

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/calendario"
)

const Criterio = "Un expediente por vencimiento del calendario. Su estado se deduce del archivo: en curso mientras el " +
	"periodo no termina; preparado cuando el libro ya permite recomponer el modelo sin avisos altos; en preparación si " +
	"quedan avisos altos; vencido si pasó el plazo sin declaración; presentado si hay declaración; presentado con " +
	"diferencias si alguna casilla difiere del libro (en las cifras principales o en un aviso de la cola) y queda sin " +
	"aceptar. El catálogo y su registro no verifican una presentación: hace falta contrastar la versión aceptada con " +
	"la declaración y el justificante leídos. Las cifras son el resultado declarado y el recompuesto desde el LROE " +
	"(casilla 36 del 303, 110 del 390). La renta no se recompone desde el libro: con justificante queda presentada, nunca " +
	"verificada, y la cierra el titular."

// Periodo es lo que el archivo sabe de un modelo recompuesto para un periodo (del iva.json de cada ejercicio).
type Periodo struct {
	Modelo                string
	Ejercicio             int
	Periodo               string
	Estado                string
	Declaracion           string
	ResultadoDeclarado    *string
	ResultadoLibro        *string
	Diferencias           int
	ComparacionesSinDato  int
	DiferenciasDesglose   int
	AvisosAltos           int
	AvisosMedios          int
	AvisosAceptados       int
	AvisosPendientes      int
	DiferenciasPendientes int
}

// Expediente es el estado de preparación y presentación de un vencimiento.
type Expediente struct {
	VersionID           string           `json:"version_id,omitempty"`
	VersionVigenteID    string           `json:"version_vigente_id,omitempty"`
	Pago                *PagoDeclaracion `json:"pago,omitempty"`
	ActualDifiere       bool             `json:"actual_difiere,omitempty"`
	CorreccionPendiente bool             `json:"correccion_pendiente,omitempty"`
	Modelo              string           `json:"modelo"`
	Nombre              string           `json:"nombre"`
	Ejercicio           int              `json:"ejercicio"`
	Periodo             string           `json:"periodo"`
	PlazoInicio         string           `json:"plazo_inicio"`
	PlazoFin            string           `json:"plazo_fin"`
	Dias                int              `json:"dias"`
	Estado              string           `json:"estado"`
	Declaracion         string           `json:"declaracion"`
	Justificante        string           `json:"justificante"`
	Registro            string           `json:"registro"`
	ResultadoDeclarado  *string          `json:"resultado_declarado"`
	ResultadoLibro      *string          `json:"resultado_libro"`
	Diferencias         int              `json:"diferencias"`
	DiferenciasDesglose int              `json:"diferencias_desglose"`
	SinDato             int              `json:"comparaciones_sin_dato"`
	AvisosAltos         int              `json:"avisos_altos"`
	AvisosMedios        int              `json:"avisos_medios"`
	AvisosAceptados     int              `json:"avisos_aceptados"`
	AvisosPendientes    int              `json:"avisos_pendientes"`
	Siguiente           string           `json:"siguiente"`
	EstadoDerivado      string           `json:"estado_derivado"`
	Decision            string           `json:"decision"`
	CierreDesfasado     bool             `json:"cierre_desfasado,opcional"`
	Presentado          bool             `json:"presentado"`
	NotaDecision        string           `json:"nota_decision"`
	DecididoEl          string           `json:"decidido_el"`
	FechaPresentacion   string           `json:"fecha_presentacion,opcional"`
	FueraDePlazo        bool             `json:"fuera_de_plazo,opcional"`
}

// Componer cruza los vencimientos con los periodos recompuestos y deduce cada expediente.
func Componer(vencimientos []calendario.Vencimiento, periodos []Periodo) []Expediente {
	byKey := map[string]Periodo{}
	for _, item := range periodos {
		byKey[clave(item.Modelo, item.Ejercicio, item.Periodo)] = item
	}
	result := make([]Expediente, 0, len(vencimientos))
	for _, due := range vencimientos {
		period, known := byKey[clave(due.Modelo, due.Ejercicio, due.Periodo)]
		exp := Expediente{Modelo: due.Modelo, Nombre: due.Nombre, Ejercicio: due.Ejercicio, Periodo: due.Periodo,
			PlazoInicio: due.PlazoInicio, PlazoFin: due.PlazoFin, Dias: due.Dias, Declaracion: due.Documento,
			Justificante: due.Justificante, Registro: due.Registro, FechaPresentacion: due.FechaPresentacion, FueraDePlazo: due.FueraDePlazo}
		if known {
			exp.ResultadoDeclarado, exp.ResultadoLibro = period.ResultadoDeclarado, period.ResultadoLibro
			exp.Diferencias, exp.AvisosAltos, exp.AvisosMedios = period.Diferencias, period.AvisosAltos, period.AvisosMedios
			exp.DiferenciasDesglose, exp.SinDato = period.DiferenciasDesglose, period.ComparacionesSinDato
			exp.AvisosAceptados, exp.AvisosPendientes = period.AvisosAceptados, period.AvisosPendientes
			if exp.Declaracion == "" {
				exp.Declaracion = period.Declaracion
			}
		}
		exp.Estado, exp.Siguiente = deducir(due, period, known)
		if due.FueraDePlazo && len(due.FechaPresentacion) >= 10 {
			exp.Siguiente += "; presentado fuera de plazo, el " + fecha(due.FechaPresentacion[:10]) + " (plazo hasta el " + fecha(due.PlazoFin) + ")"
		}
		result = append(result, exp)
	}
	return result
}

func deducir(due calendario.Vencimiento, period Periodo, known bool) (string, string) {
	fin := fecha(due.PlazoFin)
	presentada := due.Estado == "presentada" || (known && period.Declaracion != "" && period.Estado != "solo_borrador")
	switch {
	case presentada:
		confirmadas := period.Diferencias - period.ComparacionesSinDato - period.DiferenciasDesglose
		difiere := known && (period.DiferenciasPendientes > 0 || (period.Estado == "difiere" && confirmadas > 0))
		sinDato := known && period.ComparacionesSinDato > 0
		pendientes := 0
		if known {
			pendientes = period.AvisosPendientes
		}
		nota := ""
		switch {
		case difiere && pendientes == 0 && period.AvisosAceptados > 0:
			nota = fmt.Sprintf("; las diferencias con el libro (%s) están aceptadas en la cola", plural(period.AvisosAceptados, "aviso", "avisos"))
		case difiere && pendientes == 0:
			nota = fmt.Sprintf("; %s con el libro sin aviso que tratar (arrastre o redondeo)", plural(confirmadas, "diferencia", "diferencias"))
		}
		if sinDato {
			nota += fmt.Sprintf("; %s sin importe extraído, comparación pendiente", plural(period.ComparacionesSinDato, "casilla", "casillas"))
		}
		if known && period.DiferenciasDesglose > 0 {
			nota += fmt.Sprintf("; %s, informativas y sin efecto en el resultado", plural(period.DiferenciasDesglose, "diferencia de desglose", "diferencias de desglose"))
		}
		switch {
		case difiere && pendientes > 0:
			return "presentado_difiere", fmt.Sprintf("Libro y declaración difieren en %s; revisar o aceptar en la cola antes de dar el periodo por cerrado", plural(confirmadas, "casilla", "casillas")) + nota
		case pendientes > 0:
			return "presentado", fmt.Sprintf("%s por tratar en la cola antes de dar el periodo por verificado", plural(pendientes, "aviso del libro", "avisos del libro")) + nota
		case due.Justificante == "":
			return "presentado", "Falta el justificante de presentación" + nota
		case due.Registro == "":
			return "presentado", "Hay justificante, pero sin número de registro en el catálogo: falta catalogarlo para verificarlo" + nota
		case due.Modelo == "IRPF":
			return "presentado", "Presentada con justificante (registro " + due.Registro + "); la renta no se recompone desde el libro: " +
				"no se ha comprobado y la cierra el titular"
		default:
			return "presentado", "Falta contrastar la declaración y el justificante con una versión aceptada; el registro del catálogo " + due.Registro + " no acredita por sí solo la presentación" + nota
		}
	case due.Estado == "en_curso" && due.PlazoProvisional:
		return "en_curso", "El periodo sigue abierto; se presenta del " + fecha(due.PlazoInicio) + " al " + fin +
			" (fechas provisionales: falta el calendario oficial de ese año)"
	case due.Estado == "en_curso":
		return "en_curso", "El periodo sigue abierto; se presenta del " + fecha(due.PlazoInicio) + " al " + fin
	case due.Estado == "vencida":
		return "vencido", "Plazo vencido el " + fin + " sin declaración en el archivo"
	case known && period.ResultadoLibro != nil && period.AvisosAltos == 0:
		return "preparado", "Cifras recompuestas desde el libro; presentar en la sede antes del " + fin
	case known && period.ResultadoLibro != nil:
		return "en_preparacion", fmt.Sprintf("%s por resolver antes de presentar", plural(period.AvisosAltos, "aviso alto", "avisos altos"))
	}
	return "en_preparacion", "Sin cifras recompuestas en el archivo; plazo hasta el " + fin
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func fecha(iso string) string {
	parts := strings.Split(iso, "-")
	if len(parts) != 3 {
		return iso
	}
	return parts[2] + "/" + parts[1] + "/" + parts[0]
}

func clave(modelo string, ejercicio int, periodo string) string {
	return modelo + "|" + strconv.Itoa(ejercicio) + "|" + periodo
}
