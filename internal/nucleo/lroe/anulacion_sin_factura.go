package lroe

import (
	"bytes"
	"fmt"
)

// EscribirGastosSinFacturaConsultados forma A00, M00 o AN0 desde registros completos consultados del 2.2.
func EscribirGastosSinFacturaConsultados(o Obligado, ejercicio, operacion string, gastos []GastoConsultadoSinFactura, importes map[string]string) ([]byte, error) {
	if operacion != Alta && operacion != Modificacion && operacion != Anulacion {
		return nil, fmt.Errorf("operación %q no es A00, M00 ni AN0", operacion)
	}
	if len(gastos) == 0 || len(gastos) > 10000 {
		return nil, fmt.Errorf("el envío exige entre 1 y 10000 gastos")
	}
	if operacion != Modificacion && len(importes) != 0 {
		return nil, fmt.Errorf("solo M00 admite importes nuevos")
	}
	if operacion == Modificacion && len(importes) != len(gastos) {
		return nil, fmt.Errorf("M00 necesita un importe por gasto")
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	if operacion == Anulacion {
		fmt.Fprintf(&b, `<lrpfgsfap:LROEPF140GastosSinFacturaAnulacionPeticion xmlns:lrpfgsfap="%s%s">`, esquemas, EsquemaAnulacionGastosSinFactura)
	} else {
		fmt.Fprintf(&b, `<lrpfgsfamp:LROEPF140GastosSinFacturaAltaModifPeticion xmlns:lrpfgsfamp="%s%s">`, esquemas, EsquemaAltaGastosSinFactura)
	}
	header(&b, o, GastosSinFactura, operacion, ejercicio)
	b.WriteString("<Gastos>")
	vistos := make(map[string]bool, len(gastos))
	for _, g := range gastos {
		if !Reescribible(g.Estado) {
			return nil, fmt.Errorf("%s no está en vigor: %s", g.Clave, g.Estado)
		}
		if !fechaValida(g.Gasto.FechaOperacion) || g.Gasto.FechaOperacion[:4] != ejercicio {
			return nil, fmt.Errorf("%s no pertenece al ejercicio %s", g.Clave, ejercicio)
		}
		if g.datos == nil || g.Clave != g.Gasto.ID() {
			return nil, fmt.Errorf("%s no tiene datos de origen", g.Clave)
		}
		identidad, err := claveGastoSinFactura(g.datos, false)
		if err != nil || identidad != g.Clave {
			return nil, fmt.Errorf("%s tiene identidad de origen inconsistente", g.Clave)
		}
		if vistos[g.Clave] {
			return nil, fmt.Errorf("gasto repetido %s", g.Clave)
		}
		vistos[g.Clave] = true
		if operacion == Anulacion {
			fmt.Fprintf(&b, "<Gasto><IDGasto><FechaOperacion>%s</FechaOperacion><Epigrafe>%s</Epigrafe><Concepto>%s</Concepto><Linea>%d</Linea></IDGasto></Gasto>",
				serviceDay(g.Gasto.FechaOperacion), g.Gasto.Epigrafe, g.Gasto.Concepto, g.Gasto.Linea)
			continue
		}
		datos := copiar(g.datos)
		datos.nombre = "Gasto"
		if operacion == Modificacion {
			importe, ok := importes[g.Clave]
			if !ok || !amount.MatchString(importe) {
				return nil, fmt.Errorf("%s: falta importe decimal con dos decimales", g.Clave)
			}
			if centimos(importe) == 0 {
				return nil, fmt.Errorf("B4_2000151: el importe de un gasto sin factura no puede ser 0")
			}
			if centimos(importe) == centimos(g.Gasto.Importe) {
				return nil, fmt.Errorf("%s ya tiene ese importe", g.Clave)
			}
			valor := datos.camino("Renta/ImporteGastoIRPF")
			if valor == nil {
				return nil, fmt.Errorf("%s no tiene ImporteGastoIRPF", g.Clave)
			}
			valor.valor, valor.bruto = importe, importe
		}
		escribirNodo(&b, datos)
	}
	b.WriteString("</Gastos>")
	if operacion == Anulacion {
		b.WriteString("</lrpfgsfap:LROEPF140GastosSinFacturaAnulacionPeticion>")
	} else {
		b.WriteString("</lrpfgsfamp:LROEPF140GastosSinFacturaAltaModifPeticion>")
	}
	return b.Bytes(), nil
}
