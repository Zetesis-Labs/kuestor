package modelo390

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDomiciliacion390CoincideConZIPOriginal(t *testing.T) {
	carpeta := "testdata/pago-bila/domiciliacion/"
	contexto, err := os.ReadFile(carpeta + "contexto.json")
	if err != nil {
		t.Fatal(err)
	}
	var c ContextoDocumento
	if err := json.Unmarshal(contexto, &c); err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", CodigoPostal: "48000"}, Pago: Pago{IBAN: "ES9121000418450200051332"}, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{"88": 100000, "92": 100000}}
	for k, v := range map[string]Centimos{"96": 21000, "95": 21000, "24": 100000, "25": 21000, "48": 21000, "114": 21000, "98": 21000, "110": 21000, "117": 21000, "87": 100000, "91": 100000} {
		d.Casillas[k] = Importe{Centimos: v, Presente: true}
	}
	r, err := GenerarPresentacion(d, "bila-iva.zip", "C", c)
	if err != nil {
		t.Fatal(err)
	}
	esperado, err := os.ReadFile(carpeta + "original.zip")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Fichero, esperado) {
		t.Fatal("ZIP de domiciliación distinto del Java original")
	}
	if r.Declaracion.Pago != d.Pago {
		t.Fatal("se ha modificado la decisión de pago")
	}
}

func TestDevolucion390SinCuentaReproduceRechazoOriginal(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"113": {Centimos: 29000, Presente: true}}}
	_, err := GenerarPresentacion(d, "bila-iva.zip", "C", ContextoDocumento{})
	if err == nil || !strings.Contains(err.Error(), "412.GRV") {
		t.Fatalf("se esperaba 412.GRV sin cuenta, recibido %v", err)
	}
}

func TestCuentaInvalida390ReproduceRechazoOriginal(t *testing.T) {
	for _, iban := range []string{"ES9221000418450200051332", "ES9121000418440200051332", "DE89370400440532013000", "ES9100000418450200051332"} {
		d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Pago: Pago{IBAN: iban}, Casillas: map[string]Importe{"114": {Centimos: 21000, Presente: true}}}
		_, err := GenerarPresentacion(d, "bila-iva.zip", "C", ContextoDocumento{})
		if err == nil || !strings.Contains(err.Error(), "025.GRV") {
			t.Fatalf("cuenta %s: se esperaba 025.GRV, recibido %v", iban, err)
		}
	}
}

func TestFraccionamientoConcursalConservaFechasOriginales(t *testing.T) {
	d := Declaracion{Fraccionamiento: FraccionamientoConcursal{Desde: "01/01/2025", Hasta: "15/06/2025", Previo: true}}
	campos, err := datosFraccionamientoRIM(d)
	if err != nil {
		t.Fatal(err)
	}
	if campos["Declaracion.FRAC_DESDE"] != "01/01/2025" || campos["Declaracion.FRAC_HASTA"] != "15/06/2025" {
		t.Fatalf("campos concursales: %v", campos)
	}
}

func TestConcursal390CoincideConZIPOriginal(t *testing.T) {
	carpeta := "testdata/pago-bila/concursal/"
	contexto, err := os.ReadFile(carpeta + "contexto.json")
	if err != nil {
		t.Fatal(err)
	}
	var c ContextoDocumento
	if err := json.Unmarshal(contexto, &c); err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", CodigoPostal: "48000"}, Fraccionamiento: FraccionamientoConcursal{Desde: "01/01/2025", Hasta: "15/06/2025"}, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{"88": 100000, "92": 100000}}
	for k, v := range map[string]Centimos{"96": 21000, "95": 21000, "24": 100000, "25": 21000, "48": 21000, "114": 21000, "98": 21000, "110": 21000, "117": 21000, "87": 100000, "91": 100000} {
		d.Casillas[k] = Importe{Centimos: v, Presente: true}
	}
	r, err := GenerarPresentacion(d, "bila-iva.zip", "C", c)
	if err != nil {
		t.Fatal(err)
	}
	esperado, err := os.ReadFile(carpeta + "original.zip")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Fichero, esperado) {
		t.Fatal("ZIP concursal distinto del Java original")
	}
	if r.Declaracion.Fraccionamiento != d.Fraccionamiento {
		t.Fatal("se ha modificado la fraccionamiento concursal")
	}
}

func TestMarcaConcursalSinFechasRechazada(t *testing.T) {
	_, err := datosFraccionamientoRIM(Declaracion{Textos: map[string]string{"1": "X"}})
	if err == nil || !strings.Contains(err.Error(), "469.GRV") {
		t.Fatalf("se esperaba469, recibido %v", err)
	}
}

func TestValidarIBANAceptaLaCuentaCanonicaYRechazaControlErroneo(t *testing.T) {
	if err := ValidarIBAN(""); err != nil {
		t.Fatal(err)
	}
	if err := ValidarIBAN("ES9121000418450200051332"); err != nil {
		t.Fatal(err)
	}
	for _, iban := range []string{"ES9121000418450200051333", "ES91 2100 0418 4502 0005 1332", "FR7630006000011234567890189"} {
		if ValidarIBAN(iban) == nil {
			t.Errorf("%q aceptado", iban)
		}
	}
}
