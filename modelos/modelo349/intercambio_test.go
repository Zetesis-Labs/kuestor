package modelo349

import (
	"bytes"
	"testing"
)

func TestIntercambioConservaRectificacionYAusencia(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "02", Declarante: Declarante{NIF: "00000000T"},
		Rectificaciones: []Rectificacion{{Ejercicio: 2025, Periodo: "12", Original: Operacion{Base: 1234},
			BaseRectificada: Importe{Centimos: 0, Presente: true}, PorImporte: true}},
		SoporteOriginal: []byte("registro previo")}
	datos, err := GenerarIntercambio(d)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(datos, []byte("\"version\":1")) {
		t.Fatalf("falta versión: %s", datos)
	}
	leida, err := LeerIntercambio(datos)
	if err != nil {
		t.Fatal(err)
	}
	if !leida.Rectificaciones[0].BaseRectificada.Presente || !bytes.Equal(leida.SoporteOriginal, d.SoporteOriginal) {
		t.Fatalf("pérdida de dato al recuperar: %+v", leida)
	}
}
