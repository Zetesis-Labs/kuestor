// Package facturas enlaza cada factura PDF con su anotación del LROE por el número que abre el nombre del archivo,
// «<número> <contraparte>.pdf», por el número del documento en Holded o por el número escrito en su texto.
package facturas

import "regexp"

var pdfSuffix = regexp.MustCompile(`(?i)\.pdf$`)

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
