package lroe

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strconv"
)

// GastoConsultadoSinFactura conserva el registro del 2.2 tal como aparece en la consulta y su huella de revisión.
type GastoConsultadoSinFactura struct {
	Clave  string
	Estado string
	Gasto  GastoSinFactura
	Huella string
	datos  *nodo
}

// LeerGastosSinFacturaConsultados lee registros completos del 2.2 sin perder los campos opcionales.
func LeerGastosSinFacturaConsultados(paginas ...[]byte) ([]GastoConsultadoSinFactura, error) {
	var gastos []GastoConsultadoSinFactura
	vistas := map[string]bool{}
	for i, pagina := range paginas {
		root, err := parse(pagina)
		if err != nil {
			return nil, err
		}
		if root.nombre != GastosSinFactura.respuesta {
			return nil, fmt.Errorf("página %d no es una consulta del 2.2", i+1)
		}
		for _, registro := range root.camino("Gastos").todos("Gasto") {
			datos := registro.hijo("DatosGasto")
			clave, err := claveGastoSinFactura(datos, false)
			if err != nil {
				return nil, err
			}
			if vistas[clave] {
				return nil, fmt.Errorf("consulta con gasto duplicado %s", clave)
			}
			vistas[clave] = true
			renta := datos.hijo("Renta")
			linea, _ := strconv.Atoi(renta.texto("Linea"))
			gasto := GastoSinFactura{FechaOperacion: diaISO(datos.texto("FechaOperacion")), Epigrafe: renta.texto("Epigrafe"), Concepto: renta.texto("Concepto"), Linea: linea, Importe: renta.texto("ImporteGastoIRPF")}
			estado := registro.texto("SituacionRegistro/EstadoRegistro")
			var b bytes.Buffer
			b.WriteString(estado)
			escribirNodo(&b, datos)
			gastos = append(gastos, GastoConsultadoSinFactura{Clave: clave, Estado: estado, Gasto: gasto, Huella: fmt.Sprintf("%x", sha256.Sum256(b.Bytes())), datos: datos})
		}
	}
	return gastos, nil
}

// EscribirGastoSinFacturaConsultado copia un gasto de la consulta para A00 o cambia solo su importe en M00.
func EscribirGastoSinFacturaConsultado(o Obligado, ejercicio, operacion string, g GastoConsultadoSinFactura, importe string) ([]byte, error) {
	if operacion != Alta && operacion != Modificacion {
		return nil, fmt.Errorf("operación %q no es A00 ni M00", operacion)
	}
	var importes map[string]string
	if operacion == Modificacion {
		importes = map[string]string{g.Clave: importe}
	}
	return EscribirGastosSinFacturaConsultados(o, ejercicio, operacion, []GastoConsultadoSinFactura{g}, importes)
}
