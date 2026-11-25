package borradoriva

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
)

func TestSolicitud303UsaContratoOficialYRechazaPeriodoInexistente(t *testing.T) {
	p := Periodo{Modelo: "303", Ejercicio: "2026", Periodo: "3T"}
	persona := Persona{NIF: "99999777A", NombreRazonSocial: "ATILANO", Apellido1: "RODRIGUEZ"}
	peticion, err := PrepararSolicitud("https://api.bizkaia.eus", p, persona)
	if err != nil {
		t.Fatal(err)
	}
	if peticion.Metodo != "POST" || peticion.URL != "https://api.bizkaia.eus/IVA/v1/individual/borradores" || string(peticion.Cuerpo) != "{}" || peticion.Cabeceras["Accept-Language"] != "ES" || !strings.Contains(peticion.Cabeceras["eus-bizkaia-m2m-data"], `"formulario":"5038"`) {
		t.Fatalf("petición inesperada: %+v", peticion)
	}
	p.Periodo = "4T"
	if _, err := PrepararSolicitud("https://api.bizkaia.eus", p, persona); err == nil {
		t.Fatal("el contrato oficial no admite 4T para el 303")
	}
}

func TestCadaCasillaMapeadaProcedeDeUnImporteDelEsquemaOficial(t *testing.T) {
	for modelo, archivo := range map[string]string{"303": "iva-individual-esquema-respuestaRecogida.json", "390": "iva-resumenAnual-esquema-respuestaRecogida.json"} {
		data, err := os.ReadFile("esquemas/" + archivo)
		if err != nil {
			t.Fatal(err)
		}
		var esquema map[string]any
		if err := json.Unmarshal(data, &esquema); err != nil {
			t.Fatal(err)
		}
		codigos := map[string]string{}
		for campo, casilla := range mapaCasillas(modelo) {
			actual := esquema
			for _, parte := range strings.Split(campo, ".") {
				props, ok := actual["properties"].(map[string]any)
				if !ok {
					t.Fatalf("%s %s: no hay propiedades", modelo, campo)
				}
				actual, ok = props[parte].(map[string]any)
				if !ok {
					t.Fatalf("%s %s: no aparece en el esquema", modelo, campo)
				}
			}
			if actual["type"] != "number" {
				t.Errorf("%s %s: no es importe decimal", modelo, campo)
			}
			if previo := codigos[casilla]; previo != "" {
				t.Errorf("%s casilla %s: campos duplicados %s y %s", modelo, casilla, previo, campo)
			}
			codigos[casilla] = campo
		}
	}
}

func TestRecogidaConservaContextoEID(t *testing.T) {
	p := Periodo{Modelo: "390", Ejercicio: "2026", Periodo: "AN"}
	peticion, err := PrepararRecogida("https://api.bizkaia.eus", p, Persona{NIF: "99999777A", NombreRazonSocial: "ATILANO", Apellido1: "RODRIGUEZ"}, "312")
	if err != nil {
		t.Fatal(err)
	}
	if peticion.Metodo != "GET" || peticion.URL != "https://api.bizkaia.eus/IVA/v1/resumenAnual/borradores/312" || len(peticion.Cuerpo) != 0 || !strings.Contains(peticion.Cabeceras["eus-bizkaia-m2m-data"], `"formulario":"5039"`) {
		t.Fatalf("recogida inesperada: %+v", peticion)
	}
}

func TestPersonaFisicaRequierePrimerApellidoYJuridicaLoOmite(t *testing.T) {
	p := Periodo{Modelo: "303", Ejercicio: "2026", Periodo: "1T"}
	if _, err := PrepararSolicitud("https://api.bizkaia.eus", p, Persona{NIF: "99999777A", NombreRazonSocial: "ATILANO"}); err == nil {
		t.Fatal("se aceptó persona física sin primer apellido")
	}
	peticion, err := PrepararSolicitud("https://api.bizkaia.eus", p, Persona{NIF: "A48991713", NombreRazonSocial: "INDUSTRIAS REUNIDAS"})
	if err != nil || strings.Contains(peticion.Cabeceras["eus-bizkaia-m2m-data"], "apellido1") {
		t.Fatalf("persona jurídica: %+v, %v", peticion, err)
	}
}

func TestLecturaCompruebaIdentidadYNoConfundeAusenciaConCero(t *testing.T) {
	periodo := Periodo{Modelo: "303", Ejercicio: "2026", Periodo: "3T"}
	respuesta, err := os.ReadFile("testdata/borrador-303-valido.json")
	if err != nil {
		t.Fatal(err)
	}
	b, err := LeerBorrador(respuesta, periodo, "12345678Z")
	if err != nil {
		t.Fatal(err)
	}
	if b.CorteLROE != "2026-10-15T09:00:00" || casillaDe(b.Casillas, "07") != "100.11" || casillaDe(b.Casillas, "08") != "21.02" {
		t.Fatalf("borrador inesperado: %+v", b)
	}
	comparaciones := Comparar(b, modelos.Simulacion{Modelo: "303", Casillas: []modelos.Casilla{{Casilla: "07", Importe: "100.20"}, {Casilla: "08", Importe: "21.02"}, {Casilla: "30", Importe: "0.00"}, {Casilla: "999", Importe: "1.00"}}})
	if len(comparaciones) != 5 || comparaciones[2].Estado != "sin_dato_oficial" || comparaciones[2].Oficial != nil {
		t.Fatalf("comparaciones inesperadas: %+v", comparaciones)
	}
	if comparaciones[0].Estado != "difiere" || comparaciones[1].Estado != "coincide" {
		t.Fatalf("comparación de 07/08: %+v", comparaciones)
	}
	if comparaciones[3].Casilla != "32" || comparaciones[3].Unidad != "porcentaje" || comparaciones[0].Unidad != "euros" || comparaciones[2].Campo != "liquidacion.ivaDeducible.totalDeducir" {
		t.Fatalf("unidades o fuente de casillas: %+v", comparaciones)
	}
	if _, err := LeerBorrador(respuesta, periodo, "11111111A"); err == nil {
		t.Fatal("se aceptó un borrador de otro obligado")
	}
	var incompleto map[string]any
	if err := json.Unmarshal(respuesta, &incompleto); err != nil {
		t.Fatal(err)
	}
	delete(incompleto, "liquidacion")
	bytesIncompletos, _ := json.Marshal(incompleto)
	if _, err := LeerBorrador(bytesIncompletos, periodo, "12345678Z"); err == nil {
		t.Fatal("se aceptó un borrador sin liquidación")
	}
}

func casillaDe(casillas []CasillaOficial, codigo string) string {
	for _, casilla := range casillas {
		if casilla.Casilla == codigo {
			return casilla.Importe
		}
	}
	return ""
}

func TestCasillasComprasREAGPYOtrosTipos(t *testing.T) {
	for _, caso := range []struct {
		modelo string
		reagp  string
		otros  string
	}{{"303", "59", "62"}, {"390", "151", "154"}} {
		m := mapaCasillas(caso.modelo)
		if got := m["infAdicional.compras.baseREAGP"]; got != caso.reagp {
			t.Errorf("%s REAGP: casilla %s; quiere %s", caso.modelo, got, caso.reagp)
		}
		if got := m["infAdicional.compras.baseOtros"]; got != caso.otros {
			t.Errorf("%s otros tipos: casilla %s; quiere %s", caso.modelo, got, caso.otros)
		}
	}
}

func TestSolicitudYErrorDelEjemploOficial(t *testing.T) {
	s, err := LeerSolicitud([]byte(`{"schema":"https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2025-03-28T09:20:35"}`))
	if err != nil || s.ID != "312" || s.DisponibleDesde != "2025-03-28T09:20:35" {
		t.Fatalf("solicitud oficial: %+v, %v", s, err)
	}
	e, err := LeerError([]byte(`{"errorCode":"B3_00016","descripcionEuskera":"Oraindik ez dago erabilgarri","descripcionCastellano":"El borrador no se ha generado todavía"}`))
	if err != nil || e.Codigo != "B3_00016" || e.Castellano != "El borrador no se ha generado todavía" {
		t.Fatalf("error oficial: %+v, %v", e, err)
	}
	if _, err := LeerError([]byte(`{"errorCode":"B3_00016"}`)); err == nil {
		t.Fatal("se aceptó un error sin descripciones oficiales")
	}
}

func Test390ConservaDecimalesExactosYRechazaOtraIdentidad(t *testing.T) {
	p := Periodo{Modelo: "390", Ejercicio: "2025", Periodo: "AN"}
	respuesta, err := os.ReadFile("testdata/borrador-390-valido.json")
	if err != nil {
		t.Fatal(err)
	}
	respuesta = []byte(strings.Replace(string(respuesta), "100.11", "1000000000000.01", 1))
	b, err := LeerBorrador(respuesta, p, "12345678Z")
	if err != nil || casillaDe(b.Casillas, "24") != "1000000000000.01" || casillaDe(b.Casillas, "25") != "21.02" {
		t.Fatalf("390 oficial: %+v, %v", b, err)
	}
	p.Ejercicio = "2024"
	if _, err := LeerBorrador(respuesta, p, "12345678Z"); err == nil {
		t.Fatal("se aceptó otro ejercicio")
	}
	invalidos := strings.Replace(string(respuesta), "1000000000000.01", "1000000000000.011", 1)
	if _, err := LeerBorrador([]byte(invalidos), Periodo{Modelo: "390", Ejercicio: "2025", Periodo: "AN"}, "12345678Z"); err == nil {
		t.Fatal("se aceptó importe con más de dos decimales")
	}
}

func TestBorradorRechazaImportesFueraDeRangoYContenidoSobrante(t *testing.T) {
	data, err := os.ReadFile("testdata/borrador-303-valido.json")
	if err != nil {
		t.Fatal(err)
	}
	p := Periodo{Modelo: "303", Ejercicio: "2026", Periodo: "3T"}
	for _, valor := range []string{"999999999999999999999999.00", "1e999999999"} {
		invalid := strings.Replace(string(data), "100.11", valor, 1)
		if _, err := LeerBorrador([]byte(invalid), p, "12345678Z"); err == nil {
			t.Fatal("importe fuera del rango en céntimos aceptado", valor)
		}
	}
	if _, err := LeerBorrador(append(data, []byte(` {"otro":"documento"}`)...), p, "12345678Z"); err == nil {
		t.Fatal("JSON adicional aceptado")
	}
}

func TestCompararBorradorNoAcreditaPropuestasDePago(t *testing.T) {
	b := Borrador{Modelo: "390", Casillas: []CasillaOficial{{Casilla: "99", Importe: "21.00"}, {Casilla: "110", Importe: "0.00"}, {Casilla: "48", Importe: "22.00"}}}
	s := modelos.Simulacion{Modelo: "390", CasillasPropuestas: []string{"99", "110"}, Casillas: []modelos.Casilla{{Casilla: "99", Importe: "21.00"}, {Casilla: "110", Importe: "10.00"}, {Casilla: "48", Importe: "21.00"}}}
	c := Comparar(b, s)
	if len(c) != 3 {
		t.Fatalf("faltan casillas: %+v", c)
	}
	for _, v := range c {
		if v.Casilla == "48" {
			if v.Estado != "difiere" {
				t.Fatal("ocultó discrepancia del devengo")
			}
			continue
		}
		if v.Estado != "comparacion_pendiente" || v.Diferencia != nil || v.Simulado == nil || v.Oficial == nil {
			t.Fatalf("comparó propuesta como hecho: %+v", v)
		}
	}
}
