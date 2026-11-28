package modelo390

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestRIM390NoDescartaTipoActividadSinCampo(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Actividad: Actividad{Tipo: "X"}}
	_, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}})
	if err == nil || !strings.Contains(err.Error(), "tipo de actividad") {
		t.Fatalf("actividad no documentada silenciada: %v", err)
	}
}

func TestPresentacion390RechazaVersionYPlantillaIncompatibles(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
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

func TestPresentacion390RechazaControlesEnRegistrosRIM(t *testing.T) {
	base := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}
	for _, tc := range []struct {
		nombre string
		mutar  func(*Declaracion, *ContextoDocumento)
	}{
		{"nombre LF", func(d *Declaracion, _ *ContextoDocumento) { d.Declarante.Nombre = "ANA\nGOMEZ PEPE" }},
		{"texto NUL", func(d *Declaracion, _ *ContextoDocumento) { d.Textos = map[string]string{"1": "A\x00B"} }},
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

func TestRIM390ConservaDescripcionOctavaComoJava(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Prorratas: make([]Prorrata, 8)}
	d.Prorratas[7].Actividad = "ACTIVIDAD OCTAVA"
	lineas, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(lineas, "\n"), "ACTIVIDAD OCTAVA") {
		t.Fatal("el RIM original incluye la descripción octava")
	}
}

func TestRegistrosImpresion390CoincidenConJavaOriginal(t *testing.T) {
	b, err := os.ReadFile("testdata/rim/java-390-c.txt")
	if err != nil {
		t.Fatal(err)
	}
	esperado, err := charmap.ISO8859_1.NewDecoder().String(string(b))
	if err != nil {
		t.Fatal(err)
	}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, SinActividad: true, Porcentajes: map[string]Milesimas{"88": 100000, "92": 100000}}
	registros, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:01:40", SelloElectronico: "BFA 973K838C3", VersionOrigen: "OV1.1.1 2-2023"}})
	if err != nil {
		t.Fatal(err)
	}
	actual := strings.Join(registros, "\n") + "\n"
	if actual != esperado {
		a, e := strings.Split(actual, "\n"), strings.Split(esperado, "\n")
		for i := 0; i < len(a) && i < len(e); i++ {
			if a[i] != e[i] {
				t.Fatalf("RIM 390 línea %d: %q frente a %q", i+1, a[i], e[i])
			}
		}
		t.Fatal(fmt.Sprintf("RIM 390: %d frente a %d líneas", len(a), len(e)))
	}
}

func TestRIMMatriz390Java(t *testing.T) {
	interior := func() Declaracion {
		return Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{
			"24": {Centimos: 100000, Presente: true}, "25": {Centimos: 21000, Presente: true}, "48": {Centimos: 21000, Presente: true}, "95": {Centimos: 21000, Presente: true}, "96": {Centimos: 21000, Presente: true}, "87": {Centimos: 100000, Presente: true}, "98": {Centimos: 21000, Presente: true}, "91": {Centimos: 100000, Presente: true}, "110": {Centimos: 21000, Presente: true}, "114": {Centimos: 21000, Presente: true}, "117": {Centimos: 21000, Presente: true},
		}, Porcentajes: map[string]Milesimas{"88": 100000, "92": 100000}}
	}
	casos := []struct {
		nombre, archivo, idioma, hora, sello string
		sinActividad                         bool
	}{
		{"interior-c", "java-390-interior-c.txt", "C", "02:05:20", "BFA TCE94CHR0", false},
		{"interior-e", "java-390-interior-e.txt", "E", "02:06:04", "BFA DC393360P", false},
		{"sin-actividad-e", "java-390-sin-actividad-e.txt", "E", "02:05:34", "BFA 6C394CR11", true},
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
			d := interior()
			if tc.sinActividad {
				d.Casillas = nil
				d.SinActividad = true
			}
			lineas, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: tc.idioma, Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: tc.hora, SelloElectronico: tc.sello}})
			if err != nil {
				t.Fatal(err)
			}
			actual := strings.Join(lineas, "\n") + "\n"
			if actual != esperado {
				a, e := strings.Split(actual, "\n"), strings.Split(esperado, "\n")
				for i := 0; i < len(a) && i < len(e); i++ {
					if a[i] != e[i] {
						t.Fatalf("RIM 390 línea %d: %q frente a %q", i+1, a[i], e[i])
					}
				}
				t.Fatalf("RIM 390: %d frente a %d líneas", len(a), len(e))
			}
		})
	}
}

func TestRIMColectivo390DistingueIndicesJava(t *testing.T) {
	base := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, Casillas: map[string]Importe{"24": {Centimos: 100000, Presente: true}, "25": {Centimos: 21000, Presente: true}, "48": {Centimos: 21000, Presente: true}, "95": {Centimos: 21000, Presente: true}, "96": {Centimos: 21000, Presente: true}, "87": {Centimos: 100000, Presente: true}, "98": {Centimos: 21000, Presente: true}, "91": {Centimos: 100000, Presente: true}, "110": {Centimos: 21000, Presente: true}, "114": {Centimos: 21000, Presente: true}, "117": {Centimos: 21000, Presente: true}}, Porcentajes: map[string]Milesimas{"88": 100000, "92": 100000}}
	segunda := base
	segunda.Declarante = Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ BEATRIZ"}
	pedidos := []DocumentoPDF{
		{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:09:48", SelloElectronico: "BFA D73K0C687"}},
		{Tipo: DocumentoNetImpreso, Idioma: "C", Contexto: ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:09:48", SelloElectronico: "BFA ECEK0C0IA"}},
	}
	actual, err := GenerarRegistrosImpresionColectivo([]Declaracion{base, segunda}, pedidos)
	if err != nil {
		t.Fatal(err)
	}
	for i, archivo := range []string{"java-390-col-01.txt", "java-390-col-02.txt"} {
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
			t.Fatalf("declarante %d: RIM difiere", i+1)
		}
	}
}

func TestPresentacion390ConservaOchoProrratasAunqueLaHojaSoloMuestreSiete(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	for i := 1; i <= 8; i++ {
		d.Prorratas = append(d.Prorratas, Prorrata{CNAE: "620", Actividad: fmt.Sprintf("ACTIVIDAD SINTETICA %d", i), Tipo: "G", Total: 100000, ConDerecho: 50000, Porcentaje: 50})
	}
	r, err := GenerarPresentacion(d, "bila-iva.zip", "C", ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA PRUEBA"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(r.XML), "ACTIVIDAD SINTETICA 8") || !strings.Contains(string(r.XML), "PR_CNAE_08") {
		t.Fatal("la octava fila debe permanecer en el XML")
	}
}

func TestPresentacion390RechazaLaDecimaProrrataQueJavaDescarta(t *testing.T) {
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}}
	for i := 1; i <= 10; i++ {
		d.Prorratas = append(d.Prorratas, Prorrata{CNAE: "620", Actividad: fmt.Sprintf("ACTIVIDAD %d", i), Tipo: "G", Total: 10000, ConDerecho: 5000, Porcentaje: 50})
	}
	_, err := GenerarPresentacion(d, "bila-iva.zip", "C", ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA PRUEBA"})
	if err == nil || !strings.Contains(err.Error(), "nueve") {
		t.Fatalf("no debe perder la décima fila: %v", err)
	}
	datos, err := GenerarIntercambio(d)
	if err != nil {
		t.Fatal(err)
	}
	recuperada, err := LeerIntercambio(datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(recuperada.Prorratas) != 10 {
		t.Fatal("el intercambio completo debe conservar las diez filas")
	}
}
