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

func TestPrepararAnulacionDesdePanelConservaMotivoYNoEnvia(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	base, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-22T142654")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), base, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"titular.json":    `{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"}}`,
		"certificado.p12": "certificado de prueba",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	llamadas := 0
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { return nil },
		connectTo: func(_, _, _ string) (lroeapi.Envio, error) { llamadas++; return nil, nil }}
	now := time.Date(2026, 10, 25, 11, 0, 0, 0, time.UTC)
	handler := handlerWith(root, func() time.Time { return now }, defaultImport, config)
	r := get(handler, "/archivo/lroe/ajustes/2024")
	var revision struct {
		Facturas []struct {
			Clave  string `json:"clave"`
			Huella string `json:"huella"`
		} `json:"facturas"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &revision); err != nil {
		t.Fatal(err)
	}
	clave, huella := "2.1|B00000002|2024|4729|2024-10-20", ""
	for _, f := range revision.Facturas {
		if f.Clave == clave {
			huella = f.Huella
		}
	}
	if huella == "" {
		t.Fatal("la revisión no identifica el origen que se va a anular")
	}
	pedido := map[string]string{"tipo": "anulacion_2_1", "nombre": "anular-factura", "ejercicio": "2024", "clave": clave, "nota": "Anotación duplicada comprobada con el documento", "huella": huella}
	post := func() *httptest.ResponseRecorder {
		t.Helper()
		data, err := json.Marshal(pedido)
		if err != nil {
			t.Fatal(err)
		}
		return postPanelJSON(handler, "/archivo/lroe/preparar", string(data))
	}
	pedido["huella"] = "desfasada"
	if r := post(); r.Code != http.StatusConflict {
		t.Fatalf("origen desfasado: %d %s", r.Code, r.Body)
	}
	pedido["huella"] = huella
	nota := pedido["nota"]
	pedido["nota"] = " "
	if r := post(); r.Code != http.StatusBadRequest {
		t.Fatalf("sin motivo: %d %s", r.Code, r.Body)
	}
	pedido["nota"] = nota
	r = post()
	var preparado struct {
		Semilla   prepareResult `json:"semilla"`
		Anulacion prepareResult `json:"anulacion"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &preparado); r.Code != http.StatusOK || err != nil {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	if preparado.Semilla.Operacion != "A00" || preparado.Anulacion.Operacion != "AN0" || len(preparado.Anulacion.Registros) != 1 || preparado.Anulacion.Registros[0].Clave != clave {
		t.Fatalf("expedientes inesperados: %+v", preparado)
	}
	if r := post(); r.Code != http.StatusOK || !strings.Contains(r.Body.String(), preparado.Anulacion.Carpeta) {
		t.Fatalf("repetir preparación: %d %s", r.Code, r.Body)
	}
	ficha := get(handler, "/archivo/lroe/envio/"+filepath.Base(preparado.Anulacion.Carpeta))
	if ficha.Code != http.StatusOK || !strings.Contains(ficha.Body.String(), nota) {
		t.Fatalf("motivo no conservado: %d %s", ficha.Code, ficha.Body)
	}
	send := `{"carpeta":"` + preparado.Semilla.Carpeta + `","pruebas":false,"contrasena":"prueba"}`
	if r := postPanelJSON(handler, "/archivo/lroe/enviar", send); r.Code != http.StatusConflict {
		t.Fatalf("semilla real: %d %s", r.Code, r.Body)
	}
	if llamadas != 0 {
		t.Fatal("preparar ha conectado con Hacienda")
	}
	sinPanel := httptest.NewRecorder()
	handler.ServeHTTP(sinPanel, httptest.NewRequest(http.MethodPost, "/archivo/lroe/preparar", strings.NewReader(`{}`)))
	if sinPanel.Code != http.StatusForbidden {
		t.Fatal("preparación sin cabecera de panel permitida")
	}
}
