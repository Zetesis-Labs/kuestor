package modelo303

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestSede303LeeYReproduceEjemploOficial(t *testing.T) {
	original, err := os.ReadFile("testdata/sede/modelo303-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	huella := sha256.Sum256(original)
	if hex.EncodeToString(huella[:]) != "cd74ae4aab735453a5725fb05fbd6e3bebd5b101eedc576d0caa063602ab47d3" {
		t.Fatal("el ejemplo oficial cambió")
	}
	documento, err := LeerSede(original)
	if err != nil {
		t.Fatal(err)
	}
	if documento.Ejercicio != 2022 || documento.Periodo != "E" || len(documento.Partidas) != 35 {
		t.Fatalf("cabecera o partidas: %+v", documento)
	}
	if documento.Partidas[1].Codigo != "0007" || documento.Partidas[1].Importe != 20000000 {
		t.Fatalf("partida oficial 0007: %+v", documento.Partidas[1])
	}
	generado, err := GenerarSede(documento)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generado, original) {
		t.Fatalf("TXT oficial 303 difiere: %d frente a %d bytes", len(generado), len(original))
	}
}

func TestSede303RechazaControlesEnTexto(t *testing.T) {
	for _, control := range []byte{'\r', '\n', 0, 0x1f, 0x7f} {
		d := DocumentoSede{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "ANA" + string(control) + "PRUEBA"}}
		if _, err := GenerarSede(d); err == nil {
			t.Fatalf("aceptó control 0x%02x en nombre", control)
		}
	}
	original, err := os.ReadFile("testdata/sede/modelo303-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	alterado := bytes.Clone(original)
	inicio := bytes.Index(alterado, []byte("R05"))
	if inicio < 0 {
		t.Fatal("ejemplo sin R05")
	}
	alterado[inicio+12] = 0
	if _, err := LeerSede(alterado); err == nil {
		t.Fatal("aceptó NUL en nombre del TXT")
	}
}

func TestSede303RechazaRegistroTruncadoYSignoInvalido(t *testing.T) {
	original, err := os.ReadFile("testdata/sede/modelo303-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerSede(bytes.Replace(original, []byte("P00IM0007+000000020000000"), []byte("P00IM0007+00000002000000"), 1)); err == nil {
		t.Fatal("aceptó importe truncado")
	}
	if _, err := LeerSede(bytes.Replace(original, []byte("P00IM0007+"), []byte("P00IM0007?"), 1)); err == nil {
		t.Fatal("aceptó signo inválido")
	}
}

func TestSede303AdaptacionSinteticaEsExplicita(t *testing.T) {
	original, err := os.ReadFile("testdata/sede/modelo303-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	documento, err := LeerSede(original)
	if err != nil {
		t.Fatal(err)
	}
	documento.Ejercicio = 2026
	documento.Periodo = "2"
	documento.Declarante = Declarante{NIF: "00000000T", Nombre: "PRUEBA PRUEBA PRUEBA"}
	generado, err := GenerarSede(documento)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(generado, []byte("R0130320262")) {
		t.Fatalf("cabecera adaptada: %q", generado[:11])
	}
	if bytes.Equal(generado, original) {
		t.Fatal("la adaptación debe cambiar el fichero")
	}
	releido, err := LeerSede(generado)
	if err != nil {
		t.Fatal(err)
	}
	if releido.Ejercicio != 2026 || releido.Periodo != "2" || releido.Declarante.NIF != "00000000T" {
		t.Fatalf("adaptación perdida: %+v", releido)
	}
}
