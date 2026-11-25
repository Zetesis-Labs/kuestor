package soporteiva

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBFADAT110DelLaboratorioSeLeeYReproduceByteAByte(t *testing.T) {
	for _, caso := range []string{"base-telematico", "con-cuenta"} {
		t.Run(caso, func(t *testing.T) {
			original, err := os.ReadFile(filepath.Join("testdata", "bfadat110-"+caso+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Leer(original); err == nil {
				t.Fatal("el catálogo IVA no debe aceptar un BFADAT del 110")
			}
			documento, err := LeerDe("110", original)
			if err != nil {
				t.Fatal(err)
			}
			if documento.TerminadoConCRLF {
				t.Fatal("el BFADAT del 110 no termina en CRLF")
			}
			tipos := make([]string, 0, len(documento.Registros))
			for _, r := range documento.Registros {
				tipos = append(tipos, r.Tipo)
			}
			esperados := 14
			if caso == "con-cuenta" {
				esperados = 15
			}
			if tipos[0] != "R01" || tipos[1] != "R02" || len(tipos) != esperados || tipos[len(tipos)-1] != "P00IM" {
				t.Fatalf("estructura del 110: %v", tipos)
			}
			r01 := documento.Registros[0]
			if modelo, _ := r01.Campo("MODELO"); modelo.Texto != "110" {
				t.Fatalf("modelo de R01: %+v", modelo)
			}
			if ejercicio, _ := r01.Campo("EJERCICIO"); ejercicio.Numero != 2026 {
				t.Fatalf("ejercicio de R01: %+v", ejercicio)
			}
			if periodo, _ := r01.Campo("PERIODO"); periodo.Texto != "1T" {
				t.Fatalf("periodo de R01: %+v", periodo)
			}
			partidas, err := documento.Partidas()
			if err != nil {
				t.Fatal(err)
			}
			if partidas.Enteros["7"] != 2 || partidas.Enteros["34"] != 3 || partidas.Importes["12"] != 200000 || partidas.Importes["39"] != 45000 {
				t.Fatalf("partidas del 110: %+v", partidas)
			}
			if caso == "con-cuenta" {
				if tipos[2] != "RA3" {
					t.Fatalf("falta RA3: %v", tipos)
				}
				ra3 := documento.Registros[2]
				if entidad, _ := ra3.Campo("IBAN_NOM_ENTIDAD"); entidad.Texto != "ENTIDAD SINTETICA" {
					t.Fatalf("entidad de RA3: %+v", entidad)
				}
				if dc, _ := ra3.Campo("IBAN_DC"); dc.Blanco || dc.Numero != 91 {
					t.Fatalf("IBAN_DC de RA3: %+v", dc)
				}
				if cuenta, _ := ra3.Campo("IBAN_CCC_CUENTA"); cuenta.Numero != 200051332 {
					t.Fatalf("cuenta de RA3: %+v", cuenta)
				}
			}
			generado, err := GenerarDe("110", documento)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(generado, original) {
				t.Fatalf("BFADAT 110 %s difiere: %d frente a %d bytes", caso, len(generado), len(original))
			}
			if _, err := Generar(documento); err == nil {
				t.Fatal("el catálogo IVA no debe escribir registros del 110")
			}
		})
	}
}

func TestNuevoRegistroDe110AplicaLosValoresPorDefecto(t *testing.T) {
	r, err := NuevoRegistroDe("110", "R01")
	if err != nil {
		t.Fatal(err)
	}
	if ejercicio, _ := r.Campo("EJERCICIO"); ejercicio.Blanco || ejercicio.Numero != 2017 || ejercicio.Texto != "" {
		t.Fatalf("el EJERCICIO de R01 nace con su valor por defecto: %+v", ejercicio)
	}
	if tipo, _ := r.Campo("TIPO_REG"); tipo.Texto != "R01" {
		t.Fatalf("cabecera de R01: %+v", tipo)
	}
	ra3, err := NuevoRegistroDe("110", "RA3")
	if err != nil {
		t.Fatal(err)
	}
	if pais, _ := ra3.Campo("IBAN_PAIS"); pais.Texto != "ES" {
		t.Fatalf("país de RA3: %+v", pais)
	}
	if _, err := NuevoRegistroDe("110", "R06"); err == nil {
		t.Fatal("el 110 no define R06")
	}
	if _, err := NuevoRegistroDe("190", "R01"); err == nil {
		t.Fatal("un catálogo desconocido debe rechazarse")
	}
}
