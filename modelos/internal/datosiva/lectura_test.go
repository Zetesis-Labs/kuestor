package datosiva

import (
	"archive/zip"
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
)

const zipBase = "../../modelo303/testdata/zip-bila/interior/original.zip"

func leerBase(t *testing.T) ([]byte, []byte) {
	t.Helper()
	original, err := os.ReadFile(zipBase)
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := LeerPresentacion(original, "303")
	if err != nil {
		t.Fatal(err)
	}
	return original, lectura.XML
}

func rehuellar(t *testing.T, xml []byte) []byte {
	t.Helper()
	inicio := bytes.Index(xml, []byte("<R0>"))
	fin := bytes.LastIndex(xml, []byte("</IMPRESOS>")) + len("</IMPRESOS>")
	huella, err := archivobila.Huella(xml[inicio:fin])
	if err != nil {
		t.Fatal(err)
	}
	a := bytes.Index(xml, []byte("<HASH>")) + len("<HASH>")
	b := bytes.Index(xml, []byte("</HASH>"))
	return append(append(append([]byte{}, xml[:a]...), []byte(huella)...), xml[b:]...)
}

func reemplazarUnaVez(t *testing.T, xml []byte, viejo, nuevo string) []byte {
	t.Helper()
	if !bytes.Contains(xml, []byte(viejo)) {
		t.Fatalf("la base no contiene %q", viejo)
	}
	return rehuellar(t, bytes.Replace(xml, []byte(viejo), []byte(nuevo), 1))
}

func comprimir(t *testing.T, entradas map[string][]byte) []byte {
	t.Helper()
	var salida bytes.Buffer
	w := zip.NewWriter(&salida)
	for nombre, contenido := range entradas {
		f, err := w.Create(nombre)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(contenido); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return salida.Bytes()
}

func TestLeerPresentacionAceptaZIPJavaYSuXMLRehuellado(t *testing.T) {
	original, xml := leerBase(t)
	lectura, err := LeerPresentacion(original, "303")
	if err != nil {
		t.Fatal(err)
	}
	if len(lectura.Declaraciones) != 1 || lectura.Declaraciones[0].NIF == "" || !bytes.Equal(lectura.Original, original) {
		t.Fatalf("lectura incompleta: %+v", lectura.Declaraciones)
	}
	if _, err := LeerPresentacion(rehuellar(t, xml), "303"); err != nil {
		t.Fatalf("el XML rehuellado sin cambios debe leerse: %v", err)
	}
	if _, err := LeerPresentacion(comprimir(t, map[string][]byte{"otro-nombre.tmp": xml}), "303"); err != nil {
		t.Fatalf("el ZIP recomprimido debe leerse: %v", err)
	}
}

func TestLeerPresentacionRechazaHuellaDistintaAntesDeDecodificar(t *testing.T) {
	_, xml := leerBase(t)
	cabecera := xml[:bytes.Index(xml, []byte("<R0>"))]
	cuerpo := bytes.Repeat([]byte("<a>"), 1<<18)
	grande := append(append(append([]byte{}, cabecera...), []byte("<R0>")...), cuerpo...)
	grande = append(grande, []byte("</IMPRESOS>")...)
	_, err := LeerPresentacion(grande, "303")
	if err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("debe rechazarse por la huella sin llegar al XML: %v", err)
	}
	sinHuella := bytes.Replace(xml, []byte("<HASH>"), []byte("<HASS>"), 1)
	if _, err := LeerPresentacion(sinHuella, "303"); err == nil || !strings.Contains(err.Error(), "huella") {
		t.Fatalf("sin HASH debe rechazarse por la huella: %v", err)
	}
}

func TestLeerPresentacionRechazaTamanosFueraDeTope(t *testing.T) {
	_, xml := leerBase(t)
	if _, err := LeerPresentacion(append(xml, bytes.Repeat([]byte(" "), TamanoMaximo)...), "303"); err == nil {
		t.Fatal("aceptó un fichero por encima del tope")
	}
	desbordado := comprimir(t, map[string][]byte{"bila-iva_zip.tmp": append(xml, bytes.Repeat([]byte(" "), TamanoMaximo+1-len(xml))...)})
	if len(desbordado) > TamanoMaximo {
		t.Fatalf("el ZIP de prueba debe ser pequeño: %d", len(desbordado))
	}
	if _, err := LeerPresentacion(desbordado, "303"); err == nil || !strings.Contains(err.Error(), "ZIP BILA") {
		t.Fatalf("la entrada descomprimida por encima del tope debe rechazarse: %v", err)
	}
}

func TestLeerPresentacionRechazaContenedoresMalformados(t *testing.T) {
	_, xml := leerBase(t)
	for nombre, contenedor := range map[string][]byte{
		"dos entradas":   comprimir(t, map[string][]byte{"bila-iva_zip.tmp": xml, "otra.tmp": xml}),
		"sin .tmp":       comprimir(t, map[string][]byte{"bila-iva_zip.xml": xml}),
		"con directorio": comprimir(t, map[string][]byte{"carpeta/bila-iva_zip.tmp": xml}),
		"vacío":          {},
	} {
		if _, err := LeerPresentacion(contenedor, "303"); err == nil {
			t.Fatalf("%s: aceptó un contenedor malformado", nombre)
		}
	}
}

func TestLeerPresentacionRechazaXMLIncoherenteConHuellaValida(t *testing.T) {
	_, xml := leerBase(t)
	casos := []struct{ nombre, viejo, nuevo, error string }{
		{"NUMERO distinto de DECLAR", "<RD NUMERO='1'>", "<RD NUMERO='2'>", "declarantes"},
		{"CMP duplicado", "<CMP ID='DISD' IMP='N' PRC='N' />", "<CMP ID='DISD' IMP='N' PRC='N' />\r\n<CMP ID='DISD' IMP='N' PRC='N' />", "duplicado"},
		{"LOGICO fuera de X/S", "<CMP ID='SINACT' IMP='S' PRC='S' />", "<CMP ID='SINACT' IMP='S' PRC='S'>Z</CMP>", "marca desconocida"},
		{"VERSION no admitida", "<VERSION>510101</VERSION>", "<VERSION>510102</VERSION>", "versión"},
		{"modelo distinto", "<MOD>303</MOD>", "<MOD>390</MOD>", "modelo"},
		{"datos tras el envío", "</ENVIO>", "</ENVIO><ENVIO />", "tras el envío"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, err := LeerPresentacion(reemplazarUnaVez(t, xml, caso.viejo, caso.nuevo), "303")
			if err == nil || !strings.Contains(err.Error(), caso.error) {
				t.Fatalf("esperaba error con %q: %v", caso.error, err)
			}
		})
	}
}
