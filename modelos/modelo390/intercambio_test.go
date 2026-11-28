package modelo390

import (
	"bytes"
	"reflect"
	"testing"
)

func TestIntercambio390ConservaDeclaracionCompleta(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA"}, Casillas: map[string]Importe{"24": {0, true}, "25": {123, true}}, Porcentajes: map[string]Milesimas{"88": 12345}, Manuales: map[string]Procedencia{"25": {"factura", "Cuota manual"}}, Marcas: map[string]bool{"1": false}, Textos: map[string]string{"1": "Texto"}, Pago: Pago{IBAN: "ES9121000418450200051332"}, DevengoManual: true}
	d.Antecedentes = []Antecedente303{{Ejercicio: 2025, Periodo: "1T", Resultado: Importe{10000, true}, Procedencia: Procedencia{"303", "Declarado; pago desconocido"}}}
	d.Prorratas = []Prorrata{{CNAE: "620", Actividad: "SERVICIOS", Total: 100000, ConDerecho: 34567, Tipo: "G", Porcentaje: 35}}
	d.Facturas = Facturas{Emitidas: []RangoFacturas{{Serie: "A", Inicio: 1, Fin: 3}}, MarcaNoExisten: false, ExistenEmitidas: true}
	d.PorcentajesCalculados = map[string]Milesimas{"88": 100000}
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
	for _, invalido := range [][]byte{append(append([]byte{}, datos...), []byte("{}")...), bytes.Replace(datos, []byte(`"version":1`), []byte(`"version":2`), 1), bytes.Replace(datos, []byte(`"modelo":"390"`), []byte(`"modelo":"349"`), 1), bytes.Replace(datos, []byte(`"datos":{`), []byte(`"datos":{"desconocido":true,`), 1)} {
		if _, err := LeerIntercambio(invalido); err == nil {
			t.Fatal("se aceptó un formato ambiguo o ajeno")
		}
	}
}

func TestIntercambio390RechazaClavesDuplicadas(t *testing.T) {
	for _, texto := range []string{
		`{"version":1,"modelo":"390","datos":{"Casillas":{"08":{"Centimos":100,"Centimos":200,"Presente":true}}}}`,
		`{"version":1,"modelo":"390","datos":{"Manuales":{"08":{"Referencia":"A","Referencia":"B"}}}}`,
	} {
		if _, err := LeerIntercambio([]byte(texto)); err == nil {
			t.Fatal("aceptó sustitución ambigua de datos")
		}
	}
}

func TestIntercambio390NoReemplazaTextoInvalido(t *testing.T) {
	if _, err := GenerarIntercambio(Declaracion{Declarante: Declarante{Nombre: string([]byte{0xff})}}); err == nil {
		t.Fatal("sustituyó texto inválido por U+FFFD")
	}
}

func TestIntercambio390RechazaSurrogateUnicodeIncompleto(t *testing.T) {
	if _, err := LeerIntercambio([]byte(`{"version":1,"modelo":"390","datos":{"Declarante":{"Nombre":"\ud800"}}}`)); err == nil {
		t.Fatal("sustituyó un escape Unicode incompleto")
	}
}

func TestIntercambio390RequiereDatosExplicitos(t *testing.T) {
	for _, texto := range []string{`{"version":1,"modelo":"390"}`, `{"version":1,"modelo":"390","datos":null}`} {
		if _, err := LeerIntercambio([]byte(texto)); err == nil {
			t.Fatal("aceptó contenedor sin declaración")
		}
	}
}
