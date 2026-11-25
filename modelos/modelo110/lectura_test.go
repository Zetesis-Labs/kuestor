package modelo110

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/formatobila"
)

func telematicosDelLaboratorio(t *testing.T) map[string][]byte {
	t.Helper()
	ficheros, err := filepath.Glob(filepath.Join("testdata", "laboratorio", "*", "BFANET.txt"))
	if err != nil || len(ficheros) == 0 {
		t.Fatalf("sin XML telemáticos en el laboratorio: %v", err)
	}
	res := map[string][]byte{}
	for _, f := range ficheros {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		res[filepath.Base(filepath.Dir(f))] = b
	}
	return res
}

func rehuellar(t *testing.T, xml []byte, viejo, nuevo string) []byte {
	t.Helper()
	if bytes.Count(xml, []byte(viejo)) != 1 {
		t.Fatalf("el XML no contiene una sola vez %q", viejo)
	}
	cambiado := bytes.Replace(xml, []byte(viejo), []byte(nuevo), 1)
	inicio := bytes.Index(cambiado, []byte("<R0>"))
	fin := bytes.LastIndex(cambiado, []byte("</IMPRESOS>")) + len("</IMPRESOS>")
	huella, err := archivobila.Huella(cambiado[inicio:fin])
	if err != nil {
		t.Fatal(err)
	}
	a := bytes.Index(cambiado, []byte("<HASH>")) + len("<HASH>")
	b := bytes.Index(cambiado, []byte("</HASH>"))
	return append(append(append([]byte{}, cambiado[:a]...), huella...), cambiado[b:]...)
}

func TestLeerPresentacionRecuperaCadaTelematicoDelLaboratorio(t *testing.T) {
	for caso, xml := range telematicosDelLaboratorio(t) {
		t.Run(caso, func(t *testing.T) {
			l, err := LeerPresentacion(xml)
			if err != nil {
				t.Fatal(err)
			}
			bfadat, err := os.ReadFile(filepath.Join("testdata", "laboratorio", caso, "BFADAT.txt"))
			if err != nil {
				t.Fatal(err)
			}
			soporte, p, err := LeerSoporte(bfadat)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range Conceptos() {
				if l.Declaracion.Fila(c) != soporte.Fila(c) {
					t.Errorf("fila %s: leída %+v, fichero de datos %+v", c, l.Declaracion.Fila(c), soporte.Fila(c))
				}
			}
			if l.Declaracion.Totales != soporte.Totales || l.Declaracion.Ejercicio != soporte.Ejercicio || l.Declaracion.Periodo != soporte.Periodo || l.Declaracion.Complementaria != soporte.Complementaria {
				t.Errorf("cabecera o totales: leída %+v, fichero de datos %+v", l.Declaracion, soporte)
			}
			if l.Declaracion.Declarante.NIF != soporte.Declarante.NIF || l.Presentacion.Idioma != p.Idioma || !l.Presentacion.Telematica {
				t.Errorf("declarante o presentación: leída %+v %+v, fichero de datos %+v %+v", l.Declaracion.Declarante, l.Presentacion, soporte.Declarante, p)
			}
			if l.Nombre != "" || !bytes.Equal(l.XML, xml) || !bytes.Equal(l.Original, xml) {
				t.Error("un XML leído conserva sus bytes y no tiene nombre de fichero")
			}
			f, err := GenerarPresentacion(l.Declaracion, "bila-110."+l.Declaracion.Modelo(), l.Presentacion, l.Contexto)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(f.XML, xml) {
				t.Fatal("lo leído no regenera el XML del laboratorio")
			}
		})
	}
}

func TestLeerPresentacionDeUnZIPRecuperaSuNombreYSuMomento(t *testing.T) {
	xml := telematicosDelLaboratorio(t)["con-cuenta"]
	l, err := LeerPresentacion(xml)
	if err != nil {
		t.Fatal(err)
	}
	c := l.Contexto
	c.FechaZIP, c.HoraZIP = "27/10/2026", "09:05:07"
	original, err := GenerarPresentacion(l.Declaracion, "declaracion-1T.110", l.Presentacion, c)
	if err != nil {
		t.Fatal(err)
	}
	leida, err := LeerPresentacion(original.Fichero)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Nombre != "declaracion-1T.110" || leida.Contexto.FechaZIP != "27/10/2026" || leida.Contexto.HoraZIP != "09:05:06" {
		t.Fatalf("nombre o momento del ZIP: %q %s %s", leida.Nombre, leida.Contexto.FechaZIP, leida.Contexto.HoraZIP)
	}
	if !bytes.Equal(leida.XML, xml) || !bytes.Equal(leida.Original, original.Fichero) {
		t.Fatal("el ZIP leído debe conservar su XML y sus bytes")
	}
	regenerado, err := GenerarPresentacion(leida.Declaracion, leida.Nombre, leida.Presentacion, leida.Contexto)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(regenerado.Fichero, original.Fichero) {
		t.Fatal("lo leído del ZIP no lo regenera idéntico")
	}
}

func TestLeerPresentacionRechazaLoQueNoRegeneraIdentico(t *testing.T) {
	xml := telematicosDelLaboratorio(t)["con-cuenta"]
	casos := []struct{ nombre, viejo, nuevo, error string }{
		{"versión de otro módulo", "<VERSION>510103</VERSION>", "<VERSION>510101</VERSION>", "versión"},
		{"otro modelo", "<MOD>110</MOD>", "<MOD>303</MOD>", "modelo"},
		{"periodo de otro modelo", "<PERIODO>1</PERIODO>", "<PERIODO>E</PERIODO>", "periodo"},
		{"importe con formato ajeno", "<CMP ID='PART012' IMP='S' PRC='S'>2.000,00</CMP>", "<CMP ID='PART012' IMP='S' PRC='S'>2000.00</CMP>", "importe"},
		{"total que no cuadra con las filas", "<CMP ID='PART035' IMP='S' PRC='S'>3.000,00</CMP>", "<CMP ID='PART035' IMP='S' PRC='S'>3.000,01</CMP>", "regenera"},
		{"campo que el paquete no escribe", "<CMP ID='DOMI' IMP='S' PRC='S' />", "<CMP ID='DOMI' IMP='S' PRC='S'>CALLE MAYOR</CMP>", "regenera"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, err := LeerPresentacion(rehuellar(t, xml, caso.viejo, caso.nuevo))
			if err == nil || !strings.Contains(err.Error(), caso.error) {
				t.Fatalf("esperaba error con %q: %v", caso.error, err)
			}
		})
	}
	if _, err := LeerPresentacion(bytes.Replace(xml, []byte("2.000,00"), []byte("2.000,01"), 1)); err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("un cambio sin rehacer la huella debe rechazarse por la huella: %v", err)
	}
}

func TestLeerPresentacionRechazaAplazamientoEnUnTelematico(t *testing.T) {
	xml := telematicosDelLaboratorio(t)["base-telematico"]
	e, err := cargarEsquema()
	if err != nil {
		t.Fatal(err)
	}
	posicion := -1
	desplazamiento := 0
	for _, f := range e.Host {
		if f.Registro != "PDF110" {
			continue
		}
		if f.Nombre == "SOL_APLAZ" {
			posicion = desplazamiento
			break
		}
		desplazamiento += formatobila.AnchoHost(f)
	}
	inicio := bytes.Index(xml, []byte("<DATOS>\r\n<REG NAME='1'>\r\n<SUBREG ORDEN='1'>"))
	if posicion < 0 || inicio < 0 {
		t.Fatal("sin la marca de aplazamiento en el esquema o sin registro HOST")
	}
	inicio += len("<DATOS>\r\n<REG NAME='1'>\r\n<SUBREG ORDEN='1'>")
	if xml[inicio+posicion] != ' ' {
		t.Fatalf("la marca de aplazamiento del laboratorio no está vacía: %q", xml[inicio+posicion])
	}
	marcado := bytes.Clone(xml)
	marcado[inicio+posicion] = 'X'
	host := string(marcado[inicio : inicio+posicion+1])
	if _, err := LeerPresentacion(rehuellar(t, marcado, host, host)); err == nil || !strings.Contains(err.Error(), "regenera") {
		t.Fatalf("un telemático con aplazamiento debe rechazarse: %v", err)
	}
}

func TestLeerPresentacionRechazaUnaColectiva(t *testing.T) {
	xml := string(telematicosDelLaboratorio(t)["con-cuenta"])
	duplicar := func(s, apertura, cierre string) string {
		a := strings.Index(s, apertura)
		b := strings.Index(s[a:], cierre) + a + len(cierre)
		if a < 0 || b < a {
			t.Fatalf("sin bloque %s", apertura)
		}
		bloque := s[a:b]
		return s[:b] + "\r\n" + strings.Replace(bloque, "NAME='1'", "NAME='2'", 1) + s[b:]
	}
	colectiva := strings.Replace(xml, "<RD NUMERO='1'>", "<RD NUMERO='2'>", 1)
	colectiva = duplicar(colectiva, "<DECLAR NAME='1'>", "</DECLAR>")
	datos := strings.Index(colectiva, "<DATOS>")
	colectiva = colectiva[:datos] + duplicar(colectiva[datos:], "<REG NAME='1'>", "</REG>")
	impresos := strings.Index(colectiva, "<IMPRESOS>")
	colectiva = colectiva[:impresos] + duplicar(colectiva[impresos:], "<REG NAME='1'>", "</REG>")
	if _, err := LeerPresentacion(rehuellar(t, []byte(colectiva), "<RD NUMERO='2'>", "<RD NUMERO='2'>")); err == nil || !strings.Contains(err.Error(), "colectiva") {
		t.Fatalf("una colectiva debe rechazarse por colectiva: %v", err)
	}
}

func TestLeerPresentacionRechazaUnZIPDeOtroModelo(t *testing.T) {
	xml := telematicosDelLaboratorio(t)["con-cuenta"]
	ajeno, err := archivobila.Comprimir(xml, "bila-110.303", "20261027", "090506")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerPresentacion(ajeno); err == nil || !strings.Contains(err.Error(), "extensión") {
		t.Fatalf("una entrada sin la extensión del modelo debe rechazarse: %v", err)
	}
}
