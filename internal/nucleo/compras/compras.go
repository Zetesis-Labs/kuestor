// Package compras propone el alta en el 2.1 del LROE de una factura recibida que el titular teclea en Kuestor. La
// identificación, las fechas, el tipo de factura y los importes salen de lo tecleado; la calificación fiscal de cada
// línea sale de la última anotación del mismo proveedor en el LROE y, si no la hay, la elige el titular.
package compras

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// Proveedor es quien emitió la factura: su nombre, su NIF o, si es extranjero, su NIF-IVA u otro documento, y su país.
type Proveedor struct {
	Nombre string
	NIF    string
	Pais   string
}

// Recibida es una factura recibida tal como la teclea el titular. Fecha es la de expedición; Recepcion, el día en que
// se recibió (si falta, la de la factura) y Operacion, la de la operación si es otra. TipoFactura es F1 si la factura
// lleva el NIF del titular y F2 si es un tique sin él. Un abono lleva en Rectifica la factura que rectifica. El total
// va en céntimos y hay una línea por cada base.
type Recibida struct {
	Proveedor   Proveedor
	Serie       string
	Numero      string
	Fecha       string
	Recepcion   string
	Operacion   string
	TipoFactura string
	Descripcion string
	Total       int64
	Lineas      []Linea
	Rectifica   *Rectificada
}

// Rectificada es la factura que rectifica un abono.
type Rectificada struct {
	Serie  string
	Numero string
	Fecha  string
}

// Linea es una base de la factura en céntimos con su tipo de IVA en centésimas (2100 es el 21 %) y, si se teclea, la
// cuota que trae la factura. Es una línea de renta e IVA: un bien y un consumible de la misma factura van en líneas
// distintas aunque tengan el mismo tipo.
type Linea struct {
	Base        int64
	Tipo        int64
	Cuota       *int64
	NoDeducible bool
}

// De dónde sale la calificación de una propuesta.
const (
	DelProveedor = "proveedor"
	Ninguno      = "ninguno"
)

// Propuesta es el alta que se propone para una compra, de dónde sale su calificación y lo que el titular tiene que
// revisar antes de guardarla.
type Propuesta struct {
	Factura lroe.FacturaRecibida
	Origen  string
	Avisos  []string
}

const redondeo = 2

var (
	nifEspanol = regexp.MustCompile(`^(?:ES)?([0-9A-Z]\d{7}[0-9A-Z])$`)
	paisesUE   = []string{"AT", "BE", "BG", "CY", "CZ", "DE", "DK", "EE", "EL", "ES", "FI", "FR", "HR", "HU", "IE", "IT", "LT", "LU",
		"LV", "MT", "NL", "PL", "PT", "RO", "SE", "SI", "SK", "XI"}
	paisDelPrefijo = map[string]string{"EL": "GR", "XI": "GB"}
	calificacion   = []string{"Epigrafe", "BienAfectoIRPFYOIVA", "Concepto", "InversionSujetoPasivo",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado"}
)

// deDecimal lee un decimal con punto como un entero con los decimales indicados, redondeando el resto.
func deDecimal(texto string, decimales int) (int64, error) {
	if texto == "" {
		return 0, nil
	}
	negativo := strings.HasPrefix(texto, "-")
	entero, fraccion, _ := strings.Cut(strings.TrimPrefix(texto, "-"), ".")
	fraccion += strings.Repeat("0", decimales+1)
	n, err := strconv.ParseInt(entero+fraccion[:decimales], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("importe %q: %w", texto, err)
	}
	if fraccion[decimales] >= '5' {
		n++
	}
	if negativo {
		n = -n
	}
	return n, nil
}

func texto(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", signo, c/100, c%100)
}

// porcentaje es c multiplicado por p/q, redondeado al céntimo.
func porcentaje(c, p, q int64) int64 {
	if q == 0 {
		return 0
	}
	n := c * p
	if (n >= 0) == (q > 0) {
		return (n + q/2) / q
	}
	return (n - q/2) / q
}

type grupo struct {
	tipo                      int64
	deducible                 bool
	base, cuota, cuotaFactura int64
}

// lineas da cada línea con su cuota: la tecleada o, si no, la calculada sobre la base.
func lineas(f Recibida) ([]*grupo, error) {
	if len(f.Lineas) == 0 {
		return nil, fmt.Errorf("la factura no tiene líneas")
	}
	var grupos []*grupo
	for i, l := range f.Lineas {
		if l.Tipo < 0 {
			return nil, fmt.Errorf("línea %d con tipo de IVA negativo", i+1)
		}
		g := &grupo{tipo: l.Tipo, deducible: !l.NoDeducible, base: l.Base, cuota: porcentaje(l.Base, l.Tipo, 10000)}
		if l.Cuota != nil {
			g.cuota = *l.Cuota
		}
		g.cuotaFactura = g.cuota
		grupos = append(grupos, g)
	}
	return grupos, nil
}

func normalizarNIF(nif string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "", ".", "").Replace(nif))
}

// identificar pone el emisor con lo tecleado y, si no hay NIF, con el de la anotación anterior; devuelve la
// identificación con la que comparar esa anotación.
func identificar(f *lroe.FacturaRecibida, proveedor Proveedor, anterior *lroe.GastoRecibido) []string {
	nif := normalizarNIF(proveedor.NIF)
	pais := strings.ToUpper(proveedor.Pais)
	f.EmisorNombre = proveedor.Nombre
	switch m := nifEspanol.FindStringSubmatch(nif); {
	case nif != "" && m != nil && (pais == "" || pais == "ES"):
		f.EmisorNIF = m[1]
	case nif != "" && len(nif) > 2 && slices.Contains(paisesUE, nif[:2]):
		f.EmisorPais, f.EmisorTipoID, f.EmisorID = nif[:2], "02", nif
		if iso, ok := paisDelPrefijo[nif[:2]]; ok {
			f.EmisorPais = iso
		}
	case nif != "":
		f.EmisorPais, f.EmisorTipoID, f.EmisorID = pais, "06", nif
	case anterior != nil:
		a := anterior.Factura()
		if a.Pais == "" {
			f.EmisorNIF = a.ID
		} else {
			f.EmisorPais, f.EmisorTipoID, f.EmisorID = a.Pais, a.TipoID, a.ID
		}
		f.EmisorNombre = a.Emisor
	default:
		return []string{"el proveedor no tiene NIF ni anotaciones en el LROE: pon su NIF o su documento extranjero"}
	}
	return nil
}

// mismoProveedor dice si la anotación anterior es del proveedor de la factura: mismo NIF o mismo documento.
func mismoProveedor(f lroe.FacturaRecibida, anterior *lroe.GastoRecibido) bool {
	a := anterior.Factura()
	if f.EmisorNIF != "" {
		return a.Pais == "" && a.ID == f.EmisorNIF
	}
	return a.ID == f.EmisorID
}

// detalleAnterior es la línea de la anotación previa en la misma posición si tiene el mismo tipo de IVA; si no, la
// primera con ese tipo y, si no la hay, la primera.
func detalleAnterior(anterior *lroe.GastoRecibido, indice int, tipo int64) map[string]string {
	detalles := anterior.Detalles()
	if indice < len(detalles) {
		if t, err := deDecimal(detalles[indice]["TipoImpositivo"], 2); err == nil && t == tipo {
			return detalles[indice]
		}
	}
	for _, d := range detalles {
		if t, err := deDecimal(d["TipoImpositivo"], 2); err == nil && t == tipo {
			return d
		}
	}
	return detalles[0]
}

func proporcion(d map[string]string, parte, todo string, importe int64) (int64, bool) {
	if d[parte] == "" {
		return 0, false
	}
	p, err1 := deDecimal(d[parte], 2)
	q, err2 := deDecimal(d[todo], 2)
	if err1 != nil || err2 != nil || q == 0 {
		return importe, true
	}
	return porcentaje(importe, p, q), true
}

// Proponer forma el alta de una factura recibida: emisor, serie, número, fechas y tipo de factura como los teclea el
// titular, una línea por base con su cuota y la calificación de la última anotación del mismo proveedor. El total
// solo puede descuadrar por redondeo, en céntimos, y ese descuadre va a la cuota soportada de una línea con IVA, nunca
// a la deducible (NF-IVA art. 97.Tres). Los avisos dicen lo que falta o conviene revisar; la propuesta solo se puede
// enviar cuando lroe.FacturaRecibida.Validar no le pone pegas.
func Proponer(recibida Recibida, anterior *lroe.GastoRecibido, epigrafe string) (Propuesta, error) {
	grupos, err := lineas(recibida)
	if err != nil {
		return Propuesta{}, fmt.Errorf("%s: %w", recibida.Numero, err)
	}
	p := Propuesta{Origen: Ninguno}
	f := &p.Factura
	p.Avisos = append(p.Avisos, identificar(f, recibida.Proveedor, anterior)...)
	if anterior != nil && !mismoProveedor(*f, anterior) {
		p.Avisos = append(p.Avisos, fmt.Sprintf("la anotación %s es de otro proveedor (%s): no se copia su calificación",
			anterior.Factura().Numero, anterior.Factura().ID))
		anterior = nil
	}
	f.Serie, f.Numero, f.FechaExpedicion, f.ImporteTotal = recibida.Serie, recibida.Numero, recibida.Fecha, texto(recibida.Total)
	f.FechaRecepcion = recibida.Recepcion
	if f.FechaRecepcion == "" {
		f.FechaRecepcion = recibida.Fecha
		p.Avisos = append(p.Avisos, "fecha de recepción: la de la factura; cámbiala si la recibiste otro día (decide el trimestre del IVA)")
	}
	if recibida.Operacion != "" && recibida.Operacion != recibida.Fecha {
		f.FechaOperacion = recibida.Operacion
	}
	f.TipoFactura, f.Clave = recibida.TipoFactura, "01"
	if f.TipoFactura == "" {
		f.TipoFactura = "F1"
		p.Avisos = append(p.Avisos, "tipo de factura F1: comprueba que lleva tu NIF del destinatario; si es un tique sin él, es F2 y no deduce IVA")
	}
	f.Descripcion = descripcion(recibida)
	if recibida.Rectifica != nil {
		f.Rectificativa = &lroe.Rectificativa{Codigo: "R1", Tipo: "I", Rectificadas: []lroe.FacturaRectificada{{
			Serie: recibida.Rectifica.Serie, Numero: recibida.Rectifica.Numero, Fecha: recibida.Rectifica.Fecha}}}
		p.Avisos = append(p.Avisos, "abono por diferencias con código R1 (error fundado en derecho): cámbialo si es otro (R2 a R5)")
	} else if recibida.Total < 0 {
		p.Avisos = append(p.Avisos, "importe negativo: es un abono; indica la factura que rectifica")
	}
	if anterior != nil {
		a := anterior.Factura()
		f.Clave, p.Origen = a.Clave, DelProveedor
		p.Avisos = append(p.Avisos, fmt.Sprintf("calificación copiada de la factura %s del %s de este proveedor: revisa que sea la "+
			"misma clase de compra (un bien que vaya a durar más de un año es un bien afecto y va al 3.1)", a.Numero, a.Expedicion))
	} else {
		p.Avisos = append(p.Avisos, "proveedor nuevo: elige el concepto de cada línea y revisa la clave de régimen")
	}
	if f.EmisorTipoID == "02" && !slices.ContainsFunc(grupos, func(g *grupo) bool { return g.tipo != 0 }) {
		p.Avisos = append(p.Avisos, "proveedor de la UE sin IVA: es una adquisición intracomunitaria, con clave 09, y la cuota "+
			"soportada y la deducible las calculas tú (preguntas frecuentes de Batuz, n.º 219)")
	}

	suma := int64(0)
	for _, g := range grupos {
		suma += g.base + g.cuota
	}
	diferencia := recibida.Total - suma
	ultima := -1
	for i, g := range grupos {
		if g.tipo != 0 {
			ultima = i
		}
	}
	switch {
	case diferencia == 0:
	case abs(diferencia) <= redondeo && ultima >= 0:
		grupos[ultima].cuota += diferencia
		p.Avisos = append(p.Avisos, fmt.Sprintf("el total no cuadra por %s € con las cuotas calculadas: se ajusta la cuota soportada "+
			"de la línea %d, no la deducible; si la factura trae otra cuota, tecléala", texto(abs(diferencia)), ultima+1))
	default:
		p.Avisos = append(p.Avisos, fmt.Sprintf("el total (%s) no cuadra con sus líneas (%s): teclea la cuota de cada línea como "+
			"viene en la factura", texto(recibida.Total), texto(suma)))
	}

	for i, g := range grupos {
		l := map[string]string{"Epigrafe": epigrafe, "InversionSujetoPasivo": "N", "OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N",
			"BaseImponible": texto(g.base), "TipoImpositivo": texto(g.tipo), "CuotaIVASoportada": texto(g.cuota)}
		deducible := min(g.cuotaFactura, g.cuota)
		if g.cuota < 0 {
			deducible = max(g.cuotaFactura, g.cuota)
		}
		if !g.deducible || f.TipoFactura == "F2" {
			deducible = 0
		}
		var irpf int64
		conIRPF := false
		if anterior != nil {
			d := detalleAnterior(anterior, i, g.tipo)
			for _, campo := range calificacion {
				if d[campo] != "" {
					l[campo] = d[campo]
				}
			}
			if deducible != 0 {
				if proporcional, ok := proporcion(d, "CuotaIVADeducible", "CuotaIVASoportada", deducible); ok {
					deducible = proporcional
				} else {
					deducible = 0
				}
			}
			irpf, conIRPF = proporcion(d, "ImporteGastoIRPF", "BaseImponible", g.base)
		}
		if l["BienAfectoIRPFYOIVA"] == "R" || l["BienAfectoIRPFYOIVA"] == "I" {
			delete(l, "Concepto")
			conIRPF = false
		}
		l["CuotaIVADeducible"] = texto(deducible)
		if conIRPF && l["Concepto"] != "" {
			l["ImporteGastoIRPF"] = texto(irpf)
		}
		if aviso := lroe.AvisoBienDeInversion(l["BienAfectoIRPFYOIVA"], l["BaseImponible"]); aviso != "" {
			p.Avisos = append(p.Avisos, fmt.Sprintf("línea %d: %s", i+1, aviso))
		}
		f.Lineas = append(f.Lineas, l)
	}
	for _, l := range f.Lineas {
		if l["BienAfectoIRPFYOIVA"] == "R" || l["BienAfectoIRPFYOIVA"] == "I" {
			p.Avisos = append(p.Avisos, "bien afecto: pon la referencia del bien y dalo de alta en el 3.1")
			break
		}
	}
	return p, nil
}

func descripcion(recibida Recibida) string {
	texto := strings.TrimSpace(recibida.Descripcion)
	if texto == "" {
		texto = "Compra " + recibida.Numero
	}
	if utf8.RuneCountInString(texto) > 250 {
		texto = string([]rune(texto)[:249]) + "…"
	}
	return texto
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
