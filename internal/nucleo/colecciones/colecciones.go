// Package colecciones da a los programas de los agentes los datos del libro con forma estable (ADR 0024): ingresos,
// gastos y bienes de todos los ejercicios, con los importes en céntimos y las fechas AAAA-MM-DD. Son derivados del
// libro: no añaden ni corrigen nada de lo anotado.
package colecciones

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

// Contraparte es el cliente de un ingreso o el proveedor de un gasto.
type Contraparte struct {
	NIF    string `json:"nif" doc:"NIF, o el identificador del país si no es español"`
	TipoID string `json:"tipo_id,omitempty" doc:"tipo de identificador cuando no es un NIF español (02 NIF-IVA, 03 pasaporte…)"`
	Pais   string `json:"pais,omitempty" doc:"código de país cuando no es España"`
	Nombre string `json:"nombre"`
}

// Rectificativa son los datos de una factura rectificativa.
type Rectificativa struct {
	Codigo           string `json:"codigo" doc:"R1 a R5"`
	Tipo             string `json:"tipo" doc:"S por sustitución (lleva el importe nuevo y lo rectificado aparte), I por diferencias"`
	BaseRectificada  int64  `json:"base_rectificada" doc:"céntimos"`
	CuotaRectificada int64  `json:"cuota_rectificada" doc:"céntimos"`
}

// LineaIVA es una línea sujeta y no exenta de una factura emitida.
type LineaIVA struct {
	Base                int64  `json:"base" doc:"céntimos"`
	Tipo                string `json:"tipo" doc:"tipo impositivo en %, como \"21\" o \"10\""`
	Cuota               int64  `json:"cuota" doc:"céntimos"`
	RecargoEquivalencia int64  `json:"recargo_equivalencia,omitempty" doc:"céntimos"`
	Operacion           string `json:"operacion" doc:"S1 sin inversión del sujeto pasivo, S2 con ella"`
	Desglose            string `json:"desglose" doc:"factura, servicios o entrega: cómo desglosa la factura"`
}

// Exenta es una línea sujeta y exenta de una factura emitida.
type Exenta struct {
	Causa    string `json:"causa" doc:"causa de exención (E1 a E6)"`
	Base     int64  `json:"base" doc:"céntimos"`
	Desglose string `json:"desglose"`
}

// NoSujeta es una línea no sujeta de una factura emitida.
type NoSujeta struct {
	Causa    string `json:"causa" doc:"causa de no sujeción (OT, RL…)"`
	Importe  int64  `json:"importe" doc:"céntimos"`
	Desglose string `json:"desglose"`
}

// RentaIngreso es el ingreso en el IRPF de una factura emitida, por epígrafe.
type RentaIngreso struct {
	Epigrafe     string `json:"epigrafe"`
	Ingreso      int64  `json:"ingreso" doc:"ingreso computable en el IRPF, céntimos"`
	CriterioCaja bool   `json:"criterio_caja"`
}

// Ingreso es una factura emitida anotada en el capítulo 1 del LROE.
type Ingreso struct {
	ID                    string         `json:"id" doc:"identificador de la anotación en Kuestor"`
	Ejercicio             int            `json:"ejercicio" doc:"libro en el que está anotada"`
	Fecha                 string         `json:"fecha" doc:"fecha de expedición"`
	FechaOperacion        string         `json:"fecha_operacion,omitempty"`
	FechaIVA              string         `json:"fecha_iva" doc:"fecha de devengo, la que decide el trimestre del IVA"`
	Serie                 string         `json:"serie"`
	Numero                string         `json:"numero"`
	Estado                string         `json:"estado" doc:"estado en el LROE: Correcto, Anulado…"`
	Computa               bool           `json:"computa" doc:"cuenta en el IVA y en los modelos, como en el producto"`
	Cliente               *Contraparte   `json:"cliente"`
	Total                 int64          `json:"total" doc:"importe total de la factura, céntimos"`
	Base                  int64          `json:"base" doc:"suma de las bases de todas sus líneas (con IVA, exentas y no sujetas), céntimos"`
	Retencion             int64          `json:"retencion" doc:"retención soportada, céntimos"`
	Claves                []string       `json:"claves" doc:"claves de régimen de IVA (01 general, 02 exportación…)"`
	Rectificativa         *Rectificativa `json:"rectificativa"`
	SustituyeSimplificada bool           `json:"sustituye_simplificada"`
	IVA                   []LineaIVA     `json:"iva"`
	Exentas               []Exenta       `json:"exentas"`
	NoSujetas             []NoSujeta     `json:"no_sujetas"`
	Renta                 []RentaIngreso `json:"renta"`
	Documentos            []string       `json:"documentos" doc:"rutas de los originales enlazados (el PDF de la factura…)"`
}

// LineaGasto es una línea de un gasto: el IVA y el IRPF de un epígrafe y un concepto.
type LineaGasto struct {
	Linea                 int    `json:"linea,omitempty" doc:"número de línea del 2.2, solo en gastos sin factura"`
	Epigrafe              string `json:"epigrafe"`
	Concepto              string `json:"concepto" doc:"código del concepto de gasto; sus nombres, en kuestor.catalogo(\"Concepto\")"`
	BienAfecto            string `json:"bien_afecto" doc:"N ni bien de inversión ni afecto, I bien de inversión, A afecto…; nombres en kuestor.catalogo(\"BienAfectoIRPFYOIVA\")"`
	ReferenciaBien        string `json:"referencia_bien"`
	InversionSujetoPasivo bool   `json:"inversion_sujeto_pasivo"`
	Base                  int64  `json:"base" doc:"base imponible, céntimos"`
	Tipo                  string `json:"tipo" doc:"tipo impositivo en %"`
	CuotaSoportada        int64  `json:"cuota_soportada" doc:"céntimos"`
	CuotaDeducible        int64  `json:"cuota_deducible" doc:"céntimos"`
	GastoIRPF             int64  `json:"gasto_irpf" doc:"gasto deducible en el IRPF tal como se anotó, céntimos"`
	CriterioCaja          bool   `json:"criterio_caja"`
}

// Periodificada es la factura que reparte un gasto sin factura del 2.2.
type Periodificada struct {
	Serie  string `json:"serie"`
	Numero string `json:"numero"`
	Fecha  string `json:"fecha"`
}

// Gasto es un gasto anotado en el capítulo 2 del LROE, con factura (2.1) o sin ella (2.2).
type Gasto struct {
	ID             string         `json:"id"`
	Ejercicio      int            `json:"ejercicio" doc:"libro en el que está anotado"`
	Clase          string         `json:"clase" doc:"factura (2.1) o sin_factura (2.2)"`
	Fecha          string         `json:"fecha" doc:"expedición de la factura; en un gasto sin factura, la operación"`
	FechaOperacion string         `json:"fecha_operacion,omitempty"`
	FechaRecepcion string         `json:"fecha_recepcion,omitempty"`
	FechaIVA       string         `json:"fecha_iva" doc:"fecha de deducción: el trimestre en que se deduce su IVA"`
	FechaDevengo   string         `json:"fecha_devengo" doc:"fecha de devengo: el trimestre en que se devenga, que solo difiere en adquisiciones intracomunitarias e inversión del sujeto pasivo"`
	Serie          string         `json:"serie"`
	Numero         string         `json:"numero"`
	Estado         string         `json:"estado"`
	Computa        bool           `json:"computa"`
	Proveedor      *Contraparte   `json:"proveedor"`
	Total          int64          `json:"total" doc:"importe total de la factura, céntimos; en un gasto sin factura, la suma de su gasto en el IRPF"`
	Base           int64          `json:"base" doc:"suma de las bases imponibles de sus líneas, céntimos; cero en un gasto sin factura"`
	TipoFactura    string         `json:"tipo_factura" doc:"F1 completa, F2 simplificada, F5 importación…"`
	Claves         []string       `json:"claves" doc:"claves de régimen de IVA (01 general, 09 adquisición intracomunitaria…)"`
	Rectificativa  *Rectificativa `json:"rectificativa"`
	Periodificada  *Periodificada `json:"periodificada"`
	Lineas         []LineaGasto   `json:"lineas"`
	Documentos     []string       `json:"documentos"`
}

// Bien es una anotación del capítulo 3 del LROE: el alta, una mejora, la baja o la regularización anual de un bien.
type Bien struct {
	ID                 string   `json:"id"`
	Ejercicio          int      `json:"ejercicio"`
	Referencia         string   `json:"referencia"`
	ReferenciaOriginal string   `json:"referencia_original,omitempty" doc:"en una mejora, el bien mejorado"`
	Operacion          string   `json:"operacion" doc:"alta, mejora, baja o regularizacion"`
	Fecha              string   `json:"fecha"`
	TipoBien           string   `json:"tipo_bien" doc:"código del tipo de bien; nombres en kuestor.catalogo(\"TipoBien\")"`
	SubtipoBien        string   `json:"subtipo_bien"`
	Descripcion        string   `json:"descripcion"`
	Titularidad        string   `json:"titularidad"`
	Motivo             string   `json:"motivo,omitempty" doc:"motivo de la baja"`
	Regularizacion     int64    `json:"regularizacion" doc:"regularización del IVA en la baja o en la regularización anual, céntimos"`
	ProrrataInicio     string   `json:"prorrata_inicio,omitempty"`
	ProrrataDefinitiva string   `json:"prorrata_definitiva,omitempty"`
	Estado             string   `json:"estado"`
	Documentos         []string `json:"documentos"`
}

// Libro son las tres colecciones de un conjunto de anotaciones.
type Libro struct {
	Ingresos []Ingreso
	Gastos   []Gasto
	Bienes   []Bien
}

var (
	numeroDeLinea = regexp.MustCompile(` (\d+)$`)
	diaMesAnio    = regexp.MustCompile(`^(\d{2})/(\d{2})/(\d{4})$`)
	desgloses     = []struct{ prefijo, nombre string }{{"D.Fact.: ", "factura"}, {"D.Prest.Servicios: ", "servicios"}, {"D.Entr.Bienes: ", "entrega"}}
)

// DelLibro convierte las anotaciones del libro, en el orden en que llegan. rutas resuelve la fuente de un original
// enlazado (su identificador en datos/fuentes.json) a su ruta; una fuente sin ruta se deja fuera.
func DelLibro(anotaciones []*registros.Lroe, rutas map[string]string) Libro {
	libro := Libro{Ingresos: []Ingreso{}, Gastos: []Gasto{}, Bienes: []Bien{}}
	for _, anotacion := range anotaciones {
		if anotacion == nil {
			continue
		}
		c := campos{anotacion}
		documentos := []string{}
		for _, enlace := range anotacion.DocumentosOriginales {
			if ruta := rutas[enlace.Fuente]; ruta != "" && !slices.Contains(documentos, ruta) {
				documentos = append(documentos, ruta)
			}
		}
		switch anotacion.Tipo {
		case "ingreso":
			libro.Ingresos = append(libro.Ingresos, ingreso(anotacion, c, documentos))
		case "gasto":
			libro.Gastos = append(libro.Gastos, gasto(anotacion, c, documentos))
		case "bien":
			libro.Bienes = append(libro.Bienes, bien(anotacion, c, documentos))
		}
	}
	return libro
}

type campos struct{ anotacion *registros.Lroe }

func (c campos) texto(clave string) string {
	if c.anotacion.CamposOrigen == nil {
		return ""
	}
	valor, _ := c.anotacion.CamposOrigen.Get(clave)
	texto, _ := valor.(string)
	return strings.TrimSpace(texto)
}

func (c campos) importe(clave string) int64 {
	return int64(importes.Of(importes.SpanishMoney(c.texto(clave))))
}

func (c campos) fecha(clave string) string {
	texto := c.texto(clave)
	if partes := diaMesAnio.FindStringSubmatch(texto); partes != nil {
		return partes[3] + "-" + partes[2] + "-" + partes[1]
	}
	return texto
}

func (c campos) codigo(clave string) string {
	return Codigo(c.texto(clave))
}

func (c campos) si(clave string) bool {
	return c.codigo(clave) == "S"
}

// lineas da los números de línea que usan las claves con ese prefijo («Base imponible 1», «Base imponible 2»…).
func (c campos) lineas(prefijo string) []string {
	var numeros []string
	if c.anotacion.CamposOrigen == nil {
		return numeros
	}
	for _, clave := range c.anotacion.CamposOrigen.Keys() {
		if !strings.HasPrefix(clave, prefijo) {
			continue
		}
		if numero := numeroDeLinea.FindStringSubmatch(clave); numero != nil && !slices.Contains(numeros, numero[1]) {
			numeros = append(numeros, numero[1])
		}
	}
	return numeros
}

func (c campos) claves() []string {
	claves := []string{}
	for _, n := range c.lineas("Clave régimen de IVA ") {
		if clave := c.codigo("Clave régimen de IVA " + n); clave != "" {
			claves = append(claves, clave)
		}
	}
	return claves
}

func (c campos) contraparte(sufijo string) *Contraparte {
	nif, nombre := c.texto("ID "+sufijo), c.texto("Apellidos y Nombre o Razón Social "+sufijo)
	if nif == "" && nombre == "" {
		return nil
	}
	parte := &Contraparte{NIF: nif, Nombre: nombre, Pais: c.texto("Cod. país " + sufijo)}
	if tipo := c.codigo("Tipo ID " + sufijo); tipo != "" && tipo != "NIF" {
		parte.TipoID = tipo
	}
	return parte
}

func (c campos) rectificativa() *Rectificativa {
	codigo := c.codigo("Código rectificativa")
	if codigo == "" {
		return nil
	}
	return &Rectificativa{Codigo: codigo, Tipo: c.codigo("Tipo rectificativa"), BaseRectificada: c.importe("Base rectificada"),
		CuotaRectificada: c.importe("Cuota rectificada")}
}

func comun(anotacion *registros.Lroe) (serie, numero, estado string) {
	if anotacion.Serie != nil {
		serie = *anotacion.Serie
	}
	if anotacion.Numero != nil {
		numero = *anotacion.Numero
	}
	if anotacion.EstadoLroe != nil {
		estado = *anotacion.EstadoLroe
	}
	return serie, numero, estado
}

func ingreso(anotacion *registros.Lroe, c campos, documentos []string) Ingreso {
	serie, numero, estado := comun(anotacion)
	resultado := Ingreso{ID: anotacion.ID, Ejercicio: anotacion.EjercicioDerivadoFecha, Fecha: anotacion.Fecha,
		FechaOperacion: c.fecha("Fecha operación"), FechaIVA: modelos.FechaDevengo(anotacion), Serie: serie, Numero: numero,
		Estado: estado, Computa: modelos.Computa(anotacion), Cliente: c.contraparte("Destinatario"), Total: c.importe("Importe total"),
		Retencion: c.importe("Retención soportada"), Claves: c.claves(), Rectificativa: c.rectificativa(),
		SustituyeSimplificada: c.si("Fact. emitida en sustitución de fact. simplificada"), IVA: []LineaIVA{}, Exentas: []Exenta{},
		NoSujetas: []NoSujeta{}, Renta: []RentaIngreso{}, Documentos: documentos}
	for _, desglose := range desgloses {
		sujeta := desglose.prefijo + "Sujeta no exenta."
		for _, n := range c.lineas(sujeta + "Base imponible ") {
			resultado.IVA = append(resultado.IVA, LineaIVA{Base: c.importe(sujeta + "Base imponible " + n),
				Tipo: Porcentaje(c.texto(sujeta + "Tipo impositivo " + n)), Cuota: c.importe(sujeta + "Cuota impuesto " + n),
				RecargoEquivalencia: c.importe(sujeta + "Cuota recargo equivalencia " + n), Operacion: c.codigo(sujeta + "Tipo no exenta " + n),
				Desglose: desglose.nombre})
		}
		exenta := desglose.prefijo + "Sujeta exenta."
		for _, n := range c.lineas(exenta + "Base imponible exenta ") {
			resultado.Exentas = append(resultado.Exentas, Exenta{Causa: c.codigo(exenta + "Causa " + n),
				Base: c.importe(exenta + "Base imponible exenta " + n), Desglose: desglose.nombre})
		}
		noSujeta := desglose.prefijo + "No sujeta."
		for _, n := range c.lineas(noSujeta + "Importe ") {
			resultado.NoSujetas = append(resultado.NoSujetas, NoSujeta{Causa: c.codigo(noSujeta + "Causa no sujeción " + n),
				Importe: c.importe(noSujeta + "Importe " + n), Desglose: desglose.nombre})
		}
	}
	for _, linea := range resultado.IVA {
		resultado.Base += linea.Base
	}
	for _, linea := range resultado.Exentas {
		resultado.Base += linea.Base
	}
	for _, linea := range resultado.NoSujetas {
		resultado.Base += linea.Importe
	}
	for _, n := range c.lineas("Importe ingreso IRPF/Ganancia patrimonial ") {
		resultado.Renta = append(resultado.Renta, RentaIngreso{Epigrafe: c.texto("Actividad " + n),
			Ingreso: c.importe("Importe ingreso IRPF/Ganancia patrimonial " + n), CriterioCaja: c.si("Criterio de cobros y pagos " + n)})
	}
	return resultado
}

func gasto(anotacion *registros.Lroe, c campos, documentos []string) Gasto {
	serie, numero, estado := comun(anotacion)
	resultado := Gasto{ID: anotacion.ID, Ejercicio: anotacion.EjercicioDerivadoFecha, Clase: "factura", Fecha: anotacion.Fecha,
		FechaOperacion: c.fecha("Fecha operación"), FechaRecepcion: c.fecha("Fecha recepción"), FechaIVA: modelos.FechaDeduccion(anotacion),
		FechaDevengo: modelos.FechaDevengo(anotacion), Serie: serie, Numero: numero, Estado: estado, Computa: modelos.Computa(anotacion), Proveedor: c.contraparte("Emisor"),
		Total: c.importe("Importe total"), TipoFactura: c.codigo("Tipo factura"), Claves: c.claves(), Rectificativa: c.rectificativa(),
		Lineas: []LineaGasto{}, Documentos: documentos}
	if c.texto("Subcapítulo") != "" || (c.texto("Línea 1") != "" && c.texto("Base imponible 1") == "") {
		resultado.Clase = "sin_factura"
		if numero := c.texto("Número factura periodificada"); numero != "" {
			resultado.Periodificada = &Periodificada{Serie: c.texto("Serie factura periodificada"), Numero: numero,
				Fecha: c.fecha("Fecha expedición factura periodificada")}
		}
	}
	numeros := c.lineas("Actividad ")
	for _, n := range c.lineas("Base imponible ") {
		if !slices.Contains(numeros, n) {
			numeros = append(numeros, n)
		}
	}
	for _, n := range numeros {
		linea := LineaGasto{Epigrafe: c.texto("Actividad " + n), Concepto: c.codigo("Concepto " + n),
			BienAfecto:     c.codigo("Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF " + n),
			ReferenciaBien: c.texto("Referencia del bien/agrupación " + n), InversionSujetoPasivo: c.si("Inversión sujeto pasivo " + n),
			Base: c.importe("Base imponible " + n), Tipo: Porcentaje(c.texto("Tipo impositivo " + n)),
			CuotaSoportada: c.importe("Cuota IVA soportada " + n), CuotaDeducible: c.importe("Cuota IVA deducible " + n),
			GastoIRPF: c.importe("Importe gasto IRPF " + n), CriterioCaja: c.si("Criterio de cobros y pagos " + n)}
		if resultado.Clase == "sin_factura" {
			linea.Linea, _ = strconv.Atoi(c.texto("Línea " + n))
			resultado.Total += linea.GastoIRPF
		}
		resultado.Base += linea.Base
		resultado.Lineas = append(resultado.Lineas, linea)
	}
	return resultado
}

func bien(anotacion *registros.Lroe, c campos, documentos []string) Bien {
	_, _, estado := comun(anotacion)
	operacion := strings.ToLower(c.texto("Tipo operación"))
	if strings.HasPrefix(operacion, "regularizaci") {
		operacion = "regularizacion"
	}
	fecha := c.fecha("Fecha operación")
	if fecha == "" {
		fecha = anotacion.Fecha
	}
	regularizacion := c.importe("Regularización transmisión/otros")
	if regularizacion == 0 {
		regularizacion = c.importe("Regularización anual deducción")
	}
	return Bien{ID: anotacion.ID, Ejercicio: anotacion.EjercicioDerivadoFecha, Referencia: c.texto("Referencia bien"),
		ReferenciaOriginal: c.texto("Referencia bien original"), Operacion: operacion, Fecha: fecha, TipoBien: c.codigo("Tipo bien"),
		SubtipoBien: c.codigo("Subtipo bien"), Descripcion: c.texto("Descripción"), Titularidad: c.texto("Titularidad"),
		Motivo: c.codigo("Motivo"), Regularizacion: regularizacion, ProrrataInicio: c.texto("Prorrata año inicio"),
		ProrrataDefinitiva: c.texto("Prorrata anual definitiva"), Estado: estado, Documentos: documentos}
}

// Codigo es el código de un valor del libro tal como lo escribe la exportación («01 - Operación de régimen general…»,
// «S-Sí», «N - Adquisición…»): lo que va antes de la descripción.
func Codigo(valor string) string {
	valor = strings.TrimSpace(valor)
	if antes, _, ok := strings.Cut(valor, " - "); ok {
		return strings.TrimSpace(antes)
	}
	if antes, despues, ok := strings.Cut(valor, "-"); ok && antes != "" && !strings.ContainsAny(despues, "0123456789") {
		return antes
	}
	return valor
}

// Porcentaje lee un tipo como lo escribe la exportación («21,00 %») y lo deja sin ceros sobrantes («21», «7.5»).
func Porcentaje(texto string) string {
	texto = strings.ReplaceAll(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(texto), "%")), ",", ".")
	if strings.Contains(texto, ".") {
		texto = strings.TrimRight(strings.TrimRight(texto, "0"), ".")
		if texto == "" {
			texto = "0"
		}
	}
	return texto
}
