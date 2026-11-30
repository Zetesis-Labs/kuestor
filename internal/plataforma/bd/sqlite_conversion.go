package bd

import (
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	sqlite "github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas_sqlite"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func idDeSQLite(valor string) (uuid.UUID, error) { return uuid.Parse(valor) }

func instanteDeSQLite(valor string) (pgtype.Timestamptz, error) {
	fecha, err := time.Parse(time.RFC3339Nano, valor)
	if err != nil {
		return pgtype.Timestamptz{}, err
	}
	return pgtype.Timestamptz{Time: fecha, Valid: true}, nil
}

func instanteParaSQLite(valor pgtype.Timestamptz) (string, error) {
	if !valor.Valid || valor.InfinityModifier != pgtype.Finite {
		return "", fmt.Errorf("marca temporal no válida")
	}
	return valor.Time.UTC().Format("2006-01-02T15:04:05.000000000Z"), nil
}

func fechaDeSQLite(valor string) (pgtype.Date, error) {
	fecha, err := time.Parse("2006-01-02", valor)
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: fecha, Valid: true}, nil
}

func fechaNulaDeSQLite(valor sql.NullString) (pgtype.Date, error) {
	if !valor.Valid {
		return pgtype.Date{}, nil
	}
	return fechaDeSQLite(valor.String)
}

func fechaParaSQLite(valor pgtype.Date) (string, error) {
	if !valor.Valid || valor.InfinityModifier != pgtype.Finite {
		return "", fmt.Errorf("fecha no válida")
	}
	return valor.Time.Format("2006-01-02"), nil
}

func fechaNulaParaSQLite(valor pgtype.Date) (sql.NullString, error) {
	if !valor.Valid {
		return sql.NullString{}, nil
	}
	fecha, err := fechaParaSQLite(valor)
	return sql.NullString{String: fecha, Valid: err == nil}, err
}

func uuidNuloDeSQLite(valor sql.NullString) (uuid.NullUUID, error) {
	if !valor.Valid {
		return uuid.NullUUID{}, nil
	}
	id, err := idDeSQLite(valor.String)
	return uuid.NullUUID{UUID: id, Valid: err == nil}, err
}

func uuidNuloParaSQLite(valor uuid.NullUUID) sql.NullString {
	return sql.NullString{String: valor.UUID.String(), Valid: valor.Valid}
}

func textoNuloDeSQLite(valor sql.NullString) pgtype.Text {
	return pgtype.Text{String: valor.String, Valid: valor.Valid}
}

func textoNuloParaSQLite(valor pgtype.Text) sql.NullString {
	return sql.NullString{String: valor.String, Valid: valor.Valid}
}

func centimosSQLite(numero pgtype.Numeric) (int64, error) {
	if !numero.Valid || numero.NaN || numero.InfinityModifier != pgtype.Finite || numero.Int == nil {
		return 0, fmt.Errorf("importe no finito")
	}
	if numero.Int.Sign() == 0 {
		return 0, nil
	}
	centimos := new(big.Int).Set(numero.Int)
	exponente := int64(numero.Exp) + 2
	digitos := int64(len(new(big.Int).Abs(numero.Int).String()))
	if exponente >= 0 && digitos+exponente > 14 {
		return 0, fmt.Errorf("importe excede numeric(14,2)")
	}
	if exponente >= 0 {
		centimos.Mul(centimos, new(big.Int).Exp(big.NewInt(10), big.NewInt(exponente), nil))
	} else {
		if -exponente > digitos {
			return 0, fmt.Errorf("importe con fracciones de céntimo")
		}
		divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(-exponente), nil)
		cociente, resto := new(big.Int).QuoRem(centimos, divisor, new(big.Int))
		if resto.Sign() != 0 {
			return 0, fmt.Errorf("importe con fracciones de céntimo")
		}
		centimos = cociente
	}
	if new(big.Int).Abs(centimos).Cmp(big.NewInt(99999999999999)) > 0 {
		return 0, fmt.Errorf("importe excede numeric(14,2)")
	}
	return centimos.Int64(), nil
}

func numeroDeCentimos(valor int64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(valor), Exp: -2, Valid: true}
}

func obligadoDeSQLite(valor sqlite.Obligado) (consultas.Obligado, error) {
	id, err := idDeSQLite(valor.ID)
	if err != nil {
		return consultas.Obligado{}, err
	}
	creado, err := instanteDeSQLite(valor.CreadoEl)
	if err != nil {
		return consultas.Obligado{}, err
	}
	return consultas.Obligado{ID: id, Territorio: valor.Territorio, Nif: valor.Nif, Nombre: valor.Nombre, Apellido1: valor.Apellido1, Apellido2: valor.Apellido2, Regimen: valor.Regimen, CreadoEl: creado}, nil
}

func usuarioDeSQLite(valor sqlite.Usuario) (consultas.Usuario, error) {
	id, err := idDeSQLite(valor.ID)
	if err != nil {
		return consultas.Usuario{}, err
	}
	creado, err := instanteDeSQLite(valor.CreadoEl)
	if err != nil {
		return consultas.Usuario{}, err
	}
	return consultas.Usuario{ID: id, Correo: valor.Correo, Nombre: valor.Nombre, HashContrasena: textoNuloDeSQLite(valor.HashContrasena), CreadoEl: creado}, nil
}

func identidadDeSQLite(valor sqlite.Identidad) (consultas.Identidad, error) {
	id, err := idDeSQLite(valor.ID)
	if err != nil {
		return consultas.Identidad{}, err
	}
	usuario, err := idDeSQLite(valor.UsuarioID)
	if err != nil {
		return consultas.Identidad{}, err
	}
	creado, err := instanteDeSQLite(valor.CreadoEl)
	if err != nil {
		return consultas.Identidad{}, err
	}
	return consultas.Identidad{ID: id, UsuarioID: usuario, Proveedor: valor.Proveedor, Sujeto: valor.Sujeto, CreadoEl: creado}, nil
}

func pertenenciaDeSQLite(valor sqlite.Pertenencium) (consultas.Pertenencium, error) {
	usuario, err := idDeSQLite(valor.UsuarioID)
	if err != nil {
		return consultas.Pertenencium{}, err
	}
	obligado, err := idDeSQLite(valor.ObligadoID)
	if err != nil {
		return consultas.Pertenencium{}, err
	}
	desde, err := instanteDeSQLite(valor.Desde)
	if err != nil {
		return consultas.Pertenencium{}, err
	}
	return consultas.Pertenencium{UsuarioID: usuario, ObligadoID: obligado, Rol: valor.Rol, Desde: desde}, nil
}

func ficheroDeSQLite(valor sqlite.Fichero) (consultas.Fichero, error) {
	id, err := idDeSQLite(valor.ID)
	if err != nil {
		return consultas.Fichero{}, err
	}
	obligado, err := idDeSQLite(valor.ObligadoID)
	if err != nil {
		return consultas.Fichero{}, err
	}
	actualizado, err := instanteDeSQLite(valor.ActualizadoEl)
	if err != nil {
		return consultas.Fichero{}, err
	}
	return consultas.Fichero{ID: id, ObligadoID: obligado, Ruta: valor.Ruta, Clase: valor.Clase, Sha256: valor.Sha256, Bytes: valor.Bytes, Tipo: valor.Tipo, ClaveObjeto: valor.ClaveObjeto, ActualizadoEl: actualizado}, nil
}

func secretoDeSQLite(valor sqlite.Secreto) (consultas.Secreto, error) {
	obligado, err := idDeSQLite(valor.ObligadoID)
	if err != nil {
		return consultas.Secreto{}, err
	}
	actualizado, err := instanteDeSQLite(valor.ActualizadoEl)
	if err != nil {
		return consultas.Secreto{}, err
	}
	return consultas.Secreto{ObligadoID: obligado, Clase: valor.Clase, Nonce: valor.Nonce, Cifrado: valor.Cifrado, Metadatos: []byte(valor.Metadatos), ActualizadoEl: actualizado}, nil
}

func sesionDeSQLite(valor sqlite.Sesion) (consultas.Sesion, error) {
	usuario, err := idDeSQLite(valor.UsuarioID)
	if err != nil {
		return consultas.Sesion{}, err
	}
	obligado, err := uuidNuloDeSQLite(valor.ObligadoActivo)
	if err != nil {
		return consultas.Sesion{}, err
	}
	creada, err := instanteDeSQLite(valor.CreadaEl)
	if err != nil {
		return consultas.Sesion{}, err
	}
	caduca, err := instanteDeSQLite(valor.CaducaEl)
	if err != nil {
		return consultas.Sesion{}, err
	}
	ultima, err := instanteDeSQLite(valor.UltimaVez)
	if err != nil {
		return consultas.Sesion{}, err
	}
	return consultas.Sesion{ID: valor.ID, UsuarioID: usuario, ObligadoActivo: obligado, CreadaEl: creada, CaducaEl: caduca, UltimaVez: ultima,
		Agente: textoNuloDeSQLite(valor.Agente)}, nil
}

func confirmacionDeSQLite(valor sqlite.Confirmacion) (consultas.Confirmacion, error) {
	obligado, err := idDeSQLite(valor.ObligadoID)
	if err != nil {
		return consultas.Confirmacion{}, err
	}
	fecha, err := fechaDeSQLite(valor.Fecha)
	if err != nil {
		return consultas.Confirmacion{}, err
	}
	return consultas.Confirmacion{ObligadoID: obligado, Fecha: fecha, ID: valor.ID, Hecho: valor.Hecho, Origen: valor.Origen}, nil
}

func tratamientoDeSQLite(valor sqlite.Tratamiento) (consultas.Tratamiento, error) {
	obligado, err := idDeSQLite(valor.ObligadoID)
	if err != nil {
		return consultas.Tratamiento{}, err
	}
	fecha, err := fechaNulaDeSQLite(valor.ActualizadoEl)
	if err != nil {
		return consultas.Tratamiento{}, err
	}
	return consultas.Tratamiento{ObligadoID: obligado, Objeto: valor.Objeto, Clave: valor.Clave, Huella: valor.Huella, Estado: valor.Estado, Nota: valor.Nota, ActualizadoEl: fecha, Historial: []byte(valor.Historial)}, nil
}

func reglaDeSQLite(valor sqlite.ReglaRecurrente) (consultas.ReglaRecurrente, error) {
	obligado, err := idDeSQLite(valor.ObligadoID)
	if err != nil {
		return consultas.ReglaRecurrente{}, err
	}
	return consultas.ReglaRecurrente{ObligadoID: obligado, ID: valor.ID, Descripcion: valor.Descripcion, Subcapitulo: valor.Subcapitulo, Epigrafe: valor.Epigrafe, Concepto: valor.Concepto, Importe: numeroDeCentimos(valor.ImporteCentimos), Periodicidad: valor.Periodicidad, Dia: valor.Dia, PrimerMes: valor.PrimerMes, UltimoMes: textoNuloDeSQLite(valor.UltimoMes), Excepciones: []byte(valor.Excepciones), Fuentes: []byte(valor.Fuentes)}, nil
}

func obligadoDeUsuarioDeSQLite(valor sqlite.ObligadosDeUsuarioRow) (consultas.ObligadosDeUsuarioRow, error) {
	id, err := idDeSQLite(valor.ID)
	if err != nil {
		return consultas.ObligadosDeUsuarioRow{}, err
	}
	creado, err := instanteDeSQLite(valor.CreadoEl)
	if err != nil {
		return consultas.ObligadosDeUsuarioRow{}, err
	}
	return consultas.ObligadosDeUsuarioRow{ID: id, Territorio: valor.Territorio, Nif: valor.Nif, Nombre: valor.Nombre, Apellido1: valor.Apellido1, Apellido2: valor.Apellido2, Regimen: valor.Regimen, CreadoEl: creado, Rol: valor.Rol}, nil
}

func versionDeSQLite(valor sqlite.VersionDeArbolRow) (consultas.VersionDeArbolRow, error) {
	ultimo, err := instanteDeSQLite(valor.Ultimo)
	if err != nil {
		return consultas.VersionDeArbolRow{}, err
	}
	return consultas.VersionDeArbolRow{Ficheros: valor.Ficheros, Ultimo: ultimo}, nil
}
