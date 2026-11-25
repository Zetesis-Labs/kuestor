package soporteiva

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBFADATJavaSeLeeYReproduceByteAByte(t *testing.T) {
	for _, modelo := range []string{"303", "390"} {
		t.Run(modelo, func(t *testing.T) {
			original, err := os.ReadFile(filepath.Join("testdata", "bfadat"+modelo+"-sintetico.txt"))
			if err != nil {
				t.Fatal(err)
			}
			documento, err := Leer(original)
			if err != nil {
				t.Fatal(err)
			}
			if len(documento.Registros) < 10 || documento.Registros[0].Tipo != "R01" || documento.Registros[2].Tipo != "R05" {
				t.Fatalf("estructura de %s: %+v", modelo, documento.Registros)
			}
			if nif, ok := documento.Registros[2].Campo("NIF"); !ok || nif.Texto != "00000000T" {
				t.Fatalf("NIF sintético de %s: %+v", modelo, nif)
			}
			esperado := int64(1000)
			if modelo == "303" {
				esperado = 735000
			}
			if importe, ok := documento.Importe("24"); !ok || importe != esperado {
				t.Fatalf("partida 24 de %s: %d, %v", modelo, importe, ok)
			}
			partidas, err := documento.Partidas()
			if err != nil {
				t.Fatal(err)
			}
			if partidas.Importes["24"] != esperado {
				t.Fatalf("importe 24 del esquema %s: %d", modelo, partidas.Importes["24"])
			}
			if modelo == "390" && (partidas.Porcentajes["88"] != 100000 || !partidas.Marcas["3"]) {
				t.Fatalf("porcentaje y marca 390: %+v", partidas)
			}
			generado, err := Generar(documento)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(generado, original) {
				t.Fatalf("BFADAT %s difiere: %d frente a %d bytes", modelo, len(generado), len(original))
			}
		})
	}
}

func TestBFADATRechazaLongitudRegistroYNumeroMalformado(t *testing.T) {
	original, err := os.ReadFile(filepath.Join("testdata", "bfadat390-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, muestra := range [][]byte{
		bytes.Replace(original, []byte("R01390"), []byte("R01"), 1),
		bytes.Replace(original, []byte("P00IM0024+000000000001000"), []byte("P00IM0024+00000000000X000"), 1),
	} {
		if _, err := Leer(muestra); err == nil {
			t.Fatal("se aceptó BFADAT malformado")
		}
	}
}

func TestBFADATConCuentaRA3ConservaTodosLosCampos(t *testing.T) {
	original, err := os.ReadFile(filepath.Join("testdata", "bfadat390-domiciliacion.txt"))
	if err != nil {
		t.Fatal(err)
	}
	documento, err := Leer(original)
	if err != nil {
		t.Fatal(err)
	}
	encontrado := false
	for _, registro := range documento.Registros {
		if registro.Tipo == "RA3" {
			encontrado = true
			if campo, ok := registro.Campo("IBAN_PAIS"); !ok || campo.Texto != "ES" {
				t.Fatalf("país RA3 inesperado: %+v", campo)
			}
		}
	}
	if !encontrado {
		t.Fatal("no se leyó RA3")
	}
	generado, err := Generar(documento)
	if err != nil || !bytes.Equal(generado, original) {
		t.Fatalf("RA3 no reproduce BFADAT: %v", err)
	}
}

func TestBFADATRechazaControlesC1EnTextos(t *testing.T) {
	original, err := os.ReadFile(filepath.Join("testdata", "bfadat390-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	documento, err := Leer(original)
	if err != nil {
		t.Fatal(err)
	}
	nombre, ok := documento.Registros[2].Campo("NOMBRE")
	if !ok || nombre.Texto == "" {
		t.Fatalf("NOMBRE de R05: %+v", nombre)
	}
	inicio := bytes.Index(original, []byte("R05"))
	posicion := inicio + bytes.Index(original[inicio:], []byte(nombre.Texto))
	if inicio < 0 || posicion < inicio {
		t.Fatal("no se localiza NOMBRE en R05")
	}
	for _, control := range []byte{0x85, 0x9f, 0x7f} {
		alterado := bytes.Clone(original)
		alterado[posicion] = control
		if _, err := Leer(alterado); err == nil {
			t.Fatalf("Leer aceptó el byte 0x%02X en NOMBRE", control)
		}
		if err := documento.Registros[2].FijarTexto("NOMBRE", string(rune(control))+nombre.Texto[1:]); err != nil {
			t.Fatal(err)
		}
		if _, err := Generar(documento); err == nil {
			t.Fatalf("Generar aceptó U+%04X en NOMBRE", control)
		}
	}
}
