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

func TestContratoRemotoPrepararTrasladoGasto21(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	origen := s
	origen.ejercicio, origen.fecha = "2025", "2025-12-31"
	destino := s
	destino.ejercicio, destino.fecha = "2026", "2026-01-02"
	factura := facturaImportes(origen, "V"+s.sufijo)
	clave := claveFactura(factura)
	s.identificar(t, map[string]string{"clave": clave, "origen": origen.ejercicio, "destino": destino.ejercicio, "servicio": "solo pruebas"})
	if gastoDePaginas(t, origen.paginas(t, "antes-traslado-api-origen", lroe.Gastos), clave) ||
		gastoDePaginas(t, destino.paginas(t, "antes-traslado-api-destino", lroe.Gastos), clave) {
		t.Fatal("la identidad sintética ya está ocupada")
	}
	alta, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now().Add(-time.Minute), "alta-traslado-api-"+s.sufijo,
		s.obligado, lroeapi.AltasGastos{Ejercicio: origen.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	origen.enviarYVerificar(t, alta, clave)
	preparacion := origen.paginas(t, "alta-traslado-api-origen", lroe.Gastos)
	exigirUnaClave(t, preparacion, clave)
	importadaOrigen := seleccionarImportadas(t, sincronizarLibro(t, origen, time.Now().Add(time.Second)), factura)
	exigirDeduccion303(t, importadaOrigen, "210.00")
	anotados, err := lroe.LeerGastosRecibidos(preparacion...)
	if err != nil {
		t.Fatal(err)
	}
	var huella string
	for _, g := range anotados {
		if g.Clave == clave {
			huella = lroe.HuellaGastoRecibido(g)
		}
	}
	if huella == "" {
		t.Fatal("sin huella de origen")
	}
	carpetaAlta := filepath.Join(s.raiz, alta.Carpeta())
	peticionOriginal, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	acuseOriginal, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Pruebas.Respuesta))
	if err != nil {
		t.Fatal(err)
	}
	semilla, anulacion, altaDestino, err := lroeapi.PrepararTrasladoGasto(s.raiz, time.Now().Add(2*time.Second),
		"traslado-api-"+s.sufijo, s.obligado, origen.ejercicio, clave, destino.fecha,
		"Fecha de recepción sintética corregida", huella)
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || anulacion.Operacion != lroe.Anulacion || altaDestino.Operacion != lroe.Alta ||
		altaDestino.Ejercicio != destino.ejercicio || altaDestino.TrasladoOrigen != anulacion.Carpeta() {
		t.Fatalf("tríada de traslado inválida: %+v %+v %+v", semilla, anulacion, altaDestino)
	}
	peticionDestino, err := os.ReadFile(filepath.Join(s.raiz, altaDestino.Carpeta(), altaDestino.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(peticionDestino, []byte("<FechaRecepcion>02-01-2026</FechaRecepcion>")) ||
		!bytes.Contains(peticionDestino, []byte("<FechaExpedicionFactura>31-12-2025</FechaExpedicionFactura>")) {
		t.Fatal("petición destino no conserva identidad o recepción nueva")
	}
	if gastoDePaginas(t, destino.paginas(t, "destino-antes-an0-api", lroe.Gastos), clave) {
		t.Fatal("destino ya ocupado antes de AN0")
	}
	origen.enviarYVerificar(t, anulacion, clave)
	trasAN0 := origen.paginas(t, "tras-an0-api-origen", lroe.Gastos)
	exigirUnaClave(t, trasAN0, clave)
	if filas := fila(t, lroe.Gastos, trasAN0, "Número factura", factura.Numero); filas["Estado"] != "Anulado" {
		t.Fatalf("origen no anulado: %+v", filas)
	}
	destino.enviarYVerificar(t, altaDestino, clave)
	trasA00 := destino.paginas(t, "tras-a00-api-destino", lroe.Gastos)
	exigirUnaClave(t, trasA00, clave)
	if filas := fila(t, lroe.Gastos, trasA00, "Número factura", factura.Numero); filas["Estado"] != "Correcto" || filas["Fecha recepción"] != "02/01/2026" {
		t.Fatalf("destino no actualizado: %+v", filas)
	}
	importadaOrigen = seleccionarImportadas(t, sincronizarLibro(t, origen, time.Now().Add(3*time.Second)), factura)
	if importadaOrigen[0].EstadoLroe == nil || *importadaOrigen[0].EstadoLroe != "Anulado" {
		t.Fatal("origen importado sigue vigente")
	}
	exigirDeduccion303(t, importadaOrigen, "0.00")
	facturaDestino := factura
	facturaDestino.FechaRecepcion = destino.fecha
	importadaDestino := seleccionarImportadas(t, sincronizarLibro(t, destino, time.Now().Add(4*time.Second)), facturaDestino)
	if importadaDestino[0].EstadoLroe == nil || *importadaDestino[0].EstadoLroe != "Correcto" {
		t.Fatal("destino importado no vigente")
	}
	exigirDeduccion303(t, importadaDestino, "210.00")
	peticionConservada, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Peticion))
	if err != nil || !bytes.Equal(peticionConservada, peticionOriginal) {
		t.Fatal("petición de origen alterada")
	}
	acuseConservado, err := os.ReadFile(filepath.Join(carpetaAlta, alta.Pruebas.Respuesta))
	if err != nil || !bytes.Equal(acuseConservado, acuseOriginal) {
		t.Fatal("acuse de origen alterado")
	}
}
