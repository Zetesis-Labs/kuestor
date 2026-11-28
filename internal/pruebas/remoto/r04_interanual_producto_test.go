package remoto

import (
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// Ejercicios distintos comparten la referencia, pero cada alta anual y su
// regularización tienen identidad y dependencias propias en el servicio.
func TestContratoRemotoR04RegularizacionAnualPreparada(t *testing.T) {
	s := nuevoEscenario(t)
	ahora, err := time.Parse("2006", s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	origenYear := ahora.AddDate(-2, 0, 0).Format("2006")
	destinoYear := ahora.AddDate(-1, 0, 0).Format("2006")
	referencia := "Q" + s.sufijo
	s.identificar(t, map[string]string{"origen": origenYear, "destino": destinoYear, "bien": referencia, "servicio": "solo pruebas"})
	base := time.Now().Add(-20 * time.Minute)
	fechaOrigen := origenYear + "-11-15"

	s.ejercicio = origenYear
	sincronizarBienesR04(t, s, base)
	origen := altaBienR04(t, s, base.Add(time.Minute), "r04-anual-origen-"+s.sufijo,
		lroe.BienesAlta, bienPadreR04(referencia, fechaOrigen, "S"))

	s.ejercicio = destinoYear
	sincronizarBienesR04(t, s, base.Add(3*time.Minute))
	camposDestino := bienPadreR04(referencia, fechaOrigen, "S")
	camposDestino["AmortizacionAcumulada31DiciEjercicioAnt"] = "500.00"
	destino := altaBienR04(t, s, base.Add(4*time.Minute), "r04-anual-destino-"+s.sufijo,
		lroe.BienesAlta, camposDestino)
	if destino.Campos["AmortizacionAcumulada31DiciEjercicioAnt"] != "500.00" {
		t.Fatal("el alta anual perdió la amortización acumulada declarada")
	}
	regularizacion := altaBienR04(t, s, base.Add(6*time.Minute), "r04-anual-reg-"+s.sufijo,
		lroe.BienesRegularizacion, map[string]string{
			"ReferenciaBien": referencia, "ProrrataAnoInicio": "100",
			"ProrrataAnualDefinitiva": "80", "RegularizacionAnualDeduccion": "-10.00",
		})
	if regularizacion.Campos["RegularizacionAnualDeduccion"] != "-10.00" {
		t.Fatal("la regularización anual no se consultó con su importe")
	}

	s.ejercicio = origenYear
	sincronizarBienesR04(t, s, base.Add(8*time.Minute))
	anularBienR04(t, s, base.Add(9*time.Minute), "r04-anual-anula-origen-"+s.sufijo, origen)

	s.ejercicio = destinoYear
	sincronizarBienesR04(t, s, base.Add(11*time.Minute))
	for _, clave := range []string{destino.Clave, regularizacion.Clave} {
		actual, ok := anotacionBienR04(t, s, clave)
		if !ok || actual.Estado != "Correcto" {
			t.Fatal("la anulación del ejercicio origen alteró el destino")
		}
	}
	anularBienR04(t, s, base.Add(12*time.Minute), "r04-anual-anula-reg-"+s.sufijo, regularizacion)
	anularBienR04(t, s, base.Add(14*time.Minute), "r04-anual-anula-destino-"+s.sufijo, destino)
}
