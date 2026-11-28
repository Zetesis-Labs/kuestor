package modelo303

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

type casoPresentacionBILA303 struct {
	ID                          string            `json:"id"`
	Ejercicio                   int               `json:"ejercicio"`
	Periodo                     string            `json:"periodo"`
	Idioma                      string            `json:"idioma"`
	NIF                         string            `json:"nif"`
	Nombre                      string            `json:"nombre"`
	CodigoPostal                string            `json:"codigo_postal"`
	Telefono                    string            `json:"telefono"`
	Correo                      string            `json:"correo"`
	Casillas                    map[string]int64  `json:"casillas"`
	Porcentajes                 map[string]int64  `json:"porcentajes"`
	PorcentajeProrrataImpresion int               `json:"porcentaje_prorrata_impresion"`
	Marcas                      map[string]bool   `json:"marcas"`
	Textos                      map[string]string `json:"textos"`
	SinActividad                bool              `json:"sin_actividad"`
	Actividad                   struct {
		Tipo        string `json:"tipo"`
		Epigrafe    string `json:"epigrafe"`
		Descripcion string `json:"descripcion"`
	} `json:"actividad"`
	Preparar    bool            `json:"preparar"`
	Contexto    contextoBILA303 `json:"contexto"`
	ZIPHash     string          `json:"zip_sha256"`
	XMLHash     string          `json:"xml_sha256"`
	EntradaHash string          `json:"entrada_sha256"`
	RIMHash     string          `json:"rim_sha256"`
}

type contextoBILA303 struct {
	FechaGeneracion      string `json:"fecha_generacion"`
	HoraGeneracion       string `json:"hora_generacion"`
	SelloElectronico     string `json:"sello_electronico"`
	FechaCreacionFichero string `json:"fecha_creacion_fichero"`
	HoraCreacionFichero  string `json:"hora_creacion_fichero"`
	FechaCreacionZIP     string `json:"fecha_creacion_zip"`
	HoraCreacionZIP      string `json:"hora_creacion_zip"`
}

func TestPresentacion303CoincideByteAByteConBILA(t *testing.T) {
	base := "testdata/zip-bila"
	contenido, err := os.ReadFile(filepath.Join(base, "casos.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifiesto struct {
		Modelo  string                    `json:"modelo"`
		JARHash string                    `json:"jar_sha256"`
		Casos   []casoPresentacionBILA303 `json:"casos"`
	}
	if err := json.Unmarshal(contenido, &manifiesto); err != nil {
		t.Fatal(err)
	}
	if manifiesto.Modelo != "303" || manifiesto.JARHash != "18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6" || len(manifiesto.Casos) == 0 {
		t.Fatal("manifiesto de origen 303 incompleto")
	}
	for _, tc := range manifiesto.Casos {
		t.Run(tc.ID, func(t *testing.T) {
			if tc.ID == "prorrata-reconstruida" && (tc.Porcentajes["103"] != 34567 || tc.PorcentajeProrrataImpresion != 34) {
				t.Fatal("el caso debe contrastar la casilla 103 con el entero de impresión")
			}
			directorio := filepath.Join(base, tc.ID)
			entrada, err := os.ReadFile(filepath.Join(directorio, "entrada.properties"))
			if err != nil {
				t.Fatal(err)
			}
			comprobarHashBILA303(t, "entrada original", entrada, tc.EntradaHash)
			original, err := os.ReadFile(filepath.Join(directorio, "original.zip"))
			if err != nil {
				t.Fatal(err)
			}
			comprobarHashBILA303(t, "ZIP original", original, tc.ZIPHash)
			esperadoXML := extraerXMLBILA303(t, original)
			comprobarHashBILA303(t, "XML original", esperadoXML, tc.XMLHash)
			casillas := make(map[string]Importe, len(tc.Casillas))
			for clave, valor := range tc.Casillas {
				casillas[clave] = Importe{Centimos: Centimos(valor), Presente: true}
			}
			porcentajes := make(map[string]Milesimas, len(tc.Porcentajes))
			for clave, valor := range tc.Porcentajes {
				porcentajes[clave] = Milesimas(valor)
			}
			d := Declaracion{Ejercicio: tc.Ejercicio, Periodo: tc.Periodo, Declarante: Declarante{NIF: tc.NIF, Nombre: tc.Nombre, Telefono: tc.Telefono, Correo: tc.Correo}, Actividad: Actividad{Tipo: tc.Actividad.Tipo, Epigrafe: tc.Actividad.Epigrafe, Descripcion: tc.Actividad.Descripcion}, Casillas: casillas, Porcentajes: porcentajes, PorcentajeProrrataImpresion: tc.PorcentajeProrrataImpresion, Marcas: tc.Marcas, Textos: tc.Textos, SinActividad: tc.SinActividad}
			if tc.Preparar {
				d, err = Preparar(d)
				if err != nil {
					t.Fatal(err)
				}
			}
			c := ContextoDocumento{FechaGeneracion: tc.Contexto.FechaGeneracion, HoraGeneracion: tc.Contexto.HoraGeneracion, SelloElectronico: tc.Contexto.SelloElectronico, FechaCreacionFichero: tc.Contexto.FechaCreacionFichero, HoraCreacionFichero: tc.Contexto.HoraCreacionFichero, FechaCreacionZIP: tc.Contexto.FechaCreacionZIP, HoraCreacionZIP: tc.Contexto.HoraCreacionZIP}
			if tc.RIMHash != "" {
				originalRIM, err := os.ReadFile(filepath.Join(directorio, "original.rim"))
				if err != nil {
					t.Fatal(err)
				}
				comprobarHashBILA303(t, "RIM original", originalRIM, tc.RIMHash)
				esperadoRIM, err := charmap.ISO8859_1.NewDecoder().String(string(originalRIM))
				if err != nil {
					t.Fatal(err)
				}
				lineas, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: tc.Idioma, Contexto: c})
				if err != nil {
					t.Fatal(err)
				}
				actualRIM := strings.Join(lineas, "\n") + "\n"
				if actualRIM != esperadoRIM {
					t.Fatalf("RIM distinto de BILA: %s", primeraDiferenciaBILA303([]byte(actualRIM), []byte(esperadoRIM)))
				}
			}
			resultado, err := GenerarPresentacion(d, "bila-iva.zip", tc.Idioma, c)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(resultado.XML, esperadoXML) {
				t.Fatalf("XML distinto de BILA: %s", primeraDiferenciaBILA303(resultado.XML, esperadoXML))
			}
			if !bytes.Equal(resultado.Fichero, original) {
				t.Fatalf("ZIP distinto de BILA: %s", primeraDiferenciaBILA303(resultado.Fichero, original))
			}
		})
	}
}

func TestPresentacionColectiva303CoincideByteAByteConBILA(t *testing.T) {
	base := "testdata/zip-bila/colectivo"
	contenido, err := os.ReadFile(filepath.Join(base, "caso.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifiesto struct {
		Modelo        string                    `json:"modelo"`
		JARHash       string                    `json:"jar_sha256"`
		ZIPHash       string                    `json:"zip_sha256"`
		XMLHash       string                    `json:"xml_sha256"`
		EntradaHashes []string                  `json:"entrada_sha256"`
		Declaraciones []casoPresentacionBILA303 `json:"declaraciones"`
	}
	if err := json.Unmarshal(contenido, &manifiesto); err != nil {
		t.Fatal(err)
	}
	if manifiesto.Modelo != "303" || manifiesto.JARHash != "18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6" || len(manifiesto.Declaraciones) != 2 || len(manifiesto.EntradaHashes) != 2 {
		t.Fatal("manifiesto colectivo incompleto")
	}
	for i, nombre := range []string{"entrada.properties", "entrada2.properties"} {
		entrada, err := os.ReadFile(filepath.Join(base, nombre))
		if err != nil {
			t.Fatal(err)
		}
		comprobarHashBILA303(t, nombre, entrada, manifiesto.EntradaHashes[i])
	}
	original, err := os.ReadFile(filepath.Join(base, "original.zip"))
	if err != nil {
		t.Fatal(err)
	}
	comprobarHashBILA303(t, "ZIP colectivo original", original, manifiesto.ZIPHash)
	esperadoXML := extraerXMLBILA303(t, original)
	comprobarHashBILA303(t, "XML colectivo original", esperadoXML, manifiesto.XMLHash)
	declaraciones := make([]Declaracion, 0, 2)
	contextos := make([]ContextoDocumento, 0, 2)
	for _, tc := range manifiesto.Declaraciones {
		casillas := make(map[string]Importe, len(tc.Casillas))
		for clave, valor := range tc.Casillas {
			casillas[clave] = Importe{Centimos: Centimos(valor), Presente: true}
		}
		porcentajes := make(map[string]Milesimas, len(tc.Porcentajes))
		for clave, valor := range tc.Porcentajes {
			porcentajes[clave] = Milesimas(valor)
		}
		declaraciones = append(declaraciones, Declaracion{Ejercicio: tc.Ejercicio, Periodo: tc.Periodo, Declarante: Declarante{NIF: tc.NIF, Nombre: tc.Nombre, CodigoPostal: tc.CodigoPostal}, Casillas: casillas, Porcentajes: porcentajes, Marcas: tc.Marcas, SinActividad: tc.SinActividad})
		contextos = append(contextos, ContextoDocumento{FechaGeneracion: tc.Contexto.FechaGeneracion, HoraGeneracion: tc.Contexto.HoraGeneracion, SelloElectronico: tc.Contexto.SelloElectronico, FechaCreacionFichero: tc.Contexto.FechaCreacionFichero, HoraCreacionFichero: tc.Contexto.HoraCreacionFichero, FechaCreacionZIP: tc.Contexto.FechaCreacionZIP, HoraCreacionZIP: tc.Contexto.HoraCreacionZIP})
	}
	resultado, err := GenerarPresentacionColectiva(declaraciones, "bila-iva.zip", manifiesto.Declaraciones[0].Idioma, contextos)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resultado.XML, esperadoXML) {
		t.Fatalf("XML colectivo distinto de BILA: %s", primeraDiferenciaBILA303(resultado.XML, esperadoXML))
	}
	if !bytes.Equal(resultado.Fichero, original) {
		t.Fatalf("ZIP colectivo distinto de BILA: %s", primeraDiferenciaBILA303(resultado.Fichero, original))
	}
}

func comprobarHashBILA303(t *testing.T, nombre string, contenido []byte, esperado string) {
	t.Helper()
	actual := fmt.Sprintf("%x", sha256.Sum256(contenido))
	if actual != esperado {
		t.Fatalf("%s SHA-256=%s, esperado %s", nombre, actual, esperado)
	}
}

func extraerXMLBILA303(t *testing.T, fichero []byte) []byte {
	t.Helper()
	lector, err := zip.NewReader(bytes.NewReader(fichero), int64(len(fichero)))
	if err != nil {
		t.Fatal(err)
	}
	if len(lector.File) != 1 || lector.File[0].Name != "bila-iva_zip.tmp" {
		t.Fatalf("ZIP BILA original: entradas inesperadas: %v", lector.File)
	}
	entrada, err := lector.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer entrada.Close()
	contenido, err := io.ReadAll(entrada)
	if err != nil {
		t.Fatal(err)
	}
	return contenido
}

func primeraDiferenciaBILA303(actual, esperado []byte) string {
	limite := len(actual)
	if len(esperado) < limite {
		limite = len(esperado)
	}
	esXML := limite >= 53 && bytes.HasPrefix(actual, []byte("<ENVIO>\r\n<RC>\r\n<HASH>")) && bytes.HasPrefix(esperado, []byte("<ENVIO>\r\n<RC>\r\n<HASH>"))
	if esXML {
		soloHash := len(actual) == len(esperado) && bytes.Equal(actual[:21], esperado[:21]) && bytes.Equal(actual[53:], esperado[53:])
		if soloHash {
			return fmt.Sprintf("solo HASH XML: obtenido %q, original %q", actual[21:53], esperado[21:53])
		}
	}
	for i := 0; i < limite; i++ {
		if esXML && i >= 21 && i < 53 {
			continue
		}
		if actual[i] != esperado[i] {
			inicio, fin := i-35, i+35
			if inicio < 0 {
				inicio = 0
			}
			if fin > limite {
				fin = limite
			}
			return fmt.Sprintf("byte %d: obtenido %q, original %q; tamaños %d/%d", i, actual[inicio:fin], esperado[inicio:fin], len(actual), len(esperado))
		}
	}
	return fmt.Sprintf("tamaños %d/%d; SHA-256 %x/%x", len(actual), len(esperado), sha256.Sum256(actual), sha256.Sum256(esperado))
}
