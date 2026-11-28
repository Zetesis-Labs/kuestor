package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/zalando/go-keyring"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServidorControladoPorLaVentana(t *testing.T) {
	const idPrueba = "184d106d-51dc-4414-9e0b-d296260d3670"
	if os.Getenv("KUESTOR_PRUEBA_PROCESO_LOCAL") == "1" {
		keyring.MockInit()
		if err := keyring.Set("Kuestor · secretos locales", idPrueba, base64.StdEncoding.EncodeToString(make([]byte, 32))); err != nil {
			t.Fatal(err)
		}
		servirProducto([]string{"-escritorio"})
		return
	}

	datos, panel := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(datos, "secretos.id"), []byte(idPrueba), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(panel, "index.html"), []byte("Panel"), 0o600); err != nil {
		t.Fatal(err)
	}
	abrir := func() (*url.URL, func()) {
		t.Helper()
		ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
		t.Cleanup(cancelar)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestServidorControladoPorLaVentana$")
		cmd.Env = append(os.Environ(), "KUESTOR_PRUEBA_PROCESO_LOCAL=1", "KUESTOR_DATOS_ESCRITORIO="+datos, "KUESTOR_PANEL="+panel)
		cmd.Stderr = os.Stderr
		control, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		respuesta, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cerrado := false
		cerrar := func() {
			t.Helper()
			if cerrado {
				return
			}
			cerrado = true
			control.Close()
			if err := cmd.Wait(); err != nil {
				t.Errorf("al cerrar la ventana: %v", err)
			}
			cancelar()
		}
		t.Cleanup(cerrar)
		linea, err := bufio.NewReader(respuesta).ReadString('\n')
		if err != nil {
			t.Fatalf("el servidor local no anunció la dirección: %v", err)
		}
		destino, err := url.Parse(strings.TrimSpace(linea))
		if err != nil || destino.Hostname() != "127.0.0.1" || destino.Scheme != "http" || destino.Port() == "" {
			t.Fatal("dirección de arranque inesperada")
		}
		return destino, cerrar
	}
	cliente := http.Client{Timeout: 5 * time.Second}
	post := func(servidor *url.URL, ruta string, datos map[string]string, esperado int) *http.Response {
		t.Helper()
		cuerpo, err := json.Marshal(datos)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest("POST", servidor.ResolveReference(&url.URL{Path: ruta}).String(), strings.NewReader(string(cuerpo)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Archivo-Panel", "1")
		req.Header.Set("Content-Type", "application/json")
		resp, err := cliente.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		if resp.StatusCode != esperado {
			texto, _ := io.ReadAll(resp.Body)
			t.Fatalf("%s: HTTP %d, esperaba %d: %s", ruta, resp.StatusCode, esperado, texto)
		}
		return resp
	}

	servidor, cerrar := abrir()
	token, existe := strings.CutPrefix(servidor.Fragment, "alta-local=")
	if !existe || len(token) != 43 {
		t.Fatal("falta el vale de alta inicial")
	}
	alta := map[string]string{"nif": "T00000001", "nombre": "Persona de prueba", "correo": "titular@example.test", "contrasena": "clave-de-pruebas"}
	post(servidor, "/acceso/alta-local", alta, http.StatusForbidden)
	alta["token"] = token
	post(servidor, "/acceso/alta-local", alta, http.StatusNoContent)
	post(servidor, "/acceso/alta-local", alta, http.StatusConflict)
	cerrar()
	servidor, cerrar = abrir()
	if servidor.Fragment != "" {
		t.Fatal("vuelve a pedir alta después de reiniciar")
	}
	resp := post(servidor, "/acceso/entrar", alta, http.StatusOK)
	var sesion struct {
		Obligados []struct{ NIF, Rol string }
	}
	if err := json.NewDecoder(resp.Body).Decode(&sesion); err != nil || len(sesion.Obligados) != 1 || sesion.Obligados[0].NIF != alta["nif"] || sesion.Obligados[0].Rol != "titular" {
		t.Fatal("la cuenta reabierta no conserva su obligado y rol", err)
	}
	cerrar()
}
