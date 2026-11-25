package modelo390

import (
	"os"
	"testing"
)

func TestPDFColectivo390RechazaDeclaranteDuplicado(t *testing.T) {
	plantilla, err := os.ReadFile("../internal/impresioniva/testdata/YBIVA25.PDF")
	if err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	_, err = GenerarDocumentoColectivoPDF([]Declaracion{d, d}, DocumentoPDF{Tipo: DocumentoNetInsColectivo, Idioma: "C", Plantilla: plantilla, Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", SelloElectronico: "BFA PRUEBA", RutaFichero: "/salida/bila.zip", TamanoFichero: "100"}})
	if err == nil {
		t.Fatal("admitió dos declaraciones del mismo NIF")
	}
}
