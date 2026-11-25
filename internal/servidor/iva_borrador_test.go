package servidor

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
)

type transporteIVA func(*http.Request) (*http.Response, error)

func (f transporteIVA) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPanelBorradorGuardaSnapshotSinContrasenaYNoRepite(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "datos/ejercicios/2026")
	os.MkdirAll(dir, 0700)
	os.WriteFile(filepath.Join(dir, "iva.json"), []byte(`{"ejercicio":2026,"trimestres":[{"trimestre":"3T","simulacion_303":{"modelo":"303","casillas":[{"casilla":"07","importe":"100.11"}]}}]}`), 0600)
	calls := 0
	passwords := 0
	handler := Nuevo(Opciones{Raiz: root, Ahora: func() time.Time { return time.Date(2026, 10, 15, 10, 0, 0, 0, time.UTC) }, IdentidadIVA: borradoriva.Persona{NIF: "12345678Z", NombreRazonSocial: "ANA", Apellido1: "PRUEBA"}, DirCertificado: func() (string, error) { return "privado", nil }, ClienteIVA: func(dir, password string) (*http.Client, error) {
		passwords++
		if password != "secreto-efimero" || dir != "privado" {
			t.Fatal("credenciales")
		}
		return &http.Client{Transport: transporteIVA(func(r *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"schema":"https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2026-10-15T14:00:00"}`))}, nil
		})}, nil
	}})
	body := `{"modelo":"303","ejercicio":"2026","periodo":"3T","contrasena":"secreto-efimero"}`
	r := httptest.NewRequest("POST", "/archivo/iva/borrador/solicitar", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 || passwords != 0 {
		t.Fatalf("falta CSRF: %d", w.Code)
	}
	first := postPanelJSON(handler, "/archivo/iva/borrador/solicitar", body)
	if first.Code != 200 || !strings.Contains(first.Body.String(), `"estado": "pendiente"`) {
		t.Fatal(first.Code, first.Body.String())
	}
	if second := postPanelJSON(handler, "/archivo/iva/borrador/solicitar", body); second.Code != 409 {
		t.Fatal(second.Code)
	}
	if calls != 1 {
		t.Fatal("solicitud duplicada", calls)
	}
	filepath.WalkDir(root, func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.IsDir() {
			data, _ := os.ReadFile(path)
			if strings.Contains(string(data), "secreto-efimero") {
				t.Fatal("contraseña persistida")
			}
		}
		return nil
	})
	r = httptest.NewRequest("GET", "/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=3T", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"id_solicitud": "312"`) || calls != 1 {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, path := range []string{"/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=4T", "/archivo/iva/borrador?modelo=303&ejercicio=../../etc&periodo=3T", "/archivo/iva/borrador/original?id=../../datos"} {
		r = httptest.NewRequest("GET", path, nil)
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code < 400 {
			t.Fatal(path, w.Code)
		}
	}
}
