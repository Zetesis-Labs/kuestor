package modelo110

import (
	"errors"
	"fmt"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/impresioniva"
)

// GenerarDocumentoPDF produce un documento del módulo sobre la plantilla oficial. Los
// códigos de barras de los ejemplares en papel no se dibujan: el módulo los genera como
// imágenes JPEG Code 128 y aquí quedan en blanco.
func GenerarDocumentoPDF(d Declaracion, pedido DocumentoPDF) ([]byte, error) {
	datos, contexto, err := datosDocumento(d, pedido)
	if err != nil {
		return nil, err
	}
	p := pedido.presentacion()
	impreso := impresioniva.PedidoPDF{Tipo: string(pedido.Tipo), Plantilla: pedido.Plantilla, Borrador: p.Borrador}
	if p.Telematica {
		if pedido.RutaFichero == "" || pedido.TamanoFichero <= 0 {
			return nil, fmt.Errorf("la hoja informativa necesita la ruta y el tamaño del fichero telemático")
		}
		impreso.RutaFichero = pedido.RutaFichero
		impreso.TamanoFichero = TamanoConMiles(pedido.TamanoFichero)
		impreso.FechaFichero = pedido.Contexto.FechaGeneracion
	}
	return impresioniva.GenerarPDF([]impresioniva.Datos{datos}, []impresioniva.Contexto{contexto}, impreso)
}

// GenerarDocumentosPDF compone los documentos pedidos en el orden dado, como hace el módulo
// con la lista de TiposDocumentoPDF; los documentos sin páginas (HOJA_PDF) se omiten.
func GenerarDocumentosPDF(d Declaracion, pedidos []DocumentoPDF) ([]byte, error) {
	documentos := make([][]byte, 0, len(pedidos))
	for _, pedido := range pedidos {
		documento, err := GenerarDocumentoPDF(d, pedido)
		if errors.Is(err, impresioniva.ErrDocumentoSinPaginas) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pedido.Tipo, err)
		}
		documentos = append(documentos, documento)
	}
	if len(documentos) == 0 {
		return nil, fmt.Errorf("ningún documento con páginas")
	}
	return impresioniva.ComponerPDF(documentos)
}
