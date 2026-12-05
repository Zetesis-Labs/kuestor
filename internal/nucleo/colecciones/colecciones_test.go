package colecciones

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func TestLaCuotaSeRedondeaComoHacienda(t *testing.T) {
	for _, caso := range []struct {
		base  int64
		tipo  string
		cuota int64
	}{
		{100000, "21", 21000}, {123457, "21", 25926}, {50, "21", 11}, {250, "10", 25}, {-50, "21", -11},
		{1050, "4", 42}, {1000, "7.5", 75}, {1, "5", 0}, {10, "5", 1}, {-10, "5", -1}, {0, "21", 0},
	} {
		cuota, err := Cuota(caso.base, caso.tipo)
		if err != nil || cuota != caso.cuota {
			t.Errorf("cuota de %d al %s%%: %d (%v), se esperaba %d", caso.base, caso.tipo, cuota, err, caso.cuota)
		}
	}
	for _, tipo := range []string{"", "21%", "abc", "21.123", "-21"} {
		if _, err := Cuota(100, tipo); err == nil {
			t.Errorf("admitió el tipo %q", tipo)
		}
	}
	if valor, err := Redondear(7, 2); err != nil || valor != 4 {
		t.Errorf("7/2: %d %v", valor, err)
	}
	if valor, err := Redondear(-7, 2); err != nil || valor != -4 {
		t.Errorf("-7/2: %d %v", valor, err)
	}
	if _, err := Redondear(1, 0); err == nil {
		t.Error("dividió por cero")
	}
}

func TestLosImportesSeLeenEnCualquieraDeLasDosFormas(t *testing.T) {
	for texto, centimos := range map[string]int64{"1.234,56 €": 123456, "1234.56": 123456, "-12": -1200, "0,5": 50, "1.234.567,8": 123456780, " 3,00 € ": 300} {
		if valor, err := Centimos(texto); err != nil || valor != centimos {
			t.Errorf("%q: %d %v", texto, valor, err)
		}
	}
	for _, texto := range []string{"", "1,234", "12.345", "doce", "1e3"} {
		if _, err := Centimos(texto); err == nil {
			t.Errorf("admitió %q", texto)
		}
	}
	if Euros(-123456) != "-1234.56" || Euros(5) != "0.05" {
		t.Errorf("euros: %s %s", Euros(-123456), Euros(5))
	}
	for valor, codigo := range map[string]string{"01 - Operación de régimen general": "01", "S-Sí": "S", "N - Adquisición": "N", "F1": "F1", "": ""} {
		if Codigo(valor) != codigo {
			t.Errorf("código de %q: %q", valor, Codigo(valor))
		}
	}
}

// TestUnaHipotesisEsUnaAnotacionMasDelLibro: lo que el programa añade sale de la colección como cualquier gasto o
// ingreso y el cálculo del producto la suma en su trimestre.
func TestUnaHipotesisEsUnaAnotacionMasDelLibro(t *testing.T) {
	deducible := int64(10000)
	gasto, err := Hipotesis{Tipo: "gasto", Fecha: "2026-05-14", Base: 100000, Deducible: &deducible, Concepto: "621", Epigrafe: "276300", NIF: "B00000001", Nombre: "Proveedora SL"}.Anotacion(1)
	if err != nil {
		t.Fatal(err)
	}
	ingreso, err := Hipotesis{Tipo: "ingreso", Fecha: "2026-05-20", Base: 300000, TipoIVA: "21", Retencion: 45000, NIF: "B00000002", Nombre: "Clienta SA"}.Anotacion(2)
	if err != nil {
		t.Fatal(err)
	}
	libro := DelLibro([]*registros.Lroe{gasto, ingreso}, nil)
	if len(libro.Gastos) != 1 || len(libro.Ingresos) != 1 {
		t.Fatalf("libro: %+v", libro)
	}
	g := libro.Gastos[0]
	if g.Clase != "factura" || !g.Computa || g.FechaIVA != "2026-05-14" || g.Total != 121000 || g.Proveedor.NIF != "B00000001" || len(g.Lineas) != 1 ||
		g.Lineas[0].CuotaSoportada != 21000 || g.Lineas[0].CuotaDeducible != 10000 || g.Lineas[0].Tipo != "21" || g.Lineas[0].Concepto != "621" || g.Lineas[0].GastoIRPF != 100000 {
		t.Fatalf("gasto: %+v", g)
	}
	i := libro.Ingresos[0]
	if !i.Computa || i.Total != 363000 || i.Retencion != 45000 || len(i.IVA) != 1 || i.IVA[0].Cuota != 63000 || i.IVA[0].Operacion != "S1" ||
		len(i.Renta) != 1 || i.Renta[0].Ingreso != 300000 || i.Cliente.Nombre != "Clienta SA" {
		t.Fatalf("ingreso: %+v", i)
	}
	simulacion := modelos.Simular303Periodo([]*registros.Lroe{gasto, ingreso}, 2026, 2, 0, "prueba")
	casillas := map[string]string{}
	for _, c := range simulacion.Casillas {
		casillas[c.Casilla] = c.Importe
	}
	if casillas["07"] != "3000.00" || casillas["08"] != "630.00" || casillas["24"] != "100.00" {
		t.Fatalf("el 303 del trimestre no recoge las hipótesis: %v", casillas)
	}
	for _, mala := range []Hipotesis{{Tipo: "bien", Fecha: "2026-01-01"}, {Tipo: "gasto", Fecha: "01/01/2026"}, {Tipo: "gasto", Fecha: "2026-01-01", TipoIVA: "veintiuno"}} {
		if _, err := mala.Anotacion(1); err == nil {
			t.Errorf("admitió %+v", mala)
		}
	}
}

func TestUnGastoSinFacturaYUnBienSalenConSuForma(t *testing.T) {
	sinFactura := &jsonorden.Object{}
	for _, par := range [][2]string{{"Tipo ID Emisor", "NIF"}, {"ID Emisor", "00000000T"}, {"Fecha operación", "31/03/2026"}, {"Actividad 1", "276300"},
		{"Concepto 1", "640 - Seguridad Social a cargo del titular"}, {"Línea 1", "2"}, {"Importe gasto IRPF 1", "294,00 €"}, {"Subcapítulo", "2.2 - Gastos sin factura"}} {
		sinFactura.Set(par[0], par[1])
	}
	alta := &jsonorden.Object{}
	for _, par := range [][2]string{{"Referencia bien", "PC-01"}, {"Fecha operación", "04/12/2025"}, {"Tipo operación", "Alta"}, {"Tipo bien", "I - Equipos para procesos de información"},
		{"Descripción", "Ordenador"}, {"Titularidad", "Propiedad"}} {
		alta.Set(par[0], par[1])
	}
	correcto := "Correcto"
	libro := DelLibro([]*registros.Lroe{
		{ID: "g", Tipo: "gasto", EjercicioDerivadoFecha: 2026, Fecha: "2026-03-31", EstadoLroe: &correcto, CamposOrigen: sinFactura,
			DocumentosOriginales: []registros.Link{{Fuente: "src-1"}, {Fuente: "src-sin-ruta"}}},
		{ID: "b", Tipo: "bien", EjercicioDerivadoFecha: 2025, Fecha: "2025-12-04", EstadoLroe: &correcto, CamposOrigen: alta},
	}, map[string]string{"src-1": "originales/gastos-sin-factura/cuota-marzo.pdf"})
	g := libro.Gastos[0]
	if g.Clase != "sin_factura" || g.Total != 29400 || len(g.Lineas) != 1 || g.Lineas[0].Linea != 2 || g.Lineas[0].Concepto != "640" ||
		len(g.Documentos) != 1 || g.Documentos[0] != "originales/gastos-sin-factura/cuota-marzo.pdf" {
		t.Fatalf("gasto sin factura: %+v", g)
	}
	b := libro.Bienes[0]
	if b.Operacion != "alta" || b.Fecha != "2025-12-04" || b.TipoBien != "I" || b.Referencia != "PC-01" || b.Documentos == nil {
		t.Fatalf("bien: %+v", b)
	}
}

func TestLasCasillasDePorcentajeNoSeLeenComoImportes(t *testing.T) {
	casillas := &jsonorden.Object{}
	casillas.Set("27", "1.234,56")
	casillas.Set("32", "100,00")
	casillas.Set("01", "00000000T")
	leidas := Casillas("303", casillas)
	if leidas["27"] != int64(123456) || leidas["32"] != "100,00" || leidas["01"] != "00000000T" {
		t.Fatalf("casillas: %#v", leidas)
	}
	if anual := Casillas("390", casillas); anual["32"] != int64(10000) {
		t.Fatalf("la 32 del 390 es un importe: %#v", anual)
	}
}

func TestUnExpedienteLlevaTodosSusCamposALaColeccion(t *testing.T) {
	var origen expedientes.Expediente
	campos := reflect.ValueOf(&origen).Elem()
	for i := range campos.NumField() {
		switch campo := campos.Field(i); campo.Kind() {
		case reflect.String:
			campo.SetString("x")
		case reflect.Int:
			campo.SetInt(1)
		case reflect.Bool:
			campo.SetBool(true)
		}
	}
	importe := "12.34"
	origen.ResultadoDeclarado, origen.ResultadoLibro = &importe, &importe
	origen.Pago = &expedientes.PagoDeclaracion{Estado: "x", Importe: importe, Fecha: "x", Referencia: "x"}
	destino, err := DeExpediente(origen)
	if err != nil {
		t.Fatal(err)
	}
	var deOrigen, deDestino map[string]any
	for valor, mapa := range map[any]*map[string]any{origen: &deOrigen, destino: &deDestino} {
		cuerpo, err := json.Marshal(valor)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(cuerpo, mapa); err != nil {
			t.Fatal(err)
		}
	}
	if len(deOrigen) != campos.NumField() {
		t.Fatalf("el expediente de origen tiene %d campos y salen %d en JSON", campos.NumField(), len(deOrigen))
	}
	for clave := range deOrigen {
		if valor, ok := deDestino[clave]; !ok || valor == nil || valor == "" || valor == false || valor == float64(0) {
			t.Errorf("%s no llega a la colección de expedientes: %v", clave, valor)
		}
	}
}
