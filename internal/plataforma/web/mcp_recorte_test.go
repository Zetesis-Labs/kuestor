package web

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func argumentosDe(t *testing.T, crudo string) argumentos {
	t.Helper()
	args := argumentos{}
	if err := json.Unmarshal([]byte(crudo), &args); err != nil {
		t.Fatal(err)
	}
	return args
}

func TestRecortar(t *testing.T) {
	cuerpo := []byte(`{"resumen":{"sin_tratar":2},"elementos":[{"clave":"a","importe":10.50},{"clave":"B","importe":3},{"clave":"c"}]}`)
	casos := []struct{ args, quiere string }{
		{`{}`, `{"elementos":[{"clave":"a","importe":10.50},{"clave":"B","importe":3},{"clave":"c"}],"resumen":{"sin_tratar":2}}`},
		{`{"campo":"resumen"}`, `{"sin_tratar":2}`},
		{`{"campo":"elementos.0.importe"}`, `10.50`},
		{`{"campo":"elementos"}`, `{"desde":0,"devueltos":3,"elementos":[{"clave":"a","importe":10.50},{"clave":"B","importe":3},{"clave":"c"}],"total":3}`},
		{`{"campo":"elementos","desde":1,"limite":1}`, `{"desde":1,"devueltos":1,"elementos":[{"clave":"B","importe":3}],"total":3}`},
		{`{"campo":"elementos","contiene":"\"b\""}`, `{"desde":0,"devueltos":1,"elementos":[{"clave":"B","importe":3}],"total":1}`},
		{`{"campo":"elementos","desde":9}`, `{"desde":3,"devueltos":0,"elementos":[],"total":3}`},
	}
	for _, caso := range casos {
		if obtenido, err := recortar(cuerpo, argumentosDe(t, caso.args)); err != nil || obtenido != caso.quiere {
			t.Errorf("%s: %s (%v), se esperaba %s", caso.args, obtenido, err, caso.quiere)
		}
	}
	for _, mal := range []string{`{"campo":"nada"}`, `{"campo":"elementos.7"}`, `{"campo":"resumen.sin_tratar.mas"}`} {
		if obtenido, err := recortar(cuerpo, argumentosDe(t, mal)); err == nil {
			t.Errorf("%s debió fallar: %s", mal, obtenido)
		}
	}
	for _, texto := range []string{"texto que no es JSON", "2026;01;factura\n2026;02;otra\n", "{\"a\":1}\n{\"a\":2}\n"} {
		if obtenido, _ := recortar([]byte(texto), argumentos{}); obtenido != texto {
			t.Errorf("un texto se devuelve tal cual: %q", obtenido)
		}
	}
	if obtenido, _ := recortar(nil, argumentos{}); !strings.Contains(obtenido, "sin contenido") {
		t.Errorf("una respuesta vacía se dice: %q", obtenido)
	}
	if obtenido, err := recortar(cuerpo, argumentosDe(t, `{"campo":"elementos","desde":"1"}`)); err == nil {
		t.Errorf("un «desde» que no es entero debe fallar: %s", obtenido)
	}
	if obtenido, _ := recortar([]byte(strings.Repeat("ñ", maximoRespuesta)), argumentos{}); !utf8.ValidString(obtenido) {
		t.Error("el recorte de un texto partió un carácter")
	}
	grande := `{"registros":[` + strings.Repeat(`{"id":"`+strings.Repeat("x", 200)+`"},`, 400) + `{"id":"fin"}],"version":1}`
	obtenido, err := recortar([]byte(grande), argumentos{})
	if err != nil || len(obtenido) > maximoRespuesta || !strings.Contains(obtenido, "«campo»") || !strings.Contains(obtenido, `"lista de":401`) {
		t.Errorf("una respuesta que no cabe debe dar su forma: %d caracteres, %v, %.200s", len(obtenido), err, obtenido)
	}
	if obtenido, err := recortar([]byte(grande), argumentosDe(t, `{"campo":"registros","limite":2}`)); err != nil || !strings.Contains(obtenido, `"total":401`) || !strings.Contains(obtenido, `"devueltos":2`) {
		t.Errorf("la misma respuesta paginada cabe: %v %.120s", err, obtenido)
	}
}
