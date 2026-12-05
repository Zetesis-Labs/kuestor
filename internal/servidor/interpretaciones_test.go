package servidor

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUnaInterpretacionSoloSeEscribeSobreUnOriginal(t *testing.T) {
	root := t.TempDir()
	for ruta, contenido := range map[string]string{"originales/facturas-recibidas/f.pdf": "%PDF-1.4 factura", "asistencia/expedientes.json": "{}"} {
		destino := filepath.Join(root, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destino, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ahora := func() time.Time { return time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC) }
	pedir := func(metodo, consulta, cuerpo string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(metodo, "/archivo/interpretaciones"+consulta, strings.NewReader(cuerpo))
		w := httptest.NewRecorder()
		serveInterpretaciones(w, r, root, ahora)
		return w
	}
	escribir := func(ruta string) int {
		return pedir(http.MethodPost, "", `{"ruta":"`+ruta+`","texto":"Factura de prueba","autor":{"correo":"a@example.com","agente":"Claude"}}`).Code
	}
	for _, ruta := range []string{"asistencia/expedientes.json", "originales/../asistencia/expedientes.json", "../fuera.pdf", "originales/no-existe.pdf", "datos/indice.json", ""} {
		if code := escribir(ruta); code == http.StatusOK {
			t.Errorf("escribió una interpretación de %q", ruta)
		}
	}
	if code := escribir("originales/facturas-recibidas/f.pdf"); code != http.StatusOK {
		t.Fatalf("no escribió la del original: %d", code)
	}
	if w := pedir(http.MethodPost, "", `{"ruta":"originales/facturas-recibidas/f.pdf","texto":"x","autor":{"correo":"a@example.com","agente":"Claude"},"cifras":1}`); w.Code != http.StatusBadRequest {
		t.Fatalf("admitió un campo desconocido: %d", w.Code)
	}
	consulta := "?ruta=" + url.QueryEscape("originales/facturas-recibidas/f.pdf")
	if w := pedir(http.MethodGet, consulta, ""); !strings.Contains(w.Body.String(), "Factura de prueba") || !strings.Contains(w.Body.String(), "2026-12-05T10:00:00Z") {
		t.Fatalf("leer: %s", w.Body.String())
	}
	if w := pedir(http.MethodGet, "", ""); !strings.Contains(w.Body.String(), "Factura de prueba") {
		t.Fatalf("leer todas: %s", w.Body.String())
	}
	if w := pedir(http.MethodDelete, consulta, ""); w.Code != http.StatusOK {
		t.Fatalf("borrar: %d", w.Code)
	}
	if w := pedir(http.MethodDelete, consulta, ""); w.Code != http.StatusNotFound {
		t.Fatalf("borrar dos veces: %d", w.Code)
	}
}
