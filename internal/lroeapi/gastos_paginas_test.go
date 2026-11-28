package lroeapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestRevisarBienesRechazaNombreDePaginaInvalidoSinPanico(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, lroe.Carpeta, "2026-10-25T010000")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2024-3.1-pcopia.xml"), []byte("consulta"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := RevisarBienes(root, "2024"); err == nil || !strings.Contains(err.Error(), "nombre de página") {
		t.Fatalf("nombre inválido: %v", err)
	}
}
