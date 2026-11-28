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

func TestPrepararModificacion22RevisaImporteSinCambiarIdentidadNiEnviar(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	base, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-22T142654")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2026-2.2-p1.xml"), base, 0o600); err != nil {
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
	r := get(handler, "/archivo/lroe/gastos-sin-factura/2026")
	var revision struct {
		Gastos []struct {
			Clave  string `json:"clave"`
			Huella string `json:"huella"`
		} `json:"gastos"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &revision); err != nil {
		t.Fatal(err)
	}
	clave, huella := "2.2|2026-01-28|276300|631|1", ""
	for _, f := range revision.Gastos {
		if f.Clave == clave {
			huella = f.Huella
		}
	}
	if huella == "" {
		t.Fatal("la revisión no identifica el origen que se va a modificar")
	}
	pedido := map[string]string{"tipo": "modificacion_2_2", "nombre": "modificar-gasto", "ejercicio": "2026", "clave": clave, "nota": "Importe corregido según justificante", "huella": huella, "importe": "400.00"}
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
	for _, importe := range []string{"371.51", "0.00", "importe", "400.001"} {
		pedido["importe"] = importe
		if r := post(); r.Code != http.StatusBadRequest {
			t.Fatalf("importe inválido/sin cambio %s: %d %s", importe, r.Code, r.Body)
		}
	}
	pedido["importe"] = "400.00"
	r = post()
	var preparado struct {
		Semilla      prepareResult `json:"semilla"`
		Modificacion prepareResult `json:"modificacion"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &preparado); r.Code != http.StatusOK || err != nil {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	if preparado.Semilla.Operacion != "A00" || preparado.Modificacion.Operacion != "M00" || len(preparado.Modificacion.Registros) != 1 || preparado.Modificacion.Registros[0].Clave != clave {
		t.Fatalf("expedientes inesperados: %+v", preparado)
	}
	if r := post(); r.Code != http.StatusOK || !strings.Contains(r.Body.String(), preparado.Modificacion.Carpeta) {
		t.Fatalf("repetir preparación: %d %s", r.Code, r.Body)
	}
	ficha := get(handler, "/archivo/lroe/envio/"+filepath.Base(preparado.Modificacion.Carpeta))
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
