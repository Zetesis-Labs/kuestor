package importes

import (
	"encoding/json"
	"testing"
)

func text(value *string) string {
	if value == nil {
		return "<nil>"
	}
	return *value
}

func TestMoneyConservaDosDecimales(t *testing.T) {
	for value, want := range map[any]string{"615.38": "615.38", json.Number("-49.9"): "-49.90", "": "<nil>", nil: "<nil>",
		json.Number("100200300.0"): "100200300.00", json.Number("0.30000000000000004"): "0.30"} {
		got, err := Money(value)
		if err != nil || text(got) != want {
			t.Errorf("%#v: %s %v", value, text(got), err)
		}
	}
}

func TestMoneyRechazaPrecisionInesperada(t *testing.T) {
	if _, err := Money("1.005"); err == nil {
		t.Error("1.005 aceptado")
	}
}

func TestImporteEnFormatoEspañol(t *testing.T) {
	for value, want := range map[string]string{"1.367,25 €": "1367.25", "-49,99 €": "-49.99", "": "<nil>"} {
		if got := SpanishMoney(value); text(got) != want {
			t.Errorf("%s: %s", value, text(got))
		}
	}
}

func TestCentimosExactos(t *testing.T) {
	if got := Parse("-58.32") + Parse("11") + Parse("0.5"); got.String() != "-46.82" {
		t.Errorf("%s", got)
	}
}

func TestNFCYComparacionLaxa(t *testing.T) {
	if NFC("España") != "España" {
		t.Error("NFC")
	}
	if Loose("Cliente Ejemplo S.L..") != Loose("Cliente Ejemplo SL") || Loose("SERIE: 5A") != Loose("SERIE_ 5A") {
		t.Error("comparación laxa")
	}
	if Loose("Straße Ñandú") != "strasseñandú" {
		t.Errorf("%q", Loose("Straße Ñandú"))
	}
}

func TestDecimalComoStrDePython(t *testing.T) {
	for literal, want := range map[string]string{"743.940": "743.940", "0.50": "0.50", "1e-07": "1E-7", "1E+2": "1E+2",
		"0.000001": "0.000001", "-0.0": "-0.0", "100200300.0": "100200300.0", "12": "12"} {
		if got := DecimalString(literal); got != want {
			t.Errorf("%s: %s", literal, got)
		}
	}
}

func TestEurosComoEnLosImpresos(t *testing.T) {
	for cents, want := range map[Cents]string{0: "0,00", 2777: "27,77", -123456: "-1.234,56", 123456789: "1.234.567,89"} {
		if got := cents.Euros(); got != want {
			t.Errorf("%d: %s, se esperaba %s", cents, got, want)
		}
	}
}
