package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/revision"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/tratamientos"
)

type transportePrueba func(*http.Request) (*http.Response, error)

func (f transportePrueba) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestImportarInstanciaSinClaveHoldedIgnoraClaveGlobal(t *testing.T) {
	for _, origen := range []string{"entorno", "fichero"} {
		t.Run(origen, func(t *testing.T) {
			t.Setenv("HOLDED_API_KEY", "")
			home := t.TempDir()
			t.Setenv("HOME", home)
			if origen == "entorno" {
				t.Setenv("HOLDED_API_KEY", "clave-global-de-prueba")
			} else {
				rutaClave := filepath.Join(home, ".config", "archivo-fiscal", "holded-api-key")
				if err := os.MkdirAll(filepath.Dir(rutaClave), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rutaClave, []byte("clave-global-de-fichero"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			original := http.DefaultTransport
			peticiones := 0
			http.DefaultTransport = transportePrueba(func(*http.Request) (*http.Response, error) {
				peticiones++
				return nil, errors.New("la prueba impide cualquier acceso HTTP")
			})
			defer func() { http.DefaultTransport = original }()
			_ = post(Nuevo(Opciones{Raiz: t.TempDir()}), "/archivo/importar", "")
			if peticiones != 0 {
				t.Fatalf("la instancia usó la clave global de Holded: %d peticiones", peticiones)
			}
		})
	}
}

func repository(t *testing.T, built bool) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"datos/fuentes.json":       `{"fuentes": {"a": {"ruta": "facturas-compra/x y.pdf"}}}`,
		"asistencia/fuentes.json":  `{"fuentes": {}}`,
		"datos/indice.json":        `{"version": 1}`,
		"facturas-compra/x y.pdf":  "%PDF-1.4",
		"facturas-compra/otra.pdf": "%PDF-1.4",
		"panel/package.json":       `{"name": "panel"}`,
	}
	if built {
		files["panel/dist/index.html"] = "<!doctype html><title>Panel</title>"
		files["panel/dist/assets/app.js"] = "console.log(1)"
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func get(handler http.Handler, target string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
	return response
}

func TestSirveDatosYFuentesRegistradasSinCache(t *testing.T) {
	handler := Handler(repository(t, true))
	for target, want := range map[string]string{
		"/archivo/datos/indice.json":         "application/json; charset=utf-8",
		"/archivo/facturas-compra/x%20y.pdf": "application/pdf",
	} {
		response := get(handler, target)
		if response.Code != http.StatusOK || response.Header().Get("Content-Type") != want ||
			response.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", target, response.Code, response.Header())
		}
	}
}

func TestNoDistingueLoNoRegistradoDeLoInexistente(t *testing.T) {
	handler := Handler(repository(t, true))
	for _, target := range []string{
		"/archivo/datos/no-existe.json",
		"/archivo/facturas-compra/otra.pdf",
		"/archivo/panel/package.json",
		"/archivo/datos/%2F..%2Fpanel%2Fpackage.json",
		"/archivo/datos/../asistencia/fuentes.json",
	} {
		response := get(handler, target)
		if response.Code != http.StatusNotFound || response.Body.String() != "Ruta no registrada en las fuentes del archivo" {
			t.Errorf("%s: %d %q", target, response.Code, response.Body.String())
		}
	}
}

func TestSirveElPanelCompilado(t *testing.T) {
	handler := Handler(repository(t, true))
	if response := get(handler, "/"); response.Code != http.StatusOK || response.Body.String() != "<!doctype html><title>Panel</title>" {
		t.Errorf("/: %d %q", response.Code, response.Body.String())
	}
	if response := get(handler, "/assets/app.js"); response.Code != http.StatusOK {
		t.Errorf("/assets/app.js: %d", response.Code)
	}
	for _, target := range []string{"/assets/", "/assets/no-existe.js", "/../package.json"} {
		if response := get(handler, target); response.Code != http.StatusNotFound {
			t.Errorf("%s: %d", target, response.Code)
		}
	}
}

func TestAvisaSiElPanelNoEstaCompilado(t *testing.T) {
	handler := Handler(repository(t, false))
	response := get(handler, "/")
	if response.Code != http.StatusNotFound || response.Body.String() != "Panel sin compilar: cd panel && pnpm build" {
		t.Errorf("%d %q", response.Code, response.Body.String())
	}
	if response := get(handler, "/archivo/datos/indice.json"); response.Code != http.StatusOK {
		t.Errorf("datos sin panel: %d", response.Code)
	}
}

func queueRepository(t *testing.T) string {
	t.Helper()
	root := repository(t, false)
	files := map[string]string{
		"datos/indice.json": `{"version": 1, "fuentes": "datos/fuentes.json",
			"ejercicios": [{"ejercicio": 2025, "archivos": {"iva": "datos/ejercicios/2025/iva.json", "lroe": "datos/ejercicios/2025/lroe.json"}}],
			"facturas_pdf": {"sin_anotacion_lroe": ["a"]}}`,
		"datos/ejercicios/2025/lroe.json": `{"registros": [{"id": "src-1", "tipo": "gasto", "ejercicio_derivado_fecha": 2025,
			"fecha": "2025-03-14", "serie": "2025", "numero": "R1", "estado_lroe": "Correcto",
			"campos_origen": {"ID Emisor": "DE1", "Apellidos y Nombre o Razón Social Emisor": "RAM", "Serie factura": "2025",
			"Número factura": "R1", "Cuota IVA deducible 1": "1,00 €"}}]}`,
		"datos/ejercicios/2025/iva.json": `{"ejercicio": 2025, "trimestres": [{"trimestre": "2T", "simulacion_303": {"modelo": "303",
			"casillas": [], "gastos_por_tipo": [], "diferencias": [], "avisos": [
			{"codigo": "casilla_difiere", "gravedad": "alta", "texto": "Casilla 24", "casilla": "24"},
			{"codigo": "casilla_arrastre", "gravedad": "media", "texto": "Casilla 36", "casilla": "36"}]}}],
			"anual": {"simulacion_390": {"modelo": "390", "casillas": [], "gastos_por_tipo": [], "diferencias": [], "avisos": []}}}`,
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func post(handler http.Handler, target, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
	return response
}

const anotacionSinPDF = "gasto|DE1||2025|R1||2025-03-14"

func TestLaColaJuntaAvisosRaizAnotacionesSinPDFYFacturasSinAnotacion(t *testing.T) {
	handler := Handler(queueRepository(t))
	response := get(handler, "/archivo/cola")
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	var queue revision.Revision
	if err := json.Unmarshal(response.Body.Bytes(), &queue); err != nil {
		t.Fatal(err)
	}
	if len(queue.Elementos) != 3 || queue.Elementos[0].Clave != "2025|2T|303|casilla_difiere|24" || queue.Elementos[1].Objeto != "justificante" ||
		queue.Elementos[1].Clave != anotacionSinPDF || queue.Elementos[2].Objeto != "factura" || queue.Elementos[2].Clave != "facturas-compra/x y.pdf" ||
		queue.Resumen.SinTratar != 3 {
		t.Errorf("%s", response.Body)
	}
	if post(handler, "/archivo/cola", "{}").Code != http.StatusMethodNotAllowed {
		t.Error("la cola no admite POST")
	}
}

func TestTratarEscribeElArchivoYConservaElHistorial(t *testing.T) {
	root := queueRepository(t)
	day := 0
	handler := handler(root, func() time.Time { day++; return time.Date(2026, 10, 19+day, 12, 0, 0, 0, time.UTC) }, defaultImport)
	body := `{"objeto": "justificante", "clave": "` + anotacionSinPDF + `", "estado": "corregir", "nota": "pedir factura"}`
	response := post(handler, "/archivo/tratar", body)
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	var element revision.Elemento
	if err := json.Unmarshal(response.Body.Bytes(), &element); err != nil {
		t.Fatal(err)
	}
	if element.Tratamiento == nil || element.Tratamiento.Estado != "corregir" || element.Tratamiento.ActualizadoEl != "2026-10-20" || element.Desfasado {
		t.Errorf("%s", response.Body)
	}
	response = post(handler, "/archivo/tratar", strings.Replace(body, "corregir", "aceptada", 1))
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	data, err := os.ReadFile(filepath.Join(root, "asistencia", "tratamientos.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file tratamientos.Archivo
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Version != tratamientos.Version || len(file.Tratamientos) != 1 || len(file.Tratamientos[0].Historial) != 2 || file.Tratamientos[0].Estado != "aceptada" {
		t.Errorf("%s", data)
	}
	if _, err := os.Stat(filepath.Join(root, "asistencia", "tratamientos.json.tmp")); err == nil {
		t.Error("queda el temporal")
	}
	for body, want := range map[string]int{
		`{"objeto": "justificante", "clave": "no-existe", "estado": "corregir"}`:                http.StatusNotFound,
		`{"objeto": "justificante", "clave": "` + anotacionSinPDF + `", "estado": "hecho"}`:     http.StatusBadRequest,
		`{"objeto": "aviso", "clave": "2025|2T|303|casilla_arrastre|36", "estado": "aceptada"}`: http.StatusNotFound,
		`no es json`: http.StatusBadRequest,
	} {
		if got := post(handler, "/archivo/tratar", body).Code; got != want {
			t.Errorf("%s: %d, se esperaba %d", body, got, want)
		}
	}
	if get(handler, "/archivo/tratar").Code != http.StatusMethodNotAllowed {
		t.Error("tratar no admite GET")
	}
}

func TestImportarDevuelveElResumenYSoloUnaALaVez(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	calls := 0
	run := func(root string) (string, error) {
		calls++
		if calls == 1 {
			close(started)
			<-release
		}
		return "Holded sin cambios.\nSin exportaciones nuevas: la última importación sigue siendo la del 2026-10-21.\n", nil
	}
	served := handler(queueRepository(t), time.Now, run)
	if get(served, "/archivo/importar").Code != http.StatusMethodNotAllowed {
		t.Error("importar requiere POST")
	}
	first := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		served.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/archivo/importar", nil))
		close(done)
	}()
	<-started
	if got := post(served, "/archivo/importar", "").Code; got != http.StatusConflict {
		t.Errorf("segunda importación simultánea: %d", got)
	}
	close(release)
	<-done
	var result importResult
	if first.Code != http.StatusOK || json.Unmarshal(first.Body.Bytes(), &result) != nil || len(result.Resumen) != 2 ||
		!strings.HasPrefix(result.Resumen[0], "Holded sin cambios") {
		t.Errorf("%d %s", first.Code, first.Body)
	}
	run = func(string) (string, error) { return "", errors.New("sin clave") }
	if got := post(served, "/archivo/importar", "").Code; got != http.StatusOK {
		t.Errorf("tras liberar el cerrojo debe aceptar otra: %d", got)
	}
	if got := post(handler(queueRepository(t), time.Now, run), "/archivo/importar", "").Code; got != http.StatusInternalServerError {
		t.Errorf("error de importación: %d", got)
	}
}

func TestSeMarcaUnaAnotacionDelLroeAunqueNoEsteEnLaCola(t *testing.T) {
	root := queueRepository(t)
	handler := Handler(root)
	key := "gasto|DE1||2025|R1||2025-03-14"
	body := `{"objeto": "anotacion", "clave": "` + key + `", "estado": "aceptada", "nota": "IVA asumido"}`
	if response := post(handler, "/archivo/tratar", body); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "IVA asumido") {
		t.Fatalf("marcar: %d %s", response.Code, response.Body)
	}
	if response := post(handler, "/archivo/tratar", strings.Replace(body, "R1|", "R2|", 1)); response.Code != http.StatusNotFound {
		t.Errorf("una anotación que no existe: %d", response.Code)
	}
	var queue revision.Revision
	if err := json.Unmarshal(get(handler, "/archivo/cola").Body.Bytes(), &queue); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, element := range queue.Elementos {
		found = found || (element.Objeto == "anotacion" && element.Clave == key && element.Tratamiento != nil)
	}
	if !found || queue.Resumen.Aceptada != 1 {
		t.Errorf("la anotación marcada no está en la cola: %+v", queue.Resumen)
	}
}

func postPanel(handler http.Handler, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	request.Header.Set("X-Archivo-Panel", "1")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestTratarEnBloqueAplicaAlosPresentesYOmiteLosDemas(t *testing.T) {
	root := queueRepository(t)
	handler := handler(root, func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }, defaultImport)
	body := `{"elementos": [
		{"objeto": "justificante", "clave": "` + anotacionSinPDF + `"},
		{"objeto": "aviso", "clave": "2025|2T|303|casilla_difiere|24"},
		{"objeto": "justificante", "clave": "no-existe"}], "estado": "aceptada", "nota": "revisado"}`
	response := postPanel(handler, "/archivo/tratar-bloque", body)
	if response.Code != http.StatusOK {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	var result struct {
		Tratados  int                 `json:"tratados"`
		Omitidos  []string            `json:"omitidos"`
		Elementos []revision.Elemento `json:"elementos"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Tratados != 2 || len(result.Omitidos) != 1 || result.Omitidos[0] != "no-existe" || len(result.Elementos) != 2 ||
		result.Elementos[0].Tratamiento == nil || result.Elementos[0].Tratamiento.Estado != "aceptada" {
		t.Errorf("%s", response.Body)
	}
	var queue revision.Revision
	if err := json.Unmarshal(get(handler, "/archivo/cola").Body.Bytes(), &queue); err != nil {
		t.Fatal(err)
	}
	treated := 0
	for _, element := range queue.Elementos {
		if element.Tratamiento != nil && element.Tratamiento.Estado == "aceptada" && element.Tratamiento.Nota == "revisado" {
			treated++
		}
	}
	if treated != 2 || queue.Resumen.SinTratar != 1 {
		t.Errorf("%d tratados, %s", treated, mustJSON(queue))
	}
}

func mustJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func TestTratarEnBloqueRechazaLoInvalido(t *testing.T) {
	handler := Handler(queueRepository(t))
	valid := `{"objeto": "justificante", "clave": "` + anotacionSinPDF + `"}`
	for name, body := range map[string]string{
		"vacío":           `{"elementos": [], "estado": "aceptada"}`,
		"estado inválido": `{"elementos": [` + valid + `], "estado": "hecho"}`,
		"sin json":        `no es json`,
	} {
		if got := postPanel(handler, "/archivo/tratar-bloque", body).Code; got != http.StatusBadRequest {
			t.Errorf("%s: %d", name, got)
		}
	}
	if got := post(handler, "/archivo/tratar-bloque", `{"elementos": [`+valid+`], "estado": "aceptada"}`).Code; got != http.StatusForbidden {
		t.Errorf("sin cabecera: %d", got)
	}
	if get(handler, "/archivo/tratar-bloque").Code != http.StatusMethodNotAllowed {
		t.Error("tratar-bloque no admite GET")
	}
}

func huellaAntigua(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return hex.EncodeToString(sum[:8])
}

func TestRegenerarPasaLasAceptacionesALaHuellaNuevaUnaSolaVez(t *testing.T) {
	root := queueRepository(t)
	old := `{"version": 1, "criterio": "", "tratamientos": [
		{"objeto": "aviso", "clave": "2025|2T|303|casilla_difiere|24", "estado": "aceptada", "nota": "asumida",
		 "huella": "` + huellaAntigua("aviso", "casilla_difiere", "alta", "24", "Casilla 24") + `", "actualizado_el": "2026-10-21",
		 "historial": [{"estado": "aceptada", "nota": "asumida", "fecha": "2026-10-21"}]}]}`
	path := filepath.Join(root, "asistencia", "tratamientos.json")
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := Regenerar(root)
	if err != nil || changed != 1 {
		t.Fatalf("%d, %v", changed, err)
	}
	var file tratamientos.Archivo
	data, _ := os.ReadFile(path)
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Version != tratamientos.Version || len(file.Tratamientos) != 1 || len(file.Tratamientos[0].Historial) != 1 ||
		file.Tratamientos[0].ActualizadoEl != "2026-10-21" {
		t.Errorf("%s", data)
	}
	var queue revision.Revision
	if err := json.Unmarshal(get(Handler(root), "/archivo/cola").Body.Bytes(), &queue); err != nil {
		t.Fatal(err)
	}
	if queue.Resumen.Aceptada != 1 || queue.Resumen.Desfasadas != 0 {
		t.Errorf("la aceptación sigue vigente con la huella nueva: %+v", queue.Resumen)
	}
	if changed, err := Regenerar(root); err != nil || changed != 0 {
		t.Errorf("la segunda vez no hay nada que pasar: %d, %v", changed, err)
	}
}

func TestRegenerarPasaTambienLasHuellasDeAvisosQueCubreUnCierre(t *testing.T) {
	root := queueRepository(t)
	files := map[string]string{
		"asistencia/obligaciones.json": `{"version":1,"territorio":"bizkaia","obligaciones":[{"modelo":"303","nombre":"IVA trimestral","periodicidad":"trimestral","primer_periodo":"2025-1T"}]}`,
		"asistencia/expedientes.json": `{"version":1,"criterio":"","decisiones":[{"modelo":"303","ejercicio":2025,"periodo":"2T","estado":"cerrado","nota":"se asume",
			"actualizado_el":"2026-10-25","historial":[{"estado":"cerrado","nota":"se asume","fecha":"2026-10-25"}]}]}`,
		"asistencia/tratamientos.json": `{"version": 1, "criterio": "", "tratamientos": [
			{"objeto": "aviso", "clave": "2025|2T|303|casilla_difiere|24", "estado": "aceptada", "nota": "asumida",
			 "huella": "` + huellaAntigua("aviso", "casilla_difiere", "alta", "24", "Casilla 24") + `", "actualizado_el": "2026-10-21",
			 "historial": [{"estado": "aceptada", "nota": "asumida", "fecha": "2026-10-21"}]}]}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var queue revision.Revision
	if err := json.Unmarshal(get(Handler(root), "/archivo/cola").Body.Bytes(), &queue); err != nil {
		t.Fatal(err)
	}
	if queue.Resumen.CubiertosPorCierre != 1 {
		t.Fatalf("el cierre cubre el aviso de la 24: %+v", queue.Resumen)
	}
	if changed, err := Regenerar(root); err != nil || changed != 1 {
		t.Fatalf("%d, %v", changed, err)
	}
	if err := os.Remove(filepath.Join(root, "asistencia", "expedientes.json")); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(get(Handler(root), "/archivo/cola").Body.Bytes(), &queue); err != nil {
		t.Fatal(err)
	}
	if queue.Resumen.Aceptada != 1 || queue.Resumen.Desfasadas != 0 {
		t.Errorf("sin el cierre, la aceptación vuelve vigente con la huella nueva: %+v", queue.Resumen)
	}
}
