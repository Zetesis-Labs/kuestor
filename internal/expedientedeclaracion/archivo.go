// Package expedientedeclaracion conserva versiones y hechos del expediente sin sustituir sus originales.
package expedientedeclaracion

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

const Carpeta = "originales/declaraciones"

var hashValido = regexp.MustCompile(`^[a-f0-9]{64}$`)
var documentoValido = regexp.MustCompile(`^[a-f0-9]{64}-(preparado|declaracion|justificante|pago|resolucion)$`)

type Documento struct {
	ID        string                           `json:"id"`
	VersionID string                           `json:"version_id"`
	Nombre    string                           `json:"nombre"`
	URL       string                           `json:"url"`
	Documento expedientes.DocumentoDeclaracion `json:"documento"`
}

type Version struct {
	Version    expedientes.VersionPreparacion `json:"version"`
	Estado     expedientes.EstadoDeclaracion  `json:"estado"`
	Hechos     []expedientes.HechoDeclaracion `json:"hechos"`
	Documentos []Documento                    `json:"documentos"`
}

type Detalle struct {
	Clave          expedientes.ClaveDeclaracion `json:"clave"`
	Actual         *expedientes.Instantanea     `json:"actual"`
	HuellaActual   string                       `json:"huella_actual"`
	ProblemaActual string                       `json:"problema_actual,omitempty"`
	Versiones      []Version                    `json:"versiones"`
	VigenteID      string                       `json:"vigente_id,omitempty"`
}

// Huella identifica exactamente los datos que el titular revisó antes de guardar una versión.
func Huella(v *expedientes.Instantanea) (string, error) {
	datos, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return huellaBytes(datos), nil
}
func huellaBytes(datos []byte) string { h := sha256.Sum256(datos); return hex.EncodeToString(h[:]) }

func carpetaClave(clave expedientes.ClaveDeclaracion) (string, error) {
	if clave.NIF == "" || clave.Ejercicio < 2000 || clave.Ejercicio > 9999 {
		return "", fmt.Errorf("obligado o ejercicio inválido")
	}
	valido := false
	switch clave.Modelo {
	case "303":
		valido = clave.Periodo == "1T" || clave.Periodo == "2T" || clave.Periodo == "3T"
	case "390":
		valido = clave.Periodo == "ANUAL"
	case "349":
		valido = regexp.MustCompile(`^([1-4]T|0[1-9]|1[0-2])$`).MatchString(clave.Periodo)
	}
	if !valido {
		return "", fmt.Errorf("modelo o período no admitido para el expediente")
	}
	return filepath.Join(Carpeta, clave.Modelo+"-"+strconv.Itoa(clave.Ejercicio)+"-"+clave.Periodo), nil
}

func carpetaVersion(raiz string, clave expedientes.ClaveDeclaracion, id string) (string, error) {
	base, err := carpetaClave(clave)
	if err != nil {
		return "", err
	}
	if !hashValido.MatchString(id) {
		return "", fmt.Errorf("identificador de versión inválido")
	}
	return filepath.Join(raiz, base, "versiones", id), nil
}

func crear(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".pendiente-*")
	if err != nil {
		return err
	}
	temporal := f.Name()
	defer os.Remove(temporal)
	_, escritura := f.Write(data)
	sincronizacion := f.Sync()
	cierre := f.Close()
	if err := errors.Join(escritura, sincronizacion, cierre); err != nil {
		return err
	}
	if err := os.Link(temporal, path); err != nil {
		return err
	}
	directorio, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	return errors.Join(directorio.Sync(), directorio.Close())
}

func crearJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return crear(path, append(data, '\n'))
}
func leerJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// GuardarVersion registra una preparación nueva sin alterar las anteriores.
func GuardarVersion(raiz string, v expedientes.VersionPreparacion) error {
	directorio, err := carpetaVersion(raiz, v.Clave, v.ID)
	if err != nil {
		return err
	}
	validada, err := expedientes.PrepararVersion(v.Clave, v.Instantanea, v.Momento, v.Actor, v.CorrigeVersionID, v.RequiereResolucion)
	if err != nil || validada.ID != v.ID || validada.SHA256 != v.SHA256 {
		return fmt.Errorf("versión alterada o inválida")
	}
	detalle, err := Leer(raiz, v.Clave, nil)
	if err != nil {
		return err
	}
	if v.CorrigeVersionID != "" && detalle.VigenteID != v.CorrigeVersionID {
		return fmt.Errorf("la corrección debe referirse a la versión efectiva del expediente")
	}
	if detalle.VigenteID != "" && v.CorrigeVersionID == "" {
		return fmt.Errorf("ya existe una presentación verificada; identifica la versión que corriges")
	}
	return crearJSON(filepath.Join(directorio, "version.json"), v)
}

type DocumentoPreparado struct {
	Nombre string
	Datos  []byte
}

// GuardarVersionPreparada publica una versión y sus artefactos juntos tras verificar todos los bytes.
func GuardarVersionPreparada(raiz string, v expedientes.VersionPreparacion, documentos []DocumentoPreparado) error {
	return guardarVersionPreparadaConEscritura(raiz, v, documentos, crear)
}

func guardarVersionPreparadaConEscritura(raiz string, v expedientes.VersionPreparacion, documentos []DocumentoPreparado, escribir func(string, []byte) error) error {
	if len(documentos) == 0 {
		return fmt.Errorf("faltan documentos preparados")
	}
	directorio, err := carpetaVersion(raiz, v.Clave, v.ID)
	if err != nil {
		return err
	}
	validada, err := expedientes.PrepararVersion(v.Clave, v.Instantanea, v.Momento, v.Actor, v.CorrigeVersionID, v.RequiereResolucion)
	if err != nil || validada.ID != v.ID || validada.SHA256 != v.SHA256 {
		return fmt.Errorf("versión alterada o inválida")
	}
	detalle, err := Leer(raiz, v.Clave, nil)
	if err != nil {
		return err
	}
	if v.CorrigeVersionID != "" && detalle.VigenteID != v.CorrigeVersionID {
		return fmt.Errorf("la corrección debe referirse a la versión efectiva del expediente")
	}
	if detalle.VigenteID != "" && v.CorrigeVersionID == "" {
		return fmt.Errorf("ya existe una presentación verificada; identifica la versión que corriges")
	}
	for _, documento := range documentos {
		if err := ValidarDocumentoPreparado(v.Clave.Modelo, documento.Nombre, documento.Datos); err != nil {
			return err
		}
	}
	base := filepath.Dir(directorio)
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	if _, err := os.Stat(directorio); err == nil {
		return fmt.Errorf("la versión ya existe")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	temporal, err := os.MkdirTemp(filepath.Dir(base), ".pendiente-version-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporal)
	escribirJSON := func(ruta string, valor any) error {
		b, err := json.MarshalIndent(valor, "", "  ")
		if err != nil {
			return err
		}
		return escribir(ruta, append(b, '\n'))
	}
	if err := escribirJSON(filepath.Join(temporal, "version.json"), v); err != nil {
		return err
	}
	for _, generado := range documentos {
		extension := strings.ToLower(filepath.Ext(generado.Nombre))
		sha := huellaBytes(generado.Datos)
		nombreArchivo := sha + extension
		if err := escribir(filepath.Join(temporal, "documentos", nombreArchivo), generado.Datos); err != nil {
			return err
		}
		relativa, err := filepath.Rel(raiz, filepath.Join(directorio, "documentos", nombreArchivo))
		if err != nil {
			return err
		}
		id := sha + "-preparado"
		q := url.Values{"modelo": {v.Clave.Modelo}, "ejercicio": {strconv.Itoa(v.Clave.Ejercicio)}, "periodo": {v.Clave.Periodo}, "version_id": {v.ID}, "id": {id}}
		doc := Documento{ID: id, VersionID: v.ID, Nombre: filepath.Base(generado.Nombre), URL: "/archivo/expedientes/documento?" + q.Encode(), Documento: expedientes.DocumentoDeclaracion{Ruta: filepath.ToSlash(relativa), SHA256: sha, Clase: "preparado"}}
		if err := escribirJSON(filepath.Join(temporal, "documento-"+id+".json"), doc); err != nil {
			return err
		}
		hecho, err := expedientes.RegistrarHecho(v, expedientes.HechoDeclaracion{Tipo: "documento_preparado", VersionID: v.ID, Actor: v.Actor, Momento: v.Momento, Documento: &doc.Documento})
		if err != nil {
			return err
		}
		if err := escribirJSON(filepath.Join(temporal, "hecho-"+hecho.ID+".json"), hecho); err != nil {
			return err
		}
	}
	if err := os.Rename(temporal, directorio); err != nil {
		return err
	}
	d, err := os.Open(base)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// Leer reconstruye el expediente desde sus hechos y verifica las huellas conservadas.
func Leer(raiz string, clave expedientes.ClaveDeclaracion, actual *expedientes.Instantanea) (Detalle, error) {
	detalle := Detalle{Clave: clave, Actual: actual, Versiones: []Version{}}
	if actual != nil {
		var err error
		detalle.HuellaActual, err = Huella(actual)
		if err != nil {
			return detalle, err
		}
	}
	base, err := carpetaClave(clave)
	if err != nil {
		return detalle, err
	}
	entradas, err := os.ReadDir(filepath.Join(raiz, base, "versiones"))
	if errors.Is(err, os.ErrNotExist) {
		return detalle, nil
	}
	if err != nil {
		return detalle, err
	}
	for _, entrada := range entradas {
		if !entrada.IsDir() {
			continue
		}
		directorio, err := carpetaVersion(raiz, clave, entrada.Name())
		if err != nil {
			return detalle, err
		}
		var v expedientes.VersionPreparacion
		if err := leerJSON(filepath.Join(directorio, "version.json"), &v); err != nil {
			return detalle, err
		}
		if v.Clave != clave || v.ID != entrada.Name() {
			return detalle, fmt.Errorf("versión de otro expediente")
		}
		validada, err := expedientes.PrepararVersion(v.Clave, v.Instantanea, v.Momento, v.Actor, v.CorrigeVersionID, v.RequiereResolucion)
		if err != nil || validada.SHA256 != v.SHA256 || validada.ID != v.ID {
			return detalle, fmt.Errorf("la versión guardada no conserva su huella")
		}
		ficha := Version{Version: v, Hechos: []expedientes.HechoDeclaracion{}, Documentos: []Documento{}}
		ficheros, err := os.ReadDir(directorio)
		if err != nil {
			return detalle, err
		}
		for _, f := range ficheros {
			if f.IsDir() {
				continue
			}
			switch {
			case strings.HasPrefix(f.Name(), "hecho-") && strings.HasSuffix(f.Name(), ".json"):
				var h expedientes.HechoDeclaracion
				if err := leerJSON(filepath.Join(directorio, f.Name()), &h); err != nil {
					return detalle, err
				}
				validado, err := expedientes.RegistrarHecho(v, h)
				if err != nil || validado.ID != h.ID {
					return detalle, fmt.Errorf("hecho alterado o inválido")
				}
				if err := comprobarDocumentosHecho(raiz, directorio, h); err != nil {
					return detalle, err
				}
				ficha.Hechos = append(ficha.Hechos, h)
			case strings.HasPrefix(f.Name(), "documento-") && strings.HasSuffix(f.Name(), ".json"):
				var doc Documento
				if err := leerJSON(filepath.Join(directorio, f.Name()), &doc); err != nil {
					return detalle, err
				}
				if doc.VersionID != v.ID || !documentoValido.MatchString(doc.ID) {
					return detalle, fmt.Errorf("documento de otra versión")
				}
				if err := comprobarDocumento(raiz, directorio, doc.Documento); err != nil {
					return detalle, err
				}
				ficha.Documentos = append(ficha.Documentos, doc)
			}
		}
		sort.Slice(ficha.Hechos, func(i, j int) bool { return ficha.Hechos[i].Momento < ficha.Hechos[j].Momento })
		ficha.Estado = expedientes.EstadoVersion(v, ficha.Hechos, actual)
		detalle.Versiones = append(detalle.Versiones, ficha)
	}
	sort.Slice(detalle.Versiones, func(i, j int) bool {
		return detalle.Versiones[i].Version.Momento < detalle.Versiones[j].Version.Momento
	})
	for _, v := range detalle.Versiones {
		if !v.Estado.Efectiva {
			continue
		}
		if v.Version.CorrigeVersionID == "" {
			if detalle.VigenteID != "" {
				return detalle, fmt.Errorf("hay presentaciones verificadas sin vínculo de corrección")
			}
		} else if v.Version.CorrigeVersionID != detalle.VigenteID {
			continue
		}
		detalle.VigenteID = v.Version.ID
	}
	for i := range detalle.Versiones {
		detalle.Versiones[i].Estado.Efectiva = detalle.Versiones[i].Version.ID == detalle.VigenteID
	}
	return detalle, nil
}

func comprobarDocumento(raiz, directorio string, d expedientes.DocumentoDeclaracion) error {
	ruta := filepath.Join(raiz, filepath.FromSlash(d.Ruta))
	if filepath.Dir(ruta) != filepath.Join(directorio, "documentos") {
		return fmt.Errorf("documento fuera de su versión")
	}
	info, err := os.Lstat(ruta)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("documento no regular")
	}
	data, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	if huellaBytes(data) != d.SHA256 {
		return fmt.Errorf("la huella del documento no coincide")
	}
	return nil
}
func comprobarDocumentosHecho(raiz, directorio string, h expedientes.HechoDeclaracion) error {
	docs := []*expedientes.DocumentoDeclaracion{h.Documento, h.Declaracion, h.Justificante}
	if h.Resolucion != nil {
		docs = append(docs, &h.Resolucion.Documento)
	}
	for _, d := range docs {
		if d != nil {
			if err := comprobarDocumento(raiz, directorio, *d); err != nil {
				return err
			}
		}
	}
	return nil
}

// BuscarVersion devuelve solo una versión perteneciente a la clave indicada.
func BuscarVersion(raiz string, clave expedientes.ClaveDeclaracion, id string) (Version, error) {
	if !hashValido.MatchString(id) {
		return Version{}, fmt.Errorf("versión inválida")
	}
	detalle, err := Leer(raiz, clave, nil)
	if err != nil {
		return Version{}, err
	}
	for _, v := range detalle.Versiones {
		if v.Version.ID == id {
			return v, nil
		}
	}
	return Version{}, fmt.Errorf("no existe esa versión en este expediente")
}

// ValidarDocumentoPreparado comprueba el formato de un artefacto antes de crear su versión.
func ValidarDocumentoPreparado(modelo, nombre string, data []byte) error {
	extension := strings.ToLower(filepath.Ext(nombre))
	switch extension {
	case ".txt":
		if modelo != "349" || !bytes.HasPrefix(data, []byte("1349")) && !bytes.HasPrefix(data, []byte("0349")) {
			return fmt.Errorf("el fichero no es un soporte 349")
		}
	case ".349", ".303", ".390":
		if extension != "."+modelo || !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
			return fmt.Errorf("el fichero no es un contenedor %s", modelo)
		}
	case ".json":
		if !json.Valid(data) {
			return fmt.Errorf("el intercambio %s no es JSON válido", modelo)
		}
	case ".pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return fmt.Errorf("el fichero no es un PDF")
		}
	default:
		return fmt.Errorf("formato de documento preparado %s no admitido", modelo)
	}
	if len(data) == 0 {
		return fmt.Errorf("documento vacío")
	}
	return nil
}

// GuardarDocumento conserva el original y la lectura que lo acompaña, sin aceptar rutas aportadas por el cliente.
func GuardarDocumento(raiz string, clave expedientes.ClaveDeclaracion, versionID, clase, nombre string, data []byte, observado *expedientes.DatosDeclaracion) (Documento, error) {
	if _, err := BuscarVersion(raiz, clave, versionID); err != nil {
		return Documento{}, err
	}
	if !strings.Contains("|preparado|declaracion|justificante|pago|resolucion|", "|"+clase+"|") {
		return Documento{}, fmt.Errorf("clase documental inválida")
	}
	extension := ".pdf"
	if clase == "preparado" && (clave.Modelo == "349" || clave.Modelo == "303" || clave.Modelo == "390") {
		if err := ValidarDocumentoPreparado(clave.Modelo, nombre, data); err != nil {
			return Documento{}, err
		}
		extension = strings.ToLower(filepath.Ext(nombre))
	} else if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return Documento{}, fmt.Errorf("el fichero no es un PDF")
	}
	if len(data) == 0 {
		return Documento{}, fmt.Errorf("documento vacío")
	}
	directorio, _ := carpetaVersion(raiz, clave, versionID)
	sha := huellaBytes(data)
	id := sha + "-" + clase
	destino := filepath.Join(directorio, "documentos", sha+extension)
	if err := crear(destino, data); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return Documento{}, err
		}
		guardado, err := os.ReadFile(destino)
		if err != nil || !bytes.Equal(data, guardado) {
			return Documento{}, fmt.Errorf("el original existente difiere")
		}
	}
	relativa, err := filepath.Rel(raiz, destino)
	if err != nil {
		return Documento{}, err
	}
	q := url.Values{"modelo": {clave.Modelo}, "ejercicio": {strconv.Itoa(clave.Ejercicio)}, "periodo": {clave.Periodo}, "version_id": {versionID}, "id": {id}}
	documento := Documento{ID: id, VersionID: versionID, Nombre: filepath.Base(nombre), URL: "/archivo/expedientes/documento?" + q.Encode(), Documento: expedientes.DocumentoDeclaracion{Ruta: filepath.ToSlash(relativa), SHA256: sha, Clase: clase, Observado: observado}}
	destinoMeta := filepath.Join(directorio, "documento-"+id+".json")
	if err := crearJSON(destinoMeta, documento); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return Documento{}, err
		}
		var previo Documento
		if err := leerJSON(destinoMeta, &previo); err != nil {
			return Documento{}, err
		}
		return previo, nil
	}
	return documento, nil
}

// Registrar conserva cada presentación, pago y resolución como un hecho nuevo.
func Registrar(raiz string, clave expedientes.ClaveDeclaracion, id string, h expedientes.HechoDeclaracion) (expedientes.HechoDeclaracion, error) {
	v, err := BuscarVersion(raiz, clave, id)
	if err != nil {
		return h, err
	}
	h, err = expedientes.RegistrarHecho(v.Version, h)
	if err != nil {
		return h, err
	}
	detalle, err := Leer(raiz, clave, nil)
	if err != nil {
		return h, err
	}
	estadoNuevo := expedientes.EstadoVersion(v.Version, append(v.Hechos, h), nil)
	estadoAnterior := expedientes.EstadoVersion(v.Version, v.Hechos, nil)
	if !estadoAnterior.Efectiva && estadoNuevo.Efectiva && detalle.VigenteID != "" && detalle.VigenteID != id && v.Version.CorrigeVersionID != detalle.VigenteID {
		return h, fmt.Errorf("ya existe otra presentación efectiva; prepara una corrección vinculada a ella")
	}
	directorio, _ := carpetaVersion(raiz, clave, id)
	if err := comprobarDocumentosHecho(raiz, directorio, h); err != nil {
		return h, err
	}
	return h, crearJSON(filepath.Join(directorio, "hecho-"+h.ID+".json"), h)
}

// ObtenerDocumento devuelve un original validado del expediente indicado.
func ObtenerDocumento(raiz string, clave expedientes.ClaveDeclaracion, versionID, id string) (Documento, []byte, error) {
	if !documentoValido.MatchString(id) {
		return Documento{}, nil, fmt.Errorf("documento inválido")
	}
	v, err := BuscarVersion(raiz, clave, versionID)
	if err != nil {
		return Documento{}, nil, err
	}
	for _, d := range v.Documentos {
		if d.ID == id {
			data, err := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(d.Documento.Ruta)))
			return d, data, err
		}
	}
	return Documento{}, nil, fmt.Errorf("documento no vinculado a esta versión")
}
