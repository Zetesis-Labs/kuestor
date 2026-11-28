package modelo303

import (
	"bytes"
	"encoding/json"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLeerPresentacion303RecuperaZIPOriginalYDetectaCorrupcion(t *testing.T) {
	original, err := os.ReadFile("testdata/pago-bila/domiciliacion/original.zip")
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(original)
	if err != nil {
		t.Fatal(err)
	}
	if len(lectura.Declaraciones) != 1 {
		t.Fatal("cantidad declarantes incorrecta")
	}
	d := lectura.Declaraciones[0]
	if d.Casillas["08"].Centimos != 21000 || d.Porcentajes["32"] != 100000 || d.Pago.IBAN != "ES9121000418450200051332" || d.Periodo != "1T" {
		t.Fatalf("recuperación incompleta: %+v", d)
	}
	if !bytes.Equal(lectura.Original, original) {
		t.Fatal("no conserva contenedor original")
	}
	for _, b := range [][]byte{original[:len(original)/2], bytes.Replace(lectura.XML, []byte("210,00"), []byte("211,00"), 1), []byte("<ENVIO><RC/></ENVIO>")} {
		if _, err := LeerPresentacion(b); err == nil {
			t.Fatal("aceptó presentación corrupta")
		}
	}
}

func TestLector303CubreTodasLasPresentacionesJava(t *testing.T) {
	archivos, err := filepath.Glob("testdata/zip-bila/*/original.zip")
	if err != nil {
		t.Fatal(err)
	}
	if len(archivos) < 8 {
		t.Fatal("faltan muestras del laboratorio")
	}
	for _, archivo := range archivos {
		t.Run(filepath.Base(filepath.Dir(archivo)), func(t *testing.T) {
			original, err := os.ReadFile(archivo)
			if err != nil {
				t.Fatal(err)
			}
			lectura, err := LeerPresentacion(original)
			if err != nil {
				t.Fatal(err)
			}
			if len(lectura.Declaraciones) == 0 || lectura.Declaraciones[0].Declarante.NIF == "" {
				t.Fatal("falta identidad")
			}
			if _, err := LeerPresentacion(lectura.XML); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLectura303PermiteRegenerarZIPOriginalSinPerderCampos(t *testing.T) {
	archivo, err := os.ReadFile("testdata/zip-bila/casos.json")
	if err != nil {
		t.Fatal(err)
	}
	var matriz struct {
		Casos []casoPresentacionBILA303 `json:"casos"`
	}
	if err := json.Unmarshal(archivo, &matriz); err != nil {
		t.Fatal(err)
	}
	for _, tc := range matriz.Casos {
		t.Run(tc.ID, func(t *testing.T) {
			original, err := os.ReadFile(filepath.Join("testdata/zip-bila", tc.ID, "original.zip"))
			if err != nil {
				t.Fatal(err)
			}
			lectura, err := LeerPresentacion(original)
			if err != nil {
				t.Fatal(err)
			}
			if len(lectura.Declaraciones) != 1 {
				t.Fatal("lectura individual esperada")
			}
			c := ContextoDocumento{FechaGeneracion: tc.Contexto.FechaGeneracion, HoraGeneracion: tc.Contexto.HoraGeneracion, SelloElectronico: tc.Contexto.SelloElectronico, FechaCreacionFichero: tc.Contexto.FechaCreacionFichero, HoraCreacionFichero: tc.Contexto.HoraCreacionFichero, FechaCreacionZIP: tc.Contexto.FechaCreacionZIP, HoraCreacionZIP: tc.Contexto.HoraCreacionZIP}
			salida, err := GenerarPresentacion(lectura.Declaraciones[0], "bila-iva.zip", tc.Idioma, c)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(salida.Fichero, original) {
				a, b := strings.Split(string(salida.XML), "\r\n"), strings.Split(string(lectura.XML), "\r\n")
				for i := 3; i < len(a) && i < len(b); i++ {
					if a[i] != b[i] {
						pos := 0
						for pos < len(a[i]) && pos < len(b[i]) && a[i][pos] == b[i][pos] {
							pos++
						}
						t.Fatalf("línea %d posición %d recuperada %q original %q", i, pos, a[i][max(0, pos-25):min(len(a[i]), pos+40)], b[i][max(0, pos-25):min(len(b[i]), pos+40)])
					}
				}
				t.Fatal("la recuperación pierde metadatos del fichero original")
			}
		})
	}
}

func TestLectura303RechazaImportesHOSTContradictoriosConHuellaValida(t *testing.T) {
	original, err := os.ReadFile("testdata/pago-bila/domiciliacion/original.zip")
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(original)
	if err != nil {
		t.Fatal(err)
	}
	for _, cambio := range [][2]string{{"00010007+000000000100000", "00010007+000000000200000"}, {"*&+00000021000#", "*&+00000021100#"}} {
		xml := bytes.Replace(lectura.XML, []byte(cambio[0]), []byte(cambio[1]), 1)
		if bytes.Equal(xml, lectura.XML) {
			t.Fatal("no se alteró el importe HOST")
		}
		inicio, fin := bytes.Index(xml, []byte("<R0>")), bytes.LastIndex(xml, []byte("</IMPRESOS>"))+len("</IMPRESOS>")
		huella, err := archivobila.Huella(xml[inicio:fin])
		if err != nil {
			t.Fatal(err)
		}
		a, b := bytes.Index(xml, []byte("<HASH>"))+len("<HASH>"), bytes.Index(xml, []byte("</HASH>"))
		copy(xml[a:b], []byte(huella))
		if _, err := LeerPresentacion(xml); err == nil {
			t.Fatal("aceptó cuota HOST diferente de RP con huella válida")
		}
	}
}

func TestComplementaria303LeidaRegeneraHOSTOriginal(t *testing.T) {
	original, err := os.ReadFile("testdata/pago-bila/complementaria/original.zip")
	if err != nil {
		t.Fatal(err)
	}
	bruto, err := os.ReadFile("testdata/pago-bila/complementaria/contextos.json")
	if err != nil {
		t.Fatal(err)
	}
	var contextos []ContextoDocumento
	if err := json.Unmarshal(bruto, &contextos); err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(original)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range lectura.Declaraciones {
		if !d.Complementaria {
			t.Fatal("se perdió la marca de complementaria")
		}
	}
	salida, err := GenerarPresentacionColectiva(lectura.Declaraciones, "bila-iva.zip", "C", contextos)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(salida.Fichero, original) {
		t.Fatal("la complementaria leída perdió datos HOST al regenerarse")
	}
}

func declaracion303ConDevolucionCajaYTributacionCero() Declaracion {
	return Declaracion{
		Ejercicio: 2026, Periodo: "1T",
		Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"},
		Pago:       Pago{IBAN: "ES9121000418450200051332"},
		Marcas:     map[string]bool{"2": true},
		ADevolver:  true, CriterioCaja: true, TributacionCeroBizkaia: true,
		Casillas: map[string]Importe{
			"07":  {Centimos: 100000, Presente: true},
			"34":  {Centimos: 5000, Presente: true},
			"200": {Centimos: 3000, Presente: true},
			"201": {Centimos: 630, Presente: true},
		},
	}
}

func comprobarHechos303Conservados(t *testing.T, etapa string, d Declaracion) {
	t.Helper()
	if !d.ADevolver || !d.CriterioCaja || !d.TributacionCeroBizkaia {
		t.Fatalf("%s: se perdieron los hechos del documento: devolver=%v caja=%v cero=%v", etapa, d.ADevolver, d.CriterioCaja, d.TributacionCeroBizkaia)
	}
	if d.Casillas["39"].Centimos != 5000 || d.Casillas["38"].Centimos != 0 || d.Casillas["33"].Centimos != 0 {
		t.Fatalf("%s: la devolución pasó a compensación: 38=%d 39=%d 33=%d", etapa, d.Casillas["38"].Centimos, d.Casillas["39"].Centimos, d.Casillas["33"].Centimos)
	}
	if !d.Marcas["186"] || d.Casillas["200"].Centimos != 3000 || d.Casillas["201"].Centimos != 630 {
		t.Fatalf("%s: se perdió el criterio de caja: marca=%v 200=%d 201=%d", etapa, d.Marcas["186"], d.Casillas["200"].Centimos, d.Casillas["201"].Centimos)
	}
}

func TestCiclo303LeerPrepararConservaDevolucionCajaYTributacionCero(t *testing.T) {
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"}
	preparada, err := Preparar(declaracion303ConDevolucionCajaYTributacionCero())
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos303Conservados(t, "preparación inicial", preparada)
	if preparada.TipoResultado != "D" {
		t.Fatalf("tipo de resultado inicial %q", preparada.TipoResultado)
	}
	primera, err := GenerarPresentacion(preparada, "bila-iva.zip", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(primera.Fichero)
	if err != nil {
		t.Fatal(err)
	}
	if len(lectura.Declaraciones) != 1 {
		t.Fatal("lectura individual esperada")
	}
	leida := lectura.Declaraciones[0]
	comprobarHechos303Conservados(t, "relectura", leida)
	if _, informado := leida.Porcentajes["32"]; informado {
		t.Fatal("el XML BILA no transporta el porcentaje 32 a cero; la tributación cero debe deducirse de 31 y 33")
	}
	repreparada, err := Preparar(leida)
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos303Conservados(t, "segunda preparación", repreparada)
	if repreparada.TipoResultado != "D" {
		t.Fatalf("tipo de resultado tras releer %q", repreparada.TipoResultado)
	}
	segunda, err := GenerarPresentacion(repreparada, "bila-iva.zip", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(segunda.XML, primera.XML) {
		t.Fatal("releer y volver a preparar cambia el XML de la presentación")
	}
}
