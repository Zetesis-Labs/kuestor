package modelo303

import "strings"

type Procedencia struct {
	Referencia string
	Motivo     string
}

func validarManuales(d Declaracion) []Incidencia {
	var errores []Incidencia
	for codigo, fuente := range d.Manuales {
		importe, hayImporte := d.Casillas[codigo]
		_, hayPorcentaje := d.Porcentajes[codigo]
		if (!hayImporte || !importe.Presente) && !hayPorcentaje {
			errores = append(errores, Incidencia{"manual_sin_valor", codigo, "La casilla manual necesita un importe presente o porcentaje explícito"})
		}
		if strings.TrimSpace(fuente.Referencia) == "" || strings.TrimSpace(fuente.Motivo) == "" {
			errores = append(errores, Incidencia{"manual_sin_fuente", codigo, "La casilla manual necesita referencia y motivo"})
		}
	}
	return errores
}
