// Package bd gestiona las conexiones, las migraciones y las consultas de los dos motores.
package bd

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"
	"math/big"
	"sync"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	pg "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_pg"
	sqlite "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_sqlite"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migraciones/*.sql
var migraciones embed.FS

//go:embed migraciones_sqlite/*.sql
var migracionesSQLite embed.FS

var cerrojoGoose sync.Mutex

// BD agrupa el pool de conexiones y las consultas generadas.
type BD struct {
	Pool           *pgxpool.Pool
	Consultas      consultas.Queries
	sqlite         *sql.DB
	conexionSQLite *sql.Conn
	cerrojoSQLite  sync.Mutex
}

// Abrir crea el pool contra la URL dada y comprueba la conexión.
func Abrir(ctx context.Context, url string) (*BD, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("abrir la base de datos: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar con la base de datos: %w", err)
	}
	return &BD{Pool: pool, Consultas: pg.New(pool)}, nil
}

// Migrar aplica las migraciones embebidas pendientes.
func (b *BD) Migrar(ctx context.Context) error {
	cerrojoGoose.Lock()
	defer cerrojoGoose.Unlock()
	if b.sqlite != nil {
		b.cerrojoSQLite.Lock()
		defer b.cerrojoSQLite.Unlock()
		goose.SetBaseFS(migracionesSQLite)
		if err := goose.SetDialect("sqlite3"); err != nil {
			return fmt.Errorf("fijar el dialecto SQLite: %w", err)
		}
		if err := goose.UpContext(ctx, b.sqlite, "migraciones_sqlite"); err != nil {
			return fmt.Errorf("aplicar las migraciones SQLite: %w", err)
		}
		return nil
	}
	goose.SetBaseFS(migraciones)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("fijar el dialecto: %w", err)
	}
	conn, err := b.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "select pg_advisory_lock($1)", cerrojoMigraciones); err != nil {
		return fmt.Errorf("bloquear las migraciones: %w", err)
	}
	defer conn.Exec(ctx, "select pg_advisory_unlock($1)", cerrojoMigraciones)
	db := stdlib.OpenDBFromPool(b.Pool)
	defer db.Close()
	if err := goose.UpContext(ctx, db, "migraciones"); err != nil {
		return fmt.Errorf("aplicar las migraciones: %w", err)
	}
	return nil
}

const cerrojoMigraciones = 7204213

// Cerrar libera el pool.
func (b *BD) Cerrar() {
	if b.sqlite != nil {
		b.cerrojoSQLite.Lock()
		defer b.cerrojoSQLite.Unlock()
		if err := errors.Join(b.conexionSQLite.Close(), b.sqlite.Close()); err != nil {
			log.Printf("cerrar SQLite: %v", err)
		}
		return
	}
	if b.Pool != nil {
		b.Pool.Close()
	}
}

// Ping comprueba que la base de datos responde.
func (b *BD) Ping(ctx context.Context) error {
	if b.sqlite != nil {
		b.cerrojoSQLite.Lock()
		defer b.cerrojoSQLite.Unlock()
		return b.conexionSQLite.PingContext(ctx)
	}
	return b.Pool.Ping(ctx)
}

// EnLectura ejecuta fn sobre una foto fija de la base: todo lo que lee pertenece al mismo instante aunque otro
// proceso escriba mientras tanto.
func (b *BD) EnLectura(ctx context.Context, fn func(consultas.Queries) error) error {
	if b.sqlite != nil {
		return b.EnTransaccion(ctx, fn)
	}
	tx, err := b.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("iniciar la lectura: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := fn(pg.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// EnTransaccion ejecuta fn dentro de una transacción y la confirma si no devuelve error.
func (b *BD) EnTransaccion(ctx context.Context, fn func(consultas.Queries) error) error {
	if b.sqlite != nil {
		b.cerrojoSQLite.Lock()
		defer b.cerrojoSQLite.Unlock()
		tx, err := b.conexionSQLite.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("iniciar la transacción: %w", err)
		}
		defer tx.Rollback()
		if err := fn(nuevasConsultasSQLite(sqlite.New(tx), nil)); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("confirmar la transacción: %w", err)
		}
		return nil
	}
	tx, err := b.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar la transacción: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := fn(pg.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar la transacción: %w", err)
	}
	return nil
}

// Numero convierte un decimal en texto a pgtype.Numeric.
func Numero(valor string) (pgtype.Numeric, error) {
	var n pgtype.Numeric
	if err := n.Scan(valor); err != nil {
		return pgtype.Numeric{}, fmt.Errorf("importe %q no válido: %w", valor, err)
	}
	return n, nil
}

// Texto formatea un pgtype.Numeric con dos decimales y signo menos si es negativo.
func Texto(n pgtype.Numeric) string {
	if !n.Valid || n.NaN || n.InfinityModifier != pgtype.Finite || n.Int == nil {
		return ""
	}
	r := new(big.Rat).SetInt(n.Int)
	if n.Exp > 0 {
		r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n.Exp)), nil)))
	} else if n.Exp < 0 {
		r.Quo(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-n.Exp)), nil)))
	}
	return r.FloatString(2)
}

// NuevoID genera un UUID v7.
func NuevoID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}
