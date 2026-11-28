package frontera

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	modulo  = "github.com/Zetesis-Labs/kuestor"
	propios = modulo + "/modelos"
)

func fueraDeModelos(camino string) bool {
	if camino != modulo && !strings.HasPrefix(camino, modulo+"/") {
		return false
	}
	return camino != propios && !strings.HasPrefix(camino, propios+"/")
}

func TestSoloElRestoDeKuestorQuedaFueraDeModelos(t *testing.T) {
	casos := map[string]bool{
		"fmt":                              false,
		"modernc.org/libz":                 false,
		propios + "/modelo349":             false,
		propios + "/internal/formatobila":  false,
		modulo:                             true,
		modulo + "/internal/nucleo":        true,
		modulo + "/cmd/kuestor":            true,
		modulo + "/modelosotros":           true,
		"github.com/Zetesis-Labs/kuestor2": false,
	}
	for camino, esperado := range casos {
		if fueraDeModelos(camino) != esperado {
			t.Errorf("fueraDeModelos(%q) = %v, se esperaba %v", camino, !esperado, esperado)
		}
	}
}

func TestLosModelosNoImportanDelRestoDeKuestor(t *testing.T) {
	raiz := filepath.Join("..", "..")
	ficheros := 0
	err := filepath.WalkDir(raiz, func(ruta string, entrada fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entrada.IsDir() || !strings.HasSuffix(ruta, ".go") {
			return nil
		}
		fichero, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		ficheros++
		for _, importado := range fichero.Imports {
			camino := strings.Trim(importado.Path.Value, `"`)
			if fueraDeModelos(camino) {
				t.Errorf("%s importa %s, que queda fuera de modelos/", ruta, camino)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if ficheros == 0 {
		t.Fatal("no se ha leído ningún fichero de modelos/")
	}
}

func TestCadaParteLlevaSuLicencia(t *testing.T) {
	casos := map[string]string{
		filepath.Join("..", "..", "LICENSE"):       "MIT License",
		filepath.Join("..", "..", "..", "LICENSE"): "GNU GENERAL PUBLIC LICENSE Version 3,",
	}
	for ruta, comienzo := range casos {
		texto, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if len(texto) > 400 {
			texto = texto[:400]
		}
		if llano := strings.Join(strings.Fields(string(texto)), " "); !strings.HasPrefix(llano, comienzo) {
			t.Errorf("%s no empieza por %q", ruta, comienzo)
		}
	}
}
