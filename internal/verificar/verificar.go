// Package verificar valida el archivo de asistencia; no calcula impuestos ni consulta servicios externos. Lee los
// JSON y calcula huellas; las reglas están en nucleo/verificacion.
package verificar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/verificacion"
)

var originals = []string{"facturas-compra", "facturas-venta", "originales"}

func Validate(root string) (errors []string, documents, sources int) {
	base := filepath.Join(root, "asistencia")
	docs, names := map[string]any{}, map[string]bool{}
	var order []string
	for _, path := range archivos.Files(base, ".json") {
		name := archivos.Relative(base, path)
		data, err := os.ReadFile(path)
		var value any
		if err == nil {
			value, err = jsonorden.Decode(data)
		}
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", filepath.Base(path), err))
			continue
		}
		docs[name], names[name] = value, true
		order = append(order, name)
	}
	errors = append(errors, verificacion.RequiredErrors(names)...)
	registry, _ := docs["fuentes.json"].(*jsonorden.Object)
	fuentes, _ := registry.Get("fuentes")
	registered, _ := fuentes.(*jsonorden.Object)
	catalog := verificacion.NewSources(registered)
	errors = append(errors, verificacion.SourceErrors(catalog, sourceFacts(root, catalog))...)
	for _, name := range order {
		errors = append(errors, verificacion.DocumentErrors(name, docs[name], catalog)...)
	}
	errors = append(errors, verificacion.ProfileErrors(docs["perfil-fiscal.json"])...)
	errors = append(errors, verificacion.StateErrors(docs["estado-fiscal.json"], catalog)...)
	return errors, len(docs), len(catalog.Keys)
}

func sourceFacts(root string, sources verificacion.Sources) map[string]verificacion.Fact {
	rootResolved := resolve(root)
	facts := map[string]verificacion.Fact{}
	for _, key := range sources.Keys {
		source := sources.ByKey[key]
		path := filepath.Join(root, source.Ruta)
		if filepath.IsAbs(source.Ruta) {
			path = source.Ruta
		}
		info, err := os.Stat(path)
		exists := source.Ruta != "" && err == nil && info.Mode().IsRegular()
		inside, err := filepath.Rel(rootResolved, resolve(path))
		fact := verificacion.Fact{Exists: exists, Inside: err == nil && inside != ".." && !strings.HasPrefix(inside, "../")}
		if exists && verificacion.Hashed[source.Tipo] {
			fact.SHA256 = archivos.Digest(path)
		}
		facts[key] = fact
	}
	return facts
}

// resolve sigue los enlaces de la parte que existe, como Path.resolve() de Python.
func resolve(path string) string {
	absolute, _ := filepath.Abs(path)
	rest := ""
	for current := absolute; ; current = filepath.Dir(current) {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(resolved, rest)
		}
		if current == filepath.Dir(current) {
			return absolute
		}
		rest = filepath.Join(filepath.Base(current), rest)
	}
}

func UnlinkedOriginals(root string) map[string]int {
	var linked []string
	for _, name := range []string{"asistencia/fuentes.json", "datos/fuentes.json"} {
		var registry struct {
			Fuentes *jsonorden.Object `json:"fuentes"`
		}
		if readJSON(filepath.Join(root, name), &registry) != nil {
			continue
		}
		for _, key := range registry.Fuentes.Keys() {
			source, _ := registry.Fuentes.Get(key)
			if path, ok := field(source, "ruta"); ok {
				linked = append(linked, path)
			}
		}
	}
	var nas struct {
		Excluidos []struct {
			Ruta string `json:"ruta"`
		} `json:"excluidos"`
	}
	if readJSON(filepath.Join(root, "datos/documentos-nas.json"), &nas) == nil {
		for _, item := range nas.Excluidos {
			linked = append(linked, item.Ruta)
		}
	}
	var found []string
	for _, folder := range originals {
		for _, path := range archivos.Files(filepath.Join(root, folder), "") {
			found = append(found, archivos.Relative(root, path))
		}
	}
	return verificacion.PendingOriginals(found, linked)
}

func Report(pending map[string]int) string {
	folders := make([]string, 0, len(pending))
	total := 0
	for folder, count := range pending {
		folders = append(folders, folder)
		total += count
	}
	slices.Sort(folders)
	details := make([]string, len(folders))
	for i, folder := range folders {
		details[i] = fmt.Sprintf("%s %d", folder, pending[folder])
	}
	return fmt.Sprintf("Pendiente: %d originales sin JSON que remita a ellos (%s).", total, strings.Join(details, ", "))
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func field(value any, key string) (string, bool) {
	object, _ := value.(*jsonorden.Object)
	item, _ := object.Get(key)
	text, ok := item.(string)
	return text, ok
}
