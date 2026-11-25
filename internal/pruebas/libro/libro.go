// Package libro prepara el árbol mínimo de una instancia para pruebas de consulta e importación.
package libro

import (
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/arbol"
)

// Sembrar escribe las decisiones mínimas de una instancia (arbol.Inicializar) y los inventarios vacíos que las
// pruebas del libro dan por presentes.
func Sembrar(raiz string) error {
	if _, err := arbol.Inicializar(raiz); err != nil {
		return err
	}
	ficheros := map[string]string{
		"originales/bizkaia/escenario.txt":               "Instancia aislada para probar el libro LROE.\n",
		"inventarios/facturas-lote-usuario.csv":          "ruta,sha256\n",
		"inventarios/descargas-verificadas.json":         "[]",
		"inventarios/smb-clasificacion.json":             `{"inventario":"inventarios/smb.csv","reglas":[]}`,
		"inventarios/smb.csv":                            "ruta\n",
		"extracciones/bizkaia/declaraciones-resumen.csv": "ruta,ejercicio,modelo,periodo\n",
	}
	for ruta, contenido := range ficheros {
		destino := filepath.Join(raiz, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(destino), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(destino, []byte(contenido), 0600); err != nil {
			return err
		}
	}
	return nil
}
