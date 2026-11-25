package datosiva

import (
	"strings"
	"testing"
)

func TestHostCampoValidaNumericosYRellenaVacios(t *testing.T) {
	cp := campo{Nombre: "CP", Longitud: 5, Objeto: "Declarante", Propiedad: "COD_POS", Tipo: "NUM"}
	resultado := campo{Nombre: "RESULTADO", Longitud: 12, Objeto: "Otros", Propiedad: "PDF_RESULTADO", Tipo: "NNE+-"}
	valor := campo{Nombre: "303_VAL_PARTIDA", Longitud: 15, Objeto: "TablaPartidasOUT55", Propiedad: "VAL_PAR", Tipo: "IMP"}
	prorrata := campo{Nombre: "PRO_IM_OP_01", Longitud: 15, Objeto: "PRORRATA", Propiedad: "PDF_OP_01", Tipo: "NE+"}
	casos := []struct {
		nombre   string
		campo    campo
		valor    string
		esperado string
	}{
		{"CP vacío se rellena de ceros", cp, "", "00000"},
		{"CP numérico", cp, "48001", "48001"},
		{"CP con letra", cp, "4800A", ""},
		{"CP con signo", cp, "+4800", ""},
		{"CP con espacio", cp, "480 1", ""},
		{"resultado con signo", resultado, "+00000021000", "*&+00000021000#"},
		{"resultado negativo", resultado, "-00000021000", "*&-00000021000#"},
		{"resultado con letra", resultado, "+0000002100A", ""},
		{"resultado solo signo", resultado, "+", ""},
		{"importe con punto decimal", valor, "210.00", "000000000021000"},
		{"importe con coma", valor, "210,00", ""},
		{"prorrata vacía", prorrata, "", "*@+000000000000000#"},
		{"prorrata con letra", prorrata, "12X", ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			v := map[string]string{caso.campo.Objeto + "." + caso.campo.Propiedad: caso.valor}
			s, err := hostCampo(caso.campo, v)
			if caso.esperado == "" {
				if err == nil || !strings.Contains(err.Error(), "no numérico") {
					t.Fatalf("esperaba rechazo numérico de %q: %q, %v", caso.valor, s, err)
				}
				return
			}
			if err != nil || s != caso.esperado {
				t.Fatalf("hostCampo(%q) = %q, %v; esperaba %q", caso.valor, s, err, caso.esperado)
			}
		})
	}
}

func datosMinimos(nombre string) Datos {
	return Datos{Modelo: "303", Ejercicio: 2026, Periodo: "1T", NIF: "00000000T", Nombre: nombre, Importes: map[string]int64{}, Porcentajes: map[string]int64{}, Marcas: map[string]bool{}, Textos: map[string]string{}, Detalle: map[string]string{}}
}

func TestGenerarXMLRechazaControlesC1YAdmiteLatin1(t *testing.T) {
	contexto := Contexto{Idioma: "C", Fecha: "26/10/2026", Hora: "02:04:11", FechaXML: "20261026", HoraXML: "020411", Sello: "SELLO"}
	if _, err := GenerarXML(datosMinimos("PRUEBA GÓMEZ ANA"), contexto, nil); err != nil {
		t.Fatalf("un nombre Latin-1 debe generarse: %v", err)
	}
	for _, nombre := range []string{"PRUEBA\u0085GOMEZ", "PRUEBA\u009fGOMEZ", "PRUEBA\u007fGOMEZ", "PRUEBA\tGOMEZ"} {
		if _, err := GenerarXML(datosMinimos(nombre), contexto, nil); err == nil {
			t.Fatalf("aceptó un carácter de control en %q", nombre)
		}
	}
	for _, s := range []string{"A\u0085B", "A\u009fB", "A\u007fB"} {
		if _, err := ancho(s, 10, false); err == nil {
			t.Fatalf("ancho aceptó %q", s)
		}
		if _, err := latin1(s); err == nil {
			t.Fatalf("latin1 aceptó %q", s)
		}
	}
	if _, err := latin1("A\r\nB"); err != nil {
		t.Fatalf("latin1 debe admitir CRLF: %v", err)
	}
}

func TestValoresFechaDeIngresoSeisCifrasEsAnoMesDia(t *testing.T) {
	e, err := esquemaModelo("303")
	if err != nil {
		t.Fatal(err)
	}
	v, err := valores(datosMinimos("PRUEBA GOMEZ ANA"), Contexto{Idioma: "C", Fecha: "03/11/2026", Hora: "17:42:46", Sello: "SELLO"}, e)
	if err != nil {
		t.Fatal(err)
	}
	if v["Otros.PDF_FEC_INGRESO_6"] != "261103" || v["Otros.PDF_FEC_INGRESO_8"] != "20261103" {
		t.Fatalf("fechas de ingreso = %q y %q; esperaba 261103 y 20261103", v["Otros.PDF_FEC_INGRESO_6"], v["Otros.PDF_FEC_INGRESO_8"])
	}
}
