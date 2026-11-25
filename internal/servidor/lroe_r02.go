package servidor

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func prepareR02(w http.ResponseWriter, root, dir string, request prepareRequest, config lroeConfig, now func() time.Time) {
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
	var semilla, expediente, alta *lroeapi.Expediente
	respuesta := map[string]prepareResult{}
	switch request.Tipo {
	case "lote":
		semilla, expediente, err = lroeapi.PrepararLote(root, now(), request.Nombre, holder.Obligado, request.Ejercicio, request.OperacionLote, request.Nota, request.Seleccion)
	case "anulacion_2_2":
		semilla, expediente, err = lroeapi.PrepararAnulacionGastoSinFactura(root, now(), request.Nombre, holder.Obligado, request.Ejercicio, request.Clave, request.Nota, request.Huella)
	case "traslado_2_1":
		semilla, expediente, alta, err = lroeapi.PrepararTrasladoGasto(root, now(), request.Nombre, holder.Obligado, request.Ejercicio, request.Clave, request.FechaRecepcionDestino, request.Nota, request.Huella)
	}
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, lroeapi.ErrOrigenDesfasado) || strings.HasPrefix(err.Error(), "ya existe ") {
			status = http.StatusConflict
		}
		reply(w, status, err.Error())
		return
	}
	respuesta["semilla"] = resultado(semilla)
	if request.Tipo == "lote" {
		respuesta["expediente"] = resultado(expediente)
	} else {
		respuesta["anulacion"] = resultado(expediente)
	}
	if alta != nil {
		respuesta["alta"] = resultado(alta)
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, "La preparación quedó guardada, pero no se pudo actualizar el resumen: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, respuesta)
}
