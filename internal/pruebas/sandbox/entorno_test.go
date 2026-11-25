package sandbox

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestElSandboxImpideLaFaseRealAntesDeLlegarAlProducto(t *testing.T) {
	for _, cuerpo := range []string{
		`{"carpeta":"originales/lroe/envios/expediente","pruebas":false,"contrasena":"sintetica"}`,
		`{"carpeta":"originales/lroe/envios/expediente"}`,
		`{"pruebas":"true"}`,
	} {
		llamadas := 0
		entorno := &Entorno{handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { llamadas++ })}
		respuesta := httptest.NewRecorder()
		entorno.Handler().ServeHTTP(respuesta, httptest.NewRequest(http.MethodPost, "/archivo/lroe/enviar", strings.NewReader(cuerpo)))
		if respuesta.Code != http.StatusForbidden || llamadas != 0 {
			t.Fatalf("fase real: estado %d, llamadas al producto %d", respuesta.Code, llamadas)
		}
	}
	cuerpo := `{"carpeta":"originales/lroe/envios/expediente","pruebas":true,"contrasena":"sintetica"}`
	llamadas := 0
	entorno := &Entorno{handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		leido, err := io.ReadAll(r.Body)
		if err != nil || string(leido) != cuerpo {
			t.Fatal("el ensayo no conserva la petición")
		}
		w.WriteHeader(http.StatusNoContent)
	})}
	respuesta := httptest.NewRecorder()
	entorno.Handler().ServeHTTP(respuesta, httptest.NewRequest(http.MethodPost, "/archivo/lroe/enviar", strings.NewReader(cuerpo)))
	if respuesta.Code != http.StatusNoContent || llamadas != 1 {
		t.Fatalf("ensayo: estado %d, llamadas al producto %d", respuesta.Code, llamadas)
	}
}
