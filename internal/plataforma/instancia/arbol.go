// Package instancia mueve el árbol de ficheros de un obligado entre el disco de trabajo, la base de datos y el
// almacén de objetos. La cáscara actual (estructurar, importar, servidor, lroe) trabaja sobre ese árbol sin saberlo:
// se materializa antes de usarla y se sincroniza después de cada escritura.
package instancia

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Entrada es un fichero del árbol con su huella.
type Entrada struct {
	Ruta   string
	SHA256 string
	Bytes  int64
	Clase  string
}

var clases = map[string]string{
	"originales": "original", "facturas-compra": "original", "facturas-venta": "original",
	"extracciones": "intermedio", "inventarios": "intermedio",
	"asistencia": "decision",
	"datos":      "derivado",
	"analisis":   "analisis",
}

// ClaseDe dice a qué clase pertenece una ruta relativa del árbol, o falso si no forma parte de la instancia.
func ClaseDe(ruta string) (string, bool) {
	ruta = filepath.ToSlash(ruta)
	base := ruta[strings.LastIndex(ruta, "/")+1:]
	if base == ".DS_Store" || strings.HasPrefix(base, "._") {
		return "", false
	}
	top, rest, found := strings.Cut(ruta, "/")
	if !found || rest == "" || strings.HasSuffix(rest, "/") {
		return "", false
	}
	clase, ok := clases[top]
	return clase, ok
}

// Recorrer lista los ficheros de la instancia bajo raiz con su huella, ordenados por ruta.
func Recorrer(raiz string) ([]Entrada, error) {
	var result []Entrada
	err := filepath.WalkDir(raiz, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(raiz, path)
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if relative == "." {
				return nil
			}
			if _, ok := clases[relative]; !ok && !strings.Contains(relative, "/") {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		clase, ok := ClaseDe(relative)
		if !ok {
			return nil
		}
		sum, size, err := huella(path)
		if err != nil {
			return err
		}
		result = append(result, Entrada{Ruta: relative, SHA256: sum, Bytes: size, Clase: clase})
		return nil
	})
	sort.Slice(result, func(i, j int) bool { return result[i].Ruta < result[j].Ruta })
	return result, err
}

func huella(path string) (string, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), size, nil
}

// Diferencias compara el árbol local con lo registrado (ruta → huella) y dice qué subir y qué dar de baja.
func Diferencias(local []Entrada, registrado map[string]string) (subir []Entrada, borrar []string) {
	seen := map[string]bool{}
	for _, entry := range local {
		seen[entry.Ruta] = true
		if registrado[entry.Ruta] != entry.SHA256 {
			subir = append(subir, entry)
		}
	}
	for ruta := range registrado {
		if !seen[ruta] {
			borrar = append(borrar, ruta)
		}
	}
	sort.Strings(borrar)
	return subir, borrar
}

// ClaveObjeto es la clave con la que un fichero se guarda en el almacén: obligado y huella.
func ClaveObjeto(obligado, sha256 string) string { return obligado + "/" + sha256 }

// TipoDe devuelve el tipo de contenido por extensión.
func TipoDe(ruta string) string {
	switch strings.ToLower(filepath.Ext(ruta)) {
	case ".json":
		return "application/json"
	case ".pdf":
		return "application/pdf"
	case ".xml":
		return "application/xml"
	case ".csv":
		return "text/csv; charset=utf-8"
	case ".txt", ".md":
		return "text/plain; charset=utf-8"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	}
	return "application/octet-stream"
}
