package lroe

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	EsquemaAltaGastosConFactura      = "LROE_PF_140_2_1_Gastos_Confactura_AltaModifPeticion_V1_0_2.xsd"
	EsquemaRespuestaGastosConFactura = "LROE_PF_140_2_1_Gastos_Confactura_AltaModifRespuesta_V1_0_1.xsd"
	EsquemaAnulacionGastosConFactura = "LROE_PF_140_2_1_Gastos_Confactura_AnulacionPeticion_V1_0_0.xsd"
)

// HuellaGastoRecibido identifica el estado y contenido revisado de una factura del libro.
func HuellaGastoRecibido(g GastoRecibido) string {
	var b bytes.Buffer
	b.WriteString(g.Estado)
	escribirNodo(&b, g.datos)
	return fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))
}

// AnularGastosConFactura escribe la petición AN0 con la identidad exacta de cada factura consultada.
func AnularGastosConFactura(o Obligado, ejercicio string, gastos []GastoRecibido) ([]byte, error) {
	if len(gastos) == 0 || len(gastos) > 10000 {
		return nil, fmt.Errorf("%d gastos: una petición lleva de 1 a 10.000", len(gastos))
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfgcfap:LROEPF140GastosConFacturaAnulacionPeticion xmlns:lrpfgcfap="%s%s">`, esquemas, EsquemaAnulacionGastosConFactura)
	header(&b, o, Gastos, Anulacion, ejercicio)
	b.WriteString("<Gastos>")
	vistos := map[string]bool{}
	for _, g := range gastos {
		if vistos[g.Clave] {
			return nil, fmt.Errorf("%s repetido", g.Clave)
		}
		vistos[g.Clave] = true
		if !Reescribible(g.Estado) {
			return nil, fmt.Errorf("%s no está en vigor: %s", g.Clave, g.Estado)
		}
		if g.Ejercicio() != ejercicio {
			return nil, fmt.Errorf("%s es del ejercicio %s y la petición del %s", g.Clave, g.Ejercicio(), ejercicio)
		}
		cabecera, emisor := g.datos.hijo("CabeceraFactura"), g.datos.hijo("EmisorFacturaRecibida")
		if cabecera == nil || emisor == nil || claveDeDatos(g.datos) != g.Clave {
			return nil, fmt.Errorf("identidad incompleta de %s", g.Clave)
		}
		b.WriteString("<Gasto><IDGasto>")
		for _, campo := range []string{"SerieFactura", "NumFactura", "FechaExpedicionFactura"} {
			if n := cabecera.hijo(campo); n != nil {
				escribirNodo(&b, n)
			}
		}
		b.WriteString("<EmisorFacturaRecibida>")
		for _, campo := range []string{"NIF", "IDOtro"} {
			if n := emisor.hijo(campo); n != nil {
				escribirNodo(&b, n)
			}
		}
		b.WriteString("</EmisorFacturaRecibida></IDGasto></Gasto>")
	}
	b.WriteString("</Gastos></lrpfgcfap:LROEPF140GastosConFacturaAnulacionPeticion>")
	return b.Bytes(), nil
}

// GastoRecibido es una factura recibida tal como la tiene anotada el LROE en el 2.1. Su identidad es el emisor, la
// serie, el número y la fecha de expedición; datos es el bloque DatosGasto de la consulta, del mismo tipo que el Gasto
// de una petición de alta o modificación, y por eso se reenvía copiándolo.
type GastoRecibido struct {
	Clave  string
	Estado string
	datos  *nodo
}

// Titulo nombra la factura por su emisor y su número.
func (g GastoRecibido) Titulo() string {
	return g.datos.texto("EmisorFacturaRecibida/ApellidosNombreRazonSocial") + " · " + g.datos.texto("CabeceraFactura/NumFactura")
}

// Ejercicio es el año de la fecha de recepción, que es el del libro en que está anotada.
func (g GastoRecibido) Ejercicio() string {
	if match := day.FindStringSubmatch(g.datos.texto("CabeceraFactura/FechaRecepcion")); match != nil {
		return match[3]
	}
	return ""
}

func claveGasto(serie, numero, fecha string, emisor *nodo) string {
	id := emisor.texto("NIF")
	if id == "" {
		id = emisor.texto("IDOtro/ID")
	}
	if match := day.FindStringSubmatch(fecha); match != nil {
		fecha = match[3] + "-" + match[2] + "-" + match[1]
	}
	return strings.Join([]string{Gastos.Codigo, id, serie, numero, fecha}, "|")
}

func claveDeDatos(datos *nodo) string {
	return claveGasto(datos.texto("CabeceraFactura/SerieFactura"), datos.texto("CabeceraFactura/NumFactura"),
		datos.texto("CabeceraFactura/FechaExpedicionFactura"), datos.hijo("EmisorFacturaRecibida"))
}

func claveDeIDGasto(id *nodo) string {
	if id == nil {
		return ""
	}
	return claveGasto(id.texto("SerieFactura"), id.texto("NumFactura"), id.texto("FechaExpedicionFactura"), id.hijo("EmisorFacturaRecibida"))
}

// LeerGastosRecibidos lee las páginas de una consulta del 2.1 con cada factura entera, para reescribirla.
func LeerGastosRecibidos(paginas ...[]byte) ([]GastoRecibido, error) {
	var gastos []GastoRecibido
	for i, pagina := range paginas {
		root, err := parse(pagina)
		if err != nil {
			return nil, fmt.Errorf("página %d: %w", i+1, err)
		}
		if root.nombre != Gastos.respuesta {
			return nil, fmt.Errorf("página %d es %s y no una consulta del 2.1", i+1, root.nombre)
		}
		for j, record := range root.camino("Gastos").todos("Gasto") {
			datos := record.hijo("DatosGasto")
			if datos == nil {
				return nil, fmt.Errorf("página %d, gasto %d sin DatosGasto", i+1, j+1)
			}
			gastos = append(gastos, GastoRecibido{Clave: claveDeDatos(datos), Estado: record.texto("SituacionRegistro/EstadoRegistro"), datos: datos})
		}
	}
	return gastos, nil
}

// Orden de los campos de un DetalleRentaIVA en DetalleRentaIVAGastoType.
var ordenDetalle = []string{"TerritorioAltaActividad", "Epigrafe", "NumeroFijoOReferenciaCatastral", "BienAfectoIRPFYOIVA", "Concepto",
	"ReferenciaBien", "InversionSujetoPasivo", "OperacionEnRecargoDeEquivalenciaORegimenSimplificado", "BaseImponible", "TipoImpositivo",
	"CuotaIVASoportada", "CuotaIVADeducible", "TipoRecargoEquivalencia", "CuotaRecargoEquivalencia", "PorcentajeCompensacionREAGYP",
	"ImporteCompensacionREAGYP", "ImporteGastoIRPF", "CriterioCobrosYPagos"}

// CamposAjustables son los campos de una línea que un ajuste puede poner, cambiar o quitar: el epígrafe de la
// actividad, la calificación del gasto en el IRPF, la del bien y la cuota deducible.
var CamposAjustables = []string{"Epigrafe", "BienAfectoIRPFYOIVA", "Concepto", "ReferenciaBien",
	"OperacionEnRecargoDeEquivalenciaORegimenSimplificado", "CuotaIVADeducible", "ImporteGastoIRPF"}

// CamposCompletables son los que un ajuste solo puede poner en una línea que no los tiene: el IVA soportado que
// quedó sin anotar.
var CamposCompletables = []string{"TipoImpositivo", "CuotaIVASoportada"}

// CamposCorregibles son la base, el tipo y la cuota soportada que solo se cambian al corregir la factura anotada.
var CamposCorregibles = []string{"BaseImponible", "TipoImpositivo", "CuotaIVASoportada"}

// AjusteLinea fija campos ajustables de una línea, numerada desde 1; un valor vacío quita el campo.
type AjusteLinea struct {
	Linea  int               `json:"linea"`
	Campos map[string]string `json:"campos"`
}

// AjusteGasto es lo que el titular decide cambiar de una factura ya anotada. InvertirSigno pasa a negativo una
// rectificativa por diferencias que se anotó en positivo (total, bases y cuotas). Correccion permite además poner
// los importes de la factura cuando se anotaron mal: la base y la cuota soportada de cada línea y el total.
type AjusteGasto struct {
	Clave          string        `json:"clave"`
	FechaRecepcion string        `json:"fecha_recepcion,omitempty"`
	FechaOperacion *string       `json:"fecha_operacion,omitempty"`
	InvertirSigno  bool          `json:"invertir_signo,opcional"`
	Correccion     bool          `json:"correccion,opcional"`
	ImporteTotal   string        `json:"importe_total,opcional"`
	Lineas         []AjusteLinea `json:"lineas,opcional"`
	Nota           string        `json:"nota,opcional"`
}

// Cambio es un campo de la factura que la escritura deja distinto de como está anotado.
type Cambio struct {
	Campo   string `json:"campo"`
	Antes   string `json:"antes"`
	Despues string `json:"despues"`
}

// GastoEscrito es cada factura de una petición con lo que cambia respecto de lo anotado.
type GastoEscrito struct {
	Clave   string   `json:"clave"`
	Titulo  string   `json:"titulo"`
	Cambios []Cambio `json:"cambios"`
}

var (
	importe       = regexp.MustCompile(`^-?\d{1,12}\.\d{2}$`)
	epigrafe      = regexp.MustCompile(`^\d{1,7}$`)
	tipo          = regexp.MustCompile(`^\d{1,3}\.\d{2}$`)
	referencia    = regexp.MustCompile(`^.{1,10}$`)
	exigenBien    = []string{"621", "622", "680", "681", "682"}
	sinInversion  = []string{"02", "03", "05", "08", "13"}
	prohibenBien  = []string{"600", "601", "602", "606", "607", "608", "609", "640", "641", "64201", "64202", "643", "644", "649"}
	valoresCampos = map[string]string{"BienAfectoIRPFYOIVA": "BienAfectoIRPFYOIVAEnum", "Concepto": "ConceptoEnum",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "OperacionRecargoEquivalenciaORegimenSimplificadoEnum"}
)

func copiar(n *nodo) *nodo {
	c := &nodo{nombre: n.nombre, valor: n.valor, bruto: n.bruto}
	for _, h := range n.hijos {
		c.hijos = append(c.hijos, copiar(h))
	}
	return c
}

func poner(linea *nodo, campo, valor string) {
	for i, h := range linea.hijos {
		if h.nombre == campo {
			if valor == "" {
				linea.hijos = slices.Delete(linea.hijos, i, i+1)
			} else {
				h.valor, h.bruto = valor, valor
			}
			return
		}
	}
	if valor == "" {
		return
	}
	posicion := slices.Index(ordenDetalle, campo)
	at := len(linea.hijos)
	for i, h := range linea.hijos {
		if slices.Index(ordenDetalle, h.nombre) > posicion {
			at = i
			break
		}
	}
	linea.hijos = slices.Insert(linea.hijos, at, &nodo{nombre: campo, valor: valor, bruto: valor})
}

func negar(n *nodo) error {
	if n == nil || n.valor == "" {
		return nil
	}
	if !importe.MatchString(n.valor) {
		return fmt.Errorf("%s %q no es un importe", n.nombre, n.valor)
	}
	if strings.HasPrefix(n.valor, "-") {
		return fmt.Errorf("%s ya es negativo", n.nombre)
	}
	if strings.Trim(n.valor, "0.") != "" {
		n.valor = "-" + n.valor
		n.bruto = n.valor
	}
	return nil
}

func ajustar(datos *nodo, ajuste AjusteGasto) error {
	if err := ajustarFechas(datos, ajuste); err != nil {
		return err
	}
	lineas := datos.camino("RentaIVA").todos("DetalleRentaIVA")
	if ajuste.InvertirSigno {
		if datos.texto("CabeceraFactura/FacturaRectificativa/Tipo") != "I" {
			return fmt.Errorf("invertir el signo solo vale para una rectificativa por diferencias")
		}
	}
	if total := datos.camino("DatosFactura/ImporteTotalFactura"); ajuste.InvertirSigno && (total == nil || !strings.HasPrefix(total.valor, "-")) {
		if err := negar(total); err != nil {
			return err
		}
		for _, linea := range lineas {
			for _, campo := range []string{"BaseImponible", "CuotaIVASoportada", "CuotaIVADeducible"} {
				if err := negar(linea.hijo(campo)); err != nil {
					return err
				}
			}
		}
	}
	if ajuste.ImporteTotal != "" {
		total := datos.camino("DatosFactura/ImporteTotalFactura")
		switch {
		case !ajuste.Correccion:
			return fmt.Errorf("el importe total solo cambia en una corrección")
		case !importe.MatchString(ajuste.ImporteTotal):
			return fmt.Errorf("ImporteTotal %q no es un importe con punto y dos decimales", ajuste.ImporteTotal)
		case total == nil:
			return fmt.Errorf("la factura no tiene el importe total anotado")
		}
		total.valor, total.bruto = ajuste.ImporteTotal, ajuste.ImporteTotal
	}
	vistas := map[int]bool{}
	for _, a := range ajuste.Lineas {
		if a.Linea < 1 || a.Linea > len(lineas) {
			return fmt.Errorf("línea %d: la factura tiene %d", a.Linea, len(lineas))
		}
		if vistas[a.Linea] {
			return fmt.Errorf("línea %d ajustada dos veces", a.Linea)
		}
		vistas[a.Linea] = true
		for _, campo := range slices.Sorted(maps.Keys(a.Campos)) {
			valor := a.Campos[campo]
			corregible := ajuste.Correccion && slices.Contains(CamposCorregibles, campo)
			completable := !corregible && slices.Contains(CamposCompletables, campo)
			if !slices.Contains(CamposAjustables, campo) && !completable && !corregible {
				return fmt.Errorf("línea %d: %s no es ajustable", a.Linea, campo)
			}
			if anotado := lineas[a.Linea-1].hijo(campo); completable && anotado != nil {
				if anotado.valor == valor {
					continue
				}
				return fmt.Errorf("línea %d: %s ya está anotado y solo se completa si falta", a.Linea, campo)
			}
			if err := formato(campo, valor); err != nil {
				return fmt.Errorf("línea %d: %w", a.Linea, err)
			}
			poner(lineas[a.Linea-1], campo, valor)
		}
	}
	for i, linea := range lineas {
		if err := reglas(datos, linea); err != nil {
			return fmt.Errorf("línea %d: %w", i+1, err)
		}
	}
	if ajuste.Correccion {
		return cuadrar(datos, ajuste)
	}
	return nil
}

func ajustarFechas(datos *nodo, ajuste AjusteGasto) error {
	if ajuste.FechaRecepcion == "" && ajuste.FechaOperacion == nil {
		return nil
	}
	cabecera := datos.hijo("CabeceraFactura")
	expedicion := diaISO(cabecera.texto("FechaExpedicionFactura"))
	recepcion := diaISO(cabecera.texto("FechaRecepcion"))
	operacion := diaISO(cabecera.texto("FechaOperacion"))
	recepcionNueva := recepcion
	if ajuste.FechaRecepcion != "" {
		recepcionNueva = ajuste.FechaRecepcion
	}
	operacionNueva := operacion
	if ajuste.FechaOperacion != nil {
		operacionNueva = *ajuste.FechaOperacion
	}
	switch {
	case !fechaValida(recepcionNueva):
		return fmt.Errorf("fecha de recepción %q: aaaa-mm-dd y fecha válida", recepcionNueva)
	case !fechaValida(expedicion) || !fechaValida(recepcion):
		return fmt.Errorf("las fechas de expedición y recepción anotadas no son válidas")
	case recepcionNueva[:4] != recepcion[:4]:
		return fmt.Errorf("la recepción %s cambia de ejercicio: el traslado entre libros no está disponible", recepcionNueva)
	case recepcionNueva < expedicion:
		return fmt.Errorf("B4_2000109: la recepción %s es anterior a la expedición %s", recepcionNueva, expedicion)
	case operacionNueva != "" && !fechaValida(operacionNueva):
		return fmt.Errorf("fecha de operación %q: aaaa-mm-dd y fecha válida", operacionNueva)
	case (recepcionNueva != recepcion || operacionNueva != operacion) && strings.TrimSpace(ajuste.Nota) == "":
		return fmt.Errorf("indica en la nota el motivo y la fuente de las fechas corregidas")
	}
	if ajuste.FechaRecepcion != "" {
		poner(cabecera, "FechaRecepcion", serviceDay(recepcionNueva))
	}
	if ajuste.FechaOperacion != nil {
		if cabecera.hijo("FechaOperacion") == nil && operacionNueva != "" {
			for i, h := range cabecera.hijos {
				if h.nombre == "FechaRecepcion" {
					valor := serviceDay(operacionNueva)
					cabecera.hijos = slices.Insert(cabecera.hijos, i, &nodo{nombre: "FechaOperacion", valor: valor, bruto: valor})
					break
				}
			}
		} else {
			poner(cabecera, "FechaOperacion", diaOpcional(operacionNueva))
		}
	}
	return nil
}

// cuadrar comprueba una corrección contra la factura: la línea a la que cambia la base fija en la misma corrección su
// gasto del IRPF, y el total es la suma de bases y cuotas soportadas con el euro de margen de la cuota de cada línea.
func cuadrar(datos *nodo, ajuste AjusteGasto) error {
	lineas := datos.camino("RentaIVA").todos("DetalleRentaIVA")
	for _, a := range ajuste.Lineas {
		_, base := a.Campos["BaseImponible"]
		_, irpf := a.Campos["ImporteGastoIRPF"]
		if base && !irpf && lineas[a.Linea-1].texto("Concepto") != "" {
			return fmt.Errorf("línea %d: una corrección de la base fija también ImporteGastoIRPF", a.Linea)
		}
	}
	var suma int64
	for _, linea := range lineas {
		suma += centimos(linea.texto("BaseImponible")) + centimos(linea.texto("CuotaIVASoportada")) + centimos(linea.texto("CuotaRecargoEquivalencia"))
	}
	total := datos.texto("DatosFactura/ImporteTotalFactura")
	if abs(centimos(total)-suma) > 100 {
		return fmt.Errorf("el total %s no es la suma de bases y cuotas soportadas, %d.%02d", total, suma/100, abs(suma%100))
	}
	return nil
}

func formato(campo, valor string) error {
	if valor == "" {
		return nil
	}
	switch campo {
	case "CuotaIVADeducible", "ImporteGastoIRPF", "CuotaIVASoportada", "BaseImponible":
		if !importe.MatchString(valor) {
			return fmt.Errorf("%s %q no es un importe con punto y dos decimales", campo, valor)
		}
	case "ReferenciaBien":
		if !referencia.MatchString(valor) {
			return fmt.Errorf("ReferenciaBien %q: de 1 a 10 caracteres", valor)
		}
	case "Epigrafe":
		if !epigrafe.MatchString(valor) {
			return fmt.Errorf("Epigrafe %q: hasta 7 cifras", valor)
		}
		if !EpigrafePermitido(valor) {
			return fmt.Errorf("B4_2000080: el epígrafe %s no está en la lista de Batuz", valor)
		}
	case "TipoImpositivo":
		if !tipo.MatchString(valor) {
			return fmt.Errorf("TipoImpositivo %q: porcentaje con punto y dos decimales", valor)
		}
		if !TipoPermitido(valor) {
			return fmt.Errorf("B4_2000031: el tipo %s no está en la lista de tipos de Batuz", valor)
		}
	default:
		if _, ok := descripciones()[valoresCampos[campo]][valor]; !ok {
			return fmt.Errorf("%s %q no está en %s", campo, valor, valoresCampos[campo])
		}
	}
	return nil
}

func centimos(valor string) int64 {
	if valor == "" {
		return 0
	}
	negativo := strings.HasPrefix(valor, "-")
	entero, decimales, _ := strings.Cut(strings.TrimPrefix(valor, "-"), ".")
	n, _ := strconv.ParseInt(entero+(decimales + "00")[:2], 10, 64)
	if negativo {
		return -n
	}
	return n
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func signo(n int64) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// reglas son las validaciones de negocio del bloque Renta IVA del 2.1 (Batuz_LROE_Validaciones_Errores_V1_0_13) que
// dependen de los campos ajustables. Las que solo miran campos que no se ajustan ya las pasó la anotación vigente.
func reglas(datos, linea *nodo) error {
	afecto, concepto, bien := linea.texto("BienAfectoIRPFYOIVA"), linea.texto("Concepto"), linea.texto("ReferenciaBien")
	deducible, soportada := linea.texto("CuotaIVADeducible"), linea.texto("CuotaIVASoportada")
	irpf, base := linea.texto("ImporteGastoIRPF"), linea.texto("BaseImponible")
	rectificativa := datos.camino("CabeceraFactura/FacturaRectificativa") != nil
	var claves []string
	for _, clave := range datos.camino("DatosFactura/Claves").todos("IDClave") {
		claves = append(claves, clave.texto("ClaveRegimenIvaOpTrascendencia"))
	}
	tipoFactura := datos.texto("CabeceraFactura/TipoFactura")
	inversion := linea.texto("InversionSujetoPasivo") == "S"
	switch {
	case soportada != "" && centimos(base) != 0 && linea.texto("TipoImpositivo") == "":
		return fmt.Errorf("B4_2000122: con cuota soportada y base distinta de 0 el tipo impositivo es obligatorio")
	case soportada != "" && !rectificativa && centimos(base) != 0 && signo(centimos(soportada))*signo(centimos(base)) < 0:
		return fmt.Errorf("B4_2000094: la cuota %s y la base %s tienen distinto signo", soportada, base)
	case soportada != "" && !rectificativa && centimos(base) != 0 && !cuadraCuota(base, linea.texto("TipoImpositivo"), soportada):
		return fmt.Errorf("B4_2000124: la cuota %s no es la base %s por el tipo %s con un euro de margen", soportada, base, linea.texto("TipoImpositivo"))
	case afecto == "N" && concepto == "":
		return fmt.Errorf("B4_2000113: un gasto que no es bien afecto ni de inversión necesita Concepto")
	case (afecto == "I" || afecto == "R") && concepto != "":
		return fmt.Errorf("B4_2000114: un bien afecto o de inversión no lleva Concepto")
	case (afecto == "I" || afecto == "R") && bien == "":
		return fmt.Errorf("B4_2000115: un bien afecto o de inversión necesita ReferenciaBien")
	case slices.Contains(exigenBien, concepto) && bien == "":
		return fmt.Errorf("B4_2000116: el concepto %s necesita ReferenciaBien", concepto)
	case slices.Contains(prohibenBien, concepto) && bien != "":
		return fmt.Errorf("B4_2000117: el concepto %s no admite ReferenciaBien", concepto)
	case irpf != "" && concepto == "":
		return fmt.Errorf("B4_2000139: ImporteGastoIRPF sin Concepto")
	case abs(centimos(deducible)) > abs(centimos(soportada)):
		return fmt.Errorf("B4_2000125: la cuota deducible %s supera la soportada %q", deducible, soportada)
	case datos.texto("CabeceraFactura/TipoFactura") == "F2" && centimos(deducible) != 0:
		return fmt.Errorf("B4_2000127: una factura simplificada (F2) no tiene cuota deducible")
	case linea.texto("OperacionEnRecargoDeEquivalenciaORegimenSimplificado") == "E" && centimos(deducible) != 0:
		return fmt.Errorf("B4_2000130: en recargo de equivalencia la cuota deducible es 0")
	case signo(centimos(deducible))*signo(centimos(soportada)) < 0:
		return fmt.Errorf("la cuota deducible %s tiene otro signo que la soportada %s", deducible, soportada)
	case signo(centimos(irpf))*signo(centimos(base)) < 0:
		return fmt.Errorf("el gasto IRPF %s tiene otro signo que la base %s", irpf, base)
	}
	for _, clave := range claves {
		switch {
		case clave == "13" && centimos(deducible) != 0:
			return fmt.Errorf("B4_2000126: con la clave 13 la cuota deducible es 0")
		case clave == "03" && centimos(deducible) != 0:
			return fmt.Errorf("B4_2000129: con la clave 03 (REBU) la cuota deducible es 0")
		case clave == "09" && datos.texto("EmisorFacturaRecibida/IDOtro/IDType") != "02":
			return fmt.Errorf("B4_2000100: con la clave 09 el emisor se identifica con su NIF-IVA (IDType 02)")
		}
	}
	switch {
	case inversion && len(claves) > 0 && !slices.ContainsFunc(claves, func(c string) bool { return !slices.Contains(sinInversion, c) }):
		return fmt.Errorf("B4_2000118: con las claves %s no hay inversión del sujeto pasivo", strings.Join(claves, ", "))
	case inversion && (tipoFactura == "F5" || tipoFactura == "LC"):
		return fmt.Errorf("B4_2000119: una factura %s no lleva inversión del sujeto pasivo", tipoFactura)
	}
	return nil
}

// Reescribible dice si una anotación en ese estado se corrige con una modificación: la Correcto y la aceptada con
// errores, que se arregla con «una nueva petición correcta de Modificación» (Batuz_LROE_Validaciones_Errores).
func Reescribible(estado string) bool {
	return estado == "Correcto" || estado == "AceptadoConErrores"
}

func cuadraCuota(base, tipo, cuota string) bool {
	margen := int64(100)
	if abs(centimos(base)) > 100000*100 {
		margen = 1000
	}
	esperada := centimos(base) * centimos(tipo) / 10000
	return abs(esperada-centimos(cuota)) <= margen
}

func escribirNodo(b *bytes.Buffer, n *nodo) {
	b.WriteString("<" + n.nombre + ">")
	if len(n.hijos) == 0 {
		_ = xml.EscapeText(b, []byte(n.bruto))
	}
	for _, h := range n.hijos {
		escribirNodo(b, h)
	}
	b.WriteString("</" + n.nombre + ">")
}

type hoja struct{ ruta, valor string }

func hojas(n *nodo, ruta string, out *[]hoja) {
	if len(n.hijos) == 0 {
		*out = append(*out, hoja{ruta, n.bruto})
		return
	}
	cuenta := map[string]int{}
	for _, h := range n.hijos {
		cuenta[h.nombre]++
		hojas(h, fmt.Sprintf("%s/%s[%d]", ruta, h.nombre, cuenta[h.nombre]), out)
	}
}

var rutaLinea = regexp.MustCompile(`^/RentaIVA\[1\]/DetalleRentaIVA\[(\d+)\]/(\w+)\[1\]$`)

func nombreCampo(ruta string) string {
	if match := rutaLinea.FindStringSubmatch(ruta); match != nil {
		return "Línea " + match[1] + " · " + match[2]
	}
	partes := strings.Split(ruta, "/")
	return strings.TrimSuffix(partes[len(partes)-1], "[1]")
}

// diferencias compara dos facturas campo a campo, con las líneas por su posición y los campos en el orden del
// esquema; el nombre de un campo de línea es «Línea n · Campo».
func diferencias(antes, despues *nodo) []Cambio {
	var a, d []hoja
	hojas(antes, "", &a)
	hojas(despues, "", &d)
	valores := map[string]string{}
	for _, h := range d {
		valores[h.ruta] = h.valor
	}
	vistas := map[string]bool{}
	var cambios []Cambio
	for _, h := range a {
		vistas[h.ruta] = true
		valor, ok := valores[h.ruta]
		switch {
		case !ok:
			cambios = append(cambios, Cambio{Campo: nombreCampo(h.ruta), Antes: h.valor})
		case valor != h.valor:
			cambios = append(cambios, Cambio{Campo: nombreCampo(h.ruta), Antes: h.valor, Despues: valor})
		}
	}
	for _, h := range d {
		if !vistas[h.ruta] {
			cambios = append(cambios, Cambio{Campo: nombreCampo(h.ruta), Despues: h.valor})
		}
	}
	posicion := func(c Cambio) (int, int) {
		linea, campo, ok := strings.Cut(strings.TrimPrefix(c.Campo, "Línea "), " · ")
		if !ok {
			return 0, 0
		}
		n, _ := strconv.Atoi(linea)
		return n, slices.Index(ordenDetalle, campo)
	}
	slices.SortStableFunc(cambios, func(x, y Cambio) int {
		lx, cx := posicion(x)
		ly, cy := posicion(y)
		if lx != ly {
			return lx - ly
		}
		return cx - cy
	})
	return cambios
}

func permitido(c Cambio, ajuste AjusteGasto) bool {
	if c.Campo == "FechaRecepcion" && ajuste.FechaRecepcion != "" || c.Campo == "FechaOperacion" && ajuste.FechaOperacion != nil {
		return true
	}
	_, campo, deLinea := strings.Cut(strings.TrimPrefix(c.Campo, "Línea "), " · ")
	if deLinea && slices.Contains(CamposAjustables, campo) {
		return true
	}
	if deLinea && slices.Contains(CamposCompletables, campo) && c.Antes == "" {
		return true
	}
	if ajuste.Correccion && (c.Campo == "ImporteTotalFactura" || deLinea && slices.Contains(CamposCorregibles, campo)) {
		return true
	}
	negado := c.Despues == "-"+c.Antes
	if !ajuste.InvertirSigno || !negado {
		return false
	}
	return c.Campo == "ImporteTotalFactura" || (deLinea && (campo == "BaseImponible" || campo == "CuotaIVASoportada"))
}

// EscribirAltaTrasladoGasto copia una factura del libro origen al ejercicio de recepción destino sin alterar su identidad.
func EscribirAltaTrasladoGasto(o Obligado, ejercicioDestino string, g GastoRecibido, recepcionDestino string) ([]byte, error) {
	if !Reescribible(g.Estado) {
		return nil, fmt.Errorf("%s no está en vigor: %s", g.Clave, g.Estado)
	}
	if !fechaValida(recepcionDestino) || recepcionDestino[:4] != ejercicioDestino {
		return nil, fmt.Errorf("B4_2000108: la recepción %s no es del ejercicio %s", recepcionDestino, ejercicioDestino)
	}
	if g.Ejercicio() == "" || g.Ejercicio() == ejercicioDestino {
		return nil, fmt.Errorf("el traslado necesita otro ejercicio de recepción")
	}
	expedicion := diaISO(g.datos.texto("CabeceraFactura/FechaExpedicionFactura"))
	if !fechaValida(expedicion) || recepcionDestino < expedicion {
		return nil, fmt.Errorf("B4_2000109: la recepción %s es anterior a la expedición %s", recepcionDestino, expedicion)
	}
	if claveDeDatos(g.datos) != g.Clave {
		return nil, fmt.Errorf("identidad inconsistente de %s", g.Clave)
	}
	datos := copiar(g.datos)
	cabecera := datos.hijo("CabeceraFactura")
	if cabecera == nil || cabecera.hijo("FechaRecepcion") == nil {
		return nil, fmt.Errorf("%s no tiene fecha de recepción", g.Clave)
	}
	poner(cabecera, "FechaRecepcion", serviceDay(recepcionDestino))
	datos.nombre = "Gasto"
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfgcfamp:LROEPF140GastosConFacturaAltaModifPeticion xmlns:lrpfgcfamp="%s%s">`, esquemas, EsquemaAltaGastosConFactura)
	header(&b, o, Gastos, Alta, ejercicioDestino)
	b.WriteString("<Gastos>")
	escribirNodo(&b, datos)
	b.WriteString("</Gastos></lrpfgcfamp:LROEPF140GastosConFacturaAltaModifPeticion>")
	root, err := parse(b.Bytes())
	if err != nil {
		return nil, err
	}
	enviado := root.camino("Gastos").hijo("Gasto")
	if claveDeDatos(enviado) != g.Clave {
		return nil, fmt.Errorf("el traslado cambió la identidad de %s", g.Clave)
	}
	cambios := diferencias(g.datos, enviado)
	if len(cambios) != 1 || cambios[0].Campo != "FechaRecepcion" {
		return nil, fmt.Errorf("el traslado cambiaría otros campos: %+v", cambios)
	}
	return b.Bytes(), nil
}

// EscribirGastosConFactura es la petición de alta (A00) o modificación (M00) del 2.1 que reenvía cada factura tal
// como está anotada, con los ajustes del titular aplicados. Comprueba las reglas de negocio conocidas, vuelve a leer
// lo escrito y se niega si alguna factura cambia en algo que no sea un ajuste.
func EscribirGastosConFactura(o Obligado, ejercicio, operacion string, gastos []GastoRecibido, ajustes []AjusteGasto) ([]byte, []GastoEscrito, error) {
	if operacion != Alta && operacion != Modificacion {
		return nil, nil, fmt.Errorf("operación %q: el alta es %s y la modificación %s", operacion, Alta, Modificacion)
	}
	if len(gastos) == 0 || len(gastos) > 10000 {
		return nil, nil, fmt.Errorf("%d gastos: una petición lleva de 1 a 10.000", len(gastos))
	}
	porClave := map[string]AjusteGasto{}
	for _, a := range ajustes {
		if _, ok := porClave[a.Clave]; ok {
			return nil, nil, fmt.Errorf("ajuste repetido para %s", a.Clave)
		}
		porClave[a.Clave] = a
	}
	vistos := map[string]bool{}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfgcfamp:LROEPF140GastosConFacturaAltaModifPeticion xmlns:lrpfgcfamp="%s%s">`, esquemas, EsquemaAltaGastosConFactura)
	fmt.Fprintf(&b, "<Cabecera><Modelo>140</Modelo><Capitulo>%s</Capitulo><Subcapitulo>%s</Subcapitulo>", Gastos.Capitulo, Gastos.Codigo)
	fmt.Fprintf(&b, "<Operacion>%s</Operacion><Version>1.0</Version><Ejercicio>%s</Ejercicio>", operacion, escape(ejercicio))
	fmt.Fprintf(&b, "<ObligadoTributario><NIF>%s</NIF><ApellidosNombreRazonSocial>%s</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>",
		escape(o.NIF), escape(o.NombreCompleto()))
	b.WriteString("<Gastos>")
	var escritos []GastoEscrito
	for _, g := range gastos {
		switch {
		case vistos[g.Clave]:
			return nil, nil, fmt.Errorf("%s repetido", g.Clave)
		case !Reescribible(g.Estado):
			return nil, nil, fmt.Errorf("%s está %s: solo se reescribe una anotación Correcto o aceptada con errores", g.Clave, g.Estado)
		case g.Ejercicio() != ejercicio:
			return nil, nil, fmt.Errorf("%s es del ejercicio %s y la petición del %s", g.Clave, g.Ejercicio(), ejercicio)
		}
		vistos[g.Clave] = true
		datos := copiar(g.datos)
		var cambios []Cambio
		if ajuste, ajustado := porClave[g.Clave]; ajustado {
			var err error
			if datos, cambios, err = g.aplicar(ajuste); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", g.Clave, err)
			}
		}
		datos.nombre = "Gasto"
		escritos = append(escritos, GastoEscrito{Clave: g.Clave, Titulo: g.Titulo(), Cambios: cambios})
		escribirNodo(&b, datos)
	}
	for clave := range porClave {
		if !vistos[clave] {
			return nil, nil, fmt.Errorf("el ajuste de %s no está entre los gastos de la petición", clave)
		}
	}
	b.WriteString("</Gastos></lrpfgcfamp:LROEPF140GastosConFacturaAltaModifPeticion>")
	if err := releer(b.Bytes(), gastos, escritos); err != nil {
		return nil, nil, err
	}
	return b.Bytes(), escritos, nil
}

func releer(data []byte, gastos []GastoRecibido, escritos []GastoEscrito) error {
	root, err := parse(data)
	if err != nil {
		return fmt.Errorf("la petición escrita no se puede leer: %w", err)
	}
	enviados := root.camino("Gastos").todos("Gasto")
	if len(enviados) != len(gastos) {
		return fmt.Errorf("la petición escrita lleva %d gastos y no %d", len(enviados), len(gastos))
	}
	for i, g := range gastos {
		if !slices.Equal(diferencias(g.datos, enviados[i]), escritos[i].Cambios) {
			return fmt.Errorf("%s: lo escrito no es lo calculado", g.Clave)
		}
	}
	return nil
}

// LeerRespuestaGastosConFactura lee la respuesta de un alta o modificación del 2.1, con cada factura por su clave.
func LeerRespuestaGastosConFactura(data []byte) (Presentacion, []Resultado, error) {
	return leerRespuestaGastosConFactura(data, "LROEPF140GastosConFacturaAltaModifRespuesta")
}

// LeerRespuestaAnulacionGastosConFactura lee el acuse AN0 del 2.1 sin confundirlo con el de altas y modificaciones.
func LeerRespuestaAnulacionGastosConFactura(data []byte) (Presentacion, []Resultado, error) {
	return leerRespuestaGastosConFactura(data, "LROEPF140GastosConFacturaAnulacionRespuesta")
}

func leerRespuestaGastosConFactura(data []byte, raiz string) (Presentacion, []Resultado, error) {
	root, err := parse(data)
	if err != nil {
		return Presentacion{}, nil, err
	}
	if root.nombre != raiz {
		return Presentacion{}, nil, fmt.Errorf("la respuesta es %s y no es de escritura del 2.1", root.nombre)
	}
	var presentation Presentacion
	if match := timestamp.FindStringSubmatch(root.texto("DatosPresentacion/FechaPresentacion")); match != nil {
		presentation.Fecha = match[3] + "-" + match[2] + "-" + match[1] + "T" + match[4]
	}
	presentation.NIF = root.texto("DatosPresentacion/NIFPresentador")
	var results []Resultado
	for _, record := range root.hijo("Registros").todos("Registro") {
		id := record.hijo("IDGasto")
		results = append(results, Resultado{ID: claveGasto(id.texto("SerieFactura"), id.texto("NumFactura"), id.texto("FechaExpedicionFactura"),
			id.hijo("EmisorFacturaRecibida")), Estado: record.texto("SituacionRegistro/EstadoRegistro"),
			Codigo: record.texto("SituacionRegistro/CodigoErrorRegistro"), Descripcion: record.texto("SituacionRegistro/DescripcionErrorRegistroES")})
	}
	return presentation, results, nil
}

// Discrepancia es una factura de una petición que el LROE no tiene anotada tal como se envió.
type Discrepancia struct {
	Clave   string `json:"clave"`
	Detalle string `json:"detalle"`
}

// VerificarGastosConFactura compara cada factura de una petición del 2.1 con lo que una consulta posterior dice que
// está anotado: tiene que estar, Correcto y sin ninguna diferencia.
func VerificarGastosConFactura(peticion []byte, anotados []GastoRecibido) ([]Discrepancia, error) {
	root, err := parse(peticion)
	if err != nil {
		return nil, err
	}
	anulacion := root.nombre == "LROEPF140GastosConFacturaAnulacionPeticion"
	if root.nombre != "LROEPF140GastosConFacturaAltaModifPeticion" && !anulacion {
		return nil, fmt.Errorf("la petición es %s y no es de escritura del 2.1", root.nombre)
	}
	if anulacion && root.texto("Cabecera/Operacion") != Anulacion {
		return nil, fmt.Errorf("la petición no es AN0")
	}
	porClave := map[string]GastoRecibido{}
	for _, g := range anotados {
		if _, existe := porClave[g.Clave]; existe {
			return nil, fmt.Errorf("la consulta repite la factura %s", g.Clave)
		}
		porClave[g.Clave] = g
	}
	var discrepancias []Discrepancia
	for _, enviado := range root.camino("Gastos").todos("Gasto") {
		clave := claveDeDatos(enviado)
		if anulacion {
			clave = claveDeIDGasto(enviado.hijo("IDGasto"))
		}
		anotado, ok := porClave[clave]
		if !ok {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "no está en el LROE"})
			continue
		}
		var detalles []string
		if anulacion && anotado.Estado != "Anulado" {
			detalles = append(detalles, "está "+anotado.Estado+", no Anulado")
		} else if !anulacion && anotado.Estado != "Correcto" {
			detalles = append(detalles, "está "+anotado.Estado)
		}
		if !anulacion {
			for _, c := range diferencias(lineasEnOrden(enviado), lineasEnOrden(anotado.datos)) {
				detalles = append(detalles, fmt.Sprintf("%s: enviado %q, anotado %q", c.Campo, c.Antes, c.Despues))
			}
		}
		if len(detalles) > 0 {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: strings.Join(detalles, "; ")})
		}
	}
	return discrepancias, nil
}

// lineasEnOrden es una copia de la factura con sus líneas de renta e IVA ordenadas por contenido: el servicio no
// conserva siempre el orden en que se enviaron, y para comparar lo anotado con lo enviado el orden no cuenta.
func lineasEnOrden(datos *nodo) *nodo {
	c := copiar(datos)
	if renta := c.hijo("RentaIVA"); renta != nil {
		texto := func(n *nodo) string {
			var b bytes.Buffer
			escribirNodo(&b, n)
			return b.String()
		}
		slices.SortStableFunc(renta.hijos, func(x, y *nodo) int { return strings.Compare(texto(x), texto(y)) })
	}
	return c
}

// Vigentes comprueba, antes de reescribir, que cada factura sigue anotada igual que en la consulta de la que se
// copió: si alguien la cambió después, reenviar la copia desharía ese cambio.
func Vigentes(base, ahora []GastoRecibido, claves []string) []Discrepancia {
	buscadas := map[string]bool{}
	for _, clave := range claves {
		buscadas[clave] = true
	}
	var ambiguas []Discrepancia
	for _, conjunto := range [][]GastoRecibido{base, ahora} {
		vistas := map[string]bool{}
		for _, g := range conjunto {
			if buscadas[g.Clave] && vistas[g.Clave] {
				ambiguas = append(ambiguas, Discrepancia{Clave: g.Clave, Detalle: "la consulta repite esta factura"})
			}
			vistas[g.Clave] = true
		}
	}
	if len(ambiguas) > 0 {
		return ambiguas
	}
	indice := func(gastos []GastoRecibido) map[string]GastoRecibido {
		out := map[string]GastoRecibido{}
		for _, g := range gastos {
			out[g.Clave] = g
		}
		return out
	}
	antes, despues := indice(base), indice(ahora)
	var discrepancias []Discrepancia
	for _, clave := range claves {
		a, okA := antes[clave]
		d, okD := despues[clave]
		switch {
		case !okA:
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "no está en la consulta de la que se preparó"})
		case !okD:
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "ya no está en el LROE"})
		case a.Estado != d.Estado:
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "pasó de " + a.Estado + " a " + d.Estado})
		default:
			var detalles []string
			for _, c := range diferencias(lineasEnOrden(a.datos), lineasEnOrden(d.datos)) {
				detalles = append(detalles, fmt.Sprintf("%s: era %q y ahora es %q", c.Campo, c.Antes, c.Despues))
			}
			if len(detalles) > 0 {
				discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: strings.Join(detalles, "; ")})
			}
		}
	}
	return discrepancias
}
