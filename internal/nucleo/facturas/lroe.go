package facturas

import (
	"slices"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

const (
	Numero           = "numero"
	NumeroCompartido = "numero_compartido"
	NumeroAproximado = "numero_aproximado"
	NumeroEnElTexto  = "numero_en_el_texto"
	minimoEnElTexto  = 6
)

var tipoLroe = map[string]string{"facturas-compra": "gasto", "facturas-venta": "ingreso", "compra": "gasto", "ingreso": "ingreso"}

type numerada struct {
	exactos []string
	suelto  string
	sueltos []string
	record  *registros.Lroe
}

// IndiceLroe guarda por número las facturas recibidas (gasto) y emitidas (ingreso) anotadas en el LROE.
type IndiceLroe struct {
	anotaciones []numerada
}

func IndexarLroe(records []*registros.Lroe) IndiceLroe {
	var indice IndiceLroe
	for _, record := range records {
		if record.Tipo != "gasto" && record.Tipo != "ingreso" {
			continue
		}
		serie, numero := importes.Strip(importes.NFC(text(record.Serie))), importes.Strip(importes.NFC(text(record.Numero)))
		var exactos []string
		for _, n := range []string{serie + numero, numero} {
			if n != "" && !slices.Contains(exactos, n) {
				exactos = append(exactos, n)
			}
		}
		var sueltos []string
		for _, n := range exactos {
			if suelto := importes.Loose(n); len(suelto) >= minimoEnElTexto && !slices.Contains(sueltos, suelto) {
				sueltos = append(sueltos, suelto)
			}
		}
		indice.anotaciones = append(indice.anotaciones, numerada{exactos, importes.Loose(serie + numero), sueltos, record})
	}
	return indice
}

// DelLote devuelve las anotaciones de la factura del lote «<carpeta>/<número> <contraparte>.pdf»: la carpeta decide si
// es recibida o emitida.
func (i IndiceLroe) DelLote(ruta string) ([]*registros.Lroe, string) {
	carpeta, nombre, _ := strings.Cut(ruta, "/")
	return i.buscar(tipoLroe[carpeta], pdfSuffix.ReplaceAllString(nombre, ""))
}

// DelNumero devuelve las anotaciones de un documento de Holded (compra o ingreso) con ese número.
func (i IndiceLroe) DelNumero(tipo, numero string) ([]*registros.Lroe, string) {
	return i.buscar(tipoLroe[tipo], numero)
}

// buscar da las anotaciones cuyo número, con su serie delante o sin ella, es el texto o lo abre seguido de un espacio.
// Si no hay ninguna, las que tienen el mismo número que la primera palabra del texto sin signos ni espacios. El
// emparejamiento dice cuál de las dos cosas fue y si la factura tiene varias anotaciones.
func (i IndiceLroe) buscar(tipo, texto string) ([]*registros.Lroe, string) {
	texto = importes.Strip(importes.NFC(texto))
	if tipo == "" || texto == "" {
		return nil, ""
	}
	var found []*registros.Lroe
	for _, a := range i.anotaciones {
		if a.record.Tipo != tipo {
			continue
		}
		for _, n := range a.exactos {
			if texto == n || strings.HasPrefix(texto, n+" ") {
				found = append(found, a.record)
				break
			}
		}
	}
	if len(found) > 0 {
		return found, emparejamiento(len(found), Numero)
	}
	primera, _, _ := strings.Cut(texto, " ")
	if suelto := importes.Loose(primera); suelto != "" {
		for _, a := range i.anotaciones {
			if a.record.Tipo == tipo && a.suelto == suelto {
				found = append(found, a.record)
			}
		}
	}
	if len(found) == 0 {
		return nil, ""
	}
	return found, emparejamiento(len(found), NumeroAproximado)
}

func emparejamiento(n int, solo string) string {
	if n > 1 {
		return NumeroCompartido
	}
	return solo
}

// EnElTexto devuelve las anotaciones del tipo que aún no tienen factura y cuyo número, con la serie delante o sin ella
// y sin signos ni espacios, aparece en el texto del PDF; solo cuentan números de seis o más caracteres.
func (i IndiceLroe) EnElTexto(tipo, texto string, conFactura func(*registros.Lroe) bool) ([]*registros.Lroe, string) {
	suelto := importes.Loose(texto)
	var found []*registros.Lroe
	for _, a := range i.anotaciones {
		if a.record.Tipo != tipoLroe[tipo] || conFactura(a.record) {
			continue
		}
		for _, n := range a.sueltos {
			if strings.Contains(suelto, n) {
				found = append(found, a.record)
				break
			}
		}
	}
	if len(found) == 0 {
		return nil, ""
	}
	return found, emparejamiento(len(found), NumeroEnElTexto)
}
