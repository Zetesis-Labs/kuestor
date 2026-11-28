package instancia

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestClaseDe(t *testing.T) {
	cases := map[string]string{
		"originales/bizkaia/a.pdf":   "original",
		"facturas-compra/x.pdf":      "original",
		"facturas-venta/x.pdf":       "original",
		"extracciones/bizkaia/a.csv": "intermedio",
		"inventarios/a.json":         "intermedio",
		"asistencia/perfil.json":     "decision",
		"datos/indice.json":          "derivado",
		"analisis/criterios/a.md":    "analisis",
	}
	for ruta, want := range cases {
		if got, ok := ClaseDe(ruta); !ok || got != want {
			t.Errorf("%s: %s %v", ruta, got, ok)
		}
	}
	for _, ruta := range []string{"cmd/kuestor/main.go", "panel/dist/index.html", "go.mod", "README.md", "originales/.DS_Store", "datos/._x.json", "tmp/a", "originales", "asistencia/"} {
		if _, ok := ClaseDe(ruta); ok {
			t.Errorf("%s no debería formar parte de la instancia", ruta)
		}
	}
}

func TestRecorrerYDiferencias(t *testing.T) {
	root := t.TempDir()
	write := func(ruta, content string) {
		path := filepath.Join(root, filepath.FromSlash(ruta))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(content), 0o644)
	}
	write("datos/indice.json", "{}")
	write("originales/smb/Carpeta/doc.pdf", "pdf")
	write("asistencia/.DS_Store", "x")
	write("panel/dist/index.html", "<html>")
	write("tmp/borrador.json", "{}")
	entries, err := Recorrer(root)
	if err != nil {
		t.Fatal(err)
	}
	var rutas []string
	for _, entry := range entries {
		rutas = append(rutas, entry.Ruta)
		if entry.SHA256 == "" || entry.Bytes == 0 || entry.Clase == "" {
			t.Errorf("%+v incompleta", entry)
		}
	}
	if want := []string{"datos/indice.json", "originales/smb/Carpeta/doc.pdf"}; !reflect.DeepEqual(rutas, want) {
		t.Fatalf("%v", rutas)
	}
	registered := map[string]string{"datos/indice.json": entries[0].SHA256, "datos/viejo.json": "abc"}
	subir, borrar := Diferencias(entries, registered)
	if len(subir) != 1 || subir[0].Ruta != "originales/smb/Carpeta/doc.pdf" {
		t.Errorf("subir: %+v", subir)
	}
	if !reflect.DeepEqual(borrar, []string{"datos/viejo.json"}) {
		t.Errorf("borrar: %v", borrar)
	}
	if ClaveObjeto("ob", "ff") != "ob/ff" || TipoDe("a/b.PDF") != "application/pdf" {
		t.Error("clave o tipo")
	}
}
