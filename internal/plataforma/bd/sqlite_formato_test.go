package bd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestSQLiteFalloAlCargarTursoDevuelveErrorSinCrearBase(t *testing.T) {
	const bandera = "KUESTOR_PRUEBA_TURSO_FALLIDO"
	if os.Getenv(bandera) == "1" {
		ruta := filepath.Join(t.TempDir(), "nueva.sqlite")
		for range 2 {
			base, err := AbrirSQLite(context.Background(), ruta, nil)
			if base != nil || err == nil || !strings.Contains(err.Error(), "cargar Turso") {
				t.Fatalf("fallo de carga: base=%v, error=%v", base, err)
			}
		}
		if _, err := os.Stat(ruta); !os.IsNotExist(err) {
			t.Fatalf("creó la base antes de cargar Turso: %v", err)
		}
		return
	}
	archivo := filepath.Join(t.TempDir(), "bloquea-cache")
	if err := os.WriteFile(archivo, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	orden := exec.Command(os.Args[0], "-test.run=^TestSQLiteFalloAlCargarTursoDevuelveErrorSinCrearBase$")
	orden.Env = append(os.Environ(), bandera+"=1", "TURSO_GO_CACHE_DIR="+archivo)
	if salida, err := orden.CombinedOutput(); err != nil {
		t.Fatalf("proceso auxiliar: %v\n%s", err, salida)
	}
}

func TestInstanteSQLiteOrdenaCaducidadDentroDelMismoSegundo(t *testing.T) {
	segundo := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	antes, err := instanteParaSQLite(pgtype.Timestamptz{Time: segundo, Valid: true})
	if err != nil {
		t.Fatal(err)
	}
	despues, err := instanteParaSQLite(pgtype.Timestamptz{Time: segundo.Add(time.Nanosecond), Valid: true})
	if err != nil {
		t.Fatal(err)
	}
	if antes != "2026-11-26T12:00:00.000000000Z" || despues != "2026-11-26T12:00:00.000000001Z" || antes >= despues {
		t.Fatalf("caducidad mal ordenada: %q y %q", antes, despues)
	}
}

func TestCentimosSQLiteSonExactosYAcotados(t *testing.T) {
	for entrada, esperado := range map[string]int64{"-431.37": -43137, "0": 0, "100.01": 10001, "999999999999.99": 99999999999999} {
		numero, err := Numero(entrada)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := centimosSQLite(numero)
		if err != nil || actual != esperado {
			t.Fatalf("%s: %d, %v", entrada, actual, err)
		}
	}
	for _, entrada := range []string{"0.001", "1000000000000.00", "92233720368547758.08"} {
		numero, err := Numero(entrada)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := centimosSQLite(numero); err == nil {
			t.Fatalf("aceptó importe inexacto o desbordado: %s", entrada)
		}
	}
}
