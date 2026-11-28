package modelo303

import (
	"bytes"
	"reflect"
	"testing"
)

func TestIntercambio303ConservaDeclaracionCompleta(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA"}, Casillas: map[string]Importe{"07": {0, true}, "08": {123, true}}, Porcentajes: map[string]Milesimas{"32": 12345}, Manuales: map[string]Procedencia{"08": {"factura", "Cuota manual"}}, Marcas: map[string]bool{"1": false}, Textos: map[string]string{"1": "Texto"}, Pago: Pago{IBAN: "ES9121000418450200051332"}, DevengoManual: true}

	datos, err := GenerarIntercambio(d)
	if err != nil {
		t.Fatal(err)
	}
	recuperada, err := LeerIntercambio(datos)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d, recuperada) {
		t.Fatalf("pérdida de estado: %#v != %#v", d, recuperada)
	}
	for _, invalido := range [][]byte{append(append([]byte{}, datos...), []byte("{}")...), bytes.Replace(datos, []byte(`"version":1`), []byte(`"version":2`), 1), bytes.Replace(datos, []byte(`"modelo":"303"`), []byte(`"modelo":"349"`), 1), bytes.Replace(datos, []byte(`"datos":{`), []byte(`"datos":{"desconocido":true,`), 1)} {
		if _, err := LeerIntercambio(invalido); err == nil {
			t.Fatal("se aceptó un formato ambiguo o ajeno")
		}
	}
}

func TestIntercambio303RechazaClavesDuplicadas(t *testing.T) {
	for _, texto := range []string{
		`{"version":1,"modelo":"303","datos":{"Casillas":{"08":{"Centimos":100,"Centimos":200,"Presente":true}}}}`,
		`{"version":1,"modelo":"303","datos":{"Manuales":{"08":{"Referencia":"A","Referencia":"B"}}}}`,
	} {
		if _, err := LeerIntercambio([]byte(texto)); err == nil {
			t.Fatal("aceptó sustitución ambigua de datos")
		}
	}
}

func TestIntercambio303NoReemplazaTextoInvalido(t *testing.T) {
	if _, err := GenerarIntercambio(Declaracion{Declarante: Declarante{Nombre: string([]byte{0xff})}}); err == nil {
		t.Fatal("sustituyó texto inválido por U+FFFD")
	}
}

func TestIntercambio303RechazaSurrogateUnicodeIncompleto(t *testing.T) {
	if _, err := LeerIntercambio([]byte(`{"version":1,"modelo":"303","datos":{"Declarante":{"Nombre":"\ud800"}}}`)); err == nil {
		t.Fatal("sustituyó un escape Unicode incompleto")
	}
}

func TestIntercambio303ConservaUnicodeYEscapesLiterales(t *testing.T) {
	for _, texto := range []string{"🙂", `\ud800`, "á漢字"} {
		datos, err := GenerarIntercambio(Declaracion{Declarante: Declarante{Nombre: texto}})
		if err != nil {
			t.Fatal(err)
		}
		d, err := LeerIntercambio(datos)
		if err != nil || d.Declarante.Nombre != texto {
			t.Fatalf("texto alterado: %q, %v", d.Declarante.Nombre, err)
		}
	}
	d, err := LeerIntercambio([]byte(`{"version":1,"modelo":"303","datos":{"Declarante":{"Nombre":"\ud83d\ude42"}}}`))
	if err != nil || d.Declarante.Nombre != "🙂" {
		t.Fatalf("par válido rechazado: %v", err)
	}
}

func TestIntercambio303RequiereDatosExplicitos(t *testing.T) {
	for _, texto := range []string{`{"version":1,"modelo":"303"}`, `{"version":1,"modelo":"303","datos":null}`} {
		if _, err := LeerIntercambio([]byte(texto)); err == nil {
			t.Fatal("aceptó contenedor sin declaración")
		}
	}
}
