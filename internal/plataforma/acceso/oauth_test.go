package acceso

import (
	"bytes"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func oauthDePrueba() *OAuth {
	return &OAuth{Emisor: "https://kuestor.ejemplo", Clave: ClaveDeClientes(bytes.Repeat([]byte{3}, 32))}
}

func codigoDe(t *testing.T, err error) string {
	t.Helper()
	var fallo *ErrorOAuth
	if !errors.As(err, &fallo) {
		t.Fatalf("se esperaba un error de OAuth: %v", err)
	}
	return fallo.Codigo
}

func TestElRegistroAdmiteLasVueltasDeLosClientesMCPYNadaMas(t *testing.T) {
	for _, vuelta := range []string{"https://claude.ai/api/mcp/auth_callback", "http://127.0.0.1:33418/callback", "http://localhost:6274/oauth/callback",
		"http://[::1]:8080/cb", "cursor://anysphere.cursor-retrieval/oauth/user-kuestor/callback", "com.ejemplo.app:/oauth"} {
		if !VueltaAdmitida(vuelta) {
			t.Errorf("rechazó %s", vuelta)
		}
	}
	for _, vuelta := range []string{"http://claude.ai/callback", "https://claude.ai/cb#fragmento", "javascript:alert(1)", "data:text/html,x",
		"file:///etc/passwd", "/relativa", "https://usuario:clave@claude.ai/cb", ""} {
		if VueltaAdmitida(vuelta) {
			t.Errorf("admitió %s", vuelta)
		}
	}
	if _, err := ClienteDeRegistro(RegistroOAuth{}); codigoDe(t, err) != "invalid_redirect_uri" {
		t.Fatalf("registro sin vueltas: %v", err)
	}
	if _, err := ClienteDeRegistro(RegistroOAuth{Vueltas: []string{"https://a.ejemplo/cb"}, Concesiones: []string{"client_credentials"}}); codigoDe(t, err) != "invalid_client_metadata" {
		t.Fatalf("registro sin el flujo de código: %v", err)
	}
	cliente, err := ClienteDeRegistro(RegistroOAuth{Nombre: "  Clau\u202ede\x07 " + strings.Repeat("x", 200), Vueltas: []string{"https://claude.ai/api/mcp/auth_callback"},
		Concesiones: []string{"authorization_code", "refresh_token"}, Respuestas: []string{"code"}})
	if err != nil || !strings.HasPrefix(cliente.Nombre, "Claude x") || len([]rune(cliente.Nombre)) != maximoNombreCliente+1 {
		t.Fatalf("cliente: %+v %v", cliente, err)
	}
	if sinNombre, _ := ClienteDeRegistro(RegistroOAuth{Vueltas: []string{"https://a.ejemplo/cb"}}); sinNombre.Nombre != nombreSinCliente {
		t.Fatalf("nombre por defecto: %q", sinNombre.Nombre)
	}
}

func TestElIdentificadorDelClienteLlevaSuRegistroFirmado(t *testing.T) {
	o := oauthDePrueba()
	id, err := o.Identificador(ClienteOAuth{Nombre: "Claude", Vueltas: []string{"https://claude.ai/api/mcp/auth_callback"}})
	if err != nil {
		t.Fatal(err)
	}
	cliente, err := o.Cliente(id)
	if err != nil || cliente.Nombre != "Claude" || cliente.Vueltas[0] != "https://claude.ai/api/mcp/auth_callback" {
		t.Fatalf("cliente leído: %+v %v", cliente, err)
	}
	carga, firma, _ := strings.Cut(id, ".")
	falsa, _ := o.Identificador(ClienteOAuth{Nombre: "Claude", Vueltas: []string{"https://atacante.ejemplo/cb"}})
	cargaFalsa, _, _ := strings.Cut(falsa, ".")
	otraInstalacion := &OAuth{Emisor: o.Emisor, Clave: ClaveDeClientes(bytes.Repeat([]byte{4}, 32))}
	for nombre, valor := range map[string]string{"otra vuelta con la firma de la primera": cargaFalsa + "." + firma, "sin firma": carga,
		"vacío": "", "basura": "no.es.un.cliente"} {
		if _, err := o.Cliente(valor); codigoDe(t, err) != "invalid_client" {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if _, err := otraInstalacion.Cliente(id); codigoDe(t, err) != "invalid_client" {
		t.Fatalf("otra instalación aceptó el cliente: %v", err)
	}
}

func solicitudDePrueba(t *testing.T, o *OAuth, vuelta string) url.Values {
	t.Helper()
	id, err := o.Identificador(ClienteOAuth{Nombre: "Claude", Vueltas: []string{vuelta}})
	if err != nil {
		t.Fatal(err)
	}
	return url.Values{"client_id": {id}, "redirect_uri": {vuelta}, "response_type": {"code"}, "code_challenge_method": {"S256"},
		"code_challenge": {retoDe(strings.Repeat("v", 43))}, "state": {"estado-del-cliente"}, "resource": {"https://kuestor.ejemplo/mcp"}}
}

func TestLaSolicitudDeAutorizacionSeValidaAntesDeEnseñarlaYNuncaVuelveAUnaDireccionAjena(t *testing.T) {
	o := oauthDePrueba()
	base := solicitudDePrueba(t, o, "https://claude.ai/api/mcp/auth_callback")
	if s, err := o.LeerSolicitud(base); err != nil || s.Cliente.Nombre != "Claude" || s.Estado != "estado-del-cliente" {
		t.Fatalf("solicitud correcta: %+v %v", s, err)
	}
	cambiar := func(clave, valor string) url.Values {
		q := url.Values{}
		for k, v := range base {
			q[k] = append([]string(nil), v...)
		}
		if valor == "" {
			q.Del(clave)
		} else {
			q.Set(clave, valor)
		}
		return q
	}
	for _, caso := range []struct {
		clave, valor, codigo string
		aVuelta              bool
	}{
		{"client_id", "otro", "invalid_client", false},
		{"redirect_uri", "https://atacante.ejemplo/cb", "invalid_request", false},
		{"response_type", "token", "unsupported_response_type", true},
		{"code_challenge_method", "plain", "invalid_request", true},
		{"code_challenge", "", "invalid_request", true},
		{"resource", "https://otro.ejemplo/mcp", "invalid_target", true},
	} {
		_, err := o.LeerSolicitud(cambiar(caso.clave, caso.valor))
		var fallo *ErrorOAuth
		if !errors.As(err, &fallo) || fallo.Codigo != caso.codigo || fallo.AVuelta() != caso.aVuelta {
			t.Errorf("%s=%q: %v", caso.clave, caso.valor, err)
		}
	}
	if _, err := o.LeerSolicitud(cambiar("redirect_uri", "")); err != nil {
		t.Fatalf("sin redirect_uri con una sola vuelta registrada: %v", err)
	}
	if _, err := o.LeerSolicitud(cambiar("resource", "https://kuestor.ejemplo/mcp/")); err != nil {
		t.Fatalf("recurso con barra final: %v", err)
	}

	local := solicitudDePrueba(t, o, "http://127.0.0.1:33418/callback")
	local.Set("redirect_uri", "http://127.0.0.1:51000/callback")
	if _, err := o.LeerSolicitud(local); err != nil {
		t.Fatalf("en el bucle local el puerto puede cambiar: %v", err)
	}
	local.Set("redirect_uri", "http://127.0.0.1:51000/otra")
	if _, err := o.LeerSolicitud(local); err == nil {
		t.Fatal("en el bucle local cambió la ruta")
	}
}

func TestElCodigoSeCanjeaUnaVezYSoloConSuVerificador(t *testing.T) {
	o := oauthDePrueba()
	ahora := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	solicitud, err := o.LeerSolicitud(solicitudDePrueba(t, o, "https://claude.ai/api/mcp/auth_callback"))
	if err != nil {
		t.Fatal(err)
	}
	usuario := uuid.New()
	emitir := func() url.Values {
		t.Helper()
		destino, err := o.Autorizar(usuario, solicitud, ahora)
		if err != nil {
			t.Fatal(err)
		}
		u, _ := url.Parse(destino)
		if u.Host != "claude.ai" || u.Query().Get("state") != "estado-del-cliente" || u.Query().Get("iss") != o.Emisor || u.Query().Get("code") == "" {
			t.Fatalf("vuelta: %s", destino)
		}
		return url.Values{"grant_type": {"authorization_code"}, "code": {u.Query().Get("code")}, "client_id": {solicitud.ClienteID},
			"redirect_uri": {solicitud.Vuelta}, "code_verifier": {strings.Repeat("v", 43)}, "resource": {"https://kuestor.ejemplo/mcp"}}
	}
	canje := emitir()
	quien, nombre, err := o.canjear(canje, ahora.Add(30*time.Second))
	if err != nil || quien != usuario || nombre != "Claude" {
		t.Fatalf("canje: %s %s %v", quien, nombre, err)
	}
	if _, _, err := o.canjear(canje, ahora.Add(31*time.Second)); codigoDe(t, err) != "invalid_grant" {
		t.Fatalf("el código se usó dos veces: %v", err)
	}
	for nombre, cambio := range map[string]func(url.Values){
		"verificador ajeno": func(q url.Values) { q.Set("code_verifier", strings.Repeat("w", 43)) },
		"otro cliente":      func(q url.Values) { q.Set("client_id", "otro") },
		"otra vuelta":       func(q url.Values) { q.Set("redirect_uri", "https://claude.ai/otra") },
	} {
		q := emitir()
		cambio(q)
		if _, _, err := o.canjear(q, ahora); codigoDe(t, err) != "invalid_grant" {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	q := emitir()
	q.Set("resource", "https://otro.ejemplo/mcp")
	if _, _, err := o.canjear(q, ahora); codigoDe(t, err) != "invalid_target" {
		t.Fatalf("otro recurso: %v", err)
	}
	if _, _, err := o.canjear(emitir(), ahora.Add(time.Minute)); codigoDe(t, err) != "invalid_grant" {
		t.Fatalf("código caducado: %v", err)
	}
	q = emitir()
	q.Set("grant_type", "refresh_token")
	if _, _, err := o.canjear(q, ahora); codigoDe(t, err) != "unsupported_grant_type" {
		t.Fatalf("renovación: %v", err)
	}
	if denegada, _ := url.Parse(o.Denegar(solicitud)); denegada.Query().Get("error") != "access_denied" || denegada.Query().Get("state") != "estado-del-cliente" {
		t.Fatalf("denegar: %s", denegada)
	}
}

func TestVerificadorPKCE(t *testing.T) {
	for valor, valido := range map[string]bool{strings.Repeat("a", 43): true, strings.Repeat("a", 128): true, strings.Repeat("a", 42): false,
		strings.Repeat("a", 129): false, strings.Repeat("a", 42) + "~": true, strings.Repeat("a", 42) + "+": false} {
		if VerificadorValido(valor) != valido {
			t.Errorf("%q: %v", valor, !valido)
		}
	}
}
