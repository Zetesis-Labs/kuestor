//go:build laboratorio

package impresioniva

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func plantilla110(t *testing.T) []byte {
	t.Helper()
	dir := os.Getenv("KUESTOR_LAB110_RESULTADOS")
	if dir == "" {
		t.Fatal("sin KUESTOR_LAB110_RESULTADOS: los tests de la etiqueta laboratorio usan los resultados de scripts/bila/verificar-paquete110.sh, que los ejecuta con ellos")
	}
	b, err := os.ReadFile(filepath.Join(dir, "YTM11019.PDF"))
	if err != nil {
		t.Fatalf("sin la plantilla oficial del 110: %v", err)
	}
	if huella := fmt.Sprintf("%x", sha256.Sum256(b)); huella != plantillas110["YTM11019.PDF"] {
		t.Fatalf("la plantilla del laboratorio no es la fijada: %s", huella)
	}
	return b
}

func TestGenerarPDF110ImprimePapelOficialSinImagenesYElIVANo(t *testing.T) {
	plantilla := plantilla110(t)
	d, c, _ := datos110(t, "base-telematico")
	d.Otros["Otros.CB_BMP_IDENTIFICACION"] = "900167502412345678ZPRUE"
	d.Otros["Otros.CB_BMP_JUSTIFICANTE"] = "900177502401103007053405"
	d.Otros["Otros.CB_BMP_DATOS_CONTABLES"] = "905397502411030070534050000000450001102612345678Z1TPRUE"
	d.Otros["Otros.EJEMPLAR"] = "Ejemplar para la Entidad Colaboradora/Administración"
	d.Otros["Otros.LOCALIDAD"] = "BILBAO"
	salida, err := GenerarPDF([]Datos{d}, []Contexto{c}, PedidoPDF{Tipo: "PAPEL_IMPRESO_ADM", Plantilla: plantilla})
	if err != nil {
		t.Fatalf("el 110 imprime el papel oficial: %v", err)
	}
	for _, texto := range []string{"(    BILBAO     )", "Ejemplar para la Entidad Colaboradora/Administraci"} {
		if !bytes.Contains(salida, []byte(texto)) {
			t.Errorf("el ejemplar no lleva %q", texto)
		}
	}
	if bytes.Contains(salida, []byte("900167502412345678ZPRUE")) || bytes.Count(salida, []byte("/Subtype /Image")) != 1 {
		t.Error("los códigos de barras no se dibujan ni como texto ni como imagen; la única imagen es el logotipo de la plantilla")
	}
	iva, err := os.ReadFile("testdata/YBIVA25B.PDF")
	if err != nil {
		t.Fatal(err)
	}
	tres := Datos{Modelo: "303", Ejercicio: 2026, Periodo: "1T", NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Casillas: map[string]Valor{}}
	_, err = GenerarPDF([]Datos{tres}, []Contexto{{Idioma: "C", Fecha: "26/10/2026", Sello: "BFA PRUEBA", PlantillaPDF: "YBIVA25B.PDF"}}, PedidoPDF{Tipo: "PAPEL_IMPRESO_ADM", Plantilla: iva})
	if err == nil || !strings.Contains(err.Error(), "570.GRV") {
		t.Fatalf("el IVA fijado sigue sin impreso oficial: %v", err)
	}
}

func TestGenerarPDF110ComponeLaHojaInformativaSobreSuPlantilla(t *testing.T) {
	plantilla := plantilla110(t)
	d, c, _ := datos110(t, "base-telematico")
	salida, err := GenerarPDF([]Datos{d}, []Contexto{c}, PedidoPDF{Tipo: "NET_INS_IND", Plantilla: plantilla, RutaFichero: "bila-110.110", TamanoFichero: "2092"})
	if err != nil || len(salida) == 0 {
		t.Fatalf("la hoja informativa del 110 debe componerse sobre su plantilla: %v", err)
	}
}
