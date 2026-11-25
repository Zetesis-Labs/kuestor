package instancia

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/arbol"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

// TestUnObligadoNaceConSuArbolMinimoYNoPisaLoQueYaTenga necesita KUESTOR_TEST_BD_URL.
func TestUnObligadoNaceConSuArbolMinimoYNoPisaLoQueYaTenga(t *testing.T) {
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
	almacen := almacenEnMemoria{}
	s := &Servicio{BD: base, Objetos: almacen}
	nif := strings.ToUpper("T" + uuid.NewString()[:8])

	nuevo, err := s.CrearObligado(ctx, Alta{NIF: " " + nif + " ", Nombre: "Nueva"})
	if err != nil {
		t.Fatal(err)
	}
	if nuevo.Nif != nif || nuevo.Territorio != "bizkaia" {
		t.Fatalf("%+v", nuevo)
	}
	registrados, err := s.registrados(ctx, nuevo.ID)
	if err != nil {
		t.Fatal(err)
	}
	for ruta := range arbol.Minimo() {
		if _, ok := registrados[ruta]; !ok {
			t.Errorf("falta %s", ruta)
		}
	}
	if len(registrados) != len(arbol.Minimo()) {
		t.Errorf("registrados %d", len(registrados))
	}
	if _, err := s.CrearObligado(ctx, Alta{NIF: nif, Nombre: "Repetida"}); !errors.Is(err, ErrObligadoExiste) {
		t.Fatalf("repetir el alta: %v", err)
	}
	if _, err := s.CrearObligado(ctx, Alta{NIF: "X1", Nombre: ""}); err == nil {
		t.Fatal("alta sin nombre aceptada")
	}

	otro, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "T" + uuid.NewString()[:8], Nombre: "Con archivo"})
	if err != nil {
		t.Fatal(err)
	}
	raiz := t.TempDir()
	propio := `{"version":2,"tratamientos":[{"objeto":"aviso","clave":"k","estado":"aceptada","nota":"","huella":"h","actualizado_el":"2026-10-25","historial":[]}]}`
	path := filepath.Join(raiz, "asistencia", "tratamientos.json")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte(propio), 0o644)
	os.WriteFile(filepath.Join(raiz, "asistencia", "recurrentes.json"), []byte(`{"version":1,"reglas":[{"id":"r1","descripcion":"Cuota","subcapitulo":"2.2","epigrafe":"1","concepto":"c","importe":"10.00","periodicidad":"mensual","dia":"01","primer_mes":"2026-01","ultimo_mes":"2026-12"}]}`), 0o644)
	os.WriteFile(filepath.Join(raiz, "asistencia", "nota.md"), []byte("mía"), 0o644)
	resumen, err := s.Sincronizar(ctx, otro.ID, raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(resumen.Decisiones.Tratamientos) != 1 || len(resumen.Decisiones.Reglas) != 1 {
		t.Fatalf("decisiones proyectadas: %+v", resumen.Decisiones)
	}
	anadidos, err := s.CompletarMinimo(ctx, otro.ID)
	if err != nil {
		t.Fatal(err)
	}
	if anadidos != len(arbol.Minimo())-2 {
		t.Fatalf("añadidos %d", anadidos)
	}
	if tratamientos, err := base.Consultas.ListarTratamientos(ctx, otro.ID); err != nil || len(tratamientos) != 1 {
		t.Fatalf("completar el mínimo borró los tratamientos proyectados: %d %v", len(tratamientos), err)
	}
	if reglas, err := base.Consultas.ListarReglas(ctx, otro.ID); err != nil || len(reglas) != 1 {
		t.Fatalf("completar el mínimo borró las reglas proyectadas: %d %v", len(reglas), err)
	}
	fila, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: otro.ID, Ruta: "asistencia/tratamientos.json"})
	if err != nil {
		t.Fatal(err)
	}
	if string(almacen[fila.ClaveObjeto]) != propio {
		t.Fatalf("tratamientos sustituidos: %s", almacen[fila.ClaveObjeto])
	}
	if _, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: otro.ID, Ruta: "asistencia/nota.md"}); err != nil {
		t.Fatalf("la nota propia se dio de baja: %v", err)
	}
	if otraVez, err := s.CompletarMinimo(ctx, otro.ID); err != nil || otraVez != 0 {
		t.Fatalf("segunda vez: %d %v", otraVez, err)
	}
}
