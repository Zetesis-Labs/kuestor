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

func TestUnEnsayoConAnotacionNoCorrectaNoAutorizaElEnvioReal(t *testing.T) {
	for _, estadoRegistro := range []string{"Incorrecto", "AceptadoConErrores"} {
		t.Run(estadoRegistro, func(t *testing.T) {
			root := t.TempDir()
			expediente := prepararReta(t, root)
			ensayo := func(string, []byte) (Respuesta, error) {
				return Respuesta{Tipo: "Correcto", XML: answer(map[string]string{"31-01-2026": estadoRegistro})}, nil
			}
			if err := Enviar(root, expediente, now, ensayo, true); err != nil {
				t.Fatal(err)
			}
			guardado, err := LeerExpediente(root, expediente.Carpeta())
			if err != nil {
				t.Fatal(err)
			}
			llamado := false
			real := func(string, []byte) (Respuesta, error) {
				llamado = true
				return Respuesta{Tipo: "Correcto"}, nil
			}
			if err := Enviar(root, guardado, now.Add(time.Minute), real, false); err == nil || !strings.Contains(err.Error(), "ensayo") || llamado {
				t.Fatalf("estado %s: llamada real %v, error %v", estadoRegistro, llamado, err)
			}
		})
	}
}

func TestUnEnsayoConRespuestaIncompletaNoAutorizaDosAnotaciones(t *testing.T) {
	root := t.TempDir()
	gastos := []lroe.GastoSinFactura{reta("2026-01-31"), reta("2026-02-28")}
	expediente, err := Preparar(root, now, "dos-cuotas", ane, "2026", lroe.Alta, gastos, nil)
	if err != nil {
		t.Fatal(err)
	}
	ensayo := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: answer(map[string]string{"31-01-2026": "Correcto"})}, nil
	}
	if err := Enviar(root, expediente, now, ensayo, true); err != nil {
		t.Fatal(err)
	}
	llamado := false
	real := func(string, []byte) (Respuesta, error) {
		llamado = true
		return Respuesta{}, nil
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), real, false); err == nil || llamado {
		t.Fatalf("respuesta parcial aceptada: llamada real %v, error %v", llamado, err)
	}
}

func TestUnaRespuestaPerdidaTrasAceptarNoPermiteDuplicarAlReleer(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	envios := 0
	servicio := func(string, []byte) (Respuesta, error) {
		envios++
		return Respuesta{}, ErrSinRespuesta
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), servicio, false); !errors.Is(err, ErrSinRespuesta) {
		t.Fatal(err)
	}
	releido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil || releido.Estado != "sin_respuesta" {
		t.Fatalf("tras releer: %+v, %v", releido, err)
	}
	if err := Enviar(root, releido, now.Add(2*time.Minute), servicio, false); err == nil || envios != 1 {
		t.Fatalf("reintento: llamadas %d, error %v", envios, err)
	}
}

func TestUnFalloAlGuardarAcuseNoPermiteDuplicarElEnvioReal(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	momento := now.Add(time.Minute)
	acuse := filepath.Join(root, expediente.Carpeta(), momento.Format(sello)+"-real-respuesta.xml")
	if err := os.Mkdir(acuse, 0700); err != nil {
		t.Fatal(err)
	}
	envios := 0
	servicio := func(string, []byte) (Respuesta, error) {
		envios++
		return Respuesta{Tipo: "Correcto", XML: answer(map[string]string{"31-01-2026": "Correcto"})}, nil
	}
	if err := Enviar(root, expediente, momento, servicio, false); err == nil {
		t.Fatal("el conflicto al guardar el acuse pasó inadvertido")
	}
	releido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, releido, momento.Add(time.Minute), servicio, false); err == nil || envios != 1 {
		t.Fatalf("reintento tras fallar el acuse: llamadas %d, error %v", envios, err)
	}
}

func TestUnFalloAlGuardarIntentoTrasAceptarNoPermiteDuplicar(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	carpeta := filepath.Join(root, expediente.Carpeta())
	envios := 0
	servicio := func(string, []byte) (Respuesta, error) {
		envios++
		if err := os.Chmod(carpeta, 0500); err != nil {
			t.Fatal(err)
		}
		return Respuesta{Tipo: "Correcto", XML: answer(map[string]string{"31-01-2026": "Correcto"})}, nil
	}
	err := Enviar(root, expediente, now.Add(time.Minute), servicio, false)
	if restore := os.Chmod(carpeta, 0700); restore != nil {
		t.Fatal(restore)
	}
	if err == nil {
		t.Fatal("el fallo al persistir el intento pasó inadvertido")
	}
	releido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil || releido.Estado != "sin_respuesta" {
		t.Fatalf("estado tras el fallo de escritura: %+v, %v", releido, err)
	}
	if err := Enviar(root, releido, now.Add(2*time.Minute), servicio, false); err == nil || envios != 1 {
		t.Fatalf("reintento tras el fallo de escritura: llamadas %d, error %v", envios, err)
	}
}

func TestRespuestaFiscalIlegibleConservaElIntentoYNoAutorizaRepetir(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	envios := 0
	servicio := func(string, []byte) (Respuesta, error) {
		envios++
		return Respuesta{Tipo: "Correcto", XML: []byte("<respuesta-rota")}, nil
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), servicio, false); err == nil || !strings.Contains(err.Error(), "respuesta") {
		t.Fatalf("respuesta XML ilegible: %v", err)
	}
	releido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil || releido.Real == nil || releido.Estado != "sin_respuesta" || releido.Real.Respuesta == "" {
		t.Fatalf("intento conservado: %+v, %v", releido, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, expediente.Carpeta(), releido.Real.Respuesta)); err != nil || string(data) != "<respuesta-rota" {
		t.Fatalf("XML fiscal conservado: %q, %v", data, err)
	}
	if err := Enviar(root, releido, now.Add(2*time.Minute), servicio, false); err == nil || envios != 1 {
		t.Fatalf("reintento tras respuesta ilegible: llamadas %d, error %v", envios, err)
	}
}

func TestRechazoFiscalExplicitoConXMLIlegibleSigueRechazado(t *testing.T) {
	root := t.TempDir()
	expediente := prepararReta(t, root)
	if err := Enviar(root, expediente, now, correcto, true); err != nil {
		t.Fatal(err)
	}
	servicio := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Incorrecto", Codigo: "B4_1000001", Mensaje: "Error de validación", XML: []byte("<respuesta-rota")}, nil
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), servicio, false); err == nil || !strings.Contains(err.Error(), "ilegible") {
		t.Fatalf("rechazo con XML ilegible sin error visible: %v", err)
	}
	releido, err := LeerExpediente(root, expediente.Carpeta())
	if err != nil || releido.Estado != "rechazado" || releido.Real == nil || releido.Real.Tipo != "Incorrecto" || releido.Real.Codigo != "B4_1000001" {
		t.Fatalf("rechazo explícito perdido: %+v, %v", releido, err)
	}
	if !strings.Contains(releido.Real.Mensaje, "ilegible") {
		t.Fatalf("diagnóstico de XML perdido: %+v", releido.Real)
	}
}

func TestRespuestaParcialODesconocidaIlegibleQuedaIncierta(t *testing.T) {
	for _, tipo := range []string{"Parcialmente correcto", "Desconocido"} {
		t.Run(tipo, func(t *testing.T) {
			root := t.TempDir()
			expediente := prepararReta(t, root)
			if err := Enviar(root, expediente, now, correcto, true); err != nil {
				t.Fatal(err)
			}
			servicio := func(string, []byte) (Respuesta, error) {
				return Respuesta{Tipo: tipo, XML: []byte("<respuesta-rota")}, nil
			}
			if err := Enviar(root, expediente, now.Add(time.Minute), servicio, false); err == nil || !strings.Contains(err.Error(), "ilegible") {
				t.Fatalf("respuesta %q sin error: %v", tipo, err)
			}
			releido, err := LeerExpediente(root, expediente.Carpeta())
			if err != nil || releido.Estado != "sin_respuesta" {
				t.Fatalf("respuesta %q quedó como %+v, %v", tipo, releido, err)
			}
		})
	}
}
