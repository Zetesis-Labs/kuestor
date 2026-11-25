package remoto

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestContratoRemotoTrasladoEntreEjercicios21(t *testing.T) {
	s := nuevoEscenario(t)
	origen := s
	origen.ejercicio, origen.fecha = "2025", "2025-12-31"
	destino := s
	destino.ejercicio, destino.fecha = "2026", "2026-01-02"
	factura := facturaImportes(origen, "T"+s.sufijo)
	clave := claveFactura(factura)
	s.identificar(t, map[string]string{"clave": clave, "ejercicio_origen": origen.ejercicio,
		"ejercicio_destino": destino.ejercicio, "recepcion_origen": origen.fecha, "recepcion_destino": destino.fecha})
	if gastoDePaginas(t, origen.paginas(t, "antes-origen", lroe.Gastos), clave) ||
		gastoDePaginas(t, destino.paginas(t, "antes-destino", lroe.Gastos), clave) {
		t.Fatal("identidad sintética ya ocupada")
	}
	altaOrigen, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now(), "r02-origen-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: origen.ejercicio, Facturas: []lroe.FacturaRecibida{factura}})
	if err != nil {
		t.Fatal(err)
	}
	origen.enviarYVerificar(t, altaOrigen, clave)
	exigirUnaClave(t, origen.paginas(t, "alta-origen", lroe.Gastos), clave)
	peticionOrigen, err := os.ReadFile(filepath.Join(s.raiz, filepath.FromSlash(altaOrigen.Carpeta()), altaOrigen.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	modificacion := bytes.Replace(peticionOrigen, []byte("<Operacion>A00</Operacion>"), []byte("<Operacion>M00</Operacion>"), 1)
	modificacion = bytes.Replace(modificacion, []byte("<FechaRecepcion>31-12-2025</FechaRecepcion>"), []byte("<FechaRecepcion>02-01-2026</FechaRecepcion>"), 1)
	if bytes.Equal(modificacion, peticionOrigen) || !bytes.Contains(modificacion, []byte("<Operacion>M00</Operacion>")) ||
		!bytes.Contains(modificacion, []byte("<FechaRecepcion>02-01-2026</FechaRecepcion>")) {
		t.Fatal("probe M00 no cambió operación y recepción")
	}
	if err := guardarConsulta(filepath.Join(s.raiz, "m00-interejercicio-peticion.xml"), modificacion); err != nil {
		t.Fatal(err)
	}
	respuestaM, errorM := s.presentar(lroe.Cabecera(s.obligado, lroe.Gastos, origen.ejercicio), modificacion)
	if len(respuestaM.XML) > 0 {
		if err := guardarConsulta(filepath.Join(s.raiz, "m00-interejercicio-acuse.xml"), respuestaM.XML); err != nil {
			t.Fatal(err)
		}
	}
	_, registrosM, err := lroe.LeerRespuestaGastosConFactura(respuestaM.XML)
	if err != nil {
		t.Fatalf("acuse M00: %v; conexión: %v; evidencia %s", err, errorM, s.raiz)
	}
	if len(registrosM) != 1 || registrosM[0].ID != clave || registrosM[0].Codigo != "B4_2000108" {
		t.Fatalf("M00 interejercicio inesperada: global %s, registros %+v; evidencia %s", respuestaM.Tipo, registrosM, s.raiz)
	}
	t.Logf("M00 interejercicio rechazada: código %s", registrosM[0].Codigo)
	exigirCampos(t, fila(t, lroe.Gastos, origen.paginas(t, "post-m00-origen", lroe.Gastos), "Número factura", factura.Numero),
		map[string]string{"Estado": "Correcto", "Fecha recepción": "31/12/2025"})

	facturaDestino := factura
	facturaDestino.FechaRecepcion = destino.fecha
	altaDestino, err := lroeapi.PrepararAltaGastos(s.raiz, time.Now().Add(time.Second), "r02-destino-"+s.sufijo, s.obligado,
		lroeapi.AltasGastos{Ejercicio: destino.ejercicio, Facturas: []lroe.FacturaRecibida{facturaDestino}})
	if err != nil {
		t.Fatal(err)
	}
	if err := lroeapi.Enviar(s.raiz, altaDestino, time.Now().Add(2*time.Second), s.presentar, true); err != nil {
		t.Fatalf("alta destino incierta: %v; reconcilia clave %s en 2025 y 2026; evidencia %s", err, clave, s.raiz)
	}
	if altaDestino.Pruebas == nil || altaDestino.Pruebas.Tipo != "Correcto" || len(altaDestino.Pruebas.Registros) != 1 ||
		altaDestino.Pruebas.Registros[0].Estado != "Correcto" || altaDestino.Pruebas.Registros[0].ID != clave {
		t.Fatalf("A00 destino con origen vigente no aceptada: %+v; evidencia %s", altaDestino.Pruebas, s.raiz)
	}
	t.Logf("A00 destino antes de AN0 origen: global %s, registro %s, código %s", altaDestino.Pruebas.Tipo,
		altaDestino.Pruebas.Registros[0].Estado, altaDestino.Pruebas.Registros[0].Codigo)

	consultadosOrigen, err := lroe.LeerGastosRecibidos(origen.paginas(t, "antes-an0-origen", lroe.Gastos)...)
	if err != nil {
		t.Fatal(err)
	}
	var anotada *lroe.GastoRecibido
	for i := range consultadosOrigen {
		if consultadosOrigen[i].Clave == clave {
			anotada = &consultadosOrigen[i]
		}
	}
	if anotada == nil {
		t.Fatal("origen no figura para AN0")
	}
	peticionAN0, err := lroe.AnularGastosConFactura(s.obligado, origen.ejercicio, []lroe.GastoRecibido{*anotada})
	if err != nil {
		t.Fatal(err)
	}
	if err := guardarConsulta(filepath.Join(s.raiz, "an0-origen-peticion.xml"), peticionAN0); err != nil {
		t.Fatal(err)
	}
	respuestaAN0, errorAN0 := s.presentar(lroe.Cabecera(s.obligado, lroe.Gastos, origen.ejercicio), peticionAN0)
	if len(respuestaAN0.XML) > 0 {
		if err := guardarConsulta(filepath.Join(s.raiz, "an0-origen-acuse.xml"), respuestaAN0.XML); err != nil {
			t.Fatal(err)
		}
	}
	_, registrosAN0, err := lroe.LeerRespuestaAnulacionGastosConFactura(respuestaAN0.XML)
	if err != nil || errorAN0 != nil || respuestaAN0.Tipo != "Correcto" || len(registrosAN0) != 1 || registrosAN0[0].Estado != "Correcto" {
		t.Fatalf("AN0 origen no concluyente: global %s, registros %+v, parse %v, conexión %v; evidencia %s", respuestaAN0.Tipo, registrosAN0, err, errorAN0, s.raiz)
	}
	for _, caso := range []struct {
		s      escenario
		estado string
	}{{origen, "Anulado"}, {destino, "Correcto"}} {
		paginas := caso.s.paginas(t, fmt.Sprintf("final-%s", caso.s.ejercicio), lroe.Gastos)
		exigirUnaClave(t, paginas, clave)
		filas := fila(t, lroe.Gastos, paginas, "Número factura", factura.Numero)
		if filas["Estado"] != caso.estado {
			t.Fatalf("ejercicio %s: estado %s, esperado %s", caso.s.ejercicio, filas["Estado"], caso.estado)
		}
	}
}
