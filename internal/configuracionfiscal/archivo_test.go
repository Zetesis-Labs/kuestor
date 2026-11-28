package configuracionfiscal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestVersionConservaLegacyYRechazaEdicionDesfasada(t *testing.T) {
	raiz := t.TempDir()
	os.MkdirAll(filepath.Join(raiz, "asistencia"), 0700)
	original := []byte(`{"identidad":{"valor":{"nif":"PRUEBA"}},"desconocido":{"conservar":true}}`)
	os.WriteFile(filepath.Join(raiz, "asistencia/perfil-fiscal.json"), original, 0600)
	e, err := Leer(raiz)
	if err != nil {
		t.Fatal(err)
	}
	nueva := e.Datos
	nueva.Agenda = json.RawMessage(`{"territorio":"bizkaia","obligaciones":[{"modelo":"349","nombre":"Operaciones comunitarias","periodicidad":"mensual","primer_periodo":"2026-01","fuente":"Censo de prueba"}]}`)
	guardada, err := Guardar(raiz, e.Huella, nueva, "2026-10-25T10:00:00Z", "titular", "Alta de obligación")
	if err != nil || len(guardada.Historial) != 1 {
		t.Fatal(guardada, err)
	}
	if _, err := Guardar(raiz, e.Huella, nueva, "2026-10-25T11:00:00Z", "titular", "Cambio concurrente"); err == nil {
		t.Fatal("aceptó versión desfasada")
	}
	recibida, err := Leer(raiz)
	if err != nil || string(recibida.Datos.Perfil) != string(original) {
		t.Fatal("perfil perdido", err)
	}
	legacy, err := os.ReadFile(filepath.Join(raiz, "asistencia/perfil-fiscal.json"))
	if err != nil || string(legacy) != string(original) {
		t.Fatal("reescribió legacy", err)
	}
}

func TestHistorialConservaPuntoDePartidaYDetectaAlteraciones(t *testing.T) {
	raiz := t.TempDir()
	original, err := Leer(raiz)
	if err != nil {
		t.Fatal(err)
	}
	datos := original.Datos
	datos.Perfil = json.RawMessage(`{"actividad":{"valor":{"forma":"autonomo"}}}`)
	primero, err := Guardar(raiz, original.Huella, datos, "2026-10-25T10:00:00Z", "titular", "Documentar actividad")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(raiz, primero.Ruta))
	if err != nil {
		t.Fatal(err)
	}
	var cambio Cambio
	if err := json.Unmarshal(raw, &cambio); err != nil {
		t.Fatal(err)
	}
	if cambio.Antes == nil || string(cambio.Antes.Perfil) != string(original.Datos.Perfil) {
		t.Fatal("perdió configuración anterior al primer cambio")
	}
	datos.Perfil = json.RawMessage(`{"actividad":{"valor":{"forma":"sociedad"}}}`)
	segundo, err := Guardar(raiz, primero.Huella, datos, "2026-10-25T11:00:00Z", "titular", "Corregir actividad")
	if err != nil || len(segundo.Historial) != 2 {
		t.Fatal(segundo, err)
	}
	cambio.Motivo = "Alteración posterior"
	adulterado, err := json.Marshal(cambio)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, primero.Ruta), adulterado, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Leer(raiz); err == nil {
		t.Fatal("aceptó alteración de versión histórica")
	}
}
