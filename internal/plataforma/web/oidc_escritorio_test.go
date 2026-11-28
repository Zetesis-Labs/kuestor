package web

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
)

func TestEscritorioRechazaDestinoInvalido(t *testing.T) {
	s := &Servidor{Acceso: &acceso.Servicio{OIDC: &acceso.OIDC{}}, Panel: panelMinimo(t)}
	for _, query := range []string{"puerto=80", "puerto=65536", "puerto=12345&estado=incorrecto&reto=incorrecto"} {
		r := httptest.NewRequest("GET", "/acceso/oidc/escritorio?"+query, nil)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest || w.Header().Get("Location") != "" {
			t.Fatalf("destino inválido: %d", w.Code)
		}
	}
	r := httptest.NewRequest("POST", "/acceso/oidc/escritorio/canjear", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("canje sin origen: %d", w.Code)
	}
}

func TestEntradaEscritorio(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		base, err := bd.AbrirSQLite(context.Background(), filepath.Join(t.TempDir(), "oidc.sqlite"), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer base.Cerrar()
		probarEntradaEscritorio(t, base)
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
		defer base.Cerrar()
		probarEntradaEscritorio(t, base)
	})
}

func probarEntradaEscritorio(t *testing.T, base *bd.BD) {
	ctx := context.Background()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	idp := nuevoProveedorFalso(t)
	var avance atomic.Int64
	acc := &acceso.Servicio{BD: base, OIDC: &acceso.OIDC{Emisor: idp.URL, Cliente: "kuestor"}, Ahora: func() time.Time { return time.Now().Add(time.Duration(avance.Load())) }}
	ts := httptest.NewServer((&Servidor{Acceso: acc, Panel: panelMinimo(t)}).Handler())
	defer ts.Close()
	acc.OIDC.Vuelta = ts.URL + acceso.RutaVueltaOIDC
	user, err := acc.CrearUsuario(ctx, "escritorio-"+strconv.FormatInt(time.Now().UnixNano(), 10)+"@ejemplo.test", "Escritorio", "contraseña-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	persona := personaFalsa{sujeto: "escritorio", correo: user.Correo, correoVerificado: true}
	idp.ser(persona)
	verificador := base64.RawURLEncoding.EncodeToString([]byte("01234567890123456789012345678901"))
	suma := sha256.Sum256([]byte(verificador))
	reto := base64.RawURLEncoding.EncodeToString(suma[:])
	estado := verificador
	nueva := func() *http.Client {
		jar, _ := cookiejar.New(nil)
		return &http.Client{Jar: jar, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if r.URL.Path == "/vuelta" {
				return http.ErrUseLastResponse
			}
			return nil
		}}
	}
	empezar := func(c *http.Client) string {
		t.Helper()
		resp, err := c.Get(ts.URL + "/acceso/oidc/escritorio?" + url.Values{"puerto": {"12345"}, "estado": {estado}, "reto": {reto}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		destino, err := url.Parse(resp.Header.Get("Location"))
		if err != nil || destino.Host != "127.0.0.1:12345" || destino.Query().Get("estado") != estado {
			t.Fatalf("vuelta no correlacionada: %d", resp.StatusCode)
		}
		return destino.RawQuery
	}
	sesion := func(c *http.Client) int {
		t.Helper()
		resp, err := c.Get(ts.URL + "/acceso/sesion")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	canjear := func(c *http.Client, codigo, verificador, origen, media string) int {
		t.Helper()
		cuerpo, _ := json.Marshal(map[string]string{"codigo": codigo, "verificador": verificador})
		r, _ := http.NewRequest("POST", ts.URL+"/acceso/oidc/escritorio/canjear", strings.NewReader(string(cuerpo)))
		r.Header.Set("Origin", origen)
		r.Header.Set("Content-Type", media)
		resp, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusNoContent {
			for _, cookie := range resp.Cookies() {
				if !cookie.HttpOnly {
					t.Fatal("sesión accesible a JavaScript")
				}
			}
		}
		return resp.StatusCode
	}
	t.Run("navegador sin sesión, canje con posesión y un uso", func(t *testing.T) {
		navegador, ventana := nueva(), nueva()
		q, _ := url.ParseQuery(empezar(navegador))
		codigo := q.Get("codigo")
		if !acceso.TokenEscritorioValido(codigo) || sesion(navegador) != 401 {
			t.Fatal("el navegador recibió una sesión o faltó código")
		}
		if got := canjear(ventana, codigo, verificador, "https://ajeno.test", "application/json"); got != 403 {
			t.Fatalf("CSRF: %d", got)
		}
		if got := canjear(ventana, codigo, verificador, ts.URL, "text/plain"); got != 415 {
			t.Fatalf("tipo: %d", got)
		}
		if got := canjear(ventana, codigo, reto, ts.URL, "application/json"); got != 401 {
			t.Fatalf("posesión: %d", got)
		}
		if got := canjear(ventana, codigo, verificador, ts.URL, "application/json"); got != 204 {
			t.Fatalf("canje: %d", got)
		}
		if sesion(ventana) != 200 || sesion(navegador) != 401 {
			t.Fatal("sesión en el agente incorrecto")
		}
		if got := canjear(nueva(), codigo, verificador, ts.URL, "application/json"); got != 401 {
			t.Fatalf("replay: %d", got)
		}
	})
	t.Run("código caducado", func(t *testing.T) {
		q, _ := url.ParseQuery(empezar(nueva()))
		avance.Store(int64(2 * time.Minute))
		defer avance.Store(0)
		if got := canjear(nueva(), q.Get("codigo"), verificador, ts.URL, "application/json"); got != 401 {
			t.Fatalf("caducidad: %d", got)
		}
	})
	t.Run("nonce inválido devuelve error correlacionado", func(t *testing.T) {
		mala := persona
		mala.nonceAjeno = true
		idp.ser(mala)
		defer idp.ser(persona)
		q, _ := url.ParseQuery(empezar(nueva()))
		if q.Get("error") != "fallo" || q.Get("codigo") != "" {
			t.Fatal("nonce inválido autorizado")
		}
	})
	t.Run("cuenta desconocida", func(t *testing.T) {
		idp.ser(personaFalsa{sujeto: "nadie", correo: "nadie@ejemplo.test", correoVerificado: true})
		defer idp.ser(persona)
		q, _ := url.ParseQuery(empezar(nueva()))
		if q.Get("error") != "sin-cuenta" {
			t.Fatal("cuenta desconocida autorizada")
		}
	})
	t.Run("canjes concurrentes solo abren una sesión", func(t *testing.T) {
		q, _ := url.ParseQuery(empezar(nueva()))
		resultados := make(chan int, 8)
		for range 8 {
			go func() { resultados <- canjear(nueva(), q.Get("codigo"), verificador, ts.URL, "application/json") }()
		}
		exitos := 0
		for range 8 {
			got := <-resultados
			if got == 204 {
				exitos++
			} else if got != 401 {
				t.Fatalf("canje concurrente: %d", got)
			}
		}
		if exitos != 1 {
			t.Fatalf("sesiones autorizadas: %d", exitos)
		}
	})
	t.Run("rechazo del proveedor y cookie manipulada", func(t *testing.T) {
		c := nueva()
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		resp, err := c.Get(ts.URL + "/acceso/oidc/escritorio?" + url.Values{"puerto": {"12345"}, "estado": {estado}, "reto": {reto}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		auth, _ := url.Parse(resp.Header.Get("Location"))
		resp.Body.Close()
		vuelta := ts.URL + acceso.RutaVueltaOIDC + "?" + url.Values{"state": {auth.Query().Get("state")}, "error": {"access_denied secreto"}}.Encode()
		resp, err = c.Get(vuelta)
		if err != nil {
			t.Fatal(err)
		}
		destino, _ := url.Parse(resp.Header.Get("Location"))
		resp.Body.Close()
		if destino.Query().Get("error") != "fallo" || destino.Query().Get("estado") != estado || sesion(c) != 401 {
			t.Fatal("cancelación sin correlación segura")
		}
		resp, err = c.Get(vuelta)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 400 || resp.Header.Get("Location") != "" {
			t.Fatal("replay de callback admitido")
		}
		resp, err = c.Get(ts.URL + "/acceso/oidc/escritorio?" + url.Values{"puerto": {"12345"}, "estado": {estado}, "reto": {reto}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		auth, _ = url.Parse(resp.Header.Get("Location"))
		resp.Body.Close()
		u, _ := url.Parse(ts.URL + acceso.RutaVueltaOIDC)
		c.Jar.SetCookies(u, []*http.Cookie{{Name: acceso.NombreCookieOIDC, Value: auth.Query().Get("state") + ".nonce.verificador", Path: "/acceso/oidc/"}})
		resp, err = c.Get(ts.URL + acceso.RutaVueltaOIDC + "?state=" + auth.Query().Get("state"))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 400 || resp.Header.Get("Location") != "" {
			t.Fatal("cookie manipulada admitida")
		}
		resp, err = c.Get(ts.URL + "/acceso/oidc/escritorio?" + url.Values{"puerto": {"12345"}, "estado": {estado}, "reto": {reto}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		auth, _ = url.Parse(resp.Header.Get("Location"))
		resp.Body.Close()
		var original string
		for _, cookie := range c.Jar.Cookies(u) {
			if cookie.Name == acceso.NombreCookieOIDC {
				original = cookie.Value
			}
		}
		if !strings.Contains(original, ".12345.") {
			t.Fatal("la cookie del viaje no lleva el puerto de vuelta")
		}
		c.Jar.SetCookies(u, []*http.Cookie{{Name: acceso.NombreCookieOIDC, Value: strings.Replace(original, ".12345.", ".23456.", 1), Path: "/acceso/oidc/"}})
		resp, err = c.Get(ts.URL + acceso.RutaVueltaOIDC + "?" + url.Values{"state": {auth.Query().Get("state")}, "error": {"access_denied"}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 400 || resp.Header.Get("Location") != "" {
			t.Fatal("se admitió un viaje con el puerto de vuelta cambiado")
		}
	})
	t.Run("intento caducado falla cerrado", func(t *testing.T) {
		c := nueva()
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		resp, err := c.Get(ts.URL + "/acceso/oidc/escritorio?" + url.Values{"puerto": {"12345"}, "estado": {estado}, "reto": {reto}}.Encode())
		if err != nil {
			t.Fatal(err)
		}
		auth := resp.Header.Get("Location")
		resp.Body.Close()
		resp, err = c.Get(auth)
		if err != nil {
			t.Fatal(err)
		}
		vuelta := resp.Header.Get("Location")
		resp.Body.Close()
		avance.Store(int64(11 * time.Minute))
		defer avance.Store(0)
		resp, err = c.Get(vuelta)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 400 || resp.Header.Get("Location") != "" || sesion(c) != 401 {
			t.Fatal("intento caducado no falló cerrado")
		}
	})
}

func TestEscritorioNoSeAgotaConIntentosAnonimos(t *testing.T) {
	idp := nuevoProveedorFalso(t)
	s := &Servidor{Acceso: &acceso.Servicio{OIDC: &acceso.OIDC{Emisor: idp.URL, Cliente: "kuestor", Vuelta: "http://localhost/acceso/oidc/vuelta"}}}
	h := s.Handler()
	token := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for i := range 5000 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/acceso/oidc/escritorio?"+url.Values{"puerto": {"12345"}, "estado": {token}, "reto": {token}}.Encode(), nil))
		if !strings.HasPrefix(w.Header().Get("Location"), idp.URL+"/auth?") {
			t.Fatalf("el intento %d no llegó al proveedor: quien no ha entrado no puede agotar la entrada de los demás", i+1)
		}
	}
}

func TestCanjeEscritorioReconoceOrigenHTTPSDetrasDeProxy(t *testing.T) {
	s := &Servidor{Acceso: &acceso.Servicio{OIDC: &acceso.OIDC{Vuelta: "https://kuestor.ejemplo.test/acceso/oidc/vuelta"}}}
	for _, caso := range []struct {
		origen   string
		esperado int
	}{{"https://kuestor.ejemplo.test", 401}, {"http://kuestor.ejemplo.test", 403}, {"https://ajeno.test", 403}} {
		r := httptest.NewRequest("POST", "http://kuestor.ejemplo.test/acceso/oidc/escritorio/canjear", strings.NewReader(`{"codigo":"invalido","verificador":"invalido"}`))
		r.Header.Set("Origin", caso.origen)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != caso.esperado {
			t.Fatalf("origen %s: %d", caso.origen, w.Code)
		}
	}
}
