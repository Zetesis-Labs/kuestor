package lroeapi

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

var bienesDePrueba = Bienes{Ejercicio: "2024", Bienes: []lroe.AltaBien{
	{Referencia: "PORTATIL-1", InversionIVA: "N", FechaOperacion: "2024-11-03", FechaInicioUtilizacion: "2024-11-03", Titulo: "P",
		TipoBien: "I", Descripcion: "Portátil", Epigrafe: "276300", PorcentajeAfectacion: "100.00", ValorAmortizableInicial: "2961.20",
		SistemaAmortizacion: "1"},
}}

func consultaDeBienesComo(peticion []byte) []byte {
	body := string(peticion)
	bienes := body[strings.Index(body, "<BienesAlta>") : strings.Index(body, "</BienesAlta>")+len("</BienesAlta>")]
	bienes = strings.ReplaceAll(bienes, "<BienAlta>", "<BienAlta><DatosBienAlta>")
	bienes = strings.ReplaceAll(bienes, "</BienAlta>", "</DatosBienAlta><DatosPresentacion><FechaPresentacionAlta>22-10-2026 18:00:00</FechaPresentacionAlta>"+
		"<NIFPresentadorUltModificacion>79732487C</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>22-10-2026 18:00:00</FechaPresentacionUltModificacion>"+
		"<ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta>")
	return []byte(`<r:LROEPF140BienesAltaConsultaRespuesta xmlns:r="x"><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>` +
		`<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion>` +
		`</ResultadoConsulta>` + bienes + `</r:LROEPF140BienesAltaConsultaRespuesta>`)
}

func TestElAltaDeBienesSeEnsayaSeVerificaYSoloEntoncesVaAlReal(t *testing.T) {
	root := arbolConConsulta(t)
	if _, err := PrepararBienes(root, now, "sin-consulta-del-ano", ane, bienesDePrueba); err == nil {
		t.Fatal("confundió consulta ausente con libro vacío")
	}
	if err := os.WriteFile(filepath.Join(root, consultaGuardada, "140-2024-3.1-p1.xml"), empty(lroe.Peticion(ane, lroe.BienesAlta, "2024", 1)), 0600); err != nil {
		t.Fatal(err)
	}

	expediente, err := PrepararBienes(root, now, "bienes-2024", ane, bienesDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if expediente.Subcapitulo != "3.1" || expediente.Operacion != lroe.Alta || len(expediente.Registros) != 1 ||
		expediente.Registros[0].Clave != "3.1|PORTATIL-1" || expediente.Registros[0].Titulo != "PORTATIL-1 · Portátil · 2024-11-03 · 2961.20 €" {
		t.Fatalf("%+v", expediente)
	}
	respuesta, _ := os.ReadFile("../nucleo/lroe/testdata/respuesta-alta-3.1.xml")
	envio := func(cabecera string, peticion []byte) (Respuesta, error) {
		if !strings.Contains(cabecera, `"apa":"3.1"`) {
			t.Errorf("cabecera %s", cabecera)
		}
		return Respuesta{Tipo: "Correcto", XML: respuesta}, nil
	}
	if err := Enviar(root, expediente, now, envio, false); err == nil || !strings.Contains(err.Error(), "sin un ensayo") {
		t.Errorf("sin ensayo: %v", err)
	}
	if err := Enviar(root, expediente, now, envio, true); err != nil {
		t.Fatal(err)
	}
	if expediente.Pruebas.Registros[0].ID != "3.1|PORTATIL-1" {
		t.Errorf("%+v", expediente.Pruebas.Registros)
	}
	request, _ := os.ReadFile(filepath.Join(root, expediente.Carpeta(), "peticion.xml"))
	if err := VerificarEnPruebas(root, expediente, now, consultaQueDevuelve(consultaDeBienesComo(request))); err != nil {
		t.Fatal(err)
	}
	if v := expediente.Pruebas.Verificacion; v == nil || len(v.Discrepancias) != 0 {
		t.Errorf("%+v", v)
	}
	if err := Enviar(root, expediente, now, envio, false); err == nil || !strings.Contains(err.Error(), "ensayo") {
		t.Fatalf("la respuesta oficial con otro registro incorrecto no autoriza el real: %v", err)
	}
	texto := string(respuesta)
	segundo := strings.Index(texto[strings.Index(texto, "</Registro>")+len("</Registro>"):], "<Registro>")
	if segundo < 0 {
		t.Fatal("falta el segundo registro del fixture")
	}
	segundo += strings.Index(texto, "</Registro>") + len("</Registro>")
	fin := strings.Index(texto[segundo:], "</Registro>")
	respuestaCorrecta := []byte(texto[:segundo] + texto[segundo+fin+len("</Registro>"):])
	envioCorrecto := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: respuestaCorrecta}, nil
	}
	if err := Enviar(root, expediente, now.Add(time.Minute), envioCorrecto, true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, expediente, now.Add(time.Minute), consultaQueDevuelve(consultaDeBienesComo(request))); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, expediente, now.Add(2*time.Minute), envioCorrecto, false); err != nil || expediente.Estado != "enviado" {
		t.Errorf("ensayado y verificado: %v %s", err, expediente.Estado)
	}
}

func TestLasReferenciasDelDosUnoTienenQueDarseDeAlta(t *testing.T) {
	ajustes := Ajustes{Ejercicio: "2024", Ajustes: []lroe.AjusteGasto{{Clave: "x", Lineas: []lroe.AjusteLinea{
		{Linea: 1, Campos: map[string]string{"ReferenciaBien": "PORTATIL-1"}}, {Linea: 2, Campos: map[string]string{"ReferenciaBien": "RATON"}}}}}}
	if got := ReferenciasSinAlta(ajustes, bienesDePrueba); !slices.Equal(got, []string{"RATON"}) {
		t.Errorf("%v", got)
	}
}

func TestUnaFacturaNuevaSePreparaComoAltaRealQueExigeEnsayo(t *testing.T) {
	root := arbolConConsulta(t)
	altas := AltasGastos{Ejercicio: "2024", Facturas: []lroe.FacturaRecibida{{EmisorNIF: "A00000006", EmisorNombre: "FABRICANTE SA",
		Numero: "1", FechaExpedicion: "2024-06-08", FechaRecepcion: "2024-06-08", TipoFactura: "F1", Descripcion: "Pantalla", Clave: "01",
		ImporteTotal: "121.00", Lineas: []map[string]string{{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "R", "ReferenciaBien": "PORTATIL-1",
			"InversionSujetoPasivo": "N", "BaseImponible": "100.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "21.00", "CuotaIVADeducible": "21.00"}}}}}
	expediente, err := PrepararAltaGastos(root, now, "altas-gastos-2024", ane, altas)
	if err != nil {
		t.Fatal(err)
	}
	if expediente.SoloPruebas || expediente.Operacion != lroe.Alta || expediente.Subcapitulo != "2.1" || expediente.Base != "" ||
		expediente.Registros[0].Clave != "2.1|A00000006||1|2024-06-08" || len(expediente.Registros[0].Cambios) < 10 {
		t.Fatalf("%+v", expediente)
	}
	if err := Enviar(root, expediente, now, servicio(t, lroe.Alta, respuestaCorrecta(lroe.Alta)), false); err == nil || !strings.Contains(err.Error(), "sin un ensayo") {
		t.Errorf("sin ensayo: %v", err)
	}
	if err := ComprobarVigentes(root, expediente, nil); err != nil {
		t.Errorf("un alta no tiene base que comprobar: %v", err)
	}
}

const consultaBienes = `<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140BienesAltaConsultaRespuesta xmlns:r="x">` +
	`<Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>3.1</Subcapitulo><Operacion>C00</Operacion><Version>1.0</Version>` +
	`<Ejercicio>2024</Ejercicio><ObligadoTributario><NIF>79732487C</NIF><ApellidosNombreRazonSocial>ANE</ApellidosNombreRazonSocial></ObligadoTributario></Cabecera>` +
	`<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales>` +
	`<ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta><BienesAlta>` +
	`<BienAlta><DatosBienAlta><ReferenciaBien>PORTATIL-1</ReferenciaBien><FechaOperacion>03-11-2024</FechaOperacion><Titulo>P</Titulo><TipoBien>I</TipoBien>` +
	`<DatosBien><Otro><DescripcionAdicional>Portátil</DescripcionAdicional></Otro></DatosBien><Epigrafe>276300</Epigrafe></DatosBienAlta>` +
	`<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta></BienesAlta></r:LROEPF140BienesAltaConsultaRespuesta>`

// Batuz, B4_2000195: la referencia del bien es única; un bien en vigor en el 3.1 no se da de alta otra vez.
func TestNoSeDaDeAltaUnBienQueYaEstaEnVigorEnEl31(t *testing.T) {
	root := arbolConConsulta(t)
	if err := os.WriteFile(filepath.Join(root, consultaGuardada, "140-2024-3.1-p1.xml"), []byte(consultaBienes), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepararBienes(root, now, "bienes-2024", ane, bienesDePrueba); err == nil || !strings.Contains(err.Error(), "B4_2000195") {
		t.Errorf("%v", err)
	}
}
