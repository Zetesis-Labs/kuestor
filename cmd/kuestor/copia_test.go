package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	copiapkg "github.com/Zetesis-Labs/kuestor/internal/plataforma/copia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
)

const fraseDePrueba = "frase de la copia de prueba"

func conEntrada(t *testing.T, texto string, accion func()) {
	t.Helper()
	lector, escritor, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := escritor.WriteString(texto + "\n"); err != nil {
		t.Fatal(err)
	}
	escritor.Close()
	anterior := os.Stdin
	os.Stdin = lector
	defer func() {
		os.Stdin = anterior
		lector.Close()
	}()
	accion()
}

func instalacionConObligado(t *testing.T, ruta, nif string) {
	t.Helper()
	instalacionConDocumento(t, ruta, nif, nil)
}

func instalacionConDocumento(t *testing.T, ruta, nif string, documento []byte) {
	t.Helper()
	cfg, reserva, err := escritorio.AbrirDatos(ruta, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reserva.Close()
	p, err := abrirConError(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.bd.Cerrar()
	obligado, err := p.bd.Consultas.CrearObligado(context.Background(), consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: nif,
		Nombre: "Prueba"})
	if err != nil {
		t.Fatal(err)
	}
	if documento == nil {
		return
	}
	suma := sha256.Sum256(documento)
	huella := hex.EncodeToString(suma[:])
	clave := obligado.ID.String() + "/" + huella
	if err := p.instancia.Objetos.Guardar(context.Background(), clave, bytes.NewReader(documento), int64(len(documento)), "application/pdf"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.bd.Consultas.GuardarFichero(context.Background(), consultas.GuardarFicheroParams{ID: bd.NuevoID(), ObligadoID: obligado.ID,
		Ruta: "originales/grande.pdf", Clase: "original", Sha256: huella, Bytes: int64(len(documento)), Tipo: "application/pdf", ClaveObjeto: clave}); err != nil {
		t.Fatal(err)
	}
}

func nifsDe(t *testing.T, ruta string) []string {
	t.Helper()
	p, reserva, err := abrirEscritorioInstalado(context.Background(), ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer reserva.Close()
	defer p.bd.Cerrar()
	obligados, err := p.bd.Consultas.ListarObligados(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var nifs []string
	for _, o := range obligados {
		nifs = append(nifs, o.Nif)
	}
	return nifs
}

func copiaDeEscritorio(t *testing.T, nif string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "origen")
	documento := make([]byte, 300<<10)
	if _, err := rand.Read(documento); err != nil {
		t.Fatal(err)
	}
	instalacionConDocumento(t, ruta, nif, documento)
	fichero := filepath.Join(t.TempDir(), "copia.age")
	conEntrada(t, fraseDePrueba, func() {
		if _, err := crearEnEscritorio(context.Background(), ruta, fichero); err != nil {
			t.Fatal(err)
		}
	})
	return fichero
}

func TestRestaurarEnElEscritorioApartaLaInstalacionAnteriorSinBorrarla(t *testing.T) {
	keyring.MockInit()
	copia := copiaDeEscritorio(t, "00000000T")
	ruta := filepath.Join(t.TempDir(), "datos")
	instalacionConObligado(t, ruta, "12345678Z")
	carpetaCopias := t.TempDir()
	anterior, err := escritorio.ConfigurarCopias(ruta, carpetaCopias, fraseDePrueba)
	if err != nil {
		t.Fatal(err)
	}

	var restaurada copiaRestaurada
	conEntrada(t, fraseDePrueba, func() {
		var err error
		if restaurada, err = restaurarEnEscritorio(context.Background(), ruta, copia, true); err != nil {
			t.Fatal(err)
		}
	})
	if nifs := nifsDe(t, ruta); len(nifs) != 1 || nifs[0] != "00000000T" {
		t.Fatalf("la instalación restaurada tiene %v", nifs)
	}
	if restaurada.Apartada == "" || restaurada.Obligados != 1 || restaurada.Aviso != "" {
		t.Fatalf("resultado inesperado: %+v", restaurada)
	}
	if nifs := nifsDe(t, restaurada.Apartada); len(nifs) != 1 || nifs[0] != "12345678Z" {
		t.Fatalf("la instalación apartada tiene %v", nifs)
	}
	if _, err := os.Stat(filepath.Join(ruta, "llavero.id")); err != nil {
		t.Fatalf("la instalación restaurada no quedó cifrada: %v", err)
	}
	copias, activa, err := escritorio.LeerCopias(ruta)
	if err != nil || !activa || copias.Carpeta != carpetaCopias || copias.Llavero == anterior.Llavero {
		t.Fatalf("la copia automática no pasó a la instalación restaurada con su propia entrada del llavero: %+v %v %v", copias, activa, err)
	}
	for _, c := range []escritorio.Copias{anterior, copias} {
		if contrasena, err := escritorio.ContrasenaDeCopias(c); err != nil || contrasena != fraseDePrueba {
			t.Fatalf("la contraseña de %s no está en el llavero: %v", c.Llavero, err)
		}
	}
}

func TestUnaRestauracionFallidaDevuelveLaInstalacionAnterior(t *testing.T) {
	keyring.MockInit()
	copia := copiaDeEscritorio(t, "00000000T")
	ruta := filepath.Join(t.TempDir(), "datos")
	instalacionConObligado(t, ruta, "12345678Z")

	conEntrada(t, "otra frase cualquiera", func() {
		if _, err := restaurarEnEscritorio(context.Background(), ruta, copia, false); err == nil || !strings.Contains(err.Error(), "contraseña") {
			t.Fatalf("esperaba el fallo de la contraseña, llegó %v", err)
		}
	})
	hermanas, _ := filepath.Glob(ruta + ".anterior-*")
	if len(hermanas) != 0 {
		t.Fatalf("con la contraseña mala se apartó la instalación: %v", hermanas)
	}

	datos, err := os.ReadFile(copia)
	if err != nil {
		t.Fatal(err)
	}
	cortada := filepath.Join(t.TempDir(), "cortada.age")
	if err := os.WriteFile(cortada, datos[:len(datos)-40], 0o600); err != nil {
		t.Fatal(err)
	}
	abierta, err := os.Open(cortada)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := copiapkg.Comprobar(abierta, fraseDePrueba); err != nil {
		t.Fatalf("la copia cortada tiene que pasar la comprobación inicial para probar la vuelta atrás: %v", err)
	}
	abierta.Close()
	conEntrada(t, fraseDePrueba, func() {
		if _, err := restaurarEnEscritorio(context.Background(), ruta, cortada, false); err == nil {
			t.Fatal("restauró una copia cortada")
		}
	})
	if nifs := nifsDe(t, ruta); len(nifs) != 1 || nifs[0] != "12345678Z" {
		t.Fatalf("tras el fallo, la instalación tiene %v", nifs)
	}
	if hermanas, _ := filepath.Glob(ruta + ".anterior-*"); len(hermanas) != 0 {
		t.Fatalf("tras el fallo quedó una instalación apartada: %v", hermanas)
	}
}

func TestLaCopiaAutomaticaSeHaceUnaVezAlDiaYAnotaSusFallos(t *testing.T) {
	keyring.MockInit()
	ruta := filepath.Join(t.TempDir(), "datos")
	instalacionConObligado(t, ruta, "00000000T")
	if resultado, err := copiaAutomatica(context.Background(), ruta, time.Now()); err != nil || resultado.Hecha {
		t.Fatalf("sin configurar no debe copiar: %+v %v", resultado, err)
	}
	carpeta := t.TempDir()
	if _, err := escritorio.ConfigurarCopias(ruta, carpeta, fraseDePrueba); err != nil {
		t.Fatal(err)
	}
	dia := time.Date(2026, 11, 20, 18, 0, 0, 0, time.Local)
	for i := range 7 {
		resultado, err := copiaAutomatica(context.Background(), ruta, dia.AddDate(0, 0, i))
		if err != nil || !resultado.Hecha || resultado.Aviso != "" {
			t.Fatalf("día %d: %+v %v", i, resultado, err)
		}
	}
	if resultado, err := copiaAutomatica(context.Background(), ruta, dia.AddDate(0, 0, 6).Add(time.Hour)); err != nil || resultado.Hecha {
		t.Fatalf("una segunda copia el mismo día: %+v %v", resultado, err)
	}
	hechas, _ := filepath.Glob(filepath.Join(carpeta, "kuestor-automatica-*.age"))
	if len(hechas) != 5 || filepath.Base(hechas[0]) != "kuestor-automatica-20261122-180000.age" {
		t.Fatalf("se conservan %v", hechas)
	}

	if err := os.RemoveAll(carpeta); err != nil {
		t.Fatal(err)
	}
	if _, err := copiaAutomatica(context.Background(), ruta, dia.AddDate(0, 0, 7)); err == nil {
		t.Fatal("copió sin carpeta")
	}
	copias, _, err := escritorio.LeerCopias(ruta)
	if err != nil || copias.Fallo == "" || copias.FalloEl == "" {
		t.Fatalf("el fallo no quedó anotado: %+v %v", copias, err)
	}
}

func TestLaVentanaAnotaElFalloDeUnaCopiaAutomaticaQueNoLlegoAHacerse(t *testing.T) {
	keyring.MockInit()
	ruta := filepath.Join(t.TempDir(), "datos")
	instalacionConObligado(t, ruta, "00000000T")
	if _, err := escritorio.ConfigurarCopias(ruta, t.TempDir(), fraseDePrueba); err != nil {
		t.Fatal(err)
	}
	var estado estadoCopias
	conEntrada(t, "la copia no terminó en 30 minutos y se detuvo", func() {
		var err error
		if estado, err = anotarFalloEnEscritorio(ruta, time.Now()); err != nil {
			t.Fatal(err)
		}
	})
	if estado.Automatica == nil || estado.Automatica.Fallo != "la copia no terminó en 30 minutos y se detuvo" || estado.Automatica.FalloEl == "" {
		t.Fatalf("el fallo no quedó para la primera pantalla: %+v", estado.Automatica)
	}
}
