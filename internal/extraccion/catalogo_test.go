package extraccion

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCatalogData(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "asistencia"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := `{"version":1,"criterio":"prueba","documentos":[{"fichero":"12345678Z_0001.pdf","campos":[{"campo":"modelo","valor":"303"},{"campo":"ejercicio","valor":"2023"},{"campo":"observaciones","valor":"Sin actividad"}]}],"justificantes":{"111":{"modelo":"IRPF","ejercicio":"2024","periodo":"ANUAL","nota":"Presentacion"}}}`
	if err := os.WriteFile(filepath.Join(root, "asistencia/catalogo-documentos.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	data, loaded, err := loadCatalogData(root)
	if err != nil || !loaded {
		t.Fatalf("loaded=%v err=%v", loaded, err)
	}
	if len(data.Documentos) != 1 || data.Documentos[0].Fichero != "12345678Z_0001.pdf" {
		t.Fatalf("documentos inesperados: %+v", data.Documentos)
	}
	fields := data.Documentos[0].Campos
	if len(fields) != 3 || fields[0].Campo != "modelo" || fields[2].Valor != "Sin actividad" {
		t.Fatalf("campos inesperados o desordenados: %+v", fields)
	}
	if got := data.Justificantes["111"]; got != (receipt{"IRPF", "2024", "ANUAL", "Presentacion"}) {
		t.Fatalf("justificante inesperado: %+v", got)
	}
}

func TestLoadCatalogDataWithoutFile(t *testing.T) {
	data, loaded, err := loadCatalogData(t.TempDir())
	if err != nil || loaded {
		t.Fatalf("loaded=%v err=%v", loaded, err)
	}
	if len(data.Documentos) != 0 || len(data.Justificantes) != 0 {
		t.Fatalf("se esperaban tablas vacías: %+v", data)
	}
}
