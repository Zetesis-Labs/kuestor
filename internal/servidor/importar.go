package servidor

import (
	"net/http"
	"strings"
	"sync"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
)

// Importador ejecuta una importación completa; el panel la lanza con POST /archivo/importar.
type Importador func(root string) (string, error)

type importResult struct {
	Resumen []string `json:"resumen"`
}

var importing sync.Mutex

// serveImport lanza una importación, una sola a la vez, y devuelve las líneas del resumen.
func serveImport(w http.ResponseWriter, r *http.Request, root string, run Importador) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Importar requiere POST")
		return
	}
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación en marcha")
		return
	}
	defer importing.Unlock()
	summary, err := run(root)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, importResult{Resumen: strings.Split(strings.TrimSpace(summary), "\n")})
}

func defaultImport(root string) (string, error) {
	return importar.Run(root)
}
