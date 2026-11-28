package estructurar

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWriteBorraLosDatosQueYaNoSeProducenYConservaLosInformes(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"ejercicios/2026/conciliacion.json", "ejercicios/2026/lroe.json", "importaciones/2026-10-22.json"} {
		path := filepath.Join(root, "datos", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	products := []Product{{"ejercicios/2026/lroe.json", map[string]int{"version": 1}}}
	if got := Stale(root, products); !reflect.DeepEqual(got, []string{"ejercicios/2026/lroe.json", "ejercicios/2026/conciliacion.json"}) {
		t.Errorf("desfasados %v", got)
	}
	if err := Write(root, products); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "datos/ejercicios/2026/conciliacion.json")); !os.IsNotExist(err) {
		t.Error("la conciliación ya no se produce y debía borrarse")
	}
	if _, err := os.Stat(filepath.Join(root, "datos/importaciones/2026-10-22.json")); err != nil {
		t.Error("los informes de importación no son productos")
	}
	if got := Stale(root, products); len(got) != 0 {
		t.Errorf("tras escribir no queda nada desfasado: %v", got)
	}
}
