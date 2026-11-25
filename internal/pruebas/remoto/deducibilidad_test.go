package remoto

import (
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func exigirIVA303SinDeduccion(t *testing.T, fila *registros.Lroe, soportada string) {
	t.Helper()
	casillas := map[string]string{}
	for _, casilla := range modelos.Simular303([]*registros.Lroe{fila}, 0, "").Casillas {
		casillas[casilla.Casilla] = casilla.Importe
	}
	if casillas["30"] != "0.00" || casillas["99"] != soportada {
		t.Fatalf("303 desde la anotación importada: deducible %q, soportada %q; esperados 0.00 y %s",
			casillas["30"], casillas["99"], soportada)
	}
}

func comprobarCasoDeducibilidad(t *testing.T, s escenario, factura lroe.FacturaRecibida,
	referencia string, campos map[string]string, soportada303 string) {
	t.Helper()
	if err := factura.Validar(s.ejercicio); err != nil {
		t.Fatal(err)
	}
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	clave := claveFactura(factura)
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio,
		"factura": clave, "referencia": referencia, "limpieza": "sin anulación automatizada"})
	if gastoDePaginas(t, s.paginas(t, "antes-deducibilidad", lroe.Gastos), clave) {
		t.Fatalf("factura %s ya existe en pruebas; no se enviará", clave)
	}
	expediente, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "deducibilidad-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, expediente, clave)
	paginas := s.paginas(t, "tras-deducibilidad", lroe.Gastos)
	exigirUnaClave(t, paginas, clave)
	exigirCampos(t, fila(t, lroe.Gastos, paginas, "Número factura", factura.Numero), campos)
	importadas := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now()), factura)
	exigirImporteImportado(t, importadas[0], campos)
	exigirIVA303SinDeduccion(t, importadas[0], soportada303)
}

func TestContratoRemotoActividadExentaSinIVADeducible(t *testing.T) {
	s := nuevoEscenario(t)
	factura := lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: "KUESTOR",
		Numero: "E" + s.sufijo, FechaExpedicion: s.fecha, FechaOperacion: s.fecha, FechaRecepcion: s.fecha,
		TipoFactura: "F1", Descripcion: "Material de actividad exenta - supuesto 1 del manual LROE 140",
		Clave: "01", ImporteTotal: "1210.00", Lineas: []map[string]string{{
			"Epigrafe": "283300", "BienAfectoIRPFYOIVA": "N", "Concepto": "629", "InversionSujetoPasivo": "N",
			"BaseImponible": "1000.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "210.00",
			"CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "1210.00"}}}
	comprobarCasoDeducibilidad(t, s, factura, "manual LROE 140 v1.0, caso 1, pp. 37-39",
		map[string]string{"Estado": "Correcto", "Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
			"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "0,00 €", "Importe gasto IRPF 1": "1.210,00 €"},
		"210.00")
}

func TestContratoRemotoComidaClienteConIRPFParcial(t *testing.T) {
	s := nuevoEscenario(t)
	factura := lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: "KUESTOR",
		Numero: "H" + s.sufijo, FechaExpedicion: s.fecha, FechaOperacion: s.fecha, FechaRecepcion: s.fecha,
		TipoFactura: "F1", Descripcion: "Comida con cliente - supuesto 5 del manual LROE 140",
		Clave: "01", ImporteTotal: "330.00", Lineas: []map[string]string{{
			"Epigrafe": "164500", "BienAfectoIRPFYOIVA": "N", "Concepto": "627", "InversionSujetoPasivo": "N",
			"BaseImponible": "300.00", "TipoImpositivo": "10.00", "CuotaIVASoportada": "30.00",
			"CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "165.00"}}}
	comprobarCasoDeducibilidad(t, s, factura, "manual LROE 140 v1.0, caso 5, pp. 48-50; sujeto al límite del 5 % de ingresos",
		map[string]string{"Estado": "Correcto", "Importe total": "330,00 €", "Base imponible 1": "300,00 €",
			"Cuota IVA soportada 1": "30,00 €", "Cuota IVA deducible 1": "0,00 €", "Importe gasto IRPF 1": "165,00 €"},
		"30.00")
}
