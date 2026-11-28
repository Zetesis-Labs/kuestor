package modelo303

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestRIM303NoDescartaTipoActividadSinCampo(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Actividad: Actividad{Tipo: "X"}}
	_, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}})
	if err == nil || !strings.Contains(err.Error(), "tipo de actividad") {
		t.Fatalf("actividad no documentada silenciada: %v", err)
	}
}

func TestPresentacion303RechazaVersionYPlantillaIncompatibles(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	base := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}
	for _, tc := range []struct {
		nombre string
		mutar  func(*ContextoDocumento)
	}{
		{"version", func(c *ContextoDocumento) { c.VersionOrigen = "OV1.1.1 2-2099" }},
		{"plantilla", func(c *ContextoDocumento) { c.PlantillaPDF = "OTRA.PDF" }},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			c := base
			tc.mutar(&c)
			if _, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: c}); err == nil {
				t.Fatal("RIM aceptó metadatos incompatibles")
			}
			if _, err := GenerarPresentacion(d, "bila-iva.zip", "C", c); err == nil {
				t.Fatal("presentación aceptó metadatos incompatibles")
			}
		})
	}
}

func TestPresentacion303RechazaControlesEnRegistrosRIM(t *testing.T) {
	base := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}
	for _, tc := range []struct {
		nombre string
		mutar  func(*Declaracion, *ContextoDocumento)
	}{
		{"nombre LF", func(d *Declaracion, _ *ContextoDocumento) { d.Declarante.Nombre = "ANA\nGOMEZ PEPE" }},
		{"texto NUL", func(d *Declaracion, _ *ContextoDocumento) { d.Textos = map[string]string{"185": "A\x00B"} }},
		{"referencia CR", func(_ *Declaracion, c *ContextoDocumento) { c.ReferenciaImpresion = "REF\rCAM" }},
		{"referencia DEL", func(_ *Declaracion, c *ContextoDocumento) { c.ReferenciaImpresion = "REF\x7f" }},
		{"sello C0", func(_ *Declaracion, c *ContextoDocumento) { c.SelloElectronico = "BFA\x1fABC" }},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			d, c := base, contexto
			tc.mutar(&d, &c)
			if _, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: c}); err == nil || !strings.Contains(err.Error(), "control") {
				t.Fatalf("RIM aceptó control: %v", err)
			}
			if _, err := GenerarPresentacion(d, "bila-iva.zip", "C", c); err == nil || !strings.Contains(err.Error(), "control") {
				t.Fatalf("presentación aceptó control: %v", err)
			}
		})
	}
}

func TestRegistrosImpresion303CoincidenConJavaOriginal(t *testing.T) {
	b, err := os.ReadFile("testdata/rim/java-303-c.txt")
	if err != nil {
		t.Fatal(err)
	}
	esperado, err := charmap.ISO8859_1.NewDecoder().String(string(b))
	if err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{
		"07": {Centimos: 100000, Presente: true}, "08": {Centimos: 21000, Presente: true}, "23": {Centimos: 21000, Presente: true}, "31": {Centimos: 21000, Presente: true}, "33": {Centimos: 21000, Presente: true}, "36": {Centimos: 21000, Presente: true}, "40": {Centimos: 21000, Presente: true}, "43": {Centimos: 21000, Presente: true},
	}, Porcentajes: map[string]Milesimas{"32": 100000}}
	registros, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S", VersionOrigen: "OV1.1.1 2-2026"}})
	if err != nil {
		t.Fatal(err)
	}
	actual := strings.Join(registros, "\n") + "\n"
	if actual != esperado {
		t.Fatalf("RIM 303 difiere del Java original; primera diferencia: %s", primeraDiferenciaRIM(actual, esperado))
	}
}

func primeraDiferenciaRIM(actual, esperado string) string {
	a := strings.Split(actual, "\n")
	e := strings.Split(esperado, "\n")
	for i := 0; i < len(a) && i < len(e); i++ {
		if a[i] != e[i] {
			return fmt.Sprintf("línea %d: %s | %s", i+1, a[i], e[i])
		}
	}
	return "cantidad de líneas distinta"
}

func TestRIMMatriz303Java(t *testing.T) {
	base := func() Declaracion {
		return Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{
			"07": {Centimos: 100000, Presente: true}, "08": {Centimos: 21000, Presente: true}, "23": {Centimos: 21000, Presente: true}, "31": {Centimos: 21000, Presente: true}, "33": {Centimos: 21000, Presente: true}, "36": {Centimos: 21000, Presente: true}, "40": {Centimos: 21000, Presente: true}, "43": {Centimos: 21000, Presente: true},
		}, Porcentajes: map[string]Milesimas{"32": 100000}}
	}
	casos := []struct {
		nombre, archivo, idioma, periodo, hora, sello string
		cambio                                        func(*Declaracion)
	}{
		{"euskera", "java-303-e.txt", "E", "1T", "02:04:12", "BFA 8C3K5C1J5", nil},
		{"enero", "java-303-enero.txt", "C", "1M", "02:04:32", "BFA JC39EC7B4", nil},
		{"febrero-44", "java-303-febrero-44.txt", "C", "2M", "02:04:32", "BFA 87EK5C939", func(d *Declaracion) {
			d.Casillas["44"] = Importe{Centimos: 500, Presente: true}
			for _, k := range []string{"36", "40", "43"} {
				d.Casillas[k] = Importe{Centimos: 20500, Presente: true}
			}
		}},
		{"compensacion", "java-303-compensacion.txt", "C", "1T", "02:04:53", "BFA I73KE3GA2", func(d *Declaracion) {
			d.Casillas["34"] = Importe{Centimos: 2000, Presente: true}
			for _, k := range []string{"36", "40", "43"} {
				d.Casillas[k] = Importe{Centimos: 19000, Presente: true}
			}
		}},
		{"deducible", "java-303-deducible.txt", "C", "1T", "02:06:04", "BFA D73K3CU53", func(d *Declaracion) {
			for k, v := range map[string]Centimos{"24": 5000, "30": 5000, "56": 50000, "57": 10500, "58": 5000, "65": 50000, "66": 10500, "67": 5000, "98": 50000, "99": 10500, "100": 5000, "31": 16000, "33": 16000, "36": 16000, "40": 16000, "43": 16000} {
				d.Casillas[k] = Importe{Centimos: v, Presente: true}
			}
		}},
		{"sin-actividad", "java-303-sin-actividad.txt", "C", "1T", "02:05:13", "BFA M7E9F326T", func(d *Declaracion) { d.Casillas = nil; d.SinActividad = true }},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			b, err := os.ReadFile("testdata/rim/" + tc.archivo)
			if err != nil {
				t.Fatal(err)
			}
			esperado, err := charmap.ISO8859_1.NewDecoder().String(string(b))
			if err != nil {
				t.Fatal(err)
			}
			d := base()
			d.Periodo = tc.periodo
			if tc.cambio != nil {
				tc.cambio(&d)
			}
			lineas, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: tc.idioma, Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: tc.hora, SelloElectronico: tc.sello}})
			if err != nil {
				t.Fatal(err)
			}
			actual := strings.Join(lineas, "\n") + "\n"
			if actual != esperado {
				t.Fatal(primeraDiferenciaRIM(actual, esperado))
			}
		})
	}
}

func TestRIM303RechazaCasillaSinCampoEnElImpreso(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"9999": {Centimos: 123, Presente: true}}}
	_, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}})
	if err == nil || !strings.Contains(err.Error(), "9999") {
		t.Fatalf("casilla desconocida silenciada: %v", err)
	}
}

func TestRIMColectivo303DistingueIndicesJava(t *testing.T) {
	base := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"07": {Centimos: 100000, Presente: true}, "08": {Centimos: 21000, Presente: true}, "23": {Centimos: 21000, Presente: true}, "31": {Centimos: 21000, Presente: true}, "33": {Centimos: 21000, Presente: true}, "36": {Centimos: 21000, Presente: true}, "40": {Centimos: 21000, Presente: true}, "43": {Centimos: 21000, Presente: true}}, Porcentajes: map[string]Milesimas{"32": 100000}}
	segunda := base
	segunda.Declarante = Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ BEATRIZ"}
	pedidos := []DocumentoPDF{
		{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:09:48", SelloElectronico: "BFA D7E90313A"}},
		{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:09:48", SelloElectronico: "BFA 17EK0327S"}},
	}
	actual, err := GenerarRegistrosImpresionColectivo([]Declaracion{base, segunda}, pedidos)
	if err != nil {
		t.Fatal(err)
	}
	for i, archivo := range []string{"java-303-col-01.txt", "java-303-col-02.txt"} {
		b, err := os.ReadFile("testdata/rim/" + archivo)
		if err != nil {
			t.Fatal(err)
		}
		esperado, err := charmap.ISO8859_1.NewDecoder().String(string(b))
		if err != nil {
			t.Fatal(err)
		}
		texto := strings.Join(actual[i], "\n") + "\n"
		if texto != esperado {
			t.Fatalf("declarante %d: %s", i+1, primeraDiferenciaRIM(texto, esperado))
		}
	}
}
