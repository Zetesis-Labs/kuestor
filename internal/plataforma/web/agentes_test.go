package web

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

const mensajesDelCliente = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"prueba","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"sesion","arguments":{}}}
`

func puentear(t *testing.T, datos string) []map[string]any {
	t.Helper()
	var salida bytes.Buffer
	if err := escritorio.Puente(context.Background(), strings.NewReader(mensajesDelCliente), &salida, datos, &http.Client{}); err != nil {
		t.Fatal(err)
	}
	var respuestas []map[string]any
	for _, linea := range strings.Split(strings.TrimSpace(salida.String()), "\n") {
		var respuesta map[string]any
		if err := json.Unmarshal([]byte(linea), &respuesta); err != nil {
			t.Fatalf("línea del puente: %q: %v", linea, err)
		}
		respuestas = append(respuestas, respuesta)
	}
	if len(respuestas) != 2 {
		t.Fatalf("se esperaban dos respuestas (las notificaciones no responden): %s", salida.String())
	}
	return respuestas
}

func errorDe(respuesta map[string]any) string {
	fallo, _ := respuesta["error"].(map[string]any)
	mensaje, _ := fallo["message"].(string)
	return mensaje
}

// TestLosAgentesDeEsteEquipoEntranPorElPuenteLocal recorre el MCP del escritorio (ADR 0023): sin OAuth, la persona
// activa los agentes de este equipo y el cliente MCP lanza el puente, que sigue a la ventana aunque cambie de puerto.
func TestLosAgentesDeEsteEquipoEntranPorElPuenteLocal(t *testing.T) {
	ctx := context.Background()
	base, err := bd.AbrirSQLite(ctx, filepath.Join(t.TempDir(), "kuestor.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Cerrar)
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.AbrirCarpeta(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{7}, 32)}
	acc := &acceso.Servicio{BD: base}
	obligado, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "00000000T", Nombre: "Primera"})
	if err != nil {
		t.Fatal(err)
	}
	usuario, err := acc.CrearUsuario(ctx, "titular@example.com", "", "contraseña-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
		t.Fatal(err)
	}
	datos := t.TempDir()
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: t.TempDir(), Panel: t.TempDir(), Escritorio: true, Datos: datos,
		Ejecutable: "/Applications/Kuestor.app/Contents/MacOS/kuestor", Registro: log.New(&registroSeguro{}, "", 0)}
	ts := httptest.NewServer(servidor.Handler())
	t.Cleanup(ts.Close)
	servidor.URLPublica = ts.URL
	servidor.PuertoLocal = ts.Listener.Addr().(*net.TCPAddr).Port

	if respuestas := puentear(t, datos); !strings.Contains(errorDe(respuestas[0]), "no están activados") {
		t.Fatalf("sin activar: %v", respuestas)
	}
	titular := entrarEnPanel(t, ts.URL, "titular@example.com")
	leer := func(code int, cuerpo []byte) agentesDelPanel {
		t.Helper()
		var lista agentesDelPanel
		if code != http.StatusOK || json.Unmarshal(cuerpo, &lista) != nil || lista.Modo != "local" || lista.Local == nil {
			t.Fatalf("agentes: %d %s", code, cuerpo)
		}
		return lista
	}
	if lista := leer(titular.pedir(http.MethodGet, "/acceso/agentes", "", false)); lista.Local.ID != "" ||
		lista.Local.Orden != servidor.Ejecutable || strings.Join(lista.Local.Argumentos, " ") != "mcp -datos "+datos {
		t.Fatalf("antes de activar: %+v", lista.Local)
	}
	if code, _ := titular.pedir(http.MethodPost, "/acceso/agentes/local", "", false); code != http.StatusForbidden {
		t.Fatalf("se activó sin la cabecera del panel: %d", code)
	}
	primera := leer(titular.pedir(http.MethodPost, "/acceso/agentes/local", "", true))
	if primera.Local.ID == "" || len(primera.Agentes) != 1 || primera.Agentes[0].Nombre != acceso.NombreAgenteLocal {
		t.Fatalf("al activar: %+v", primera)
	}
	if info, err := os.Stat(filepath.Join(datos, escritorio.FicheroAgente)); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("fichero del agente: %v %v", info, err)
	}
	respuestas := puentear(t, datos)
	resultado, _ := json.Marshal(respuestas[1]["result"])
	if respuestas[0]["result"] == nil || !strings.Contains(string(resultado), "titular@example.com") {
		t.Fatalf("el puente no llega al MCP como la titular: %v", respuestas)
	}

	segunda := leer(titular.pedir(http.MethodPost, "/acceso/agentes/local", "", true))
	if len(segunda.Agentes) != 1 || segunda.Local.ID == primera.Local.ID {
		t.Fatalf("activar otra vez no sustituye al anterior: %+v", segunda)
	}

	cerrado, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	servidor.PuertoLocal = cerrado.Addr().(*net.TCPAddr).Port
	cerrado.Close()
	if err := servidor.RenovarAgenteLocal(ctx); err != nil {
		t.Fatal(err)
	}
	if local, err := escritorio.LeerAgente(datos); err != nil || local.Puerto != servidor.PuertoLocal {
		t.Fatalf("el arranque no dejó su puerto: %+v %v", local, err)
	}
	if respuestas := puentear(t, datos); !strings.Contains(errorDe(respuestas[1]), "no está abierto") {
		t.Fatalf("con la ventana cerrada: %v", respuestas)
	}
	servidor.PuertoLocal = ts.Listener.Addr().(*net.TCPAddr).Port
	if err := servidor.RenovarAgenteLocal(ctx); err != nil {
		t.Fatal(err)
	}

	if code, _ := titular.pedir(http.MethodDelete, "/acceso/agentes/"+url.PathEscape(segunda.Local.ID), "", true); code != http.StatusOK {
		t.Fatalf("retirar: %d", code)
	}
	if _, err := os.Stat(filepath.Join(datos, escritorio.FicheroAgente)); !os.IsNotExist(err) {
		t.Fatalf("retirar el agente de este equipo no quitó su fichero: %v", err)
	}

	token, err := acc.AbrirAgenteLocal(ctx, usuario.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := escritorio.GuardarAgente(datos, escritorio.AgenteLocal{Puerto: servidor.PuertoLocal, Token: token}); err != nil {
		t.Fatal(err)
	}
	if err := acc.RetirarAgente(ctx, usuario.ID, acceso.IDDeAgente(token)); err != nil {
		t.Fatal(err)
	}
	if respuestas := puentear(t, datos); !strings.Contains(errorDe(respuestas[0]), "ya no reconoce") {
		t.Fatalf("con la sesión retirada: %v", respuestas)
	}
	if err := servidor.RenovarAgenteLocal(ctx); err == nil {
		t.Fatal("arrancar con una sesión retirada no avisa")
	}
	if _, err := os.Stat(filepath.Join(datos, escritorio.FicheroAgente)); !os.IsNotExist(err) {
		t.Fatalf("arrancar con una sesión retirada no quitó el fichero: %v", err)
	}
}

// TestArrancarSoloQuitaElAgenteLocalSiNoSePuedeUsar: un fichero dañado se quita al arrancar; uno que no se puede
// leer ahora (un fallo pasajero) se queda y el arranque solo lo avisa.
func TestArrancarSoloQuitaElAgenteLocalSiNoSePuedeUsar(t *testing.T) {
	ctx := context.Background()
	base, err := bd.AbrirSQLite(ctx, filepath.Join(t.TempDir(), "kuestor.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Cerrar)
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	datos := t.TempDir()
	servidor := &Servidor{Acceso: &acceso.Servicio{BD: base}, Escritorio: true, Datos: datos, PuertoLocal: 5000}
	fichero := filepath.Join(datos, escritorio.FicheroAgente)

	if err := os.WriteFile(fichero, []byte("{dañado"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := servidor.RenovarAgenteLocal(ctx); err == nil {
		t.Fatal("un fichero dañado no se avisa")
	}
	if _, err := os.Stat(fichero); !os.IsNotExist(err) {
		t.Fatalf("el fichero dañado sigue: %v", err)
	}

	if err := os.Mkdir(fichero, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := servidor.RenovarAgenteLocal(ctx); err == nil {
		t.Fatal("un fallo de lectura no se avisa")
	}
	if info, err := os.Stat(fichero); err != nil || !info.IsDir() {
		t.Fatalf("un fallo de lectura quitó el fichero: %v", err)
	}
}
