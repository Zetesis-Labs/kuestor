package modelo303

import "github.com/Zetesis-Labs/kuestor/modelos/internal/identidadiva"

type ContextoIdentidadImpresion struct {
	Internet     bool
	NIFDuplicado bool
}

// EvaluarIdentidadImpresion comprueba la identidad exigida al imprimir un 303.
func EvaluarIdentidadImpresion(d Declaracion, contexto ContextoIdentidadImpresion) ResultadoValidacionFiscal {
	resultado := identidadiva.Evaluar(identidadiva.Datos{
		NIF: d.Declarante.NIF, Nombre: d.Declarante.Nombre, Epigrafe: d.Actividad.Epigrafe,
		Internet: contexto.Internet, NIFDuplicado: contexto.NIFDuplicado,
	})
	convertir := func(entrada []identidadiva.Incidencia) []Incidencia {
		var salida []Incidencia
		for _, incidencia := range entrada {
			campo := "declarante.nif"
			switch incidencia.Campo {
			case "NOMBRE":
				campo = "declarante.nombre"
			case "ACT_EPI":
				campo = "actividad.epigrafe"
			}
			salida = append(salida, Incidencia{Codigo: incidencia.Codigo, Campo: campo, Mensaje: mensajeIdentidad303(incidencia.Codigo)})
		}
		return salida
	}
	return ResultadoValidacionFiscal{Errores: convertir(resultado.Errores), Avisos: convertir(resultado.Avisos)}
}

func mensajeIdentidad303(codigo string) string {
	switch codigo {
	case "095.GRV":
		return "Dato obligatorio para imprimir"
	case "010.GRV":
		return "NIF inválido"
	case "012.GRV", "013.GRV":
		return "Nombre incompleto"
	case "028.GRV", "132.GRV", "571.GRV":
		return "Epígrafe incompatible"
	case "110.GRV":
		return "NIF repetido en el lote"
	case "189.AVI":
		return "Aviso de NIF jurídico en impresión no telemática"
	}
	return "Identidad inválida para imprimir"
}
