package extraccion

import (
	"context"
	"strings"
	"testing"
)

func TestPalabrasBBoxConservanPaginaYColumna(t *testing.T) {
	bbox := `<page width="600" height="800">
<word xMin="35" yMin="130" xMax="75" yMax="140">Ejercicio</word>
<word xMin="146" yMin="130" xMax="180" yMax="140">Período</word>
<word xMin="41" yMin="149" xMax="65" yMax="159">2025</word>
<word xMin="153" yMin="149" xMax="190" yMax="159">TRIM3</word>
<word xMin="10" yMin="180" xMax="20" yMax="190">A&amp;B</word>
</page>`
	palabras, err := parseWords([]byte(bbox))
	if err != nil || len(palabras) != 5 || palabras[2].Pagina != 1 || palabras[2].X != 41 || palabras[2].Y != 154 || palabras[4].Texto != "A&B" {
		t.Fatalf("bbox alterado: %+v, %v", palabras, err)
	}
}

func TestExtraerDocumentoCanceladoNoDevuelveEvidencia(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	texto, palabras, valores, err := ExtraerDocumento(ctx, "/ruta/inexistente.pdf")
	if err == nil || texto != "" || len(palabras) != 0 || len(valores) != 0 {
		t.Fatalf("cancelación no respetada: %q, %+v, %+v, %v", texto, palabras, valores, err)
	}
}

func TestSalidaPDFExcesivaSeRechaza(t *testing.T) {
	var salida salidaLimitada
	salida.maximo = 4
	if _, err := salida.Write([]byte("1234")); err != nil {
		t.Fatal(err)
	}
	if _, err := salida.Write([]byte("5")); err == nil || !strings.Contains(err.Error(), "límite") {
		t.Fatalf("salida ilimitada: %v", err)
	}
}
