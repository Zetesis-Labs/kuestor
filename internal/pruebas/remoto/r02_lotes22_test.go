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

func TestContratoRemotoLotesGastosSinFactura22(t *testing.T) {
	s := nuevoEscenario(t)
	if err := libro.Sembrar(s.raiz); err != nil {
		t.Fatal(err)
	}
	ocupadas := map[string]bool{}
	for _, pagina := range s.paginas(t, "antes-lote22", lroe.GastosSinFactura) {
		anotados, err := lroe.LeerGastosSinFacturaConsultados(pagina)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range anotados {
			ocupadas[g.Clave] = true
		}
	}
	azar, err := strconv.ParseUint(s.sufijo, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	var gastos []lroe.GastoSinFactura
	for intento := 0; intento < 99 && len(gastos) < 2; intento++ {
		g := lroe.GastoSinFactura{FechaOperacion: s.fecha, Epigrafe: "164500", Concepto: "64201", Linea: int((azar+uint64(intento))%99) + 1, Importe: "371.51"}
		if !ocupadas[g.ID()] {
			gastos = append(gastos, g)
			ocupadas[g.ID()] = true
		}
	}
	if len(gastos) != 2 {
		t.Fatal("no hay dos líneas libres para el lote 2.2")
	}
	s.identificar(t, map[string]any{"ejercicio": s.ejercicio, "claves": []string{gastos[0].ID(), gastos[1].ID()}, "servicio": "solo pruebas"})
	peticionAlta, err := lroe.EscribirGastosSinFactura(s.obligado, s.ejercicio, lroe.Alta, gastos)
	if err != nil {
		t.Fatal(err)
	}
	peticionAlta = []byte(strings.Replace(string(peticionAlta), "</ImporteGastoIRPF>", "</ImporteGastoIRPF><CriterioCobrosYPagos>N</CriterioCobrosYPagos>", 1))
	if err := lroeapi.ValidarXSD(peticionAlta, lroe.EsquemaAltaGastosSinFactura); err != nil {
		t.Fatal(err)
	}
	if err := guardarConsulta(filepath.Join(s.raiz, "alta-lote22-peticion.xml"), peticionAlta); err != nil {
		t.Fatal(err)
	}
	acuseAlta, errEnvio := s.presentar(lroe.Cabecera(s.obligado, lroe.GastosSinFactura, s.ejercicio), peticionAlta)
	if len(acuseAlta.XML) > 0 {
		if err := guardarConsulta(filepath.Join(s.raiz, "alta-lote22-acuse.xml"), acuseAlta.XML); err != nil {
			t.Fatal(err)
		}
	}
	_, registrosAlta, err := lroe.LeerRespuestaGastosSinFactura(acuseAlta.XML)
	if err != nil || errEnvio != nil || acuseAlta.Tipo != "Correcto" || len(registrosAlta) != 2 {
		t.Fatalf("alta lote incierta: %s, %d registros, parse %v, conexión %v; evidencia %s", acuseAlta.Tipo, len(registrosAlta), err, errEnvio, s.raiz)
	}
	for _, r := range registrosAlta {
		if r.Estado != "Correcto" {
			t.Fatalf("alta lote: registro %s", r.Estado)
		}
	}
	paginasAlta := s.paginas(t, "alta-lote22", lroe.GastosSinFactura)
	for _, g := range gastos {
		filas := filas22(t, paginasAlta, g.ID())
		if len(filas) != 1 || filas[0]["Estado"] != "Correcto" {
			t.Fatalf("alta no consultada de %s: %+v", g.ID(), filas)
		}
	}
	_ = sincronizarLibro(t, s, time.Now().Add(time.Second))
	revision, err := lroeapi.RevisarGastosSinFactura(s.raiz, s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	seleccion := make([]lroeapi.SeleccionLote, 0, 2)
	for i, g := range gastos {
		var huella string
		for _, r := range revision.Gastos {
			if r.Clave == g.ID() {
				huella = r.Huella
			}
		}
		if huella == "" {
			t.Fatalf("sin huella de %s", g.ID())
		}
		importe := "371.52"
		if i == 1 {
			importe = "371.53"
		}
		seleccion = append(seleccion, lroeapi.SeleccionLote{Clave: g.ID(), Huella: huella, Importe: importe})
	}
	semilla, modificacion, err := lroeapi.PrepararLote(s.raiz, time.Now().Add(2*time.Second), "lote-m00-"+s.sufijo,
		s.obligado, s.ejercicio, "modificacion_2_2", "Importes sintéticos revisados", seleccion)
	if err != nil {
		t.Fatal(err)
	}
	semillaXML, err := os.ReadFile(filepath.Join(s.raiz, semilla.Carpeta(), semilla.Peticion))
	if err != nil || !bytes.Contains(semillaXML, []byte("<CriterioCobrosYPagos>N</CriterioCobrosYPagos>")) {
		t.Fatalf("semilla perdió opcional: %v", err)
	}
	modificacionXML, err := os.ReadFile(filepath.Join(s.raiz, modificacion.Carpeta(), modificacion.Peticion))
	if err != nil || !bytes.Contains(modificacionXML, []byte("<CriterioCobrosYPagos>N</CriterioCobrosYPagos>")) {
		t.Fatalf("M00 perdió opcional: %v", err)
	}
	if err := lroeapi.Enviar(s.raiz, modificacion, time.Now().Add(3*time.Second), s.presentar, true); err != nil {
		t.Fatalf("M00 lote incierta: %v; evidencia %s", err, s.raiz)
	}
	if modificacion.Pruebas == nil || modificacion.Pruebas.Tipo != "Correcto" || len(modificacion.Pruebas.Registros) != 2 {
		t.Fatalf("acuse M00: %+v", modificacion.Pruebas)
	}
	for _, r := range modificacion.Pruebas.Registros {
		if r.Estado != "Correcto" {
			t.Fatalf("M00 lote: registro %s", r.Estado)
		}
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, modificacion, time.Now().Add(4*time.Second), s.consultar); err != nil {
		t.Fatal(err)
	}
	if modificacion.Pruebas.Verificacion == nil || len(modificacion.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("M00 no verificada: %+v", modificacion.Pruebas.Verificacion)
	}
	postM00 := s.paginas(t, "tras-m00-lote22", lroe.GastosSinFactura)
	for i, g := range gastos {
		filas := filas22(t, postM00, g.ID())
		importe := "371,52 €"
		if i == 1 {
			importe = "371,53 €"
		}
		if len(filas) != 1 || filas[0]["Estado"] != "Correcto" || filas[0]["Importe gasto IRPF 1"] != importe {
			t.Fatalf("M00 no actualizó %s: %+v", g.ID(), filas)
		}
	}
	importadasM00 := sincronizarLibro(t, s, time.Now().Add(5*time.Second))
	for _, g := range gastos {
		_ = importada22(t, importadasM00, g.ID())
	}
	if err := lroeapi.Retirar(s.raiz, modificacion, time.Now().Add(6*time.Second), "Ensayo terminado; anulación sintética posterior"); err != nil {
		t.Fatal(err)
	}
	revision, err = lroeapi.RevisarGastosSinFactura(s.raiz, s.ejercicio)
	if err != nil {
		t.Fatal(err)
	}
	seleccionAN0 := make([]lroeapi.SeleccionLote, 0, 2)
	for _, g := range gastos {
		for _, r := range revision.Gastos {
			if r.Clave == g.ID() {
				seleccionAN0 = append(seleccionAN0, lroeapi.SeleccionLote{Clave: g.ID(), Huella: r.Huella})
			}
		}
	}
	if len(seleccionAN0) != 2 {
		t.Fatal("faltan dos huellas para AN0")
	}
	semillaAN0, anulacion, err := lroeapi.PrepararLote(s.raiz, time.Now().Add(7*time.Second), "lote-an0-"+s.sufijo,
		s.obligado, s.ejercicio, "anulacion_2_2", "Fin del ensayo sintético", seleccionAN0)
	if err != nil {
		t.Fatal(err)
	}
	semillaAN0XML, err := os.ReadFile(filepath.Join(s.raiz, semillaAN0.Carpeta(), semillaAN0.Peticion))
	if err != nil || !bytes.Contains(semillaAN0XML, []byte("<CriterioCobrosYPagos>N</CriterioCobrosYPagos>")) {
		t.Fatalf("semilla AN0 perdió opcional: %v", err)
	}
	if err := lroeapi.Enviar(s.raiz, anulacion, time.Now().Add(8*time.Second), s.presentar, true); err != nil {
		t.Fatalf("AN0 lote incierta: %v; evidencia %s", err, s.raiz)
	}
	if anulacion.Pruebas == nil || anulacion.Pruebas.Tipo != "Correcto" || len(anulacion.Pruebas.Registros) != 2 {
		t.Fatalf("acuse AN0: %+v", anulacion.Pruebas)
	}
	for _, r := range anulacion.Pruebas.Registros {
		if r.Estado != "Correcto" {
			t.Fatalf("AN0 lote: registro %s", r.Estado)
		}
	}
	if err := lroeapi.VerificarEnPruebas(s.raiz, anulacion, time.Now().Add(9*time.Second), s.consultar); err != nil {
		t.Fatal(err)
	}
	if anulacion.Pruebas.Verificacion == nil || len(anulacion.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("AN0 no verificada: %+v", anulacion.Pruebas.Verificacion)
	}
	postAN0 := s.paginas(t, "tras-an0-lote22", lroe.GastosSinFactura)
	for _, g := range gastos {
		filas := filas22(t, postAN0, g.ID())
		if len(filas) != 1 || filas[0]["Estado"] != "Anulado" {
			t.Fatalf("AN0 no anuló %s: %+v", g.ID(), filas)
		}
	}
	importadasAN0 := sincronizarLibro(t, s, time.Now().Add(10*time.Second))
	for _, g := range gastos {
		fila := importada22(t, importadasAN0, g.ID())
		if fila.EstadoLroe == nil || *fila.EstadoLroe != "Anulado" {
			t.Fatalf("gasto %s importado vigente", g.ID())
		}
		exigirDeduccion303(t, []*registros.Lroe{fila}, "0.00")
	}
	conservada, err := os.ReadFile(filepath.Join(s.raiz, "alta-lote22-peticion.xml"))
	if err != nil || !bytes.Equal(conservada, peticionAlta) {
		t.Fatal("petición A00 original alterada")
	}
	acuseConservado, err := os.ReadFile(filepath.Join(s.raiz, "alta-lote22-acuse.xml"))
	if err != nil || !bytes.Equal(acuseConservado, acuseAlta.XML) {
		t.Fatal("acuse A00 original alterado")
	}
}
