package modelo303

import (
	"fmt"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/datosiva"
)

type Pago struct{ IBAN string }

// ValidarIBAN comprueba una cuenta nacional con el criterio que después exige la presentación.
func ValidarIBAN(iban string) error {
	_, err := datosiva.CamposCuenta(iban)
	return err
}

func cuentaPago(d Declaracion) string {
	if leer(d.Casillas, "40") == 0 && leer(d.Casillas, "39") == 0 {
		return ""
	}
	return d.Pago.IBAN
}

func datosPagoRIM(d Declaracion) (map[string]string, error) {
	if leer(d.Casillas, "39") != 0 && leer(d.Casillas, "43") == 0 && cuentaPago(d) == "" {
		return nil, fmt.Errorf("412.GRV: devolución sin cuenta bancaria")
	}
	campos, err := datosiva.CamposCuenta(cuentaPago(d))
	if err != nil {
		return nil, err
	}
	for _, k := range []string{"Declaracion.CODENT", "Declaracion.CODSUC", "Declaracion.DIGCON", "Declaracion.NUMCTA", "Otros.PDF_DOMICILIACION"} {
		delete(campos, k)
	}
	return campos, nil
}

func datosFraccionamientoRIM(d Declaracion) (map[string]string, error) {
	f := d.Fraccionamiento
	if f.Desde == "" && f.Hasta == "" && d.Textos["185"] != "X" && d.Textos["185"] != "S" {
		return map[string]string{}, nil
	}
	if f.Desde == "" || f.Hasta == "" {
		return nil, fmt.Errorf("469.GRV: faltan fechas del fraccionamiento concursal")
	}
	desde, err := time.Parse("02/01/2006", f.Desde)
	if err != nil {
		return nil, fmt.Errorf("471.GRV: fecha inicial concursal inválida")
	}
	hasta, err := time.Parse("02/01/2006", f.Hasta)
	if err != nil {
		return nil, fmt.Errorf("471.GRV: fecha final concursal inválida")
	}
	if hasta.Before(desde) {
		return nil, fmt.Errorf("472.GRV: intervalo concursal invertido")
	}
	return map[string]string{"Declaracion.FRAC_DESDE": f.Desde, "Declaracion.FRAC_HASTA": f.Hasta}, nil
}
