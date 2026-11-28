package instancia

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

type almacenEnMemoria map[string][]byte

func (a almacenEnMemoria) Guardar(_ context.Context, clave string, r io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(r)
	a[clave] = data
	return err
}

func (a almacenEnMemoria) Abrir(_ context.Context, clave string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(a[clave])), nil
}

func (a almacenEnMemoria) Existe(_ context.Context, clave string) (bool, error) {
	_, ok := a[clave]
	return ok, nil
}

func (a almacenEnMemoria) Comprobar(context.Context) error { return nil }

// TestUnOriginalRegistradoNiCambiaNiSeDaDeBaja necesita KUESTOR_TEST_BD_URL: la guarda está en la base.
func TestUnOriginalRegistradoNiCambiaNiSeDaDeBaja(t *testing.T) {
	url := os.Getenv("KUESTOR_TEST_BD_URL")
	if url == "" {
		t.Skip("KUESTOR_TEST_BD_URL no definida")
	}
	ctx := context.Background()
	base, err := bd.Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	o, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "T" + uuid.NewString()[:8], Nombre: "Prueba"})
	if err != nil {
		t.Fatal(err)
	}
	s := &Servicio{BD: base, Objetos: almacenEnMemoria{}}
	raiz := t.TempDir()
	const original = "originales/lroe/envios/x/envio.json"
	escribir := func(ruta, contenido string) {
		path := filepath.Join(raiz, filepath.FromSlash(ruta))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(contenido), 0o644)
	}
	registrado := func() string {
		row, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: o.ID, Ruta: original})
		if err != nil {
			t.Fatal(err)
		}
		data, _ := s.Objetos.(almacenEnMemoria)[row.ClaveObjeto]
		return string(data)
	}

	escribir(original, "uno")
	escribir("datos/indice.json", "uno")
	primero, err := s.Sincronizar(ctx, o.ID, raiz)
	if err != nil {
		t.Fatal(err)
	}
	escribir("datos/indice.json", "dos")
	if _, err := s.SincronizarConocidos(ctx, o.ID, raiz, primero.Conocidos); err != nil {
		t.Errorf("un derivado cambia: %v", err)
	}
	escribir(original, "dos")
	if _, err := s.SincronizarConocidos(ctx, o.ID, raiz, primero.Conocidos); !errors.Is(err, ErrOriginal) {
		t.Errorf("original sustituido al sincronizar: %v", err)
	}
	if got := registrado(); got != "uno" {
		t.Errorf("registrado %q", got)
	}

	local := filepath.Join(t.TempDir(), "subida")
	os.WriteFile(local, []byte("uno"), 0o644)
	if _, err := s.Subir(ctx, o.ID, local, original); err != nil {
		t.Errorf("subir lo mismo: %v", err)
	}
	os.WriteFile(local, []byte("tres"), 0o644)
	if _, err := s.Subir(ctx, o.ID, local, original); !errors.Is(err, ErrOriginal) {
		t.Errorf("original sustituido al subir: %v", err)
	}

	os.Remove(filepath.Join(raiz, filepath.FromSlash(original)))
	if _, err := s.SincronizarConocidos(ctx, o.ID, raiz, primero.Conocidos); !errors.Is(err, ErrOriginal) {
		t.Errorf("original dado de baja: %v", err)
	}
	if got := registrado(); got != "uno" {
		t.Errorf("registrado tras la baja %q", got)
	}

	escribir(original, "cuatro")
	futuro := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(raiz, filepath.FromSlash(original)), futuro, futuro)
	if _, err := s.SincronizarPrevio(ctx, o.ID, raiz); err != nil {
		t.Fatalf("un árbol previo con un original distinto no bloquea: %v", err)
	}
	resumen, err := s.Materializar(ctx, o.ID, raiz)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(original))); resumen.EnCuarentena != 1 || string(data) != "uno" {
		t.Errorf("la copia distinta va a la cuarentena y vuelve el original: %+v %q", resumen, data)
	}
}
