package perfilfiscal

import (
	"encoding/json"
	"testing"
)

const heredado = `{"version":1,"identidad":{"valor":{"nif":"12345678Z"}},"otro":{"x":2},"actividad":{"valor":{"forma":"autonomo","numero_actividades_para_conciliacion":1,"cnae_documentado_2025":"6201","ajeno":true},"estado":"documentado","verificado_el":"2026-10-18","fuentes":["alta","renta"],"nota":"anterior"},"iva":{"valor":{"modelo_periodico":"303","tributacion_bizkaia_ultima_declaracion_porcentaje":"100.00"},"estado":"documentado","verificado_el":"2026-10-18","fuentes":["303"]},"irpf":{"valor":{"metodo":"estimacion_directa","porcentaje_minoracion_futuro":null},"estado":"documentado","verificado_el":"2026-10-18","fuentes":["renta"]},"roi":{"valor":{"inscrito":false,"alta_solicitada":null,"verificacion_vies":null},"estado":"confirmado_por_titular","verificado_el":"2026-10-18","fuentes":["titular"]}}`

func TestLeerPerfilHeredado(t *testing.T) {
	secciones, err := Leer(json.RawMessage(heredado))
	if err != nil {
		t.Fatal(err)
	}
	if len(secciones) != 4 {
		t.Fatalf("secciones: %d", len(secciones))
	}
	if secciones[0].Valores["numero_actividades_para_conciliacion"] != "1" || secciones[0].Fuente != "alta, renta" {
		t.Fatalf("actividad: %+v", secciones[0])
	}
	if secciones[3].Valores["estado_roi"] != "no_inscrito" {
		t.Fatalf("roi: %+v", secciones[3])
	}
}

func TestLeerRechazaMetadatosMalTipados(t *testing.T) {
	for _, caso := range []struct{ nombre, dato string }{
		{"fecha numérica", `{"actividad":{"vigente_desde":20261025}}`},
		{"fuentes como texto", `{"actividad":{"fuentes":"alta"}}`},
		{"fuente no textual", `{"actividad":{"fuentes":["alta",7]}}`},
		{"estado ROI numérico", `{"roi":{"valor":{"estado_roi":4,"inscrito":true}}}`},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := Leer(json.RawMessage(caso.dato)); err == nil {
				t.Error("el perfil mal tipado se leyó como válido")
			}
		})
	}
	for _, dato := range []string{`{}`, `{"actividad":{"vigente_desde":null,"fuentes":null},"roi":{"valor":{"estado_roi":null}}}`} {
		if _, err := Leer(json.RawMessage(dato)); err != nil {
			t.Errorf("legado con ausentes o null: %v", err)
		}
	}
}

func TestCatalogoNoPublicaCNAELegadoDeEjercicioFijo(t *testing.T) {
	secciones, _ := Leer(json.RawMessage(heredado))
	if _, existe := secciones[0].Valores["cnae_documentado_2025"]; existe {
		t.Fatal("CNAE heredado expuesto como editable")
	}
	for _, campo := range CatalogoSecciones()[0].Campos {
		if campo.Clave == "cnae_documentado_2025" {
			t.Fatal("campo CNAE de ejercicio fijo publicado")
		}
	}
}

func TestAplicarConservaCamposAjenosYSeccionesSinCambios(t *testing.T) {
	secciones, _ := Leer(json.RawMessage(heredado))
	secciones[1].Valores["modelo_periodico"] = "322"
	secciones[1].Desde = "2027-01-01"
	secciones[1].Fuente = "censo_2027"
	secciones[1].ComprobadoEl = "2027-01-02"
	actualizado, err := Aplicar(json.RawMessage(heredado), secciones, "2027-01-03")
	if err != nil {
		t.Fatal(err)
	}
	var antes, despues map[string]json.RawMessage
	_ = json.Unmarshal([]byte(heredado), &antes)
	_ = json.Unmarshal(actualizado, &despues)
	for _, clave := range []string{"identidad", "otro", "actividad", "irpf", "roi"} {
		if string(antes[clave]) != string(despues[clave]) {
			t.Errorf("%s cambió", clave)
		}
	}
	var iva struct {
		Valor   map[string]any `json:"valor"`
		Desde   string         `json:"vigente_desde"`
		Fuentes []string       `json:"fuentes"`
	}
	_ = json.Unmarshal(despues["iva"], &iva)
	if iva.Valor["modelo_periodico"] != "322" || iva.Valor["tributacion_bizkaia_ultima_declaracion_porcentaje"] != "100.00" || iva.Desde != "2027-01-01" || len(iva.Fuentes) != 1 || iva.Fuentes[0] != "censo_2027" {
		t.Fatalf("iva: %+v", iva)
	}
}

func TestAplicarExigeEvidenciaSoloSiCambia(t *testing.T) {
	secciones, _ := Leer(json.RawMessage(heredado))
	if _, err := Aplicar(json.RawMessage(heredado), secciones, "2027-01-03"); err != nil {
		t.Fatal(err)
	}
	secciones[0].Valores["forma"] = "sociedad"
	if _, err := Aplicar(json.RawMessage(heredado), secciones, "2027-01-03"); err == nil {
		t.Fatal("falta fecha de efecto")
	}
}

func TestROIConservaIncertidumbreYCamposHeredados(t *testing.T) {
	secciones, _ := Leer(json.RawMessage(heredado))
	roi := &secciones[3]
	roi.Valores["estado_roi"] = "solicitado"
	roi.Desde = "2027-02-01"
	roi.Fuente = "solicitud_036"
	roi.ComprobadoEl = "2027-02-02"
	actualizado, err := Aplicar(json.RawMessage(heredado), secciones, "2027-02-03")
	if err != nil {
		t.Fatal(err)
	}
	var raiz map[string]json.RawMessage
	_ = json.Unmarshal(actualizado, &raiz)
	var seccion struct {
		Valor map[string]json.RawMessage `json:"valor"`
	}
	_ = json.Unmarshal(raiz["roi"], &seccion)
	if string(seccion.Valor["inscrito"]) != "null" || string(seccion.Valor["alta_solicitada"]) != "null" || string(seccion.Valor["estado_roi"]) != `"solicitado"` {
		t.Fatalf("roi: %+v", seccion.Valor)
	}
}

func TestAplicarRechazaCamposNoEditablesYPorcentajesNoDecimales(t *testing.T) {
	for _, caso := range []struct {
		seccion      int
		clave, valor string
	}{
		{0, "nif", "12345678Z"},
		{1, "tributacion_bizkaia_ultima_declaracion_porcentaje", "55,2"},
		{1, "tributacion_bizkaia_ultima_declaracion_porcentaje", "101"},
		{3, "estado_roi", "inventado"},
	} {
		secciones, _ := Leer(json.RawMessage(heredado))
		secciones[caso.seccion].Valores[caso.clave] = caso.valor
		secciones[caso.seccion].Desde = "2027-01-01"
		secciones[caso.seccion].Fuente = "declaracion"
		secciones[caso.seccion].ComprobadoEl = "2027-01-02"
		if _, err := Aplicar(json.RawMessage(heredado), secciones, "2027-01-03"); err == nil {
			t.Errorf("aceptó %s=%s", caso.clave, caso.valor)
		}
	}
}

func TestNumeroActividadesNoCorrompeJSONConCerosIniciales(t *testing.T) {
	secciones, err := Leer([]byte(heredado))
	if err != nil {
		t.Fatal(err)
	}
	secciones[0].Valores["numero_actividades_para_conciliacion"] = "01"
	secciones[0].Desde = "2026-01-01"
	actualizado, err := Aplicar([]byte(heredado), secciones, "2026-10-25")
	if err != nil {
		t.Fatal(err)
	}
	leidas, err := Leer(actualizado)
	if err != nil {
		t.Fatal(err)
	}
	if leidas[0].Valores["numero_actividades_para_conciliacion"] != "1" {
		t.Fatal("perdió el número de actividades")
	}
}
