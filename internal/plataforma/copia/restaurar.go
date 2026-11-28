package copia

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/secretos"
)

// Vacia comprueba que la instalación no tiene usuarios ni obligados, que es donde se puede restaurar una copia.
func Vacia(ctx context.Context, q consultas.Queries) error {
	usuarios, err := q.ListarUsuarios(ctx)
	if err != nil {
		return err
	}
	obligados, err := q.ListarObligados(ctx)
	if err != nil {
		return err
	}
	if len(usuarios) > 0 || len(obligados) > 0 {
		return fmt.Errorf("%w (%d usuarios, %d obligados)", ErrDestinoConDatos, len(usuarios), len(obligados))
	}
	return nil
}

// Restaurar carga la copia de origen en una instalación vacía. Primero sube los documentos al almacén y comprueba su
// huella; después escribe todas las filas en una sola transacción, con los secretos cifrados con la clave del
// destino. Si algo falla, la base queda como estaba.
func Restaurar(ctx context.Context, inst Instalacion, origen io.Reader, contrasena string) (Manifiesto, error) {
	if err := Vacia(ctx, inst.BD.Consultas); err != nil {
		return Manifiesto{}, err
	}
	archivo, manifiesto, err := abrir(origen, contrasena)
	if err != nil {
		return Manifiesto{}, err
	}

	var datos contenido
	leidas := map[string]bool{}
	esperados := map[string]documento{}
	subidos := map[string]bool{}
	for {
		cabecera, err := archivo.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifiesto{}, fmt.Errorf("%w: %v", ErrNoEsCopia, err)
		}
		if cabecera.Typeflag != tar.TypeReg {
			return Manifiesto{}, fmt.Errorf("%w: %s no es un fichero", ErrNoEsCopia, cabecera.Name)
		}
		switch {
		case strings.HasPrefix(cabecera.Name, carpetaTablas):
			if len(subidos) > 0 {
				return Manifiesto{}, fmt.Errorf("%w: tabla %s detrás de los documentos", ErrNoEsCopia, cabecera.Name)
			}
			if err := leerTabla(archivo, strings.TrimSuffix(strings.TrimPrefix(cabecera.Name, carpetaTablas), ".jsonl"), &datos, leidas); err != nil {
				return Manifiesto{}, err
			}
		case strings.HasPrefix(cabecera.Name, carpetaObjetos):
			if len(esperados) == 0 && len(subidos) == 0 {
				if err := tablasCompletas(manifiesto, &datos, leidas); err != nil {
					return Manifiesto{}, err
				}
				if esperados, err = documentosPorClave(datos.ficheros); err != nil {
					return Manifiesto{}, err
				}
			}
			clave := strings.TrimPrefix(cabecera.Name, carpetaObjetos)
			if err := subirDocumento(ctx, inst.Objetos, archivo, cabecera, clave, esperados, subidos); err != nil {
				return Manifiesto{}, err
			}
		default:
			return Manifiesto{}, fmt.Errorf("%w: entrada inesperada %s", ErrNoEsCopia, cabecera.Name)
		}
	}
	if len(subidos) == 0 {
		if err := tablasCompletas(manifiesto, &datos, leidas); err != nil {
			return Manifiesto{}, err
		}
		if esperados, err = documentosPorClave(datos.ficheros); err != nil {
			return Manifiesto{}, err
		}
	}
	for clave, d := range esperados {
		if !subidos[clave] {
			return Manifiesto{}, fmt.Errorf("%w: falta el documento %s (%s)", ErrNoEsCopia, d.ruta, clave)
		}
	}
	if manifiesto.Objetos != len(subidos) {
		return Manifiesto{}, fmt.Errorf("%w: el manifiesto anuncia %d documentos y trae %d", ErrNoEsCopia, manifiesto.Objetos, len(subidos))
	}
	if err := inst.BD.EnTransaccion(ctx, func(q consultas.Queries) error {
		if err := Vacia(ctx, q); err != nil {
			return err
		}
		return escribir(ctx, q, &datos, inst.ClaveSecretos)
	}); err != nil {
		return Manifiesto{}, err
	}
	return manifiesto, nil
}

// Comprobar abre la copia con la contraseña y devuelve su manifiesto sin restaurar nada: sirve para saber, antes de
// tocar la instalación, si la contraseña es buena y la copia es de un formato que esta versión lee.
func Comprobar(origen io.Reader, contrasena string) (Manifiesto, error) {
	_, manifiesto, err := abrir(origen, contrasena)
	return manifiesto, err
}

func abrir(origen io.Reader, contrasena string) (*tar.Reader, Manifiesto, error) {
	identidadCopia, err := age.NewScryptIdentity(contrasena)
	if err != nil {
		return nil, Manifiesto{}, ErrContrasena
	}
	claro, err := age.Decrypt(origen, identidadCopia)
	if err != nil {
		var sinCoincidencia *age.NoIdentityMatchError
		if errors.As(err, &sinCoincidencia) || errors.Is(err, age.ErrIncorrectIdentity) {
			return nil, Manifiesto{}, ErrContrasena
		}
		return nil, Manifiesto{}, fmt.Errorf("%w: %v", ErrNoEsCopia, err)
	}
	descomprimido, err := gzip.NewReader(claro)
	if err != nil {
		return nil, Manifiesto{}, fmt.Errorf("%w: %v", ErrNoEsCopia, err)
	}
	archivo := tar.NewReader(descomprimido)
	cabecera, err := archivo.Next()
	if err != nil || cabecera.Name != nombreManifiesto || cabecera.Typeflag != tar.TypeReg {
		return nil, Manifiesto{}, fmt.Errorf("%w: falta %s al principio", ErrNoEsCopia, nombreManifiesto)
	}
	var manifiesto Manifiesto
	if err := decodificarEstricto(limitado(archivo, 1<<20), &manifiesto); err != nil {
		return nil, Manifiesto{}, fmt.Errorf("%w: manifiesto ilegible: %v", ErrNoEsCopia, err)
	}
	if manifiesto.Formato < 1 || manifiesto.Formato > Formato {
		return nil, Manifiesto{}, fmt.Errorf("la copia tiene el formato %d y esta versión de Kuestor lee hasta el %d: actualiza Kuestor para restaurarla", manifiesto.Formato, Formato)
	}
	return archivo, manifiesto, nil
}

func limitado(r io.Reader, maximo int64) []byte {
	datos, _ := io.ReadAll(io.LimitReader(r, maximo))
	return datos
}

func decodificarEstricto(datos []byte, destino any) error {
	decodificador := json.NewDecoder(bytes.NewReader(datos))
	decodificador.DisallowUnknownFields()
	if err := decodificador.Decode(destino); err != nil {
		return err
	}
	if decodificador.More() {
		return errors.New("datos sobrantes")
	}
	return nil
}

func leerTabla(archivo io.Reader, nombre string, datos *contenido, leidas map[string]bool) error {
	var t *tabla
	for i := range tablas {
		if tablas[i].nombre == nombre {
			t = &tablas[i]
		}
	}
	if t == nil {
		return fmt.Errorf("%w: tabla desconocida %s", ErrNoEsCopia, nombre)
	}
	if leidas[nombre] {
		return fmt.Errorf("%w: tabla %s repetida", ErrNoEsCopia, nombre)
	}
	leidas[nombre] = true
	lector := bufio.NewReader(archivo)
	for numero := 1; ; numero++ {
		linea, err := lector.ReadBytes('\n')
		if len(bytes.TrimSpace(linea)) > 0 {
			if errFila := t.anadir(datos, linea); errFila != nil {
				return fmt.Errorf("%w: tabla %s, línea %d: %v", ErrNoEsCopia, nombre, numero, errFila)
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: tabla %s: %v", ErrNoEsCopia, nombre, err)
		}
	}
}

func tablasCompletas(manifiesto Manifiesto, datos *contenido, leidas map[string]bool) error {
	for _, t := range tablas {
		if !leidas[t.nombre] {
			return fmt.Errorf("%w: falta la tabla %s", ErrNoEsCopia, t.nombre)
		}
		if anunciadas, ok := manifiesto.Tablas[t.nombre]; !ok || anunciadas != t.cantidad(datos) {
			return fmt.Errorf("%w: la tabla %s trae %d filas y el manifiesto anuncia %d", ErrNoEsCopia, t.nombre, t.cantidad(datos), anunciadas)
		}
	}
	return nil
}

func documentosPorClave(ficheros []fichero) (map[string]documento, error) {
	lista, err := documentosDe(ficheros)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoEsCopia, err)
	}
	porClave := make(map[string]documento, len(lista))
	for _, d := range lista {
		if err := objetos.ValidarClave(d.clave); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrNoEsCopia, err)
		}
		porClave[d.clave] = d
	}
	return porClave, nil
}

func subirDocumento(ctx context.Context, almacen Almacen, archivo io.Reader, cabecera *tar.Header, clave string,
	esperados map[string]documento, subidos map[string]bool) error {
	d, ok := esperados[clave]
	if !ok {
		return fmt.Errorf("%w: el documento %s no figura en ningún fichero", ErrNoEsCopia, clave)
	}
	if subidos[clave] {
		return fmt.Errorf("%w: el documento %s está repetido", ErrNoEsCopia, clave)
	}
	if cabecera.Size != d.bytes {
		return fmt.Errorf("%w: el documento %s (%s) trae %d bytes y se registraron %d", ErrNoEsCopia, d.ruta, clave, cabecera.Size, d.bytes)
	}
	huella := sha256.New()
	if err := almacen.Guardar(ctx, clave, io.TeeReader(archivo, huella), d.bytes, d.tipo); err != nil {
		return fmt.Errorf("guardar %s en el almacén: %w", d.ruta, err)
	}
	if hex.EncodeToString(huella.Sum(nil)) != d.sha256 {
		return fmt.Errorf("%w: el documento %s (%s) no coincide con su huella", ErrNoEsCopia, d.ruta, clave)
	}
	subidos[clave] = true
	return nil
}

func escribir(ctx context.Context, q consultas.Queries, c *contenido, claveSecretos []byte) error {
	for _, u := range c.usuarios {
		id, creado, err := idEInstante(u.ID, u.CreadoEl)
		if err != nil {
			return filaInvalida("usuario", u.Correo, err)
		}
		if err := q.RestaurarUsuario(ctx, consultas.RestaurarUsuarioParams{ID: id, Correo: u.Correo, Nombre: u.Nombre,
			HashContrasena: textoDe(u.HashContrasena), CreadoEl: creado}); err != nil {
			return fmt.Errorf("usuario %s: %w", u.Correo, err)
		}
	}
	for _, o := range c.obligados {
		id, creado, err := idEInstante(o.ID, o.CreadoEl)
		if err != nil {
			return filaInvalida("obligado", o.NIF, err)
		}
		if err := q.RestaurarObligado(ctx, consultas.RestaurarObligadoParams{ID: id, Territorio: o.Territorio, Nif: o.NIF, Nombre: o.Nombre,
			Apellido1: o.Apellido1, Apellido2: o.Apellido2, Regimen: o.Regimen, CreadoEl: creado}); err != nil {
			return fmt.Errorf("obligado %s: %w", o.NIF, err)
		}
	}
	for _, i := range c.identidades {
		id, creado, err := idEInstante(i.ID, i.CreadoEl)
		if err != nil {
			return filaInvalida("identidad", i.Proveedor, err)
		}
		usuarioID, err := uuid.Parse(i.UsuarioID)
		if err != nil {
			return filaInvalida("identidad", i.Proveedor, err)
		}
		if err := q.RestaurarIdentidad(ctx, consultas.RestaurarIdentidadParams{ID: id, UsuarioID: usuarioID, Proveedor: i.Proveedor, Sujeto: i.Sujeto,
			CreadoEl: creado}); err != nil {
			return fmt.Errorf("identidad de %s: %w", i.Proveedor, err)
		}
	}
	for _, p := range c.pertenencias {
		usuarioID, desde, err := idEInstante(p.UsuarioID, p.Desde)
		if err != nil {
			return filaInvalida("pertenencia", p.Rol, err)
		}
		obligadoID, err := uuid.Parse(p.ObligadoID)
		if err != nil {
			return filaInvalida("pertenencia", p.Rol, err)
		}
		if err := q.RestaurarPertenencia(ctx, consultas.RestaurarPertenenciaParams{UsuarioID: usuarioID, ObligadoID: obligadoID, Rol: p.Rol, Desde: desde}); err != nil {
			return fmt.Errorf("pertenencia %s: %w", p.Rol, err)
		}
	}
	for _, s := range c.secretos {
		obligadoID, actualizado, err := idEInstante(s.ObligadoID, s.ActualizadoEl)
		if err != nil || !json.Valid(s.Metadatos) {
			return filaInvalida("secreto", s.Clase, errors.Join(err, errors.New("metadatos")))
		}
		nonce, cifrado, err := secretos.Cifrar(claveSecretos, s.Valor)
		if err != nil {
			return fmt.Errorf("cifrar el secreto %s con la clave de esta instalación: %w", s.Clase, err)
		}
		if err := q.RestaurarSecreto(ctx, consultas.RestaurarSecretoParams{ObligadoID: obligadoID, Clase: s.Clase, Nonce: nonce, Cifrado: cifrado,
			Metadatos: s.Metadatos, ActualizadoEl: actualizado}); err != nil {
			return fmt.Errorf("secreto %s: %w", s.Clase, err)
		}
	}
	for _, f := range c.ficheros {
		id, actualizado, err := idEInstante(f.ID, f.ActualizadoEl)
		if err != nil {
			return filaInvalida("fichero", f.Ruta, err)
		}
		obligadoID, err := uuid.Parse(f.ObligadoID)
		if err != nil {
			return filaInvalida("fichero", f.Ruta, err)
		}
		if err := q.RestaurarFichero(ctx, consultas.RestaurarFicheroParams{ID: id, ObligadoID: obligadoID, Ruta: f.Ruta, Clase: f.Clase, Sha256: f.SHA256,
			Bytes: f.Bytes, Tipo: f.Tipo, ClaveObjeto: f.ClaveObjeto, ActualizadoEl: actualizado}); err != nil {
			return fmt.Errorf("fichero %s: %w", f.Ruta, err)
		}
	}
	for _, t := range c.tratamientos {
		obligadoID, err := uuid.Parse(t.ObligadoID)
		if err != nil || !json.Valid(t.Historial) {
			return filaInvalida("tratamiento", t.Clave, errors.Join(err, errors.New("historial")))
		}
		fecha, err := fechaDe(t.ActualizadoEl)
		if err != nil {
			return filaInvalida("tratamiento", t.Clave, err)
		}
		if err := q.InsertarTratamiento(ctx, consultas.InsertarTratamientoParams{ObligadoID: obligadoID, Objeto: t.Objeto, Clave: t.Clave, Huella: t.Huella,
			Estado: t.Estado, Nota: t.Nota, ActualizadoEl: fecha, Historial: t.Historial}); err != nil {
			return fmt.Errorf("tratamiento %s: %w", t.Clave, err)
		}
	}
	for _, r := range c.reglas {
		obligadoID, err := uuid.Parse(r.ObligadoID)
		if err != nil || !json.Valid(r.Excepciones) || !json.Valid(r.Fuentes) {
			return filaInvalida("regla", r.ID, errors.Join(err, errors.New("excepciones o fuentes")))
		}
		importe, err := bd.Numero(r.Importe)
		if err != nil {
			return filaInvalida("regla", r.ID, err)
		}
		if err := q.InsertarRegla(ctx, consultas.InsertarReglaParams{ObligadoID: obligadoID, ID: r.ID, Descripcion: r.Descripcion, Subcapitulo: r.Subcapitulo,
			Epigrafe: r.Epigrafe, Concepto: r.Concepto, Importe: importe, Periodicidad: r.Periodicidad, Dia: r.Dia, PrimerMes: r.PrimerMes,
			UltimoMes: textoDe(r.UltimoMes), Excepciones: r.Excepciones, Fuentes: r.Fuentes}); err != nil {
			return fmt.Errorf("regla %s: %w", r.ID, err)
		}
	}
	for _, k := range c.confirmaciones {
		obligadoID, err := uuid.Parse(k.ObligadoID)
		if err != nil {
			return filaInvalida("confirmación", k.ID, err)
		}
		fecha, err := fechaDe(&k.Fecha)
		if err != nil || !fecha.Valid {
			return filaInvalida("confirmación", k.ID, errors.Join(err, errors.New("fecha")))
		}
		if err := q.InsertarConfirmacion(ctx, consultas.InsertarConfirmacionParams{ObligadoID: obligadoID, Fecha: fecha, ID: k.ID, Hecho: k.Hecho,
			Origen: k.Origen}); err != nil {
			return fmt.Errorf("confirmación %s: %w", k.ID, err)
		}
	}
	return nil
}

func filaInvalida(tabla, clave string, err error) error {
	return fmt.Errorf("%w: %s %s no válido: %v", ErrNoEsCopia, tabla, clave, err)
}

func idEInstante(id, instante string) (uuid.UUID, pgtype.Timestamptz, error) {
	valor, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, pgtype.Timestamptz{}, err
	}
	momento, err := time.Parse(time.RFC3339Nano, instante)
	if err != nil {
		return uuid.UUID{}, pgtype.Timestamptz{}, err
	}
	return valor, pgtype.Timestamptz{Time: momento, Valid: true}, nil
}

func textoDe(valor *string) pgtype.Text {
	if valor == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *valor, Valid: true}
}

func fechaDe(valor *string) (pgtype.Date, error) {
	if valor == nil {
		return pgtype.Date{}, nil
	}
	fecha, err := time.Parse(time.DateOnly, *valor)
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: fecha, Valid: true}, nil
}
