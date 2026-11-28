package modelo303

import (
	"bytes"
	"os"
	"testing"
)

func TestPDF303GeneraCaratulaYRechazaPlantillaAjena(t *testing.T) {
	plantilla, err := os.ReadFile("../internal/impresioniva/testdata/YBIVA25B.PDF")
	if err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"36": {Centimos: 21000, Presente: true}, "40": {Centimos: 21000, Presente: true}}}
	pedido := DocumentoPDF{Tipo: DocumentoNetInsIndividual, Idioma: "C", Plantilla: plantilla, Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", SelloElectronico: "BFA PRUEBA", RutaFichero: "/salida/bila-iva.zip", TamanoFichero: "2,487"}}
	pdf, err := GenerarDocumentoPDF(d, pedido)
	if err != nil {
		t.Fatal(err)
	}
	for _, texto := range []string{"%PDF-", "PRUEBA GOMEZ ANA", "210,00", "387.MEN", "/salida/bila-iva.zip"} {
		if !bytes.Contains(pdf, []byte(texto)) {
			t.Errorf("PDF sin %q", texto)
		}
	}
	pedido.Plantilla = []byte("%PDF-falso")
	if _, err = GenerarDocumentoPDF(d, pedido); err == nil {
		t.Fatal("acepta plantilla ajena")
	}
}

func TestPDF303ExigeContextoParaIdentificarElFichero(t *testing.T) {
	plantilla, err := os.ReadFile("../internal/impresioniva/testdata/YBIVA25B.PDF")
	if err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	for _, c := range []ContextoDocumento{
		{FechaGeneracion: "26/10/2026", RutaFichero: "/salida/bila.zip", TamanoFichero: "100"},
		{FechaGeneracion: "31/02/2026", SelloElectronico: "BFA PRUEBA", RutaFichero: "/salida/bila.zip", TamanoFichero: "100"},
		{FechaGeneracion: "26/10/2026", SelloElectronico: "BFA PRUEBA"},
	} {
		if _, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoNetInsIndividual, Idioma: "C", Plantilla: plantilla, Contexto: c}); err == nil {
			t.Fatal("PDF sin contexto trazable")
		}
	}
}

func TestPDFColectivo303RechazaDeclaranteDuplicado(t *testing.T) {
	plantilla, err := os.ReadFile("../internal/impresioniva/testdata/YBIVA25B.PDF")
	if err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	_, err = GenerarDocumentoColectivoPDF([]Declaracion{d, d}, DocumentoPDF{Tipo: DocumentoNetInsColectivo, Idioma: "C", Plantilla: plantilla, Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", SelloElectronico: "BFA PRUEBA", RutaFichero: "/salida/bila.zip", TamanoFichero: "100"}})
	if err == nil {
		t.Fatal("admitió dos declaraciones del mismo NIF")
	}
}
