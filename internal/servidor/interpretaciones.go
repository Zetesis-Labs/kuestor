package servidor

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/interpretaciones"
)

type peticionInterpretacion struct {
	Ruta  string                 `json:"ruta"`
	Texto string                 `json:"texto"`
	Autor interpretaciones.Autor `json:"autor"`
}

// serveInterpretaciones atiende las interpretaciones de los documentos (ADR 0024): GET de una (con «ruta») o de todas,
// POST para escribir o sustituir la de un documento y DELETE para quitarla.
func serveInterpretaciones(w http.ResponseWriter, r *http.Request, root string, now func() time.Time) {
	switch r.Method {
	case http.MethodGet:
		if ruta := r.URL.Query().Get("ruta"); ruta != "" {
			huella, status, mensaje := huellaDeDocumento(root, ruta)
			if status != 0 {
				reply(w, status, mensaje)
				return
			}
			interpretacion, err := leerInterpretacion(root, huella)
			if err != nil {
				reply(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"interpretacion": interpretacion})
			return
		}
		todas, err := LeerInterpretaciones(root)
		if err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"interpretaciones": todas})
	case http.MethodPost:
		var peticion peticionInterpretacion
		decoder := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&peticion); err != nil {
			reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
			return
		}
		huella, status, mensaje := huellaDeDocumento(root, peticion.Ruta)
		if status != 0 {
			reply(w, status, mensaje)
			return
		}
		nueva, err := interpretaciones.Nueva(limpia(peticion.Ruta), huella, peticion.Texto, peticion.Autor, now().UTC().Format(time.RFC3339))
		if err != nil {
			reply(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := archivos.WriteJSON(rutaDeInterpretacion(root, huella), nueva, 0o600); err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"interpretacion": nueva})
	case http.MethodDelete:
		huella, status, mensaje := huellaDeDocumento(root, r.URL.Query().Get("ruta"))
		if status != 0 {
			reply(w, status, mensaje)
			return
		}
		if err := os.Remove(rutaDeInterpretacion(root, huella)); errors.Is(err, os.ErrNotExist) {
			reply(w, http.StatusNotFound, "Ese documento no tiene interpretación")
			return
		} else if err != nil {
			reply(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"interpretacion": nil})
	default:
		reply(w, http.StatusMethodNotAllowed, "Las interpretaciones se leen con GET, se escriben con POST y se quitan con DELETE")
	}
}

func limpia(ruta string) string {
	return strings.TrimPrefix(path.Clean("/"+strings.TrimSpace(ruta)), "/")
}

// huellaDeDocumento comprueba que la ruta es un original del archivo y da su huella; si no, el estado y el motivo.
func huellaDeDocumento(root, ruta string) (string, int, string) {
	limpia := limpia(ruta)
	if strings.TrimSpace(ruta) == "" || strings.Contains(ruta, "\\") || limpia != strings.TrimPrefix(strings.TrimSpace(ruta), "/") ||
		!(strings.HasPrefix(limpia, "originales/") || strings.HasPrefix(limpia, "facturas-")) {
		return "", http.StatusBadRequest, "La ruta tiene que ser la de un original del archivo (originales/…)"
	}
	fichero := filepath.Join(root, filepath.FromSlash(limpia))
	if info, err := os.Stat(fichero); err != nil || info.IsDir() {
		return "", http.StatusNotFound, "No hay ningún documento en " + limpia
	}
	return archivos.Digest(fichero), 0, ""
}

func rutaDeInterpretacion(root, huella string) string {
	return filepath.Join(root, filepath.FromSlash(interpretaciones.Carpeta), huella+".json")
}

func leerInterpretacion(root, huella string) (*interpretaciones.Interpretacion, error) {
	var interpretacion interpretaciones.Interpretacion
	err := archivos.ReadJSON(rutaDeInterpretacion(root, huella), &interpretacion)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &interpretacion, nil
}

// LeerInterpretaciones devuelve las interpretaciones del árbol, por huella del documento.
func LeerInterpretaciones(root string) (map[string]interpretaciones.Interpretacion, error) {
	todas := map[string]interpretaciones.Interpretacion{}
	entradas, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(interpretaciones.Carpeta)))
	if errors.Is(err, os.ErrNotExist) {
		return todas, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entrada := range entradas {
		huella, esJSON := strings.CutSuffix(entrada.Name(), ".json")
		if entrada.IsDir() || !esJSON {
			continue
		}
		interpretacion, err := leerInterpretacion(root, huella)
		if err != nil {
			return nil, err
		}
		if interpretacion != nil {
			todas[huella] = *interpretacion
		}
	}
	return todas, nil
}
