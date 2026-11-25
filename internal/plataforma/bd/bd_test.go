package bd

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestIntegracion(t *testing.T) {
	url := os.Getenv("KUESTOR_TEST_BD_URL")
	if url == "" {
		t.Skip("KUESTOR_TEST_BD_URL no definida")
	}
	ctx := context.Background()
	b, err := Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	for i := 0; i < 2; i++ {
		if err := b.Migrar(ctx); err != nil {
			t.Fatalf("migración %d: %v", i+1, err)
		}
	}
	q := b.Consultas

	hash := pgtype.Text{String: "hash", Valid: true}
	u, err := q.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: NuevoID(), Correo: "a-" + NuevoID().String()[24:] + "@b.es", Nombre: "A", HashContrasena: hash})
	if err != nil {
		t.Fatal(err)
	}
	if g, err := q.UsuarioPorCorreo(ctx, u.Correo); err != nil || g.ID != u.ID {
		t.Fatalf("usuario por correo: %v", err)
	}
	o, err := q.CrearObligado(ctx, consultas.CrearObligadoParams{ID: NuevoID(), Territorio: "bizkaia", Nif: "T" + NuevoID().String()[28:], Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	for _, rol := range []string{"lectura", "titular"} {
		if _, err := q.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: u.ID, ObligadoID: o.ID, Rol: rol}); err != nil {
			t.Fatal(err)
		}
	}
	obs, err := q.ObligadosDeUsuario(ctx, u.ID)
	if err != nil || len(obs) != 1 || obs[0].Rol != "titular" {
		t.Fatalf("obligados de usuario: %v %+v", err, obs)
	}
	tok := "tok-" + NuevoID().String()
	if _, err := q.CrearSesion(ctx, consultas.CrearSesionParams{ID: tok, UsuarioID: u.ID, CaducaEl: pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if err := q.FijarObligadoActivo(ctx, consultas.FijarObligadoActivoParams{ID: tok, ObligadoActivo: uuidNulo(o.ID)}); err != nil {
		t.Fatal(err)
	}

	for _, huella := range []string{"h1", "h2"} {
		_, err := q.GuardarFichero(ctx, consultas.GuardarFicheroParams{ID: NuevoID(), ObligadoID: o.ID, Ruta: "datos/x.json", Clase: "derivado", Sha256: huella, Bytes: 3, ClaveObjeto: o.ID.String() + "/" + huella})
		if err != nil {
			t.Fatal(err)
		}
	}
	fs, err := q.FicherosDeObligado(ctx, o.ID)
	if err != nil || len(fs) != 1 || fs[0].Sha256 != "h2" {
		t.Fatalf("ficheros: %v %+v", err, fs)
	}

	if _, err := q.GuardarSecreto(ctx, consultas.GuardarSecretoParams{ObligadoID: o.ID, Clase: "holded_api_key", Nonce: []byte{1}, Cifrado: []byte{2}, Metadatos: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	if cs, err := q.ClasesDeSecreto(ctx, o.ID); err != nil || len(cs) != 1 {
		t.Fatalf("clases de secreto: %v", err)
	}

	err = b.EnTransaccion(ctx, func(q *consultas.Queries) error {
		if err := q.InsertarTratamiento(ctx, consultas.InsertarTratamientoParams{ObligadoID: o.ID, Objeto: "factura", Clave: "k", Estado: "ok", Historial: []byte("[]")}); err != nil {
			return err
		}
		imp, err := Numero("-431.37")
		if err != nil {
			return err
		}
		if err := q.InsertarRegla(ctx, consultas.InsertarReglaParams{ObligadoID: o.ID, ID: "r1", Subcapitulo: "s", Importe: imp, Periodicidad: "mensual", PrimerMes: "2026-01", Excepciones: []byte("{}"), Fuentes: []byte("[]")}); err != nil {
			return err
		}
		return q.InsertarConfirmacion(ctx, consultas.InsertarConfirmacionParams{ObligadoID: o.ID, Fecha: pgtype.Date{Time: time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC), Valid: true}, ID: "c1", Hecho: "pagado"})
	})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := q.ListarReglas(ctx, o.ID)
	if err != nil || len(rs) != 1 || Texto(rs[0].Importe) != "-431.37" {
		t.Fatalf("reglas: %v %+v", err, rs)
	}
	if ts, err := q.ListarTratamientos(ctx, o.ID); err != nil || len(ts) != 1 {
		t.Fatalf("tratamientos: %v", err)
	}
	if cs, err := q.ListarConfirmaciones(ctx, o.ID); err != nil || len(cs) != 1 {
		t.Fatalf("confirmaciones: %v", err)
	}
}

// TestLaVersionAnteriorArrancaSobreUnaBaseMigradaDespues: deshacer una actualización es volver a la imagen anterior,
// que tiene que arrancar aunque la base ya tenga aplicada una migración que ella no conoce.
func TestLaVersionAnteriorArrancaSobreUnaBaseMigradaDespues(t *testing.T) {
	direccion := os.Getenv("KUESTOR_TEST_BD_URL")
	if direccion == "" {
		t.Skip("KUESTOR_TEST_BD_URL no definida")
	}
	ctx := context.Background()
	principal, err := Abrir(ctx, direccion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := "kuestor_vuelta_" + strings.ReplaceAll(NuevoID().String()[:8], "-", "")
	if _, err := principal.Pool.Exec(ctx, "create database "+nombre); err != nil {
		principal.Cerrar()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer principal.Cerrar()
		if _, err := principal.Pool.Exec(context.Background(), "drop database if exists "+nombre+" with (force)"); err != nil {
			t.Errorf("borrar %s: %v", nombre, err)
		}
	})
	destino, err := url.Parse(direccion)
	if err != nil {
		t.Fatal(err)
	}
	destino.Path = "/" + nombre
	b, err := Abrir(ctx, destino.String())
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	if err := b.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Pool.Exec(ctx, "insert into goose_db_version (version_id, is_applied) values (2, true)"); err != nil {
		t.Fatal(err)
	}
	if err := b.Migrar(ctx); err != nil {
		t.Fatalf("una base con una migración posterior impide arrancar: %v", err)
	}
}

func TestNumeroTexto(t *testing.T) {
	for entrada, esperado := range map[string]string{"-431.37": "-431.37", "5": "5.00", "1200.5": "1200.50", "0": "0.00"} {
		n, err := Numero(entrada)
		if err != nil {
			t.Fatal(err)
		}
		if g := Texto(n); g != esperado {
			t.Errorf("%s: %s, esperado %s", entrada, g, esperado)
		}
	}
}

func uuidNulo(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }
