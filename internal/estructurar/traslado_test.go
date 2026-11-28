package estructurar

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestImportarTrasladoConservaOrigenAnuladoYDestinoSinDuplicar(t *testing.T) {
	root := t.TempDir()
	if err := libro.Sembrar(root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	inicio := strings.LastIndex(s[:strings.Index(s, "<NumFactura>4729</NumFactura>")], "<Gasto>")
	fin := inicio + strings.Index(s[inicio:], "</Gasto>") + len("</Gasto>")
	una := s[:strings.Index(s, "<Gastos>")+len("<Gastos>")] + s[inicio:fin] + s[strings.Index(s, "</Gastos>"):]
	una = strings.Replace(una, "<NumRegistrosTotales>6</NumRegistrosTotales>", "<NumRegistrosTotales>1</NumRegistrosTotales>", 1)
	filas := 1
	actual := inventario.Importacion{Fecha: "2026-10-25"}
	for _, ejercicio := range []string{"2024", "2025"} {
		contenido := una
		if ejercicio == "2024" {
			contenido = strings.Replace(contenido, "<EstadoRegistro>Correcto</EstadoRegistro>", "<EstadoRegistro>Anulado</EstadoRegistro>", 1)
		} else {
			contenido = strings.Replace(contenido, "<Ejercicio>2024</Ejercicio>", "<Ejercicio>2025</Ejercicio>", 1)
			contenido = strings.Replace(contenido, "<FechaRecepcion>20-10-2024</FechaRecepcion>", "<FechaRecepcion>15-01-2025</FechaRecepcion>", 1)
		}
		ruta := "originales/lroe/servicio/2026-10-25T120000/140-" + ejercicio + "-2.1-p1.xml"
		escribir(t, root, ruta, contenido)
		actual.Archivos = append(actual.Archivos, inventario.Entrada{Ruta: ruta, Tipo: importaciones.LroeGastos, Ejercicios: []string{ejercicio}, SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas})
	}
	if err := inventario.Escribir(root, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{actual}}); err != nil {
		t.Fatal(err)
	}
	productos := productosRecibidas(t, root)
	for _, caso := range []struct{ ejercicio, estado string }{{"2024", "Anulado"}, {"2025", "Correcto"}} {
		registros := productos["ejercicios/"+caso.ejercicio+"/lroe.json"].(map[string]any)["registros"].([]any)
		if len(registros) != 1 {
			t.Fatalf("%s: %d anotaciones", caso.ejercicio, len(registros))
		}
		r := registros[0].(map[string]any)
		if r["estado_lroe"] != caso.estado || r["numero"] != "4729" {
			t.Fatalf("anotación perdida o sustituida: %+v", r)
		}
	}
}
