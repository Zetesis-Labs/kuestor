package modelo349

import (
	"fmt"
	"math"
)

const maximoTotalPresentacion Centimos = 999_999_999_999_999

// CalcularTotales cuenta los registros de presentación y suma sus bases.
// Una rectificación de otros datos produce dos registros y suma la base nueva una vez.
func CalcularTotales(d Declaracion) (Totales, error) {
	t := Totales{NumeroOperaciones: len(d.Operaciones)}
	for _, o := range d.Operaciones {
		n, err := sumarCentimos(t.BaseOperaciones, o.Base)
		if err != nil {
			return Totales{}, fmt.Errorf("total de operaciones: %w", err)
		}
		t.BaseOperaciones = n
		if n > maximoTotalPresentacion || n < -maximoTotalPresentacion {
			return Totales{}, fmt.Errorf("total de operaciones fuera de 15 cifras")
		}
	}
	for _, r := range d.Rectificaciones {
		t.NumeroRectificaciones++
		if r.PorOtrosDatos {
			t.NumeroRectificaciones++
		}
		if r.BaseRectificada.Presente {
			n, err := sumarCentimos(t.BaseRectificaciones, r.BaseRectificada.Centimos)
			if err != nil {
				return Totales{}, fmt.Errorf("total de rectificaciones: %w", err)
			}
			t.BaseRectificaciones = n
		} else {
			n, err := sumarCentimos(t.BaseRectificaciones, r.Rectificada.Base)
			if err != nil {
				return Totales{}, fmt.Errorf("total de rectificaciones: %w", err)
			}
			t.BaseRectificaciones = n
		}
		if t.BaseRectificaciones > maximoTotalPresentacion || t.BaseRectificaciones < -maximoTotalPresentacion {
			return Totales{}, fmt.Errorf("total de rectificaciones fuera de 15 cifras")
		}
	}
	return t, nil
}

func sumarCentimos(a, b Centimos) (Centimos, error) {
	if b > 0 && a > Centimos(math.MaxInt64)-b || b < 0 && a < Centimos(math.MinInt64)-b {
		return 0, fmt.Errorf("desbordamiento de céntimos")
	}
	return a + b, nil
}

// Preparar devuelve una copia de la declaración con los totales derivados del detalle.
func Preparar(d Declaracion) (Declaracion, error) {
	t, err := CalcularTotales(d)
	if err != nil {
		return Declaracion{}, err
	}
	d.Totales = t
	d.TotalesPresentes = true
	return d, nil
}
