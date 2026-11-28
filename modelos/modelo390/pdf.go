package modelo390

import (
	"fmt"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/impresioniva"
)

// GenerarDocumentoPDF produce el documento del modelo sobre la plantilla oficial indicada.
func GenerarDocumentoPDF(d Declaracion, pedido DocumentoPDF) ([]byte, error) {
	datos, contexto, err := datosDocumento(d, pedido, 1)
	if err != nil {
		return nil, err
	}
	return impresioniva.GenerarPDF([]impresioniva.Datos{datos}, []impresioniva.Contexto{contexto}, impresioniva.PedidoPDF{Tipo: string(pedido.Tipo), Plantilla: pedido.Plantilla, Borrador: pedido.Borrador, RutaFichero: pedido.Contexto.RutaFichero, TamanoFichero: pedido.Contexto.TamanoFichero, FechaFichero: pedido.Contexto.FechaFichero, FechaFirma: pedido.Contexto.FechaFirma})
}

// GenerarDocumentoColectivoPDF genera la carátula y la lista paginada del lote.
func GenerarDocumentoColectivoPDF(declaraciones []Declaracion, pedido DocumentoPDF) ([]byte, error) {
	datos := make([]impresioniva.Datos, 0, len(declaraciones))
	contextos := make([]impresioniva.Contexto, 0, len(declaraciones))
	identidades := map[string]bool{}
	for i, d := range declaraciones {
		if identidades[d.Declarante.NIF] {
			return nil, fmt.Errorf("110.GRV: declarante repetido en PDF colectivo")
		}
		identidades[d.Declarante.NIF] = true
		dato, contexto, err := datosDocumento(d, pedido, i+1)
		if err != nil {
			return nil, err
		}
		datos = append(datos, dato)
		contextos = append(contextos, contexto)
	}
	return impresioniva.GenerarPDF(datos, contextos, impresioniva.PedidoPDF{Tipo: string(pedido.Tipo), Plantilla: pedido.Plantilla, Borrador: pedido.Borrador, RutaFichero: pedido.Contexto.RutaFichero, TamanoFichero: pedido.Contexto.TamanoFichero, FechaFichero: pedido.Contexto.FechaFichero, FechaFirma: pedido.Contexto.FechaFirma})
}

// GenerarDocumentosPDF compone los tipos solicitados en el mismo orden que BILA.
func GenerarDocumentosPDF(d Declaracion, pedidos []DocumentoPDF) ([]byte, error) {
	documentos := make([][]byte, 0, len(pedidos))
	for _, pedido := range pedidos {
		documento, err := GenerarDocumentoPDF(d, pedido)
		if err != nil {
			return nil, err
		}
		documentos = append(documentos, documento)
	}
	return impresioniva.ComponerPDF(documentos)
}
