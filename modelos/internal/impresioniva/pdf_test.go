package impresioniva

import (
	"os"
	"strings"
	"testing"
)

func TestComponerPDFDevuelveErrorConDocumentosIlegibles(t *testing.T) {
	plantilla, err := os.ReadFile("testdata/YBIVA25.PDF")
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nombre    string
		documento []byte
		previo    bool
	}{
		{"texto plano", []byte("esto no es un PDF"), true},
		{"PDF truncado", plantilla[:len(plantilla)/2], true},
		{"solo cabecera", []byte("%PDF-1.4\n"), true},
		{"startxref solo en un comentario", []byte("%PDF-1.4\n1 0 obj\n<< >>\nendobj\n% startxref 9\n%%EOF\n"), true},
		{"startxref pegado a otro texto", []byte("%PDF-1.4\n1 0 obj\n<< >>\nendobj\nxstartxref\n9\n%%EOF\n"), true},
		{"xref fuera del fichero", []byte("%PDF-1.4\n1 0 obj\n<< >>\nendobj\nstartxref\n999999\n%%EOF\n"), false},
		{"xref corrupta", []byte("%PDF-1.4\nbasura\nstartxref\n9\n%%EOF\n"), false},
	}
	for _, caso := range casos {
		_, err := ComponerPDF([][]byte{caso.documento})
		if err == nil || !strings.Contains(err.Error(), "ilegible") {
			t.Fatalf("%s: esperaba error de documento ilegible: %v", caso.nombre, err)
		}
		if previo := strings.Contains(err.Error(), "falta la cabecera"); previo != caso.previo {
			t.Fatalf("%s: comprobación previa %v, esperaba %v: %v", caso.nombre, previo, caso.previo, err)
		}
	}
}

func TestComponerPDFConservaPlantillaOficial(t *testing.T) {
	plantilla, err := os.ReadFile("testdata/YBIVA25.PDF")
	if err != nil {
		t.Fatal(err)
	}
	salida, err := ComponerPDF([][]byte{plantilla})
	if err != nil || len(salida) == 0 {
		t.Fatalf("la plantilla oficial debe componerse: %v", err)
	}
}
