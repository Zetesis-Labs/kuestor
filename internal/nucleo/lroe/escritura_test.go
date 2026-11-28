package lroe

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var ana = Obligado{NIF: "12345678Z", Nombre: "ANA", Apellido1: "PRUEBA", Apellido2: "GOMEZ"}

var oepm = GastoSinFactura{FechaOperacion: "2026-01-28", Epigrafe: "276300", Concepto: "631", Linea: 1, Importe: "133.46"}

func sameTree(t *testing.T, path string, got, want *nodo) {
	t.Helper()
	if got.nombre != want.nombre || got.valor != want.valor || len(got.hijos) != len(want.hijos) {
		t.Fatalf("%s: %s=%q con %d hijos; se esperaba %s=%q con %d hijos", path, got.nombre, got.valor, len(got.hijos),
			want.nombre, want.valor, len(want.hijos))
	}
	for i := range got.hijos {
		sameTree(t, path+"/"+got.nombre, got.hijos[i], want.hijos[i])
	}
}

func validate(t *testing.T, schema string, data []byte) {
	t.Helper()
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		t.Skip("sin xmllint")
	}
	path := filepath.Join(t.TempDir(), "peticion.xml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(xmllint, "--noout", "--schema", filepath.Join("esquemas", schema), path).CombinedOutput()
	if err != nil {
		t.Fatalf("xmllint: %v\n%s", err, output)
	}
}

func TestElAltaDeGastosSinFacturaEsLaQueAceptoElServicio(t *testing.T) {
	data, err := EscribirGastosSinFactura(ana, "2026", Alta, []GastoSinFactura{oepm})
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := os.ReadFile("testdata/alta-2.2-oepm-aceptada.xml")
	if err != nil {
		t.Fatal(err)
	}
	got, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := parse(accepted)
	sameTree(t, "", got, want)
	if !strings.HasPrefix(string(data), `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Errorf("sin declaración XML: %s", data[:40])
	}
	validate(t, "LROE_PF_140_2_2_Gastos_Sinfactura_AltaModifPeticion_V1_0_2.xsd", data)
}

func TestLaModificacionYLaAnulacionCumplenElEsquema(t *testing.T) {
	reta := GastoSinFactura{FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "431.37"}
	modified, err := EscribirGastosSinFactura(ana, "2026", Modificacion, []GastoSinFactura{oepm, reta})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(modified), "<Operacion>M00</Operacion>") || strings.Count(string(modified), "<Gasto>") != 2 {
		t.Errorf("modificación: %s", modified)
	}
	validate(t, "LROE_PF_140_2_2_Gastos_Sinfactura_AltaModifPeticion_V1_0_2.xsd", modified)
	cancelled, err := AnularGastosSinFactura(ana, "2026", []GastoSinFactura{reta})
	if err != nil {
		t.Fatal(err)
	}
	want := "<Gastos><Gasto><IDGasto><FechaOperacion>28-02-2026</FechaOperacion><Epigrafe>276300</Epigrafe><Concepto>64201</Concepto>" +
		"<Linea>1</Linea></IDGasto></Gasto></Gastos>"
	if !strings.Contains(string(cancelled), "<Operacion>AN0</Operacion>") || !strings.Contains(string(cancelled), want) {
		t.Errorf("anulación: %s", cancelled)
	}
	validate(t, "LROE_PF_140_2_2_Gastos_Sinfactura_AnulacionPeticion_V1_0_0.xsd", cancelled)
}

func TestRechazaGastosQueElServicioNoAdmitiria(t *testing.T) {
	cases := map[string]GastoSinFactura{
		"fecha fuera del ejercicio":             {FechaOperacion: "2025-12-31", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "431.37"},
		"fecha mal formada":                     {FechaOperacion: "28/02/2026", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "431.37"},
		"concepto desconocido":                  {FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "999", Linea: 1, Importe: "431.37"},
		"importe con coma":                      {FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "431,37"},
		"importe sin céntimos":                  {FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "427"},
		"línea cero":                            {FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "64201", Linea: 0, Importe: "431.37"},
		"epígrafe con letras":                   {FechaOperacion: "2026-02-28", Epigrafe: "27A", Concepto: "64201", Linea: 1, Importe: "431.37"},
		"B4_2000080 epígrafe fuera de la lista": {FechaOperacion: "2026-02-28", Epigrafe: "999999", Concepto: "64201", Linea: 1, Importe: "431.37"},
		"B4_2000151 importe cero":               {FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "64201", Linea: 1, Importe: "0.00"},
		"B4_2000116 concepto que pide un bien":  {FechaOperacion: "2026-02-28", Epigrafe: "276300", Concepto: "680", Linea: 1, Importe: "10.00"},
	}
	for name, gasto := range cases {
		if _, err := EscribirGastosSinFactura(ana, "2026", Alta, []GastoSinFactura{gasto}); err == nil {
			t.Errorf("%s: aceptado", name)
		}
	}
	if _, err := EscribirGastosSinFactura(ana, "2026", Alta, []GastoSinFactura{oepm, oepm}); err == nil || !strings.Contains(err.Error(), "repetid") {
		t.Errorf("duplicado: %v", err)
	}
	if _, err := EscribirGastosSinFactura(ana, "2026", "C00", []GastoSinFactura{oepm}); err == nil {
		t.Error("operación de consulta aceptada como escritura")
	}
	if _, err := EscribirGastosSinFactura(ana, "2026", Alta, nil); err == nil {
		t.Error("petición vacía aceptada")
	}
}

func TestLaClaveDeUnGastoSinFacturaEsSuIDGasto(t *testing.T) {
	if got := oepm.ID(); got != "2.2|2026-01-28|276300|631|1" {
		t.Errorf("ID %q", got)
	}
}

func TestLeeLaRespuestaDelAlta(t *testing.T) {
	data, err := os.ReadFile("testdata/respuesta-alta-2.2-oepm.xml")
	if err != nil {
		t.Fatal(err)
	}
	presentation, results, err := LeerRespuestaGastosSinFactura(data)
	if err != nil {
		t.Fatal(err)
	}
	if presentation.Fecha != "2026-10-21T22:16:52" || presentation.NIF != "12345678Z" {
		t.Errorf("presentación %+v", presentation)
	}
	if len(results) != 1 || results[0].ID != oepm.ID() || results[0].Estado != "Correcto" || results[0].Codigo != "" {
		t.Errorf("resultados %+v", results)
	}
	rejected := strings.Replace(string(data), "<EstadoRegistro>Correcto</EstadoRegistro>",
		"<EstadoRegistro>Incorrecto</EstadoRegistro><CodigoErrorRegistro>B4_2000003</CodigoErrorRegistro>"+
			"<DescripcionErrorRegistroES>Registro duplicado</DescripcionErrorRegistroES>", 1)
	_, results, err = LeerRespuestaGastosSinFactura([]byte(rejected))
	if err != nil || results[0].Estado != "Incorrecto" || results[0].Codigo != "B4_2000003" || results[0].Descripcion != "Registro duplicado" {
		t.Errorf("rechazo: %+v %v", results, err)
	}
	if _, _, err := LeerRespuestaGastosSinFactura([]byte(emptyConsulta)); err == nil {
		t.Error("una respuesta de consulta se leyó como respuesta de alta")
	}
}

const emptyConsulta = `<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosSinFacturaConsultaRespuesta xmlns:r="x">` +
	`<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta>` +
	`</r:LROEPF140GastosSinFacturaConsultaRespuesta>`

func TestRecuperaElGastoTipadoDesdeLasColumnasDelCsv(t *testing.T) {
	row := object("Fecha operación", "28/01/2026", "Actividad 1", "276300", "Concepto 1", "631 - Otros servicios", "Línea 1", "1",
		"Importe gasto IRPF 1", "1.133,46 €", "Subcapítulo", "2.2 - Gastos sin factura y periodificaciones", "Estado", "Correcto")
	got, err := GastoSinFacturaDeFila(row)
	if err != nil {
		t.Fatal(err)
	}
	want := GastoSinFactura{FechaOperacion: "2026-01-28", Epigrafe: "276300", Concepto: "631", Linea: 1, Importe: "1133.46"}
	if got != want {
		t.Errorf("%+v", got)
	}
	if _, err := GastoSinFacturaDeFila(object("Fecha expedición", "28/01/2026", "Subcapítulo", "2.1 - Gastos con factura")); err == nil {
		t.Error("un gasto con factura se leyó como gasto sin factura")
	}
}
