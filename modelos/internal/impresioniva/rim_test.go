package impresioniva

import (
	"strings"
	"testing"
)

func datosRIM(nombre string) (Datos, Contexto) {
	d := Datos{Modelo: "303", Ejercicio: 2026, Periodo: "1T", NIF: "00000000T", Nombre: nombre, Casillas: map[string]Valor{}, Porcentajes: map[string]int64{}, Marcas: map[string]bool{}, Textos: map[string]string{}, Otros: map[string]string{}}
	c := Contexto{Idioma: "C", Fecha: "26/10/2026", Hora: "02:04:11", Sello: "SELLO", VersionOrigen: "OV1.1.1 2-2026", PlantillaPDF: "YBIVA25.PDF"}
	return d, c
}

func TestGenerarRIMRechazaComillaSimpleEnAtributos(t *testing.T) {
	d, c := datosRIM("O DONNELL")
	if _, err := GenerarRIM(d, c); err != nil {
		t.Fatalf("el caso base debe generarse: %v", err)
	}
	d, c = datosRIM("O'DONNELL")
	if _, err := GenerarRIM(d, c); err == nil || !strings.Contains(err.Error(), "comilla") {
		t.Fatalf("un nombre con apóstrofo debe rechazarse: %v", err)
	}
	for nombre, cambio := range map[string]func(*Contexto){
		"referencia": func(c *Contexto) { c.Referencia = "A'B" },
		"fecha":      func(c *Contexto) { c.Fecha = "26/10/'26" },
		"hora":       func(c *Contexto) { c.Hora = "02'04" },
		"plantilla":  func(c *Contexto) { c.PlantillaPDF = "YBIVA25'.PDF" },
		"sello":      func(c *Contexto) { c.Sello = "SE'LLO" },
	} {
		d, c := datosRIM("O DONNELL")
		cambio(&c)
		if _, err := GenerarRIM(d, c); err == nil || !strings.Contains(err.Error(), "comilla") {
			t.Fatalf("%s con apóstrofo debe rechazarse: %v", nombre, err)
		}
	}
}

func TestGenerarRIMRechazaControlesC1(t *testing.T) {
	for _, nombre := range []string{"PRUEBA\u0085GOMEZ", "PRUEBA\u009fGOMEZ", "PRUEBA\u007fGOMEZ"} {
		d, c := datosRIM(nombre)
		if _, err := GenerarRIM(d, c); err == nil || !strings.Contains(err.Error(), "control") {
			t.Fatalf("%q debe rechazarse como control: %v", nombre, err)
		}
	}
	d, c := datosRIM("PRUEBA GÓMEZ AÑA")
	if _, err := GenerarRIM(d, c); err != nil {
		t.Fatalf("Latin-1 debe admitirse: %v", err)
	}
}
