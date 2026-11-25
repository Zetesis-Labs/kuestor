package servidor

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func prepareModification22(w http.ResponseWriter, root, dir string, request prepareRequest, config lroeConfig, now func() time.Time) {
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
	semilla, modificacion, err := lroeapi.PrepararModificacionSinFactura(root, now(), request.Nombre, holder.Obligado, request.Ejercicio, request.Clave, request.Importe, request.Nota, request.Huella)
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
		Semilla      prepareResult `json:"semilla"`
		Modificacion prepareResult `json:"modificacion"`
	}{resultado(semilla), resultado(modificacion)})
}

func serveGastosSinFactura(w http.ResponseWriter, r *http.Request, root, ejercicio string) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "Los gastos sin factura se consultan con GET")
		return
	}
	if !ejercicioRuta.MatchString(ejercicio) {
		reply(w, http.StatusBadRequest, "El ejercicio son cuatro cifras")
		return
	}
	revision, err := lroeapi.RevisarGastosSinFactura(root, ejercicio)
	if err != nil {
		reply(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, revision)
}
