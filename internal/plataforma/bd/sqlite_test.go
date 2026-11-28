package bd_test

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestSQLiteMigraYConservaRelacionesImportesYTransacciones(t *testing.T) {
	ctx := context.Background()
	base, err := bd.AbrirSQLite(ctx, filepath.Join(t.TempDir(), "kuestor.sqlite"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	if err := base.Migrar(ctx); err != nil {
		t.Fatalf("migración repetida: %v", err)
	}

	usuario, err := base.Consultas.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: bd.NuevoID(), Correo: "persona@example.invalid", Nombre: "Persona"})
	if err != nil {
		t.Fatal(err)
	}
	obligado, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "00000000T", Nombre: "Obligado de prueba"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: bd.NuevoID(), Rol: "titular"}); err == nil {
		t.Fatal("la clave foránea no rechazó un obligado inexistente")
	}
	_, err = base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: "titular"})
	if err != nil {
		t.Fatal(err)
	}
	importe, err := bd.Numero("100.01")
	if err != nil {
		t.Fatal(err)
	}
	err = base.Consultas.InsertarRegla(ctx, consultas.InsertarReglaParams{ObligadoID: obligado.ID, ID: "cuota", Subcapitulo: "2.2", Importe: importe, Periodicidad: "mensual", PrimerMes: "2026-11", Excepciones: []byte("{}"), Fuentes: []byte("[]")})
	if err != nil {
		t.Fatal(err)
	}
	reglas, err := base.Consultas.ListarReglas(ctx, obligado.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reglas) != 1 || bd.Texto(reglas[0].Importe) != "100.01" {
		t.Fatalf("importe alterado: %+v", reglas)
	}
	fraccion, err := bd.Numero("0.001")
	if err != nil {
		t.Fatal(err)
	}
	err = base.Consultas.InsertarRegla(ctx, consultas.InsertarReglaParams{ObligadoID: obligado.ID, ID: "fraccion", Subcapitulo: "2.2", Importe: fraccion, Periodicidad: "mensual", PrimerMes: "2026-11", Excepciones: []byte("{}"), Fuentes: []byte("[]")})
	if err == nil {
		t.Fatal("aceptó una fracción de céntimo")
	}

	err = base.EnTransaccion(ctx, func(q consultas.Queries) error {
		_, err := q.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "11111111H", Nombre: "Rollback"})
		if err != nil {
			return err
		}
		return errors.New("cancelar")
	})
	if err == nil {
		t.Fatal("la transacción no devolvió el error")
	}
	_, err = base.Consultas.ObligadoPorNIF(ctx, consultas.ObligadoPorNIFParams{Territorio: "bizkaia", Nif: "11111111H"})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("rollback no deshizo el alta: %v", err)
	}

	caducada := pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true}
	vigente := pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}
	_, err = base.Consultas.CrearSesion(ctx, consultas.CrearSesionParams{ID: "caducada", UsuarioID: usuario.ID, CaducaEl: caducada})
	if err != nil {
		t.Fatal(err)
	}
	_, err = base.Consultas.CrearSesion(ctx, consultas.CrearSesionParams{ID: "vigente", UsuarioID: usuario.ID, CaducaEl: vigente})
	if err != nil {
		t.Fatal(err)
	}
	borradas, err := base.Consultas.BorrarSesionesCaducadas(ctx)
	if err != nil || borradas != 1 {
		t.Fatalf("caducidad: %d, %v", borradas, err)
	}
	if _, err := base.Consultas.SesionPorID(ctx, "vigente"); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteCifradoReabreSoloConClaveCorrecta(t *testing.T) {
	ctx := context.Background()
	ruta := filepath.Join(t.TempDir(), "cifrada.sqlite")
	clave := []byte("0123456789abcdef0123456789abcdef")
	base, err := bd.AbrirSQLite(ctx, ruta, clave)
	if err != nil {
		t.Fatal(err)
	}
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "00000000T", Nombre: "Cifrado"})
	if err != nil {
		t.Fatal(err)
	}
	base.Cerrar()
	incorrecta := []byte("ffffffffffffffffffffffffffffffff")
	if abierta, err := bd.AbrirSQLite(ctx, ruta, incorrecta); err == nil {
		abierta.Cerrar()
		t.Fatal("la clave incorrecta abrió la base")
	} else if strings.Contains(err.Error(), hex.EncodeToString(incorrecta)) || !strings.Contains(err.Error(), "fichero o clave no válidos: ") || strings.HasSuffix(err.Error(), ": ") {
		t.Fatalf("el fallo tiene que dar su causa sin enseñar la clave: %v", err)
	}
	if abierta, err := bd.AbrirSQLite(ctx, ruta, nil); err == nil {
		abierta.Cerrar()
		t.Fatal("la base cifrada se abrió sin clave")
	}
	reabierta, err := bd.AbrirSQLite(ctx, ruta, clave)
	if err != nil {
		t.Fatal(err)
	}
	defer reabierta.Cerrar()
	obligados, err := reabierta.Consultas.ListarObligados(ctx)
	if err != nil || len(obligados) != 1 {
		t.Fatalf("reapertura cifrada: %d, %v", len(obligados), err)
	}
}

func TestSQLiteRechazaRutaConInterrogacionAntesDeCrearFichero(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "base?otra.sqlite")
	if base, err := bd.AbrirSQLite(context.Background(), ruta, nil); err == nil {
		base.Cerrar()
		t.Fatal("aceptó una ruta ambigua para el DSN")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(ruta), "base")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("se creó el fichero truncado: %v", err)
	}
}

func TestSQLiteSoloLaUnicidadCuentaComoConflictoUnico(t *testing.T) {
	ctx := context.Background()
	base, err := bd.AbrirSQLite(ctx, filepath.Join(t.TempDir(), "conflictos.sqlite"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	alta := consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "00000000T", Nombre: "Obligado"}
	obligado, err := base.Consultas.CrearObligado(ctx, alta)
	if err != nil {
		t.Fatal(err)
	}
	alta.ID = bd.NuevoID()
	if _, err := base.Consultas.CrearObligado(ctx, alta); !bd.EsConflictoUnico(err) {
		t.Fatalf("un NIF repetido tiene que ser conflicto de unicidad: %v", err)
	}
	usuario, err := base.Consultas.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: bd.NuevoID(), Correo: "persona@example.invalid", Nombre: "Persona"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: bd.NuevoID(), Rol: "titular"})
	if err == nil || bd.EsConflictoUnico(err) {
		t.Fatalf("una clave foránea rota no es un conflicto de unicidad: %v", err)
	}
	_, err = base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: "otro"})
	if err == nil || bd.EsConflictoUnico(err) {
		t.Fatalf("un rol que no pasa la comprobación no es un conflicto de unicidad: %v", err)
	}
}
