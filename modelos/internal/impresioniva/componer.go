package impresioniva

import (
	"bytes"
	"fmt"
	"io"

	"github.com/phpdave11/gofpdf"
	"github.com/phpdave11/gofpdf/contrib/gofpdi"
)

// ComponerPDF conserva las páginas y el orden de los documentos generados por el módulo.
func ComponerPDF(documentos [][]byte) ([]byte, error) {
	if len(documentos) == 0 {
		return nil, fmt.Errorf("PDF IVA: no hay documentos que componer")
	}
	pdf := gofpdf.NewCustom(&gofpdf.InitType{OrientationStr: "P", UnitStr: "pt", Size: gofpdf.SizeType{Wd: 595.27563, Ht: 841.88977}})
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetCompression(false)
	importador := gofpdi.NewImporter()
	for _, documento := range documentos {
		if err := comprobarEstructuraPDF(documento); err != nil {
			return nil, err
		}
		lector := io.ReadSeeker(bytes.NewReader(documento))
		primera, err := importarPagina(importador, pdf, &lector, 1)
		if err != nil {
			return nil, err
		}
		cantidad, err := contarPaginas(importador)
		if err != nil {
			return nil, err
		}
		for i := 1; i <= cantidad; i++ {
			pagina := primera
			if i > 1 {
				if pagina, err = importarPagina(importador, pdf, &lector, i); err != nil {
					return nil, err
				}
			}
			pdf.AddPage()
			importador.UseImportedTemplate(pdf, pagina, 0, 0, 595.27563, 841.88977)
		}
	}
	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// comprobarEstructuraPDF exige lo mínimo que gofpdi necesita para no quedarse en bucle: cabecera y una línea
// «startxref» en la cola del fichero, fuera de comentarios. No sustituye al parser: otras entradas hostiles pueden
// seguir sin acotarse, por eso solo se importan plantillas fijadas por huella y PDF generados en el proceso.
func comprobarEstructuraPDF(documento []byte) error {
	cola := documento
	if len(cola) > 1500 {
		cola = cola[len(cola)-1500:]
	}
	if !bytes.HasPrefix(documento, []byte("%PDF-")) || !tieneLineaStartxref(cola) {
		return fmt.Errorf("PDF IVA: documento PDF ilegible: falta la cabecera o la tabla de referencias")
	}
	return nil
}

func tieneLineaStartxref(cola []byte) bool {
	for _, linea := range bytes.FieldsFunc(cola, func(r rune) bool { return r == '\n' || r == '\r' }) {
		if string(bytes.TrimSpace(linea)) == "startxref" {
			return true
		}
	}
	return false
}

func importarPagina(importador *gofpdi.Importer, pdf *gofpdf.Fpdf, lector *io.ReadSeeker, pagina int) (plantilla int, err error) {
	defer recuperarGofpdi(&err)
	return importador.ImportPageFromStream(pdf, lector, pagina, "/MediaBox"), nil
}

func contarPaginas(importador *gofpdi.Importer) (cantidad int, err error) {
	defer recuperarGofpdi(&err)
	return len(importador.GetPageSizes()), nil
}

func recuperarGofpdi(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("PDF IVA: documento PDF ilegible: %v", r)
	}
}
