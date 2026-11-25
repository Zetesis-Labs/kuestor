package remoto

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestContratoRemotoLoteCorreccionImportes21(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	factura := facturaImportes(s, "C"+s.sufijo)
	factura.Descripcion = "Suministro sintético para corrección de importes"
	clave := claveFactura(factura)
	s.identificar(t, map[string]string{"ejercicio": s.ejercicio, "clave": clave, "servicio": "solo pruebas"})
	if gastoDePaginas(t, s.paginas(t, "antes-lote-importes21", lroe.Gastos), clave) {
		t.Fatal("identidad ya ocupada")
	}
	peticionAlta, _, err := lroe.EscribirAltaGastos(s.obligado, s.ejercicio, []lroe.FacturaRecibida{factura})
	if err != nil {
		t.Fatal(err)
	}
	if err := guardarConsulta(filepath.Join(s.raiz, "alta-lote-importes21-peticion.xml"), peticionAlta); err != nil {
		t.Fatal(err)
	}
	acuseAlta, errEnvio := s.presentar(lroe.Cabecera(s.obligado, lroe.Gastos, s.ejercicio), peticionAlta)
	if len(acuseAlta.XML) > 0 {
		if err := guardarConsulta(filepath.Join(s.raiz, "alta-lote-importes21-acuse.xml"), acuseAlta.XML); err != nil {
			t.Fatal(err)
		}
	}
	_, registrosAlta, err := lroe.LeerRespuestaGastosConFactura(acuseAlta.XML)
	if err != nil || errEnvio != nil || acuseAlta.Tipo != "Correcto" || len(registrosAlta) != 1 || registrosAlta[0].Estado != "Correcto" || registrosAlta[0].ID != clave {
		t.Fatalf("alta incierta: global %s, registros %+v, parse %v, conexión %v; evidencia %s", acuseAlta.Tipo, registrosAlta, err, errEnvio, s.raiz)
	}
	consultaAlta := s.paginas(t, "alta-lote-importes21", lroe.Gastos)
	exigirUnaClave(t, consultaAlta, clave)
	antes := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now()), factura)
	exigirDeduccion303(t, antes, "210.00")
	corregir, total := true, "880.00"
	lineas := []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{
		"BaseImponible": "800.00", "TipoImpositivo": "10.00", "CuotaIVASoportada": "80.00",
		"CuotaIVADeducible": "80.00", "ImporteGastoIRPF": "800.00", "BienAfectoIRPFYOIVA": "N", "Concepto": "602"}}}
	f, err := lroeapi.GuardarAjusteConImportes(s.raiz, s.ejercicio, clave, lineas, "Importes de factura sintética revisados",
		lroe.AjusteImportes{Correccion: &corregir, ImporteTotal: &total})
	if err != nil || f.Ajuste == nil || f.Huella == "" {
		t.Fatalf("ajuste de importes: %+v %v", f, err)
	}
	semilla, modificacion, err := lroeapi.PrepararLote(s.raiz, time.Now().Add(time.Second), "lote-importes21-"+s.sufijo,
		s.obligado, s.ejercicio, "ajustes_2_1", "Importes sintéticos revisados", []lroeapi.SeleccionLote{{Clave: clave, Huella: f.Huella}})
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || modificacion.Operacion != lroe.Modificacion || len(modificacion.Registros) != 1 {
		t.Fatal("lote de modificación incorrecto")
	}
	if err := lroeapi.Enviar(s.raiz, modificacion, time.Now().Add(2*time.Second), s.presentar, true); err != nil {
		t.Fatalf("M00 incierta: %v; evidencia %s", err, s.raiz)
	}
	if modificacion.Pruebas == nil || modificacion.Pruebas.Tipo != "Correcto" || len(modificacion.Pruebas.Registros) != 1 || modificacion.Pruebas.Registros[0].ID != clave || modificacion.Pruebas.Registros[0].Estado != "Correcto" {
		t.Fatalf("acuse M00: %+v", modificacion.Pruebas)
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, modificacion, time.Now().Add(3*time.Second), s.consultar); err != nil {
		t.Fatal(err)
	}
	if modificacion.Pruebas.Verificacion == nil || len(modificacion.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("verificación M00: %+v", modificacion.Pruebas.Verificacion)
	}
	consultaFinal := s.paginas(t, "final-lote-importes21", lroe.Gastos)
	exigirUnaClave(t, consultaFinal, clave)
	exigirCampos(t, fila(t, lroe.Gastos, consultaFinal, "Número factura", factura.Numero), map[string]string{
		"Estado": "Correcto", "Importe total": "880,00 €", "Base imponible 1": "800,00 €",
		"Tipo impositivo 1": "10,00 %", "Cuota IVA soportada 1": "80,00 €", "Cuota IVA deducible 1": "80,00 €"})
	despues := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now().Add(4*time.Second)), factura)
	exigirImporteImportado(t, despues[0], map[string]string{"Importe total": "880,00 €", "Base imponible 1": "800,00 €", "Cuota IVA soportada 1": "80,00 €", "Cuota IVA deducible 1": "80,00 €"})
	exigirDeduccion303(t, despues, "80.00")
	peticionConservada, err := os.ReadFile(filepath.Join(s.raiz, "alta-lote-importes21-peticion.xml"))
	if err != nil || !bytes.Equal(peticionConservada, peticionAlta) {
		t.Fatal("petición original alterada")
	}
	acuseConservado, err := os.ReadFile(filepath.Join(s.raiz, "alta-lote-importes21-acuse.xml"))
	if err != nil || !bytes.Equal(acuseConservado, acuseAlta.XML) {
		t.Fatal("acuse original alterado")
	}
}
