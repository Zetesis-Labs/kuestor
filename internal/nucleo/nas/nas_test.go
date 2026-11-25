package nas

import (
	"encoding/json"
	"os"
	"testing"
)

func rules(t *testing.T) []Rule {
	t.Helper()
	data, err := os.ReadFile("testdata/clasificacion.json")
	if err != nil {
		t.Fatal(err)
	}
	var classification struct {
		Reglas []Rule `json:"reglas"`
	}
	if err := json.Unmarshal(data, &classification); err != nil {
		t.Fatal(err)
	}
	return classification.Reglas
}

func category(t *testing.T, relative, want string, excluded bool) {
	t.Helper()
	rule := Classify(relative, rules(t))
	if rule.Categoria != want || rule.Excluir != excluded {
		t.Errorf("%s: %s %v", relative, rule.Categoria, rule.Excluir)
	}
}

func TestLoBancarioQuedaFuera(t *testing.T) {
	category(t, "Personal/Documentos banco/Patrimonio/CERTIFICADO DE SALDO.pdf", "bancario", true)
	category(t, "Negocio/DEMA/Ficha bancaria.pdf", "bancario", true)
	category(t, "Personal/Documentos banco/Ganancias Autonomo 2025/CERTIFICADO DE MOVIMIENTOS 2025.pdf", "bancario", true)
}

func TestLosDatosDeTercerosYLoNoRevisadoQuedanFuera(t *testing.T) {
	category(t, "Personal/Documentos banco/Datos anterior dueño/FACTURA LUZ.pdf", "terceros", true)
	category(t, "Personal/Finanzas/Scan 16 Aug 2021 at 23.49.pdf", "finanzas_sin_revisar", true)
}

func TestLaSeguridadSocialGanaALaCarpetaDeHacienda(t *testing.T) {
	category(t, "Negocio/Hacienda/pagos_seguridad_social_2024.pdf", "seguridad_social_y_laboral", false)
	category(t, "Negocio/Hacienda/303 3 trimestre 2023.pdf", "hacienda", false)
}

func TestDiputacionSeparaCensoDeAyudas(t *testing.T) {
	category(t, "Negocio/Diputación/036.pdf", "hacienda", false)
	category(t, "Negocio/Diputación/Resolución ayudas 2023.pdf", "alta_y_ayudas", false)
}

func TestFacturasDelNAS(t *testing.T) {
	category(t, "Personal/Documentos banco/Ganancias Autonomo 2024/F240001 Cliente Uno.pdf", "facturas", false)
}

func TestReglaFinalParaLoNoPrevisto(t *testing.T) {
	category(t, "Otra carpeta/archivo.pdf", "otros", false)
}

func TestPrimerAñoDeLaRuta(t *testing.T) {
	if year := YearInPath("Negocio/Facturas/2024/4 trimestre/invoice.pdf"); year == nil || *year != 2024 {
		t.Errorf("%v", year)
	}
	if year := YearInPath("Negocio/DEMA/036.pdf"); year != nil {
		t.Errorf("%v", *year)
	}
}

func TestModeloPorNombreDeArchivo(t *testing.T) {
	for name, want := range map[string]string{"trim2-2024-303.pdf": "303", "390-IVA-2024.pdf": "390",
		"declaracion_2025615_113424_10000001(20000002).PDF": "IRPF", "IBI 2024.pdf": "", "2023.pdf": ""} {
		got := ""
		if model := ModelOf(name); model != nil {
			got = *model
		}
		if got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestElTextoEsDelPdfCuandoHayPdfHermano(t *testing.T) {
	texts, pdfs := map[string]bool{"Cliente Uno/Presupuesto": true}, map[string]bool{"Cliente Uno/Presupuesto": true}
	if !TakesText("Cliente Uno/Presupuesto", true, texts, pdfs) || TakesText("Cliente Uno/Presupuesto", false, texts, pdfs) ||
		!TakesText("DEMA/plan", false, map[string]bool{"DEMA/plan": true}, pdfs) || TakesText("DEMA/sin-texto", true, texts, pdfs) {
		t.Error("texto asignado a otro archivo")
	}
}
