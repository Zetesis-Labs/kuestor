package lroe

import (
	"maps"
	"strings"
	"testing"
)

var tele = FacturaRecibida{EmisorNIF: "A00000006", EmisorNombre: "FABRICANTE SA", Numero: "5200259170", FechaExpedicion: "2024-06-08",
	FechaRecepcion: "2024-06-08", TipoFactura: "F1", Descripcion: "Pantalla de 55 pulgadas", Clave: "01", ImporteTotal: "653.64",
	Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "R", "ReferenciaBien": "PANTALLA", "InversionSujetoPasivo": "N",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N", "BaseImponible": "540.20", "TipoImpositivo": "21.00",
		"CuotaIVASoportada": "113.44", "CuotaIVADeducible": "113.44"}}}

var alfombrilla = FacturaRecibida{EmisorPais: "LU", EmisorTipoID: "02", EmisorID: "LU12345678", EmisorNombre: "MERCADO EN LINEA SARL",
	Serie: "DS-AEU-INV-ES-2024", Numero: "1234567", FechaExpedicion: "2024-08-29", FechaRecepcion: "2024-08-29", TipoFactura: "F2",
	Descripcion: "Alfombrilla de ratón", Clave: "01", ImporteTotal: "15.29",
	Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N", "Concepto": "602", "InversionSujetoPasivo": "N",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N", "BaseImponible": "12.64", "TipoImpositivo": "21.00",
		"CuotaIVASoportada": "2.65", "CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "12.64"}}}

func TestUnaFacturaNuevaSeEscribeConElTipoDeUnGastoYMuestraCadaCampo(t *testing.T) {
	data, escritos, err := EscribirAltaGastos(ana, "2024", []FacturaRecibida{tele, alfombrilla})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	root, _ := parse(data)
	if root.texto("Cabecera/Operacion") != Alta || root.texto("Cabecera/Subcapitulo") != "2.1" {
		t.Errorf("cabecera %+v", root.hijo("Cabecera"))
	}
	gastos := root.hijo("Gastos").todos("Gasto")
	if gastos[1].texto("EmisorFacturaRecibida/IDOtro/IDType") != "02" || gastos[1].texto("CabeceraFactura/SerieFactura") != "DS-AEU-INV-ES-2024" ||
		gastos[1].texto("CabeceraFactura/FechaRecepcion") != "29-08-2024" {
		t.Errorf("%+v", gastos[1])
	}
	if escritos[0].Clave != "2.1|A00000006||5200259170|2024-06-08" || escritos[1].Clave != "2.1|LU12345678|DS-AEU-INV-ES-2024|1234567|2024-08-29" ||
		escritos[1].Titulo != "MERCADO EN LINEA SARL · 1234567" {
		t.Errorf("%+v", escritos)
	}
	campos := map[string]string{}
	for _, c := range escritos[1].Cambios {
		if c.Antes != "" {
			t.Errorf("en un alta todo es nuevo: %+v", c)
		}
		campos[c.Campo] = c.Despues
	}
	if campos["Línea 1 · CuotaIVADeducible"] != "0.00" || campos["TipoFactura"] != "F2" || campos["ImporteTotalFactura"] != "15.29" {
		t.Errorf("%+v", escritos[1].Cambios)
	}
	anotados, _ := LeerGastosRecibidos(comoConsultaDeGastos(data))
	if d, err := VerificarGastosConFactura(data, anotados); err != nil || len(d) != 0 {
		t.Errorf("la verificación del alta usa la misma comparación: %+v %v", d, err)
	}
}

var abono = FacturaRecibida{EmisorNIF: "A00000006", EmisorNombre: "FABRICANTE SA", Serie: "AB", Numero: "77", FechaExpedicion: "2024-07-01",
	FechaOperacion: "2024-06-28", FechaRecepcion: "2024-07-02", TipoFactura: "F1", Descripcion: "Abono de la pantalla", Clave: "01",
	ImporteTotal: "-653.64", Rectificativa: &Rectificativa{Codigo: "R1", Tipo: "I", Rectificadas: []FacturaRectificada{
		{Numero: "5200259170", Fecha: "2024-06-08"}}},
	Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "R", "ReferenciaBien": "PANTALLA", "InversionSujetoPasivo": "N",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N", "BaseImponible": "-540.20", "TipoImpositivo": "21.00",
		"CuotaIVASoportada": "-113.44", "CuotaIVADeducible": "-113.44"}}}

func TestUnAbonoRecibidoSeEscribeComoRectificativa(t *testing.T) {
	data, _, err := EscribirAltaGastos(ana, "2024", []FacturaRecibida{abono})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	root, _ := parse(data)
	cabecera := root.hijo("Gastos").todos("Gasto")[0].hijo("CabeceraFactura")
	if cabecera.texto("FechaOperacion") != "28-06-2024" || cabecera.texto("FacturaRectificativa/Codigo") != "R1" ||
		cabecera.texto("FacturaRectificativa/Tipo") != "I" ||
		cabecera.texto("FacturasRectificadasSustituidas/IDFacturaRectificadaSustituida/NumFactura") != "5200259170" ||
		cabecera.texto("FacturasRectificadasSustituidas/IDFacturaRectificadaSustituida/FechaExpedicionFactura") != "08-06-2024" {
		t.Errorf("%s", data)
	}
}

func TestRechazaFacturasNuevasMalFormadas(t *testing.T) {
	con := func(f FacturaRecibida, cambiar func(*FacturaRecibida)) FacturaRecibida {
		f.Lineas = []map[string]string{maps.Clone(f.Lineas[0])}
		cambiar(&f)
		return f
	}
	casos := []struct {
		nombre  string
		factura FacturaRecibida
		error   string
	}{
		{"sin identificación con IVA deducible", con(alfombrilla, func(f *FacturaRecibida) { f.Lineas[0]["CuotaIVADeducible"] = "2.65" }), "B4_2000127"},
		{"NIF y otro documento a la vez", con(tele, func(f *FacturaRecibida) { f.EmisorID, f.EmisorTipoID = "X1", "02" }), "emisor"},
		{"pasaporte sin país", con(alfombrilla, func(f *FacturaRecibida) { f.EmisorTipoID, f.EmisorPais = "03", "" }), "B4_2000012"},
		{"número de más de 20", con(alfombrilla, func(f *FacturaRecibida) { f.Numero = "DS-AEU-INV-ES-2024-1234567" }), "Numero"},
		{"recibida en otro ejercicio", con(tele, func(f *FacturaRecibida) { f.FechaRecepcion = "2025-01-02" }), "B4_2000108"},
		{"recibida antes de expedirse", con(tele, func(f *FacturaRecibida) { f.FechaRecepcion = "2024-06-01" }), "B4_2000109"},
		{"total que no cuadra", con(tele, func(f *FacturaRecibida) { f.ImporteTotal = "660.00" }), "total"},
		{"campo desconocido", con(tele, func(f *FacturaRecibida) { f.Lineas[0]["Cuota"] = "1.00" }), "Cuota"},
		{"línea sin base", con(tele, func(f *FacturaRecibida) { delete(f.Lineas[0], "BaseImponible") }), "BaseImponible"},
		{"cuota que no es base por tipo", con(tele, func(f *FacturaRecibida) {
			f.Lineas[0]["CuotaIVASoportada"], f.Lineas[0]["CuotaIVADeducible"] = "100.00", "100.00"
		}), "B4_2000124"},
		{"bien sin referencia", con(tele, func(f *FacturaRecibida) { delete(f.Lineas[0], "ReferenciaBien") }), "B4_2000115"},
		{"tipo de factura inventado", con(tele, func(f *FacturaRecibida) { f.TipoFactura = "F9" }), "TipoFactura"},
		{"abono sin la factura que rectifica", con(tele, func(f *FacturaRecibida) {
			f.ImporteTotal, f.Lineas[0]["BaseImponible"], f.Lineas[0]["CuotaIVASoportada"], f.Lineas[0]["CuotaIVADeducible"] = "-653.64", "-540.20", "-113.44", "-113.44"
		}), "rectificativa"},
		{"rectificativa sin serie", con(abono, func(f *FacturaRecibida) { f.Serie = "" }), "B4_2000016"},
		{"tipo que no está en la lista", con(tele, func(f *FacturaRecibida) { f.Lineas[0]["TipoImpositivo"] = "23.00" }), "B4_2000031"},
		{"epígrafe que no está en la lista", con(tele, func(f *FacturaRecibida) { f.Lineas[0]["Epigrafe"] = "999999" }), "B4_2000080"},
		{"base y cuota de distinto signo", con(tele, func(f *FacturaRecibida) {
			f.ImporteTotal, f.Lineas[0]["CuotaIVASoportada"], f.Lineas[0]["CuotaIVADeducible"] = "426.76", "-113.44", "-113.44"
		}), "B4_2000094"},
		{"REBU con deducible", con(tele, func(f *FacturaRecibida) { f.Clave = "03" }), "B4_2000129"},
		{"clave 09 con NIF español", con(tele, func(f *FacturaRecibida) { f.Clave = "09" }), "B4_2000100"},
		{"inversión del sujeto pasivo en un DUA", con(tele, func(f *FacturaRecibida) {
			f.TipoFactura, f.Lineas[0]["InversionSujetoPasivo"] = "F5", "S"
		}), "B4_2000119"},
		{"inversión del sujeto pasivo en una importación sin DUA", con(tele, func(f *FacturaRecibida) {
			f.Clave, f.Lineas[0]["InversionSujetoPasivo"], f.Lineas[0]["CuotaIVADeducible"] = "13", "S", "0.00"
		}), "B4_2000118"},
		{"operación de hace más de cuatro años", con(tele, func(f *FacturaRecibida) { f.FechaOperacion = "2020-01-01" }), "B4_2000106"},
	}
	for _, caso := range casos {
		if _, _, err := EscribirAltaGastos(ana, "2024", []FacturaRecibida{caso.factura}); err == nil || !strings.Contains(err.Error(), caso.error) {
			t.Errorf("%s: se esperaba %q y hubo %v", caso.nombre, caso.error, err)
		}
	}
	if _, _, err := EscribirAltaGastos(ana, "2024", []FacturaRecibida{tele, tele}); err == nil || !strings.Contains(err.Error(), "repetida") {
		t.Errorf("factura repetida: %v", err)
	}
}

// comoConsultaDeGastos es la respuesta de consulta que daría el servicio si anotó tal cual cada gasto de una petición.
func comoConsultaDeGastos(peticion []byte) []byte {
	body := string(peticion)
	gastos := body[strings.Index(body, "<Gastos>") : strings.Index(body, "</Gastos>")+len("</Gastos>")]
	gastos = strings.ReplaceAll(gastos, "<Gasto>", "<Gasto><DatosGasto>")
	gastos = strings.ReplaceAll(gastos, "</Gasto>", "</DatosGasto><DatosPresentacion><FechaPresentacionAlta>22-10-2026 18:00:00</FechaPresentacionAlta>"+
		"<NIFPresentadorUltModificacion>12345678Z</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>22-10-2026 18:00:00</FechaPresentacionUltModificacion>"+
		"<ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>")
	return []byte(`<r:LROEPF140GastosConFacturaConsultaRespuesta xmlns:r="x"><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta>` +
		`<ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros>` +
		`<NumRegistrosTotales>2</NumRegistrosTotales></Paginacion></ResultadoConsulta>` + gastos + `</r:LROEPF140GastosConFacturaConsultaRespuesta>`)
}
