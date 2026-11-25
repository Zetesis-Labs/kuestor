package estructurar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/libro"
)

func TestBuildUsaPrimeraObligacionCanonicaYSuFuente(t *testing.T) {
	root := t.TempDir()
	if err := libro.Sembrar(root); err != nil {
		t.Fatal(err)
	}
	ruta := "originales/lroe/consulta.csv"
	escribir(t, root, ruta, "Fecha expedición;Fecha recepción;Fecha operación;ID Emisor;Tipo ID Emisor;Serie factura;Número factura;Estado;Tipo factura;Clave régimen de IVA 1;Inversión sujeto pasivo 1;Recargo de equivalencia o Régimen simplificado 1;Base imponible 1;Tipo impositivo 1;Cuota IVA soportada 1;Cuota IVA deducible 1\n"+
		"20/12/2025;15/12/2025;20/12/2025;FR12345678901;02 - NIF-IVA;A;1;Correcto;F1;09;N;N;1000,00;21,00;210,00;105,00\n")
	filas := 1
	if err := inventario.Escribir(root, inventario.Importaciones{Version: 1, Importaciones: []inventario.Importacion{{Fecha: "2026-10-25", Archivos: []inventario.Entrada{{Ruta: ruta, Tipo: importaciones.LroeGastos, SHA256: archivos.Digest(filepath.Join(root, ruta)), Filas: &filas, Ejercicios: []string{"2025"}}}}}}); err != nil {
		t.Fatal(err)
	}
	estado, err := configuracionfiscal.Leer(root)
	if err != nil {
		t.Fatal(err)
	}
	datos := estado.Datos
	datos.Agenda = json.RawMessage(`{"territorio":"bizkaia","obligaciones":[{"modelo":"303","periodicidad":"trimestral","primer_periodo":"2026-1T"},{"modelo":"303","periodicidad":"trimestral","primer_periodo":"2025-1T","ultimo_periodo":"2025-3T"}]}`)
	guardado, err := configuracionfiscal.Guardar(root, estado.Huella, datos, "2026-10-25T10:00:00Z", "titular", "Vigencia 303")
	if err != nil {
		t.Fatal(err)
	}
	productos, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	var year *declaraciones.Year
	for _, p := range productos {
		if p.Name == "ejercicios/2025/iva.json" {
			y := p.Value.(declaraciones.Year)
			year = &y
		}
		if p.Name == "fuentes.json" {
			b := jsonorden.Marshal(p.Value)
			if !strings.Contains(string(b), guardado.Ruta) || strings.Contains(string(b), `"ruta":"asistencia/obligaciones.json"`) {
				t.Errorf("fuente de obligaciones: %s", b)
			}
		}
	}
	if year == nil || year.Anual.Simulacion390 == nil {
		t.Fatal("falta IVA 2025")
	}
	found := false
	for _, warning := range year.Anual.Simulacion390.Avisos {
		if warning.Codigo == "pagos_303_pendientes" {
			found = slices.Equal(warning.Fondo, []string{"1T", "2T", "3T"})
		}
	}
	if !found {
		t.Errorf("no usó el primer periodo 2025-1T: %+v", year.Anual.Simulacion390.Avisos)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(guardado.Ruta)), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(root); err == nil {
		t.Error("ignoró una configuración canónica alterada")
	}
}
