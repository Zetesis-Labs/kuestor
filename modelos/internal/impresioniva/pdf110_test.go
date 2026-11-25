package impresioniva

import (
	"errors"
	"strings"
	"testing"
)

func TestAlinearCentraComoElModulo110(t *testing.T) {
	if s := alinear("BILBAO", campo{Num: 15, Alineacion: "C"}); s != "    BILBAO     " {
		t.Fatalf("centrado %q", s)
	}
	if s := alinear("15", campo{Num: 2, Alineacion: "C"}); s != "15" {
		t.Fatalf("centrado sin hueco %q", s)
	}
	if s := alinear("ABRIL", campo{Num: 15, Alineacion: "D"}); s != "          ABRIL" {
		t.Fatalf("derecha %q", s)
	}
}

func TestDatosFicheroPDFSoloIdentificaElFicheroTelematico(t *testing.T) {
	d := Datos{Otros: map[string]string{"Otros.DAT_PDF": "P"}}
	sin := datosFicheroPDF(d, Contexto{Fecha: "26/10/2026"}, PedidoPDF{Tipo: "PAPEL_IMPRESO_ADM"}, 1, 1)
	if len(sin.Otros) != 1 || sin.Otros["Otros.DAT_PDF"] != "P" {
		t.Fatalf("el papel no lleva datos de fichero: %v", sin.Otros)
	}
	larga := "/" + strings.Repeat("a", 59)
	con := datosFicheroPDF(d, Contexto{Fecha: "26/10/2026"}, PedidoPDF{Tipo: "NET_INS_IND", RutaFichero: larga, TamanoFichero: "2,092"}, 1, 1)
	if con.Otros["Xmlimp.XML_FIC_NOM"] != larga || con.Otros["Xmlimp.XML_NOM_FIC_AJUSTADO"] != "..."+larga[len(larga)-52:] || con.Otros["Xmlimp.XML_FIC_TAM"] != "2,092" || con.Otros["Xmlimp.XML_FIC_FECHA"] != "26/10/2026" || con.Otros["Xmlimp.XML_NUM_DEC"] != "1" {
		t.Fatalf("datos del fichero: %v", con.Otros)
	}
	if _, ok := d.Otros["Xmlimp.XML_FIC_NOM"]; ok {
		t.Fatal("datosFicheroPDF modificó el mapa recibido")
	}
}

func TestGenerarPDFDistingueDocumentosSinPaginasDePlantillasAjenas(t *testing.T) {
	d, c, _ := datos110(t, "base-telematico")
	_, err := GenerarPDF([]Datos{d}, []Contexto{c}, PedidoPDF{Tipo: "HOJA_PDF", Plantilla: []byte("%PDF-falso"), Borrador: true})
	if !errors.Is(err, ErrDocumentoSinPaginas) {
		t.Fatalf("HOJA_PDF no tiene páginas en el 110: %v", err)
	}
	_, err = GenerarPDF([]Datos{d}, []Contexto{c}, PedidoPDF{Tipo: "PAPEL_IMPRESO_INT", Plantilla: []byte("%PDF-falso")})
	if err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("la plantilla se comprueba por huella: %v", err)
	}
}
