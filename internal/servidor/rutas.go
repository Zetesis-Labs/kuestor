package servidor

import (
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type Source struct {
	Ruta string `json:"ruta"`
}

type Registry struct {
	Fuentes map[string]Source `json:"fuentes"`
}

var datasetFolders = []string{"datos/", "asistencia/", "analisis/"}

var contentTypes = map[string]string{
	"pdf":  "application/pdf",
	"json": "application/json; charset=utf-8",
	"md":   "text/markdown; charset=utf-8",
	"csv":  "text/csv; charset=utf-8",
	"tsv":  "text/tab-separated-values; charset=utf-8",
	"txt":  "text/plain; charset=utf-8",
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
}

func RegisteredPaths(registries []Registry) map[string]string {
	paths := map[string]string{}
	for _, registry := range registries {
		for _, source := range registry.Fuentes {
			paths[norm.NFC.String(source.Ruta)] = source.Ruta
		}
	}
	return paths
}

// Cada segmento se decodifica por separado y no puede traer barras: así una
// URL nunca compone una ruta distinta de la que se comprobó.
func ResolveRequest(encoded string, registered map[string]string) (string, bool) {
	segments := strings.Split(encoded, "/")
	for i, segment := range segments {
		decoded, err := url.PathUnescape(segment)
		if err != nil || !utf8.ValidString(decoded) || decoded == "" || decoded == "." || decoded == ".." ||
			strings.ContainsAny(decoded, "/\\\x00") {
			return "", false
		}
		segments[i] = decoded
	}
	requested := norm.NFC.String(strings.Join(segments, "/"))
	if isDataset(requested) {
		return requested, true
	}
	found, ok := registered[requested]
	return found, ok
}

func isDataset(path string) bool {
	for _, folder := range datasetFolders {
		if strings.HasPrefix(path, folder) && strings.HasSuffix(path, ".json") {
			return true
		}
	}
	return false
}

func ContentType(file string) string {
	if kind, ok := contentTypes[strings.ToLower(strings.TrimPrefix(path.Ext(file), "."))]; ok {
		return kind
	}
	return "application/octet-stream"
}
