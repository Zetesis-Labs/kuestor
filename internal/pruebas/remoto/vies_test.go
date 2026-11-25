package remoto

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

const servicioPruebasVIES = "https://ec.europa.eu/taxation_customs/vies/test-services/checkVatTestService"

func TestContratoOficialVIES(t *testing.T) {
	if os.Getenv("KUESTOR_TEST_VIES") != "1" {
		t.Skip("contrato oficial VIES opt-in: KUESTOR_TEST_VIES=1")
	}
	cliente := vies.Nuevo(nil, servicioPruebasVIES)
	for _, caso := range []struct {
		numero string
		estado vies.Estado
	}{{"100", vies.Valido}, {"200", vies.NoValido}, {"300", vies.NoDisponible}} {
		t.Run(caso.numero, func(t *testing.T) {
			resultado, err := cliente.Consultar(context.Background(), "FR", caso.numero)
			if err != nil {
				t.Fatal(err)
			}
			if resultado.Pais != "FR" || resultado.NIFIVA != "FR"+caso.numero || resultado.Estado != caso.estado {
				t.Fatalf("contrato oficial %s: estado=%s motivo=%q", caso.numero, resultado.Estado, resultado.Motivo)
			}
			if caso.estado == vies.NoDisponible && resultado.Motivo == "" {
				t.Fatal("fallo de pruebas sin motivo controlado")
			}
			if caso.estado != vies.NoDisponible && resultado.FechaRespuesta == "" {
				t.Fatal("respuesta oficial sin requestDate")
			}
		})
	}
}

func TestContratoVIESProveedorReal(t *testing.T) {
	if os.Getenv("KUESTOR_TEST_VIES_REAL") != "1" {
		t.Skip("consulta real VIES opt-in: KUESTOR_TEST_VIES_REAL=1 y fichero privado del proveedor")
	}
	datos, err := os.ReadFile(os.Getenv("KUESTOR_TEST_VIES_PROVEEDOR"))
	if err != nil {
		t.Fatal("no se pudo leer el fichero privado del proveedor")
	}
	var proveedor struct {
		Pais   string `json:"pais"`
		NIFIVA string `json:"nif_iva"`
	}
	if err := json.Unmarshal(datos, &proveedor); err != nil {
		t.Fatal("fichero del proveedor inválido")
	}
	pais, numero, err := vies.Normalizar(proveedor.Pais, proveedor.NIFIVA)
	if err != nil {
		t.Fatal(err)
	}
	resultado, err := vies.Nuevo(nil, "").Consultar(context.Background(), pais, numero)
	if err != nil {
		t.Fatal(err)
	}
	if ruta := os.Getenv("KUESTOR_TEST_VIES_RESULTADO"); ruta != "" {
		evidencia, err := json.MarshalIndent(resultado, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, append(evidencia, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if resultado.Pais != pais || resultado.NIFIVA != pais+numero || resultado.Estado != vies.Valido || resultado.FechaRespuesta == "" {
		t.Fatalf("el proveedor no obtuvo confirmación positiva: estado=%s motivo=%q", resultado.Estado, resultado.Motivo)
	}
	t.Logf("VIES real confirmó la validez; consulta=%s respuesta=%s", resultado.ConsultadoEl, resultado.FechaRespuesta)
}
