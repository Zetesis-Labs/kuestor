package lroe

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const esquemaAltaGastos = "LROE_PF_140_2_1_Gastos_Confactura_AltaModifPeticion_V1_0_2.xsd"

func gastosDePrueba(t *testing.T) []GastoRecibido {
	t.Helper()
	data, err := os.ReadFile("testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	gastos, err := LeerGastosRecibidos(data)
	if err != nil {
		t.Fatal(err)
	}
	return gastos
}

func correctos(gastos []GastoRecibido) []GastoRecibido {
	return slices.DeleteFunc(slices.Clone(gastos), func(g GastoRecibido) bool { return g.Estado != "Correcto" })
}

func porClave(t *testing.T, gastos []GastoRecibido, clave string) GastoRecibido {
	t.Helper()
	for _, g := range gastos {
		if g.Clave == clave {
			return g
		}
	}
	t.Fatalf("no está %s", clave)
	return GastoRecibido{}
}

const (
	claveUno         = "2.1|B00000001|2024|F-1|2024-05-27"
	claveTienda      = "2.1|B00000002|2024|4729|2024-10-20"
	claveExtranjera  = "2.1|IE0000001X|2024|UA1|2024-11-03"
	claveRectifica   = "2.1|B00000003|2024|T2-1|2024-12-25"
	claveAnulada     = "2.1|B00000004|2024|X-9|2024-12-01"
	claveGasolinera  = "2.1|A00000005|2024|010203/1/24/000111-2|2024-04-12"
	conceptoCompras  = "602"
	conceptoServicio = "629"
)

func TestLeeCadaFacturaRecibidaConSuClaveSuEstadoYSusLineas(t *testing.T) {
	gastos := gastosDePrueba(t)
	var claves []string
	for _, g := range gastos {
		claves = append(claves, g.Clave)
	}
	want := []string{claveUno, claveTienda, claveExtranjera, claveRectifica, claveAnulada, claveGasolinera}
	if !slices.Equal(claves, want) {
		t.Fatalf("claves %v", claves)
	}
	extranjera := porClave(t, gastos, claveExtranjera)
	if extranjera.Estado != "Correcto" || len(extranjera.Detalles()) != 2 || extranjera.Titulo() != "EMPRESA EXTRANJERA LTD · UA1" {
		t.Errorf("%+v %q", extranjera, extranjera.Titulo())
	}
	if porClave(t, gastos, claveAnulada).Estado != "Anulado" {
		t.Error("la anulada se lee como Anulado")
	}
	if _, err := LeerGastosRecibidos([]byte(`<x/>`)); err == nil {
		t.Error("una respuesta que no es del 2.1 tiene que fallar")
	}
}

func TestSinAjustesCadaGastoSeReenviaExactamenteComoEstaAnotado(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	data, escritos, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, nil)
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	root, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	enviados := root.hijo("Gastos").todos("Gasto")
	if len(enviados) != len(gastos) || len(escritos) != len(gastos) {
		t.Fatalf("%d enviados y %d escritos para %d gastos", len(enviados), len(escritos), len(gastos))
	}
	for i, g := range gastos {
		if cambios := diferencias(g.datos, enviados[i]); len(cambios) != 0 {
			t.Errorf("%s cambia sin ajustes: %+v", g.Clave, cambios)
		}
		if escritos[i].Clave != g.Clave || len(escritos[i].Cambios) != 0 {
			t.Errorf("%+v", escritos[i])
		}
	}
	if root.texto("Cabecera/Operacion") != Modificacion || root.texto("Cabecera/Subcapitulo") != "2.1" || root.texto("Cabecera/Ejercicio") != "2024" {
		t.Errorf("cabecera %+v", root.hijo("Cabecera"))
	}
	if !strings.Contains(string(data), "<ApellidosNombreRazonSocial>TIENDA &amp; CIA SL</ApellidosNombreRazonSocial>") {
		t.Error("el & del nombre tiene que salir escapado")
	}
}

func TestLosAjustesSoloTocanSusCamposYEnElOrdenDelEsquema(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	ajustes := []AjusteGasto{
		{Clave: claveTienda, Lineas: []AjusteLinea{{Linea: 1, Campos: map[string]string{
			"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoServicio, "OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N",
			"CuotaIVADeducible": "10.13", "ImporteGastoIRPF": "101.30"}}}},
		{Clave: claveExtranjera, Lineas: []AjusteLinea{
			{Linea: 1, Campos: map[string]string{"BienAfectoIRPFYOIVA": "I", "ReferenciaBien": "EQUIPO24", "CuotaIVADeducible": "621.85"}},
			{Linea: 2, Campos: map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": "625", "CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "299.00"}},
		}},
		{Clave: claveGasolinera, Lineas: []AjusteLinea{{Linea: 1, Campos: map[string]string{"CuotaIVADeducible": "5.07"}}}},
	}
	data, escritos, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, ajustes)
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	var tienda, extranjera, gasolinera GastoEscrito
	for _, e := range escritos {
		switch e.Clave {
		case claveTienda:
			tienda = e
		case claveExtranjera:
			extranjera = e
		case claveGasolinera:
			gasolinera = e
		default:
			if len(e.Cambios) != 0 {
				t.Errorf("%s sin ajuste cambia: %+v", e.Clave, e.Cambios)
			}
		}
	}
	if len(tienda.Cambios) != 5 || tienda.Cambios[0] != (Cambio{Campo: "Línea 1 · BienAfectoIRPFYOIVA", Antes: "", Despues: "N"}) {
		t.Errorf("tienda %+v", tienda.Cambios)
	}
	if len(extranjera.Cambios) != 7 {
		t.Errorf("extranjera %+v", extranjera.Cambios)
	}
	if gasolinera.Cambios[0] != (Cambio{Campo: "Línea 1 · CuotaIVADeducible", Antes: "10.14", Despues: "5.07"}) {
		t.Errorf("gasolinera %+v", gasolinera.Cambios)
	}
	root, _ := parse(data)
	linea := root.hijo("Gastos").todos("Gasto")[1].camino("RentaIVA").todos("DetalleRentaIVA")[0]
	var orden []string
	for _, h := range linea.hijos {
		orden = append(orden, h.nombre)
	}
	want := []string{"Epigrafe", "BienAfectoIRPFYOIVA", "Concepto", "InversionSujetoPasivo",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado", "BaseImponible", "TipoImpositivo", "CuotaIVASoportada",
		"CuotaIVADeducible", "ImporteGastoIRPF"}
	if !slices.Equal(orden, want) {
		t.Errorf("orden %v", orden)
	}
}

func TestUnaRectificativaPorDiferenciasPasaANegativoEntera(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	ajustes := []AjusteGasto{{Clave: claveRectifica, InvertirSigno: true, Lineas: []AjusteLinea{
		{Linea: 1, Campos: map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoServicio, "CuotaIVADeducible": "-0.27", "ImporteGastoIRPF": "-2.70"}},
		{Linea: 2, Campos: map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoServicio, "CuotaIVADeducible": "-1.10", "ImporteGastoIRPF": "-11.00"}},
	}}}
	data, escritos, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{porClave(t, gastos, claveRectifica)}, ajustes)
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	root, _ := parse(data)
	gasto := root.hijo("Gastos").hijo("Gasto")
	if gasto.texto("DatosFactura/ImporteTotalFactura") != "-15.07" {
		t.Errorf("total %q", gasto.texto("DatosFactura/ImporteTotalFactura"))
	}
	lineas := gasto.camino("RentaIVA").todos("DetalleRentaIVA")
	if lineas[1].texto("BaseImponible") != "-11.00" || lineas[1].texto("CuotaIVASoportada") != "-1.10" || lineas[1].texto("TipoImpositivo") != "10.00" {
		t.Errorf("línea 2 %+v", lineas[1])
	}
	if got := len(escritos[0].Cambios); got != 5+8 {
		t.Errorf("%d cambios: %+v", got, escritos[0].Cambios)
	}

	_, _, err = EscribirGastosConFactura(ana, "2024", Modificacion, gastos,
		[]AjusteGasto{{Clave: claveTienda, InvertirSigno: true}})
	if err == nil || !strings.Contains(err.Error(), "rectificativa por diferencias") {
		t.Errorf("invertir una factura que no es rectificativa: %v", err)
	}
}

func TestRechazaLoQueBatuzRechazariaYLoQueNoEsUnAjuste(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	linea := func(clave string, n int, campos map[string]string) []AjusteGasto {
		return []AjusteGasto{{Clave: clave, Lineas: []AjusteLinea{{Linea: n, Campos: campos}}}}
	}
	casos := []struct {
		nombre  string
		ajustes []AjusteGasto
		error   string
	}{
		{"campo no ajustable", linea(claveTienda, 1, map[string]string{"BaseImponible": "1.00"}), "no es ajustable"},
		{"línea inexistente", linea(claveTienda, 2, map[string]string{"CuotaIVADeducible": "1.00"}), "línea 2"},
		{"factura fuera de la petición", linea("2.1|X|2024|1|2024-01-01", 1, map[string]string{"CuotaIVADeducible": "1.00"}), "no está entre los gastos"},
		{"concepto con bien de inversión", linea(claveExtranjera, 1, map[string]string{"BienAfectoIRPFYOIVA": "I", "ReferenciaBien": "EQ", "Concepto": "602"}), "B4_2000114"},
		{"gasto sin concepto", linea(claveTienda, 1, map[string]string{"BienAfectoIRPFYOIVA": "N"}), "B4_2000113"},
		{"bien sin referencia", linea(claveExtranjera, 1, map[string]string{"BienAfectoIRPFYOIVA": "I"}), "B4_2000115"},
		{"concepto que exige bien", linea(claveTienda, 1, map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": "681"}), "B4_2000116"},
		{"referencia en compras", linea(claveTienda, 1, map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoCompras, "ReferenciaBien": "EQ"}), "B4_2000117"},
		{"IRPF sin concepto", linea(claveTienda, 1, map[string]string{"ImporteGastoIRPF": "101.30"}), "B4_2000139"},
		{"deducible mayor que soportada", linea(claveTienda, 1, map[string]string{"CuotaIVADeducible": "10.61"}), "B4_2000125"},
		{"deducible sin cuota soportada", linea(claveUno, 1, map[string]string{"CuotaIVADeducible": "20.66"}), "B4_2000125"},
		{"deducible de otro signo", linea(claveTienda, 1, map[string]string{"CuotaIVADeducible": "-1.00"}), "signo"},
		{"concepto inventado", linea(claveTienda, 1, map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": "999"}), "ConceptoEnum"},
		{"importe sin dos decimales", linea(claveTienda, 1, map[string]string{"CuotaIVADeducible": "10.6"}), "dos decimales"},
		{"dos ajustes de la misma factura", append(linea(claveTienda, 1, map[string]string{"CuotaIVADeducible": "1.00"}), linea(claveTienda, 1, map[string]string{"CuotaIVADeducible": "2.00"})...), "repetido"},
	}
	for _, caso := range casos {
		_, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, caso.ajustes)
		if err == nil || !strings.Contains(err.Error(), caso.error) {
			t.Errorf("%s: se esperaba %q y hubo %v", caso.nombre, caso.error, err)
		}
	}
	if _, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastosDePrueba(t), nil); err == nil || !strings.Contains(err.Error(), "Anulado") {
		t.Errorf("un gasto anulado no se reescribe: %v", err)
	}
	conErrores := slices.Clone(gastos[:1])
	conErrores[0].Estado = "AceptadoConErrores"
	if _, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, conErrores, nil); err != nil {
		t.Errorf("un registro aceptado con errores se corrige con una modificación: %v", err)
	}
	if _, _, err := EscribirGastosConFactura(ana, "2025", Modificacion, gastos, nil); err == nil || !strings.Contains(err.Error(), "ejercicio") {
		t.Errorf("gastos de otro ejercicio: %v", err)
	}
	if _, _, err := EscribirGastosConFactura(ana, "2024", Anulacion, gastos, nil); err == nil {
		t.Error("la anulación no es una escritura de alta o modificación")
	}
}

func TestLaRespuestaDeUnaModificacionDaElEstadoDeCadaFacturaPorSuClave(t *testing.T) {
	data, err := os.ReadFile("testdata/respuesta-modificacion-2.1.xml")
	if err != nil {
		t.Fatal(err)
	}
	presentacion, resultados, err := LeerRespuestaGastosConFactura(data)
	if err != nil {
		t.Fatal(err)
	}
	if presentacion != (Presentacion{Fecha: "2026-10-21T22:40:44", NIF: "12345678Z"}) {
		t.Errorf("%+v", presentacion)
	}
	want := []Resultado{
		{ID: claveTienda, Estado: "Correcto"},
		{ID: claveExtranjera, Estado: "AceptadoConErrores", Codigo: "B4_2000116", Descripcion: "Falta la referencia del bien"},
		{ID: claveRectifica, Estado: "Incorrecto", Codigo: "B4_2000004", Descripcion: "El registro debe existir en el sistema."},
	}
	if !slices.Equal(resultados, want) {
		t.Errorf("%+v", resultados)
	}
	if _, _, err := LeerRespuestaGastosConFactura([]byte(`<LROEPF140GastosSinFacturaAltaModifRespuesta/>`)); err == nil {
		t.Error("una respuesta del 2.2 no es del 2.1")
	}
}

func TestLaVerificacionComparaLoAnotadoConLoEnviado(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	ajustes := []AjusteGasto{{Clave: claveTienda, Lineas: []AjusteLinea{{Linea: 1, Campos: map[string]string{"CuotaIVADeducible": "10.13"}}}}}
	data, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, ajustes)
	if err != nil {
		t.Fatal(err)
	}
	if discrepancias, err := VerificarGastosConFactura(data, gastos); err != nil || len(discrepancias) != 1 ||
		discrepancias[0].Clave != claveTienda || !strings.Contains(discrepancias[0].Detalle, "CuotaIVADeducible") {
		t.Errorf("antes de anotarse, la tienda difiere en el deducible: %+v %v", discrepancias, err)
	}

	sinAjustes, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, nil)
	if err != nil {
		t.Fatal(err)
	}
	if discrepancias, err := VerificarGastosConFactura(sinAjustes, gastos); err != nil || len(discrepancias) != 0 {
		t.Errorf("lo enviado sin ajustes coincide con lo anotado: %+v %v", discrepancias, err)
	}
	if discrepancias, _ := VerificarGastosConFactura(sinAjustes, gastos[1:]); len(discrepancias) != 1 || discrepancias[0].Clave != claveUno ||
		!strings.Contains(discrepancias[0].Detalle, "no está") {
		t.Errorf("una factura que no aparece: %+v", discrepancias)
	}
	anulada := gastos[0]
	anulada.Estado = "AceptadoConErrores"
	if discrepancias, _ := VerificarGastosConFactura(sinAjustes, append([]GastoRecibido{anulada}, gastos[1:]...)); len(discrepancias) != 1 ||
		!strings.Contains(discrepancias[0].Detalle, "AceptadoConErrores") {
		t.Errorf("una factura aceptada con errores: %+v", discrepancias)
	}
}

func TestAntesDeReescribirLaFacturaTieneQueSeguirComoSeCopio(t *testing.T) {
	base := correctos(gastosDePrueba(t))
	claves := []string{claveUno, claveTienda}
	if d := Vigentes(base, base, claves); len(d) != 0 {
		t.Errorf("sin cambios: %+v", d)
	}
	ahora := slices.Clone(base)
	tocada := copiar(ahora[1].datos)
	poner(tocada.camino("RentaIVA").hijo("DetalleRentaIVA"), "CuotaIVADeducible", "10.13")
	ahora[1] = GastoRecibido{Clave: ahora[1].Clave, Estado: "Correcto", datos: tocada}
	d := Vigentes(base, ahora[1:], append(claves, "2.1|X|1|1|2024-01-01"))
	if len(d) != 3 || !strings.Contains(d[0].Detalle, "ya no está") || !strings.Contains(d[1].Detalle, `CuotaIVADeducible: era "" y ahora es "10.13"`) ||
		!strings.Contains(d[2].Detalle, "no está en la consulta") {
		t.Errorf("%+v", d)
	}
}

func TestElEpigrafeSeCorrigeYUnaLineaSinIVASoloSeCompleta(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	ajustes := []AjusteGasto{{Clave: claveUno, Lineas: []AjusteLinea{{Linea: 1, Campos: map[string]string{
		"Epigrafe": "276300", "TipoImpositivo": "21.00", "CuotaIVASoportada": "20.66", "CuotaIVADeducible": "20.66",
		"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoCompras, "ImporteGastoIRPF": "98.40"}}}}}
	data, escritos, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, ajustes)
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	if escritos[0].Cambios[0] != (Cambio{Campo: "Línea 1 · Epigrafe", Antes: "197330", Despues: "276300"}) || len(escritos[0].Cambios) != 7 {
		t.Errorf("%+v", escritos[0].Cambios)
	}
	casos := []struct {
		clave  string
		campos map[string]string
		error  string
	}{
		{claveTienda, map[string]string{"CuotaIVASoportada": "10.00"}, "solo se completa"},
		{claveTienda, map[string]string{"TipoImpositivo": "21.00"}, "solo se completa"},
		{claveUno, map[string]string{"TipoImpositivo": "21.00", "CuotaIVASoportada": "25.00"}, "B4_2000124"},
		{claveUno, map[string]string{"CuotaIVASoportada": "20.66"}, "B4_2000122"},
		{claveUno, map[string]string{"Epigrafe": "27630A"}, "Epigrafe"},
	}
	for _, caso := range casos {
		_, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, []AjusteGasto{{Clave: caso.clave, Lineas: []AjusteLinea{{Linea: 1, Campos: caso.campos}}}})
		if err == nil || !strings.Contains(err.Error(), caso.error) {
			t.Errorf("%v: se esperaba %q y hubo %v", caso.campos, caso.error, err)
		}
	}
}

func TestElOrdenDeLasLineasNoEsUnaDiferenciaPeroSuContenidoSi(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	extranjera := porClave(t, gastos, claveExtranjera)
	data, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{extranjera}, nil)
	if err != nil {
		t.Fatal(err)
	}
	girada := copiar(extranjera.datos)
	renta := girada.hijo("RentaIVA")
	renta.hijos[0], renta.hijos[1] = renta.hijos[1], renta.hijos[0]
	anotada := GastoRecibido{Clave: extranjera.Clave, Estado: "Correcto", datos: girada}
	if d, err := VerificarGastosConFactura(data, []GastoRecibido{anotada}); err != nil || len(d) != 0 {
		t.Errorf("las mismas líneas en otro orden: %+v %v", d, err)
	}
	if d := Vigentes([]GastoRecibido{extranjera}, []GastoRecibido{anotada}, []string{extranjera.Clave}); len(d) != 0 {
		t.Errorf("antes del real, el orden tampoco cuenta: %+v", d)
	}
	poner(renta.hijos[0], "CuotaIVASoportada", "0.01")
	if d, _ := VerificarGastosConFactura(data, []GastoRecibido{anotada}); len(d) != 1 {
		t.Errorf("un importe distinto sí es una diferencia: %+v", d)
	}
}

func correccionTienda(total string, campos map[string]string) []AjusteGasto {
	linea := map[string]string{"BaseImponible": "92.09", "CuotaIVASoportada": "9.21", "BienAfectoIRPFYOIVA": "N", "Concepto": conceptoCompras,
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N", "CuotaIVADeducible": "9.21", "ImporteGastoIRPF": "92.09"}
	for campo, valor := range campos {
		if valor == "-" {
			delete(linea, campo)
		} else {
			linea[campo] = valor
		}
	}
	return []AjusteGasto{{Clave: claveTienda, Correccion: true, ImporteTotal: total, Lineas: []AjusteLinea{{Linea: 1, Campos: linea}}}}
}

func TestUnaCorreccionPoneLaBaseLaCuotaYElTotalDeLaFactura(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	data, escritos, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{porClave(t, gastos, claveTienda)},
		correccionTienda("101.30", nil))
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, data)
	cambios := escritos[0].Cambios
	for _, want := range []Cambio{
		{Campo: "ImporteTotalFactura", Antes: "111.43", Despues: "101.30"},
		{Campo: "Línea 1 · BaseImponible", Antes: "101.30", Despues: "92.09"},
		{Campo: "Línea 1 · CuotaIVASoportada", Antes: "10.13", Despues: "9.21"},
		{Campo: "Línea 1 · CuotaIVADeducible", Antes: "", Despues: "9.21"},
	} {
		if !slices.Contains(cambios, want) {
			t.Errorf("falta %+v en %+v", want, cambios)
		}
	}
	if d, err := VerificarGastosConFactura(data, gastos); err != nil || len(d) != 1 || !strings.Contains(d[0].Detalle, "BaseImponible") {
		t.Errorf("hasta que se anota, la base difiere: %+v %v", d, err)
	}
}

func TestAltaDeTrasladoCambiaSoloRecepcionYConservaIdentidad(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveTienda)
	peticion, err := EscribirAltaTrasladoGasto(ana, "2025", g, "2025-01-15")
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, peticion)
	s := string(peticion)
	if !strings.Contains(s, "<Operacion>A00</Operacion>") || !strings.Contains(s, "<Ejercicio>2025</Ejercicio>") || !strings.Contains(s, "<FechaRecepcion>15-01-2025</FechaRecepcion>") || !strings.Contains(s, "<FechaExpedicionFactura>20-10-2024</FechaExpedicionFactura>") || !strings.Contains(s, "<CuotaIVASoportada>10.13</CuotaIVASoportada>") {
		t.Fatalf("alta destino: %s", s)
	}
	if _, err := EscribirAltaTrasladoGasto(ana, "2024", g, "2024-12-31"); err == nil {
		t.Error("traslado en mismo ejercicio")
	}
	if _, err := EscribirAltaTrasladoGasto(ana, "2025", g, "2024-12-31"); err == nil {
		t.Error("fecha fuera del destino")
	}
}

func TestSinMarcaDeCorreccionNingunAjusteTocaLosImportes(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	sinMarca := correccionTienda("101.30", nil)
	sinMarca[0].Correccion, sinMarca[0].ImporteTotal = false, ""
	if _, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, sinMarca); err == nil || !strings.Contains(err.Error(), "no es ajustable") {
		t.Errorf("la base sin corrección: %v", err)
	}
	soloTotal := []AjusteGasto{{Clave: claveTienda, ImporteTotal: "101.30"}}
	if _, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, soloTotal); err == nil || !strings.Contains(err.Error(), "corrección") {
		t.Errorf("el total sin corrección: %v", err)
	}
}

func TestUnaCorreccionTieneQueCuadrarConLaFactura(t *testing.T) {
	gastos := correctos(gastosDePrueba(t))
	casos := []struct {
		nombre  string
		ajustes []AjusteGasto
		error   string
	}{
		{"total que no es la suma", correccionTienda("111.43", nil), "suma"},
		{"cuota que no es la base por el tipo", correccionTienda("112.09", map[string]string{"CuotaIVASoportada": "20.00", "CuotaIVADeducible": "20.00"}), "B4_2000124"},
		{"gasto IRPF de la base anterior", correccionTienda("101.30", map[string]string{"ImporteGastoIRPF": "-"}), "ImporteGastoIRPF"},
		{"base sin dos decimales", correccionTienda("101.30", map[string]string{"BaseImponible": "92.1"}), "dos decimales"},
		{"total sin dos decimales", correccionTienda("101.3", nil), "dos decimales"},
	}
	for _, caso := range casos {
		_, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, gastos, caso.ajustes)
		if err == nil || !strings.Contains(err.Error(), caso.error) {
			t.Errorf("%s: se esperaba %q y hubo %v", caso.nombre, caso.error, err)
		}
	}
}
