package modelo390

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestSede390LeeYReproduceEjemploOficial(t *testing.T) {
	original, err := os.ReadFile("testdata/sede/modelo390-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	huella := sha256.Sum256(original)
	if hex.EncodeToString(huella[:]) != "69e7bdf617baa76dd287f7691a4ed254df7a406573bb666f870b8a0c62364829" {
		t.Fatal("el ejemplo oficial cambió")
	}
	documento, err := LeerSede(original)
	if err != nil {
		t.Fatal(err)
	}
	if documento.Ejercicio != 2022 || documento.Periodo != "0" || len(documento.Partidas) != 114 || len(documento.Facturas) != 2 || len(documento.Prorratas) != 1 {
		t.Fatalf("cabecera o registros: %+v", documento)
	}
	if documento.Partidas[90].Codigo != "0195" || documento.Partidas[90].Tipo != "P3" || documento.Partidas[90].PorcentajeMilesimas != 100000 {
		t.Fatalf("partida P3 oficial: %+v", documento.Partidas[90])
	}
	generado, err := GenerarSede(documento)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generado, original) {
		t.Fatalf("TXT oficial 390 difiere: %d frente a %d bytes", len(generado), len(original))
	}
}

func TestSede390RechazaControlesEnTexto(t *testing.T) {
	for _, control := range []byte{'\r', '\n', 0, 0x1f, 0x7f} {
		d := DocumentoSede{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T", Nombre: "ANA" + string(control) + "PRUEBA"}}
		if _, err := GenerarSede(d); err == nil {
			t.Fatalf("aceptó control 0x%02x en nombre", control)
		}
	}
	original, err := os.ReadFile("testdata/sede/modelo390-oficial-2022.txt")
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

func TestSede390RechazaRegistroDesconocidoYDesbordamiento(t *testing.T) {
	original, err := os.ReadFile("testdata/sede/modelo390-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerSede(bytes.Replace(original, []byte("F01E"), []byte("X01E"), 1)); err == nil {
		t.Fatal("aceptó registro desconocido")
	}
	if _, err := GenerarSede(DocumentoSede{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA PRUEBA PRUEBA"}, Partidas: []PartidaSede{{Tipo: "IM", Codigo: "0001", Importe: 1000000000000000}}}); err == nil {
		t.Fatal("aceptó importe de más de 15 dígitos")
	}
}

func TestSede390AdaptacionSinteticaEsExplicita(t *testing.T) {
	original, err := os.ReadFile("testdata/sede/modelo390-oficial-2022.txt")
	if err != nil {
		t.Fatal(err)
	}
	documento, err := LeerSede(original)
	if err != nil {
		t.Fatal(err)
	}
	documento.Ejercicio = 2025
	documento.Declarante = Declarante{NIF: "00000000T", Nombre: "PRUEBA PRUEBA PRUEBA"}
	generado, err := GenerarSede(documento)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(generado, []byte("R0139020250")) {
		t.Fatalf("cabecera adaptada: %q", generado[:11])
	}
	if bytes.Equal(generado, original) {
		t.Fatal("la adaptación debe cambiar el fichero")
	}
	releido, err := LeerSede(generado)
	if err != nil {
		t.Fatal(err)
	}
	if releido.Ejercicio != 2025 || releido.Declarante.NIF != "00000000T" || releido.Prorratas[0].Actividad != documento.Prorratas[0].Actividad {
		t.Fatalf("adaptación perdida: %+v", releido)
	}
}
