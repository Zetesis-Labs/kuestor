package expedientes

import (
	"maps"
	"sort"
)

type EstadoDeclaracion struct {
	UltimoIntento      *HechoDeclaracion      `json:"ultimo_intento,omitempty"`
	Estado             string                 `json:"estado"`
	Pago               PagoDeclaracion        `json:"pago"`
	Contraste          *ContrasteDeclaracion  `json:"contraste,omitempty"`
	ActualDifiere      bool                   `json:"actual_difiere"`
	Efectiva           bool                   `json:"efectiva"`
	DocumentoPreparado *DocumentoDeclaracion  `json:"documento_preparado,omitempty"`
	Presentacion       *HechoDeclaracion      `json:"presentacion,omitempty"`
	Resolucion         *ResolucionDeclaracion `json:"resolucion,omitempty"`
}

// EstadoVersion proyecta los hechos sin comparar una presentación histórica contra el libro actual.
func EstadoVersion(v VersionPreparacion, hechos []HechoDeclaracion, actual *Instantanea) EstadoDeclaracion {
	e := EstadoDeclaracion{Estado: "preparado", Pago: PagoDeclaracion{Estado: "pendiente"}}
	if v.Instantanea.Incompleta {
		e.Estado = "en_preparacion"
	}
	if actual != nil {
		e.ActualDifiere = !maps.Equal(v.Instantanea.Cifras, actual.Cifras) || v.Instantanea.Incompleta != actual.Incompleta || v.Instantanea.HuellaDocumento != "" && v.Instantanea.HuellaDocumento != actual.HuellaDocumento
	}
	orden := append([]HechoDeclaracion{}, hechos...)
	sort.SliceStable(orden, func(i, j int) bool { return orden[i].Momento < orden[j].Momento })
	for _, h := range orden {
		validado, err := RegistrarHecho(v, h)
		if err != nil {
			continue
		}
		switch validado.Tipo {
		case "documento_preparado":
			e.DocumentoPreparado = validado.Documento
		case "presentacion":
			e.UltimoIntento = &validado
			if validado.Contraste.Verificado || e.Estado != "verificado" {
				e.Contraste = validado.Contraste
				e.Presentacion = &validado
				if validado.Contraste.Verificado {
					e.Estado = "verificado"
				} else {
					e.Estado = "presentado_pendiente"
				}
			}
		case "pago":
			e.Pago = *validado.Pago
		case "resolucion":
			e.Resolucion = validado.Resolucion
		}
	}
	e.Efectiva = e.Estado == "verificado" && (!v.RequiereResolucion || (e.Resolucion != nil && e.Resolucion.Resultado == "aceptada"))
	if e.Resolucion != nil && e.Resolucion.Resultado == "rechazada" {
		e.Efectiva = false
	}
	return e
}
