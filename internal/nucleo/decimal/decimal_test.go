package decimal

import "testing"

func TestCentimosConRedondeoHaciaArribaComoROUND_HALF_UP(t *testing.T) {
	for value, want := range map[string]string{"0.125": "0.13", "-0.125": "-0.13", "0.124": "0.12", "1033.0110": "1033.01"} {
		if got := New(value).Cents().String(); got != want {
			t.Errorf("%s: %s", value, got)
		}
	}
}

func TestFormatoConDosDecimalesAlParComoFormatDePython(t *testing.T) {
	for value, want := range map[string]string{"0.125": "0.12", "0.135": "0.14", "93.5600": "93.56", "16172": "16172.00", "-49.9": "-49.90"} {
		if got := New(value).String(); got != want {
			t.Errorf("%s: %s", value, got)
		}
	}
}

func TestOperacionesExactas(t *testing.T) {
	if got := New("254.78").Quo(New("1.0911")).Cents().String(); got != "233.51" {
		t.Errorf("%s", got)
	}
	if got := Sum(New("10.74"), New("19.56"), New("12.49")).Sub(Int(1)).Mul(New(".5")).String(); got != "20.90" {
		t.Errorf("%s", got)
	}
	if Max(Int(0), New("-1")).Cmp(Int(0)) != 0 || Min(Int(200), New("199.99")).String() != "199.99" {
		t.Error("máximo o mínimo")
	}
}

func TestSeEscribeComoTexto(t *testing.T) {
	text, _ := New("-869.78").MarshalText()
	if string(text) != "-869.78" {
		t.Errorf("%s", text)
	}
}
