package objetos

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCarpetaGuardaYLeeObjetos(t *testing.T) {
	ctx := context.Background()
	a, err := AbrirCarpeta(filepath.Join(t.TempDir(), "objetos"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	if err := a.Comprobar(ctx); err != nil {
		t.Fatal(err)
	}
	if ok, err := a.Existe(ctx, "obligado/huella"); err != nil || ok {
		t.Fatalf("antes: %v, %v", ok, err)
	}
	contenido := []byte("original íntegro")
	if err := a.Guardar(ctx, "obligado/huella", bytes.NewReader(contenido), int64(len(contenido)), "application/pdf"); err != nil {
		t.Fatal(err)
	}
	r, err := a.Abrir(ctx, "obligado/huella")
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	r.Close()
	if err != nil || !bytes.Equal(got, contenido) {
		t.Fatalf("contenido %q: %v", got, err)
	}
	if ok, err := a.Existe(ctx, "obligado/huella"); err != nil || !ok {
		t.Fatalf("después: %v, %v", ok, err)
	}
	if _, err := a.Abrir(ctx, "ausente"); err == nil {
		t.Fatal("la clave ausente debe fallar")
	}
}

func TestCarpetaNoPublicaSubidaIncompleta(t *testing.T) {
	ctx := context.Background()
	a, err := AbrirCarpeta(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Guardar(ctx, "ob/huella", bytes.NewBufferString("anterior"), 8, ""); err != nil {
		t.Fatal(err)
	}
	if err := a.Guardar(ctx, "ob/huella", io.MultiReader(bytes.NewBufferString("nuevo"), lectorFalla{}), -1, ""); err == nil {
		t.Fatal("la lectura fallida debe fallar")
	}
	r, err := a.Abrir(ctx, "ob/huella")
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	r.Close()
	if err != nil || string(got) != "anterior" {
		t.Fatalf("contenido tras fallo %q: %v", got, err)
	}
	if err := a.Guardar(ctx, "ob/otro", bytes.NewBufferString("corto"), 9, ""); err == nil {
		t.Fatal("longitud incorrecta debe fallar")
	}
	if ok, err := a.Existe(ctx, "ob/otro"); err != nil || ok {
		t.Fatalf("objeto parcial: %v, %v", ok, err)
	}
}

func TestCarpetaConfinaClaves(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()
	a, err := AbrirCarpeta(filepath.Join(base, "objetos"))
	if err != nil {
		t.Fatal(err)
	}
	for _, clave := range []string{"", "/absoluta", "../fuera", "a/../fuera", "a//b", "a\\b", "C:/fuera", "a/./b"} {
		if err := a.Guardar(ctx, clave, bytes.NewBufferString("dato"), 4, ""); err == nil {
			t.Errorf("Guardar aceptó %q", clave)
		}
		if _, err := a.Abrir(ctx, clave); err == nil {
			t.Errorf("Abrir aceptó %q", clave)
		}
		if _, err := a.Existe(ctx, clave); err == nil {
			t.Errorf("Existe aceptó %q", clave)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "fuera")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("salida de carpeta: %v", err)
	}
	if err := os.Mkdir(filepath.Join(base, "fuera"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "fuera"), filepath.Join(base, "objetos", "enlace")); err != nil {
		t.Skipf("enlace simbólico no disponible: %v", err)
	}
	if err := a.Guardar(ctx, "enlace/objeto", bytes.NewBufferString("dato"), 4, ""); err == nil {
		t.Fatal("Guardar escapó por un enlace")
	}
	if _, err := a.Abrir(ctx, "enlace/objeto"); err == nil {
		t.Fatal("Abrir escapó por un enlace")
	}
	if _, err := os.Stat(filepath.Join(base, "fuera", "objeto")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("se escribió fuera: %v", err)
	}
}

type lectorFalla struct{}

func (lectorFalla) Read([]byte) (int, error) { return 0, errors.New("fallo simulado") }
