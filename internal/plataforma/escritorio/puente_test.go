package escritorio

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestElPuenteContestaSiempreAUnaPeticionAunqueKuestorRespondaMal: una petición del cliente MCP nunca se queda sin
// respuesta ni tumba el puente, y una notificación no recibe nada.
func TestElPuenteContestaSiempreAUnaPeticionAunqueKuestorRespondaMal(t *testing.T) {
	var respuesta func(w http.ResponseWriter)
	var autorizacion, version string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		autorizacion, version = r.Header.Get("Authorization"), r.Header.Get("MCP-Protocol-Version")
		respuesta(w)
	}))
	defer ts.Close()
	datos := t.TempDir()
	if err := GuardarAgente(datos, AgenteLocal{Puerto: ts.Listener.Addr().(*net.TCPAddr).Port, Token: "token-local"}); err != nil {
		t.Fatal(err)
	}
	pasar := func(mensajes string) []map[string]any {
		t.Helper()
		var salida bytes.Buffer
		if err := Puente(context.Background(), strings.NewReader(mensajes), &salida, datos, &http.Client{}); err != nil {
			t.Fatalf("el puente terminó con error: %v", err)
		}
		var lineas []map[string]any
		for linea := range strings.SplitSeq(strings.TrimSpace(salida.String()), "\n") {
			if linea == "" {
				continue
			}
			var mensaje map[string]any
			if err := json.Unmarshal([]byte(linea), &mensaje); err != nil {
				t.Fatalf("línea ilegible %q: %v", linea, err)
			}
			lineas = append(lineas, mensaje)
		}
		return lineas
	}
	peticion := `{"jsonrpc":"2.0","id":7,"method":"tools/list"}` + "\n"
	mensajeDe := func(lineas []map[string]any) string {
		t.Helper()
		if len(lineas) != 1 || lineas[0]["id"] != float64(7) {
			t.Fatalf("se esperaba una respuesta a la petición 7: %v", lineas)
		}
		fallo, _ := lineas[0]["error"].(map[string]any)
		texto, _ := fallo["message"].(string)
		return texto
	}

	respuesta = func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18"}}`))
	}
	pasar(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}` + "\n" + peticion)
	if autorizacion != "Bearer token-local" || version != "2025-06-18" {
		t.Fatalf("cabeceras al MCP: %q %q", autorizacion, version)
	}

	respuesta = func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(": nada\n\n"))
	}
	if texto := mensajeDe(pasar(peticion)); !strings.Contains(texto, "sin contenido") {
		t.Fatalf("flujo sin eventos: %q", texto)
	}
	respuesta = func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":7,\"result\":{}}\n\n"))
	}
	if lineas := pasar(peticion); len(lineas) != 1 || lineas[0]["result"] == nil {
		t.Fatalf("flujo con un evento: %v", lineas)
	}
	respuesta = func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("<html>no</html>"))
	}
	if texto := mensajeDe(pasar(peticion)); !strings.Contains(texto, "no es JSON") {
		t.Fatalf("respuesta que no es JSON: %q", texto)
	}
	respuesta = func(w http.ResponseWriter) { http.Error(w, "fallo interno", http.StatusInternalServerError) }
	if texto := mensajeDe(pasar(peticion)); !strings.Contains(texto, "500") || !strings.Contains(texto, "fallo interno") {
		t.Fatalf("error del servidor: %q", texto)
	}
	if lineas := pasar(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"); len(lineas) != 0 {
		t.Fatalf("una notificación recibió respuesta: %v", lineas)
	}
	if texto := mensajeDe(pasar("esto no es json\n" + peticion)[1:]); !strings.Contains(texto, "500") {
		t.Fatalf("tras una línea ilegible el puente siguió mal: %q", texto)
	}
}
