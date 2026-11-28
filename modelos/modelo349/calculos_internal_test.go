package modelo349

import (
	"math"
	"testing"
)

func TestSumarCentimosRechazaDesbordamientoSinEnvolver(t *testing.T) {
	for _, caso := range []struct{ a, b Centimos }{
		{math.MaxInt64, 1},
		{math.MinInt64, -1},
	} {
		if _, err := sumarCentimos(caso.a, caso.b); err == nil {
			t.Fatalf("suma %d + %d desbordada aceptada", caso.a, caso.b)
		}
	}
}
