package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExpedientesDerivadosDelCalendarioYDelIVA(t *testing.T) {
	root := repository(t, false)
	files := map[string]string{
		"asistencia/obligaciones.json": `{"version":1,"territorio":"bizkaia","obligaciones":[{"modelo":"303","nombre":"IVA trimestral","periodicidad":"trimestral","primer_periodo":"2026-1T"},{"modelo":"390","nombre":"Resumen anual de IVA","periodicidad":"anual","primer_periodo":"2026"}]}`,
		"datos/indice.json":            `{"version":1,"ejercicios":[{"ejercicio":2026,"archivos":{"documentos":"datos/ejercicios/2026/documentos.json","iva":"datos/ejercicios/2026/iva.json"}}]}`,
		"datos/ejercicios/2026/documentos.json": `{"version":1,"registros":[
			{"id":"src-1t","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"1T","clase_documental":"justificante","estado_segun_catalogo":"JUSTIFICANTE","registro_segun_catalogo":"REG-1T"},
			{"id":"src-2t","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"2T","clase_documental":"declaracion","estado_segun_catalogo":"historico descargado","registro_segun_catalogo":null}]}`,
		"asistencia/tratamientos.json": `{"version":1,"criterio":"c","tratamientos":[{"objeto":"aviso","clave":"2026|2T|303|casilla_difiere|36","estado":"aceptada","nota":"asumida","huella":"h","actualizado_el":"2026-10-21","historial":[]}]}`,
		"datos/ejercicios/2026/iva.json": `{"version":2,"ejercicio":2026,"trimestres":[
			{"trimestre":"1T","estado":"cuadra","declaracion":"src-1t","resultado_303":"100.00","simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"100.00"}],"diferencias":[],"avisos":[]}},
			{"trimestre":"2T","estado":"difiere","declaracion":"src-2t","resultado_303":"50.00","simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"40.00"}],"diferencias":[{"casilla":"36","concepto":"Resultado","simulado":"40.00","declarado":"50.00","diferencia":"-10.00","clase":"difiere"}],"avisos":[{"codigo":"casilla_difiere","gravedad":"media","texto":"x","casilla":"36"},{"codigo":"arrastre","gravedad":"baja","texto":"repite"},{"codigo":"compensacion_arrastrada","gravedad":"media","texto":"informa"}]}},
			{"trimestre":"3T","estado":"sin_303","declaracion":null,"resultado_303":null,"simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"-58.32"}],"diferencias":[],"avisos":[{"codigo":"sin_declaracion","gravedad":"media","texto":"x"}]}}],
			"anual":{"declaracion_390":null,"resultado_390":null,"simulacion_390":{"modelo":"390","casillas":[{"casilla":"110","concepto":"Resultado","importe":"81.68"}],"diferencias":[],"avisos":[]}}}`,
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	handler := handler(root, func() time.Time { return time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC) }, defaultImport)
	response := get(handler, "/archivo/expedientes")
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body.String())
	}
	var data expedientesData
	if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	libro := map[string]string{}
	for _, item := range data.Expedientes {
		key := item.Modelo + "|" + item.Periodo
		got[key] = item.Estado
		if item.ResultadoLibro != nil {
			libro[key] = *item.ResultadoLibro
		}
	}
	want := map[string]string{"303|1T": "presentado", "303|2T": "presentado_difiere", "303|3T": "preparado", "390|ANUAL": "en_curso"}
	for key, estado := range want {
		if got[key] != estado {
			t.Errorf("%s: %q (quería %s)", key, got[key], estado)
		}
	}
	if libro["303|3T"] != "-58.32" || libro["390|ANUAL"] != "81.68" {
		t.Errorf("resultados del libro: %v", libro)
	}
	if len(data.Expedientes) != 4 {
		t.Errorf("%d expedientes", len(data.Expedientes))
	}

	if code := postPanelJSON(handler, "/archivo/expedientes/decidir", `{"modelo":"303","ejercicio":2026,"periodo":"3T","estado":"cerrado"}`).Code; code != http.StatusBadRequest {
		t.Errorf("cerrar sin nota: %d", code)
	}
	if code := postPanelJSON(handler, "/archivo/expedientes/decidir", `{"modelo":"303","ejercicio":2020,"periodo":"3T","estado":"cerrado","nota":"x"}`).Code; code != http.StatusNotFound {
		t.Errorf("fuera del calendario: %d", code)
	}
	decided := postPanelJSON(handler, "/archivo/expedientes/decidir", `{"modelo":"303","ejercicio":2026,"periodo":"3T","estado":"cerrado","nota":"presentado el 25 por la sede"}`)
	if decided.Code != http.StatusOK || !strings.Contains(decided.Body.String(), `"estado": "cerrado"`) || !strings.Contains(decided.Body.String(), `"estado_derivado": "preparado"`) {
		t.Fatalf("decidir: %d %s", decided.Code, decided.Body)
	}
	if _, err := os.Stat(filepath.Join(root, "asistencia", "expedientes.json")); err != nil {
		t.Fatal(err)
	}
	response = get(handler, "/archivo/expedientes")
	json.Unmarshal(response.Body.Bytes(), &data)
	closed := 0
	for _, item := range data.Expedientes {
		if item.Estado == "cerrado" && item.Decision == "cerrado" && item.NotaDecision == "presentado el 25 por la sede" {
			closed++
		}
	}
	if closed != 1 {
		t.Errorf("cerrados: %d", closed)
	}
	plain := httptest.NewRecorder()
	handler.ServeHTTP(plain, httptest.NewRequest(http.MethodPost, "/archivo/expedientes/decidir", strings.NewReader(`{}`)))
	if plain.Code != http.StatusForbidden {
		t.Errorf("sin cabecera del panel: %d", plain.Code)
	}
}

func TestCerrarEnBloqueSacaSusAvisosDeLaColaHastaQueCambieElLibro(t *testing.T) {
	root := repository(t, false)
	iva := func(resultado2T string) string {
		return `{"version":2,"ejercicio":2026,"trimestres":[
			{"trimestre":"1T","estado":"cuadra","declaracion":"src-1t","resultado_303":"100.00","simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"100.00"}],"diferencias":[],"avisos":[]}},
			{"trimestre":"2T","estado":"difiere","declaracion":"src-2t","resultado_303":"50.00","simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"` + resultado2T + `"}],"diferencias":[{"casilla":"36","concepto":"Resultado","simulado":"` + resultado2T + `","declarado":"50.00","diferencia":"-10.00","clase":"difiere"}],"avisos":[{"codigo":"casilla_difiere","gravedad":"alta","texto":"x","casilla":"36","fondo":["50.00","` + resultado2T + `"]}]}},
			{"trimestre":"3T","estado":"sin_303","declaracion":null,"resultado_303":null,"simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"-58.32"}],"diferencias":[],"avisos":[{"codigo":"sin_declaracion","gravedad":"media","texto":"x"}]}}],
			"anual":{"declaracion_390":null,"resultado_390":null,"simulacion_390":{"modelo":"390","casillas":[],"diferencias":[],"avisos":[]}}}`
	}
	files := map[string]string{
		"asistencia/obligaciones.json": `{"version":1,"territorio":"bizkaia","obligaciones":[{"modelo":"303","nombre":"IVA trimestral","periodicidad":"trimestral","primer_periodo":"2026-1T"}]}`,
		"datos/indice.json":            `{"version":1,"ejercicios":[{"ejercicio":2026,"archivos":{"documentos":"datos/ejercicios/2026/documentos.json","iva":"datos/ejercicios/2026/iva.json"}}]}`,
		"datos/ejercicios/2026/documentos.json": `{"version":1,"registros":[
			{"id":"src-1t","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"1T","clase_documental":"justificante","estado_segun_catalogo":"JUSTIFICANTE","registro_segun_catalogo":"REG-1T"},
			{"id":"src-2t","modelo_catalogado":"303","ejercicio_catalogado":2026,"periodo_catalogado":"2T","clase_documental":"declaracion","estado_segun_catalogo":"historico descargado","registro_segun_catalogo":null}]}`,
		"datos/ejercicios/2026/iva.json": iva("40.00"),
	}
	write := func(name, content string) {
		path := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		write(name, content)
	}
	handler := handler(root, func() time.Time { return time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC) }, defaultImport)
	cola := func() string {
		response := get(handler, "/archivo/cola")
		if response.Code != http.StatusOK {
			t.Fatalf("%d %s", response.Code, response.Body.String())
		}
		return response.Body.String()
	}
	if body := cola(); !strings.Contains(body, "2026|2T|303|casilla_difiere|36") || !strings.Contains(body, "303|2026|2T|sin_justificante") {
		t.Fatalf("antes de cerrar, la casilla 36 del 2T y su justificante están en la cola: %s", body)
	}
	decisiones := filepath.Join(root, "asistencia", "expedientes.json")
	for nombre, response := range map[string]*httptest.ResponseRecorder{
		"estado desconocido": postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"3T"}],"estado":"x","nota":"n"}`),
		"cerrar sin nota":    postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"3T"}],"estado":"cerrado"}`),
		"bloque vacío":       postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", `{"expedientes":[],"estado":"cerrado","nota":"n"}`),
		"JSON roto":          postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", `{`),
		"fuera del panel":    post(handler, "/archivo/expedientes/decidir-bloque", `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"2T"}],"estado":"cerrado","nota":"n"}`),
		"por GET":            get(handler, "/archivo/expedientes/decidir-bloque"),
	} {
		if response.Code < 400 {
			t.Errorf("%s: %d", nombre, response.Code)
		}
		if _, err := os.Stat(decisiones); err == nil {
			t.Fatalf("%s: escribió decisiones", nombre)
		}
	}
	if code := post(handler, "/archivo/expedientes/decidir-bloque", `{}`).Code; code != http.StatusForbidden {
		t.Errorf("fuera del panel: %d", code)
	}
	if code := get(handler, "/archivo/expedientes/decidir-bloque").Code; code != http.StatusMethodNotAllowed {
		t.Errorf("por GET: %d", code)
	}
	if code := postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"2T"}],"estado":"cerrado"}`).Code; code != http.StatusBadRequest {
		t.Errorf("cerrar en bloque sin nota: %d", code)
	}
	response := postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"2T"},{"modelo":"303","ejercicio":2020,"periodo":"3T"}],"estado":"cerrado","nota":"no se rectifica ningún ejercicio"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body.String())
	}
	var bloque struct {
		Decididos int `json:"decididos"`
		Omitidos  []struct {
			Clave  string `json:"clave"`
			Motivo string `json:"motivo"`
		} `json:"omitidos"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &bloque); err != nil {
		t.Fatal(err)
	}
	if bloque.Decididos != 1 || len(bloque.Omitidos) != 1 || bloque.Omitidos[0].Clave != "303|2020|3T" || !strings.Contains(bloque.Omitidos[0].Motivo, "calendario") {
		t.Errorf("solo se cierra lo seleccionado que existe en el calendario: %+v", bloque)
	}
	if body := cola(); strings.Contains(body, "2026|2T|303|casilla_difiere|36") || strings.Contains(body, "303|2026|2T|sin_justificante") || !strings.Contains(body, `"cubiertos_por_cierre": 2`) {
		t.Errorf("cerrado, su aviso sale de la cola y deja de pedir justificante: %s", body)
	}
	expedientesBody := get(handler, "/archivo/expedientes").Body.String()
	if !strings.Contains(expedientesBody, `"resultado_libro": "40.00"`) {
		t.Errorf("el cierre guarda el resultado del libro: %s", expedientesBody)
	}
	write("datos/ejercicios/2026/iva.json", iva("45.00"))
	if body := cola(); !strings.Contains(body, "2026|2T|303|casilla_difiere|36") || strings.Contains(body, "303|2026|2T|sin_justificante") {
		t.Errorf("si cambia el libro, el aviso vuelve; la presentación sigue confirmada: %s", body)
	}
	if body := get(handler, "/archivo/expedientes").Body.String(); !strings.Contains(body, `"cierre_desfasado": true`) {
		t.Errorf("%s", body)
	}
	cerrar2T := `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"2T"}],"estado":"cerrado","nota":"confirmado con el libro nuevo","resultado_libro":"1.00"}`
	if body := postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", cerrar2T).Body.String(); !strings.Contains(body, `"decididos": 1`) {
		t.Fatalf("confirmar un cierre desfasado: %s", body)
	}
	guardado, _ := os.ReadFile(decisiones)
	if !strings.Contains(string(guardado), `"resultado_libro": "45.00"`) || strings.Contains(string(guardado), `"1.00"`) {
		t.Errorf("confirmar guarda la cifra nueva del servidor, no la del cuerpo: %s", guardado)
	}
	if strings.Contains(cola(), "2026|2T|303|casilla_difiere|36") {
		t.Error("confirmado, el aviso vuelve a salir de la cola")
	}
	if body := postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", cerrar2T).Body.String(); !strings.Contains(body, `"decididos": 0`) || !strings.Contains(body, "ya está cerrado") {
		t.Errorf("un cierre vigente no se repite: %s", body)
	}
	if again, _ := os.ReadFile(decisiones); string(again) != string(guardado) {
		t.Error("repetir el cierre no toca el historial")
	}
	reabrir := `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"2T"}],"estado":"abierto","nota":"revisar"}`
	if body := postPanelJSON(handler, "/archivo/expedientes/decidir-bloque", reabrir).Body.String(); !strings.Contains(body, `"decididos": 1`) {
		t.Fatalf("reabrir: %s", body)
	}
	if reabierto, _ := os.ReadFile(decisiones); strings.Contains(string(reabierto), `"resultado_libro"`) {
		t.Errorf("reabrir olvida la cifra del cierre: %s", reabierto)
	}
	if !strings.Contains(cola(), "2026|2T|303|casilla_difiere|36") {
		t.Error("reabierto, el aviso vuelve a la cola")
	}
}

func TestCerrarConfirmaUnPreparadoSinJustificanteIndividualmenteYEnBloque(t *testing.T) {
	for _, caso := range []struct{ nombre, ruta, cuerpo string }{
		{"individual", "/archivo/expedientes/decidir", `{"modelo":"303","ejercicio":2026,"periodo":"3T","estado":"cerrado","nota":"Confirmo que lo presenté","resultado_libro":"1.00"}`},
		{"bloque", "/archivo/expedientes/decidir-bloque", `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"3T"}],"estado":"cerrado","nota":"Confirmo que lo presenté","resultado_libro":"1.00"}`},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			root := repository(t, false)
			files := map[string]string{
				"asistencia/obligaciones.json":          `{"version":1,"territorio":"bizkaia","obligaciones":[{"modelo":"303","nombre":"IVA trimestral","periodicidad":"trimestral","primer_periodo":"2026-1T"}]}`,
				"datos/indice.json":                     `{"version":1,"ejercicios":[{"ejercicio":2026,"archivos":{"documentos":"datos/ejercicios/2026/documentos.json","iva":"datos/ejercicios/2026/iva.json"}}]}`,
				"datos/ejercicios/2026/documentos.json": `{"version":1,"registros":[]}`,
				"datos/ejercicios/2026/iva.json": `{"version":2,"ejercicio":2026,"trimestres":[
			{"trimestre":"3T","estado":"sin_303","declaracion":null,"resultado_303":null,"simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"-58.32"}],"diferencias":[],"avisos":[]}}],
			"anual":{"declaracion_390":null,"resultado_390":null,"simulacion_390":{"modelo":"390","casillas":[],"diferencias":[],"avisos":[]}}}`,
			}
			for name, content := range files {
				path := filepath.Join(root, filepath.FromSlash(name))
				os.MkdirAll(filepath.Dir(path), 0o755)
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			handler := handler(root, func() time.Time { return time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC) }, defaultImport)
			response := postPanelJSON(handler, caso.ruta, caso.cuerpo)
			if response.Code != http.StatusOK {
				t.Fatalf("%d %s", response.Code, response.Body)
			}
			var data expedientesData
			response = get(handler, "/archivo/expedientes")
			if response.Code != http.StatusOK {
				t.Fatalf("consultar: %d %s", response.Code, response.Body)
			}
			if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			for _, item := range data.Expedientes {
				if item.Modelo != "303" || item.Periodo != "3T" {
					if item.Decision == "cerrado" {
						t.Errorf("cerró un expediente no seleccionado: %+v", item)
					}
					continue
				}
				if item.Estado != "cerrado" || item.EstadoDerivado != "preparado" || item.NotaDecision != "Confirmo que lo presenté" || item.ResultadoLibro == nil || *item.ResultadoLibro != "-58.32" {
					t.Fatalf("el titular confirma la presentación y se guarda la cifra del servidor: %+v", item)
				}
				path := filepath.Join(root, "datos/ejercicios/2026/iva.json")
				if err := os.WriteFile(path, []byte(strings.ReplaceAll(files["datos/ejercicios/2026/iva.json"], "-58.32", "-60.00")), 0o644); err != nil {
					t.Fatal(err)
				}
				response = get(handler, "/archivo/expedientes")
				if !strings.Contains(response.Body.String(), `"cierre_desfasado": true`) {
					t.Fatalf("el cambio de libro debe desfasar el cierre: %s", response.Body)
				}
				response = postPanelJSON(handler, caso.ruta, strings.ReplaceAll(caso.cuerpo, "Confirmo que lo presenté", "Revisado el nuevo resultado"))
				if response.Code != http.StatusOK {
					t.Fatalf("reconfirmar: %d %s", response.Code, response.Body)
				}
				if caso.nombre == "bloque" && (!strings.Contains(response.Body.String(), `"decididos": 1`) || !strings.Contains(response.Body.String(), `"omitidos": []`)) {
					t.Fatalf("el preparado desfasado no se omite: %s", response.Body)
				}
				response = get(handler, "/archivo/expedientes")
				if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
					t.Fatal(err)
				}
				for _, actualizado := range data.Expedientes {
					if actualizado.Modelo == "303" && actualizado.Periodo == "3T" {
						if actualizado.Estado != "cerrado" || actualizado.CierreDesfasado || actualizado.EstadoDerivado != "preparado" || actualizado.NotaDecision != "Revisado el nuevo resultado" || actualizado.ResultadoLibro == nil || *actualizado.ResultadoLibro != "-60.00" {
							t.Fatalf("debe renovar el cierre del preparado con la nueva cifra: %+v", actualizado)
						}
						return
					}
				}
				t.Fatal("falta el expediente reconfirmado")
			}
			t.Fatal("falta el expediente seleccionado")
		})
	}
}
