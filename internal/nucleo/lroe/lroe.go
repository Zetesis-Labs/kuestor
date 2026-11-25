// Package lroe habla el formato del servicio de entradas del LROE de Batuz para el modelo 140: monta la cabecera y la
// petición de una consulta y convierte la respuesta en las mismas filas que la exportación CSV de la web, para que
// importar, estructurar y conciliar no distingan el origen. No toca la red.
package lroe

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

const Carpeta = "originales/lroe/servicio"

const Criterio = "Cada consulta al servicio de entradas del LROE (N3B4001M/kontsulta) se guarda tal cual llega, una " +
	"página por archivo, en originales/lroe/servicio/<fecha>T<hora>/140-<ejercicio>-<subcapítulo>-p<página>.xml. Al " +
	"importarla, cada registro se convierte en las columnas de la exportación CSV de la web con su mismo formato: " +
	"importes «1.234,56 €», tipos «21,00 %», fechas dd/mm/aaaa, nombres en mayúsculas y claves con la descripción de " +
	"batuz_Enumerados.xsd. Las facturas emitidas con y sin software garante (1.1 y 1.2) dan las filas del CSV de " +
	"ingresos, que las distingue por «Software garante». Los bienes de inversión dados de alta y mejorados (3.1 y 3.2) dan " +
	"las filas del CSV de bienes, que las distingue por «Tipo operación». Dos diferencias con el CSV: el país y la actividad llevan solo el código, porque el " +
	"servicio no da su nombre, y la fecha de operación solo aparece si el registro la informa."

// Subcapitulo es un subcapítulo del modelo 140 que el archivo sabe consultar y leer.
type Subcapitulo struct {
	Codigo, Capitulo               string
	esquema, raiz, prefijo, filtro string
	respuesta, coleccion, elemento string
	leer                           func(*nodo) (*jsonorden.Object, error)
}

const esquemas = "https://www.batuz.eus/fitxategiak/batuz/LROE/esquemas/"

var Gastos = Subcapitulo{Codigo: "2.1", Capitulo: "2", esquema: "LROE_PF_140_2_1_Gastos_Confactura_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140GastosConFacturaConsultaPeticion", prefijo: "lrpfgcfcp", filtro: "FiltroConsultaGastosConFactura",
	respuesta: "LROEPF140GastosConFacturaConsultaRespuesta", coleccion: "Gastos", elemento: "Gasto", leer: gasto}

var GastosSinFactura = Subcapitulo{Codigo: "2.2", Capitulo: "2", esquema: "LROE_PF_140_2_2_Gastos_Sinfactura_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140GastosSinFacturaConsultaPeticion", prefijo: "lrpfgsfcp", filtro: "FiltroConsultaGastosSinFactura",
	respuesta: "LROEPF140GastosSinFacturaConsultaRespuesta", coleccion: "Gastos", elemento: "Gasto", leer: gastoSinFactura}

var IngresosConSG = Subcapitulo{Codigo: "1.1", Capitulo: "1", esquema: "LROE_PF_140_1_1_Ingresos_ConfacturaConSG_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140IngresosConFacturaConSGConsultaPeticion", prefijo: "lrpficfcsgcp", filtro: "FiltroConsultaIngresosConSG",
	respuesta: "LROEPF140IngresosConFacturaConSGConsultaRespuesta", coleccion: "Ingresos", elemento: "Ingreso", leer: ingresoConSG}

var IngresosSinSG = Subcapitulo{Codigo: "1.2", Capitulo: "1", esquema: "LROE_PF_140_1_2_Ingresos_ConfacturaSinSG_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140IngresosConFacturaSinSGConsultaPeticion", prefijo: "lrpficfssgcp", filtro: "FiltroConsultaIngresosSinSG",
	respuesta: "LROEPF140IngresosConFacturaSinSGConsultaRespuesta", coleccion: "Ingresos", elemento: "Ingreso", leer: ingresoSinSG}

var BienesAlta = Subcapitulo{Codigo: "3.1", Capitulo: "3", esquema: "LROE_PF_140_3_1_Bienes_Alta_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140BienesAltaConsultaPeticion", prefijo: "lrpfbacp", filtro: "FiltroConsultaBienesAlta",
	respuesta: "LROEPF140BienesAltaConsultaRespuesta", coleccion: "BienesAlta", elemento: "BienAlta", leer: bienAlta}

var BienesMejora = Subcapitulo{Codigo: "3.2", Capitulo: "3", esquema: "LROE_PF_140_3_2_Bienes_Mejora_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140BienesMejoraConsultaPeticion", prefijo: "lrpfbmcp", filtro: "FiltroConsultaBienesMejora",
	respuesta: "LROEPF140BienesMejoraConsultaRespuesta", coleccion: "BienesMejora", elemento: "BienMejora", leer: bienMejora}

var BienesBaja = Subcapitulo{Codigo: "3.3", Capitulo: "3", esquema: "LROE_PF_140_3_3_Bienes_Baja_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140BienesBajaConsultaPeticion", prefijo: "lrpfbbcp", filtro: "FiltroConsultaBienesBaja",
	respuesta: "LROEPF140BienesBajaConsultaRespuesta", coleccion: "BienesBaja", elemento: "BienBaja", leer: bienBaja}

var BienesRegularizacion = Subcapitulo{Codigo: "3.4", Capitulo: "3", esquema: "LROE_PF_140_3_4_Bienes_Regularizacion_ConsultaPeticion_V1_0_0.xsd",
	raiz: "LROEPF140BienesRegularizacionConsultaPeticion", prefijo: "lrpfbrcp", filtro: "FiltroConsultaBienesRegularizacion",
	respuesta: "LROEPF140BienesRegularizacionConsultaRespuesta", coleccion: "BienesRegularizacionAnual", elemento: "BienRegularizacionAnual", leer: bienRegularizacion}

// Subcapitulos son los que consulta una sincronización, en este orden. La exportación CSV de ingresos junta el 1.1 y
// el 1.2 y los distingue por «Software garante».
var Subcapitulos = []Subcapitulo{Gastos, GastosSinFactura, IngresosConSG, IngresosSinSG, BienesAlta, BienesMejora, BienesBaja, BienesRegularizacion}

// Obligado es la persona física titular del LROE.
type Obligado struct {
	NIF       string `json:"nif"`
	Nombre    string `json:"nombre"`
	Apellido1 string `json:"apellido1"`
	Apellido2 string `json:"apellido2"`
}

// NombreCompleto es apellidos y nombre, como pide ApellidosNombreRazonSocial.
func (o Obligado) NombreCompleto() string {
	return strings.Join(strings.Fields(strings.Join([]string{o.Apellido1, o.Apellido2, o.Nombre}, " ")), " ")
}

var personalSerial = regexp.MustCompile(`^IDCES-([0-9A-Z]{9})$`)

// ObligadoDeCertificado sale del sujeto de un certificado de persona física de la FNMT: serialNumber IDCES-<NIF>, GN
// y SN. El primer apellido es la primera palabra de SN; un apellido compuesto se corrige a mano.
func ObligadoDeCertificado(serialNumber, givenName, surname string) (Obligado, error) {
	match := personalSerial.FindStringSubmatch(strings.TrimSpace(serialNumber))
	if match == nil {
		return Obligado{}, fmt.Errorf("el certificado no es de persona física (serialNumber %q)", serialNumber)
	}
	first, rest, _ := strings.Cut(strings.TrimSpace(surname), " ")
	return Obligado{NIF: match[1], Nombre: strings.TrimSpace(givenName), Apellido1: first, Apellido2: strings.TrimSpace(rest)}, nil
}

// Cabecera es el JSON de eus-bizkaia-n3-data para consultar un subcapítulo del 140.
func Cabecera(o Obligado, s Subcapitulo, ejercicio string) string {
	type inte struct {
		NIF string `json:"nif"`
		Nrs string `json:"nrs"`
		Ap1 string `json:"ap1"`
		Ap2 string `json:"ap2"`
	}
	type drs struct {
		Mode string `json:"mode"`
		Ejer string `json:"ejer"`
	}
	data, _ := json.Marshal(struct {
		Con  string `json:"con"`
		Apa  string `json:"apa"`
		Inte inte   `json:"inte"`
		Drs  drs    `json:"drs"`
	}{"LROE", s.Codigo, inte{o.NIF, o.Nombre, o.Apellido1, o.Apellido2}, drs{"140", ejercicio}})
	return string(data)
}

// Peticion es el XML de consulta de una página de un subcapítulo, sin filtros.
func Peticion(o Obligado, s Subcapitulo, ejercicio string, pagina int) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<%s:%s xmlns:%s="%s%s">`, s.prefijo, s.raiz, s.prefijo, esquemas, s.esquema)
	fmt.Fprintf(&b, "<Cabecera><Modelo>140</Modelo><Capitulo>%s</Capitulo><Subcapitulo>%s</Subcapitulo>", s.Capitulo, s.Codigo)
	fmt.Fprintf(&b, "<Operacion>C00</Operacion><Version>1.0</Version><Ejercicio>%s</Ejercicio>", escape(ejercicio))
	fmt.Fprintf(&b, "<ObligadoTributario><NIF>%s</NIF><ApellidosNombreRazonSocial>%s</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>",
		escape(o.NIF), escape(o.NombreCompleto()))
	fmt.Fprintf(&b, "<%s><NumPaginaConsulta>%d</NumPaginaConsulta></%s>", s.filtro, pagina, s.filtro)
	fmt.Fprintf(&b, "</%s:%s>", s.prefijo, s.raiz)
	return b.Bytes()
}

func escape(text string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(text))
	return b.String()
}

// Ruta es dónde se guarda una página consultada en un momento dado.
func Ruta(momento time.Time, s Subcapitulo, ejercicio string, pagina int) string {
	return fmt.Sprintf("%s/%s/140-%s-%s-p%d.xml", Carpeta, momento.Format("2006-01-02T150405"), ejercicio, s.Codigo, pagina)
}

var pageFile = regexp.MustCompile(`/140-\d{4}-(\d\.\d)-p\d+\.xml$`)

// DeRuta reconoce el subcapítulo de una página guardada con Ruta.
func DeRuta(ruta string) (Subcapitulo, bool) {
	match := pageFile.FindStringSubmatch(ruta)
	if match == nil {
		return Subcapitulo{}, false
	}
	for _, s := range Subcapitulos {
		if s.Codigo == match[1] {
			return s, true
		}
	}
	return Subcapitulo{}, false
}

// Pagina resume ResultadoConsulta: la página leída, cuántas hay, si quedan más y el total de registros.
type Pagina struct {
	Numero, Total, Registros int
	Mas                      bool
}

// Leer convierte una respuesta de consulta en su página y sus registros con las columnas de la exportación CSV.
func Leer(s Subcapitulo, data []byte) (Pagina, []*jsonorden.Object, error) {
	root, err := parse(data)
	if err != nil {
		return Pagina{}, nil, err
	}
	if root.nombre != s.respuesta {
		return Pagina{}, nil, fmt.Errorf("la respuesta es %s y se esperaba %s", root.nombre, s.respuesta)
	}
	result := root.hijo("ResultadoConsulta")
	if result == nil {
		return Pagina{}, nil, fmt.Errorf("respuesta sin ResultadoConsulta")
	}
	var page Pagina
	if _, err := fmt.Sscan(result.texto("NumPaginaConsulta"), &page.Numero); err != nil {
		return Pagina{}, nil, fmt.Errorf("NumPaginaConsulta: %w", err)
	}
	if result.texto("ExistenRegistros") != "S" {
		return page, nil, nil
	}
	paging := result.hijo("Paginacion")
	if paging == nil {
		return Pagina{}, nil, fmt.Errorf("respuesta con registros y sin Paginacion")
	}
	if _, err := fmt.Sscan(paging.texto("NumPaginasTotales")+" "+paging.texto("NumRegistrosTotales"), &page.Total, &page.Registros); err != nil {
		return Pagina{}, nil, fmt.Errorf("Paginacion: %w", err)
	}
	page.Mas = paging.texto("ExistenMasRegistros") == "S"
	var rows []*jsonorden.Object
	for i, record := range root.camino(s.coleccion).todos(s.elemento) {
		row, err := s.leer(record)
		if err != nil {
			return Pagina{}, nil, fmt.Errorf("%s %d: %w", s.elemento, i+1, err)
		}
		rows = append(rows, row)
	}
	return page, rows, nil
}

type nodo struct {
	nombre string
	hijos  []*nodo
	valor  string
	bruto  string
}

func parse(data []byte) (*nodo, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	top := &nodo{}
	stack := []*nodo{top}
	var text strings.Builder
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("XML inválido: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			child := &nodo{nombre: t.Name.Local}
			parent := stack[len(stack)-1]
			parent.hijos = append(parent.hijos, child)
			stack = append(stack, child)
			text.Reset()
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			current := stack[len(stack)-1]
			if len(current.hijos) == 0 {
				current.bruto = text.String()
				current.valor = strings.TrimSpace(current.bruto)
			}
			stack = stack[:len(stack)-1]
			text.Reset()
		}
	}
	if len(top.hijos) != 1 {
		return nil, fmt.Errorf("XML sin elemento raíz")
	}
	return top.hijos[0], nil
}

func (n *nodo) hijo(name string) *nodo {
	if n == nil {
		return nil
	}
	for _, child := range n.hijos {
		if child.nombre == name {
			return child
		}
	}
	return nil
}

func (n *nodo) camino(path string) *nodo {
	for name := range strings.SplitSeq(path, "/") {
		n = n.hijo(name)
	}
	return n
}

func (n *nodo) texto(path string) string {
	if found := n.camino(path); found != nil {
		return found.valor
	}
	return ""
}

func (n *nodo) todos(name string) []*nodo {
	if n == nil {
		return nil
	}
	var found []*nodo
	for _, child := range n.hijos {
		if child.nombre == name {
			found = append(found, child)
		}
	}
	return found
}

//go:embed esquemas/batuz_Enumerados.xsd
var enumerados []byte

var descripciones = sync.OnceValue(func() map[string]map[string]string {
	var schema struct {
		Tipos []struct {
			Nombre  string `xml:"name,attr"`
			Valores []struct {
				Valor string `xml:"value,attr"`
				Texto string `xml:"annotation>documentation"`
			} `xml:"restriction>enumeration"`
		} `xml:"simpleType"`
	}
	if err := xml.Unmarshal(enumerados, &schema); err != nil {
		panic(fmt.Sprintf("batuz_Enumerados.xsd: %v", err))
	}
	result := map[string]map[string]string{}
	for _, tipo := range schema.Tipos {
		values := map[string]string{}
		for _, value := range tipo.Valores {
			values[value.Valor] = strings.TrimSpace(value.Texto)
		}
		result[tipo.Nombre] = values
	}
	return result
})

// clave escribe un código con su descripción oficial, «F1 - Factura…»; con junto, «N-No». Un código que el XSD no
// describe se deja solo.
func clave(enumeracion, code string, junto bool) string {
	text, ok := descripciones()[enumeracion][code]
	if code == "" || !ok || text == "" {
		return code
	}
	if junto {
		return code + "-" + text
	}
	return code + " - " + text
}

// descripcion es solo el texto oficial de un código, sin el código; sin texto, el propio código.
func descripcion(enumeracion, code string) string {
	if text := descripciones()[enumeracion][code]; text != "" {
		return strings.TrimSpace(text)
	}
	return code
}

var decimal = regexp.MustCompile(`^(-?)(\d+)(?:\.(\d{1,2}))?$`)

func spanish(value string) (string, error) {
	match := decimal.FindStringSubmatch(value)
	if match == nil {
		return "", fmt.Errorf("importe %q no es decimal con punto", value)
	}
	digits, cents := match[2], match[3]
	for len(cents) < 2 {
		cents += "0"
	}
	var grouped []string
	for len(digits) > 3 {
		grouped = append([]string{digits[len(digits)-3:]}, grouped...)
		digits = digits[:len(digits)-3]
	}
	return match[1] + strings.Join(append([]string{digits}, grouped...), ".") + "," + cents, nil
}

var day = regexp.MustCompile(`^(\d{2})-(\d{2})-(\d{4})$`)

// fila acumula las columnas no vacías de un registro en el orden de la exportación CSV.
type fila struct {
	campos *jsonorden.Object
	err    error
}

func (f *fila) poner(key, value string) {
	if value != "" {
		f.campos.Set(key, value)
	}
}

func (f *fila) euros(key, value string) {
	if value == "" || f.err != nil {
		return
	}
	text, err := spanish(value)
	if err != nil {
		f.err = fmt.Errorf("%s: %w", key, err)
		return
	}
	f.campos.Set(key, text+" €")
}

func (f *fila) porcentaje(key, value string) {
	if value == "" || f.err != nil {
		return
	}
	text, err := spanish(value)
	if err != nil {
		f.err = fmt.Errorf("%s: %w", key, err)
		return
	}
	f.campos.Set(key, text+" %")
}

func (f *fila) fecha(key, value string) {
	if value == "" || f.err != nil {
		return
	}
	match := day.FindStringSubmatch(value)
	if match == nil {
		f.err = fmt.Errorf("%s: fecha %q no es dd-mm-aaaa", key, value)
		return
	}
	f.campos.Set(key, match[1]+"/"+match[2]+"/"+match[3])
}

func estado(record *nodo) string {
	code := record.texto("SituacionRegistro/EstadoRegistro")
	if text, ok := descripciones()["EstadoRegistroConsultaEnum"][code]; ok && text != "" {
		return text
	}
	return code
}

func gasto(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosGasto")
	if data == nil {
		return nil, fmt.Errorf("sin DatosGasto")
	}
	f := &fila{campos: &jsonorden.Object{}}
	issuer := data.hijo("EmisorFacturaRecibida")
	if other := issuer.hijo("IDOtro"); other != nil {
		f.poner("Tipo ID Emisor", clave("TipoDocumentoIdentificativoEnum", other.texto("IDType"), true))
		f.poner("ID Emisor", other.texto("ID"))
		f.poner("Cod. país Emisor", other.texto("CodigoPais"))
	} else {
		f.poner("Tipo ID Emisor", "NIF")
		f.poner("ID Emisor", issuer.texto("NIF"))
	}
	f.poner("Apellidos y Nombre o Razón Social Emisor", strings.ToUpper(issuer.texto("ApellidosNombreRazonSocial")))
	header := data.hijo("CabeceraFactura")
	f.fecha("Fecha expedición", header.texto("FechaExpedicionFactura"))
	f.poner("Serie factura", header.texto("SerieFactura"))
	f.poner("Número factura", header.texto("NumFactura"))
	f.euros("Importe total", data.texto("DatosFactura/ImporteTotalFactura"))
	f.fecha("Fecha operación", header.texto("FechaOperacion"))
	f.fecha("Fecha recepción", header.texto("FechaRecepcion"))
	f.poner("Tipo factura", clave("ClaveTipoFacturaGastosEnum", header.texto("TipoFactura"), false))
	for i, key := range data.camino("DatosFactura/Claves").todos("IDClave") {
		f.poner(fmt.Sprintf("Clave régimen de IVA %d", i+1),
			clave("OperacionTrascendenciaTributariaGastoEnum", key.texto("ClaveRegimenIvaOpTrascendencia"), false))
	}
	if rectifying := header.hijo("FacturaRectificativa"); rectifying != nil {
		f.poner("Código rectificativa", clave("ClaveCodigoFacturaRectificativaEnum", rectifying.texto("Codigo"), false))
		f.poner("Tipo rectificativa", clave("ClaveTipoRectificativaEnum", rectifying.texto("Tipo"), false))
		f.euros("Base rectificada", rectifying.texto("ImporteRectificacionSustitutiva/BaseRectificada"))
		f.euros("Cuota rectificada", rectifying.texto("ImporteRectificacionSustitutiva/CuotaRectificada"))
		f.euros("Cuota recargo rectificada", rectifying.texto("ImporteRectificacionSustitutiva/CuotaRecargoRectificada"))
	}
	for i, line := range data.camino("RentaIVA").todos("DetalleRentaIVA") {
		n := fmt.Sprintf(" %d", i+1)
		f.poner("Actividad"+n, line.texto("Epigrafe"))
		f.poner("Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF"+n,
			clave("BienAfectoIRPFYOIVAEnum", line.texto("BienAfectoIRPFYOIVA"), false))
		f.poner("Concepto"+n, clave("ConceptoEnum", line.texto("Concepto"), false))
		f.poner("Referencia del bien/agrupación"+n, line.texto("ReferenciaBien"))
		f.poner("Inversión sujeto pasivo"+n, clave("SiNoEnum", line.texto("InversionSujetoPasivo"), true))
		f.poner("Recargo de equivalencia o Régimen simplificado"+n,
			clave("OperacionRecargoEquivalenciaORegimenSimplificadoEnum", line.texto("OperacionEnRecargoDeEquivalenciaORegimenSimplificado"), false))
		f.euros("Base imponible"+n, line.texto("BaseImponible"))
		f.porcentaje("Tipo impositivo"+n, line.texto("TipoImpositivo"))
		f.euros("Cuota IVA soportada"+n, line.texto("CuotaIVASoportada"))
		f.euros("Cuota IVA deducible"+n, line.texto("CuotaIVADeducible"))
		f.porcentaje("Tipo recargo equivalencia"+n, line.texto("TipoRecargoEquivalencia"))
		f.euros("Cuota recargo equivalencia"+n, line.texto("CuotaRecargoEquivalencia"))
		f.porcentaje("Porcentaje compensación REAGYP"+n, line.texto("PorcentajeCompensacionREAGYP"))
		f.euros("Importe compensación REAGYP"+n, line.texto("ImporteCompensacionREAGYP"))
		f.euros("Importe gasto IRPF"+n, line.texto("ImporteGastoIRPF"))
		f.poner("Criterio de cobros y pagos"+n, clave("SiNoEnum", line.texto("CriterioCobrosYPagos"), true))
	}
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

// gastoSinFactura no tiene equivalente en el CSV de gastos con factura: usa sus mismas columnas para la contraparte,
// la renta y el estado, y «Subcapítulo» lo distingue.
func gastoSinFactura(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosGasto")
	if data == nil {
		return nil, fmt.Errorf("sin DatosGasto")
	}
	f := &fila{campos: &jsonorden.Object{}}
	if party := data.hijo("ContraparteDeclaradaProveedora"); party != nil {
		if other := party.hijo("IDOtro"); other != nil {
			f.poner("Tipo ID Emisor", clave("TipoDocumentoIdentificativoEnum", other.texto("IDType"), true))
			f.poner("ID Emisor", other.texto("ID"))
			f.poner("Cod. país Emisor", other.texto("CodigoPais"))
		} else {
			f.poner("Tipo ID Emisor", "NIF")
			f.poner("ID Emisor", party.texto("NIF"))
		}
		f.poner("Apellidos y Nombre o Razón Social Emisor", strings.ToUpper(party.texto("ApellidosNombreRazonSocial")))
	}
	f.fecha("Fecha operación", data.texto("FechaOperacion"))
	if invoice := data.hijo("IDFacturaPeriodificar"); invoice != nil {
		f.poner("Serie factura periodificada", invoice.texto("SerieFactura"))
		f.poner("Número factura periodificada", invoice.texto("NumFactura"))
		f.fecha("Fecha expedición factura periodificada", invoice.texto("FechaExpedicionFactura"))
	}
	income := data.hijo("Renta")
	f.poner("Actividad 1", income.texto("Epigrafe"))
	f.poner("Concepto 1", clave("ConceptoEnum", income.texto("Concepto"), false))
	f.poner("Línea 1", income.texto("Linea"))
	f.poner("Referencia del bien/agrupación 1", income.texto("ReferenciaBien"))
	f.euros("Importe gasto IRPF 1", income.texto("ImporteGastoIRPF"))
	f.poner("Criterio de cobros y pagos 1", clave("SiNoEnum", income.texto("CriterioCobrosYPagos"), true))
	f.poner("Subcapítulo", clave("SubcapituloModelo140Enum", "2.2", false))
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

func ingresoConSG(record *nodo) (*jsonorden.Object, error) {
	ticket := record.hijo("TicketBai")
	if ticket == nil {
		return nil, fmt.Errorf("sin TicketBai")
	}
	return ingreso(record, ticket.hijo("Sujetos"), ticket.hijo("Factura"), record.hijo("Renta"),
		"OperacionTrascendenciaTributariaTBAIEnum", "S")
}

func ingresoSinSG(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosIngreso")
	if data == nil {
		return nil, fmt.Errorf("sin DatosIngreso")
	}
	invoice := data.hijo("Factura")
	return ingreso(record, invoice, invoice, data.hijo("Renta"), "OperacionTrascendenciaTributariaIngresoEnum", "N")
}

// ingreso escribe una factura emitida; parties lleva los destinatarios y quién la emitió, que en el 1.1 están en los
// sujetos del TicketBAI y en el 1.2 en la propia factura.
func ingreso(record, parties, invoice, income *nodo, claves, guarantee string) (*jsonorden.Object, error) {
	if invoice == nil {
		return nil, fmt.Errorf("sin Factura")
	}
	f := &fila{campos: &jsonorden.Object{}}
	if recipient := parties.camino("Destinatarios/IDDestinatario"); recipient != nil {
		if other := recipient.hijo("IDOtro"); other != nil {
			f.poner("Tipo ID Destinatario", clave("TipoDocumentoIdentificativoEnum", other.texto("IDType"), true))
			f.poner("ID Destinatario", other.texto("ID"))
			f.poner("Cod. país Destinatario", other.texto("CodigoPais"))
		} else {
			f.poner("Tipo ID Destinatario", "NIF")
			f.poner("ID Destinatario", recipient.texto("NIF"))
		}
		f.poner("Apellidos y Nombre o Razón Social Destinatario", strings.ToUpper(recipient.texto("ApellidosNombreRazonSocial")))
	}
	header, data := invoice.hijo("CabeceraFactura"), invoice.hijo("DatosFactura")
	f.fecha("Fecha expedición", header.texto("FechaExpedicionFactura"))
	f.poner("Serie factura", header.texto("SerieFactura"))
	f.poner("Número factura", header.texto("NumFactura"))
	f.fecha("Fecha operación", data.texto("FechaOperacion"))
	f.euros("Importe total", data.texto("ImporteTotalFactura"))
	f.euros("Retención soportada", data.texto("RetencionSoportada"))
	for i, key := range data.camino("Claves").todos("IDClave") {
		f.poner(fmt.Sprintf("Clave régimen de IVA %d", i+1), clave(claves, key.texto("ClaveRegimenIvaOpTrascendencia"), false))
	}
	f.poner("Asiento resumen", clave("SiNoEnum", header.texto("AsientoResumen"), true))
	f.poner("Emisor de la factura", clave("EmitidaPorTercerosEnum", parties.texto("EmitidaPorTercerosODestinatario"), false))
	f.poner("Fact. emitida en sustitución de fact. simplificada", clave("SiNoEnum", header.texto("FacturaEmitidaSustitucionSimplificada"), true))
	if rectifying := header.hijo("FacturaRectificativa"); rectifying != nil {
		f.poner("Código rectificativa", clave("ClaveCodigoFacturaRectificativaEnum", rectifying.texto("Codigo"), false))
		f.poner("Tipo rectificativa", clave("ClaveTipoRectificativaEnum", rectifying.texto("Tipo"), false))
		f.euros("Base rectificada", rectifying.texto("ImporteRectificacionSustitutiva/BaseRectificada"))
		f.euros("Cuota rectificada", rectifying.texto("ImporteRectificacionSustitutiva/CuotaRectificada"))
		f.euros("Cuota recargo rectificada", rectifying.texto("ImporteRectificacionSustitutiva/CuotaRecargoRectificada"))
	}
	for i, line := range income.todos("DetalleRenta") {
		n := fmt.Sprintf(" %d", i+1)
		f.poner("Actividad"+n, line.texto("Epigrafe"))
		f.euros("Importe ingreso IRPF/Ganancia patrimonial"+n, line.texto("ImporteIngresoIRPF"))
		f.poner("Criterio de cobros y pagos"+n, clave("SiNoEnum", line.texto("CriterioCobrosYPagos"), true))
	}
	breakdown := invoice.hijo("TipoDesglose")
	if whole := breakdown.hijo("DesgloseFactura"); whole != nil {
		f.desglose("D.Fact.: ", whole)
	}
	if byOperation := breakdown.hijo("DesgloseTipoOperacion"); byOperation != nil {
		if services := byOperation.hijo("PrestacionServicios"); services != nil {
			f.desglose("D.Prest.Servicios: ", services)
		}
		if goods := byOperation.hijo("Entrega"); goods != nil {
			f.desglose("D.Entr.Bienes: ", goods)
		}
	}
	f.poner("Software garante", clave("SiNoEnum", guarantee, true))
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

// desglose numera seguidas, como la exportación, las líneas exentas, las de IVA de todas las no exentas y las no
// sujetas.
func (f *fila) desglose(prefix string, n *nodo) {
	for i, line := range n.camino("Sujeta/Exenta").todos("DetalleExenta") {
		k := fmt.Sprintf(" %d", i+1)
		f.poner(prefix+"Sujeta exenta.Causa"+k, clave("CausaExencionEnum", line.texto("CausaExencion"), false))
		f.euros(prefix+"Sujeta exenta.Base imponible exenta"+k, line.texto("BaseImponible"))
	}
	index := 0
	for _, taxed := range n.camino("Sujeta/NoExenta").todos("DetalleNoExenta") {
		kind := clave("TipoOperacionSujetaNoExentaEnum", taxed.texto("TipoNoExenta"), false)
		for _, line := range taxed.camino("DesgloseIVA").todos("DetalleIVA") {
			index++
			k := fmt.Sprintf(" %d", index)
			f.poner(prefix+"Sujeta no exenta.Tipo no exenta"+k, kind)
			f.euros(prefix+"Sujeta no exenta.Base imponible"+k, line.texto("BaseImponible"))
			f.porcentaje(prefix+"Sujeta no exenta.Tipo impositivo"+k, line.texto("TipoImpositivo"))
			f.euros(prefix+"Sujeta no exenta.Cuota impuesto"+k, line.texto("CuotaImpuesto"))
			f.porcentaje(prefix+"Sujeta no exenta.Tipo recargo equivalencia"+k, line.texto("TipoRecargoEquivalencia"))
			f.euros(prefix+"Sujeta no exenta.Cuota recargo equivalencia"+k, line.texto("CuotaRecargoEquivalencia"))
			f.poner(prefix+"Sujeta no exenta.Op. recargo de equivalencia o régimen simplificado"+k,
				clave("SiNoEnum", line.texto("OperacionEnRecargoDeEquivalenciaORegimenSimplificado"), true))
		}
	}
	for i, line := range n.hijo("NoSujeta").todos("DetalleNoSujeta") {
		k := fmt.Sprintf(" %d", i+1)
		f.poner(prefix+"No sujeta.Causa no sujeción"+k, clave("CausaNoSujetaEnum", line.texto("CausaNoSujecion"), false))
		f.euros(prefix+"No sujeta.Importe"+k, line.texto("Importe"))
	}
}

func bienAlta(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosBienAlta")
	if data == nil {
		return nil, fmt.Errorf("sin DatosBienAlta")
	}
	f := &fila{campos: &jsonorden.Object{}}
	f.poner("Referencia bien", data.texto("ReferenciaBien"))
	f.fecha("Fecha operación", data.texto("FechaOperacion"))
	f.poner("Tipo operación", "Alta")
	f.poner("Tipo bien", clave("TipoBienEnum", data.texto("TipoBien"), false))
	f.poner("Subtipo bien", clave("SubTipoBienEnum", data.texto("SubTipoBien"), false))
	f.poner("Descripción", descripcionBien(data.hijo("DatosBien")))
	f.poner("Titularidad", descripcion("TituloEnum", data.texto("Titulo")))
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

func bienMejora(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosBienMejora")
	if data == nil {
		return nil, fmt.Errorf("sin DatosBienMejora")
	}
	f := &fila{campos: &jsonorden.Object{}}
	f.poner("Referencia bien", data.texto("ReferenciaBien"))
	f.poner("Referencia bien original", data.texto("ReferenciaBienOriginal"))
	f.fecha("Fecha operación", data.texto("FechaOperacion"))
	f.poner("Tipo operación", "Mejora")
	f.poner("Titularidad", descripcion("TituloEnum", data.texto("Titulo")))
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

func bienBaja(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosBienBaja")
	if data == nil {
		return nil, fmt.Errorf("sin DatosBienBaja")
	}
	f := &fila{campos: &jsonorden.Object{}}
	f.poner("Referencia bien", data.texto("ReferenciaBien"))
	f.fecha("Fecha operación", data.texto("FechaOperacion"))
	f.poner("Tipo operación", "Baja")
	f.poner("Motivo", clave("MotivoBajaBienEnum", data.texto("Motivo"), false))
	f.euros("Regularización transmisión/otros", data.texto("IVA/RegularizacionTransmisionOtros"))
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

func bienRegularizacion(record *nodo) (*jsonorden.Object, error) {
	data := record.hijo("DatosBienRegularizacionAnual")
	if data == nil {
		return nil, fmt.Errorf("sin DatosBienRegularizacionAnual")
	}
	f := &fila{campos: &jsonorden.Object{}}
	f.poner("Referencia bien", data.texto("ReferenciaBien"))
	f.poner("Tipo operación", "Regularización anual")
	f.poner("Prorrata año inicio", data.texto("ProrrataAnoInicio"))
	f.poner("Prorrata anual definitiva", data.texto("ProrrataAnualDefinitiva"))
	f.euros("Regularización anual deducción", data.texto("RegularizacionAnualDeduccion"))
	f.poner("Estado", estado(record))
	return f.campos, f.err
}

// descripcionBien es el texto libre del bien cuando lo hay; en vehículos, teléfonos e inmuebles no hay descripción y
// se deja la matrícula, el número o la referencia catastral.
func descripcionBien(data *nodo) string {
	for _, path := range []string{"Otro/DescripcionAdicional", "Vehiculo/Matricula", "Telefono/NumeroTelefono", "Inmueble/ReferenciaCatastral"} {
		if text := data.texto(path); text != "" {
			return text
		}
	}
	return ""
}
