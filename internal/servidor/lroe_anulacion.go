package servidor

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func prepareCancellation(w http.ResponseWriter, root, dir string, request prepareRequest, config lroeConfig, now func() time.Time) {
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación o un envío en marcha")
		return
	}
	defer importing.Unlock()
	holder, err := lroeapi.Leer(dir)
	if err != nil {
		reply(w, http.StatusInternalServerError, "No se pudo leer el titular del certificado: "+err.Error())
		return
	}
	if holder == nil {
		reply(w, http.StatusConflict, "Sube antes el certificado: el expediente va a nombre de su titular")
		return
	}
	semilla, anulacion, err := lroeapi.PrepararAnulacionGastos(root, now(), request.Nombre, holder.Obligado, request.Ejercicio, request.Clave, request.Nota, request.Huella)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, lroeapi.ErrOrigenDesfasado) || strings.HasPrefix(err.Error(), "ya existe ") {
			status = http.StatusConflict
		}
		reply(w, status, err.Error())
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, "La preparación quedó guardada, pero no se pudo actualizar el resumen: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Semilla   prepareResult `json:"semilla"`
		Anulacion prepareResult `json:"anulacion"`
	}{resultado(semilla), resultado(anulacion)})
}
