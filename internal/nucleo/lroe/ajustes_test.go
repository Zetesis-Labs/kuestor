package lroe

import (
	"strings"
	"testing"
)

func TestUnaFacturaAnotadaSeEnsenaConSuCabeceraYCadaLineaConSusCampos(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveExtranjera)
	want := Factura{Emisor: "EMPRESA EXTRANJERA LTD", ID: "IE0000001X", Pais: "IE", TipoID: "06", Serie: "2024", Numero: "UA1", Expedicion: "2024-11-03",
		Recepcion: "2024-11-03", Tipo: "F1", Clave: "01", Descripcion: "Equipo y garantía", Total: "3882.05"}
	if got := g.Factura(); got != want {
		t.Errorf("%+v", got)
	}
	detalles := g.Detalles()
	if len(detalles) != 2 || detalles[1]["BaseImponible"] != "299.00" || detalles[0]["Epigrafe"] != "197330" || detalles[0]["Concepto"] != "" {
		t.Errorf("%v", detalles)
	}
	if uno := porClave(t, gastosDePrueba(t), claveUno).Factura(); uno.ID != "B00000001" || uno.Pais != "" {
		t.Errorf("%+v", uno)
	}
}

func ajusteCompleto(clave string) AjusteGasto {
	return AjusteGasto{Clave: clave, Lineas: []AjusteLinea{{Linea: 1, Campos: map[string]string{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N",
		"Concepto": conceptoCompras, "ImporteGastoIRPF": "98.40", "TipoImpositivo": "21.00", "CuotaIVASoportada": "20.66",
		"CuotaIVADeducible": "20.66", "OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N"}}}}
}

// aplicado es la factura como quedaría anotada en el LROE después de enviar el ajuste.
func aplicado(t *testing.T, g GastoRecibido, a AjusteGasto) GastoRecibido {
	t.Helper()
	datos := copiar(g.datos)
	if err := ajustar(datos, a); err != nil {
		t.Fatal(err)
	}
	return GastoRecibido{Clave: g.Clave, Estado: g.Estado, datos: datos}
}

func TestUnAjusteCambiaLoQueFaltaPorAnotarYNadaSiYaEstaAnotado(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveUno)
	a := ajusteCompleto(claveUno)
	cambios, err := g.Cambios(a)
	if err != nil || len(cambios) != 8 {
		t.Fatalf("%v %v", cambios, err)
	}
	if cambios, err := aplicado(t, g, a).Cambios(a); err != nil || len(cambios) != 0 {
		t.Errorf("ya anotado: %v %v", cambios, err)
	}
	otro := ajusteCompleto(claveUno)
	otro.Lineas[0].Campos["CuotaIVASoportada"] = "20.00"
	if _, err := aplicado(t, g, a).Cambios(otro); err == nil || !strings.Contains(err.Error(), "solo se completa si falta") {
		t.Errorf("el IVA soportado anotado no se cambia: %v", err)
	}
	if _, err := g.Cambios(AjusteGasto{Clave: claveUno, Lineas: []AjusteLinea{{Linea: 1, Campos: map[string]string{"ImporteGastoIRPF": "98.40"}}}}); err == nil {
		t.Error("importe IRPF sin concepto")
	}
}

func TestDecidirJuntaLoPedidoConElAjusteQueYaHabia(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveUno)
	pedido := []AjusteLinea{{Linea: 1, Campos: map[string]string{"Epigrafe": "197330", "Concepto": conceptoCompras, "ImporteGastoIRPF": "98.40",
		"BienAfectoIRPFYOIVA": "N", "ReferenciaBien": "", "CuotaIVADeducible": ""}}}
	nuevo, err := g.Decidir(AjusteGasto{}, pedido, " bombillas ")
	if err != nil {
		t.Fatal(err)
	}
	if len(nuevo.Lineas) != 1 || len(nuevo.Lineas[0].Campos) != 3 || nuevo.Lineas[0].Campos["Concepto"] != conceptoCompras ||
		nuevo.Nota != "bombillas" || nuevo.Clave != claveUno {
		t.Errorf("solo entra lo que cambia lo anotado: %+v", nuevo)
	}
	if vacio, err := g.Decidir(AjusteGasto{}, []AjusteLinea{{Linea: 1, Campos: map[string]string{"Epigrafe": "197330"}}}, ""); err != nil || len(vacio.Lineas) != 0 {
		t.Errorf("pedir lo que ya está no es un ajuste: %+v %v", vacio, err)
	}

	previo := ajusteCompleto(claveUno)
	ya := aplicado(t, g, previo)
	igual := []AjusteLinea{{Linea: 1, Campos: map[string]string{"Epigrafe": "276300", "Concepto": conceptoCompras, "ImporteGastoIRPF": "98.40",
		"BienAfectoIRPFYOIVA": "N", "CuotaIVADeducible": "20.66"}}}
	if conservado, err := ya.Decidir(previo, igual, ""); err != nil || len(conservado.Lineas[0].Campos) != 8 {
		t.Errorf("un ajuste ya aplicado se conserva: %+v %v", conservado, err)
	}
	igual[0].Campos["Concepto"] = conceptoServicio
	if cambiado, err := ya.Decidir(previo, igual, ""); err != nil || cambiado.Lineas[0].Campos["Concepto"] != conceptoServicio {
		t.Errorf("otro concepto: %+v %v", cambiado, err)
	}

	for _, malo := range []map[string]string{{"Concepto": "999"}, {"BaseImponible": "1.00"}} {
		if _, err := g.Decidir(AjusteGasto{}, []AjusteLinea{{Linea: 1, Campos: malo}}, ""); err == nil {
			t.Errorf("%v no vale", malo)
		}
	}
	if _, err := g.Decidir(AjusteGasto{}, []AjusteLinea{{Linea: 2, Campos: map[string]string{"Concepto": conceptoCompras}}}, ""); err == nil {
		t.Error("la factura tiene una línea")
	}
}

func TestLasOpcionesDeUnCampoSonSusValoresConDescripcion(t *testing.T) {
	if conceptos := Opciones("Concepto"); conceptos[conceptoCompras] == "" || len(conceptos) < 20 {
		t.Errorf("%v", conceptos)
	}
	if Opciones("BienAfectoIRPFYOIVA")["R"] == "" || Opciones("ImporteGastoIRPF") != nil {
		t.Error("solo los campos con lista tienen opciones")
	}
	Opciones("Concepto")[conceptoCompras] = "otra"
	if Opciones("Concepto")[conceptoCompras] == "otra" {
		t.Error("las opciones son una copia")
	}
}

func TestUnaRectificativaYaEnNegativoTieneSuAjusteAplicado(t *testing.T) {
	g := porClave(t, correctos(gastosDePrueba(t)), claveRectifica)
	a := AjusteGasto{Clave: claveRectifica, InvertirSigno: true, Lineas: []AjusteLinea{
		{Linea: 1, Campos: map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoServicio, "CuotaIVADeducible": "-0.27", "ImporteGastoIRPF": "-2.70"}},
		{Linea: 2, Campos: map[string]string{"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoServicio, "CuotaIVADeducible": "-1.10", "ImporteGastoIRPF": "-11.00"}}}}
	if cambios, err := g.Cambios(a); err != nil || len(cambios) != 13 {
		t.Fatalf("%d %v", len(cambios), err)
	}
	if cambios, err := aplicado(t, g, a).Cambios(a); err != nil || len(cambios) != 0 {
		t.Errorf("ya en negativo: %v %v", cambios, err)
	}
}

func TestDecidirConservaLaCorreccionDeImportes(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveTienda)
	previo := correccionTienda("101.30", nil)[0]
	nuevo, err := g.Decidir(previo, []AjusteLinea{{Linea: 1, Campos: map[string]string{"Concepto": conceptoServicio}}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !nuevo.Correccion || nuevo.ImporteTotal != "101.30" || nuevo.Lineas[0].Campos["BaseImponible"] != "92.09" ||
		nuevo.Lineas[0].Campos["Concepto"] != conceptoServicio {
		t.Errorf("la corrección se conserva al cambiar otro campo: %+v", nuevo)
	}
}

func TestDecidirCorreccionEditaTipoBaseCuotaYTotal(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveTienda)
	activo, total := true, "121.00"
	lineas := []AjusteLinea{{Linea: 1, Campos: map[string]string{
		"BaseImponible": "100.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "21.00",
		"BienAfectoIRPFYOIVA": "N", "Concepto": conceptoCompras, "ImporteGastoIRPF": "100.00"}}}
	a, err := g.DecidirConImportes(AjusteGasto{}, lineas, "Factura cotejada", AjusteImportes{Correccion: &activo, ImporteTotal: &total})
	if err != nil {
		t.Fatal(err)
	}
	if !a.Correccion || a.ImporteTotal != "121.00" || a.Lineas[0].Campos["TipoImpositivo"] != "21.00" {
		t.Fatalf("corrección: %+v", a)
	}
	peticion, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{g}, []AjusteGasto{a})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaGastos, peticion)
	desactivar := false
	sinCorreccion, err := g.DecidirConImportes(a, nil, "Factura cotejada", AjusteImportes{Correccion: &desactivar})
	if err != nil {
		t.Fatal(err)
	}
	if sinCorreccion.Correccion || sinCorreccion.ImporteTotal != "" || sinCorreccion.Lineas[0].Campos["BaseImponible"] != "" || sinCorreccion.Lineas[0].Campos["TipoImpositivo"] != "" || sinCorreccion.Lineas[0].Campos["CuotaIVASoportada"] != "" {
		t.Fatalf("corrección desactivada: %+v", sinCorreccion)
	}
}
