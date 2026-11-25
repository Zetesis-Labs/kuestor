package remoto

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/importar"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func facturaImportes(s escenario, numero string) lroe.FacturaRecibida {
	return lroe.FacturaRecibida{EmisorNIF: "A48766695", EmisorNombre: "LAPIZARROS SL", Serie: "KUESTOR",
		Numero: numero, FechaExpedicion: s.fecha, FechaRecepcion: s.fecha, TipoFactura: "F1",
		Descripcion: "Material de oficina - contrato de importes", Clave: "01", ImporteTotal: "1210.00",
		Lineas: []map[string]string{{"Epigrafe": "164500", "BienAfectoIRPFYOIVA": "N", "Concepto": "602",
			"InversionSujetoPasivo": "N", "BaseImponible": "1000.00", "TipoImpositivo": "21.00",
			"CuotaIVASoportada": "210.00", "CuotaIVADeducible": "210.00", "ImporteGastoIRPF": "1000.00"}}}
}

func claveFactura(f lroe.FacturaRecibida) string {
	return strings.Join([]string{"2.1", f.EmisorNIF, f.Serie, f.Numero, f.FechaExpedicion}, "|")
}

func exigirUnaClave(t *testing.T, paginas [][]byte, clave string) {
	t.Helper()
	gastos, err := lroe.LeerGastosRecibidos(paginas...)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	for _, gasto := range gastos {
		if gasto.Clave == clave {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("la consulta contiene %d registros de %s; esperado uno", n, clave)
	}
}

func abonoImportes(s escenario, original lroe.FacturaRecibida) lroe.FacturaRecibida {
	abono := facturaImportes(s, "R"+s.sufijo)
	abono.ImporteTotal = "-242.00"
	abono.Descripcion = "Abono de material de oficina - contrato de importes"
	abono.Rectificativa = &lroe.Rectificativa{Codigo: "R1", Tipo: "I", Rectificadas: []lroe.FacturaRectificada{{
		Serie: original.Serie, Numero: original.Numero, Fecha: original.FechaExpedicion}}}
	abono.Lineas[0]["BaseImponible"] = "-200.00"
	abono.Lineas[0]["CuotaIVASoportada"] = "-42.00"
	abono.Lineas[0]["CuotaIVADeducible"] = "-42.00"
	abono.Lineas[0]["ImporteGastoIRPF"] = "-200.00"
	return abono
}

func sincronizarLibro(t *testing.T, s escenario, momento time.Time) []*registros.Lroe {
	t.Helper()
	if _, escrito, err := lroeapi.SincronizarEn(s.raiz, momento, lroeapi.Titular{Obligado: s.obligado},
		[]string{s.ejercicio}, s.consultar, lroeapi.ConsultaPruebas); err != nil || !escrito {
		t.Fatalf("sincronización oficial: escrita %v, %v; artefactos %s", escrito, err, s.raiz)
	}
	if _, err := importar.RunConOpciones(s.raiz, importar.Opciones{Hoy: time.Now().Format(time.DateOnly)}); err != nil {
		t.Fatalf("importación del libro oficial: %v; artefactos %s", err, s.raiz)
	}
	datos, err := os.ReadFile(filepath.Join(s.raiz, "datos", "ejercicios", s.ejercicio, "lroe.json"))
	if err != nil {
		t.Fatal(err)
	}
	var libro struct {
		Registros []*registros.Lroe `json:"registros"`
	}
	if err := json.Unmarshal(datos, &libro); err != nil {
		t.Fatal(err)
	}
	return libro.Registros
}

func seleccionarImportadas(t *testing.T, filas []*registros.Lroe, facturas ...lroe.FacturaRecibida) []*registros.Lroe {
	t.Helper()
	var elegidas []*registros.Lroe
	for _, factura := range facturas {
		var coincidencias int
		for _, fila := range filas {
			if fila.Tipo != "gasto" || fila.Numero == nil || *fila.Numero != factura.Numero ||
				fila.Serie == nil || *fila.Serie != factura.Serie || fila.Fecha != factura.FechaExpedicion {
				continue
			}
			coincidencias++
			elegidas = append(elegidas, fila)
		}
		if coincidencias != 1 {
			t.Fatalf("libro importado: %d anotaciones de factura %s; esperado una", coincidencias, factura.Numero)
		}
	}
	return elegidas
}

func exigirImporteImportado(t *testing.T, fila *registros.Lroe, esperados map[string]string) {
	t.Helper()
	if fila.EstadoLroe == nil || *fila.EstadoLroe != "Correcto" || fila.CamposOrigen == nil {
		t.Fatalf("anotación importada %s sin estado correcto o sin campos", fila.ID)
	}
	for campo, esperado := range esperados {
		valor, _ := fila.CamposOrigen.Get(campo)
		if valor != esperado {
			t.Fatalf("anotación importada %s, %s: %v; esperado %q", fila.ID, campo, valor, esperado)
		}
	}
}

func exigirDeduccion303(t *testing.T, filas []*registros.Lroe, esperado string) {
	t.Helper()
	var deducible string
	for _, casilla := range modelos.Simular303(filas, 0, "").Casillas {
		if casilla.Casilla == "30" {
			deducible = casilla.Importe
			break
		}
	}
	if deducible != esperado {
		t.Fatalf("303 calculado desde el libro importado: casilla 30 = %q; esperada %q", deducible, esperado)
	}
}

func TestContratoRemotoCorreccionImportes21(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	factura := facturaImportes(s, "C"+s.sufijo)
	clave := claveFactura(factura)
	if err := factura.Validar(s.ejercicio); err != nil {
		t.Fatal(err)
	}
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio, "factura": clave,
		"correccion": "1000.00+210.00=1210.00 -> 800.00+168.00=968.00", "limpieza": "sin anulación automatizada"})
	if gastoDePaginas(t, s.paginas(t, "antes-correccion", lroe.Gastos), clave) {
		t.Fatalf("factura %s ya existe; no se enviará", clave)
	}
	alta, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "alta-correccion-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, alta, clave)
	antes := s.paginas(t, "antes-modificacion", lroe.Gastos)
	exigirUnaClave(t, antes, clave)
	exigirCampos(t, fila(t, lroe.Gastos, antes, "Número factura", factura.Numero), map[string]string{
		"Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	importadasAntes := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now().Add(-time.Minute)), factura)
	exigirImporteImportado(t, importadasAntes[0], map[string]string{
		"Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	exigirDeduccion303(t, importadasAntes, "210.00")
	correccion := lroe.AjusteGasto{Clave: clave, Correccion: true, ImporteTotal: "968.00",
		Lineas: []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{
			"BaseImponible": "800.00", "CuotaIVASoportada": "168.00", "CuotaIVADeducible": "168.00",
			"ImporteGastoIRPF": "800.00", "BienAfectoIRPFYOIVA": "N", "Concepto": "602"}}}}
	modificacion, err := lroeapi.PrepararGastos(s.raiz, time.Now(), "correccion-"+s.sufijo, s.obligado,
		lroeapi.Ajustes{Ejercicio: s.ejercicio, Ajustes: []lroe.AjusteGasto{correccion}}, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, modificacion, clave)
	despues := s.paginas(t, "tras-correccion", lroe.Gastos)
	exigirUnaClave(t, despues, clave)
	exigirCampos(t, fila(t, lroe.Gastos, despues, "Número factura", factura.Numero), map[string]string{
		"Estado": "Correcto", "Importe total": "968,00 €", "Base imponible 1": "800,00 €",
		"Cuota IVA soportada 1": "168,00 €", "Cuota IVA deducible 1": "168,00 €", "Importe gasto IRPF 1": "800,00 €"})
	importadasDespues := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now()), factura)
	exigirImporteImportado(t, importadasDespues[0], map[string]string{
		"Importe total": "968,00 €", "Base imponible 1": "800,00 €",
		"Cuota IVA soportada 1": "168,00 €", "Cuota IVA deducible 1": "168,00 €", "Importe gasto IRPF 1": "800,00 €"})
	exigirDeduccion303(t, importadasDespues, "168.00")
}

func TestContratoRemotoAbono21(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	original := facturaImportes(s, "A"+s.sufijo)
	abono := abonoImportes(s, original)
	for _, factura := range []lroe.FacturaRecibida{original, abono} {
		if err := factura.Validar(s.ejercicio); err != nil {
			t.Fatal(err)
		}
	}
	claveOriginal, claveAbono := claveFactura(original), claveFactura(abono)
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio,
		"factura": claveOriginal, "abono": claveAbono, "relacion": "rectificativa por diferencias",
		"deduccion_neta_esperada": "168.00", "limpieza": "sin anulación automatizada"})
	antes := s.paginas(t, "antes-abono", lroe.Gastos)
	if gastoDePaginas(t, antes, claveOriginal) || gastoDePaginas(t, antes, claveAbono) {
		t.Fatalf("factura %s o abono %s ya existe; no se enviará", claveOriginal, claveAbono)
	}
	alta, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "alta-abono-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{original}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, alta, claveOriginal)
	if !gastoDePaginas(t, s.paginas(t, "antes-rectificativa", lroe.Gastos), claveOriginal) {
		t.Fatalf("falta original %s; no se enviará el abono", claveOriginal)
	}
	rectificativa, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "rectificativa-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{abono}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, rectificativa, claveAbono)
	despues := s.paginas(t, "tras-abono", lroe.Gastos)
	exigirUnaClave(t, despues, claveOriginal)
	exigirUnaClave(t, despues, claveAbono)
	exigirCampos(t, fila(t, lroe.Gastos, despues, "Número factura", original.Numero), map[string]string{
		"Estado": "Correcto", "Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	exigirCampos(t, fila(t, lroe.Gastos, despues, "Número factura", abono.Numero), map[string]string{
		"Estado": "Correcto", "Importe total": "-242,00 €", "Base imponible 1": "-200,00 €",
		"Cuota IVA soportada 1": "-42,00 €", "Cuota IVA deducible 1": "-42,00 €", "Importe gasto IRPF 1": "-200,00 €"})
	importadas := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now()), original, abono)
	exigirImporteImportado(t, importadas[0], map[string]string{
		"Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	exigirImporteImportado(t, importadas[1], map[string]string{
		"Importe total": "-242,00 €", "Base imponible 1": "-200,00 €",
		"Cuota IVA soportada 1": "-42,00 €", "Cuota IVA deducible 1": "-42,00 €", "Importe gasto IRPF 1": "-200,00 €"})
	exigirDeduccion303(t, importadas, "168.00")
}
