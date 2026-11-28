package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/copia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

type clientePanel struct {
	t    *testing.T
	base string
	http *http.Client
}

func entrarEnPanel(t *testing.T, base, correo string) *clientePanel {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &clientePanel{t: t, base: base, http: &http.Client{Jar: jar}}
	if code, body := c.pedir(http.MethodPost, "/acceso/entrar", `{"correo":"`+correo+`","contrasena":"contraseña-de-prueba"}`, true); code != http.StatusOK {
		t.Fatalf("entrar %s: %d %s", correo, code, body)
	}
	return c
}

func (c *clientePanel) pedir(metodo, ruta, cuerpo string, desdePanel bool) (int, []byte) {
	c.t.Helper()
	req, err := http.NewRequest(metodo, c.base+ruta, strings.NewReader(cuerpo))
	if err != nil {
		c.t.Fatal(err)
	}
	if desdePanel {
		req.Header.Set("X-Archivo-Panel", "1")
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func (c *clientePanel) preparar(contrasena string) string {
	c.t.Helper()
	code, body := c.pedir(http.MethodPost, "/copia/preparar", `{"contrasena":"`+contrasena+`"}`, true)
	if code != http.StatusOK {
		c.t.Fatalf("preparar la copia: %d %s", code, body)
	}
	var respuesta struct {
		Descarga string `json:"descarga"`
	}
	if err := json.Unmarshal(body, &respuesta); err != nil || !strings.HasPrefix(respuesta.Descarga, "/copia/bajar/") {
		c.t.Fatalf("respuesta de preparar: %s (%v)", body, err)
	}
	return respuesta.Descarga
}

type instalacionWeb struct {
	servidor *Servidor
	url      string
	registro *registroSeguro
	almacen  objetos.Almacen
	primero  consultas.Obligado
	segundo  consultas.Obligado
}

func instalacionConDosObligados(t *testing.T) instalacionWeb {
	t.Helper()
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
	primero, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "00000000T", Nombre: "Primera"})
	if err != nil {
		t.Fatal(err)
	}
	segundo, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "12345678Z", Nombre: "Segundo"})
	if err != nil {
		t.Fatal(err)
	}
	for correo, obligados := range map[string][]consultas.Obligado{"titular@example.com": {primero}, "otra@example.com": {primero, segundo}} {
		usuario, err := acc.CrearUsuario(ctx, correo, "", "contraseña-de-prueba")
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range obligados {
			if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: o.ID, Rol: "titular"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	registro := &registroSeguro{}
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: t.TempDir(), Panel: t.TempDir(), Registro: log.New(registro, "", 0)}
	ts := httptest.NewServer(servidor.Handler())
	t.Cleanup(ts.Close)
	return instalacionWeb{servidor: servidor, url: ts.URL, registro: registro, almacen: almacen, primero: primero, segundo: segundo}
}

func TestSoloQuienEsTitularDeTodoDescargaLaCopiaDesdeElPanel(t *testing.T) {
	inst := instalacionConDosObligados(t)
	titular := entrarEnPanel(t, inst.url, "titular@example.com")
	if code, body := titular.pedir(http.MethodGet, "/copia", "", false); code != http.StatusOK || !strings.Contains(string(body), `"disponible":false`) ||
		!strings.Contains(string(body), "kuestor copia crear") {
		t.Fatalf("quien no es titular de todo ve la copia disponible: %d %s", code, body)
	}
	if code, body := titular.pedir(http.MethodPost, "/copia/preparar", `{"contrasena":"una frase larga de prueba"}`, true); code != http.StatusForbidden {
		t.Fatalf("quien no es titular de todo pudo pedir la copia: %d %s", code, body)
	}

	otra := entrarEnPanel(t, inst.url, "otra@example.com")
	if code, body := otra.pedir(http.MethodGet, "/copia", "", false); code != http.StatusOK || !strings.Contains(string(body), `"disponible":true`) {
		t.Fatalf("la titular de todo no ve la copia: %d %s", code, body)
	}
	if code, _ := otra.pedir(http.MethodPost, "/copia/preparar", `{"contrasena":"una frase larga de prueba"}`, false); code != http.StatusForbidden {
		t.Fatalf("la copia se pide sin la cabecera del panel: %d", code)
	}
	if code, body := otra.pedir(http.MethodPost, "/copia/preparar", `{"contrasena":"corta"}`, true); code != http.StatusBadRequest {
		t.Fatalf("aceptó una contraseña corta: %d %s", code, body)
	}

	descarga := otra.preparar("una frase larga de prueba")
	if code, _ := titular.pedir(http.MethodGet, descarga, "", false); code != http.StatusNotFound {
		t.Fatalf("otro usuario usó la descarga ajena: %d", code)
	}
	descarga = otra.preparar("una frase larga de prueba")
	resp, err := otra.http.Get(inst.url + descarga)
	if err != nil {
		t.Fatal(err)
	}
	fichero, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Disposition"), `attachment; filename="kuestor-`) {
		t.Fatalf("descarga: %d %v %v", resp.StatusCode, resp.Header, err)
	}
	if code, _ := otra.pedir(http.MethodGet, descarga, "", false); code != http.StatusNotFound {
		t.Fatalf("la descarga se pudo usar dos veces: %d", code)
	}

	ctx := context.Background()
	destino, err := bd.AbrirSQLite(ctx, filepath.Join(t.TempDir(), "destino.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer destino.Cerrar()
	if err := destino.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.AbrirCarpeta(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	manifiesto, err := copia.Restaurar(ctx, copia.Instalacion{BD: destino, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{9}, 32)},
		bytes.NewReader(fichero), "una frase larga de prueba")
	if err != nil {
		t.Fatal(err)
	}
	if manifiesto.Origen != copia.OrigenServidor || manifiesto.Tablas["obligado"] != 2 || manifiesto.Tablas["usuario"] != 2 || manifiesto.Objetos == 0 {
		t.Fatalf("la copia descargada no lleva la instalación: %+v", manifiesto)
	}
	if !strings.Contains(inst.registro.String(), "copia descargada por otra@example.com") {
		t.Fatalf("la descarga no quedó en el registro: %s", inst.registro.String())
	}
}

func TestUnaCopiaQueFallaNoSeDescargaComoBuena(t *testing.T) {
	for nombre, grande := range map[string]bool{"antes de mandar nada": false, "a medias": true} {
		t.Run(nombre, func(t *testing.T) {
			inst := instalacionConDosObligados(t)
			ctx := context.Background()
			if grande {
				local := filepath.Join(t.TempDir(), "grande.pdf")
				contenido := make([]byte, 300<<10)
				if _, err := rand.Read(contenido); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(local, contenido, 0o600); err != nil {
					t.Fatal(err)
				}
				if _, err := inst.servidor.Instancia.Subir(ctx, inst.primero.ID, local, "originales/grande.pdf"); err != nil {
					t.Fatal(err)
				}
			}
			ficheros, err := inst.servidor.Instancia.BD.Consultas.FicherosDeObligado(ctx, inst.segundo.ID)
			if err != nil || len(ficheros) == 0 {
				t.Fatalf("el obligado nuevo no tiene árbol mínimo: %v", err)
			}
			if err := inst.almacen.Guardar(ctx, ficheros[0].ClaveObjeto, strings.NewReader("alterado"), 8, ""); err != nil {
				t.Fatal(err)
			}
			otra := entrarEnPanel(t, inst.url, "otra@example.com")
			resp, err := otra.http.Get(inst.url + otra.preparar("una frase larga de prueba"))
			if err != nil {
				t.Fatal(err)
			}
			_, err = io.ReadAll(resp.Body)
			resp.Body.Close()
			if grande && err == nil {
				t.Fatalf("la descarga cortada terminó como si estuviera completa (%d)", resp.StatusCode)
			}
			if !grande && resp.StatusCode != http.StatusInternalServerError {
				t.Fatalf("una copia que falla antes de mandar nada respondió %d", resp.StatusCode)
			}
			if !strings.Contains(inst.registro.String(), "no coincide con lo registrado") {
				t.Fatalf("el fallo no quedó en el registro: %s", inst.registro.String())
			}
		})
	}
}

func TestEnElEscritorioLaCopiaNoSeDescargaDesdeElPanel(t *testing.T) {
	inst := instalacionConDosObligados(t)
	inst.servidor.Escritorio = true
	otra := entrarEnPanel(t, inst.url, "otra@example.com")
	if code, body := otra.pedir(http.MethodGet, "/copia", "", false); code != http.StatusOK || !strings.Contains(string(body), "pantalla de inicio") {
		t.Fatalf("en el escritorio el panel ofrece la copia: %d %s", code, body)
	}
}

func TestLaDescargaVuelveAComprobarQuienEsTitularYTieneTope(t *testing.T) {
	inst := instalacionConDosObligados(t)
	otra := entrarEnPanel(t, inst.url, "otra@example.com")
	descarga := otra.preparar("una frase larga de prueba")
	if _, err := inst.servidor.Instancia.CrearObligado(context.Background(), instancia.Alta{NIF: "B00000000", Nombre: "Tercero"}); err != nil {
		t.Fatal(err)
	}
	if code, body := otra.pedir(http.MethodGet, descarga, "", false); code != http.StatusForbidden || !strings.Contains(string(body), "titular de todos") {
		t.Fatalf("la descarga no volvió a comprobar la titularidad: %d %s", code, body)
	}
	if code, _ := otra.pedir(http.MethodGet, descarga, "", false); code != http.StatusNotFound {
		t.Fatalf("la descarga rechazada se pudo volver a usar: %d", code)
	}

	unica := instalacionConDosObligados(t)
	titular := entrarEnPanel(t, unica.url, "otra@example.com")
	for range maximoDescargas {
		titular.preparar("una frase larga de prueba")
	}
	if code, _ := titular.pedir(http.MethodPost, "/copia/preparar", `{"contrasena":"una frase larga de prueba"}`, true); code != http.StatusTooManyRequests {
		t.Fatalf("pasado el tope de descargas pendientes respondió %d", code)
	}
	unica.servidor.Ahora = func() time.Time { return time.Now().Add(2 * duracionDescarga) }
	titular.preparar("una frase larga de prueba")
	if code, _ := titular.pedir(http.MethodGet, "/copia", "", false); code != http.StatusOK {
		t.Fatalf("GET /copia: %d", code)
	}
	anonimo := &clientePanel{t: t, base: unica.url, http: http.DefaultClient}
	if code, _ := anonimo.pedir(http.MethodGet, "/copia", "", false); code != http.StatusUnauthorized {
		t.Fatalf("sin sesión, GET /copia respondió %d", code)
	}
}
