package modelo390

import "testing"

func TestEvaluarIdentidadImpresion390(t *testing.T) {
	d := Declaracion{Declarante: Declarante{NIF: "B00000000", Nombre: "SOCIEDAD"}, Actividad: Actividad{Epigrafe: "200"}}
	r := EvaluarIdentidadImpresion(d, ContextoIdentidadImpresion{})
	if len(r.Errores) != 1 || r.Errores[0].Codigo != "571.GRV" {
		t.Fatalf("errores: %+v", r.Errores)
	}
	if len(r.Avisos) != 1 || r.Avisos[0].Codigo != "189.AVI" {
		t.Fatalf("avisos: %+v", r.Avisos)
	}
}
