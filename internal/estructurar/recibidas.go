package estructurar

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func (b *builder) linkRecibidas(libro *byYear[*registros.Lroe]) {
	expedientes, err := lroeapi.Expedientes(b.root)
	if err != nil {
		fail("%v", err)
	}
	porClave := map[string]*registros.Lroe{}
	for _, anotacion := range libro.all() {
		if anotacion.Tipo != "gasto" || anotacion.CamposOrigen == nil {
			continue
		}
		campo := func(nombre string) string {
			valor, _ := anotacion.CamposOrigen.Get(nombre)
			texto, _ := valor.(string)
			return texto
		}
		fecha := campo("Fecha expedición")
		if fecha == "" || campo("ID Emisor") == "" || campo("Número factura") == "" {
			continue
		}
		if subcapitulo := strings.TrimSpace(campo("Subcapítulo")); subcapitulo != "" &&
			subcapitulo != "2.1" && !strings.HasPrefix(subcapitulo, "2.1 ") {
			continue
		}
		clave := strings.Join([]string{"2.1", campo("ID Emisor"), campo("Serie factura"),
			campo("Número factura"), dayMonthYear(fecha).Format("2006-01-02")}, "|")
		porClave[clave] = anotacion
	}
	for _, expediente := range expedientes {
		if expediente.Subcapitulo != "2.1" || expediente.Operacion != "A00" || expediente.Documento == nil {
			continue
		}
		ruta := filepath.ToSlash(filepath.Clean(expediente.Documento.Ruta))
		if ruta != expediente.Documento.Ruta || !strings.HasPrefix(ruta, "originales/facturas-recibidas/") ||
			!strings.EqualFold(filepath.Ext(ruta), ".pdf") {
			fail("Ruta de factura recibida inválida en %s: %s", expediente.Carpeta(), expediente.Documento.Ruta)
		}
		pdf := b.path(filepath.FromSlash(ruta))
		if _, err := os.Stat(pdf); err != nil {
			fail("Factura recibida de %s: %v", expediente.Carpeta(), err)
		}
		fuentePDF := b.sources.add(pdf, "factura_pdf", expediente.Documento.SHA256)
		fuenteFicha := b.sources.add(b.path(filepath.FromSlash(expediente.Carpeta()), "envio.json"), "ficha_envio_lroe")
		if expediente.Estado == "retirado" {
			continue
		}
		for _, registro := range expediente.Registros {
			if anotacion := porClave[registro.Clave]; anotacion != nil {
				anotacion.DocumentosOriginales = append(anotacion.DocumentosOriginales,
					registros.Link{Fuente: fuentePDF, Emparejamiento: "identidad_factura_recibida"},
					registros.Link{Fuente: fuenteFicha, Emparejamiento: "expediente_alta_factura_recibida"})
			}
		}
	}
}
