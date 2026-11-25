package lroe

import (
	"bytes"
	"embed"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

// Operaciones de escritura del LROE. El alta y la modificación comparten petición; la anulación tiene la suya.
const (
	Alta         = "A00"
	Modificacion = "M00"
	Anulacion    = "AN0"
)

// Esquemas son los XSD oficiales de Batuz que hacen falta para validar lo que se escribe en el 2.2.
//
//go:embed esquemas/*.xsd
var Esquemas embed.FS

const (
	EsquemaAltaGastosSinFactura      = "LROE_PF_140_2_2_Gastos_Sinfactura_AltaModifPeticion_V1_0_2.xsd"
	EsquemaAnulacionGastosSinFactura = "LROE_PF_140_2_2_Gastos_Sinfactura_AnulacionPeticion_V1_0_0.xsd"
)

// GastoSinFactura es una anotación tipada del subcapítulo 2.2: la cuota del RETA, una tasa, una periodificación. Su
// identidad en el LROE es la fecha, el epígrafe, el concepto y la línea; el importe es lo único que se modifica.
type GastoSinFactura struct {
	FechaOperacion string `json:"fecha_operacion"`
	Epigrafe       string `json:"epigrafe"`
	Concepto       string `json:"concepto"`
	Linea          int    `json:"linea"`
	Importe        string `json:"importe"`
}

// ID es la clave con la que el LROE identifica el gasto, precedida del subcapítulo.
func (g GastoSinFactura) ID() string {
	return strings.Join([]string{GastosSinFactura.Codigo, g.FechaOperacion, g.Epigrafe, g.Concepto, strconv.Itoa(g.Linea)}, "|")
}

var (
	isoDay   = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	digits   = regexp.MustCompile(`^\d{1,7}$`)
	amount   = regexp.MustCompile(`^-?\d{1,12}\.\d{2}$`)
	spanishA = regexp.MustCompile(`^(-?)([\d.]+),(\d{2}) €$`)
)

// Validar comprueba lo que el servicio rechazaría: fecha del ejercicio, epígrafe numérico, concepto del XSD, línea de
// 1 a 99 e importe con punto y dos decimales.
func (g GastoSinFactura) Validar(ejercicio string) error {
	match := isoDay.FindStringSubmatch(g.FechaOperacion)
	switch {
	case match == nil:
		return fmt.Errorf("fecha de operación %q no es aaaa-mm-dd", g.FechaOperacion)
	case match[1] != ejercicio:
		return fmt.Errorf("fecha de operación %s fuera del ejercicio %s", g.FechaOperacion, ejercicio)
	case !digits.MatchString(g.Epigrafe):
		return fmt.Errorf("epígrafe %q no es numérico", g.Epigrafe)
	case descripciones()["ConceptoEnum"][g.Concepto] == "":
		return fmt.Errorf("concepto %q no está en ConceptoEnum", g.Concepto)
	case g.Linea < 1 || g.Linea > 99:
		return fmt.Errorf("línea %d fuera de 1 a 99", g.Linea)
	case !amount.MatchString(g.Importe):
		return fmt.Errorf("importe %q no es decimal con punto y dos decimales", g.Importe)
	case centimos(g.Importe) == 0:
		return fmt.Errorf("B4_2000151: el importe de un gasto sin factura no puede ser 0")
	case !EpigrafePermitido(g.Epigrafe):
		return fmt.Errorf("B4_2000080: el epígrafe %s no está en la lista de Batuz", g.Epigrafe)
	case slices.Contains(exigenBien, g.Concepto):
		return fmt.Errorf("B4_2000116: el concepto %s necesita la referencia del bien, que un gasto sin factura no lleva aquí", g.Concepto)
	}
	return nil
}

// Concepto describe el concepto con el texto del XSD, como la columna «Concepto 1» del CSV.
func (g GastoSinFactura) ConceptoDescrito() string {
	return clave("ConceptoEnum", g.Concepto, false)
}

func serviceDay(iso string) string {
	match := isoDay.FindStringSubmatch(iso)
	return match[3] + "-" + match[2] + "-" + match[1]
}

func check(ejercicio string, gastos []GastoSinFactura) error {
	if len(gastos) == 0 {
		return fmt.Errorf("sin gastos que escribir")
	}
	if len(gastos) > 10000 {
		return fmt.Errorf("%d gastos superan los 10.000 por petición", len(gastos))
	}
	seen := map[string]bool{}
	for i, gasto := range gastos {
		if err := gasto.Validar(ejercicio); err != nil {
			return fmt.Errorf("gasto %d: %w", i+1, err)
		}
		if seen[gasto.ID()] {
			return fmt.Errorf("gasto %d repetido: %s", i+1, gasto.ID())
		}
		seen[gasto.ID()] = true
	}
	return nil
}

// EscribirGastosSinFactura es la petición de alta (A00) o modificación (M00) de gastos del 2.2 de un ejercicio.
func EscribirGastosSinFactura(o Obligado, ejercicio, operacion string, gastos []GastoSinFactura) ([]byte, error) {
	if operacion != Alta && operacion != Modificacion {
		return nil, fmt.Errorf("operación %q: el alta es %s y la modificación %s", operacion, Alta, Modificacion)
	}
	if err := check(ejercicio, gastos); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfgsfamp:LROEPF140GastosSinFacturaAltaModifPeticion xmlns:lrpfgsfamp="%s%s">`, esquemas, EsquemaAltaGastosSinFactura)
	header(&b, o, GastosSinFactura, operacion, ejercicio)
	b.WriteString("<Gastos>")
	for _, gasto := range gastos {
		fmt.Fprintf(&b, "<Gasto><FechaOperacion>%s</FechaOperacion><Renta><Epigrafe>%s</Epigrafe><Concepto>%s</Concepto><Linea>%d</Linea>"+
			"<ImporteGastoIRPF>%s</ImporteGastoIRPF></Renta></Gasto>", serviceDay(gasto.FechaOperacion), gasto.Epigrafe, gasto.Concepto,
			gasto.Linea, gasto.Importe)
	}
	b.WriteString("</Gastos></lrpfgsfamp:LROEPF140GastosSinFacturaAltaModifPeticion>")
	return b.Bytes(), nil
}

// AnularGastosSinFactura es la petición de anulación (AN0) de gastos del 2.2 por su identidad.
func AnularGastosSinFactura(o Obligado, ejercicio string, gastos []GastoSinFactura) ([]byte, error) {
	if err := check(ejercicio, gastos); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfgsfap:LROEPF140GastosSinFacturaAnulacionPeticion xmlns:lrpfgsfap="%s%s">`, esquemas, EsquemaAnulacionGastosSinFactura)
	header(&b, o, GastosSinFactura, Anulacion, ejercicio)
	b.WriteString("<Gastos>")
	for _, gasto := range gastos {
		fmt.Fprintf(&b, "<Gasto><IDGasto><FechaOperacion>%s</FechaOperacion><Epigrafe>%s</Epigrafe><Concepto>%s</Concepto><Linea>%d</Linea></IDGasto></Gasto>",
			serviceDay(gasto.FechaOperacion), gasto.Epigrafe, gasto.Concepto, gasto.Linea)
	}
	b.WriteString("</Gastos></lrpfgsfap:LROEPF140GastosSinFacturaAnulacionPeticion>")
	return b.Bytes(), nil
}

// Presentacion es lo que el servicio dice de un envío aceptado: cuándo y quién lo presentó.
type Presentacion struct {
	Fecha string `json:"fecha"`
	NIF   string `json:"nif"`
}

// Resultado es la situación de un registro tras el envío; Codigo y Descripcion solo vienen si no es Correcto.
type Resultado struct {
	ID          string `json:"id"`
	Estado      string `json:"estado"`
	Codigo      string `json:"codigo"`
	Descripcion string `json:"descripcion"`
}

var timestamp = regexp.MustCompile(`^(\d{2})-(\d{2})-(\d{4}) (\d{2}:\d{2}:\d{2})$`)

// LeerRespuestaGastosSinFactura lee la respuesta de un alta, modificación o anulación del 2.2.
func LeerRespuestaGastosSinFactura(data []byte) (Presentacion, []Resultado, error) {
	root, err := parse(data)
	if err != nil {
		return Presentacion{}, nil, err
	}
	if root.nombre != "LROEPF140GastosSinFacturaAltaModifRespuesta" && root.nombre != "LROEPF140GastosSinFacturaAnulacionRespuesta" {
		return Presentacion{}, nil, fmt.Errorf("la respuesta es %s y no es de escritura del 2.2", root.nombre)
	}
	var presentation Presentacion
	if match := timestamp.FindStringSubmatch(root.texto("DatosPresentacion/FechaPresentacion")); match != nil {
		presentation.Fecha = match[3] + "-" + match[2] + "-" + match[1] + "T" + match[4]
	}
	presentation.NIF = root.texto("DatosPresentacion/NIFPresentador")
	var results []Resultado
	for i, record := range root.hijo("Registros").todos("Registro") {
		id := record.hijo("IDGasto")
		match := day.FindStringSubmatch(id.texto("FechaOperacion"))
		if match == nil {
			return Presentacion{}, nil, fmt.Errorf("registro %d sin fecha de operación", i+1)
		}
		line, _ := strconv.Atoi(id.texto("Linea"))
		gasto := GastoSinFactura{FechaOperacion: match[3] + "-" + match[2] + "-" + match[1], Epigrafe: id.texto("Epigrafe"),
			Concepto: id.texto("Concepto"), Linea: line}
		results = append(results, Resultado{ID: gasto.ID(), Estado: record.texto("SituacionRegistro/EstadoRegistro"),
			Codigo: record.texto("SituacionRegistro/CodigoErrorRegistro"), Descripcion: record.texto("SituacionRegistro/DescripcionErrorRegistroES")})
	}
	return presentation, results, nil
}

func column(row *jsonorden.Object, key string) string {
	value, _ := row.Get(key)
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

// GastoSinFacturaDeFila recupera el gasto tipado desde las columnas con las que el archivo guarda una fila del 2.2.
func GastoSinFacturaDeFila(row *jsonorden.Object) (GastoSinFactura, error) {
	if !strings.HasPrefix(column(row, "Subcapítulo"), GastosSinFactura.Codigo) {
		return GastoSinFactura{}, fmt.Errorf("la fila no es del subcapítulo %s", GastosSinFactura.Codigo)
	}
	date := strings.Split(column(row, "Fecha operación"), "/")
	if len(date) != 3 {
		return GastoSinFactura{}, fmt.Errorf("fecha de operación %q no es dd/mm/aaaa", column(row, "Fecha operación"))
	}
	concept, _, _ := strings.Cut(column(row, "Concepto 1"), " - ")
	line, err := strconv.Atoi(column(row, "Línea 1"))
	if err != nil {
		return GastoSinFactura{}, fmt.Errorf("línea %q: %w", column(row, "Línea 1"), err)
	}
	match := spanishA.FindStringSubmatch(column(row, "Importe gasto IRPF 1"))
	if match == nil {
		return GastoSinFactura{}, fmt.Errorf("importe %q no es «1.234,56 €»", column(row, "Importe gasto IRPF 1"))
	}
	return GastoSinFactura{FechaOperacion: date[2] + "-" + date[1] + "-" + date[0], Epigrafe: column(row, "Actividad 1"), Concepto: concept,
		Linea: line, Importe: match[1] + strings.ReplaceAll(match[2], ".", "") + "." + match[3]}, nil
}
