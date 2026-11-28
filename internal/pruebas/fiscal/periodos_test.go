package fiscal_test

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/decimal"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/irpf"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func campos(pares ...string) *jsonorden.Object {
	objeto := &jsonorden.Object{}
	for i := 0; i < len(pares); i += 2 {
		objeto.Set(pares[i], pares[i+1])
	}
	return objeto
}

func Test303PrimerTrimestreEjemploDFB(t *testing.T) {
	correcto := "Correcto"
	filas := []*registros.Lroe{
		{ID: "ingreso-sintetico", Tipo: "ingreso", EstadoLroe: &correcto, Fecha: "2024-03-10", CamposOrigen: campos(
			"D.Fact.: Sujeta no exenta.Base imponible 1", "15.000,00 €",
			"D.Fact.: Sujeta no exenta.Tipo impositivo 1", "21,00 %",
			"D.Fact.: Sujeta no exenta.Cuota impuesto 1", "3.150,00 €")},
		{ID: "gasto-sintetico", Tipo: "gasto", EstadoLroe: &correcto, Fecha: "2024-03-20", CamposOrigen: campos(
			"Base imponible 1", "1.428,57 €", "Tipo impositivo 1", "21,00 %",
			"Cuota IVA soportada 1", "300,00 €", "Cuota IVA deducible 1", "300,00 €")},
	}
	casillas := map[string]string{}
	for _, casilla := range modelos.Simular303(filas, 0, "").Casillas {
		casillas[casilla.Casilla] = casilla.Importe
	}
	for numero, esperado := range map[string]string{"23": "3150.00", "30": "300.00", "36": "2850.00", "40": "2850.00"} {
		if casillas[numero] != esperado {
			t.Errorf("casilla %s: obtenido %q, esperado %q según el ejemplo DFB", numero, casillas[numero], esperado)
		}
	}
}

func TestCuotaGeneralPrevia2024EjemploDFB(t *testing.T) {
	if obtenida := irpf.Quota2024(decimal.New("40000.00")).String(); obtenida != "10633.20" {
		t.Errorf("cuota general previa: obtenida %s, esperada 10633.20 según el manual DFB 2024", obtenida)
	}
}
