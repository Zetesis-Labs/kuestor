package remoto

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestContratoRemotoAdquisicionIntracomunitaria21Y303(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	factura := lroe.FacturaRecibida{EmisorPais: "FR", EmisorTipoID: "02", EmisorID: "FR11123456782",
		EmisorNombre: "LE BONVIN", Serie: "KUESTOR", Numero: "I" + s.sufijo, FechaExpedicion: s.fecha,
		FechaOperacion: s.fecha, FechaRecepcion: s.fecha, TipoFactura: "F1", Clave: "09",
		Descripcion: "Adquisición intracomunitaria - contrato de pruebas", ImporteTotal: "1210.00",
		Lineas: []map[string]string{{"Epigrafe": "164500", "BienAfectoIRPFYOIVA": "N", "Concepto": "600",
			"InversionSujetoPasivo": "N", "OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N",
			"BaseImponible": "1000.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "210.00",
			"CuotaIVADeducible": "210.00", "ImporteGastoIRPF": "1000.00"}}}
	if err := factura.Validar(s.ejercicio); err != nil {
		t.Fatal(err)
	}
	clave := strings.Join([]string{"2.1", factura.EmisorID, factura.Serie, factura.Numero, factura.FechaExpedicion}, "|")
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio, "factura": clave,
		"fuente":                 "manual LROE 140 caso 6; identidad, serie, número y fechas adaptados",
		"resultado_303_esperado": "17=1000.00,18=210.00,24=0.00,26=210.00,30=210.00,36=0.00",
		"limpieza":               "sin anulación automatizada"})
	if gastoDePaginas(t, s.paginas(t, "antes-intracomunitaria", lroe.Gastos), clave) {
		t.Fatalf("factura %s ya existe en pruebas; no se enviará", clave)
	}
	expediente, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "intracomunitaria-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, expediente, clave)
	paginas := s.paginas(t, "tras-intracomunitaria", lroe.Gastos)
	exigirUnaClave(t, paginas, clave)
	exigirCampos(t, fila(t, lroe.Gastos, paginas, "Número factura", factura.Numero), map[string]string{
		"Estado": "Correcto", "Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	importadas := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now()), factura)
	exigirImporteImportado(t, importadas[0], map[string]string{"Importe total": "1.210,00 €",
		"Base imponible 1": "1.000,00 €", "Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	casillas := map[string]string{}
	for _, casilla := range modelos.Simular303(importadas, 0, "").Casillas {
		casillas[casilla.Casilla] = casilla.Importe
	}
	for clave, esperado := range map[string]string{"17": "1000.00", "18": "210.00", "23": "210.00", "24": "0.00",
		"26": "210.00", "30": "210.00", "36": "0.00"} {
		if casillas[clave] != esperado {
			t.Errorf("303, casilla %s = %q; esperado %s; artefactos %s", clave, casillas[clave], esperado, s.raiz)
		}
	}
	ejercicio, err := strconv.Atoi(s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	periodo349 := intracomunitarias.Periodo{Ejercicio: ejercicio, Codigo: s.fecha[5:7], DeclaracionNoPresentada: true}
	clasificacion := intracomunitarias.Clasificacion{ClaveOperacion: "A", Pais: "FR", NIFIVA: factura.EmisorID,
		PeriodoDevengo: periodo349, FuenteDevengo: "fecha de la factura de prueba confirmada para este contrato"}
	borrador := intracomunitarias.Preparar(importadas, periodo349,
		map[string]intracomunitarias.Clasificacion{importadas[0].ID: clasificacion})
	if borrador.Bloqueado || len(borrador.Operaciones) != 1 || borrador.Operaciones[0].ClaveOperacion != "A" ||
		borrador.Operaciones[0].NIFIVA != factura.EmisorID || borrador.Operaciones[0].Base != 100000 || borrador.Total != 100000 {
		t.Fatalf("349 preparado desde la anotación 2.1 consultada e importada: %+v", borrador)
	}
}
