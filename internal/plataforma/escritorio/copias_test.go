package escritorio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

func TestLaCopiaAutomaticaGuardaSuContrasenaEnElLlaveroYNoEnLaCarpeta(t *testing.T) {
	keyring.MockInit()
	ruta, carpeta := t.TempDir(), t.TempDir()
	if _, activa, err := LeerCopias(ruta); err != nil || activa {
		t.Fatalf("una instalación nueva ya tiene copia automática: %v %v", activa, err)
	}
	primera, err := ConfigurarCopias(ruta, carpeta, "frase de las copias")
	if err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(filepath.Join(ruta, ficheroCopias))
	if err != nil || strings.Contains(string(datos), "frase de las copias") {
		t.Fatalf("la contraseña quedó en la carpeta de datos o no hay configuración: %v", err)
	}
	if contrasena, err := ContrasenaDeCopias(primera); err != nil || contrasena != "frase de las copias" {
		t.Fatalf("el llavero devolvió %q, %v", contrasena, err)
	}

	segunda, err := ConfigurarCopias(ruta, carpeta, "otra frase distinta")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := keyring.Get(servicioCopias, primera.Llavero); err == nil {
		t.Fatal("al cambiar la contraseña, la anterior sigue en el llavero")
	}
	leida, activa, err := LeerCopias(ruta)
	if err != nil || !activa || leida != segunda {
		t.Fatalf("configuración leída %+v, %v, %v", leida, activa, err)
	}

	if err := DesactivarCopias(ruta); err != nil {
		t.Fatal(err)
	}
	if _, err := keyring.Get(servicioCopias, segunda.Llavero); err == nil {
		t.Fatal("al desactivar, la contraseña sigue en el llavero")
	}
	if _, activa, _ := LeerCopias(ruta); activa {
		t.Fatal("la copia automática sigue activa")
	}
}

func TestLasCopiasNoVanDentroDeLaCarpetaDeDatos(t *testing.T) {
	keyring.MockInit()
	ruta := t.TempDir()
	dentro := filepath.Join(ruta, "copias")
	if err := os.Mkdir(dentro, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, carpeta := range []string{ruta, dentro, "relativa"} {
		if _, err := ConfigurarCopias(ruta, carpeta, "frase de las copias"); err == nil {
			t.Errorf("aceptó %s como carpeta de las copias", carpeta)
		}
	}
}

func TestRestaurarApartaLaInstalacionYSePuedeDevolver(t *testing.T) {
	keyring.MockInit()
	padre := t.TempDir()
	ruta := filepath.Join(padre, "datos")
	if apartada, err := Apartar(ruta, time.Now()); err != nil || apartada != "" {
		t.Fatalf("sin instalación no hay nada que apartar: %q, %v", apartada, err)
	}
	_, reserva, err := AbrirDatos(ruta, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ruta, "kuestor.db"), []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Apartar(ruta, time.Now()); err == nil {
		t.Fatal("apartó una instalación abierta")
	}
	reserva.Close()

	momento := time.Date(2026, 11, 28, 21, 30, 0, 0, time.Local)
	apartada, err := Apartar(ruta, momento)
	if err != nil {
		t.Fatal(err)
	}
	if apartada != ruta+".anterior-20261128-213000" {
		t.Fatalf("apartada en %s", apartada)
	}
	if instalada, _ := Instalada(apartada); !instalada {
		t.Fatal("la instalación apartada perdió su base")
	}

	_, reserva, err = AbrirDatos(ruta, false)
	if err != nil {
		t.Fatal(err)
	}
	referencia, err := os.ReadFile(filepath.Join(ruta, "secretos.id"))
	if err != nil {
		t.Fatal(err)
	}
	reserva.Close()
	if err := Desechar(ruta); err != nil {
		t.Fatal(err)
	}
	if _, err := keyring.Get(servicioSecretos, string(referencia)); err == nil {
		t.Fatal("la clave de la instalación desechada sigue en el llavero")
	}
	if err := Devolver(apartada, ruta); err != nil {
		t.Fatal(err)
	}
	if contenido, err := os.ReadFile(filepath.Join(ruta, "kuestor.db")); err != nil || string(contenido) != "base" {
		t.Fatalf("la instalación devuelta no es la de antes: %q, %v", contenido, err)
	}
}

func TestUnaConfiguracionDanadaNoEscondeLaContrasenaQueQuedaEnElLlavero(t *testing.T) {
	keyring.MockInit()
	ruta, carpeta := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(ruta, ficheroCopias), []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigurarCopias(ruta, carpeta, "frase de las copias"); err == nil || !strings.Contains(err.Error(), servicioCopias) {
		t.Fatalf("reconfigurar sobre una configuración dañada no avisó del llavero: %v", err)
	}
	if _, activa, err := LeerCopias(ruta); err != nil || !activa {
		t.Fatalf("la copia automática no quedó configurada: %v %v", activa, err)
	}
	if err := os.WriteFile(filepath.Join(ruta, ficheroCopias), []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DesactivarCopias(ruta); err == nil || !strings.Contains(err.Error(), servicioCopias) {
		t.Fatalf("desactivar una configuración dañada no avisó del llavero: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ruta, ficheroCopias)); !os.IsNotExist(err) {
		t.Fatalf("la configuración dañada sigue ahí: %v", err)
	}
}
