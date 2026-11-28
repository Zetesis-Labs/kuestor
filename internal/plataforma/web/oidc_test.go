package web

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

type personaFalsa struct {
	sujeto           string
	correo           string
	correoVerificado bool
	nonceAjeno       bool
}

type proveedorFalso struct {
	*httptest.Server
	t       *testing.T
	clave   *rsa.PrivateKey
	mu      sync.Mutex
	persona personaFalsa
	codigos map[string]url.Values
}

func nuevoProveedorFalso(t *testing.T) *proveedorFalso {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &proveedorFalso{t: t, clave: clave, codigos: map[string]url.Values{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"issuer": p.URL, "authorization_endpoint": p.URL + "/auth",
			"token_endpoint": p.URL + "/token", "jwks_uri": p.URL + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &clave.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("GET /auth", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("client_id") != "kuestor" || query.Get("code_challenge_method") != "S256" || query.Get("code_challenge") == "" {
			http.Error(w, "petición de autorización incompleta", http.StatusBadRequest)
			return
		}
		code := uuid.NewString()
		p.mu.Lock()
		p.codigos[code] = query
		p.mu.Unlock()
		destino, _ := url.Parse(query.Get("redirect_uri"))
		destino.RawQuery = url.Values{"code": {code}, "state": {query.Get("state")}}.Encode()
		http.Redirect(w, r, destino.String(), http.StatusFound)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		p.mu.Lock()
		peticion, ok := p.codigos[r.PostForm.Get("code")]
		delete(p.codigos, r.PostForm.Get("code"))
		persona := p.persona
		p.mu.Unlock()
		suma := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !ok || base64.RawURLEncoding.EncodeToString(suma[:]) != peticion.Get("code_challenge") ||
			r.PostForm.Get("redirect_uri") != peticion.Get("redirect_uri") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		nonce := peticion.Get("nonce")
		if persona.nonceAjeno {
			nonce = "otro"
		}
		ahora := time.Now()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"access_token": "acceso", "token_type": "Bearer", "expires_in": 300,
			"id_token": p.firmar(map[string]any{"iss": p.URL, "aud": "kuestor", "sub": persona.sujeto, "nonce": nonce,
				"iat": ahora.Unix(), "exp": ahora.Add(5 * time.Minute).Unix(), "email": persona.correo, "email_verified": persona.correoVerificado})})
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

func (p *proveedorFalso) firmar(claims map[string]any) string {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: p.clave}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "k1"))
	if err != nil {
		p.t.Fatal(err)
	}
	payload, _ := json.Marshal(claims)
	firmado, err := signer.Sign(payload)
	if err != nil {
		p.t.Fatal(err)
	}
	compacto, err := firmado.CompactSerialize()
	if err != nil {
		p.t.Fatal(err)
	}
	return compacto
}

func (p *proveedorFalso) ser(persona personaFalsa) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.persona = persona
}

func panelMinimo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSinProveedorNoHayEntradaExterna(t *testing.T) {
	ts := httptest.NewServer((&Servidor{Acceso: &acceso.Servicio{}, Panel: panelMinimo(t)}).Handler())
	defer ts.Close()
	for _, ruta := range []string{"/acceso/oidc", "/acceso/oidc/entrar", acceso.RutaVueltaOIDC} {
		resp, err := http.Get(ts.URL + ruta)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s sin proveedor: %d", ruta, resp.StatusCode)
		}
	}
}

func TestProveedorCaidoVuelveALaEntradaConAviso(t *testing.T) {
	caido := httptest.NewServer(http.NotFoundHandler())
	caido.Close()
	ts := httptest.NewServer((&Servidor{Acceso: &acceso.Servicio{OIDC: &acceso.OIDC{Emisor: caido.URL, Cliente: "kuestor", Nombre: "Ejemplo"}},
		Panel: panelMinimo(t)}).Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/acceso/oidc")
	if err != nil {
		t.Fatal(err)
	}
	var metodo map[string]string
	json.NewDecoder(resp.Body).Decode(&metodo)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || metodo["nombre"] != "Ejemplo" {
		t.Fatalf("método de entrada: %d %v", resp.StatusCode, metodo)
	}
	resp, err = http.Get(ts.URL + "/acceso/oidc/entrar")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Request.URL.Query().Get("entrada"); got != "proveedor" {
		t.Fatalf("con el proveedor caído la entrada debía avisar de él: %q (%s)", got, resp.Request.URL)
	}
}

// TestEntradaOIDC necesita KUESTOR_TEST_BD_URL: vincula por correo verificado, reconoce después por el sujeto y
// rechaza correos sin verificar, personas sin usuario, estados ajenos y nonces que no son los suyos.
func TestEntradaOIDC(t *testing.T) {
	dsn := os.Getenv("KUESTOR_TEST_BD_URL")
	if dsn == "" {
		t.Skip("sin KUESTOR_TEST_BD_URL")
	}
	ctx := context.Background()
	base, err := bd.Abrir(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	idp := nuevoProveedorFalso(t)
	oidc := &acceso.OIDC{Emisor: idp.URL, Cliente: "kuestor", Nombre: "Ejemplo"}
	acc := &acceso.Servicio{BD: base, OIDC: oidc}
	ts := httptest.NewServer((&Servidor{Acceso: acc, Panel: panelMinimo(t)}).Handler())
	defer ts.Close()
	oidc.Vuelta = ts.URL + acceso.RutaVueltaOIDC

	correo := "oidc-" + uuid.NewString()[:8] + "@ejemplo.test"
	user, err := acc.CrearUsuario(ctx, correo, "Prueba", "contraseña-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	sujeto := uuid.NewString()

	entrar := func(persona personaFalsa) (string, int) {
		t.Helper()
		idp.ser(persona)
		jar, _ := cookiejar.New(nil)
		cliente := &http.Client{Jar: jar}
		resp, err := cliente.Get(ts.URL + "/acceso/oidc/entrar")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.Request.URL.Path != "/" {
			t.Fatalf("la entrada no volvió al panel: %s", resp.Request.URL)
		}
		aviso := resp.Request.URL.Query().Get("entrada")
		resp, err = cliente.Get(ts.URL + "/acceso/sesion")
		if err != nil {
			t.Fatal(err)
		}
		var estado acceso.Estado
		json.NewDecoder(resp.Body).Decode(&estado)
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK && estado.Usuario.ID != user.ID {
			t.Fatalf("entró otro usuario: %v", estado.Usuario)
		}
		return aviso, resp.StatusCode
	}

	if aviso, code := entrar(personaFalsa{sujeto: sujeto, correo: correo}); aviso != "sin-cuenta" || code != http.StatusUnauthorized {
		t.Fatalf("correo sin verificar: %q %d", aviso, code)
	}
	if aviso, code := entrar(personaFalsa{sujeto: uuid.NewString(), correo: "nadie-" + correo, correoVerificado: true}); aviso != "sin-cuenta" || code != http.StatusUnauthorized {
		t.Fatalf("persona sin usuario: %q %d", aviso, code)
	}
	if aviso, code := entrar(personaFalsa{sujeto: sujeto, correo: " " + strings.ToUpper(correo), correoVerificado: true, nonceAjeno: true}); aviso != "fallo" || code != http.StatusUnauthorized {
		t.Fatalf("nonce ajeno: %q %d", aviso, code)
	}
	if aviso, code := entrar(personaFalsa{sujeto: sujeto, correo: " " + strings.ToUpper(correo), correoVerificado: true}); aviso != "" || code != http.StatusOK {
		t.Fatalf("primera entrada con correo verificado: %q %d", aviso, code)
	}
	identidad, err := base.Consultas.IdentidadPorSujeto(ctx, consultas.IdentidadPorSujetoParams{Proveedor: idp.URL, Sujeto: sujeto})
	if err != nil || identidad.UsuarioID != user.ID {
		t.Fatalf("la identidad no quedó vinculada: %v %v", identidad, err)
	}
	if aviso, code := entrar(personaFalsa{sujeto: sujeto, correo: "cambiado-" + correo}); aviso != "" || code != http.StatusOK {
		t.Fatalf("segunda entrada por el sujeto: %q %d", aviso, code)
	}

	jar, _ := cookiejar.New(nil)
	cliente := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cliente.Get(ts.URL + "/acceso/oidc/entrar")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = cliente.Get(ts.URL + acceso.RutaVueltaOIDC + "?code=cualquiera&state=ajeno")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if destino := resp.Header.Get("Location"); destino != "/?entrada=fallo" {
		t.Fatalf("estado ajeno: %d %q", resp.StatusCode, destino)
	}
}
