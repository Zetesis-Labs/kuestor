package servidor

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/perfilfiscal"
)

type revisionROI struct {
	Estado       string `json:"estado"`
	ComprobadoEl string `json:"comprobado_el"`
	Fuente       string `json:"fuente"`
}

type referenciaROI struct {
	Estado       string `json:"estado"`
	Desde        string `json:"desde"`
	Hasta        string `json:"hasta"`
	ComprobadoEl string `json:"comprobado_el"`
	Fuente       string `json:"fuente"`
}

func validarRevisionROI(revision revisionROI) error {
	if !slices.Contains([]string{"desconocido", "no_inscrito", "solicitado", "inscrito", "baja"}, revision.Estado) {
		return fmt.Errorf("situación ROI desconocida")
	}
	if len(revision.Fuente) > 500 || revision.Estado != "desconocido" && strings.TrimSpace(revision.Fuente) == "" {
		return fmt.Errorf("la revisión ROI necesita una fuente de hasta 500 caracteres")
	}
	if revision.ComprobadoEl != "" || revision.Estado != "desconocido" {
		if _, err := time.Parse(time.DateOnly, revision.ComprobadoEl); err != nil {
			return fmt.Errorf("la revisión ROI necesita la fecha de comprobación (AAAA-MM-DD)")
		}
	}
	return nil
}

func completarROI349(raiz string, archivo archivo349, vista *vista349) error {
	vista.RevisionROI = revisionROI{Estado: "desconocido"}
	if revision, ok := archivo.RevisionesROI[clavePeriodo349(vista.Borrador.Periodo)]; ok {
		if err := validarRevisionROI(revision); err != nil {
			return err
		}
		vista.RevisionROI = revision
	}
	configuracion, err := configuracionfiscal.Leer(raiz)
	if err != nil {
		return fmt.Errorf("leer configuración fiscal para el 349: %w", err)
	}
	secciones, err := perfilfiscal.Leer(configuracion.Datos.Perfil)
	if err != nil {
		return fmt.Errorf("leer situación ROI del perfil: %w", err)
	}
	roi := secciones[3]
	estado := roi.Valores["estado_roi"]
	if estado != "desconocido" || roi.Fuente != "" || roi.ComprobadoEl != "" {
		vista.PerfilROI = &referenciaROI{Estado: estado, Desde: roi.Desde, Hasta: roi.Hasta, ComprobadoEl: roi.ComprobadoEl, Fuente: roi.Fuente}
	}
	texto := map[string]string{
		"desconocido": "No consta una revisión de la situación ROI para este período. Comprueba el censo y conserva la fuente; una consulta VIES actual no acredita el alta histórica.",
		"no_inscrito": "Consta no inscrito en ROI durante el período revisado. Revisa la situación censal y las operaciones: la falta de alta no elimina por sí sola la obligación del 349.",
		"solicitado":  "La solicitud de alta en ROI no acredita la inscripción efectiva. Comprueba su resolución y la situación en las fechas de las operaciones.",
		"baja":        "Consta baja en ROI en el período revisado. Comprueba sus fechas: la baja no elimina las obligaciones de operaciones anteriores.",
	}[vista.RevisionROI.Estado]
	if texto != "" {
		vista.Borrador.Avisos = append(vista.Borrador.Avisos, intracomunitarias.Aviso{Codigo: "roi_" + vista.RevisionROI.Estado, Mensaje: texto})
	}
	return nil
}
