package copia

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"filippo.io/age"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/secretos"
	"github.com/Zetesis-Labs/kuestor/internal/version"
)

// Instalacion es lo que una copia lee o escribe: la base, el almacén de documentos y la clave con que la base cifra
// los secretos.
type Instalacion struct {
	BD            *bd.BD
	Objetos       Almacen
	ClaveSecretos []byte
}

// Almacen es la parte del almacén de documentos que usa una copia: S3 o una carpeta.
type Almacen interface {
	Guardar(ctx context.Context, clave string, r io.Reader, bytes int64, tipo string) error
	Abrir(ctx context.Context, clave string) (io.ReadCloser, error)
}

// Crear escribe en destino la copia cifrada de toda la instalación. Las filas salen de una foto fija de la base; un
// documento que no esté en el almacén o no coincida con su huella hace fallar la copia.
func Crear(ctx context.Context, inst Instalacion, destino io.Writer, contrasena, origen string, ahora time.Time) (Manifiesto, error) {
	if err := ValidarContrasena(contrasena); err != nil {
		return Manifiesto{}, err
	}
	var datos contenido
	if err := inst.BD.EnLectura(ctx, func(q consultas.Queries) error {
		var err error
		datos, err = leer(ctx, q, inst.ClaveSecretos)
		return err
	}); err != nil {
		return Manifiesto{}, fmt.Errorf("leer la base: %w", err)
	}
	documentos, err := documentosDe(datos.ficheros)
	if err != nil {
		return Manifiesto{}, err
	}
	manifiesto := Manifiesto{Formato: Formato, Kuestor: version.Kuestor, Origen: origen, CreadaEl: ahora.UTC().Format(time.RFC3339),
		Tablas: map[string]int{}, Objetos: len(documentos)}
	for _, t := range tablas {
		manifiesto.Tablas[t.nombre] = t.cantidad(&datos)
	}
	for _, d := range documentos {
		manifiesto.Bytes += d.bytes
	}

	receptor, err := age.NewScryptRecipient(contrasena)
	if err != nil {
		return Manifiesto{}, err
	}
	if factorTrabajo > 0 {
		receptor.SetWorkFactor(factorTrabajo)
	}
	cifrado, err := age.Encrypt(destino, receptor)
	if err != nil {
		return Manifiesto{}, err
	}
	comprimido, err := gzip.NewWriterLevel(cifrado, gzip.BestSpeed)
	if err != nil {
		return Manifiesto{}, err
	}
	archivo := tar.NewWriter(comprimido)
	contenidoManifiesto, err := json.MarshalIndent(manifiesto, "", "  ")
	if err != nil {
		return Manifiesto{}, err
	}
	if err := escribirEntrada(archivo, nombreManifiesto, contenidoManifiesto, ahora); err != nil {
		return Manifiesto{}, err
	}
	for _, t := range tablas {
		var lineas bytes.Buffer
		codificador := json.NewEncoder(&lineas)
		codificador.SetEscapeHTML(false)
		for _, fila := range t.filas(&datos) {
			if err := codificador.Encode(fila); err != nil {
				return Manifiesto{}, fmt.Errorf("codificar la tabla %s: %w", t.nombre, err)
			}
		}
		if err := escribirEntrada(archivo, carpetaTablas+t.nombre+".jsonl", lineas.Bytes(), ahora); err != nil {
			return Manifiesto{}, err
		}
	}
	for _, d := range documentos {
		if err := copiarDocumento(ctx, archivo, inst.Objetos, d, ahora); err != nil {
			return Manifiesto{}, err
		}
	}
	if err := archivo.Close(); err != nil {
		return Manifiesto{}, err
	}
	if err := comprimido.Close(); err != nil {
		return Manifiesto{}, err
	}
	if err := cifrado.Close(); err != nil {
		return Manifiesto{}, err
	}
	return manifiesto, nil
}

// CrearFichero escribe la copia en ruta con permisos 0600. Mientras se escribe vive en un temporal de la misma
// carpeta, así que una copia a medias nunca ocupa el nombre final.
func CrearFichero(ctx context.Context, inst Instalacion, ruta, contrasena, origen string, ahora time.Time) (Manifiesto, error) {
	temporal, err := os.CreateTemp(filepath.Dir(ruta), PrefijoTemporal+"*")
	if err != nil {
		return Manifiesto{}, fmt.Errorf("preparar la copia en %s: %w", filepath.Dir(ruta), err)
	}
	defer os.Remove(temporal.Name())
	manifiesto, err := Crear(ctx, inst, temporal, contrasena, origen, ahora)
	if err == nil {
		err = temporal.Sync()
	}
	if cierre := temporal.Close(); err == nil {
		err = cierre
	}
	if err == nil {
		err = os.Chmod(temporal.Name(), 0o600)
	}
	if err == nil {
		err = os.Rename(temporal.Name(), ruta)
	}
	if err != nil {
		return Manifiesto{}, err
	}
	return manifiesto, nil
}

var factorTrabajo int

// PrefijoTemporal es el comienzo del nombre de una copia que todavía se está escribiendo.
const PrefijoTemporal = ".copia-kuestor-"

func escribirEntrada(archivo *tar.Writer, nombre string, datos []byte, ahora time.Time) error {
	if err := archivo.WriteHeader(&tar.Header{Name: nombre, Mode: 0o600, Size: int64(len(datos)), ModTime: ahora.UTC(), Format: tar.FormatPAX}); err != nil {
		return err
	}
	_, err := archivo.Write(datos)
	return err
}

type documento struct {
	clave  string
	sha256 string
	bytes  int64
	tipo   string
	ruta   string
}

func documentosDe(ficheros []fichero) ([]documento, error) {
	porClave := map[string]documento{}
	for _, f := range ficheros {
		if otro, ok := porClave[f.ClaveObjeto]; ok {
			if otro.sha256 != f.SHA256 || otro.bytes != f.Bytes {
				return nil, fmt.Errorf("%s y %s comparten el documento %s con huellas distintas", otro.ruta, f.Ruta, f.ClaveObjeto)
			}
			continue
		}
		porClave[f.ClaveObjeto] = documento{clave: f.ClaveObjeto, sha256: f.SHA256, bytes: f.Bytes, tipo: f.Tipo, ruta: f.Ruta}
	}
	lista := make([]documento, 0, len(porClave))
	for _, d := range porClave {
		lista = append(lista, d)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].clave < lista[j].clave })
	return lista, nil
}

func copiarDocumento(ctx context.Context, archivo *tar.Writer, almacen Almacen, d documento, ahora time.Time) error {
	lector, err := almacen.Abrir(ctx, d.clave)
	if err != nil {
		return fmt.Errorf("abrir %s en el almacén (%s): %w", d.ruta, d.clave, err)
	}
	defer lector.Close()
	if err := archivo.WriteHeader(&tar.Header{Name: carpetaObjetos + d.clave, Mode: 0o600, Size: d.bytes, ModTime: ahora.UTC(), Format: tar.FormatPAX}); err != nil {
		return err
	}
	huella := sha256.New()
	copiados, err := io.Copy(archivo, io.TeeReader(io.LimitReader(lector, d.bytes+1), huella))
	if err != nil {
		return fmt.Errorf("copiar %s (%s): %w", d.ruta, d.clave, err)
	}
	if copiados != d.bytes || hex.EncodeToString(huella.Sum(nil)) != d.sha256 {
		return fmt.Errorf("el documento %s (%s) del almacén no coincide con lo registrado: %d bytes de %d o huella distinta", d.ruta, d.clave, copiados, d.bytes)
	}
	return nil
}

func leer(ctx context.Context, q consultas.Queries, claveSecretos []byte) (contenido, error) {
	var c contenido
	usuarios, err := q.ListarUsuarios(ctx)
	if err != nil {
		return c, err
	}
	for _, u := range usuarios {
		c.usuarios = append(c.usuarios, usuario{ID: u.ID.String(), Correo: u.Correo, Nombre: u.Nombre, HashContrasena: textoOpcional(u.HashContrasena),
			CreadoEl: instante(u.CreadoEl)})
	}
	identidades, err := q.ListarIdentidades(ctx)
	if err != nil {
		return c, err
	}
	for _, i := range identidades {
		c.identidades = append(c.identidades, identidad{ID: i.ID.String(), UsuarioID: i.UsuarioID.String(), Proveedor: i.Proveedor, Sujeto: i.Sujeto,
			CreadoEl: instante(i.CreadoEl)})
	}
	obligados, err := q.ListarObligados(ctx)
	if err != nil {
		return c, err
	}
	sort.Slice(obligados, func(i, j int) bool { return obligados[i].ID.String() < obligados[j].ID.String() })
	for _, o := range obligados {
		c.obligados = append(c.obligados, obligado{ID: o.ID.String(), Territorio: o.Territorio, NIF: o.Nif, Nombre: o.Nombre, Apellido1: o.Apellido1,
			Apellido2: o.Apellido2, Regimen: o.Regimen, CreadoEl: instante(o.CreadoEl)})
	}
	pertenencias, err := q.ListarPertenencias(ctx)
	if err != nil {
		return c, err
	}
	for _, p := range pertenencias {
		c.pertenencias = append(c.pertenencias, pertenencia{UsuarioID: p.UsuarioID.String(), ObligadoID: p.ObligadoID.String(), Rol: p.Rol,
			Desde: instante(p.Desde)})
	}
	for _, o := range obligados {
		if err := leerObligado(ctx, q, o, claveSecretos, &c); err != nil {
			return c, fmt.Errorf("obligado %s: %w", o.Nif, err)
		}
	}
	return c, nil
}

func leerObligado(ctx context.Context, q consultas.Queries, o consultas.Obligado, claveSecretos []byte, c *contenido) error {
	secretosDe, err := q.SecretosDeObligado(ctx, o.ID)
	if err != nil {
		return err
	}
	for _, s := range secretosDe {
		claro, err := secretos.Descifrar(claveSecretos, s.Nonce, s.Cifrado)
		if err != nil {
			return fmt.Errorf("secreto %s: %w (¿es la clave de secretos de esta instalación?)", s.Clase, err)
		}
		c.secretos = append(c.secretos, secreto{ObligadoID: o.ID.String(), Clase: s.Clase, Valor: claro, Metadatos: jsonCrudo(s.Metadatos, "{}"),
			ActualizadoEl: instante(s.ActualizadoEl)})
	}
	ficheros, err := q.FicherosDeObligado(ctx, o.ID)
	if err != nil {
		return err
	}
	for _, f := range ficheros {
		c.ficheros = append(c.ficheros, fichero{ID: f.ID.String(), ObligadoID: o.ID.String(), Ruta: f.Ruta, Clase: f.Clase, SHA256: f.Sha256, Bytes: f.Bytes,
			Tipo: f.Tipo, ClaveObjeto: f.ClaveObjeto, ActualizadoEl: instante(f.ActualizadoEl)})
	}
	tratamientos, err := q.ListarTratamientos(ctx, o.ID)
	if err != nil {
		return err
	}
	for _, t := range tratamientos {
		c.tratamientos = append(c.tratamientos, tratamiento{ObligadoID: o.ID.String(), Objeto: t.Objeto, Clave: t.Clave, Huella: t.Huella, Estado: t.Estado,
			Nota: t.Nota, ActualizadoEl: fechaOpcional(t.ActualizadoEl), Historial: jsonCrudo(t.Historial, "[]")})
	}
	reglas, err := q.ListarReglas(ctx, o.ID)
	if err != nil {
		return err
	}
	for _, r := range reglas {
		importe := bd.Texto(r.Importe)
		if importe == "" {
			return fmt.Errorf("la regla %s tiene un importe no válido", r.ID)
		}
		c.reglas = append(c.reglas, regla{ObligadoID: o.ID.String(), ID: r.ID, Descripcion: r.Descripcion, Subcapitulo: r.Subcapitulo, Epigrafe: r.Epigrafe,
			Concepto: r.Concepto, Importe: importe, Periodicidad: r.Periodicidad, Dia: r.Dia, PrimerMes: r.PrimerMes, UltimoMes: textoOpcional(r.UltimoMes),
			Excepciones: jsonCrudo(r.Excepciones, "{}"), Fuentes: jsonCrudo(r.Fuentes, "[]")})
	}
	confirmaciones, err := q.ListarConfirmaciones(ctx, o.ID)
	if err != nil {
		return err
	}
	for _, k := range confirmaciones {
		c.confirmaciones = append(c.confirmaciones, confirmacion{ObligadoID: o.ID.String(), Fecha: k.Fecha.Time.Format(time.DateOnly), ID: k.ID,
			Hecho: k.Hecho, Origen: k.Origen})
	}
	return nil
}

func instante(t pgtype.Timestamptz) string { return t.Time.UTC().Format(time.RFC3339Nano) }

func textoOpcional(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func fechaOpcional(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	texto := d.Time.Format(time.DateOnly)
	return &texto
}

func jsonCrudo(datos []byte, vacio string) json.RawMessage {
	if len(bytes.TrimSpace(datos)) == 0 {
		return json.RawMessage(vacio)
	}
	return json.RawMessage(datos)
}
