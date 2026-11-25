package servidor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func TestPrepararGastoSinFacturaPuntualConJustificanteSinEnviar(t *testing.T) {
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
	ruta := lroeapi.CarpetaJustificantesSinFactura + "/wallapop.pdf"
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(ruta)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ruta), []byte("%PDF-1.4\nresguardo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sha := archivos.Digest(filepath.Join(root, ruta))
	llamadas, regeneraciones := 0, 0
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { regeneraciones++; return nil },
		connectTo: func(_, _, _ string) (lroeapi.Envio, error) { llamadas++; return nil, nil }}
	now := time.Date(2026, 10, 25, 11, 0, 0, 0, time.UTC)
	handler := handlerWith(root, func() time.Time { return now }, defaultImport, config)
	cuerpo := `{"tipo":"sin_factura","ejercicio":"2026","descripcion":"Cintas LTO compradas a un particular",` +
		`"gasto":{"fecha_operacion":"2026-01-28","epigrafe":"276300","concepto":"631","importe":"45.00"},` +
		`"justificantes":[{"ruta":"` + ruta + `","sha256":"` + sha + `"}]}`
	if r := postPanelJSON(handler, "/archivo/lroe/preparar", cuerpo); r.Code != http.StatusConflict || !strings.Contains(r.Body.String(), "certificado") {
		t.Fatalf("sin certificado: %d %s", r.Code, r.Body)
	}
	for name, content := range map[string]string{
		"titular.json":    `{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"}}`,
		"certificado.p12": "certificado de prueba",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if r := postPanelJSON(handler, "/archivo/lroe/preparar", strings.Replace(cuerpo, sha, strings.Repeat("0", 64), 1)); r.Code != http.StatusBadRequest {
		t.Fatalf("huella distinta: %d %s", r.Code, r.Body)
	}
	if r := postPanelJSON(handler, "/archivo/lroe/preparar", strings.Replace(cuerpo, "wallapop.pdf", "no-existe.pdf", 1)); r.Code != http.StatusBadRequest || strings.Contains(r.Body.String(), root) {
		t.Fatalf("justificante sin subir: %d %s", r.Code, r.Body)
	}
	r := postPanelJSON(handler, "/archivo/lroe/preparar", cuerpo)
	if r.Code != http.StatusOK {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	var preparado struct {
		Carpeta   string             `json:"carpeta"`
		Registros []lroeapi.Registro `json:"registros"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &preparado); err != nil {
		t.Fatal(err)
	}
	if len(preparado.Registros) != 1 || preparado.Registros[0].Clave != "2.2|2026-01-28|276300|631|2" || regeneraciones != 1 || llamadas != 0 {
		t.Fatalf("preparado: %+v regeneraciones %d llamadas %d", preparado, regeneraciones, llamadas)
	}
	expediente, err := lroeapi.LeerExpediente(root, preparado.Carpeta)
	if err != nil || len(expediente.Justificantes) != 1 || expediente.Justificantes[0].Ruta != ruta || expediente.Real != nil || expediente.Pruebas != nil {
		t.Fatalf("expediente: %+v %v", expediente, err)
	}
	if r := postPanelJSON(handler, "/archivo/lroe/preparar", cuerpo); r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "ya acredita") {
		t.Fatalf("repetido: %d %s", r.Code, r.Body)
	}
}
