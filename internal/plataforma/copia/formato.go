// Package copia hace y restaura la copia de seguridad portable de una instalación de Kuestor (ADR 0022).
//
// La copia guarda las filas de la base, leídas con el contrato común de los dos motores, y los documentos del
// almacén. Va en un único fichero cifrado con una contraseña (age con scrypt), así que la misma copia se restaura en
// el servidor (PostgreSQL y S3) o en el escritorio (SQLite y carpeta). Dentro va un tar comprimido con gzip:
//
//	copia.json                manifiesto: formato, versión de origen y recuentos
//	tablas/<tabla>.jsonl      una fila por línea, con los secretos descifrados
//	objetos/<clave>           cada documento del almacén, una vez por clave
//
// Las sesiones no se copian. Los secretos viajan descifrados dentro del fichero cifrado y, al restaurar, se cifran
// con la clave de secretos del destino.
package copia

import (
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Formato es la versión del contenido de la copia. Una instalación restaura las copias de su formato o de uno
// anterior y rechaza las de uno posterior.
const Formato = 1

// MinimoContrasena es la longitud mínima, en caracteres, de la contraseña de una copia nueva.
const MinimoContrasena = 10

const (
	nombreManifiesto = "copia.json"
	carpetaTablas    = "tablas/"
	carpetaObjetos   = "objetos/"
)

var (
	// ErrContrasena indica que la contraseña no abre la copia.
	ErrContrasena = errors.New("la contraseña no abre esta copia")
	// ErrNoEsCopia indica que el fichero no es una copia de Kuestor o está dañado.
	ErrNoEsCopia = errors.New("el fichero no es una copia de Kuestor o está dañado")
	// ErrDestinoConDatos indica que la instalación de destino ya tiene usuarios u obligados.
	ErrDestinoConDatos = errors.New("la instalación de destino ya tiene datos: una copia solo se restaura en una instalación vacía")
)

// Origen de una copia.
const (
	OrigenServidor   = "servidor"
	OrigenEscritorio = "escritorio"
)

// Manifiesto describe una copia: con qué formato y desde qué versión se hizo, y cuántas filas y documentos lleva.
type Manifiesto struct {
	Formato  int            `json:"formato"`
	Kuestor  string         `json:"kuestor"`
	Origen   string         `json:"origen"`
	CreadaEl string         `json:"creada_el"`
	Tablas   map[string]int `json:"tablas"`
	Objetos  int            `json:"objetos"`
	Bytes    int64          `json:"bytes"`
}

// ValidarContrasena exige la longitud mínima a la contraseña de una copia nueva.
func ValidarContrasena(contrasena string) error {
	if utf8.RuneCountInString(contrasena) < MinimoContrasena {
		return fmt.Errorf("la contraseña de la copia necesita al menos %d caracteres", MinimoContrasena)
	}
	return nil
}

type usuario struct {
	ID             string  `json:"id"`
	Correo         string  `json:"correo"`
	Nombre         string  `json:"nombre"`
	HashContrasena *string `json:"hash_contrasena"`
	CreadoEl       string  `json:"creado_el"`
}

type identidad struct {
	ID        string `json:"id"`
	UsuarioID string `json:"usuario_id"`
	Proveedor string `json:"proveedor"`
	Sujeto    string `json:"sujeto"`
	CreadoEl  string `json:"creado_el"`
}

type obligado struct {
	ID         string `json:"id"`
	Territorio string `json:"territorio"`
	NIF        string `json:"nif"`
	Nombre     string `json:"nombre"`
	Apellido1  string `json:"apellido1"`
	Apellido2  string `json:"apellido2"`
	Regimen    string `json:"regimen"`
	CreadoEl   string `json:"creado_el"`
}

type pertenencia struct {
	UsuarioID  string `json:"usuario_id"`
	ObligadoID string `json:"obligado_id"`
	Rol        string `json:"rol"`
	Desde      string `json:"desde"`
}

type secreto struct {
	ObligadoID    string          `json:"obligado_id"`
	Clase         string          `json:"clase"`
	Valor         []byte          `json:"valor"`
	Metadatos     json.RawMessage `json:"metadatos"`
	ActualizadoEl string          `json:"actualizado_el"`
}

type fichero struct {
	ID            string `json:"id"`
	ObligadoID    string `json:"obligado_id"`
	Ruta          string `json:"ruta"`
	Clase         string `json:"clase"`
	SHA256        string `json:"sha256"`
	Bytes         int64  `json:"bytes"`
	Tipo          string `json:"tipo"`
	ClaveObjeto   string `json:"clave_objeto"`
	ActualizadoEl string `json:"actualizado_el"`
}

type tratamiento struct {
	ObligadoID    string          `json:"obligado_id"`
	Objeto        string          `json:"objeto"`
	Clave         string          `json:"clave"`
	Huella        string          `json:"huella"`
	Estado        string          `json:"estado"`
	Nota          string          `json:"nota"`
	ActualizadoEl *string         `json:"actualizado_el"`
	Historial     json.RawMessage `json:"historial"`
}

type regla struct {
	ObligadoID   string          `json:"obligado_id"`
	ID           string          `json:"id"`
	Descripcion  string          `json:"descripcion"`
	Subcapitulo  string          `json:"subcapitulo"`
	Epigrafe     string          `json:"epigrafe"`
	Concepto     string          `json:"concepto"`
	Importe      string          `json:"importe"`
	Periodicidad string          `json:"periodicidad"`
	Dia          string          `json:"dia"`
	PrimerMes    string          `json:"primer_mes"`
	UltimoMes    *string         `json:"ultimo_mes"`
	Excepciones  json.RawMessage `json:"excepciones"`
	Fuentes      json.RawMessage `json:"fuentes"`
}

type confirmacion struct {
	ObligadoID string `json:"obligado_id"`
	Fecha      string `json:"fecha"`
	ID         string `json:"id"`
	Hecho      string `json:"hecho"`
	Origen     string `json:"origen"`
}

type contenido struct {
	usuarios       []usuario
	identidades    []identidad
	obligados      []obligado
	pertenencias   []pertenencia
	secretos       []secreto
	ficheros       []fichero
	tratamientos   []tratamiento
	reglas         []regla
	confirmaciones []confirmacion
}

type tabla struct {
	nombre   string
	filas    func(*contenido) []any
	anadir   func(*contenido, []byte) error
	cantidad func(*contenido) int
}

func filasDe[T any](lista []T) []any {
	filas := make([]any, len(lista))
	for i := range lista {
		filas[i] = lista[i]
	}
	return filas
}

func anadirA[T any](lista *[]T, linea []byte) error {
	var fila T
	if err := decodificarEstricto(linea, &fila); err != nil {
		return err
	}
	*lista = append(*lista, fila)
	return nil
}

var tablas = []tabla{
	{"usuario", func(c *contenido) []any { return filasDe(c.usuarios) }, func(c *contenido, l []byte) error { return anadirA(&c.usuarios, l) }, func(c *contenido) int { return len(c.usuarios) }},
	{"identidad", func(c *contenido) []any { return filasDe(c.identidades) }, func(c *contenido, l []byte) error { return anadirA(&c.identidades, l) }, func(c *contenido) int { return len(c.identidades) }},
	{"obligado", func(c *contenido) []any { return filasDe(c.obligados) }, func(c *contenido, l []byte) error { return anadirA(&c.obligados, l) }, func(c *contenido) int { return len(c.obligados) }},
	{"pertenencia", func(c *contenido) []any { return filasDe(c.pertenencias) }, func(c *contenido, l []byte) error { return anadirA(&c.pertenencias, l) }, func(c *contenido) int { return len(c.pertenencias) }},
	{"secreto", func(c *contenido) []any { return filasDe(c.secretos) }, func(c *contenido, l []byte) error { return anadirA(&c.secretos, l) }, func(c *contenido) int { return len(c.secretos) }},
	{"fichero", func(c *contenido) []any { return filasDe(c.ficheros) }, func(c *contenido, l []byte) error { return anadirA(&c.ficheros, l) }, func(c *contenido) int { return len(c.ficheros) }},
	{"tratamiento", func(c *contenido) []any { return filasDe(c.tratamientos) }, func(c *contenido, l []byte) error { return anadirA(&c.tratamientos, l) }, func(c *contenido) int { return len(c.tratamientos) }},
	{"regla_recurrente", func(c *contenido) []any { return filasDe(c.reglas) }, func(c *contenido, l []byte) error { return anadirA(&c.reglas, l) }, func(c *contenido) int { return len(c.reglas) }},
	{"confirmacion", func(c *contenido) []any { return filasDe(c.confirmaciones) }, func(c *contenido, l []byte) error { return anadirA(&c.confirmaciones, l) }, func(c *contenido) int { return len(c.confirmaciones) }},
}
