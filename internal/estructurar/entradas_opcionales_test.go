package estructurar

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestCadaEntradaOpcionalAusenteValeComoVacia(t *testing.T) {
	for _, ruta := range []string{"inventarios/facturas-lote-usuario.csv", "inventarios/descargas-verificadas.json",
		"inventarios/smb-clasificacion.json", "extracciones/bizkaia/declaraciones-resumen.csv", "asistencia/fuentes.json", "originales/bizkaia"} {
		t.Run(ruta, func(t *testing.T) {
			root := t.TempDir()
			if err := libro.Sembrar(root); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(ruta))); err != nil {
				t.Fatal(err)
			}
			products, err := Build(root)
			if err != nil {
				t.Fatalf("sin %s: %v", ruta, err)
			}
			indice := false
			for _, p := range products {
				indice = indice || p.Name == "indice.json"
				if p.Name == "fuentes.json" && strings.Contains(string(jsonorden.Marshal(p.Value)), `"ruta":"`+ruta+`"`) {
					t.Fatalf("%s ausente sigue registrada como fuente", ruta)
				}
			}
			if !indice {
				t.Fatal("sin índice")
			}
		})
	}
}

func TestUnCatalogoPresenteConUnDocumentoAusenteSigueFallando(t *testing.T) {
	root := t.TempDir()
	if err := libro.Sembrar(root); err != nil {
		t.Fatal(err)
	}
	escribir(t, root, "extracciones/bizkaia/declaraciones-resumen.csv", "archivo,ejercicio,modelo,periodo\nno-esta.pdf,2025,303,1T\n")
	_, err := Build(root)
	if err == nil || !strings.Contains(err.Error(), "Documento del catálogo ausente") {
		t.Fatalf("esperaba el fallo del catálogo, hubo %v", err)
	}
}
