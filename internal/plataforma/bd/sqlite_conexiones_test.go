package bd

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSQLiteCadaConexionExigeClavesForaneas(t *testing.T) {
	ctx := context.Background()
	base, err := AbrirSQLite(ctx, filepath.Join(t.TempDir(), "conexiones.sqlite"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	otra, err := base.sqlite.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer otra.Close()
	var activas int
	if err := otra.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&activas); err != nil || activas != 1 {
		t.Fatalf("la segunda conexión, la que usan las migraciones, no exige claves foráneas: %d, %v", activas, err)
	}
	if _, err := otra.ExecContext(ctx, "insert into pertenencia (usuario_id, obligado_id, rol) values ('nadie', 'ninguno', 'titular')"); err == nil {
		t.Fatal("la segunda conexión aceptó una pertenencia sin usuario ni obligado")
	}
}
