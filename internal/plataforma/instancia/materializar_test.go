package instancia

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

type almacenLento struct {
	almacenEnMemoria
	mu              sync.Mutex
	enCurso, maximo int
	abiertos        atomic.Int64
	espera          time.Duration
}

func (a *almacenLento) Abrir(ctx context.Context, clave string) (io.ReadCloser, error) {
	a.mu.Lock()
	a.enCurso++
	if a.enCurso > a.maximo {
		a.maximo = a.enCurso
	}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.enCurso--
		a.mu.Unlock()
	}()
	a.abiertos.Add(1)
	select {
	case <-time.After(a.espera):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return a.almacenEnMemoria.Abrir(ctx, clave)
}

// TestMaterializarBajaVariosObjetosALaVez necesita KUESTOR_TEST_BD_URL. Con el almacén lejos (R2 por von-braun)
// cada objeto tarda; bajarlos de uno en uno hacía que el primer acceso de un obligado no terminara.
func TestMaterializarBajaVariosObjetosALaVez(t *testing.T) {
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
	memoria := almacenEnMemoria{}
	origen := t.TempDir()
	const n = 60
	for i := range n {
		path := filepath.Join(origen, "originales", "lote", fmt.Sprintf("f%02d.pdf", i))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(fmt.Sprintf("%%PDF-1.4 factura %d", i)), 0o644)
	}
	if _, err := (&Servicio{BD: base, Objetos: memoria}).Sincronizar(ctx, o.ID, origen); err != nil {
		t.Fatal(err)
	}
	lento := &almacenLento{almacenEnMemoria: memoria, espera: 20 * time.Millisecond}
	destino := t.TempDir()
	resumen, err := (&Servicio{BD: base, Objetos: lento}).Materializar(ctx, o.ID, destino)
	if err != nil {
		t.Fatal(err)
	}
	if resumen.Bajados != n || lento.abiertos.Load() != n {
		t.Fatalf("bajados %d, abiertos %d", resumen.Bajados, lento.abiertos.Load())
	}
	if lento.maximo < 4 {
		t.Fatalf("baja de %d en %d: el primer acceso a un almacén lejano no termina", lento.maximo, lento.maximo)
	}
	for i := range n {
		data, err := os.ReadFile(filepath.Join(destino, "originales", "lote", fmt.Sprintf("f%02d.pdf", i)))
		if err != nil || string(data) != fmt.Sprintf("%%PDF-1.4 factura %d", i) {
			t.Fatalf("f%02d: %q %v", i, data, err)
		}
	}
	entradas, _ := Recorrer(destino)
	if len(entradas) != n {
		t.Fatalf("en el árbol hay %d ficheros", len(entradas))
	}
}
