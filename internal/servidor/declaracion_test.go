package servidor

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestDetalleDeclaracionExigeIdentidadDelServidor(t *testing.T) {
	w := httptest.NewRecorder()
	serveDeclaracion(w, httptest.NewRequest("GET", "/archivo/expedientes/detalle?modelo=303&ejercicio=2026&periodo=3T", nil), t.TempDir(), Identidad349{}, time.Now)
	if w.Code != 400 {
		t.Fatalf("sin identidad: %d", w.Code)
	}
}
