package modelo349_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func TestPresentacionZIPCoincideBitABitConBILA(t *testing.T) {
	var corpus struct {
		Procedencia string `json:"procedencia"`
		Casos       []struct {
			Nombre               string `json:"nombre"`
			Colectivo            bool   `json:"colectivo"`
			Idioma               string `json:"idioma"`
			Fichero              string `json:"fichero"`
			FechaGeneracion      string `json:"fecha_generacion"`
			HoraGeneracion       string `json:"hora_generacion"`
			FechaCreacionFichero string `json:"fecha_creacion_fichero"`
			HoraCreacionFichero  string `json:"hora_creacion_fichero"`
			FechaCreacionZIP     string `json:"fecha_creacion_zip"`
			HoraCreacionZIP      string `json:"hora_creacion_zip"`
			SelloElectronico     string `json:"sello_electronico"`
		} `json:"casos"`
	}
	metadatos, err := os.ReadFile("testdata/zip-bila/casos.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(metadatos, &corpus); err != nil {
		t.Fatal(err)
	}
	if corpus.Procedencia == "" || len(corpus.Casos) != 17 {
		t.Fatalf("corpus Java incompleto: %q, %d casos", corpus.Procedencia, len(corpus.Casos))
	}
	for _, caso := range corpus.Casos {
		t.Run(caso.Nombre, func(t *testing.T) {
			base := filepath.Join("testdata", "zip-bila", caso.Nombre)
			soporte, err := os.ReadFile(filepath.Join(base, "BFADAT.txt"))
			if err != nil {
				t.Fatal(err)
			}
			esperado, err := os.ReadFile(filepath.Join(base, caso.Fichero))
			if err != nil {
				t.Fatal(err)
			}
			contexto := modelo349.ContextoDocumento{
				FechaGeneracion: caso.FechaGeneracion, HoraGeneracion: caso.HoraGeneracion,
				FechaCreacionFichero: caso.FechaCreacionFichero, HoraCreacionFichero: caso.HoraCreacionFichero,
				FechaCreacionZIP: caso.FechaCreacionZIP, HoraCreacionZIP: caso.HoraCreacionZIP,
				SelloElectronico: caso.SelloElectronico,
			}
			var generado, xmlGenerado []byte
			if caso.Colectivo {
				declaraciones, presentador, err := modelo349.LeerSoporteColectivo(soporte)
				if err != nil {
					t.Fatal(err)
				}
				if caso.Nombre == "colectivo-70" {
					comprobarLoteMaximo349(t, declaraciones, presentador)
				}
				resultado, err := modelo349.GenerarPresentacionColectiva(modelo349.LotePresentacion{
					Presentador: presentador, Declaraciones: declaraciones,
				}, caso.Fichero, caso.Idioma, contexto)
				if err != nil {
					t.Fatal(err)
				}
				generado = resultado.Fichero
				xmlGenerado = resultado.XML
				if caso.Nombre == "colectivo-70" && len(xmlGenerado) <= 32768 {
					t.Fatalf("XML colectivo no atraviesa la ventana DEFLATE: %d bytes", len(xmlGenerado))
				}
			} else {
				declaracion, err := modelo349.LeerSoporte(soporte)
				if err != nil {
					t.Fatal(err)
				}
				comprobarCifrasPublicadas349(t, caso.Nombre, declaracion)
				resultado, err := modelo349.GenerarPresentacion(declaracion, caso.Fichero, caso.Idioma, contexto)
				if err != nil {
					t.Fatal(err)
				}
				generado = resultado.Fichero
				xmlGenerado = resultado.XML
			}
			if !bytes.Equal(generado, esperado) {
				t.Fatalf("ZIP completo distinto: Go %d bytes SHA-256 %x, Java %d bytes SHA-256 %x; XML Go %d bytes SHA-256 %x", len(generado), sha256.Sum256(generado), len(esperado), sha256.Sum256(esperado), len(xmlGenerado), sha256.Sum256(xmlGenerado))
			}
		})
	}
}

func comprobarLoteMaximo349(t *testing.T, declaraciones []modelo349.Declaracion, presentador modelo349.Presentador) {
	t.Helper()
	if len(declaraciones) != 70 || presentador.NumeroDeclarantes != 70 || presentador.NumeroRegistros != 70 {
		t.Fatalf("lote máximo incompleto: %d declarantes, cabecera %+v", len(declaraciones), presentador)
	}
	identidades := make(map[string]bool, len(declaraciones))
	var total modelo349.Centimos
	for _, d := range declaraciones {
		if identidades[d.Declarante.NIF] || len(d.Operaciones) != 1 || d.Operaciones[0].Clave != "A" {
			t.Fatalf("declarante duplicado o sin su adquisición: %s", d.Declarante.NIF)
		}
		identidades[d.Declarante.NIF] = true
		total += d.Operaciones[0].Base
	}
	if !identidades["12345678Z"] || !identidades["12345747Z"] || total != 702415 {
		t.Fatalf("identidades o base del lote: %d NIF, %d céntimos", len(identidades), total)
	}
}

func comprobarCifrasPublicadas349(t *testing.T, nombre string, declaracion modelo349.Declaracion) {
	t.Helper()
	switch nombre {
	case "oficial-adquisiciones":
		esperados := map[string]modelo349.Centimos{"A": 629716, "E": 334455, "T": 1060931}
		if declaracion.Ejercicio != 2026 || declaracion.Periodo != "2M" ||
			len(declaracion.Operaciones) != 3 || len(declaracion.Rectificaciones) != 0 ||
			declaracion.Totales.NumeroOperaciones != 3 || declaracion.Totales.BaseOperaciones != 2025102 {
			t.Fatalf("resumen del ejemplo 1 adaptado: %+v", declaracion)
		}
		for _, operacion := range declaracion.Operaciones {
			if esperado, ok := esperados[operacion.Clave]; !ok || operacion.Base != esperado {
				t.Fatalf("operación %s: base %d; se esperaba %d", operacion.Clave, operacion.Base, esperado)
			}
			delete(esperados, operacion.Clave)
		}
		if len(esperados) != 0 {
			t.Fatalf("faltan operaciones publicadas: %v", esperados)
		}
	case "oficial-rectificacion":
		if declaracion.Ejercicio != 2026 || declaracion.Periodo != "2M" ||
			len(declaracion.Operaciones) != 0 || len(declaracion.Rectificaciones) != 1 ||
			declaracion.Totales.NumeroRectificaciones != 1 || declaracion.Totales.BaseRectificaciones != 284191 {
			t.Fatalf("resumen de la rectificación adaptada: %+v", declaracion)
		}
		r := declaracion.Rectificaciones[0]
		if r.Ejercicio != 2026 || r.Periodo != "1M" || r.Original.Clave != "A" ||
			r.Original.Base != 629716 || r.Rectificada.Base != 284191 ||
			!r.BaseRectificada.Presente || r.BaseRectificada.Centimos != 284191 {
			t.Fatalf("bases de la rectificación publicada: %+v", r)
		}
	case "oficial-cambio-nif":
		if declaracion.Ejercicio != 2026 || declaracion.Periodo != "2T" || len(declaracion.Operaciones) != 0 ||
			len(declaracion.Rectificaciones) != 1 || declaracion.Totales.NumeroRectificaciones != 2 ||
			declaracion.Totales.BaseRectificaciones != 1032102 {
			t.Fatalf("resumen de cambio de NIF adaptado: %+v", declaracion)
		}
		r := declaracion.Rectificaciones[0]
		if r.Ejercicio != 2026 || r.Periodo != "1T" || r.Original.Clave != "E" || r.Rectificada.Clave != "E" ||
			r.Original.Operador.NIF != "11123456782" || r.Rectificada.Operador.NIF != "16234567891" ||
			r.Original.Base != 1032102 || r.Rectificada.Base != 1032102 ||
			!r.BaseRectificada.Presente || r.BaseRectificada.Centimos != 1032102 || !r.PorOtrosDatos {
			t.Fatalf("baja y alta de NIF publicadas: %+v", r)
		}
	case "claves-bienes":
		comprobarBasesClaves349(t, declaracion, map[string]modelo349.Centimos{
			"A": 10001, "E": 20002, "H": 30003, "M": 40004, "T": 50005,
		}, 150015)
	case "servicios-consigna":
		comprobarBasesClaves349(t, declaracion, map[string]modelo349.Centimos{
			"I": 60006, "S": 70007, "R": 80008, "D": 90009,
		}, 300030)
	case "clave-c-sustituto":
		comprobarBasesClaves349(t, declaracion, map[string]modelo349.Centimos{"C": 12345}, 12345)
		if o := declaracion.Operaciones[0]; o.Sustituto == nil || o.Sustituto.Pais != "FR" || o.Sustituto.NIF != "16234567891" {
			t.Fatalf("falta sustituto de C: %+v", o)
		}
	case "periodo-trimestral":
		if declaracion.Periodo != "1T" {
			t.Fatalf("período trimestral: %q", declaracion.Periodo)
		}
		comprobarBasesClaves349(t, declaracion, map[string]modelo349.Centimos{"A": 13579, "E": 24680}, 38259)
	case "periodo-bimestral":
		if declaracion.Periodo != "2B" || declaracion.CambioPeriodo != "X" {
			t.Fatalf("período bimestral: %q, cambio %q", declaracion.Periodo, declaracion.CambioPeriodo)
		}
		comprobarBasesClaves349(t, declaracion, map[string]modelo349.Centimos{"A": 11111, "I": 22222}, 33333)
	case "representante-acentos":
		if declaracion.Declarante.NombreCompleto != "PEÑA GOMEZ ANA" ||
			declaracion.Declarante.Contacto == nil || declaracion.Declarante.Contacto.NombreCompleto != "ANA PEÑA" ||
			declaracion.Declarante.Representante == nil || declaracion.Declarante.Representante.NombreCompleto != "MUÑOZ GARCIA LUIS" ||
			len(declaracion.Operaciones) != 1 || declaracion.Operaciones[0].Operador.Nombre != "PROVEEDOR FRANCES" {
			t.Fatalf("identidad y acentos del caso: declarante %q, contacto %+v, representante %+v, operador %+v", declaracion.Declarante.NombreCompleto, declaracion.Declarante.Contacto, declaracion.Declarante.Representante, declaracion.Operaciones)
		}
	}
}

func comprobarBasesClaves349(t *testing.T, declaracion modelo349.Declaracion, esperados map[string]modelo349.Centimos, total modelo349.Centimos) {
	t.Helper()
	if len(declaracion.Operaciones) != len(esperados) || len(declaracion.Rectificaciones) != 0 || declaracion.Totales.BaseOperaciones != total {
		t.Fatalf("resumen de claves: %+v", declaracion)
	}
	for _, operacion := range declaracion.Operaciones {
		if esperado, ok := esperados[operacion.Clave]; !ok || operacion.Base != esperado {
			t.Fatalf("operación %s: base %d, se esperaba %d", operacion.Clave, operacion.Base, esperado)
		}
		delete(esperados, operacion.Clave)
	}
	if len(esperados) != 0 {
		t.Fatalf("faltan claves: %v", esperados)
	}
}
