package arbol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInicializarEscribeLoQueFaltaYRespetaLoQueHay(t *testing.T) {
	raiz := t.TempDir()
	propio := filepath.Join(raiz, "asistencia", "tratamientos.json")
	os.MkdirAll(filepath.Dir(propio), 0o700)
	os.WriteFile(propio, []byte(`{"version":2,"tratamientos":[{"objeto":"aviso"}]}`), 0o600)

	escritos, err := Inicializar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(escritos) != len(Minimo())-1 {
		t.Fatalf("escritos %v", escritos)
	}
	data, _ := os.ReadFile(propio)
	if string(data) != `{"version":2,"tratamientos":[{"objeto":"aviso"}]}` {
		t.Fatalf("tratamientos sustituidos: %s", data)
	}
	otros, err := Inicializar(raiz)
	if err != nil || len(otros) != 0 {
		t.Fatalf("segunda vez: %v %v", otros, err)
	}
}
