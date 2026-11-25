package jsonorden

import (
	"encoding/json"
	"testing"
)

func object(pairs ...any) *Object {
	o := &Object{}
	for i := 0; i < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

func TestFormatoDeJsonDumpsConIndentacionDeDos(t *testing.T) {
	value := object("b", 1, "a", []any{1, "x", nil, true, false}, "vacio", &Object{}, "lista", []any{},
		"n", object("z", &Object{}))
	want := "{\n  \"b\": 1,\n  \"a\": [\n    1,\n    \"x\",\n    null,\n    true,\n    false\n  ],\n  \"vacio\": {},\n  \"lista\": [],\n  \"n\": {\n    \"z\": {}\n  }\n}"
	if got := string(Marshal(value)); got != want {
		t.Errorf("\n%s", got)
	}
}

func TestTextosSinEscaparLoQuePythonDejaTalCual(t *testing.T) {
	value := []string{"comillas \" y \\ barra", "línea\nnueva\ttab\r\b\f", "ctl\x01\x1f\x7f", "<a>&b",
		"sep  ", "ñ España €"}
	want := "[\n  \"comillas \\\" y \\\\ barra\",\n  \"línea\\nnueva\\ttab\\r\\b\\f\",\n  \"ctl\\u0001\\u001f\u007f\",\n  \"<a>&b\",\n  \"sep  \",\n  \"ñ España €\"\n]"
	if got := string(Marshal(value)); got != want {
		t.Errorf("\n%s", got)
	}
}

func TestFlotantesComoReprDePython(t *testing.T) {
	value := []float64{10.0, 6.3, 1e16, 1.5e-05, 0.0001, negativeZero(), 1234567890123456.0, 23.3, sum(0.1, 0.2)}
	want := "[\n  10.0,\n  6.3,\n  1e+16,\n  1.5e-05,\n  0.0001,\n  -0.0,\n  1234567890123456.0,\n  23.3,\n  0.30000000000000004\n]"
	if got := string(Marshal(value)); got != want {
		t.Errorf("\n%s", got)
	}
}

func sum(a, b float64) float64 { return a + b }

func negativeZero() float64 {
	zero := 0.0
	return -zero
}

type extra struct {
	Casillas *Object `json:"casillas"`
	Total    int     `json:"total"`
}

type record struct {
	ID       string      `json:"id"`
	Importe  json.Number `json:"importe"`
	Columnas []string    `json:"columnas,opcional"`
	Nota     *string     `json:"nota"`
	Vacia    []string    `json:"vacia"`
	*extra
	Cierre bool `json:"cierre"`
	Marca  bool `json:"marca,opcional"`
}

func TestEstructurasEnOrdenConCamposOpcionalesEIncrustados(t *testing.T) {
	plain := record{ID: "a", Importe: "743.940"}
	if got := string(Marshal(plain)); got != "{\n  \"id\": \"a\",\n  \"importe\": 743.940,\n  \"nota\": null,\n  \"vacia\": [],\n  \"cierre\": false\n}" {
		t.Errorf("\n%s", got)
	}
	full := record{ID: "b", Importe: "1", Columnas: []string{"x"}, extra: &extra{Casillas: object("01", "5.00"), Total: 2}, Marca: true}
	want := "{\n  \"id\": \"b\",\n  \"importe\": 1,\n  \"columnas\": [\n    \"x\"\n  ],\n  \"nota\": null,\n  \"vacia\": [],\n  \"casillas\": {\n    \"01\": \"5.00\"\n  },\n  \"total\": 2,\n  \"cierre\": false,\n  \"marca\": true\n}"
	if got := string(Marshal(full)); got != want {
		t.Errorf("\n%s", got)
	}
}

func TestLeeConservandoOrdenYNumerosLiterales(t *testing.T) {
	value, err := Decode([]byte(`{"b": 1, "a": [2.50, "x", null], "b": 3}`))
	if err != nil {
		t.Fatal(err)
	}
	o := value.(*Object)
	if keys := o.Keys(); len(keys) != 2 || keys[0] != "b" || keys[1] != "a" {
		t.Errorf("claves %v", keys)
	}
	if b, _ := o.Get("b"); b != json.Number("3") {
		t.Errorf("b %v", b)
	}
	if a, _ := o.Get("a"); a.([]any)[0] != json.Number("2.50") {
		t.Errorf("a %v", a)
	}
}

func TestObjetoComoCampoDeUnaEstructura(t *testing.T) {
	var registry struct {
		Fuentes *Object `json:"fuentes"`
	}
	if err := json.Unmarshal([]byte(`{"fuentes": {"z": {"ruta": "a"}, "a": {"ruta": "b"}}}`), &registry); err != nil {
		t.Fatal(err)
	}
	if keys := registry.Fuentes.Keys(); keys[0] != "z" || keys[1] != "a" {
		t.Errorf("claves %v", keys)
	}
}

func TestVeracidadComoEnPython(t *testing.T) {
	for _, value := range []any{nil, "", json.Number("0"), json.Number("0.0"), false, []any{}, &Object{}} {
		if Truthy(value) {
			t.Errorf("%#v es verdadero", value)
		}
	}
	for _, value := range []any{"x", json.Number("2026"), true, []any{1}, object("a", 1)} {
		if !Truthy(value) {
			t.Errorf("%#v es falso", value)
		}
	}
}

func TestUnMapaSeEscribeConSusClavesOrdenadas(t *testing.T) {
	got := string(Marshal(map[string]any{"b": 1, "a": map[string]string{}, "c": []string{"x"}}))
	if want := "{\n  \"a\": {},\n  \"b\": 1,\n  \"c\": [\n    \"x\"\n  ]\n}"; got != want {
		t.Errorf("%s", got)
	}
}
