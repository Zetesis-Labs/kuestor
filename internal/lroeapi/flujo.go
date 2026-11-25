package lroeapi

import (
	"fmt"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
)

// OpcionesPreparar filtra qué esperadas pendientes entran en un expediente.
type OpcionesPreparar struct {
	Nombre    string
	Operacion string
	Regla     string
	Hasta     string
	Ejercicio string
	Aceptadas map[string]bool
}

// PrepararPendientes forma un expediente con las esperadas pendientes que cumplen los filtros, para el obligado del
// certificado guardado en dir. No envía nada.
func PrepararPendientes(root, dir string, momento time.Time, compared []recurrentes.Comparada, o OpcionesPreparar) (*Expediente, error) {
	if o.Nombre == "" {
		return nil, fmt.Errorf("falta el nombre del expediente")
	}
	if o.Operacion == "" {
		o.Operacion = lroe.Alta
	}
	var gastos []lroe.GastoSinFactura
	titles := map[string]string{}
	years := map[string]bool{}
	for _, item := range recurrentes.Pendientes(compared) {
		if o.Aceptadas[item.Gasto.ID()] || recurrentes.Operacion(item) != o.Operacion || (o.Regla != "" && item.Regla != o.Regla) || (o.Hasta != "" && item.Mes > o.Hasta) {
			continue
		}
		if o.Ejercicio != "" && item.Gasto.FechaOperacion[:4] != o.Ejercicio {
			continue
		}
		years[item.Gasto.FechaOperacion[:4]] = true
		gastos = append(gastos, item.Gasto)
		titles[item.Gasto.ID()] = item.Descripcion + " · " + item.Mes
	}
	if len(gastos) == 0 {
		return nil, fmt.Errorf("no hay pendientes para la operación %s con esos filtros", o.Operacion)
	}
	if len(years) > 1 {
		return nil, fmt.Errorf("las pendientes abarcan %d ejercicios y el LROE admite uno por petición: elige el ejercicio", len(years))
	}
	year := o.Ejercicio
	for key := range years {
		year = key
	}
	holder, err := Leer(dir)
	if err != nil {
		return nil, err
	}
	if holder == nil {
		return nil, fmt.Errorf("no hay certificado guardado: súbelo desde el panel")
	}
	return Preparar(root, momento, o.Nombre, holder.Obligado, year, o.Operacion, gastos, titles)
}

// PrepararAnulacionSinFactura forma la anulación (AN0) de gastos sin factura anotados en el libro, por su clave, y la
// semilla que los da de alta tal como están anotados en el entorno de pruebas, donde no existen, para ensayarla. Solo
// se anula un gasto en vigor y todos del mismo ejercicio. No envía nada.
func PrepararAnulacionSinFactura(root string, momento time.Time, nombre string, obligado lroe.Obligado, existentes []recurrentes.Existente,
	claves []string) (semilla, anulacion *Expediente, err error) {
	if len(claves) == 0 {
		return nil, nil, fmt.Errorf("no hay ningún gasto que anular")
	}
	index := map[string]recurrentes.Existente{}
	for _, item := range existentes {
		index[item.Gasto.ID()] = item
	}
	var gastos []lroe.GastoSinFactura
	titles := map[string]string{}
	years := map[string]bool{}
	for _, clave := range claves {
		item, ok := index[clave]
		switch {
		case !ok:
			return nil, nil, fmt.Errorf("%s no está entre los gastos sin factura del libro", clave)
		case item.Estado == "Anulado":
			return nil, nil, fmt.Errorf("%s ya está Anulado en el LROE", clave)
		case !lroe.Reescribible(item.Estado):
			return nil, nil, fmt.Errorf("%s no está en vigor en el LROE: estado %s", clave, item.Estado)
		}
		years[item.Gasto.FechaOperacion[:4]] = true
		gastos = append(gastos, item.Gasto)
		titles[clave] = "Gasto sin factura " + item.Gasto.Concepto + " · " + item.Gasto.FechaOperacion
	}
	if len(years) > 1 {
		return nil, nil, fmt.Errorf("los gastos abarcan %d ejercicios y el LROE admite uno por petición", len(years))
	}
	year := gastos[0].FechaOperacion[:4]
	if semilla, err = preparar(root, momento, nombre+"-semilla", obligado, year, lroe.Alta, gastos, titles, true); err != nil {
		return nil, nil, err
	}
	if anulacion, err = preparar(root, momento.Add(time.Second), nombre, obligado, year, lroe.Anulacion, gastos, titles, false); err != nil {
		return nil, nil, err
	}
	return semilla, anulacion, nil
}
