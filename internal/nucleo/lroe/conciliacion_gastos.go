package lroe

import (
	"fmt"
	"strconv"
	"strings"
)

// VerificarGastosSinFactura contrasta una escritura del 2.2 con las páginas de una consulta posterior.
func VerificarGastosSinFactura(peticion []byte, paginas ...[]byte) ([]Discrepancia, error) {
	if len(paginas) == 0 {
		return nil, fmt.Errorf("sin páginas de consulta para conciliar")
	}
	root, err := parse(peticion)
	if err != nil {
		return nil, err
	}
	anulacion := root.nombre == "LROEPF140GastosSinFacturaAnulacionPeticion"
	if root.nombre != "LROEPF140GastosSinFacturaAltaModifPeticion" && !anulacion {
		return nil, fmt.Errorf("la petición %s no es de escritura del 2.2", root.nombre)
	}
	operacion := root.texto("Cabecera/Operacion")
	if anulacion && operacion != Anulacion || !anulacion && operacion != Alta && operacion != Modificacion {
		return nil, fmt.Errorf("operación %q no admitida para conciliar %s", operacion, root.nombre)
	}
	if root.texto("Cabecera/Modelo") != "140" || root.texto("Cabecera/Subcapitulo") != "2.2" || root.texto("Cabecera/ObligadoTributario/NIF") == "" {
		return nil, fmt.Errorf("la petición no identifica el obligado y el subcapítulo 2.2 del modelo 140")
	}
	enviados := root.camino("Gastos").todos("Gasto")
	if len(enviados) == 0 {
		return nil, fmt.Errorf("la petición no contiene gastos")
	}
	type anotacion struct {
		datos  *nodo
		estado string
	}
	porClave := map[string]anotacion{}
	totalRegistros := -1
	for i, pagina := range paginas {
		consulta, err := parse(pagina)
		if err != nil {
			return nil, err
		}
		p, filas, err := Leer(GastosSinFactura, pagina)
		if err != nil {
			return nil, err
		}
		if p.Numero != i+1 || p.Mas != (i+1 < len(paginas)) || p.Total != len(paginas) && !(p.Total == 0 && len(paginas) == 1 && len(filas) == 0) {
			return nil, fmt.Errorf("consulta incompleta o desordenada en página %d", i+1)
		}
		if totalRegistros >= 0 && totalRegistros != p.Registros {
			return nil, fmt.Errorf("el total de registros cambia entre páginas")
		}
		totalRegistros = p.Registros
		if consulta.hijo("Cabecera") != nil {
			for _, campo := range []string{"Modelo", "Capitulo", "Subcapitulo", "Ejercicio", "ObligadoTributario/NIF"} {
				if consulta.texto("Cabecera/"+campo) != root.texto("Cabecera/"+campo) {
					return nil, fmt.Errorf("la consulta no corresponde a la petición: %s", campo)
				}
			}
		}
		gastos := consulta.camino("Gastos").todos("Gasto")
		if len(gastos) != len(filas) {
			return nil, fmt.Errorf("la consulta declara que no hay registros pero contiene gastos")
		}
		for _, gasto := range gastos {
			datos := gasto.hijo("DatosGasto")
			clave, err := claveGastoSinFactura(datos, false)
			if err != nil {
				return nil, err
			}
			if _, existe := porClave[clave]; existe {
				return nil, fmt.Errorf("gasto duplicado en la consulta: %s", clave)
			}
			porClave[clave] = anotacion{datos: datos, estado: gasto.texto("SituacionRegistro/EstadoRegistro")}
		}
	}
	if len(porClave) != totalRegistros {
		return nil, fmt.Errorf("consulta incompleta: declara %d registros y contiene %d", totalRegistros, len(porClave))
	}
	var discrepancias []Discrepancia
	vistos := map[string]bool{}
	for _, enviado := range enviados {
		clave, err := claveGastoSinFactura(enviado, anulacion)
		if err != nil {
			return nil, err
		}
		if vistos[clave] {
			return nil, fmt.Errorf("gasto duplicado en la petición: %s", clave)
		}
		vistos[clave] = true
		anotado, ok := porClave[clave]
		if !ok {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: "no está en el LROE"})
			continue
		}
		var detalles []string
		estado := "Correcto"
		if anulacion {
			estado = "Anulado"
		}
		if anotado.estado != estado {
			detalles = append(detalles, "está "+anotado.estado)
		}
		if !anulacion {
			for _, c := range diferencias(enviado, anotado.datos) {
				detalles = append(detalles, fmt.Sprintf("%s: enviado %q, anotado %q", c.Campo, c.Antes, c.Despues))
			}
		}
		if len(detalles) > 0 {
			discrepancias = append(discrepancias, Discrepancia{Clave: clave, Detalle: strings.Join(detalles, "; ")})
		}
	}
	return discrepancias, nil
}

func claveGastoSinFactura(datos *nodo, anulacion bool) (string, error) {
	identidad := datos
	if anulacion {
		identidad = datos.hijo("IDGasto")
	}
	fecha := diaISO(identidad.texto("FechaOperacion"))
	renta := identidad.hijo("Renta")
	if anulacion {
		renta = identidad
	}
	linea, err := strconv.Atoi(renta.texto("Linea"))
	if !fechaValida(fecha) || err != nil || linea < 1 || linea > 99 || renta.texto("Epigrafe") == "" || renta.texto("Concepto") == "" {
		return "", fmt.Errorf("gasto sin identidad válida: fecha, epígrafe, concepto y línea")
	}
	if !anulacion && !amount.MatchString(renta.texto("ImporteGastoIRPF")) {
		return "", fmt.Errorf("gasto sin ImporteGastoIRPF válido")
	}
	return (GastoSinFactura{FechaOperacion: fecha, Epigrafe: renta.texto("Epigrafe"), Concepto: renta.texto("Concepto"), Linea: linea}).ID(), nil
}
