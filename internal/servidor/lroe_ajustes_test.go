package servidor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
)

func TestElPanelRevisaGuardaYPreparaLosAjustesDel21(t *testing.T) {
	root, dir := repository(t, false), t.TempDir()
	base, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-22T142654")
	os.MkdirAll(folder, 0o755)
	os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), base, 0o644)
	now := time.Date(2026, 10, 23, 9, 0, 0, 0, time.UTC)
	config := lroeConfig{dir: func() (string, error) { return dir, nil }, regenerar: func(string) error { return nil }}
	handler := handlerWith(root, func() time.Time { return now }, defaultImport, config)

	response := get(handler, "/archivo/lroe/ajustes/2024")
	var revision lroeapi.RevisionAjustes
	if err := json.Unmarshal(response.Body.Bytes(), &revision); response.Code != http.StatusOK || err != nil || len(revision.Facturas) != 5 ||
		revision.Opciones["Concepto"]["602"] == "" {
		t.Fatalf("revisión: %d %s", response.Code, response.Body)
	}
	if response := get(handler, "/archivo/lroe/ajustes/24"); response.Code != http.StatusBadRequest {
		t.Errorf("ejercicio inválido: %d", response.Code)
	}

	tienda := `{"clave":"2.1|B00000002|2024|4729|2024-10-20","nota":"material","lineas":[{"linea":1,"campos":{"BienAfectoIRPFYOIVA":"N","Concepto":"629","ImporteGastoIRPF":"101.30"}}]}`
	response = postPanelJSON(handler, "/archivo/lroe/ajustes/2024", tienda)
	var guardada lroeapi.FacturaAjustable
	if err := json.Unmarshal(response.Body.Bytes(), &guardada); response.Code != http.StatusOK || err != nil || guardada.Estado != lroeapi.Pendiente {
		t.Fatalf("guardar: %d %s", response.Code, response.Body)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "asistencia/lroe-gastos-2024.json")); !strings.Contains(string(data), `"Concepto": "629"`) {
		t.Errorf("fichero %s", data)
	}
	malo := strings.Replace(tienda, `"629"`, `"999"`, 1)
	if response := postPanelJSON(handler, "/archivo/lroe/ajustes/2024", malo); response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "999") {
		t.Errorf("ajuste que no vale: %d %s", response.Code, response.Body)
	}

	preparar := `{"tipo":"ajustes","ejercicio":"2024","nombre":"ajustes-2024"}`
	if response := postPanelJSON(handler, "/archivo/lroe/preparar", preparar); response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "certificado") {
		t.Errorf("sin certificado: %d %s", response.Code, response.Body)
	}
	os.WriteFile(filepath.Join(dir, "titular.json"), []byte(`{"obligado":{"nif":"12345678Z","nombre":"ANA","apellido1":"PRUEBA","apellido2":"GOMEZ"},"sujeto":"x","emisor":"x","caduca":"2027-01-01","sha256":"x","guardado":"x"}`), 0o600)
	os.WriteFile(filepath.Join(dir, "certificado.p12"), []byte("p12"), 0o600)
	response = postPanelJSON(handler, "/archivo/lroe/preparar", preparar)
	var preparados preparedAdjustments
	if err := json.Unmarshal(response.Body.Bytes(), &preparados); response.Code != http.StatusOK || err != nil {
		t.Skipf("preparar (necesita xmllint): %d %s", response.Code, response.Body)
	}
	if preparados.Semilla.Operacion != "A00" || preparados.Modificacion.Operacion != "M00" || len(preparados.Modificacion.Registros) != 1 ||
		len(preparados.Modificacion.Registros[0].Cambios) != 3 {
		t.Errorf("%+v", preparados)
	}
}

func TestElPanelGuardaFechasSinPerderLasLineasYRechazaUnaFechaInvalida(t *testing.T) {
	root := repository(t, false)
	base, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-22T142654")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), base, 0o644); err != nil {
		t.Fatal(err)
	}
	handler := handlerWith(root, time.Now, defaultImport, lroeConfig{})
	ruta := "/archivo/lroe/ajustes/2024"
	lineas := `{"clave":"2.1|B00000001|2024|F-1|2024-05-27","lineas":[{"linea":1,"campos":{"Concepto":"629"}}],"nota":"material de oficina"}`
	if response := postPanelJSON(handler, ruta, lineas); response.Code != http.StatusOK {
		t.Fatalf("líneas: %d %s", response.Code, response.Body)
	}
	fechas := `{"clave":"2.1|B00000001|2024|F-1|2024-05-27","fecha_recepcion":"2024-07-01","fecha_operacion":"2024-05-27","nota":"Recepción de la factura acreditada el 1 de julio"}`
	response := postPanelJSON(handler, ruta, fechas)
	var guardada struct {
		Estado string `json:"estado"`
		Ajuste struct {
			Recepcion string `json:"fecha_recepcion"`
			Operacion string `json:"fecha_operacion"`
			Lineas    []struct {
				Campos map[string]string `json:"campos"`
			} `json:"lineas"`
		} `json:"ajuste"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &guardada); err != nil || response.Code != http.StatusOK || guardada.Estado != lroeapi.Pendiente || guardada.Ajuste.Recepcion != "2024-07-01" || guardada.Ajuste.Operacion != "2024-05-27" {
		t.Fatalf("fechas no guardadas: %d %s", response.Code, response.Body)
	}
	if len(guardada.Ajuste.Lineas) != 1 || guardada.Ajuste.Lineas[0].Campos["Concepto"] != "629" {
		t.Fatalf("se perdieron las líneas: %+v", guardada)
	}
	antes := get(handler, ruta).Body.String()
	for _, malo := range []string{
		`{"clave":"2.1|B00000001|2024|F-1|2024-05-27","fecha_recepcion":"","nota":"fecha borrada"}`,
		strings.Replace(fechas, "2024-07-01", "2024-02-31", 1),
		strings.Replace(fechas, "2024-07-01", "2025-07-01", 1),
		strings.Replace(fechas, "Recepción de la factura acreditada el 1 de julio", "", 1),
	} {
		if response := postPanelJSON(handler, ruta, malo); response.Code != http.StatusBadRequest {
			t.Errorf("petición inválida: %d %s", response.Code, response.Body)
		}
		if despues := get(handler, ruta).Body.String(); despues != antes {
			t.Fatal("el rechazo cambió el ajuste guardado")
		}
	}
}
