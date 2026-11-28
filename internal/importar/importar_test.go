package importar

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/arbol"
)

func TestRegenerarSinImportacionesEscribeUnDatosVacioUnaSolaVez(t *testing.T) {
	root := t.TempDir()
	if _, err := arbol.Inicializar(root); err != nil {
		t.Fatal(err)
	}
	cambiados, err := Regenerar(root)
	if err != nil {
		t.Fatal(err)
	}
	indice := filepath.Join(root, "datos", "indice.json")
	antes, err := os.ReadFile(indice)
	if err != nil || cambiados == 0 {
		t.Fatalf("la primera regeneración no escribió datos/: %d %v", cambiados, err)
	}
	cambiados, err = Regenerar(root)
	if err != nil || cambiados != 0 {
		t.Fatalf("la segunda regeneración tocó datos/: %d %v", cambiados, err)
	}
	despues, _ := os.ReadFile(indice)
	if string(antes) != string(despues) {
		t.Fatal("el índice cambió sin importaciones nuevas")
	}
}
