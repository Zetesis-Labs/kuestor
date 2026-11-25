package servidor

import (
	"errors"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"net/http"
	"strings"
	"time"
)

func serveBienes(w http.ResponseWriter, r *http.Request, root, ejercicio string) {
	if r.Method != http.MethodGet {
		reply(w, http.StatusMethodNotAllowed, "La revisión de bienes se lee con GET")
		return
	}
	if !ejercicioRuta.MatchString(ejercicio) {
		reply(w, http.StatusBadRequest, "El ejercicio son cuatro cifras")
		return
	}
	revision, err := lroeapi.RevisarBienes(root, ejercicio)
	if err != nil {
		reply(w, http.StatusConflict, err.Error())
		return
	}
	campos := lroeapi.CamposBienes()
	referencias := revision.Referencias
	operaciones := map[string][]string{}
	for sub, lista := range campos {
		operaciones[sub] = []string{"A00", "M00", "AN0"}
		for i, c := range lista {
			if c.Nombre == "ReferenciaBienOriginal" || (sub == "3.3" || sub == "3.4") && c.Nombre == "ReferenciaBien" {
				lista[i].Opciones = referencias
			}
		}
	}
	writeJSON(w, http.StatusOK, struct {
		lroeapi.RevisionBienes
		Campos      map[string][]lroeapi.CampoBien `json:"campos"`
		Operaciones map[string][]string            `json:"operaciones"`
	}{revision, campos, operaciones})
}

func prepareBien(w http.ResponseWriter, root, dir string, p prepareRequest, config lroeConfig, now func() time.Time) {
	if !importing.TryLock() {
		reply(w, http.StatusConflict, "Ya hay una importación o un envío en marcha")
		return
	}
	defer importing.Unlock()
	titular, err := lroeapi.Leer(dir)
	if err != nil || titular == nil {
		reply(w, http.StatusConflict, "Sube antes el certificado: el expediente va a nombre de su titular")
		return
	}
	semillas, expediente, err := lroeapi.PrepararActuacionBien(root, now(), p.Nombre, titular.Obligado, lroeapi.ActuacionBien{Ejercicio: p.Ejercicio, Subcapitulo: p.Subcapitulo, Operacion: p.Operacion, Clave: p.Clave, Huella: p.Huella, Nota: p.Nota, Campos: p.Campos})
	if err != nil {
		estado := http.StatusBadRequest
		if errors.Is(err, lroeapi.ErrOrigenDesfasado) || strings.HasPrefix(err.Error(), "ya existe ") {
			estado = http.StatusConflict
		}
		reply(w, estado, err.Error())
		return
	}
	if err := config.regenerar(root); err != nil {
		reply(w, http.StatusInternalServerError, "La preparación quedó guardada, pero no se pudo actualizar el resumen: "+err.Error())
		return
	}
	resultadoSemillas := []prepareResult{}
	for _, s := range semillas {
		resultadoSemillas = append(resultadoSemillas, resultado(s))
	}
	writeJSON(w, http.StatusOK, struct {
		Semillas   []prepareResult `json:"semillas"`
		Expediente prepareResult   `json:"expediente"`
	}{resultadoSemillas, resultado(expediente)})
}
