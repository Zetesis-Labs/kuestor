package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

type instalacionOAuth struct {
	url      string
	registro *registroSeguro
	titular  string
	otra     string
}

func servidorConOAuth(t *testing.T, base *bd.BD) instalacionOAuth {
	t.Helper()
	ctx := context.Background()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.AbrirCarpeta(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{7}, 32)}
	acc := &acceso.Servicio{BD: base}
	sufijo := uuid.NewString()[:8]
	obligado, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "T" + sufijo, Nombre: "Primera"})
	if err != nil {
		t.Fatal(err)
	}
	titular, otra := "titular-"+sufijo+"@example.com", "otra-"+sufijo+"@example.com"
	for _, correo := range []string{titular, otra} {
		usuario, err := acc.CrearUsuario(ctx, correo, "", "contraseña-de-prueba")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
			t.Fatal(err)
		}
	}
	var handler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	t.Cleanup(ts.Close)
	acc.OAuth = &acceso.OAuth{Emisor: ts.URL, Clave: acceso.ClaveDeClientes(inst.ClaveSecretos)}
	registro := &registroSeguro{}
	handler = (&Servidor{Acceso: acc, Instancia: inst, Trabajo: t.TempDir(), Panel: t.TempDir(), URLPublica: ts.URL,
		Registro: log.New(registro, "", 0)}).Handler()
	return instalacionOAuth{url: ts.URL, registro: registro, titular: titular, otra: otra}
}

func enCadaMotor(t *testing.T, probar func(t *testing.T, base *bd.BD)) {
	t.Run("sqlite", func(t *testing.T) {
		base, err := bd.AbrirSQLite(context.Background(), filepath.Join(t.TempDir(), "kuestor.db"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(base.Cerrar)
		probar(t, base)
	})
	t.Run("postgres", func(t *testing.T) {
		dsn := os.Getenv("KUESTOR_TEST_BD_URL")
		if dsn == "" {
			t.Skip("sin KUESTOR_TEST_BD_URL")
		}
		base, err := bd.Abrir(context.Background(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(base.Cerrar)
		probar(t, base)
	})
}

type agenteOAuth struct {
	t    *testing.T
	base string
	http *http.Client
}

func (a agenteOAuth) pedir(metodo, ruta, tipo, cuerpo string, cabeceras map[string]string) *http.Response {
	a.t.Helper()
	req, err := http.NewRequest(metodo, a.base+ruta, strings.NewReader(cuerpo))
	if err != nil {
		a.t.Fatal(err)
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	for clave, valor := range cabeceras {
		req.Header.Set(clave, valor)
	}
	resp, err := a.http.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	a.t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func leerJSON(t *testing.T, resp *http.Response, destino any) {
	t.Helper()
	cuerpo, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(cuerpo, destino); err != nil {
		t.Fatalf("%d %s: %v", resp.StatusCode, cuerpo, err)
	}
}

const verificadorDePrueba = "verificador-de-prueba-con-mas-de-cuarenta-y-tres-caracteres"

// autorizarAgente recorre lo que hace un cliente MCP: registrarse, mandar al navegador a autorizar, esperar a que la
// persona lo permita en el panel y canjear el código. Devuelve el token y la consulta de la autorización.
func autorizarAgente(t *testing.T, inst instalacionOAuth, persona *clientePanel, permitir bool) (string, string) {
	t.Helper()
	agente := agenteOAuth{t: t, base: inst.url, http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	var registro struct {
		ClienteID string `json:"client_id"`
		Metodo    string `json:"token_endpoint_auth_method"`
	}
	resp := agente.pedir(http.MethodPost, "/oauth/registro", "application/json",
		`{"client_name":"Claude","redirect_uris":["http://127.0.0.1:9999/cb"],"grant_types":["authorization_code","refresh_token"],"token_endpoint_auth_method":"client_secret_post"}`, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("registro: %d", resp.StatusCode)
	}
	leerJSON(t, resp, &registro)
	if registro.Metodo != "none" {
		t.Fatalf("el cliente no quedó como público: %+v", registro)
	}
	suma := sha256.Sum256([]byte(verificadorDePrueba))
	reto := base64.RawURLEncoding.EncodeToString(suma[:])
	consulta := url.Values{"client_id": {registro.ClienteID}, "redirect_uri": {"http://127.0.0.1:9999/cb"}, "response_type": {"code"},
		"code_challenge": {reto}, "code_challenge_method": {"S256"}, "state": {"estado-1"}, "resource": {inst.url + "/mcp"}}.Encode()
	resp = agente.pedir(http.MethodGet, "/oauth/autorizar?"+consulta, "", "", nil)
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/#autorizar="+url.QueryEscape(consulta) {
		t.Fatalf("autorizar no manda al panel: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}

	code, cuerpo := persona.pedir(http.MethodGet, "/oauth/solicitud?"+consulta, "", false)
	if code != http.StatusOK || !strings.Contains(string(cuerpo), `"cliente":"Claude"`) || !strings.Contains(string(cuerpo), `"vuelve_a":"127.0.0.1:9999"`) {
		t.Fatalf("solicitud: %d %s", code, cuerpo)
	}
	decision, _ := json.Marshal(map[string]any{"consulta": consulta, "permitir": permitir})
	if code, _ := persona.pedir(http.MethodPost, "/oauth/decidir", string(decision), false); code != http.StatusForbidden {
		t.Fatalf("se decidió sin la cabecera del panel: %d", code)
	}
	code, cuerpo = persona.pedir(http.MethodPost, "/oauth/decidir", string(decision), true)
	var vuelta struct {
		Destino string `json:"destino"`
	}
	if code != http.StatusOK || json.Unmarshal(cuerpo, &vuelta) != nil {
		t.Fatalf("decidir: %d %s", code, cuerpo)
	}
	destino, err := url.Parse(vuelta.Destino)
	if err != nil || destino.Host != "127.0.0.1:9999" || destino.Query().Get("state") != "estado-1" || destino.Query().Get("iss") != inst.url {
		t.Fatalf("vuelta: %s", vuelta.Destino)
	}
	if !permitir {
		if destino.Query().Get("error") != "access_denied" || destino.Query().Get("code") != "" {
			t.Fatalf("vuelta denegada: %s", vuelta.Destino)
		}
		return "", consulta
	}
	canje := url.Values{"grant_type": {"authorization_code"}, "code": {destino.Query().Get("code")}, "client_id": {registro.ClienteID},
		"redirect_uri": {"http://127.0.0.1:9999/cb"}, "code_verifier": {verificadorDePrueba}, "resource": {inst.url + "/mcp"}}.Encode()
	resp = agente.pedir(http.MethodPost, "/oauth/token", "application/x-www-form-urlencoded", canje, nil)
	var token struct {
		Acceso    string `json:"access_token"`
		Tipo      string `json:"token_type"`
		Caducidad int    `json:"expires_in"`
	}
	leerJSON(t, resp, &token)
	if resp.StatusCode != http.StatusOK || token.Tipo != "Bearer" || token.Acceso == "" || token.Caducidad != 30*24*3600 {
		t.Fatalf("token: %d %+v", resp.StatusCode, token)
	}
	resp = agente.pedir(http.MethodPost, "/oauth/token", "application/x-www-form-urlencoded", canje, nil)
	var repetido struct {
		Error string `json:"error"`
	}
	leerJSON(t, resp, &repetido)
	if resp.StatusCode != http.StatusBadRequest || repetido.Error != "invalid_grant" {
		t.Fatalf("el código valió dos veces: %d %+v", resp.StatusCode, repetido)
	}
	return token.Acceso, consulta
}

func (c *clientePanel) cookie() string {
	u, _ := url.Parse(c.base)
	for _, cookie := range c.http.Jar.Cookies(u) {
		if cookie.Name == acceso.NombreCookie {
			return cookie.Value
		}
	}
	return ""
}

func conectarAgente(t *testing.T, inst instalacionOAuth, token string) (*mcp.ClientSession, error) {
	t.Helper()
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	return cliente.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: inst.url + "/mcp", DisableStandaloneSSE: true,
		HTTPClient: &http.Client{Transport: conPortador{token}}}, nil)
}

// TestUnAgenteSeAutorizaConLaEntradaDelPanelYActuaComoEsaPersona recorre la entrada OAuth del MCP (ADR 0023) de
// principio a fin, en los dos motores.
func TestUnAgenteSeAutorizaConLaEntradaDelPanelYActuaComoEsaPersona(t *testing.T) {
	enCadaMotor(t, func(t *testing.T, base *bd.BD) {
		inst := servidorConOAuth(t, base)
		ctx := context.Background()
		anonimo := agenteOAuth{t: t, base: inst.url, http: http.DefaultClient}

		resp := anonimo.pedir(http.MethodPost, "/mcp", "application/json", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`, nil)
		if resp.StatusCode != http.StatusUnauthorized || resp.Header.Get("WWW-Authenticate") != `Bearer resource_metadata="`+inst.url+`/.well-known/oauth-protected-resource/mcp"` {
			t.Fatalf("401 sin las señas de la autorización: %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
		}
		var recurso struct {
			Recurso   string   `json:"resource"`
			Servidors []string `json:"authorization_servers"`
		}
		leerJSON(t, anonimo.pedir(http.MethodGet, "/.well-known/oauth-protected-resource/mcp", "", "", nil), &recurso)
		if recurso.Recurso != inst.url+"/mcp" || len(recurso.Servidors) != 1 || recurso.Servidors[0] != inst.url {
			t.Fatalf("metadatos del recurso: %+v", recurso)
		}
		var autorizacion map[string]any
		resp = anonimo.pedir(http.MethodGet, "/.well-known/oauth-authorization-server", "", "", nil)
		if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("los metadatos no admiten clientes de navegador")
		}
		leerJSON(t, resp, &autorizacion)
		if autorizacion["issuer"] != inst.url || autorizacion["token_endpoint"] != inst.url+"/oauth/token" ||
			autorizacion["code_challenge_methods_supported"].([]any)[0] != "S256" {
			t.Fatalf("metadatos del servidor de autorización: %v", autorizacion)
		}

		titular := entrarEnPanel(t, inst.url, inst.titular)
		token, consulta := autorizarAgente(t, inst, titular, true)
		sesion, err := conectarAgente(t, inst, token)
		if err != nil {
			t.Fatal(err)
		}
		resultado, err := sesion.CallTool(ctx, &mcp.CallToolParams{Name: "sesion"})
		if err != nil || resultado.IsError || !strings.Contains(textoDe(t, resultado), inst.titular) {
			t.Fatalf("el agente no actúa como la titular: %v %+v", err, resultado)
		}
		sesion.Close()
		if strings.Contains(inst.registro.String(), token) {
			t.Fatal("el token del agente quedó en el registro")
		}

		comoCookie, _ := http.NewRequest(http.MethodGet, inst.url+"/acceso/sesion", nil)
		comoCookie.AddCookie(&http.Cookie{Name: acceso.NombreCookie, Value: token})
		if resp, err := http.DefaultClient.Do(comoCookie); err != nil || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("la sesión del agente abre el panel: %v %v", err, resp)
		}
		if cookie := titular.cookie(); cookie != "" {
			if _, err := conectarAgente(t, inst, cookie); err == nil {
				t.Fatal("la cookie del panel sirve como token del MCP")
			}
		} else {
			t.Fatal("sin cookie del panel")
		}

		code, cuerpo := titular.pedir(http.MethodGet, "/acceso/agentes", "", false)
		var lista agentesDelPanel
		if code != http.StatusOK || json.Unmarshal(cuerpo, &lista) != nil || len(lista.Agentes) != 1 || lista.Agentes[0].Nombre != "Claude" ||
			lista.Modo != "oauth" || lista.Direccion != inst.url+"/mcp" {
			t.Fatalf("agentes: %d %s", code, cuerpo)
		}
		otra := entrarEnPanel(t, inst.url, inst.otra)
		ruta := "/acceso/agentes/" + url.PathEscape(lista.Agentes[0].ID)
		if code, _ := otra.pedir(http.MethodDelete, ruta, "", true); code != http.StatusNotFound {
			t.Fatalf("otra persona retiró el agente: %d", code)
		}
		if code, cuerpo := titular.pedir(http.MethodDelete, ruta, "", true); code != http.StatusOK || !strings.Contains(string(cuerpo), `"agentes":[]`) {
			t.Fatalf("retirar: %d %s", code, cuerpo)
		}
		if _, err := conectarAgente(t, inst, token); err == nil {
			t.Fatal("el agente retirado sigue entrando")
		}

		autorizarAgente(t, inst, titular, false)
		resp = anonimo.pedir(http.MethodGet, "/oauth/autorizar?"+strings.Replace(consulta, "redirect_uri=", "redirect_uri=https%3A%2F%2Fatacante.ejemplo%2F&x=", 1), "", "", nil)
		if resp.Request.URL.Host != strings.TrimPrefix(inst.url, "http://") || resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("una vuelta ajena no se rechaza en el navegador: %d %s", resp.StatusCode, resp.Request.URL)
		}
	})
}
