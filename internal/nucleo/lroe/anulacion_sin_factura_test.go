package lroe

import (
	"strings"
	"testing"
)

func TestEscribirGastosSinFacturaConsultadosConservaOpcionalesYFormaAN0PorIdentidad(t *testing.T) {
	g := gastoConsultadoDePrueba(t)
	for _, operacion := range []string{Alta, Modificacion, Anulacion} {
		importes := map[string]string{}
		if operacion == Modificacion {
			importes[g.Clave] = "399.20"
		}
		peticion, err := EscribirGastosSinFacturaConsultados(ana, "2026", operacion, []GastoConsultadoSinFactura{g}, importes)
		if err != nil {
			t.Fatal(err)
		}
		if operacion == Anulacion {
			validate(t, EsquemaAnulacionGastosSinFactura, peticion)
			for _, fragmento := range []string{"<Operacion>AN0</Operacion>", "<IDGasto>", "<FechaOperacion>28-01-2026</FechaOperacion>", "<Epigrafe>276300</Epigrafe>", "<Concepto>631</Concepto>", "<Linea>1</Linea>"} {
				if !strings.Contains(string(peticion), fragmento) {
					t.Errorf("AN0 no contiene %s", fragmento)
				}
			}
			if strings.Contains(string(peticion), "<Renta>") || strings.Contains(string(peticion), "<ImporteGastoIRPF>") {
				t.Error("AN0 incluyó importes o datos ajenos a la identidad")
			}
		} else {
			validate(t, EsquemaAltaGastosSinFactura, peticion)
			for _, fragmento := range []string{"<ReferenciaBien>BIEN2026</ReferenciaBien>", "<CriterioCobrosYPagos>N</CriterioCobrosYPagos>"} {
				if !strings.Contains(string(peticion), fragmento) {
					t.Errorf("%s perdió %s", operacion, fragmento)
				}
			}
		}
	}
}

func TestEscribirGastosSinFacturaConsultadosRechazaDuplicadosYMapasIncompletos(t *testing.T) {
	g := gastoConsultadoDePrueba(t)
	if _, err := EscribirGastosSinFacturaConsultados(ana, "2026", Alta, []GastoConsultadoSinFactura{g, g}, nil); err == nil {
		t.Error("A00 admitió clave duplicada")
	}
	if _, err := EscribirGastosSinFacturaConsultados(ana, "2026", Modificacion, []GastoConsultadoSinFactura{g}, nil); err == nil {
		t.Error("M00 admitió falta de importe")
	}
	if _, err := EscribirGastosSinFacturaConsultados(ana, "2026", Anulacion, []GastoConsultadoSinFactura{g}, map[string]string{g.Clave: "399.20"}); err == nil {
		t.Error("AN0 admitió mapa de importes")
	}
}
