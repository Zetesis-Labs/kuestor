package modelo110

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var atributoRIM = regexp.MustCompile(`([A-Z_]+)='([^']*)'`)

func atributosRIM(linea string) map[string]string {
	r := map[string]string{}
	for _, m := range atributoRIM.FindAllStringSubmatch(linea, -1) {
		r[m[1]] = m[2]
	}
	return r
}

func presentacionDelCaso(c casoLaboratorio) Presentacion {
	p := Presentacion{Idioma: "C", Telematica: c.marca("telematico"), Borrador: !c.marca("sin-borrador"), Localidad: "BILBAO", Dia: "15", Mes: "Abril", Anyo: "2026"}
	if c.marca("euskera") {
		p.Idioma, p.Mes = "E", "Apirila"
	}
	if mes, ok := c.Entrada["presentacion.mes"]; ok {
		p.Mes = mes
	}
	return p
}

func valoresDelCaso(t *testing.T, caso string) map[string]string {
	t.Helper()
	ficheros, _ := filepath.Glob(filepath.Join("testdata", "laboratorio", caso, "valores-01-*.json"))
	if len(ficheros) != 1 {
		t.Fatalf("el caso %s no tiene valores del laboratorio", caso)
	}
	b, err := os.ReadFile(ficheros[0])
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]string
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func rechazadoPorElModulo(t *testing.T, c casoLaboratorio) bool {
	t.Helper()
	return len(Errores(ValidarImpresion(Preparar(declaracionDelCaso(t, c)), presentacionDelCaso(c)))) != 0
}

func contextoDelCaso(t *testing.T, caso string, v map[string]string) Contexto {
	t.Helper()
	f, h := v["Otros.FCREAC"], v["Otros.HCREAC"]
	if len(f) != 8 || len(h) != 6 {
		t.Fatalf("valores del laboratorio sin fecha y hora: %q %q", f, h)
	}
	return Contexto{FechaGeneracion: f[6:] + "/" + f[4:6] + "/" + f[:4], HoraGeneracion: h[:2] + ":" + h[2:4] + ":" + h[4:], Sello: v["Declaracion.SELLO"]}
}

func TestElFicheroDeDatosCoincideByteAByteConElLaboratorio(t *testing.T) {
	for _, c := range casosLaboratorio(t) {
		t.Run(c.Nombre, func(t *testing.T) {
			d := Preparar(declaracionDelCaso(t, c))
			if c.Nombre == "nombre-acentos" {
				d.Declarante.Nombre = "PEÑA GÓMEZ JOSÉ"
			}
			esperado, err := os.ReadFile(filepath.Join("testdata", "laboratorio", c.Nombre, "BFADAT.txt"))
			if err != nil {
				t.Fatal(err)
			}
			obtenido, err := GenerarSoporte(d, presentacionDelCaso(c))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(obtenido, esperado) {
				t.Fatalf("BFADAT distinto:\n%q\nesperado:\n%q", obtenido, esperado)
			}
			leida, p, err := LeerSoporte(esperado)
			if err != nil {
				t.Fatal(err)
			}
			if leida.Periodo != d.Periodo || leida.Declarante.NIF != d.Declarante.NIF || leida.Complementaria != d.Complementaria || leida.CuentaIBAN != d.CuentaIBAN || len(leida.Filas) != len(d.Filas) || leida.Totales != d.Totales || p.Mes != presentacionDelCaso(c).Mes {
				t.Fatalf("lectura distinta: %+v %+v", leida, p)
			}
			for k, f := range d.Filas {
				if leida.Filas[k] != f {
					t.Fatalf("fila %s: %+v frente a %+v", k, leida.Filas[k], f)
				}
			}
		})
	}
}

func TestLeerSoporteNoDeduceLosDatosEspecificosDelDeclarante(t *testing.T) {
	for _, c := range casosLaboratorio(t) {
		if c.Nombre != "mensual-2m" && c.Nombre != "mensual-2m-gran-empresa" {
			continue
		}
		t.Run(c.Nombre, func(t *testing.T) {
			bfadat, err := os.ReadFile(filepath.Join("testdata", "laboratorio", c.Nombre, "BFADAT.txt"))
			if err != nil {
				t.Fatal(err)
			}
			leida, _, err := LeerSoporte(bfadat)
			if err != nil {
				t.Fatal(err)
			}
			if leida.Declarante.DatosEspecificos || leida.Declarante.GranEmpresa {
				t.Fatalf("el BFADAT no lleva los datos específicos del declarante: %+v", leida.Declarante)
			}
			if inc := ValidarAccion(leida, "C"); len(inc) != 1 || inc[0].Codigo != "aviso.informarDatosModeloDeclarantes" {
				t.Fatalf("sin datos específicos aportados debe pedirlos: %+v", inc)
			}
			caso := declaracionDelCaso(t, c)
			leida.Declarante.DatosEspecificos, leida.Declarante.GranEmpresa = caso.Declarante.DatosEspecificos, caso.Declarante.GranEmpresa
			if got, want := lineasAccion(ValidarAccion(leida, "C")), golden(t, c.Nombre, "aviso-accion.txt"); got != want {
				t.Fatalf("avisos de acción:\n%s\nesperados:\n%s", got, want)
			}
		})
	}
}

func TestLosValoresCalculadosCoincidenConLosDelModulo(t *testing.T) {
	volatiles := map[string]bool{"Otros.CB_BMP_JUSTIFICANTE": true, "Otros.CB_BMP_DATOS_CONTABLES": true, "Xmlimp.XML_FIC_NOM": true, "Xmlimp.XML_NOM_FIC_AJUSTADO": true, "Xmlimp.XML_FIC_FECHA": true, "Xmlimp.XML_FIC_TAM": true, "Xmlimp.XML_NUM_DEC": true, "Otros.EJEMPLAR": true, "Otros.EJEMPLAR_ADMIN_EUS": true, "Otros.PDF_BMP_01": true, "Otros.PDF_BMP_02": true}
	for _, c := range casosLaboratorio(t) {
		if rechazadoPorElModulo(t, c) {
			continue
		}
		t.Run(c.Nombre, func(t *testing.T) {
			esperado := valoresDelCaso(t, c.Nombre)
			d := Preparar(declaracionDelCaso(t, c))
			if c.Nombre == "nombre-acentos" {
				d.Declarante.Nombre = "PEÑA GÓMEZ JOSÉ"
			}
			p := presentacionDelCaso(c)
			obtenido, err := d.valores(p, contextoDelCaso(t, c.Nombre, esperado))
			if err != nil {
				t.Fatal(err)
			}
			var diferencias []string
			for k, x := range esperado {
				if volatiles[k] || strings.HasPrefix(k, "TablaPartidasOUT55.") || strings.HasPrefix(k, "Xmlimp.") && strings.HasPrefix(x, "($") {
					continue
				}
				if y := obtenido[k]; y != x {
					diferencias = append(diferencias, k+": "+y+" (esperado "+x+")")
				}
			}
			for k, y := range obtenido {
				if _, ok := esperado[k]; !ok && y != "" && !strings.HasPrefix(k, "TablaPartidasOUT55.") {
					diferencias = append(diferencias, k+": "+y+" (sobra)")
				}
			}
			if len(diferencias) != 0 {
				t.Fatalf("%s", strings.Join(diferencias, "\n"))
			}
		})
	}
}

func TestElHostElXMLYLosRIMCoincidenConElLaboratorio(t *testing.T) {
	for _, c := range casosLaboratorio(t) {
		if !c.marca("telematico") || rechazadoPorElModulo(t, c) {
			continue
		}
		t.Run(c.Nombre, func(t *testing.T) {
			d := Preparar(declaracionDelCaso(t, c))
			if c.Nombre == "nombre-acentos" {
				d.Declarante.Nombre = "PEÑA GÓMEZ JOSÉ"
			}
			v := valoresDelCaso(t, c.Nombre)
			contexto := contextoDelCaso(t, c.Nombre, v)
			esperadoHost, err := os.ReadFile(filepath.Join("testdata", "laboratorio", c.Nombre, "BFAPDF.txt"))
			if err != nil {
				t.Fatal(err)
			}
			esperadoXML, err := os.ReadFile(filepath.Join("testdata", "laboratorio", c.Nombre, "BFANET.txt"))
			if err != nil {
				t.Fatal(err)
			}
			esperadoRIM, err := os.ReadFile(filepath.Join("testdata", "laboratorio", c.Nombre, "RIM-01-NET_IMPRESO.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if doc := atributosRIM(strings.SplitN(string(esperadoRIM), "\n", 2)[0]); doc["FECHA"] != contexto.FechaGeneracion || doc["HORA"] != contexto.HoraGeneracion {
				contexto.FechaImpresion, contexto.HoraImpresion = doc["FECHA"], doc["HORA"]
			}
			nombre := "bila-110." + d.Modelo()
			f, err := GenerarPresentacion(d, nombre, presentacionDelCaso(c), contexto)
			if err != nil {
				t.Fatal(err)
			}
			hostLatin1, err := Latin1(f.Host)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(hostLatin1, esperadoHost) {
				t.Errorf("host distinto:\n%s\nesperado:\n%s", f.Host, esperadoHost)
			}
			rim, err := Latin1(strings.Join(f.RIM, "\n") + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(rim, esperadoRIM) {
				t.Errorf("RIM distinto:\n%s\nesperado:\n%s", rim, esperadoRIM)
			}
			if !bytes.Equal(f.XML, esperadoXML) {
				t.Errorf("XML distinto:\n%s\nesperado:\n%s", f.XML, esperadoXML)
			}
			z, err := zip.NewReader(bytes.NewReader(f.Fichero), int64(len(f.Fichero)))
			if err != nil {
				t.Fatal(err)
			}
			if len(z.File) != 1 || z.File[0].Name != "bila-110_"+d.Modelo()+".tmp" {
				t.Fatalf("entradas del ZIP: %v", z.File)
			}
		})
	}
}

func TestUnaFechaDeFirmaIncorrectaAvisaYSeVaciaComoEnElModulo(t *testing.T) {
	d := Preparar(Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA", DatosEspecificos: true}, Filas: map[Concepto]Fila{Trabajo: {Contribuyentes: 1, Abonadas: 200000, Retenciones: 30000}}})
	c := Contexto{FechaGeneracion: "15/04/2026", HoraGeneracion: "10:00:00", Sello: "BFA PRUEBA01"}
	for _, p := range []Presentacion{
		{Idioma: "C", Telematica: true, Localidad: "Bilbao", Dia: "15", Mes: "04", Anyo: "2026"},
		{Idioma: "C", Telematica: true, Localidad: "Bilbao", Dia: "31", Mes: "Febrero", Anyo: "2026"},
		{Idioma: "C", Telematica: true, Localidad: "Bilbao", Dia: "", Mes: "Abril", Anyo: "2026"},
	} {
		t.Run(p.Dia+"-"+p.Mes, func(t *testing.T) {
			var codigos []string
			for _, i := range ValidarImpresion(d, p) {
				codigos = append(codigos, i.Codigo)
			}
			esperado := "028.AVI"
			if p.Dia == "" {
				esperado = "026.AVI"
			}
			if strings.Join(codigos, ",") != esperado {
				t.Fatalf("incidencias %v, se esperaba solo %s", codigos, esperado)
			}
			v, err := d.valores(p, c)
			if err != nil {
				t.Fatal(err)
			}
			if v["Otros.DIA"] != "" || v["Otros.MES"] != "" || v["Otros.ANYO"] != "" {
				t.Fatalf("el módulo vacía la fecha incorrecta: %q %q %q", v["Otros.DIA"], v["Otros.MES"], v["Otros.ANYO"])
			}
			if f, ok := v["Otros.IMP_FECHA"]; ok && f != "" {
				t.Fatalf("sin fecha correcta no hay IMP_FECHA: %q", f)
			}
			if v["Otros.LOCALIDAD"] != "BILBAO" {
				t.Fatalf("la localidad se conserva: %q", v["Otros.LOCALIDAD"])
			}
			bfadat, err := GenerarSoporte(d, p)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(bfadat), p.Mes) {
				t.Fatalf("el BFADAT del programa de ayuda conserva la fecha tecleada: %q", bfadat)
			}
		})
	}
	v, err := d.valores(Presentacion{Idioma: "C", Telematica: true, Localidad: "Bilbao", Dia: "15", Mes: "Abril", Anyo: "2026"}, c)
	if err != nil {
		t.Fatal(err)
	}
	if v["Otros.IMP_FECHA"] != "15 ABRIL 2026" || v["Otros.MES"] != "ABRIL" {
		t.Fatalf("fecha correcta: %q %q", v["Otros.IMP_FECHA"], v["Otros.MES"])
	}
}
