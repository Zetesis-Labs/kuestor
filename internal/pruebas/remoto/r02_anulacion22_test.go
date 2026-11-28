package remoto

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestContratoRemotoAnulacionGastoSinFactura22(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	antes := s.paginas(t, "antes-anulacion22", lroe.GastosSinFactura)
	ocupadas := map[string]bool{}
	for _, pagina := range antes {
		consultados, err := lroe.LeerGastosSinFacturaConsultados(pagina)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range consultados {
			ocupadas[g.Clave] = true
		}
	}
	azar, err := strconv.ParseUint(s.sufijo, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	gasto := lroe.GastoSinFactura{FechaOperacion: s.fecha, Epigrafe: "164500", Concepto: "64201", Importe: "371.51"}
	for intento := 0; intento < 99; intento++ {
		gasto.Linea = int((azar+uint64(intento))%99) + 1
		if !ocupadas[gasto.ID()] {
			break
		}
	}
	if ocupadas[gasto.ID()] {
		t.Fatal("no queda línea libre para el gasto sintético 2.2")
	}
	clave := gasto.ID()
	s.identificar(t, map[string]string{"ejercicio": s.ejercicio, "clave": clave, "operacion": "A00 y AN0 2.2 solo en pruebas"})
	peticionAlta, err := lroe.EscribirGastosSinFactura(s.obligado, s.ejercicio, lroe.Alta, []lroe.GastoSinFactura{gasto})
	if err != nil {
		t.Fatal(err)
	}
	peticionAlta = []byte(strings.Replace(string(peticionAlta), "</ImporteGastoIRPF>", "</ImporteGastoIRPF><CriterioCobrosYPagos>N</CriterioCobrosYPagos>", 1))
	if err := lroeapi.ValidarXSD(peticionAlta, lroe.EsquemaAltaGastosSinFactura); err != nil {
		t.Fatal(err)
	}
	if err := guardarConsulta(filepath.Join(s.raiz, "alta-anulacion22-peticion.xml"), peticionAlta); err != nil {
		t.Fatal(err)
	}
	acuseAlta, errorAlta := s.presentar(lroe.Cabecera(s.obligado, lroe.GastosSinFactura, s.ejercicio), peticionAlta)
	if len(acuseAlta.XML) > 0 {
		if err := guardarConsulta(filepath.Join(s.raiz, "alta-anulacion22-acuse.xml"), acuseAlta.XML); err != nil {
			t.Fatal(err)
		}
	}
	_, registrosAlta, err := lroe.LeerRespuestaGastosSinFactura(acuseAlta.XML)
	if err != nil || errorAlta != nil || acuseAlta.Tipo != "Correcto" || len(registrosAlta) != 1 || registrosAlta[0].ID != clave || registrosAlta[0].Estado != "Correcto" {
		t.Fatalf("alta no concluyente: global %s, registros %+v, parse %v, conexión %v; reconcilia %s en artefactos %s", acuseAlta.Tipo, registrosAlta, err, errorAlta, clave, s.raiz)
	}
	consultadaAlta := s.paginas(t, "alta-anulacion22", lroe.GastosSinFactura)
	filasAlta := filas22(t, consultadaAlta, clave)
	if len(filasAlta) != 1 || filasAlta[0]["Estado"] != "Correcto" {
		t.Fatalf("alta no consultada: %+v", filasAlta)
	}
	importadaAntes := importada22(t, sincronizarLibro(t, s, time.Now().Add(time.Second)), clave)
	if importadaAntes.EstadoLroe == nil || *importadaAntes.EstadoLroe != "Correcto" {
		t.Fatal("alta no importada vigente")
	}
	exigirDeduccion303(t, []*registros.Lroe{importadaAntes}, "0.00")
	revision, err := lroeapi.RevisarGastosSinFactura(s.raiz, s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	var huella string
	for _, g := range revision.Gastos {
		if g.Clave == clave {
			huella = g.Huella
		}
	}
	if huella == "" {
		t.Fatal("sin huella de consulta para AN0")
	}
	semilla, anulacion, err := lroeapi.PrepararAnulacionGastoSinFactura(s.raiz, time.Now().Add(2*time.Second),
		"anulacion22-"+s.sufijo, s.obligado, s.ejercicio, clave, "Gasto sintético de contrato remoto", huella)
	if err != nil {
		t.Fatal(err)
	}
	semillaXML, err := os.ReadFile(filepath.Join(s.raiz, semilla.Carpeta(), semilla.Peticion))
	if err != nil || !bytes.Contains(semillaXML, []byte("<CriterioCobrosYPagos>N</CriterioCobrosYPagos>")) {
		t.Fatalf("la semilla perdió opcional: %v", err)
	}
	if anulacion.Operacion != lroe.Anulacion || anulacion.Esquema != lroe.EsquemaAnulacionGastosSinFactura {
		t.Fatal("expediente AN0 incorrecto")
	}
	if err := lroeapi.Enviar(s.raiz, anulacion, time.Now().Add(3*time.Second), s.presentar, true); err != nil {
		t.Fatalf("AN0 incierta: %v; reconcilia %s, artefactos %s", err, clave, s.raiz)
	}
	if anulacion.Pruebas == nil || anulacion.Pruebas.Tipo != "Correcto" || len(anulacion.Pruebas.Registros) != 1 || anulacion.Pruebas.Registros[0].ID != clave || anulacion.Pruebas.Registros[0].Estado != "Correcto" {
		t.Fatalf("acuse AN0: %+v; artefactos %s", anulacion.Pruebas, s.raiz)
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, anulacion, time.Now().Add(4*time.Second), s.consultar); err != nil {
		t.Fatal(err)
	}
	if anulacion.Pruebas.Verificacion == nil || len(anulacion.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("AN0 sin verificar: %+v", anulacion.Pruebas.Verificacion)
	}
	consultadaFinal := s.paginas(t, "final-anulacion22", lroe.GastosSinFactura)
	filasFinal := filas22(t, consultadaFinal, clave)
	if len(filasFinal) != 1 || filasFinal[0]["Estado"] != "Anulado" {
		t.Fatalf("estado final: %+v", filasFinal)
	}
	importadaFinal := importada22(t, sincronizarLibro(t, s, time.Now().Add(5*time.Second)), clave)
	if importadaFinal.EstadoLroe == nil || *importadaFinal.EstadoLroe != "Anulado" {
		t.Fatal("la importación no refleja AN0")
	}
	exigirDeduccion303(t, []*registros.Lroe{importadaFinal}, "0.00")
	altaConservada, err := os.ReadFile(filepath.Join(s.raiz, "alta-anulacion22-peticion.xml"))
	if err != nil || !bytes.Equal(altaConservada, peticionAlta) {
		t.Fatal("se alteró la petición original")
	}
	acuseConservado, err := os.ReadFile(filepath.Join(s.raiz, "alta-anulacion22-acuse.xml"))
	if err != nil || !bytes.Equal(acuseConservado, acuseAlta.XML) {
		t.Fatal("se alteró el acuse original")
	}
}
