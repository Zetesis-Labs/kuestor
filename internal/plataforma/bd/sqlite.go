package bd

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	sqlite "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_sqlite"
	"github.com/jackc/pgx/v5/pgconn"
	turso_libs "github.com/tursodatabase/turso-go-platform-libs"
	turso "turso.tech/database/tursogo"
)

var inicializarTurso sync.Once
var errorInicioTurso error

// AbrirSQLite abre una base local; una clave de 32 bytes activa el cifrado experimental AEGIS-256.
func AbrirSQLite(ctx context.Context, ruta string, clave []byte) (*BD, error) {
	if len(clave) != 0 && len(clave) != 32 {
		return nil, fmt.Errorf("la clave SQLite debe tener 32 bytes")
	}
	if ruta == "" {
		return nil, fmt.Errorf("falta la ruta SQLite")
	}
	if strings.ContainsRune(ruta, '?') {
		return nil, fmt.Errorf("la ruta SQLite no admite el carácter ?")
	}
	if err := prepararTurso(); err != nil {
		return nil, err
	}
	absoluta, err := filepath.Abs(ruta)
	if err != nil {
		return nil, fmt.Errorf("resolver ruta SQLite: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absoluta), 0o700); err != nil {
		return nil, fmt.Errorf("crear carpeta SQLite: %w", err)
	}
	base, err := os.OpenFile(absoluta, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("preparar fichero SQLite: %w", err)
	}
	if err := base.Close(); err != nil {
		return nil, fmt.Errorf("cerrar fichero SQLite: %w", err)
	}
	if err := os.Chmod(absoluta, 0o600); err != nil {
		return nil, fmt.Errorf("proteger fichero SQLite: %w", err)
	}
	dsn := absoluta
	if len(clave) == 32 {
		dsn += "?experimental=encryption&encryption_cipher=aegis256&encryption_hexkey=" + hex.EncodeToString(clave)
	}
	conector, err := turso.NewConnector(dsn)
	if err != nil {
		return nil, fmt.Errorf("iniciar controlador SQLite: %v", sinClave(err, clave))
	}
	db := sql.OpenDB(conectorConClavesForaneas{conector})
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	conn, err := db.Conn(ctx)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("conectar con SQLite: fichero o clave no válidos: %v", sinClave(err, clave))
	}
	cerrar := func() { _ = conn.Close(); _ = db.Close() }
	var version int
	if err := conn.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&version); err != nil {
		cerrar()
		return nil, fmt.Errorf("leer SQLite: fichero o clave no válidos: %v", sinClave(err, clave))
	}
	var activas int
	if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&activas); err != nil || activas != 1 {
		cerrar()
		return nil, fmt.Errorf("SQLite no confirmó las claves foráneas")
	}
	b := &BD{sqlite: db, conexionSQLite: conn}
	b.Consultas = nuevasConsultasSQLite(sqlite.New(conn), &b.cerrojoSQLite)
	return b, nil
}

func prepararTurso() error {
	inicializarTurso.Do(func() {
		errorInicioTurso = cargarTurso()
	})
	return errorInicioTurso
}

func cargarTurso() (err error) {
	defer func() {
		if recover() != nil {
			if runtime.GOOS == "windows" {
				err = fmt.Errorf("no se pudo cargar Turso: comprueba que está instalado Microsoft Visual C++ Redistributable v14 x64")
			} else {
				err = fmt.Errorf("no se pudo cargar Turso en este equipo")
			}
		}
	}()
	turso.InitLibrary(turso_libs.LoadTursoLibraryConfig{})
	return nil
}

type conectorConClavesForaneas struct{ driver.Connector }

func (c conectorConClavesForaneas) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	ejecutor, ok := conn.(driver.ExecerContext)
	if !ok {
		_ = conn.Close()
		return nil, fmt.Errorf("el controlador SQLite no ejecuta órdenes directas")
	}
	if _, err := ejecutor.ExecContext(ctx, "PRAGMA foreign_keys=ON", nil); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("activar claves foráneas SQLite: %w", err)
	}
	return conn, nil
}

// EsConflictoUnico reconoce el conflicto que impide repetir una identidad de obligado. Turso da la misma clase de
// error a toda restricción; solo su texto distingue la unicidad de una clave foránea, un NOT NULL o un CHECK.
func EsConflictoUnico(err error) bool {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pg.Code == "23505"
	}
	return errors.Is(err, turso.ErrTursoConstraint) && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func sinClave(err error, clave []byte) string {
	texto := err.Error()
	if len(clave) > 0 {
		texto = strings.ReplaceAll(texto, hex.EncodeToString(clave), "***")
	}
	return texto
}
