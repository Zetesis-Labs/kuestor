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

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func postPanelJSON(handler http.Handler, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	request.Header.Set("X-Archivo-Panel", "1")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestPrepararYEnviarDesdeElPanel(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	files := map[string]string{
		"asistencia/recurrentes.json": `{"version":1,"reglas":[{"id":"reta-2026","descripcion":"Cuota RETA","subcapitulo":"2.2","epigrafe":"276300","concepto":"64201","importe":"431.37","periodicidad":"mensual","dia":"ultimo","primer_mes":"2026-08","ultimo_mes":"2026-09"}]}`,
		"datos/indice.json":           `{"version":1,"ejercicios":[]}`,
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(content), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "titular.json"), []byte(`{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"},"sujeto":"x","emisor":"x","caduca":"2027-01-01","sha256":"x","guardado":"x"}`), 0o600)
	os.WriteFile(filepath.Join(dir, "certificado.p12"), []byte("p12"), 0o600)
	answer := []byte(`<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosSinFacturaAltaModifRespuesta xmlns:r="x"><DatosPresentacion><FechaPresentacion>22-10-2026 03:00:00</FechaPresentacion><NIFPresentador>12345678Z</NIFPresentador></DatosPresentacion><Registros><Registro><IDGasto><FechaOperacion>31-08-2026</FechaOperacion><Epigrafe>276300</Epigrafe><Concepto>64201</Concepto><Linea>1</Linea></IDGasto><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro><Registro><IDGasto><FechaOperacion>30-09-2026</FechaOperacion><Epigrafe>276300</Epigrafe><Concepto>64201</Concepto><Linea>1</Linea></IDGasto><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></r:LROEPF140GastosSinFacturaAltaModifRespuesta>`)
	var urls []string
	regenerated, imported := 0, 0
	config := lroeConfig{
		dir: func() (string, error) { return dir, nil },
		connectTo: func(_ string, password, url string) (lroeapi.Envio, error) {
			if password != "secreta" {
				return nil, &os.PathError{Op: "abrir", Path: "certificado", Err: os.ErrPermission}
			}
			return func(cabecera string, peticion []byte) (lroeapi.Respuesta, error) {
				urls = append(urls, url)
				if url == lroeapi.Consulta {
					root := strings.Replace(strings.SplitN(strings.SplitN(string(peticion), ":", 3)[1], " ", 2)[0], "Peticion", "Respuesta", 1)
					return lroeapi.Respuesta{Tipo: "Correcto", XML: []byte(strings.ReplaceAll(emptyAnswer, "LROEPF140GastosConFacturaConsultaRespuesta", root))}, nil
				}
				return lroeapi.Respuesta{Tipo: "Correcto", Identificativo: "1400000001", XML: answer}, nil
			}, nil
		},
		regenerar: func(string) error { regenerated++; return nil },
		run:       func(string) (string, error) { imported++; return "Importación registrada.", nil },
	}
	now := time.Date(2026, 10, 22, 3, 0, 0, 0, time.UTC)
	handler := handlerWith(root, func() time.Time { return now }, defaultImport, config)

	if code := postPanelJSON(handler, "/archivo/lroe/preparar", `{"nombre":"Mal Nombre"}`).Code; code != http.StatusBadRequest {
		t.Errorf("nombre inválido: %d", code)
	}
	response := postPanelJSON(handler, "/archivo/lroe/preparar", `{"nombre":"reta-2026","operacion":"A00"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("preparar: %d %s", response.Code, response.Body)
	}
	var prepared prepareResult
	json.Unmarshal(response.Body.Bytes(), &prepared)
	if len(prepared.Registros) != 2 || prepared.Ejercicio != "2026" || prepared.Operacion != "A00" || !strings.HasPrefix(prepared.Carpeta, "originales/lroe/envios/2026-10-22T030000-reta-2026") {
		t.Fatalf("%+v", prepared)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(prepared.Carpeta), "peticion.xml")); err != nil {
		t.Fatal(err)
	}
	if regenerated != 1 {
		t.Errorf("regeneraciones tras preparar: %d", regenerated)
	}
	if code := postPanelJSON(handler, "/archivo/lroe/preparar", `{"nombre":"reta-2026","operacion":"A00"}`).Code; code != http.StatusConflict {
		t.Errorf("repetir el nombre en el mismo instante: %d", code)
	}

	send := func(pruebas bool, password string) *httptest.ResponseRecorder {
		body := `{"carpeta":"` + prepared.Carpeta + `","pruebas":` + map[bool]string{true: "true", false: "false"}[pruebas] + `,"contrasena":"` + password + `"}`
		return postPanelJSON(handler, "/archivo/lroe/enviar", body)
	}
	if code := send(true, "mala").Code; code != http.StatusUnauthorized {
		t.Errorf("contraseña mala: %d", code)
	}
	response = send(true, "secreta")
	var sent sendResult
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &sent) != nil || sent.Estado != "preparado" || !strings.HasPrefix(sent.Resumen, "Correcto") {
		t.Fatalf("pruebas: %d %s", response.Code, response.Body)
	}
	if urls[len(urls)-1] != lroeapi.PresentacionPruebas || imported != 0 {
		t.Errorf("pruebas: %v %d", urls, imported)
	}
	response = send(false, "secreta")
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &sent) != nil || sent.Estado != "enviado" || sent.Sincronizacion == "" || sent.Importacion == "" {
		t.Fatalf("real: %d %s", response.Code, response.Body)
	}
	if imported != 1 || !strings.Contains(strings.Join(urls, " "), lroeapi.Presentacion+" ") {
		t.Errorf("real: %v %d", urls, imported)
	}
	if strings.Contains(response.Body.String(), "secreta") {
		t.Error("la respuesta no devuelve la contraseña")
	}
	if code := send(false, "secreta").Code; code != http.StatusConflict {
		t.Errorf("reenviar al real: %d", code)
	}
	expediente, err := lroeapi.LeerExpediente(root, prepared.Carpeta)
	if err != nil || expediente.Real == nil || expediente.Real.Identificativo != "1400000001" || expediente.Pruebas == nil {
		t.Fatalf("%+v %v", expediente, err)
	}
	response = postPanelJSON(handler, "/archivo/lroe/retirar", `{"carpeta":"`+prepared.Carpeta+`","motivo":"me arrepiento"}`)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "un envío real no se retira") {
		t.Errorf("retirar un expediente enviado al real: %d %s", response.Code, response.Body)
	}
	if expediente, err := lroeapi.LeerExpediente(root, prepared.Carpeta); err != nil || expediente.Retirado != "" || expediente.Estado != "enviado" {
		t.Errorf("el expediente enviado cambió al intentar retirarlo: %+v %v", expediente, err)
	}
	for _, carpeta := range []string{"originales/lroe/envios/../../asistencia", "originales/lroe/envios/a/b", "asistencia"} {
		if code := postPanelJSON(handler, "/archivo/lroe/retirar", `{"carpeta":"`+carpeta+`","motivo":"x"}`).Code; code != http.StatusNotFound {
			t.Errorf("retirar %s: %d", carpeta, code)
		}
	}
	request := httptest.NewRequest(http.MethodPost, "/archivo/lroe/enviar", strings.NewReader(`{}`))
	plain := httptest.NewRecorder()
	handler.ServeHTTP(plain, request)
	if plain.Code != http.StatusForbidden {
		t.Errorf("sin cabecera del panel: %d", plain.Code)
	}
}

func TestRetirarUnExpedienteDesdeElPanel(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	files := map[string]string{
		"asistencia/recurrentes.json": `{"version":1,"reglas":[{"id":"reta-2026","descripcion":"Cuota RETA","subcapitulo":"2.2","epigrafe":"276300","concepto":"64201","importe":"431.37","periodicidad":"mensual","dia":"ultimo","primer_mes":"2026-08","ultimo_mes":"2026-09"}]}`,
		"datos/indice.json":           `{"version":1,"ejercicios":[]}`,
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(content), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "titular.json"), []byte(`{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"},"sujeto":"x","emisor":"x","caduca":"2027-01-01","sha256":"x","guardado":"x"}`), 0o600)
	os.WriteFile(filepath.Join(dir, "certificado.p12"), []byte("p12"), 0o600)
	regenerated := 0
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { regenerated++; return nil },
		connectTo: func(string, string, string) (lroeapi.Envio, error) {
			t.Error("un expediente retirado no abre el certificado")
			return nil, os.ErrPermission
		}}
	now := time.Date(2026, 10, 22, 3, 0, 0, 0, time.UTC)
	handler := handlerWith(root, func() time.Time { return now }, defaultImport, config)

	response := postPanelJSON(handler, "/archivo/lroe/preparar", `{"nombre":"reta-2026","operacion":"A00"}`)
	var prepared prepareResult
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &prepared) != nil {
		t.Fatalf("preparar: %d %s", response.Code, response.Body)
	}
	body := `{"carpeta":"` + prepared.Carpeta + `","motivo":"importe equivocado"}`
	request := httptest.NewRequest(http.MethodPost, "/archivo/lroe/retirar", strings.NewReader(body))
	fuera := httptest.NewRecorder()
	handler.ServeHTTP(fuera, request)
	if fuera.Code != http.StatusForbidden {
		t.Errorf("retirar sin la cabecera del panel: %d", fuera.Code)
	}
	if code := postPanelJSON(handler, "/archivo/lroe/retirar", `{"carpeta":"`+prepared.Carpeta+`"}`).Code; code != http.StatusConflict {
		t.Errorf("retirar sin motivo: %d", code)
	}
	if code := postPanelJSON(handler, "/archivo/lroe/retirar", `{"carpeta":"originales/lroe/envios/no-existe","motivo":"x"}`).Code; code != http.StatusNotFound {
		t.Errorf("retirar un expediente que no existe: %d", code)
	}
	response = postPanelJSON(handler, "/archivo/lroe/retirar", body)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"estado": "retirado"`) || !strings.Contains(response.Body.String(), "importe equivocado") {
		t.Fatalf("retirar: %d %s", response.Code, response.Body)
	}
	if regenerated != 2 {
		t.Errorf("regeneraciones tras preparar y retirar: %d", regenerated)
	}
	if code := postPanelJSON(handler, "/archivo/lroe/retirar", body).Code; code != http.StatusConflict {
		t.Errorf("retirar dos veces: %d", code)
	}
	response = postPanelJSON(handler, "/archivo/lroe/enviar", `{"carpeta":"`+prepared.Carpeta+`","pruebas":true,"contrasena":"secreta"}`)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "retirado") {
		t.Errorf("ensayar un expediente retirado: %d %s", response.Code, response.Body)
	}
}
