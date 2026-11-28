package integracion_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestAnticipoYFacturaFinalDevenganIVAEnSusTrimestresSinDuplicarlo(t *testing.T) {
	respuesta, err := os.ReadFile("testdata/consulta-1.1-anticipo-ka-01727-derivada.xml")
	if err != nil {
		t.Fatal(err)
	}
	raiz := t.TempDir()
	if err := libro.Sembrar(raiz); err != nil {
		t.Fatal(err)
	}
	titular := lroeapi.Titular{Obligado: lroe.Obligado{NIF: "79732487C", Nombre: "ANE", Apellido1: "ARRIOLA", Apellido2: "LEJARDI"}}
	consultar := func(cabecera string, peticion []byte) (lroeapi.Respuesta, error) {
		if strings.Contains(cabecera, `"apa":"1.1"`) {
			return lroeapi.Respuesta{Tipo: "Correcto", XML: respuesta}, nil
		}
		vacia, err := respuestaVacia(peticion)
		return lroeapi.Respuesta{Tipo: "Correcto", XML: vacia}, err
	}
	if _, escrito, err := lroeapi.SincronizarEn(raiz, time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), titular,
		[]string{"2022"}, consultar, lroeapi.ConsultaPruebas); err != nil || !escrito {
		t.Fatalf("consulta 1.1 del supuesto KA-01727: escrita %v, %v", escrito, err)
	}
	if _, err := importar.RunConOpciones(raiz, importar.Opciones{Hoy: "2026-10-24"}); err != nil {
		t.Fatal(err)
	}
	_, anotaciones := leerLibro(t, raiz)
	if len(anotaciones) != 2 {
		t.Fatalf("anticipo y liquidación final: %d anotaciones", len(anotaciones))
	}
	porNumero := map[string]*registros.Lroe{}
	for _, anotacion := range anotaciones {
		if anotacion.Numero != nil {
			porNumero[*anotacion.Numero] = anotacion
		}
	}
	anticipo, final := porNumero["ANT-1"], porNumero["FIN-2"]
	if anticipo == nil || final == nil || anticipo.Fecha != "2022-03-15" || final.Fecha != "2022-04-15" {
		t.Fatalf("facturas del anticipo y del resto: %+v", anotaciones)
	}
	if importe, _ := anticipo.CamposOrigen.Get("Importe total"); importe != "8.470,00 €" {
		t.Fatalf("importe factura anticipo: %v", importe)
	}
	if importe, _ := final.CamposOrigen.Get("Importe total"); importe != "3.630,00 €" {
		t.Fatalf("la factura final debe recoger solo el resto: %v", importe)
	}
	_, iva := leerIVA(t, raiz)
	if iva.Trimestres[0].Importes.BaseDevengada.Lroe != "7000.00" || iva.Trimestres[0].Importes.CuotaDevengada.Lroe != "1470.00" ||
		iva.Trimestres[1].Importes.BaseDevengada.Lroe != "3000.00" || iva.Trimestres[1].Importes.CuotaDevengada.Lroe != "630.00" ||
		iva.Anual.Lroe.BaseDevengada != "10000.00" || iva.Anual.Lroe.CuotaDevengada != "2100.00" {
		t.Fatalf("IVA del anticipo en 1T, del resto en 2T y anual sin doble conteo: %+v", iva)
	}
}
