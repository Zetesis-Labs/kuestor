package modelo390

import (
	"bytes"
	"encoding/json"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLeerPresentacion390RecuperaEjemploOficialConDetalle(t *testing.T) {
	b, err := os.ReadFile("testdata/zip-bila/oficial-2022-adaptado/original.zip")
	if err != nil {
		t.Fatal(err)
	}
	r, err := LeerPresentacion(b)
	if err != nil {
		t.Fatal(err)
	}
	d := r.Declaraciones[0]
	if len(d.Prorratas) != 1 || d.Prorratas[0].CNAE != "108" || d.Prorratas[0].Total != 10000 || d.Prorratas[0].Porcentaje != 100 {
		t.Fatalf("prorrata perdida: %+v", d.Prorratas)
	}
	if len(d.Facturas.Emitidas) != 1 || d.Facturas.Emitidas[0].Serie != "A" || d.Facturas.Emitidas[0].Fin != 12 || len(d.Facturas.Recibidas) != 1 || d.Facturas.Recibidas[0].Serie != "2021" {
		t.Fatalf("rangos perdidos: %+v", d.Facturas)
	}
	if d.Casillas["110"].Centimos != -3228 {
		t.Fatalf("resultado perdido: %+v", d.Casillas["110"])
	}
}

func TestLector390CubreTodasLasPresentacionesJava(t *testing.T) {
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

func TestLectura390PermiteRegenerarZIPOriginalSinPerderCampos(t *testing.T) {
	archivo, err := os.ReadFile("testdata/zip-bila/casos.json")
	if err != nil {
		t.Fatal(err)
	}
	var matriz struct {
		Casos []casoPresentacionBILA390 `json:"casos"`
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

func TestLectura390RechazaImportesHOSTContradictoriosConHuellaValida(t *testing.T) {
	original, err := os.ReadFile("testdata/pago-bila/domiciliacion/original.zip")
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(original)
	if err != nil {
		t.Fatal(err)
	}
	for _, cambio := range [][2]string{{"00010024+000000000100000", "00010024+000000000200000"}, {"*&+00000021000#", "*&+00000021100#"}} {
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

func declaracion390ConDevolucionCajaSexiesYTributacionCero() Declaracion {
	return Declaracion{
		Ejercicio: 2025, Periodo: "0A",
		Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"},
		Pago:       Pago{IBAN: "ES9121000418450200051332"},
		ADevolver:  true, CriterioCaja: true, TributacionCeroBizkaia: true, RegimenEspecialSexies: true, GrupoEntidades: true,
		Porcentajes: map[string]Milesimas{"82": 100000},
		Casillas: map[string]Importe{
			"24":  {Centimos: 100000, Presente: true},
			"26":  {Centimos: 50000, Presente: true},
			"60":  {Centimos: 30000, Presente: true},
			"61":  {Centimos: 1000, Presente: true},
			"81":  {Centimos: 150000, Presente: true},
			"97":  {Centimos: 5000, Presente: true},
			"130": {Centimos: 3000, Presente: true},
			"131": {Centimos: 630, Presente: true},
		},
	}
}

func comprobarHechos390Conservados(t *testing.T, etapa string, d Declaracion) {
	t.Helper()
	if !d.ADevolver || !d.CriterioCaja || !d.TributacionCeroBizkaia || !d.RegimenEspecialSexies || !d.GrupoEntidades || d.RegimenGrupo {
		t.Fatalf("%s: se perdieron los hechos del documento: devolver=%v caja=%v cero=%v sexies=%v grupo=%v regimenGrupo=%v", etapa, d.ADevolver, d.CriterioCaja, d.TributacionCeroBizkaia, d.RegimenEspecialSexies, d.GrupoEntidades, d.RegimenGrupo)
	}
	if d.Casillas["113"].Centimos != 5000 || d.Casillas["112"].Centimos != 0 || d.Casillas["96"].Centimos != 0 {
		t.Fatalf("%s: la devolución pasó a compensación: 112=%d 113=%d 96=%d", etapa, d.Casillas["112"].Centimos, d.Casillas["113"].Centimos, d.Casillas["96"].Centimos)
	}
	if !d.Marcas["3"] || d.Casillas["130"].Centimos != 3000 || d.Casillas["131"].Centimos != 630 {
		t.Fatalf("%s: se perdió el criterio de caja: marca=%v 130=%d 131=%d", etapa, d.Marcas["3"], d.Casillas["130"].Centimos, d.Casillas["131"].Centimos)
	}
	if d.Casillas["26"].Centimos != 50000 || d.Casillas["27"].Centimos != 2000 || d.Casillas["66"].Centimos != 31000 {
		t.Fatalf("%s: se perdió el régimen sexies o el grupo: 26=%d 27=%d 66=%d", etapa, d.Casillas["26"].Centimos, d.Casillas["27"].Centimos, d.Casillas["66"].Centimos)
	}
}

func TestCiclo390LeerPrepararConservaDevolucionCajaSexiesYTributacionCero(t *testing.T) {
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"}
	preparada, err := Preparar(declaracion390ConDevolucionCajaSexiesYTributacionCero())
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos390Conservados(t, "preparación inicial", preparada)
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
	comprobarHechos390Conservados(t, "relectura", leida)
	if _, informado := leida.Porcentajes["88"]; informado {
		t.Fatal("el XML BILA no transporta el porcentaje 88 a cero; la tributación cero debe deducirse de 95, 120 y 96")
	}
	repreparada, err := Preparar(leida)
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos390Conservados(t, "segunda preparación", repreparada)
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

func TestLectura390DeduceRegimenDeGrupoDeLaMarca80(t *testing.T) {
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, RegimenGrupo: true, Marcas: map[string]bool{"80": true}, Porcentajes: map[string]Milesimas{"88": 100000}, Casillas: map[string]Importe{"24": {Centimos: 100000, Presente: true}, "60": {Centimos: 1000, Presente: true}, "87": {Centimos: 100000, Presente: true}}}
	preparada, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	if preparada.Casillas["110"].Centimos != 0 || preparada.Casillas["98"].Centimos != 20000 || preparada.TipoResultado != "Z" {
		t.Fatalf("régimen de grupo inicial: 98=%d 110=%d tipo=%q", preparada.Casillas["98"].Centimos, preparada.Casillas["110"].Centimos, preparada.TipoResultado)
	}
	primera, err := GenerarPresentacion(preparada, "bila-iva.zip", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(primera.Fichero)
	if err != nil {
		t.Fatal(err)
	}
	leida := lectura.Declaraciones[0]
	if !leida.RegimenGrupo || !leida.Marcas["80"] {
		t.Fatalf("la marca 80 no reconstruye el régimen de grupo: %+v", leida)
	}
	repreparada, err := Preparar(leida)
	if err != nil {
		t.Fatal(err)
	}
	if repreparada.Casillas["110"].Centimos != 0 || repreparada.Casillas["114"].Centimos != 0 || repreparada.TipoResultado != "Z" {
		t.Fatalf("releer convirtió el régimen de grupo en ingreso: 110=%d 114=%d tipo=%q", repreparada.Casillas["110"].Centimos, repreparada.Casillas["114"].Centimos, repreparada.TipoResultado)
	}
	segunda, err := GenerarPresentacion(repreparada, "bila-iva.zip", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(segunda.XML, primera.XML) {
		t.Fatal("releer y volver a preparar cambia el XML de la presentación en régimen de grupo")
	}
}
