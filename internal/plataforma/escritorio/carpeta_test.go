package escritorio

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestSoloUnProcesoPorInstanciaYLaClavePersiste(t *testing.T) {
	keyring.MockInit()
	ruta, panel := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(panel, "index.html"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, f, err := Abrir(ruta, panel, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, otro, err := Abrir(ruta, panel, false); err == nil {
		otro.Close()
		t.Fatal("dos procesos pueden abrir la misma instancia")
	}
	f.Close()
	reabierta, f, err := Abrir(ruta, panel, false)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if !bytes.Equal(cfg.ClaveSecretos, reabierta.ClaveSecretos) || len(cfg.ClaveSecretos) != 32 {
		t.Fatal("la clave no persiste")
	}
	if err := os.WriteFile(cfg.SQLite, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(ruta, "secretos.id")); err != nil {
		t.Fatal(err)
	}
	if _, f, err := Abrir(ruta, panel, false); err == nil {
		f.Close()
		t.Fatal("se sustituyó la clave perdida de una base existente")
	}
}

func TestLaClaveDeLaBaseSeRecuperaDelLlavero(t *testing.T) {
	keyring.MockInit()
	ruta := t.TempDir()
	base := filepath.Join(ruta, "kuestor.db")
	clave, err := claveDeBase(ruta, base, true)
	if err != nil || len(clave) != 32 {
		t.Fatalf("crear clave de base: %v", err)
	}
	if err := os.WriteFile(base, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	recuperada, err := claveDeBase(ruta, base, false)
	if err != nil || !bytes.Equal(clave, recuperada) {
		t.Fatalf("recuperar clave en otro arranque: %v", err)
	}
	keyring.MockInit()
	if _, err := claveDeBase(ruta, base, true); err == nil {
		t.Fatal("se reemplazó la clave perdida de la base cifrada")
	}
}

func TestUnaInstalacionUsadaSinBaseNoEmpiezaDeCero(t *testing.T) {
	keyring.MockInit()
	ruta, panel := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(panel, "index.html"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, f, err := Abrir(ruta, panel, false)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	documento := filepath.Join(cfg.ObjetosCarpeta, "obligado", "factura")
	if err := os.MkdirAll(filepath.Dir(documento), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(documento, []byte("pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, otro, err := Abrir(ruta, panel, false); err == nil {
		otro.Close()
		t.Fatal("con documentos y sin kuestor.db se abrió una instancia nueva")
	} else if !strings.Contains(err.Error(), "kuestor.db") {
		t.Fatalf("el fallo no nombra la base que falta: %v", err)
	}
}
