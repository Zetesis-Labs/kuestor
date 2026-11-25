package identidadiva

import (
	"reflect"
	"testing"
)

func TestEvaluarIdentidadDeImpresion(t *testing.T) {
	casos := []struct {
		nombre  string
		datos   Datos
		errores []string
		avisos  []string
	}{
		{"nif y nombre vacíos", Datos{}, []string{"095.GRV:NIF", "095.GRV:NOMBRE"}, nil},
		{"nif con checksum erróneo", Datos{NIF: "00000000R", Nombre: "ANA LOPEZ RUIZ"}, []string{"010.GRV:NIF"}, nil},
		{"nombre físico incompleto", Datos{NIF: "00000000T", Nombre: "ANA LOPEZ"}, []string{"012.GRV:NOMBRE"}, nil},
		{"nombre extranjero incompleto", Datos{NIF: "X0000000T", Nombre: "ANA"}, []string{"013.GRV:NOMBRE"}, nil},
		{"epígrafe no entero", Datos{NIF: "00000000T", Nombre: "ANA LOPEZ RUIZ", Epigrafe: "1A"}, []string{"028.GRV:ACT_EPI"}, nil},
		{"epígrafe fuera de sección", Datos{NIF: "00000000T", Nombre: "ANA LOPEZ RUIZ", Epigrafe: "500"}, []string{"132.GRV:ACT_EPI"}, nil},
		{"persona jurídica con sección segunda", Datos{NIF: "B00000000", Nombre: "SOCIEDAD", Epigrafe: "200", Internet: true}, []string{"571.GRV:ACT_EPI"}, nil},
		{"NIF repetido", Datos{NIF: "00000000T", Nombre: "ANA LOPEZ RUIZ", NIFDuplicado: true}, []string{"110.GRV:NIF"}, nil},
		{"NIF jurídico en papel", Datos{NIF: "B00000000", Nombre: "SOCIEDAD"}, nil, []string{"189.AVI:NIF"}},
		{"NIF con signo negativo en el bloque numérico", Datos{NIF: "K-123456X", Nombre: "ANA LOPEZ RUIZ"}, []string{"010.GRV:NIF"}, nil},
		{"NIF con signo positivo en el bloque numérico", Datos{NIF: "K+123456X", Nombre: "ANA LOPEZ RUIZ"}, []string{"010.GRV:NIF"}, nil},
		{"NIF extranjero con letra en el bloque numérico", Datos{NIF: "X12A4567L", Nombre: "ANA LOPEZ RUIZ"}, []string{"010.GRV:NIF"}, nil},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			resultado := Evaluar(caso.datos)
			if codigos := extraer(resultado.Errores); !reflect.DeepEqual(codigos, caso.errores) {
				t.Errorf("errores = %v; esperados %v", codigos, caso.errores)
			}
			if codigos := extraer(resultado.Avisos); !reflect.DeepEqual(codigos, caso.avisos) {
				t.Errorf("avisos = %v; esperados %v", codigos, caso.avisos)
			}
		})
	}
}

func extraer(incidencias []Incidencia) []string {
	var codigos []string
	for _, incidencia := range incidencias {
		codigos = append(codigos, incidencia.Codigo+":"+incidencia.Campo)
	}
	return codigos
}
