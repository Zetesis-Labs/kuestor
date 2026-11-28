package lroeapi

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestPrepararAnulacionGastoSinFacturaDesdeConsulta(t *testing.T) {
	root := consulta22Guardada(t)
	path := filepath.Join(root, "originales/lroe/servicio/2026-10-25T100100/140-2026-2.2-p1.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "<ImporteGastoIRPF>371.51</ImporteGastoIRPF>", "<ReferenciaBien>BIEN2026</ReferenciaBien><ImporteGastoIRPF>371.51</ImporteGastoIRPF><CriterioCobrosYPagos>N</CriterioCobrosYPagos>", 1))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	huella := revision.Gastos[0].Huella
	semilla, anulacion, err := PrepararAnulacionGastoSinFactura(root, now, "anula-reta", obligado22, "2026", clave22, "Gasto duplicado", huella)
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta || anulacion.SoloPruebas || anulacion.Operacion != lroe.Anulacion || anulacion.Esquema != lroe.EsquemaAnulacionGastosSinFactura || anulacion.Base != revision.Consulta || anulacion.HuellaOrigen != huella || anulacion.Motivo != "Gasto duplicado" {
		t.Fatalf("expedientes A00/AN0: %+v %+v", semilla, anulacion)
	}
	semillaXML, err := os.ReadFile(filepath.Join(root, semilla.Carpeta(), semilla.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(semillaXML), "<ReferenciaBien>BIEN2026</ReferenciaBien>") || !strings.Contains(string(semillaXML), "<CriterioCobrosYPagos>N</CriterioCobrosYPagos>") {
		t.Error("semilla perdió campos opcionales consultados")
	}
	anulacionXML, err := os.ReadFile(filepath.Join(root, anulacion.Carpeta(), anulacion.Peticion))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(anulacionXML), "<IDGasto>") || strings.Contains(string(anulacionXML), "<ImporteGastoIRPF>") {
		t.Error("AN0 no envía exclusivamente identidad")
	}
	otraSemilla, otraAnulacion, err := PrepararAnulacionGastoSinFactura(root, now.Add(time.Minute), "anula-reta", obligado22, "2026", clave22, "Gasto duplicado", huella)
	if err != nil || otraSemilla.Carpeta() != semilla.Carpeta() || otraAnulacion.Carpeta() != anulacion.Carpeta() {
		t.Fatalf("reintento: %+v %+v %v", otraSemilla, otraAnulacion, err)
	}
	if _, _, err := PrepararAnulacionGastoSinFactura(root, now, "anula-reta", obligado22, "2026", clave22, "Motivo distinto", huella); err == nil {
		t.Error("cambió motivo de expediente ya preparado")
	}
	if _, _, err := PrepararAnulacionGastoSinFactura(root, now, "anula-reta", obligado22, "2026", clave22, "Gasto duplicado", "otra"); !errors.Is(err, ErrOrigenDesfasado) {
		t.Errorf("huella desfasada: %v", err)
	}
}

func TestPrepararAnulacionGastoSinFacturaRecuperaFichaParcial(t *testing.T) {
	root := consulta22Guardada(t)
	revision, err := RevisarGastosSinFactura(root, "2026")
	if err != nil {
		t.Fatal(err)
	}
	_, anulacion, err := PrepararAnulacionGastoSinFactura(root, now, "anula-reta", obligado22, "2026", clave22, "Gasto duplicado", revision.Gastos[0].Huella)
	if err != nil {
		t.Fatal(err)
	}
	peticion := filepath.Join(root, anulacion.Carpeta(), anulacion.Peticion)
	antes, err := os.ReadFile(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, anulacion.Carpeta(), expedienteFile)); err != nil {
		t.Fatal(err)
	}
	_, recuperada, err := PrepararAnulacionGastoSinFactura(root, now.Add(time.Minute), "anula-reta", obligado22, "2026", clave22, "Gasto duplicado", revision.Gastos[0].Huella)
	if err != nil || recuperada.Carpeta() != anulacion.Carpeta() {
		t.Fatalf("reintento tras ficha parcial: %+v %v", recuperada, err)
	}
	despues, err := os.ReadFile(peticion)
	if err != nil || string(despues) != string(antes) {
		t.Fatal("el reintento cambió la petición original")
	}
}
