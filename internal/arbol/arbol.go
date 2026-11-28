// Package arbol describe la forma mínima del árbol de trabajo de un obligado: los ficheros de decisiones que la cáscara
// lee aunque la instancia no haya importado nada todavía. Los inventarios, extracciones y originales son opcionales.
package arbol

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
)

// Minimo da los ficheros con los que nace una instancia, por ruta relativa, todos vacíos de decisiones.
func Minimo() map[string]string {
	return map[string]string{
		"asistencia/fuentes.json":       `{"version":1,"fuentes":{}}` + "\n",
		"asistencia/perfil-fiscal.json": `{"version":1}` + "\n",
		"asistencia/estado-fiscal.json": `{"version":1}` + "\n",
		"asistencia/recurrentes.json":   `{"version":1,"reglas":[]}` + "\n",
		"asistencia/tratamientos.json":  fmt.Sprintf(`{"version":%d,"tratamientos":[]}`, tratamientos.Version) + "\n",
		"asistencia/obligaciones.json":  `{"version":1,"obligaciones":[]}` + "\n",
	}
}

// Inicializar escribe en la raíz los ficheros mínimos que falten; no toca los que ya existan. Devuelve las rutas
// escritas.
func Inicializar(raiz string) ([]string, error) {
	var escritos []string
	for ruta, contenido := range Minimo() {
		destino := filepath.Join(raiz, filepath.FromSlash(ruta))
		if _, err := os.Stat(destino); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
			return escritos, err
		}
		if err := os.WriteFile(destino, []byte(contenido), 0o600); err != nil {
			return escritos, err
		}
		escritos = append(escritos, ruta)
	}
	return escritos, nil
}
