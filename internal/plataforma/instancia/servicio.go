package instancia

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/secretos"
)

// Almacen es lo que la instancia necesita del almacén de objetos.
type Almacen interface {
	Guardar(ctx context.Context, clave string, r io.Reader, bytes int64, tipo string) error
	Abrir(ctx context.Context, clave string) (io.ReadCloser, error)
	Existe(ctx context.Context, clave string) (bool, error)
	Comprobar(ctx context.Context) error
}

// ErrOriginal es el rechazo de la base a sustituir o dar de baja un original registrado: un original no se modifica
// ni se borra.
var ErrOriginal = errors.New("un original registrado no se sustituye ni se da de baja")

// Servicio mueve el árbol de un obligado entre disco, base de datos y almacén.
type Servicio struct {
	BD            *bd.BD
	Objetos       Almacen
	ClaveSecretos []byte
}

// Resumen cuenta lo que hizo una sincronización o una materialización.
type Resumen struct {
	Ficheros     int
	Subidos      int
	Bajados      int
	Borrados     int
	EnCuarentena int
	Bytes        int64
	Decisiones   Decisiones
	Conocidos    map[string]string
}

func (r Resumen) String() string {
	return fmt.Sprintf("%d ficheros; %d subidos, %d bajados, %d dados de baja, %d en cuarentena; %d tratamientos, %d reglas, %d confirmaciones",
		r.Ficheros, r.Subidos, r.Bajados, r.Borrados, r.EnCuarentena, len(r.Decisiones.Tratamientos), len(r.Decisiones.Reglas), len(r.Decisiones.Confirmaciones))
}

// Sincronizar lleva el árbol de raiz a la base y al almacén: sube lo nuevo o cambiado, da de baja lo desaparecido y
// proyecta las decisiones del titular a sus tablas. Da de baja todo lo registrado que falte en el árbol: es la carga
// de una instancia; un servidor en marcha usa SincronizarConocidos.
func (s *Servicio) Sincronizar(ctx context.Context, obligado uuid.UUID, raiz string) (Resumen, error) {
	return s.SincronizarConocidos(ctx, obligado, raiz, nil)
}

// SincronizarConocidos sincroniza el árbol pero solo da de baja los ficheros de conocidos (ruta → huella, lo que el
// árbol tenía la última vez) que hayan desaparecido: lo registrado por otro camino mientras tanto no se toca. Con
// conocidos vacío no se da de baja nada. Un árbol sin ficheros nunca da de baja.
func (s *Servicio) SincronizarConocidos(ctx context.Context, obligado uuid.UUID, raiz string, conocidos map[string]string) (Resumen, error) {
	var resumen Resumen
	local, err := Recorrer(raiz)
	if err != nil {
		return resumen, err
	}
	resumen.Ficheros = len(local)
	registered, err := s.registrados(ctx, obligado)
	if err != nil {
		return resumen, err
	}
	subir, borrar := Diferencias(local, registered)
	subir, err = ordenarPunteroConfiguracion(raiz, subir)
	if err != nil {
		return resumen, err
	}
	if conocidos != nil {
		var kept []string
		for _, ruta := range borrar {
			if _, ok := conocidos[ruta]; ok {
				kept = append(kept, ruta)
			}
		}
		borrar = kept
	}
	if len(local) == 0 && len(borrar) > 0 {
		return resumen, fmt.Errorf("el árbol %s está vacío y hay %d ficheros registrados: no se da de baja nada", raiz, len(borrar))
	}
	for _, entry := range subir {
		if entry.Ruta == configuracionfiscal.Ruta {
			continue
		}
		if err := s.subir(ctx, obligado, raiz, entry); err != nil {
			return resumen, fmt.Errorf("%s: %w", entry.Ruta, err)
		}
		resumen.Subidos++
		resumen.Bytes += entry.Bytes
	}
	for _, ruta := range borrar {
		n, err := s.BD.Consultas.BorrarFichero(ctx, consultas.BorrarFicheroParams{ObligadoID: obligado, Ruta: ruta})
		if err != nil {
			return resumen, err
		}
		if n == 0 {
			return resumen, fmt.Errorf("%s falta en el árbol: %w", ruta, ErrOriginal)
		}
		resumen.Borrados++
	}
	if len(subir) > 0 && subir[len(subir)-1].Ruta == configuracionfiscal.Ruta {
		entry := subir[len(subir)-1]
		if err := s.subir(ctx, obligado, raiz, entry); err != nil {
			return resumen, fmt.Errorf("%s: %w", entry.Ruta, err)
		}
		resumen.Subidos++
		resumen.Bytes += entry.Bytes
	}
	resumen.Decisiones, err = s.ProyectarDecisiones(ctx, obligado, raiz)
	resumen.Conocidos = make(map[string]string, len(local))
	for _, entry := range local {
		resumen.Conocidos[entry.Ruta] = entry.SHA256
	}
	return resumen, err
}

func (s *Servicio) registrados(ctx context.Context, obligado uuid.UUID) (map[string]string, error) {
	rows, err := s.BD.Consultas.FicherosDeObligado(ctx, obligado)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(rows))
	for _, row := range rows {
		result[row.Ruta] = row.Sha256
	}
	return result, nil
}

func (s *Servicio) subir(ctx context.Context, obligado uuid.UUID, raiz string, entry Entrada) error {
	key := ClaveObjeto(obligado.String(), entry.SHA256)
	exists, err := s.Objetos.Existe(ctx, key)
	if err != nil {
		return err
	}
	if !exists {
		file, err := os.Open(filepath.Join(raiz, filepath.FromSlash(entry.Ruta)))
		if err != nil {
			return err
		}
		err = s.Objetos.Guardar(ctx, key, file, entry.Bytes, TipoDe(entry.Ruta))
		file.Close()
		if err != nil {
			return err
		}
	}
	_, err = s.BD.Consultas.GuardarFichero(ctx, consultas.GuardarFicheroParams{ID: bd.NuevoID(), ObligadoID: obligado, Ruta: entry.Ruta,
		Clase: entry.Clase, Sha256: entry.SHA256, Bytes: entry.Bytes, Tipo: TipoDe(entry.Ruta), ClaveObjeto: key})
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("tiene otro contenido que el registrado: %w", ErrOriginal)
	}
	return err
}

// ProyectarDecisiones vuelca los JSON de asistencia/ a las tablas de tratamientos, reglas y confirmaciones.
func (s *Servicio) ProyectarDecisiones(ctx context.Context, obligado uuid.UUID, raiz string) (Decisiones, error) {
	d, err := LeerDecisiones(raiz, obligado)
	if err != nil {
		return d, err
	}
	return d, s.BD.EnTransaccion(ctx, func(q *consultas.Queries) error {
		if err := q.BorrarTratamientosDeObligado(ctx, obligado); err != nil {
			return err
		}
		for _, item := range d.Tratamientos {
			if err := q.InsertarTratamiento(ctx, item); err != nil {
				return fmt.Errorf("tratamiento %s %s: %w", item.Objeto, item.Clave, err)
			}
		}
		if err := q.BorrarReglasDeObligado(ctx, obligado); err != nil {
			return err
		}
		for _, item := range d.Reglas {
			if err := q.InsertarRegla(ctx, item); err != nil {
				return fmt.Errorf("regla %s: %w", item.ID, err)
			}
		}
		if err := q.BorrarConfirmacionesDeObligado(ctx, obligado); err != nil {
			return err
		}
		for _, item := range d.Confirmaciones {
			if err := q.InsertarConfirmacion(ctx, item); err != nil {
				return fmt.Errorf("confirmación %s: %w", item.ID, err)
			}
		}
		return nil
	})
}

// SincronizarPrevio sube lo que un árbol de trabajo anterior tenga y la base no: ficheros sin registrar y ficheros
// cuya copia local es más reciente que la registrada (trabajo hecho en el árbol con el servidor parado). Lo demás lo
// resuelve Materializar, que también aparta a la cuarentena la copia distinta de un original. Nunca da de baja nada.
func (s *Servicio) SincronizarPrevio(ctx context.Context, obligado uuid.UUID, raiz string) (Resumen, error) {
	var resumen Resumen
	local, err := Recorrer(raiz)
	if err != nil {
		return resumen, err
	}
	resumen.Ficheros = len(local)
	rows, err := s.BD.Consultas.FicherosDeObligado(ctx, obligado)
	if err != nil {
		return resumen, err
	}
	registered := make(map[string]consultas.Fichero, len(rows))
	for _, row := range rows {
		registered[row.Ruta] = row
	}
	var subir []Entrada
	for _, entry := range local {
		row, ok := registered[entry.Ruta]
		if ok && row.Sha256 == entry.SHA256 {
			continue
		}
		if ok {
			info, err := os.Stat(filepath.Join(raiz, filepath.FromSlash(entry.Ruta)))
			if err != nil || !info.ModTime().After(row.ActualizadoEl.Time) {
				continue
			}
		}
		subir = append(subir, entry)
	}
	subir, err = ordenarPunteroConfiguracion(raiz, subir)
	if err != nil {
		return resumen, err
	}
	for _, entry := range subir {
		err := s.subir(ctx, obligado, raiz, entry)
		if errors.Is(err, ErrOriginal) {
			continue
		}
		if err != nil {
			return resumen, fmt.Errorf("%s: %w", entry.Ruta, err)
		}
		resumen.Subidos++
		resumen.Bytes += entry.Bytes
	}
	if resumen.Subidos > 0 {
		resumen.Decisiones, err = s.ProyectarDecisiones(ctx, obligado, raiz)
	}
	return resumen, err
}

func ordenarPunteroConfiguracion(raiz string, entradas []Entrada) ([]Entrada, error) {
	var puntero *Entrada
	ordenadas := make([]Entrada, 0, len(entradas))
	for _, entrada := range entradas {
		if entrada.Ruta == configuracionfiscal.Ruta {
			copia := entrada
			puntero = &copia
			continue
		}
		ordenadas = append(ordenadas, entrada)
	}
	if puntero == nil {
		return entradas, nil
	}
	if _, err := configuracionfiscal.Leer(raiz); err != nil {
		return nil, fmt.Errorf("validar cadena de configuración fiscal: %w", err)
	}
	return append(ordenadas, *puntero), nil
}

// Materializar deja en raiz el árbol registrado del obligado: baja lo que falta o tiene otra huella. Lo que haya en
// el árbol sin registrar, o con una huella distinta de la registrada, no se destruye: se aparta a
// <raiz>/.cuarentena/<momento>/ por si era trabajo sin sincronizar.
func (s *Servicio) Materializar(ctx context.Context, obligado uuid.UUID, raiz string) (Resumen, error) {
	var resumen Resumen
	rows, err := s.BD.Consultas.FicherosDeObligado(ctx, obligado)
	if err != nil {
		return resumen, err
	}
	resumen.Ficheros = len(rows)
	if err := os.MkdirAll(raiz, 0o700); err != nil {
		return resumen, err
	}
	quarantine := filepath.Join(raiz, ".cuarentena", time.Now().Format("2006-01-02T150405"))
	local, err := Recorrer(raiz)
	if err != nil {
		return resumen, err
	}
	present := make(map[string]string, len(local))
	for _, entry := range local {
		present[entry.Ruta] = entry.SHA256
	}
	wanted := make(map[string]bool, len(rows))
	resumen.Conocidos = make(map[string]string, len(rows))
	var pendientes []consultas.Fichero
	for _, row := range rows {
		wanted[row.Ruta] = true
		resumen.Conocidos[row.Ruta] = row.Sha256
		if present[row.Ruta] == row.Sha256 {
			continue
		}
		if present[row.Ruta] != "" {
			if err := apartar(raiz, quarantine, row.Ruta); err != nil {
				return resumen, err
			}
			resumen.EnCuarentena++
		}
		pendientes = append(pendientes, row)
	}
	grupo, grupoCtx := errgroup.WithContext(ctx)
	grupo.SetLimit(bajadasEnParalelo)
	for _, row := range pendientes {
		grupo.Go(func() error {
			if err := s.bajar(grupoCtx, raiz, row); err != nil {
				return fmt.Errorf("%s: %w", row.Ruta, err)
			}
			return nil
		})
	}
	if err := grupo.Wait(); err != nil {
		return resumen, err
	}
	for _, row := range pendientes {
		resumen.Bajados++
		resumen.Bytes += row.Bytes
	}
	for _, entry := range local {
		if !wanted[entry.Ruta] {
			if err := apartar(raiz, quarantine, entry.Ruta); err != nil {
				return resumen, err
			}
			resumen.EnCuarentena++
		}
	}
	return resumen, nil
}

// bajadasEnParalelo acota las descargas simultáneas al materializar: con el almacén lejos cada objeto tarda, y de
// uno en uno el primer acceso a un obligado con miles de ficheros no terminaba.
const bajadasEnParalelo = 16

func apartar(raiz, quarantine, ruta string) error {
	target := filepath.Join(quarantine, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	return os.Rename(filepath.Join(raiz, filepath.FromSlash(ruta)), target)
}

func (s *Servicio) bajar(ctx context.Context, raiz string, row consultas.Fichero) error {
	reader, err := s.Objetos.Abrir(ctx, row.ClaveObjeto)
	if err != nil {
		return err
	}
	defer reader.Close()
	path := filepath.Join(raiz, filepath.FromSlash(row.Ruta))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	temp := path + ".kuestor-parcial"
	file, err := os.OpenFile(temp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), reader)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil && (size != row.Bytes || hex.EncodeToString(hash.Sum(nil)) != row.Sha256) {
		err = fmt.Errorf("el objeto %s no coincide con la huella registrada (%d bytes)", row.ClaveObjeto, size)
	}
	if err != nil {
		os.Remove(temp)
		return err
	}
	return os.Rename(temp, path)
}

// Clases de secreto que guarda el producto por obligado.
const (
	SecretoCertificado = "certificado_p12"
	SecretoTitular     = "certificado_titular"
	SecretoHolded      = "holded_api_key"
	// SecretoContrasena es la contraseña del certificado, que solo se guarda si el titular lo elige (ADR 0017). No
	// se materializa en el árbol: sale de la base para usarse en memoria.
	SecretoContrasena = "certificado_contrasena"
)

// BorrarSecreto quita un secreto del obligado; no falla si no existía.
func (s *Servicio) BorrarSecreto(ctx context.Context, obligado uuid.UUID, clase string) error {
	return s.BD.Consultas.BorrarSecreto(ctx, consultas.BorrarSecretoParams{ObligadoID: obligado, Clase: clase})
}

// GuardarSecreto cifra y guarda un secreto del obligado.
func (s *Servicio) GuardarSecreto(ctx context.Context, obligado uuid.UUID, clase string, claro []byte) error {
	nonce, cifrado, err := secretos.Cifrar(s.ClaveSecretos, claro)
	if err != nil {
		return err
	}
	_, err = s.BD.Consultas.GuardarSecreto(ctx, consultas.GuardarSecretoParams{ObligadoID: obligado, Clase: clase, Nonce: nonce,
		Cifrado: cifrado, Metadatos: []byte("{}")})
	return err
}

// LeerSecreto descifra un secreto; devuelve nil sin error si no existe.
func (s *Servicio) LeerSecreto(ctx context.Context, obligado uuid.UUID, clase string) ([]byte, error) {
	row, err := s.BD.Consultas.SecretoPorClase(ctx, consultas.SecretoPorClaseParams{ObligadoID: obligado, Clase: clase})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return secretos.Descifrar(s.ClaveSecretos, row.Nonce, row.Cifrado)
}

// Secretos es lo que la cáscara necesita en disco: la carpeta del certificado y la clave de Holded.
type Secretos struct {
	DirCertificado string
	ClaveHolded    string
}

// MaterializarSecretos escribe el certificado y su titular en <raiz>/.secretos/lroe con permisos 0600 y devuelve la
// clave de Holded en memoria. Si el árbol trae un certificado subido desde el panel que no está en la base, lo guarda.
func (s *Servicio) MaterializarSecretos(ctx context.Context, obligado uuid.UUID, raiz string) (Secretos, error) {
	dir := filepath.Join(raiz, ".secretos", "lroe")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Secretos{}, err
	}
	for clase, name := range map[string]string{SecretoCertificado: "certificado.p12", SecretoTitular: "titular.json"} {
		data, err := s.LeerSecreto(ctx, obligado, clase)
		if err != nil {
			return Secretos{}, err
		}
		path := filepath.Join(dir, name)
		if data == nil {
			os.Remove(path)
			continue
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return Secretos{}, err
		}
	}
	key, err := s.LeerSecreto(ctx, obligado, SecretoHolded)
	if err != nil {
		return Secretos{}, err
	}
	return Secretos{DirCertificado: dir, ClaveHolded: strings.TrimSpace(string(key))}, nil
}

// RecogerSecretos guarda en la base lo que la cáscara haya dejado en <raiz>/.secretos/lroe (un certificado subido
// desde el panel), para que sobreviva al árbol de trabajo.
func (s *Servicio) RecogerSecretos(ctx context.Context, obligado uuid.UUID, raiz string) error {
	dir := filepath.Join(raiz, ".secretos", "lroe")
	for clase, name := range map[string]string{SecretoCertificado: "certificado.p12", SecretoTitular: "titular.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		current, err := s.LeerSecreto(ctx, obligado, clase)
		if err != nil {
			return err
		}
		if string(current) == string(data) {
			continue
		}
		if err := s.GuardarSecreto(ctx, obligado, clase, data); err != nil {
			return err
		}
	}
	return nil
}
