//go:build laboratorio

package modelo110

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const huellaPlantillaPDF = "db6010293cc303e3a039e76013db3d58ccde9b5dae49e48c8e7e3caec414287a"

const variableResultados = "KUESTOR_LAB110_RESULTADOS"

func laboratorioExterno(t *testing.T) string {
	t.Helper()
	dir := os.Getenv(variableResultados)
	if dir == "" {
		t.Fatalf("sin %s: los tests de la etiqueta laboratorio usan los resultados de scripts/bila/verificar-paquete110.sh, que los ejecuta con ellos", variableResultados)
	}
	return dir
}

func plantillaOficial(t *testing.T) []byte {
	t.Helper()
	ruta := filepath.Join(laboratorioExterno(t), PlantillaPDF)
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("sin la plantilla oficial %s: %v", PlantillaPDF, err)
	}
	if huella := fmt.Sprintf("%x", sha256.Sum256(b)); huella != huellaPlantillaPDF {
		t.Fatalf("la plantilla %s no es la fijada: %s", ruta, huella)
	}
	return b
}

func TestLosDocumentosPDFExigenLoQueElModuloExige(t *testing.T) {
	plantilla := plantillaOficial(t)
	d := declaracionBase()
	p := Presentacion{Idioma: "C", Localidad: "BILBAO", Dia: "15", Mes: "Abril", Anyo: "2026"}
	if _, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoNetInsIndividual, Plantilla: plantilla, Presentacion: p, Contexto: contextoBase()}); err == nil || !strings.Contains(err.Error(), "fichero") {
		t.Fatalf("la hoja informativa sin fichero: %v", err)
	}
	if _, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Plantilla: plantilla, Presentacion: p, Contexto: contextoBase(), RutaFichero: "/salida/bila-110.110", TamanoFichero: 2092}); err == nil || !strings.Contains(err.Error(), "NOIMPRIMIBLE") {
		t.Fatalf("NET_IMPRESO no se imprime en local: %v", err)
	}
	if _, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoHojaPDF, Plantilla: plantilla, Presentacion: p, Contexto: contextoBase()}); err == nil || !strings.Contains(err.Error(), "sin páginas") {
		t.Fatalf("HOJA_PDF no tiene páginas en el 110: %v", err)
	}
	mensual := d
	mensual.Periodo = "2M"
	mensual.Declarante.GranEmpresa = true
	mensual = Preparar(mensual)
	if _, err := GenerarDocumentosPDF(mensual, pedidos(TiposDocumentoPDF(p), plantilla, p, contextoBase(), "", 0)); err == nil || !strings.Contains(err.Error(), "014") {
		t.Fatalf("el 111 en papel debe rechazarse como en el módulo (014.GRV): %v", err)
	}
	ingles := DocumentoPDF{Tipo: DocumentoPapelInteresado, Idioma: "X", Plantilla: plantilla, Presentacion: p, Contexto: contextoBase()}
	if _, err := GenerarDocumentoPDF(d, ingles); err == nil {
		t.Fatal("idioma distinto de C y E")
	}
	documento, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoPapelAdministracion, Plantilla: plantilla, Presentacion: p, Contexto: contextoBase()})
	if err != nil {
		t.Fatal(err)
	}
	for _, texto := range []string{"Ejemplar para la Entidad Colaboradora/Administraci", "BFA NO3KQ3VU4", "V1.1.3 1-2018", "PRUEBA GOMEZ ANA", "BILBAO"} {
		if !bytes.Contains(documento, []byte(texto)) {
			t.Errorf("el ejemplar de la administración no lleva %q", texto)
		}
	}
	if bytes.Contains(documento, []byte("Ejemplar no v")) {
		t.Error("el papel oficial no lleva marca de agua")
	}
	interesado, err := GenerarDocumentoPDF(d, DocumentoPDF{Tipo: DocumentoPapelInteresado, Borrador: true, Plantilla: plantilla, Presentacion: p, Contexto: contextoBase()})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(interesado, []byte("Ejemplar no v")) || !bytes.Contains(interesado, []byte("Ejemplar para el Interesado")) {
		t.Error("el borrador debe ser el ejemplar del interesado con marca de agua")
	}
	borrador, err := GenerarDocumentosPDF(d, pedidos(TiposDocumentoPDF(Presentacion{Borrador: true}), plantilla, p, contextoBase(), "", 0))
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(borrador, []byte("/Type /Page\n")); n != 1 {
		t.Errorf("el borrador compone HOJA_PDF (sin páginas) y el ejemplar del interesado: %d páginas", n)
	}
	papel, err := GenerarDocumentosPDF(d, pedidos(TiposDocumentoPDF(Presentacion{}), plantilla, p, contextoBase(), "", 0))
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(papel, []byte("/Type /Page\n")); n != 2 {
		t.Errorf("el papel compone los ejemplares de la administración y del interesado: %d páginas", n)
	}
}

func pedidos(tipos []TipoDocumentoPDF, plantilla []byte, p Presentacion, c Contexto, ruta string, tamano int64) []DocumentoPDF {
	res := make([]DocumentoPDF, 0, len(tipos))
	for _, tipo := range tipos {
		res = append(res, DocumentoPDF{Tipo: tipo, Plantilla: plantilla, Presentacion: p, Contexto: c, RutaFichero: ruta, TamanoFichero: tamano})
	}
	return res
}

func valoresDelDocumento(t *testing.T, dir, caso string, tipo TipoDocumentoPDF) map[string]string {
	t.Helper()
	ficheros, _ := filepath.Glob(filepath.Join(dir, caso, "valores-*-"+string(tipo)+".json"))
	if len(ficheros) != 1 {
		t.Fatalf("el caso %s no tiene los valores de %s", caso, tipo)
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

func TestLosPDFCoincidenEnTextoYPosicionConElLaboratorio(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Fatalf("sin pdftotext (poppler) no se puede contrastar el PDF")
	}
	plantilla := plantillaOficial(t)
	dir := laboratorioExterno(t)
	for _, c := range casosLaboratorio(t) {
		t.Run(c.Nombre, func(t *testing.T) {
			p := presentacionDelCaso(c)
			nombrePDF := "bila-110.pdf"
			if p.Borrador && !p.Telematica {
				nombrePDF = "bila-110_ZIRRIBORROA.pdf"
			}
			rutaOriginal := filepath.Join(dir, c.Nombre, nombrePDF)
			_, err := os.Stat(rutaOriginal)
			d := Preparar(declaracionDelCaso(t, c))
			if c.Nombre == "nombre-acentos" {
				d.Declarante.Nombre = "PEÑA GÓMEZ JOSÉ"
			}
			if len(Errores(ValidarImpresion(d, p))) != 0 {
				if err == nil {
					t.Fatalf("el laboratorio tiene PDF y el paquete rechaza el caso")
				}
				if _, err := GenerarDocumentosPDF(d, pedidos(TiposDocumentoPDF(p), plantilla, p, contextoBase(), "/x", 1)); err == nil {
					t.Fatal("el módulo rechaza este caso y no produce PDF")
				}
				return
			}
			if err != nil {
				t.Fatalf("sin el PDF del laboratorio: %v", err)
			}
			tipos := TiposDocumentoPDF(p)
			v := valoresDelDocumento(t, dir, c.Nombre, tipos[len(tipos)-1])
			contexto := contextoDelCaso(t, c.Nombre, v)
			if contexto.Sello == "" {
				contexto.Sello = v["Xmlimp.XML_SELLOHOJA"]
			}
			if justificante := v["Otros.CB_BMP_JUSTIFICANTE"]; len(justificante) == 24 {
				contexto.NumeroJustificante = justificante[15:]
			}
			var ruta string
			var tamano int64
			if p.Telematica {
				if rim, err := os.ReadFile(filepath.Join(dir, c.Nombre, "RIM-01-NET_IMPRESO.txt")); err == nil {
					if doc := atributosRIM(strings.SplitN(string(rim), "\n", 2)[0]); doc["FECHA"] != contexto.FechaGeneracion || doc["HORA"] != contexto.HoraGeneracion {
						contexto.FechaImpresion, contexto.HoraImpresion = doc["FECHA"], doc["HORA"]
					}
				}
				f, err := GenerarPresentacion(d, "bila-110."+d.Modelo(), p, contexto)
				if err != nil {
					t.Fatal(err)
				}
				ruta, tamano = v["Xmlimp.XML_FIC_NOM"], int64(len(f.Fichero))
				if TamanoConMiles(tamano) != v["Xmlimp.XML_FIC_TAM"] {
					t.Errorf("tamaño del fichero %s, el laboratorio imprimió %s", TamanoConMiles(tamano), v["Xmlimp.XML_FIC_TAM"])
				}
			}
			generado, err := GenerarDocumentosPDF(d, pedidos(tipos, plantilla, p, contexto, ruta, tamano))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			rutaGo := filepath.Join(dir, "go.pdf")
			if err := os.WriteFile(rutaGo, generado, 0o600); err != nil {
				t.Fatal(err)
			}
			esperadas, err := palabrasPDF(rutaOriginal, dir)
			if err != nil {
				t.Fatal(err)
			}
			obtenidas, err := palabrasPDF(rutaGo, dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := contrastarPaginas(esperadas, obtenidas, 0.02); err != nil {
				t.Fatal(err)
			}
			t.Logf("%d páginas, %d palabras iguales en texto y posición", len(esperadas), totalPalabras(esperadas))
		})
	}
}

type palabraPDF struct {
	Texto string
	Caja  [4]float64
}

type paginaPalabras struct {
	Ancho, Alto float64
	Palabras    []palabraPDF
}

func palabrasPDF(ruta, dir string) ([]paginaPalabras, error) {
	salida := filepath.Join(dir, filepath.Base(ruta)+".html")
	if out, err := exec.Command("pdftotext", "-bbox", ruta, salida).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("pdftotext %s: %v: %s", ruta, err, out)
	}
	b, err := os.ReadFile(salida)
	if err != nil {
		return nil, err
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	var paginas []paginaPalabras
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		inicio, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch inicio.Name.Local {
		case "page":
			var p paginaPalabras
			for _, a := range inicio.Attr {
				switch a.Name.Local {
				case "width":
					p.Ancho, _ = strconv.ParseFloat(a.Value, 64)
				case "height":
					p.Alto, _ = strconv.ParseFloat(a.Value, 64)
				}
			}
			paginas = append(paginas, p)
		case "word":
			var w palabraPDF
			for _, a := range inicio.Attr {
				i := map[string]int{"xMin": 0, "yMin": 1, "xMax": 2, "yMax": 3}
				if pos, conocido := i[a.Name.Local]; conocido {
					w.Caja[pos], _ = strconv.ParseFloat(a.Value, 64)
				}
			}
			var texto string
			if err := dec.DecodeElement(&texto, &inicio); err != nil {
				return nil, err
			}
			w.Texto = texto
			if len(paginas) == 0 {
				return nil, fmt.Errorf("palabra fuera de página en %s", ruta)
			}
			paginas[len(paginas)-1].Palabras = append(paginas[len(paginas)-1].Palabras, w)
		}
	}
	if len(paginas) == 0 {
		return nil, fmt.Errorf("pdftotext no devolvió páginas de %s", ruta)
	}
	return paginas, nil
}

func totalPalabras(paginas []paginaPalabras) int {
	n := 0
	for _, p := range paginas {
		n += len(p.Palabras)
	}
	return n
}

func distanciaCajas(a, b [4]float64) float64 {
	d := 0.0
	for i := range a {
		d = math.Max(d, math.Abs(a[i]-b[i]))
	}
	return d
}

func contarTextos(palabras []palabraPDF) map[string]int {
	c := map[string]int{}
	for _, w := range palabras {
		c[w.Texto]++
	}
	return c
}

func reconciliarSegmentacion(referencia, observado []palabraPDF, tolerancia float64) []palabraPDF {
	palabras := append([]palabraPDF(nil), observado...)
	for {
		esperados, vistos := contarTextos(referencia), contarTextos(palabras)
		unido := false
		for i := 0; i < len(palabras) && !unido; i++ {
			primero := palabras[i]
			if vistos[primero.Texto] <= esperados[primero.Texto] {
				continue
			}
			for j := i + 1; j < len(palabras); j++ {
				segundo := palabras[j]
				if vistos[segundo.Texto] <= esperados[segundo.Texto] {
					continue
				}
				texto := primero.Texto + segundo.Texto
				if esperados[texto] <= vistos[texto] || math.Abs(primero.Caja[2]-segundo.Caja[0]) > 0.000001 {
					continue
				}
				caja := [4]float64{math.Min(primero.Caja[0], segundo.Caja[0]), math.Min(primero.Caja[1], segundo.Caja[1]), math.Max(primero.Caja[2], segundo.Caja[2]), math.Max(primero.Caja[3], segundo.Caja[3])}
				for _, r := range referencia {
					if r.Texto == texto && distanciaCajas(r.Caja, caja) <= tolerancia {
						palabras[i] = palabraPDF{Texto: texto, Caja: caja}
						palabras = append(palabras[:j], palabras[j+1:]...)
						unido = true
						break
					}
				}
				if unido {
					break
				}
			}
		}
		if !unido {
			return palabras
		}
	}
}

func contrastarPaginas(referencia, observado []paginaPalabras, tolerancia float64) error {
	if len(referencia) != len(observado) {
		return fmt.Errorf("páginas: laboratorio %d, Go %d", len(referencia), len(observado))
	}
	for n := range referencia {
		a, b := referencia[n], observado[n]
		if math.Abs(a.Ancho-b.Ancho) > tolerancia || math.Abs(a.Alto-b.Alto) > tolerancia {
			return fmt.Errorf("página %d: tamaño %gx%g frente a %gx%g", n+1, a.Ancho, a.Alto, b.Ancho, b.Alto)
		}
		palabras := reconciliarSegmentacion(a.Palabras, b.Palabras, tolerancia)
		esperados, vistos := contarTextos(a.Palabras), contarTextos(palabras)
		var faltan, sobran []string
		for texto, n := range esperados {
			if vistos[texto] < n {
				faltan = append(faltan, fmt.Sprintf("%q×%d", texto, n-vistos[texto]))
			}
		}
		for texto, n := range vistos {
			if esperados[texto] < n {
				sobran = append(sobran, fmt.Sprintf("%q×%d", texto, n-esperados[texto]))
			}
		}
		if len(faltan) != 0 || len(sobran) != 0 {
			sort.Strings(faltan)
			sort.Strings(sobran)
			return fmt.Errorf("página %d: faltan %s; sobran %s", n+1, strings.Join(faltan, " "), strings.Join(sobran, " "))
		}
		candidatas := map[string][][4]float64{}
		for _, w := range palabras {
			candidatas[w.Texto] = append(candidatas[w.Texto], w.Caja)
		}
		for _, w := range a.Palabras {
			posibles := candidatas[w.Texto]
			mejor := 0
			for i := range posibles {
				if distanciaCajas(w.Caja, posibles[i]) < distanciaCajas(w.Caja, posibles[mejor]) {
					mejor = i
				}
			}
			if delta := distanciaCajas(w.Caja, posibles[mejor]); delta > tolerancia {
				return fmt.Errorf("página %d: %q desplazada %.4f pt (máximo %g)", n+1, w.Texto, delta, tolerancia)
			}
			candidatas[w.Texto] = append(posibles[:mejor], posibles[mejor+1:]...)
		}
	}
	return nil
}
