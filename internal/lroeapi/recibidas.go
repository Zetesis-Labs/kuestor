package lroeapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

const CarpetaRecibidas = "originales/facturas-recibidas"
const ficheroRecibidas = "asistencia/facturas-recibidas.json"

var ErrConflictoRecibida = errors.New("conflicto de factura recibida")
var ErrRecibidaInvalida = errors.New("factura recibida no válida")
var muRecibidas sync.Mutex

// DocumentoRecibido fija el original en la ficha inmutable del expediente.
type DocumentoRecibido struct {
	Ruta   string `json:"ruta"`
	SHA256 string `json:"sha256"`
}

// SolicitudRecibida contiene la decisión editable del titular antes de preparar el alta.
type SolicitudRecibida struct {
	Ruta      string               `json:"ruta"`
	SHA256    string               `json:"sha256"`
	Revision  string               `json:"revision"`
	Ejercicio string               `json:"ejercicio"`
	Factura   lroe.FacturaRecibida `json:"factura"`
}

// FacturaEntrada reúne el PDF, su decisión y, si existe, el expediente preparado.
type FacturaEntrada struct {
	Ruta       string                `json:"ruta"`
	SHA256     string                `json:"sha256"`
	Revision   string                `json:"revision"`
	Ejercicio  string                `json:"ejercicio"`
	Factura    *lroe.FacturaRecibida `json:"factura"`
	Expediente string                `json:"expediente"`
	Estado     string                `json:"estado"`
	Clave      string                `json:"clave"`
}

type archivoRecibidas struct {
	Version  int                 `json:"version"`
	Facturas []SolicitudRecibida `json:"facturas"`
}

func validarPDF(root, ruta, esperada string) (string, error) {
	ruta = filepath.ToSlash(ruta)
	if !strings.HasPrefix(ruta, CarpetaRecibidas+"/") || strings.Contains(ruta, "\\") ||
		filepath.Clean(ruta) != ruta || strings.Contains(ruta, "/../") || strings.Contains(ruta, "/./") || !strings.EqualFold(filepath.Ext(ruta), ".pdf") {
		return "", fmt.Errorf("%w: ruta de PDF fuera de %s", ErrRecibidaInvalida, CarpetaRecibidas)
	}
	data, err := leerSinEnlaces(root, ruta)
	if err != nil {
		return "", err
	}
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return "", fmt.Errorf("%w: %s no es un PDF", ErrRecibidaInvalida, ruta)
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	if esperada != "" && sha != esperada {
		return "", fmt.Errorf("%w: la huella del PDF %s ha cambiado", ErrConflictoRecibida, ruta)
	}
	return sha, nil
}

func leerSinEnlaces(root, ruta string) ([]byte, error) {
	path := root
	for _, parte := range strings.Split(ruta, "/") {
		path = filepath.Join(path, parte)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: no se admite un enlace simbólico en %s", ErrRecibidaInvalida, ruta)
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s no es un fichero regular", ErrRecibidaInvalida, ruta)
	}
	return os.ReadFile(path)
}

func leerRecibidas(root string) (archivoRecibidas, error) {
	var a archivoRecibidas
	err := archivos.ReadJSON(filepath.Join(root, ficheroRecibidas), &a)
	if errors.Is(err, os.ErrNotExist) {
		return archivoRecibidas{Version: 1, Facturas: []SolicitudRecibida{}}, nil
	}
	return a, err
}

func revisionRecibida(s SolicitudRecibida) string {
	s.Revision = ""
	data, _ := json.Marshal(s)
	return archivos.DigestBytes(data)
}

func escribirRecibidas(root string, a archivoRecibidas) error {
	path := filepath.Join(root, ficheroRecibidas)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".facturas-recibidas-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	data, err := json.Marshal(a)
	if err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func entradaDe(s SolicitudRecibida) FacturaEntrada {
	f := s.Factura
	return FacturaEntrada{Ruta: s.Ruta, SHA256: s.SHA256, Revision: revisionRecibida(s), Ejercicio: s.Ejercicio, Factura: &f, Estado: "borrador"}
}

// ListarRecibidas enumera los PDF originales y combina borradores con expedientes ya preparados.
func ListarRecibidas(root string) ([]FacturaEntrada, error) {
	muRecibidas.Lock()
	defer muRecibidas.Unlock()
	a, err := leerRecibidas(root)
	if err != nil {
		return nil, err
	}
	porRuta := map[string]FacturaEntrada{}
	hayBorrador := map[string]bool{}
	for _, s := range a.Facturas {
		porRuta[s.Ruta] = entradaDe(s)
		hayBorrador[s.Ruta] = true
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return nil, err
	}
	for _, e := range expedientes {
		if e.Documento == nil {
			continue
		}
		entrada := porRuta[e.Documento.Ruta]
		if entrada.Expediente != "" && entrada.Estado != "retirado" && e.Estado == "retirado" {
			continue
		}
		if e.Estado == "retirado" && hayBorrador[e.Documento.Ruta] {
			entrada.Expediente, entrada.Estado = e.Carpeta(), e.Estado
			if len(e.Registros) == 1 {
				entrada.Clave = e.Registros[0].Clave
			}
			porRuta[e.Documento.Ruta] = entrada
			continue
		}
		entrada.Ruta, entrada.SHA256 = e.Documento.Ruta, e.Documento.SHA256
		entrada.Expediente, entrada.Estado, entrada.Ejercicio = e.Carpeta(), e.Estado, e.Ejercicio
		if e.FacturaRecibida != nil {
			entrada.Factura = e.FacturaRecibida
			entrada.Revision = revisionRecibida(SolicitudRecibida{Ruta: entrada.Ruta, SHA256: entrada.SHA256, Ejercicio: e.Ejercicio, Factura: *e.FacturaRecibida})
		}
		if len(e.Registros) == 1 {
			entrada.Clave = e.Registros[0].Clave
		}
		porRuta[entrada.Ruta] = entrada
	}
	base := filepath.Join(root, filepath.FromSlash(CarpetaRecibidas))
	err = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: enlace simbólico en %s", ErrRecibidaInvalida, path)
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".pdf") {
			return nil
		}
		ruta, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		ruta = filepath.ToSlash(ruta)
		sha, err := validarPDF(root, ruta, "")
		if err != nil {
			return err
		}
		entrada := porRuta[ruta]
		entrada.Ruta = ruta
		if entrada.SHA256 != "" && entrada.SHA256 != sha {
			entrada.Estado = "documento_alterado"
		}
		if entrada.SHA256 == "" {
			entrada.SHA256 = sha
		}
		if entrada.Estado == "" {
			entrada.Estado = "nuevo"
		}
		porRuta[ruta] = entrada
		return nil
	})
	if err != nil {
		return nil, err
	}
	rutas := make([]string, 0, len(porRuta))
	for ruta := range porRuta {
		rutas = append(rutas, ruta)
	}
	slices.Sort(rutas)
	result := make([]FacturaEntrada, 0, len(rutas))
	for _, ruta := range rutas {
		result = append(result, porRuta[ruta])
	}
	return result, nil
}

// GuardarRecibida guarda el borrador incompleto si la revisión del cliente aún es vigente.
func GuardarRecibida(root string, solicitud SolicitudRecibida) (FacturaEntrada, error) {
	muRecibidas.Lock()
	defer muRecibidas.Unlock()
	if _, err := validarPDF(root, solicitud.Ruta, solicitud.SHA256); err != nil {
		return FacturaEntrada{}, err
	}
	if solicitud.SHA256 == "" {
		return FacturaEntrada{}, fmt.Errorf("%w: falta la huella del PDF", ErrRecibidaInvalida)
	}
	if solicitud.Ejercicio != "" && !anyo.MatchString(solicitud.Ejercicio) {
		return FacturaEntrada{}, fmt.Errorf("%w: ejercicio de cuatro cifras", ErrRecibidaInvalida)
	}
	a, err := leerRecibidas(root)
	if err != nil {
		return FacturaEntrada{}, err
	}
	i := slices.IndexFunc(a.Facturas, func(s SolicitudRecibida) bool { return s.Ruta == solicitud.Ruta })
	if i >= 0 && a.Facturas[i].SHA256 != solicitud.SHA256 {
		return FacturaEntrada{}, fmt.Errorf("%w: la huella original de %s es distinta", ErrConflictoRecibida, solicitud.Ruta)
	}
	actual := ""
	if i >= 0 {
		actual = revisionRecibida(a.Facturas[i])
	}
	if solicitud.Revision != actual {
		return FacturaEntrada{}, fmt.Errorf("%w: revisión antigua de %s", ErrConflictoRecibida, solicitud.Ruta)
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return FacturaEntrada{}, err
	}
	for _, e := range expedientes {
		if e.Documento != nil && e.Documento.Ruta == solicitud.Ruta && e.Documento.SHA256 != solicitud.SHA256 {
			return FacturaEntrada{}, fmt.Errorf("%w: la huella del expediente no coincide con %s", ErrConflictoRecibida, solicitud.Ruta)
		}
		if e.Documento != nil && e.Documento.Ruta == solicitud.Ruta && e.Estado != "retirado" {
			return FacturaEntrada{}, fmt.Errorf("%w: %s ya tiene expediente; retíralo antes de cambiarla", ErrConflictoRecibida, solicitud.Ruta)
		}
	}
	solicitud.Revision = ""
	if i >= 0 {
		a.Facturas[i] = solicitud
	} else {
		a.Facturas = append(a.Facturas, solicitud)
	}
	if err := escribirRecibidas(root, a); err != nil {
		return FacturaEntrada{}, err
	}
	return entradaDe(solicitud), nil
}

// PrepararRecibida valida y prepara una única alta del 2.1 enlazada al PDF original.
func PrepararRecibida(root string, momento time.Time, obligado lroe.Obligado, solicitud SolicitudRecibida) (FacturaEntrada, error) {
	muRecibidas.Lock()
	defer muRecibidas.Unlock()
	if len(solicitud.SHA256) != 64 {
		return FacturaEntrada{}, fmt.Errorf("%w: falta la huella del PDF", ErrRecibidaInvalida)
	}
	if _, err := validarPDF(root, solicitud.Ruta, solicitud.SHA256); err != nil {
		return FacturaEntrada{}, err
	}
	a, err := leerRecibidas(root)
	if err != nil {
		return FacturaEntrada{}, err
	}
	i := slices.IndexFunc(a.Facturas, func(s SolicitudRecibida) bool { return s.Ruta == solicitud.Ruta })
	if i >= 0 && a.Facturas[i].SHA256 != solicitud.SHA256 {
		return FacturaEntrada{}, fmt.Errorf("%w: la huella original de %s es distinta", ErrConflictoRecibida, solicitud.Ruta)
	}
	if !anyo.MatchString(solicitud.Ejercicio) {
		return FacturaEntrada{}, fmt.Errorf("%w: falta el ejercicio", ErrRecibidaInvalida)
	}
	_, escritos, err := lroe.EscribirAltaGastos(obligado, solicitud.Ejercicio, []lroe.FacturaRecibida{solicitud.Factura})
	if err != nil {
		return FacturaEntrada{}, fmt.Errorf("%w: %v", ErrRecibidaInvalida, err)
	}
	clave := escritos[0].Clave
	expedientes, err := Expedientes(root)
	if err != nil {
		return FacturaEntrada{}, err
	}
	for _, e := range expedientes {
		if e.Documento != nil && e.Documento.Ruta == solicitud.Ruta && e.Documento.SHA256 != solicitud.SHA256 {
			return FacturaEntrada{}, fmt.Errorf("%w: la huella del expediente no coincide con %s", ErrConflictoRecibida, solicitud.Ruta)
		}
		if e.Documento != nil && e.Documento.Ruta == solicitud.Ruta && e.Estado != "retirado" {
			if e.Documento.SHA256 == solicitud.SHA256 && e.Ejercicio == solicitud.Ejercicio && len(e.Registros) == 1 && e.Registros[0].Clave == clave && e.PeticionSHA256 == huellaPeticion(obligado, solicitud) {
				entrada := entradaDe(solicitud)
				entrada.Expediente, entrada.Estado, entrada.Clave = e.Carpeta(), e.Estado, clave
				return entrada, nil
			}
			return FacturaEntrada{}, fmt.Errorf("%w: el PDF ya tiene un expediente distinto", ErrConflictoRecibida)
		}
		if e.Estado != "retirado" && e.Subcapitulo == lroe.Gastos.Codigo && e.Operacion == lroe.Alta {
			if e.Documento != nil && e.Documento.SHA256 == solicitud.SHA256 {
				return FacturaEntrada{}, fmt.Errorf("%w: la huella ya tiene expediente en %s", ErrConflictoRecibida, e.Carpeta())
			}
			for _, r := range e.Registros {
				if r.Clave == clave {
					return FacturaEntrada{}, fmt.Errorf("%w: la factura ya está en %s", ErrConflictoRecibida, e.Carpeta())
				}
			}
		}
	}
	actual := ""
	if i >= 0 {
		actual = revisionRecibida(a.Facturas[i])
	}
	if solicitud.Revision != actual {
		return FacturaEntrada{}, fmt.Errorf("%w: revisión antigua de %s", ErrConflictoRecibida, solicitud.Ruta)
	}
	for _, borrador := range a.Facturas {
		if borrador.Ruta == solicitud.Ruta {
			break
		}
		if borrador.SHA256 == solicitud.SHA256 {
			return FacturaEntrada{}, fmt.Errorf("%w: el mismo PDF se registró primero en %s", ErrConflictoRecibida, borrador.Ruta)
		}
	}
	if err := comprobarLibro(root, clave); err != nil {
		return FacturaEntrada{}, err
	}
	nombre := "recibida-" + solicitud.SHA256[:12]
	e, err := prepararAltaRecibida(root, momento, nombre, obligado, AltasGastos{Ejercicio: solicitud.Ejercicio, Facturas: []lroe.FacturaRecibida{solicitud.Factura}}, &DocumentoRecibido{Ruta: solicitud.Ruta, SHA256: solicitud.SHA256})
	if err != nil {
		return FacturaEntrada{}, err
	}
	solicitud.Revision = ""
	if i >= 0 {
		a.Facturas[i] = solicitud
	} else {
		a.Facturas = append(a.Facturas, solicitud)
	}
	if err := escribirRecibidas(root, a); err != nil {
		return FacturaEntrada{}, err
	}
	entrada := entradaDe(solicitud)
	entrada.Expediente, entrada.Estado, entrada.Clave = e.Carpeta(), e.Estado, clave
	return entrada, nil
}

func huellaPeticion(obligado lroe.Obligado, s SolicitudRecibida) string {
	data, _, err := lroe.EscribirAltaGastos(obligado, s.Ejercicio, []lroe.FacturaRecibida{s.Factura})
	if err != nil {
		return ""
	}
	return archivos.DigestBytes(data)
}

func comprobarLibro(root, clave string) error {
	var indice struct {
		Ejercicios []struct {
			Archivos struct {
				Lroe string `json:"lroe"`
			} `json:"archivos"`
		} `json:"ejercicios"`
	}
	err := archivos.ReadJSON(filepath.Join(root, "datos/indice.json"), &indice)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, ejercicio := range indice.Ejercicios {
		if ejercicio.Archivos.Lroe == "" {
			continue
		}
		var libro struct {
			Registros []*registros.Lroe `json:"registros"`
		}
		if err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(ejercicio.Archivos.Lroe)), &libro); err != nil {
			return err
		}
		for _, r := range libro.Registros {
			if r.Tipo != "gasto" || r.CamposOrigen == nil {
				continue
			}
			sub, _ := r.CamposOrigen.Get("Subcapítulo")
			if s, _ := sub.(string); s != "" && !strings.HasPrefix(s, lroe.Gastos.Codigo) {
				continue
			}
			get := func(k string) string { v, _ := r.CamposOrigen.Get(k); s, _ := v.(string); return s }
			if get("ID Emisor") == "" || get("Número factura") == "" {
				continue
			}
			fecha := get("Fecha expedición")
			if r.CampoFechaOrigen == "Fecha expedición" && r.Fecha != "" {
				fecha = r.Fecha
			}
			if d, parseErr := time.Parse("02/01/2006", fecha); parseErr == nil {
				fecha = d.Format(time.DateOnly)
			} else if d, parseErr := time.Parse(time.DateOnly, fecha); parseErr == nil {
				fecha = d.Format(time.DateOnly)
			} else {
				continue
			}
			identidad := strings.Join([]string{lroe.Gastos.Codigo, get("ID Emisor"), get("Serie factura"), get("Número factura"), fecha}, "|")
			if identidad == clave {
				return fmt.Errorf("%w: la factura ya está en el libro", ErrConflictoRecibida)
			}
		}
	}
	if folder, ok := latest(root); ok {
		files, _ := filepath.Glob(filepath.Join(folder, "140-*-"+lroe.Gastos.Codigo+"-p*.xml"))
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			gastos, err := lroe.LeerGastosRecibidos(data)
			if err != nil {
				return err
			}
			for _, g := range gastos {
				if g.Clave == clave {
					return fmt.Errorf("%w: la factura ya consta en la consulta del LROE", ErrConflictoRecibida)
				}
			}
		}
	}
	return nil
}
