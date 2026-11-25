package modelo303

import "testing"

func TestPresentacionConservaCeroManualYProcedencia(t *testing.T) {
	fuente := Procedencia{Referencia: "ajuste-sintetico", Motivo: "Total declarado expresamente a cero"}
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"23": {Centimos: 0, Presente: true}}, Manuales: map[string]Procedencia{"23": fuente}}
	preparado, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	r, err := GenerarPresentacion(preparado, "bila-iva.zip", "C", ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Declaracion.Casillas["23"].Centimos != 0 || !r.Declaracion.Casillas["23"].Presente || r.Declaracion.Manuales["23"] != fuente {
		t.Fatal("se perdió el cero explícito o su procedencia")
	}
	r.Declaracion.Manuales["23"] = Procedencia{Referencia: "otra", Motivo: "otro"}
	if preparado.Manuales["23"] != fuente {
		t.Fatal("la instantánea comparte procedencia mutable")
	}
}
