package servidor

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func prepareGastoPuntual(w http.ResponseWriter, root, dir string, request prepareRequest, config lroeConfig, now func() time.Time) {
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
	gasto := lroeapi.GastoPuntual{Ejercicio: request.Ejercicio, Descripcion: request.Descripcion, Justificantes: request.Justificantes}
	if request.Gasto != nil {
		gasto.Gasto = *request.Gasto
	}
	expediente, err := lroeapi.PrepararGastoPuntual(root, now(), holder.Obligado, gasto)
	if err != nil {
		switch {
		case strings.HasPrefix(err.Error(), "ya existe "):
			reply(w, http.StatusConflict, err.Error())
		case errors.Is(err, lroeapi.ErrGastoPuntualInvalido):
			reply(w, http.StatusBadRequest, err.Error())
		default:
			log.Printf("preparar un gasto sin factura: %v", err)
			reply(w, http.StatusInternalServerError, "No se pudo preparar el gasto sin factura; el motivo está en el registro del servidor")
		}
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, "La preparación quedó guardada, pero no se pudo actualizar el resumen: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resultado(expediente))
}
