package estructurar

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

type Source struct {
	Ruta     string   `json:"ruta"`
	Tipo     string   `json:"tipo"`
	SHA256   string   `json:"sha256"`
	Columnas []string `json:"columnas,opcional"`
}

// sources es el registro de fuentes: ruta, tipo y SHA-256, con el ID derivado de la ruta.
type sources struct {
	root  string
	keys  []string
	items map[string]*Source
}

func newSources(root string) *sources {
	return &sources{root: root, items: map[string]*Source{}}
}

func (s *sources) add(path, kind string, expected ...string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		fail("%v", err)
	}
	relative := archivos.Relative(s.root, absolute)
	sha := archivos.Digest(absolute)
	if len(expected) > 0 && sha != expected[0] {
		fail("Fuente modificada respecto al inventario: %s", relative)
	}
	sum := sha256.Sum256([]byte(relative))
	key := "src-" + hex.EncodeToString(sum[:])[:16]
	if _, ok := s.items[key]; !ok {
		s.keys = append(s.keys, key)
		s.items[key] = &Source{Ruta: relative, Tipo: kind, SHA256: sha}
	}
	return key
}

func (s *sources) object() *jsonorden.Object {
	object := &jsonorden.Object{}
	for _, key := range s.keys {
		object.Set(key, s.items[key])
	}
	return object
}

type failure struct{ error }

func fail(format string, args ...any) {
	panic(failure{fmt.Errorf(format, args...)})
}
