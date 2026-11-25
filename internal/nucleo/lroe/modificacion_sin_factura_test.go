package lroe

import (
	"os"
	"strings"
	"testing"
)

func gastoConsultadoDePrueba(t *testing.T) GastoConsultadoSinFactura {
	t.Helper()
	data, err := os.ReadFile("testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>", "<ReferenciaBien>BIEN2026</ReferenciaBien><ImporteGastoIRPF>371.51</ImporteGastoIRPF><CriterioCobrosYPagos>N</CriterioCobrosYPagos>", 1))
	gastos, err := LeerGastosSinFacturaConsultados(data)
	if err != nil || len(gastos) != 1 {
		t.Fatalf("consulta: %+v %v", gastos, err)
	}
	return gastos[0]
}

func TestModificarGastoSinFacturaCopiaXMLConOpcionalesYSoloCambiaImporte(t *testing.T) {
	g := gastoConsultadoDePrueba(t)
	semilla, err := EscribirGastoSinFacturaConsultado(ana, "2026", Alta, g, "")
	if err != nil {
		t.Fatal(err)
	}
	modificacion, err := EscribirGastoSinFacturaConsultado(ana, "2026", Modificacion, g, "399.20")
	if err != nil {
		t.Fatal(err)
	}
	validate(t, EsquemaAltaGastosSinFactura, semilla)
	validate(t, EsquemaAltaGastosSinFactura, modificacion)
	for _, s := range []string{string(semilla), string(modificacion)} {
		for _, fragmento := range []string{"<ReferenciaBien>BIEN2026</ReferenciaBien>", "<CriterioCobrosYPagos>N</CriterioCobrosYPagos>", "<FechaOperacion>28-01-2026</FechaOperacion>", "<Concepto>631</Concepto>"} {
			if !strings.Contains(s, fragmento) {
				t.Errorf("falta %s: %s", fragmento, s)
			}
		}
	}
	if !strings.Contains(string(semilla), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>") || !strings.Contains(string(modificacion), "<ImporteGastoIRPF>399.20</ImporteGastoIRPF>") {
		t.Error("importe cambiado o semilla incorrecta")
	}
}
