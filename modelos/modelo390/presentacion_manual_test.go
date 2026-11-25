package modelo390

import "testing"

func TestPresentacionConservaCeroManualYProcedencia(t *testing.T) {
	fuente := Procedencia{Referencia: "ajuste-sintetico", Motivo: "Total declarado expresamente a cero"}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"48": {Centimos: 0, Presente: true}}, Manuales: map[string]Procedencia{"48": fuente}}
	preparado, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	r, err := GenerarPresentacion(preparado, "bila-iva.zip", "C", ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Declaracion.Casillas["48"].Centimos != 0 || !r.Declaracion.Casillas["48"].Presente || r.Declaracion.Manuales["48"] != fuente {
		t.Fatal("se perdió el cero explícito o su procedencia")
	}
	r.Declaracion.Manuales["48"] = Procedencia{Referencia: "otra", Motivo: "otro"}
	if preparado.Manuales["48"] != fuente {
		t.Fatal("la instantánea comparte procedencia mutable")
	}
}

func TestCicloEditor390ConservaProcedenciaYAislaTexto(t *testing.T) {
	fuente := Procedencia{Referencia: "ajuste-publico", Motivo: "Cero decidido expresamente"}
	original := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"48": {Presente: true}}, Manuales: map[string]Procedencia{"48": fuente}, Textos: map[string]string{"1": ""}}
	guardado, err := GenerarIntercambio(original)
	if err != nil {
		t.Fatal(err)
	}
	editado, err := LeerIntercambio(guardado)
	if err != nil {
		t.Fatal(err)
	}
	preparado, err := Preparar(editado)
	if err != nil {
		t.Fatal(err)
	}
	preparado.Textos["1"] = "X"
	if editado.Textos["1"] != "" || original.Textos["1"] != "" {
		t.Fatal("Preparar comparte el mapa de textos del editor")
	}
	preparado.Textos["1"] = ""
	presentacion, err := GenerarPresentacion(preparado, "bila-iva.zip", "C", ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"})
	if err != nil {
		t.Fatal(err)
	}
	if presentacion.Declaracion.Manuales["48"] != fuente || !presentacion.Declaracion.Casillas["48"].Presente {
		t.Fatal("el ciclo de edición perdió la procedencia o el cero explícito")
	}
	presentacion.Declaracion.Textos["1"] = "X"
	if preparado.Textos["1"] != "" {
		t.Fatal("la presentación comparte textos con la declaración preparada")
	}
}
