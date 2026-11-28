package servidor

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func serveLroeReconcile(w http.ResponseWriter, r *http.Request, root string, config lroeConfig, now func() time.Time) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Consultar el resultado requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede conciliar expedientes")
		return
	}
	var pedido struct {
		Carpeta    string `json:"carpeta"`
		Contrasena string `json:"contrasena"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&pedido); err != nil {
		reply(w, http.StatusBadRequest, "Cuerpo JSON inválido: "+err.Error())
		return
	}
	if strings.TrimSpace(pedido.Contrasena) == "" {
		reply(w, http.StatusBadRequest, "Falta la contraseña del certificado")
		return
	}
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación o una consulta en marcha")
		return
	}
	defer importing.Unlock()
	e, err := lroeapi.LeerExpediente(root, pedido.Carpeta)
	if err != nil {
		reply(w, http.StatusNotFound, err.Error())
		return
	}
	if e.Real == nil || e.Real.Tipo != "SinRespuesta" || e.SoloPruebas || e.Retirado != "" {
		reply(w, http.StatusConflict, "Solo se concilian expedientes con un envío sin respuesta")
		return
	}
	dir, err := config.dir()
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	titular, err := lroeapi.Leer(dir)
	if err != nil || titular == nil {
		reply(w, http.StatusConflict, "Sube antes el certificado")
		return
	}
	if titular.Obligado.NIF != e.Obligado.NIF {
		reply(w, http.StatusConflict, "El certificado no corresponde al obligado del expediente")
		return
	}
	consulta, err := config.connectTo(dir, pedido.Contrasena, config.destinoConsulta())
	if err != nil {
		reply(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err := lroeapi.Reconciliar(root, e, now(), consulta, config.destinoConsulta()); err != nil {
		reply(w, http.StatusBadGateway, "No se ha podido confirmar el resultado: "+err.Error())
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, "La consulta quedó guardada, pero no se pudo actualizar el resumen: "+err.Error())
		return
	}
	resumen := "La consulta no confirma todos los registros. El expediente sigue sin respuesta y no se puede reenviar."
	if e.Estado == "confirmado_por_consulta" {
		resumen = "El libro coincide con lo enviado. Confirmado por consulta; el acuse original sigue sin estar disponible."
	}
	writeJSON(w, http.StatusOK, struct {
		Estado       string                `json:"estado"`
		Resumen      string                `json:"resumen"`
		Conciliacion *lroeapi.Conciliacion `json:"conciliacion"`
	}{e.Estado, resumen, e.Conciliacion})
}
