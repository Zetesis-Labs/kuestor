package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestLaImagenTraeLasHerramientasQueEjecutaKuestor(t *testing.T) {
	raiz := filepath.Join("..", "..")
	dockerfile, err := os.ReadFile(filepath.Join(raiz, "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	lista := regexp.MustCompile(`for herramienta in ([a-z0-9 -]+);`).FindSubmatch(dockerfile)
	if lista == nil {
		t.Fatal("el Dockerfile no comprueba sus herramientas con «for herramienta in …;»")
	}
	enLaImagen := map[string]bool{}
	for _, herramienta := range strings.Fields(string(lista[1])) {
		enLaImagen[herramienta] = true
	}
	soloEnElMac := map[string]bool{"osascript": true}
	llamada := regexp.MustCompile(`exec\.(?:Command|LookPath)\("([^"]+)"|exec\.CommandContext\([^,]+, "([^"]+)"`)
	ejecutadas := map[string]bool{}
	for _, carpeta := range []string{"cmd", "internal", "modelos"} {
		err := filepath.WalkDir(filepath.Join(raiz, carpeta), func(ruta string, entrada fs.DirEntry, err error) error {
			if err != nil || entrada.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
				return err
			}
			codigo, err := os.ReadFile(ruta)
			if err != nil {
				return err
			}
			for _, encontrada := range llamada.FindAllSubmatch(codigo, -1) {
				herramienta := string(encontrada[1]) + string(encontrada[2])
				ejecutadas[herramienta] = true
				if !soloEnElMac[herramienta] && !enLaImagen[herramienta] {
					t.Errorf("%s ejecuta %s y el Dockerfile no lo comprueba", ruta, herramienta)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, herramienta := range []string{"pdftotext", "pdfinfo", "xmllint"} {
		if !ejecutadas[herramienta] {
			t.Errorf("no se encontró la llamada a %s: la búsqueda ya no reconoce cómo se ejecutan las herramientas", herramienta)
		}
	}
}
