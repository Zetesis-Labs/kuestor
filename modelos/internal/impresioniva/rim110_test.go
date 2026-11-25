package impresioniva

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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

func centimos(t *testing.T, s string) int64 {
	t.Helper()
	entera, decimal, ok := strings.Cut(s, ".")
	if !ok || len(decimal) != 2 {
		t.Fatalf("importe del laboratorio inesperado: %q", s)
	}
	v, err := strconv.ParseInt(entera+decimal, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func datos110(t *testing.T, caso string) (Datos, Contexto, []string) {
	t.Helper()
	golden, err := os.ReadFile(filepath.Join("testdata", "rim110-"+caso+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimRight(string(golden), "\n"), "\n")
	contenido, err := os.ReadFile(filepath.Join("testdata", "valores110-"+caso+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var valores map[string]string
	if err := json.Unmarshal(contenido, &valores); err != nil {
		t.Fatal(err)
	}
	ps, err := paginas("110")
	if err != nil {
		t.Fatal(err)
	}
	d := Datos{Modelo: valores["Xmlimp.XML_MODELO"], Periodo: valores["Declaracion.PERIODO"], NIF: valores["Declarante.NIF"], Nombre: valores["Declarante.NOMBRE"], Casillas: map[string]Valor{}, Enteros: map[string]int64{}, Otros: map[string]string{}}
	if d.Ejercicio, err = strconv.Atoi(valores["Declaracion.EJERCICIO"]); err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		for _, f := range p.Campos {
			clave := f.Objeto + "." + f.Propiedad
			valor := valores[clave]
			if valor == "" {
				continue
			}
			switch {
			case f.Partida != nil && f.TipoDato == "IMPORTE":
				d.Casillas[strconv.Itoa(*f.Partida)] = Valor{Centimos: centimos(t, valor), Presente: true}
			case f.Partida != nil && f.TipoDato == "ENTERO":
				if d.Enteros[strconv.Itoa(*f.Partida)], err = strconv.ParseInt(valor, 10, 64); err != nil {
					t.Fatal(err)
				}
			case f.Partida != nil:
				t.Fatalf("partida %d de tipo %s sin proyección en la prueba", *f.Partida, f.TipoDato)
			case clave == "Declarante.NIF", clave == "Declarante.NOMBRE", clave == "Xmlimp.XML_EJERCICIO":
			default:
				d.Otros[clave] = valor
			}
		}
	}
	doc := atributosRIM(lineas[0])
	var sello string
	for _, l := range lineas[2:] {
		if a := atributosRIM(l); a["PARTIDA_CONTADOR"] == "1744" {
			sello = strings.TrimRight(a["VALOR"], " ")
		}
	}
	if sello == "" || sello != valores["Declaracion.SELLO"] {
		t.Fatalf("sello del golden %q distinto del de los valores %q", sello, valores["Declaracion.SELLO"])
	}
	c := Contexto{Idioma: valores["Declaracion.IDIOMA"], Fecha: doc["FECHA"], Hora: doc["HORA"], Sello: sello, Referencia: strings.TrimSpace(doc["REFERENCIA"]), VersionOrigen: valores["Otros.VERSION"], PlantillaPDF: "YTM11019.PDF"}
	return d, c, lineas
}

func TestGenerarRIM110ReproduceElNetImpresoDelLaboratorio(t *testing.T) {
	for _, caso := range []string{"base-telematico", "con-cuenta"} {
		t.Run(caso, func(t *testing.T) {
			d, c, esperado := datos110(t, caso)
			if len(d.Casillas) < 7 || d.Enteros["7"] != 2 || d.Casillas["12"].Centimos != 200000 {
				t.Fatalf("datos del laboratorio mal leídos: %+v", d)
			}
			obtenido, err := GenerarRIM(d, c)
			if err != nil {
				t.Fatal(err)
			}
			if len(obtenido) != len(esperado) {
				t.Fatalf("%d líneas RIM; esperaba %d:\n%s", len(obtenido), len(esperado), strings.Join(obtenido, "\n"))
			}
			for i := range esperado {
				if obtenido[i] != esperado[i] {
					t.Fatalf("línea %d difiere:\n%s\n%s", i+1, obtenido[i], esperado[i])
				}
			}
		})
	}
}

func TestGenerarRIM110ExigeCamposParaLosContadores(t *testing.T) {
	d, c, _ := datos110(t, "base-telematico")
	d.Enteros["12"] = 1
	if _, err := GenerarRIM(d, c); err == nil || !strings.Contains(err.Error(), "contador 12") {
		t.Fatalf("un contador en una partida de importe debe rechazarse: %v", err)
	}
	d, c, _ = datos110(t, "base-telematico")
	d.Enteros["1"] = 1234567890
	if _, err := GenerarRIM(d, c); err == nil || !strings.Contains(err.Error(), "posiciones") {
		t.Fatalf("un contador de diez cifras no cabe en nueve posiciones: %v", err)
	}
	d, c, _ = datos110(t, "base-telematico")
	d.Modelo = "111"
	lineas, err := GenerarRIM(d, c)
	if err != nil {
		t.Fatal(err)
	}
	if a := atributosRIM(lineas[1]); a["COD_PAGINA"] != "YT11121C" || a["DESCRIPCION"] != "Modelo 111 2026" || a["NUM_PAGINA"] != "19" {
		t.Fatalf("página del 111: %s", lineas[1])
	}
}

func TestGenerarPDF110ComparaLaPlantillaPorHuella(t *testing.T) {
	d, c, _ := datos110(t, "base-telematico")
	otra, err := os.ReadFile("testdata/YBIVA25.PDF")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := GenerarPDF([]Datos{d}, []Contexto{c}, PedidoPDF{Tipo: "NET_INS_IND", Plantilla: otra, RutaFichero: "bila-110.110", TamanoFichero: "2092"}); err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("la plantilla del IVA no vale para el 110: %v", err)
	}
}
