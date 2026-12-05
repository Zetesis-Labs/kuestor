package interpretaciones

import (
	"strings"
	"testing"
)

func TestUnaInterpretacionNecesitaTextoYAutor(t *testing.T) {
	huella := strings.Repeat("a", 64)
	autor := Autor{Correo: "titular@example.com", Agente: "Claude"}
	if i, err := Nueva("originales/f.pdf", huella, "  Factura de la gestoría, 217,80 €  ", autor, "2026-12-05T10:00:00Z"); err != nil || i.Texto != "Factura de la gestoría, 217,80 €" || i.Version != 1 {
		t.Fatalf("interpretación correcta: %+v %v", i, err)
	}
	for nombre, caso := range map[string]struct {
		texto string
		autor Autor
	}{
		"vacía":      {"   ", autor},
		"larguísima": {strings.Repeat("x", maximoTexto+1), autor},
		"sin autor":  {"texto", Autor{Correo: "titular@example.com"}},
	} {
		if _, err := Nueva("originales/f.pdf", huella, caso.texto, caso.autor, "2026-12-05T10:00:00Z"); err == nil {
			t.Errorf("%s: se admitió", nombre)
		}
	}
	if _, err := Nueva("originales/f.pdf", "corta", "texto", autor, "2026-12-05T10:00:00Z"); err == nil {
		t.Error("se admitió un documento sin huella")
	}
}
