package modelo303

import "testing"

func TestEvaluarIdentidadImpresion303(t *testing.T) {
	d := Declaracion{Declarante: Declarante{NIF: "00000000R", Nombre: "ANA"}, Actividad: Actividad{Epigrafe: "5"}}
	r := EvaluarIdentidadImpresion(d, ContextoIdentidadImpresion{Internet: true, NIFDuplicado: true})
	for _, codigo := range []string{"010.GRV", "110.GRV", "012.GRV", "132.GRV"} {
		var encontrado bool
		for _, incidencia := range r.Errores {
			if incidencia.Codigo == codigo {
				encontrado = true
			}
		}
		if !encontrado {
			t.Errorf("falta %s: %+v", codigo, r.Errores)
		}
	}
}
