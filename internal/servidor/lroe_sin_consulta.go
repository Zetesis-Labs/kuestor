package servidor

import (
	"errors"
	"net/http"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

const (
	cabeceraMotivo        = "X-Kuestor-Motivo"
	motivoSinConsultaLroe = "sin-consulta-lroe"
)

func falloDeRevision(w http.ResponseWriter, err error) {
	if errors.Is(err, lroeapi.ErrSinConsulta) {
		w.Header().Set(cabeceraMotivo, motivoSinConsultaLroe)
		reply(w, http.StatusConflict, "Todavía no hay ninguna consulta del LROE de este obligado: sincroniza el libro para ver aquí sus anotaciones")
		return
	}
	reply(w, http.StatusConflict, err.Error())
}
