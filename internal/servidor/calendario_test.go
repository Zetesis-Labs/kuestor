package servidor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCalendarioCruzaObligacionesConDocumentos(t *testing.T) {
	root := repository(t, false)
	files := map[string]string{
		"asistencia/obligaciones.json":          `{"version":1,"territorio":"bizkaia","obligaciones":[{"modelo":"303","nombre":"IVA trimestral","periodicidad":"trimestral","primer_periodo":"2026-1T"},{"modelo":"IRPF","nombre":"Renta","periodicidad":"anual","primer_periodo":"2025"}]}`,
		"datos/indice.json":                     `{"version":1,"ejercicios":[{"ejercicio":2025,"archivos":{"documentos":"datos/ejercicios/2025/documentos.json"}},{"ejercicio":2026,"archivos":{"documentos":"datos/ejercicios/2026/documentos.json"}}]}`,
		"datos/ejercicios/2025/documentos.json": `{"version":1,"registros":[{"id":"src-renta","modelo_catalogado":"IRPF","ejercicio_catalogado":2025,"periodo_catalogado":"ANUAL","clase_documental":"declaracion","estado_segun_catalogo":"declaracion descargada","registro_segun_catalogo":null}]}`,
		"datos/ejercicios/2026/documentos.json": `{"version":1,"registros":[
			{"id":"src-1t","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"1T","clase_documental":"declaracion","estado_segun_catalogo":"historico descargado","registro_segun_catalogo":null},
			{"id":"src-1t-j","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"1T","clase_documental":"justificante","estado_segun_catalogo":"JUSTIFICANTE","registro_segun_catalogo":"REG-1T"},
			{"id":"src-2t-b","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"2T","clase_documental":"borrador","estado_segun_catalogo":"BORRADOR NO PRESENTADO","registro_segun_catalogo":null},
			{"id":"src-3t","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"3T","clase_documental":"justificante_presentacion","estado_segun_catalogo":null,"registro_segun_catalogo":null}]}`,
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	handler := handler(root, func() time.Time { return time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC) }, defaultImport)
	response := get(handler, "/archivo/calendario")
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body.String())
	}
	var data calendarData
	if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Avisos) != 0 || data.Hoy != "2026-10-22" {
		t.Fatalf("%+v", data)
	}
	states := map[string]string{}
	registros := map[string]string{}
	for _, item := range data.Vencimientos {
		key := item.Modelo + "|" + item.Periodo + "|" + itoa(item.Ejercicio)
		states[key], registros[key] = item.Estado, item.Registro
	}
	want := map[string]string{"303|1T|2026": "presentada", "303|2T|2026": "vencida", "303|3T|2026": "presentada",
		"IRPF|ANUAL|2025": "presentada", "IRPF|ANUAL|2026": "en_curso"}
	for key, estado := range want {
		if states[key] != estado {
			t.Errorf("%s: %q (quería %s)", key, states[key], estado)
		}
	}
	if registros["303|1T|2026"] != "REG-1T" {
		t.Errorf("el justificante con registro debe mandar: %q", registros["303|1T|2026"])
	}
	if len(data.Vencimientos) != 5 {
		t.Errorf("%d vencimientos", len(data.Vencimientos))
	}
}

func TestCalendarioSinObligacionesAvisa(t *testing.T) {
	root := repository(t, false)
	handler := handler(root, time.Now, defaultImport)
	response := get(handler, "/archivo/calendario")
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body.String())
	}
	var data calendarData
	json.Unmarshal(response.Body.Bytes(), &data)
	if len(data.Avisos) != 1 || len(data.Vencimientos) != 0 {
		t.Fatalf("%+v", data)
	}
}

func itoa(n int) string {
	return time.Date(n, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006")
}
