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

func TestContratoRemotoAnulacion21(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	factura := facturaImportes(s, "N"+s.sufijo)
	clave := claveFactura(factura)
	if err := factura.Validar(s.ejercicio); err != nil {
		t.Fatal(err)
	}
	s.identificar(t, map[string]string{"nif": s.obligado.NIF, "ejercicio": s.ejercicio,
		"factura": clave, "operacion": "alta y anulación 2.1 en pruebas", "iva_antes": "210.00", "iva_despues": "0.00"})
	if gastoDePaginas(t, s.paginas(t, "antes-anulacion21", lroe.Gastos), clave) {
		t.Fatalf("la factura %s ya existe en pruebas; no se enviará el alta", clave)
	}

	alta, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "alta-anulacion21-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: s.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	s.enviarYVerificar(t, alta, clave)
	antes := s.paginas(t, "tras-alta-anulacion21", lroe.Gastos)
	exigirUnaClave(t, antes, clave)
	exigirCampos(t, fila(t, lroe.Gastos, antes, "Número factura", factura.Numero), map[string]string{
		"Estado": "Correcto", "Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	importadasAntes := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now().Add(-time.Minute)), factura)
	exigirDeduccion303(t, importadasAntes, "210.00")

	var huella string
	anotadas, err := lroe.LeerGastosRecibidos(antes...)
	if err != nil {
		t.Fatal(err)
	}
	for _, anotada := range anotadas {
		if anotada.Clave == clave {
			if anotada.Estado != "Correcto" {
				t.Fatalf("la factura %s no está en vigor: %s", clave, anotada.Estado)
			}
			huella = lroe.HuellaGastoRecibido(anotada)
		}
	}
	if huella == "" {
		t.Fatalf("la factura %s no aparece en la consulta anterior a AN0", clave)
	}
	carpetaAlta := filepath.Join(s.raiz, filepath.FromSlash(alta.Carpeta()))
	peticionAlta, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	acuseAlta, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Pruebas.Respuesta))
	if err != nil {
		t.Fatal(err)
	}

	_, anulacion, err := lroeapi.PrepararAnulacionGastos(s.raiz, time.Now().Add(time.Second),
		"anulacion21-"+s.sufijo, s.obligado, s.ejercicio, clave, "Factura sintética del contrato remoto", huella)
	if err != nil {
		t.Fatal(err)
	}
	if anulacion.Operacion != lroe.Anulacion || anulacion.Esquema != lroe.EsquemaAnulacionGastosConFactura ||
		len(anulacion.Registros) != 1 || anulacion.Registros[0].Clave != clave {
		t.Fatalf("expediente AN0 incorrecto: operación %s, esquema %s, registros %+v", anulacion.Operacion,
			anulacion.Esquema, anulacion.Registros)
	}
	if err := lroeapi.Enviar(s.raiz, anulacion, time.Now().Add(2*time.Second), s.presentar, true); err != nil {
		t.Fatalf("AN0 sin respuesta concluyente: %v; reconcilia NIF %s, ejercicio %s, clave %s, artefactos %s antes de repetir",
			err, s.obligado.NIF, s.ejercicio, clave, s.raiz)
	}
	if anulacion.Pruebas == nil || anulacion.Pruebas.Tipo != "Correcto" || len(anulacion.Pruebas.Registros) != 1 ||
		(anulacion.Pruebas.Registros[0].Estado != "Correcto" && anulacion.Pruebas.Registros[0].Estado != "Anulado") ||
		anulacion.Pruebas.Registros[0].ID != clave {
		t.Fatalf("acuse AN0 no aceptado para %s: %+v; artefactos %s", clave, anulacion.Pruebas, s.raiz)
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, anulacion, time.Now().Add(3*time.Second), s.consultar); err != nil {
		t.Fatalf("verificación AN0: %v; artefactos %s", err, s.raiz)
	}
	if anulacion.Pruebas.Verificacion == nil || len(anulacion.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("AN0 no verificada: %+v; artefactos %s", anulacion.Pruebas.Verificacion, s.raiz)
	}
	despues := s.paginas(t, "tras-anulacion21", lroe.Gastos)
	exigirUnaClave(t, despues, clave)
	exigirCampos(t, fila(t, lroe.Gastos, despues, "Número factura", factura.Numero), map[string]string{
		"Estado": "Anulado", "Importe total": "1.210,00 €", "Base imponible 1": "1.000,00 €",
		"Cuota IVA soportada 1": "210,00 €", "Cuota IVA deducible 1": "210,00 €"})
	importadasDespues := seleccionarImportadas(t, sincronizarLibro(t, s, time.Now()), factura)
	if importadasDespues[0].EstadoLroe == nil || *importadasDespues[0].EstadoLroe != "Anulado" {
		t.Fatalf("la factura importada %s no está Anulada", clave)
	}
	exigirDeduccion303(t, importadasDespues, "0.00")
	peticionConservada, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	acuseConservado, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Pruebas.Respuesta))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(peticionAlta, peticionConservada) || !bytes.Equal(acuseAlta, acuseConservado) {
		t.Fatal("la petición o el acuse originales del alta cambiaron tras AN0")
	}
}
