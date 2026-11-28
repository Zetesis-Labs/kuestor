package lroe

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

var ane = Obligado{NIF: "79732487C", Nombre: "ANE", Apellido1: "ARRIOLA", Apellido2: "LEJARDI"}

func TestObligadoSaleDelSujetoDelCertificado(t *testing.T) {
	got, err := ObligadoDeCertificado("IDCES-79732487C", "ANE", "ARRIOLA LEJARDI")
	if err != nil || got != ane {
		t.Fatalf("%+v %v", got, err)
	}
	if got.NombreCompleto() != "ARRIOLA LEJARDI ANE" {
		t.Errorf("nombre completo %q", got.NombreCompleto())
	}
	if _, err := ObligadoDeCertificado("79732487C", "ANE", "ARRIOLA"); err == nil {
		t.Error("un número de serie sin IDCES- no identifica a una persona física")
	}
}

func TestCabeceraDeLaConsulta(t *testing.T) {
	got := Cabecera(ane, Gastos, "2026")
	want := `{"con":"LROE","apa":"2.1","inte":{"nif":"79732487C","nrs":"ANE","ap1":"ARRIOLA","ap2":"LEJARDI"},"drs":{"mode":"140","ejer":"2026"}}`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

func TestPeticionDeConsultaDeGastos(t *testing.T) {
	got := string(Peticion(ane, Gastos, "2026", 2))
	want := `<?xml version="1.0" encoding="UTF-8"?>` +
		`<lrpfgcfcp:LROEPF140GastosConFacturaConsultaPeticion xmlns:lrpfgcfcp="https://www.batuz.eus/fitxategiak/batuz/LROE/esquemas/LROE_PF_140_2_1_Gastos_Confactura_ConsultaPeticion_V1_0_0.xsd">` +
		`<Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>2.1</Subcapitulo><Operacion>C00</Operacion>` +
		`<Version>1.0</Version><Ejercicio>2026</Ejercicio><ObligadoTributario><NIF>79732487C</NIF>` +
		`<ApellidosNombreRazonSocial>ARRIOLA LEJARDI ANE</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>` +
		`<FiltroConsultaGastosConFactura><NumPaginaConsulta>2</NumPaginaConsulta></FiltroConsultaGastosConFactura>` +
		`</lrpfgcfcp:LROEPF140GastosConFacturaConsultaPeticion>`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

func TestRutaDeCadaPaginaConsultada(t *testing.T) {
	when := time.Date(2026, 10, 21, 0, 52, 31, 0, time.Local)
	ruta := Ruta(when, Gastos, "2026", 1)
	if ruta != "originales/lroe/servicio/2026-10-21T005231/140-2026-2.1-p1.xml" {
		t.Errorf("ruta %s", ruta)
	}
	if s, ok := DeRuta(ruta); !ok || s.Codigo != "2.1" {
		t.Errorf("subcapítulo de %s: %+v %v", ruta, s.Codigo, ok)
	}
	if _, ok := DeRuta("originales/lroe/servicio/2026-10-21T005231/140-2026-9.9-p1.xml"); ok {
		t.Error("un subcapítulo que no se sabe leer")
	}
}

const respuestaGastos = `<?xml version="1.0" encoding="UTF-8"?>
<lrpfgcfcr:LROEPF140GastosConFacturaConsultaRespuesta xmlns:lrpfgcfcr="https://www.batuz.eus/fitxategiak/batuz/LROE/esquemas/LROE_PF_140_2_1_Gastos_Confactura_ConsultaRespuesta_V1_0_0.xsd">
<Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>2.1</Subcapitulo><Operacion>C00</Operacion><Version>1.0</Version><Ejercicio>2026</Ejercicio>
<ObligadoTributario><NIF>79732487C</NIF><ApellidosNombreRazonSocial>ARRIOLA LEJARDI ANE</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>
<ResultadoConsulta><FechaConsulta>21-10-2026 00:03:21</FechaConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>
<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>3</NumRegistrosTotales></Paginacion></ResultadoConsulta>
<Gastos>
<Gasto><DatosGasto>
<EmisorFacturaRecibida><NIF>B00000034</NIF><ApellidosNombreRazonSocial>Consultoría Galdetu</ApellidosNombreRazonSocial></EmisorFacturaRecibida>
<CabeceraFactura><SerieFactura>2026</SerieFactura><NumFactura>F-26 /1</NumFactura><FechaExpedicionFactura>05-10-2026</FechaExpedicionFactura><FechaOperacion>05-10-2026</FechaOperacion><FechaRecepcion>06-10-2026</FechaRecepcion><TipoFactura>F1</TipoFactura></CabeceraFactura>
<DatosFactura><DescripcionOperacion>Papelería</DescripcionOperacion><Claves><IDClave><ClaveRegimenIvaOpTrascendencia>01</ClaveRegimenIvaOpTrascendencia></IDClave></Claves><ImporteTotalFactura>24.20</ImporteTotalFactura></DatosFactura>
<RentaIVA><DetalleRentaIVA><Epigrafe>276300</Epigrafe><InversionSujetoPasivo>N</InversionSujetoPasivo><BaseImponible>20.00</BaseImponible><TipoImpositivo>21.00</TipoImpositivo><CuotaIVASoportada>4.20</CuotaIVASoportada><CuotaIVADeducible>4.20</CuotaIVADeducible></DetalleRentaIVA></RentaIVA>
</DatosGasto>
<DatosPresentacion><FechaPresentacionAlta>06-10-2026 10:00:00</FechaPresentacionAlta><NIFPresentadorUltModificacion>B00000034</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>06-10-2026 10:00:00</FechaPresentacionUltModificacion><ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>
<Gasto><DatosGasto>
<EmisorFacturaRecibida><IDOtro><CodigoPais>IE</CodigoPais><IDType>02</IDType><ID>IE1234567X</ID></IDOtro><ApellidosNombreRazonSocial>Servicios Irlanda Limited</ApellidosNombreRazonSocial></EmisorFacturaRecibida>
<CabeceraFactura><SerieFactura>2026</SerieFactura><NumFactura>A-2</NumFactura><FechaExpedicionFactura>07-08-2026</FechaExpedicionFactura><FechaRecepcion>07-08-2026</FechaRecepcion><TipoFactura>F1</TipoFactura></CabeceraFactura>
<DatosFactura><DescripcionOperacion>Suscripción</DescripcionOperacion><Claves><IDClave><ClaveRegimenIvaOpTrascendencia>01</ClaveRegimenIvaOpTrascendencia></IDClave></Claves><ImporteTotalFactura>1221.00</ImporteTotalFactura></DatosFactura>
<RentaIVA>
<DetalleRentaIVA><Epigrafe>276300</Epigrafe><Concepto>628</Concepto><InversionSujetoPasivo>N</InversionSujetoPasivo><BaseImponible>100.00</BaseImponible><TipoImpositivo>21.00</TipoImpositivo><CuotaIVASoportada>21.00</CuotaIVASoportada><CuotaIVADeducible>0.00</CuotaIVADeducible><ImporteGastoIRPF>121.00</ImporteGastoIRPF></DetalleRentaIVA>
<DetalleRentaIVA><Epigrafe>276300</Epigrafe><InversionSujetoPasivo>N</InversionSujetoPasivo><BaseImponible>1000.00</BaseImponible><TipoImpositivo>10.00</TipoImpositivo><CuotaIVASoportada>100.00</CuotaIVASoportada><CuotaIVADeducible>100.00</CuotaIVADeducible></DetalleRentaIVA>
</RentaIVA>
</DatosGasto>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>
<Gasto><DatosGasto>
<EmisorFacturaRecibida><NIF>B00000034</NIF><ApellidosNombreRazonSocial>Consultoría Galdetu</ApellidosNombreRazonSocial></EmisorFacturaRecibida>
<CabeceraFactura><NumFactura>X</NumFactura><FechaExpedicionFactura>01-02-2026</FechaExpedicionFactura><FechaRecepcion>01-02-2026</FechaRecepcion><TipoFactura>F1</TipoFactura></CabeceraFactura>
<DatosFactura><DescripcionOperacion>Error</DescripcionOperacion><Claves><IDClave><ClaveRegimenIvaOpTrascendencia>01</ClaveRegimenIvaOpTrascendencia></IDClave></Claves><ImporteTotalFactura>-12.10</ImporteTotalFactura></DatosFactura>
<RentaIVA><DetalleRentaIVA><Epigrafe>276300</Epigrafe><InversionSujetoPasivo>N</InversionSujetoPasivo><BaseImponible>-10.00</BaseImponible></DetalleRentaIVA></RentaIVA>
</DatosGasto>
<SituacionRegistro><EstadoRegistro>Anulado</EstadoRegistro></SituacionRegistro></Gasto>
</Gastos>
</lrpfgcfcr:LROEPF140GastosConFacturaConsultaRespuesta>`

const regimenGeneral = "01 - Operación de régimen general y cualquier otro supuesto que no esté recogido en los siguientes valores. " +
	"En particular este valor se utilizará para el régimen simplificado y el régimen de recargo de equivalencia"

func object(pairs ...string) *jsonorden.Object {
	o := &jsonorden.Object{}
	for i := 0; i < len(pairs); i += 2 {
		o.Set(pairs[i], pairs[i+1])
	}
	return o
}

func TestLeeLosGastosConLasColumnasDeLaExportacionCsv(t *testing.T) {
	page, rows, err := Leer(Gastos, []byte(respuestaGastos))
	if err != nil {
		t.Fatal(err)
	}
	if page != (Pagina{Numero: 1, Total: 1, Registros: 3}) {
		t.Errorf("página %+v", page)
	}
	want := []*jsonorden.Object{
		object("Tipo ID Emisor", "NIF", "ID Emisor", "B00000034",
			"Apellidos y Nombre o Razón Social Emisor", "CONSULTORÍA GALDETU", "Fecha expedición", "05/10/2026",
			"Serie factura", "2026", "Número factura", "F-26 /1", "Importe total", "24,20 €", "Fecha operación", "05/10/2026",
			"Fecha recepción", "06/10/2026", "Tipo factura", "F1 - Factura con identificación del destinatario o de la destinataria",
			"Clave régimen de IVA 1", regimenGeneral, "Actividad 1", "276300", "Inversión sujeto pasivo 1", "N-No",
			"Base imponible 1", "20,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", "4,20 €",
			"Cuota IVA deducible 1", "4,20 €", "Estado", "Correcto"),
		object("Tipo ID Emisor", "02-NIF-IVA", "ID Emisor", "IE1234567X", "Cod. país Emisor", "IE",
			"Apellidos y Nombre o Razón Social Emisor", "SERVICIOS IRLANDA LIMITED", "Fecha expedición", "07/08/2026",
			"Serie factura", "2026", "Número factura", "A-2", "Importe total", "1.221,00 €", "Fecha recepción", "07/08/2026",
			"Tipo factura", "F1 - Factura con identificación del destinatario o de la destinataria",
			"Clave régimen de IVA 1", regimenGeneral, "Actividad 1", "276300", "Concepto 1", "628 - Suministros",
			"Inversión sujeto pasivo 1", "N-No", "Base imponible 1", "100,00 €", "Tipo impositivo 1", "21,00 %",
			"Cuota IVA soportada 1", "21,00 €", "Cuota IVA deducible 1", "0,00 €", "Importe gasto IRPF 1", "121,00 €",
			"Actividad 2", "276300", "Inversión sujeto pasivo 2", "N-No", "Base imponible 2", "1.000,00 €",
			"Tipo impositivo 2", "10,00 %", "Cuota IVA soportada 2", "100,00 €", "Cuota IVA deducible 2", "100,00 €",
			"Estado", "Correcto"),
		object("Tipo ID Emisor", "NIF", "ID Emisor", "B00000034",
			"Apellidos y Nombre o Razón Social Emisor", "CONSULTORÍA GALDETU", "Fecha expedición", "01/02/2026",
			"Número factura", "X", "Importe total", "-12,10 €", "Fecha recepción", "01/02/2026",
			"Tipo factura", "F1 - Factura con identificación del destinatario o de la destinataria",
			"Clave régimen de IVA 1", regimenGeneral, "Actividad 1", "276300", "Inversión sujeto pasivo 1", "N-No",
			"Base imponible 1", "-10,00 €", "Estado", "Anulado"),
	}
	if len(rows) != len(want) {
		t.Fatalf("%d registros", len(rows))
	}
	for i := range want {
		if !reflect.DeepEqual(rows[i].Keys(), want[i].Keys()) {
			t.Errorf("registro %d, columnas\n got %q\nwant %q", i+1, rows[i].Keys(), want[i].Keys())
			continue
		}
		for _, key := range want[i].Keys() {
			g, _ := rows[i].Get(key)
			w, _ := want[i].Get(key)
			if g != w {
				t.Errorf("registro %d, %s: %q, se esperaba %q", i+1, key, g, w)
			}
		}
	}
}

func TestRespuestaSinRegistrosYPaginada(t *testing.T) {
	empty := strings.Replace(respuestaGastos, "<ExistenRegistros>S</ExistenRegistros>", "<ExistenRegistros>N</ExistenRegistros>", 1)
	empty = empty[:strings.Index(empty, "<Paginacion>")] + "</ResultadoConsulta></lrpfgcfcr:LROEPF140GastosConFacturaConsultaRespuesta>"
	page, rows, err := Leer(Gastos, []byte(empty))
	if err != nil || len(rows) != 0 || page != (Pagina{Numero: 1}) {
		t.Errorf("%+v %d %v", page, len(rows), err)
	}
	more := strings.Replace(respuestaGastos, "<NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros>",
		"<NumPaginasTotales>2</NumPaginasTotales><ExistenMasRegistros>S</ExistenMasRegistros>", 1)
	if page, _, _ := Leer(Gastos, []byte(more)); !page.Mas || page.Total != 2 {
		t.Errorf("paginación %+v", page)
	}
}

func TestRechazaRespuestasQueNoSonDelSubcapitulo(t *testing.T) {
	for _, data := range []string{"no es xml", strings.ReplaceAll(respuestaGastos, "GastosConFacturaConsultaRespuesta", "IngresosConFacturaConSGConsultaRespuesta"),
		strings.Replace(respuestaGastos, "<BaseImponible>20.00</BaseImponible>", "<BaseImponible>20,00</BaseImponible>", 1)} {
		if _, _, err := Leer(Gastos, []byte(data)); err == nil {
			t.Errorf("se esperaba error con %.60q", data)
		}
	}
}

func compare(t *testing.T, rows, want []*jsonorden.Object) {
	t.Helper()
	if len(rows) != len(want) {
		t.Fatalf("%d registros, se esperaban %d", len(rows), len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(rows[i].Keys(), want[i].Keys()) {
			t.Errorf("registro %d, columnas\n got %q\nwant %q", i+1, rows[i].Keys(), want[i].Keys())
			continue
		}
		for _, key := range want[i].Keys() {
			g, _ := rows[i].Get(key)
			w, _ := want[i].Get(key)
			if g != w {
				t.Errorf("registro %d, %s: %q, se esperaba %q", i+1, key, g, w)
			}
		}
	}
}

const generalTBAI = "01 - Operación de régimen general y cualquier otro supuesto que no esté recogido en los siguientes valores"

func TestLeeElEjemploOficialDeFacturasEmitidasConSoftwareGarante(t *testing.T) {
	data, err := os.ReadFile("testdata/consulta-1.1-ejemplo-batuz.xml")
	if err != nil {
		t.Fatal(err)
	}
	page, rows, err := Leer(IngresosConSG, data)
	if err != nil {
		t.Fatal(err)
	}
	if page != (Pagina{Numero: 1, Total: 1, Registros: 2}) {
		t.Errorf("página %+v", page)
	}
	compare(t, rows, []*jsonorden.Object{
		object("Tipo ID Destinatario", "NIF", "ID Destinatario", "B00000034",
			"Apellidos y Nombre o Razón Social Destinatario", "CONSULTORIA GALDETU", "Fecha expedición", "06/05/2022",
			"Serie factura", "A2022", "Número factura", "0399", "Importe total", "31,46 €", "Clave régimen de IVA 1", generalTBAI,
			"Actividad 1", "197330", "Importe ingreso IRPF/Ganancia patrimonial 1", "26,00 €",
			"D.Fact.: Sujeta no exenta.Tipo no exenta 1", "S1 - Sin inversión del sujeto pasivo",
			"D.Fact.: Sujeta no exenta.Base imponible 1", "26,00 €", "D.Fact.: Sujeta no exenta.Tipo impositivo 1", "21,00 %",
			"D.Fact.: Sujeta no exenta.Cuota impuesto 1", "5,46 €", "Software garante", "S-Sí", "Estado", "Anulado"),
		object("Tipo ID Destinatario", "NIF", "ID Destinatario", "A48012363",
			"Apellidos y Nombre o Razón Social Destinatario", "ACADEMIA ESKOLA", "Fecha expedición", "12/05/2022",
			"Serie factura", "A2022", "Número factura", "0400", "Importe total", "1.936,00 €", "Clave régimen de IVA 1", generalTBAI,
			"Actividad 1", "197330", "Importe ingreso IRPF/Ganancia patrimonial 1", "400,00 €",
			"D.Fact.: Sujeta no exenta.Tipo no exenta 1", "S1 - Sin inversión del sujeto pasivo",
			"D.Fact.: Sujeta no exenta.Base imponible 1", "1.600,00 €", "D.Fact.: Sujeta no exenta.Tipo impositivo 1", "21,00 %",
			"D.Fact.: Sujeta no exenta.Cuota impuesto 1", "336,00 €", "Software garante", "S-Sí", "Estado", "Anulado"),
	})
}

const respuestaIngresosSinSG = `<?xml version="1.0" encoding="UTF-8"?>
<r:LROEPF140IngresosConFacturaSinSGConsultaRespuesta xmlns:r="x">
<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>
<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta>
<Ingresos><Ingreso><DatosIngreso>
<Factura>
<Destinatarios><IDDestinatario><IDOtro><CodigoPais>FR</CodigoPais><IDType>02</IDType><ID>FR12345678901</ID></IDOtro><ApellidosNombreRazonSocial>Client France</ApellidosNombreRazonSocial></IDDestinatario></Destinatarios>
<EmitidaPorTercerosODestinatario>N</EmitidaPorTercerosODestinatario>
<CabeceraFactura><SerieFactura>B</SerieFactura><NumFactura>7</NumFactura><FechaExpedicionFactura>30-06-2026</FechaExpedicionFactura>
<FacturaEmitidaSustitucionSimplificada>N</FacturaEmitidaSustitucionSimplificada><AsientoResumen>N</AsientoResumen>
<FacturaRectificativa><Codigo>R1</Codigo><Tipo>I</Tipo></FacturaRectificativa></CabeceraFactura>
<DatosFactura><FechaOperacion>29-06-2026</FechaOperacion><DescripcionFactura>Servicios</DescripcionFactura><ImporteTotalFactura>1342.00</ImporteTotalFactura>
<RetencionSoportada>150.00</RetencionSoportada><Claves><IDClave><ClaveRegimenIvaOpTrascendencia>01</ClaveRegimenIvaOpTrascendencia></IDClave></Claves></DatosFactura>
<TipoDesglose><DesgloseTipoOperacion>
<PrestacionServicios>
<Sujeta><Exenta><DetalleExenta><CausaExencion>E5</CausaExencion><BaseImponible>100.00</BaseImponible></DetalleExenta></Exenta>
<NoExenta>
<DetalleNoExenta><TipoNoExenta>S1</TipoNoExenta><DesgloseIVA><DetalleIVA><BaseImponible>1000.00</BaseImponible><TipoImpositivo>21.00</TipoImpositivo><CuotaImpuesto>210.00</CuotaImpuesto></DetalleIVA>
<DetalleIVA><BaseImponible>20.00</BaseImponible><TipoImpositivo>10.00</TipoImpositivo><CuotaImpuesto>2.00</CuotaImpuesto><OperacionEnRecargoDeEquivalenciaORegimenSimplificado>N</OperacionEnRecargoDeEquivalenciaORegimenSimplificado></DetalleIVA></DesgloseIVA></DetalleNoExenta>
<DetalleNoExenta><TipoNoExenta>S2</TipoNoExenta><DesgloseIVA><DetalleIVA><BaseImponible>10.00</BaseImponible></DetalleIVA></DesgloseIVA></DetalleNoExenta>
</NoExenta></Sujeta>
<NoSujeta><DetalleNoSujeta><CausaNoSujecion>RL</CausaNoSujecion><Importe>0.00</Importe></DetalleNoSujeta></NoSujeta>
</PrestacionServicios>
</DesgloseTipoOperacion></TipoDesglose>
</Factura>
<Renta><DetalleRenta><Epigrafe>276300</Epigrafe><ImporteIngresoIRPF>1130.00</ImporteIngresoIRPF><CriterioCobrosYPagos>N</CriterioCobrosYPagos></DetalleRenta></Renta>
</DatosIngreso>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Ingreso></Ingresos>
</r:LROEPF140IngresosConFacturaSinSGConsultaRespuesta>`

func TestLeeLasFacturasEmitidasSinSoftwareGaranteConTodoElDesglose(t *testing.T) {
	_, rows, err := Leer(IngresosSinSG, []byte(respuestaIngresosSinSG))
	if err != nil {
		t.Fatal(err)
	}
	p := "D.Prest.Servicios: "
	compare(t, rows, []*jsonorden.Object{object("Tipo ID Destinatario", "02-NIF-IVA", "ID Destinatario", "FR12345678901",
		"Cod. país Destinatario", "FR", "Apellidos y Nombre o Razón Social Destinatario", "CLIENT FRANCE",
		"Fecha expedición", "30/06/2026", "Serie factura", "B", "Número factura", "7", "Fecha operación", "29/06/2026",
		"Importe total", "1.342,00 €", "Retención soportada", "150,00 €",
		"Clave régimen de IVA 1", "01 - Operación de régimen general y cualquier otro supuesto que no esté recogido en los siguientes valores",
		"Asiento resumen", "N-No", "Emisor de la factura", "N - Factura emitida por el propio emisor o emisora",
		"Fact. emitida en sustitución de fact. simplificada", "N-No",
		"Código rectificativa", "R1 - Factura rectificativa: error fundado en derecho y Art. 80 Uno, Dos y Seis de la Norma Foral del IVA",
		"Tipo rectificativa", "I - Factura rectificativa por diferencias",
		"Actividad 1", "276300", "Importe ingreso IRPF/Ganancia patrimonial 1", "1.130,00 €", "Criterio de cobros y pagos 1", "N-No",
		p+"Sujeta exenta.Causa 1", "E5 - Exenta por el artículo 25 de la Norma Foral del IVA",
		p+"Sujeta exenta.Base imponible exenta 1", "100,00 €",
		p+"Sujeta no exenta.Tipo no exenta 1", "S1 - Sin inversión del sujeto pasivo", p+"Sujeta no exenta.Base imponible 1", "1.000,00 €",
		p+"Sujeta no exenta.Tipo impositivo 1", "21,00 %", p+"Sujeta no exenta.Cuota impuesto 1", "210,00 €",
		p+"Sujeta no exenta.Tipo no exenta 2", "S1 - Sin inversión del sujeto pasivo", p+"Sujeta no exenta.Base imponible 2", "20,00 €",
		p+"Sujeta no exenta.Tipo impositivo 2", "10,00 %", p+"Sujeta no exenta.Cuota impuesto 2", "2,00 €",
		p+"Sujeta no exenta.Op. recargo de equivalencia o régimen simplificado 2", "N-No",
		p+"Sujeta no exenta.Tipo no exenta 3", "S2 - Con inversión del sujeto pasivo", p+"Sujeta no exenta.Base imponible 3", "10,00 €",
		p+"No sujeta.Causa no sujeción 1", "RL - No sujeto por reglas de localización", p+"No sujeta.Importe 1", "0,00 €",
		"Software garante", "N-No", "Estado", "Correcto")})
}

func TestLeeLosGastosSinFactura(t *testing.T) {
	data := `<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosSinFacturaConsultaRespuesta xmlns:r="x">
<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>
<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>2</NumRegistrosTotales></Paginacion></ResultadoConsulta>
<Gastos>
<Gasto><DatosGasto><ContraparteDeclaradaProveedora><NIF>B00000034</NIF><ApellidosNombreRazonSocial>Tesorería General</ApellidosNombreRazonSocial></ContraparteDeclaradaProveedora>
<FechaOperacion>31-01-2026</FechaOperacion><Renta><Epigrafe>276300</Epigrafe><Concepto>64201</Concepto><Linea>1</Linea><ImporteGastoIRPF>294.00</ImporteGastoIRPF></Renta></DatosGasto>
<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>
<Gasto><DatosGasto><FechaOperacion>28-01-2026</FechaOperacion><Renta><Epigrafe>197330</Epigrafe><Concepto>631</Concepto><Linea>1</Linea>
<ImporteGastoIRPF>133.46</ImporteGastoIRPF><CriterioCobrosYPagos>N</CriterioCobrosYPagos></Renta></DatosGasto>
<SituacionRegistro><EstadoRegistro>Anulado</EstadoRegistro></SituacionRegistro></Gasto>
</Gastos></r:LROEPF140GastosSinFacturaConsultaRespuesta>`
	_, rows, err := Leer(GastosSinFactura, []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	subchapter := "2.2 - Gastos sin factura y periodificaciones"
	compare(t, rows, []*jsonorden.Object{
		object("Tipo ID Emisor", "NIF", "ID Emisor", "B00000034", "Apellidos y Nombre o Razón Social Emisor", "TESORERÍA GENERAL",
			"Fecha operación", "31/01/2026", "Actividad 1", "276300",
			"Concepto 1", "64201 - Seguridad social a cargo de la empresa: autónomos", "Línea 1", "1",
			"Importe gasto IRPF 1", "294,00 €", "Subcapítulo", subchapter, "Estado", "Correcto"),
		object("Fecha operación", "28/01/2026", "Actividad 1", "197330", "Concepto 1", "631 - Otros servicios", "Línea 1", "1",
			"Importe gasto IRPF 1", "133,46 €", "Criterio de cobros y pagos 1", "N-No", "Subcapítulo", subchapter, "Estado", "Anulado"),
	})
}
