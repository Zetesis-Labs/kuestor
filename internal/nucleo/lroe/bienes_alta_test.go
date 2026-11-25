package lroe

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const esquemaAltaBienes = "LROE_PF_140_3_1_Bienes_Alta_AltaModifPeticion_V1_0_1.xsd"

var portatil = AltaBien{Referencia: "PORTATIL-1", InversionIVA: "N", FechaOperacion: "2024-11-03", FechaInicioUtilizacion: "2024-11-03",
	Titulo: "P", TipoBien: "I", Descripcion: "Portátil de trabajo", Epigrafe: "276300", PorcentajeAfectacion: "100.00",
	ValorAmortizableInicial: "2961.20", SistemaAmortizacion: "1"}

var mesa = AltaBien{Referencia: "MESA", InversionIVA: "N", FechaOperacion: "2024-11-26", Titulo: "P", TipoBien: "G",
	Descripcion: "Mesa abatible & estante", Epigrafe: "276300"}

// comoConsultaDeBienes es la respuesta de consulta que daría el servicio si anotó tal cual cada bien de una petición.
func comoConsultaDeBienes(peticion []byte) []byte {
	body := string(peticion)
	bienes := body[strings.Index(body, "<BienesAlta>") : strings.Index(body, "</BienesAlta>")+len("</BienesAlta>")]
	bienes = strings.ReplaceAll(bienes, "<BienAlta>", "<BienAlta><DatosBienAlta>")
	bienes = strings.ReplaceAll(bienes, "</BienAlta>", "</DatosBienAlta><DatosPresentacion><FechaPresentacionAlta>22-10-2026 18:00:00</FechaPresentacionAlta>"+
		"<NIFPresentadorUltModificacion>12345678Z</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>22-10-2026 18:00:00</FechaPresentacionUltModificacion>"+
		"<ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienAlta>")
	return []byte(`<r:LROEPF140BienesAltaConsultaRespuesta xmlns:r="x"><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>` +
		`<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>2</NumRegistrosTotales></Paginacion>` +
		`</ResultadoConsulta>` + bienes + `</r:LROEPF140BienesAltaConsultaRespuesta>`)
}

func TestElAltaDeBienesSigueElOrdenDelEsquemaYSoloInformaLoQueHay(t *testing.T) {
	data, err := EscribirAltaBienes(ana, "2024", []AltaBien{portatil, mesa})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, esquemaAltaBienes, data)
	root, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if root.texto("Cabecera/Capitulo") != "3" || root.texto("Cabecera/Subcapitulo") != "3.1" || root.texto("Cabecera/Operacion") != Alta {
		t.Errorf("cabecera %+v", root.hijo("Cabecera"))
	}
	bienes := root.camino("BienesAlta").todos("BienAlta")
	var orden []string
	for _, h := range bienes[0].hijos {
		orden = append(orden, h.nombre)
	}
	want := []string{"ReferenciaBien", "MarcaBienInversionEfectosIVA", "FechaOperacion", "FechaInicioUtilizacion", "Titulo", "TipoBien",
		"DatosBien", "Epigrafe", "PorcentajeAfectacion", "ValorAmortizableInicial", "SistemaAmortizacion"}
	if !slices.Equal(orden, want) {
		t.Errorf("orden %v", orden)
	}
	if bienes[0].texto("FechaOperacion") != "03-11-2024" || bienes[0].texto("DatosBien/Otro/DescripcionAdicional") != "Portátil de trabajo" {
		t.Errorf("%+v", bienes[0])
	}
	if len(bienes[1].hijos) != 7 || !strings.Contains(string(data), "Mesa abatible &amp; estante") {
		t.Errorf("la mesa solo lleva lo informado: %d campos", len(bienes[1].hijos))
	}
	if portatil.ID() != "3.1|PORTATIL-1" {
		t.Errorf("%q", portatil.ID())
	}
}

func TestRechazaBienesQueBatuzRechazaria(t *testing.T) {
	con := func(cambiar func(*AltaBien)) AltaBien {
		b := portatil
		cambiar(&b)
		return b
	}
	casos := []struct {
		nombre string
		bien   AltaBien
		error  string
	}{
		{"referencia larga", con(func(b *AltaBien) { b.Referencia = "REFERENCIA-11" }), "Referencia"},
		{"fecha posterior al ejercicio", con(func(b *AltaBien) { b.FechaOperacion, b.FechaInicioUtilizacion = "2025-01-02", "2025-01-02" }), "B4_2000160"},
		{"inicio antes de la compra", con(func(b *AltaBien) { b.FechaInicioUtilizacion = "2024-11-01" }), "B4_2000161"},
		{"inicio de otro ejercicio", con(func(b *AltaBien) { b.FechaOperacion, b.FechaInicioUtilizacion = "2023-12-30", "2023-12-30" }), "amortización acumulada"},
		{"bien de inversión en alquiler", con(func(b *AltaBien) { b.InversionIVA, b.Titulo = "S", "A" }), "B4_2000162"},
		{"tipo que no es «otro»", con(func(b *AltaBien) { b.TipoBien = "C" }), "B4_2000167"},
		{"valor sin inicio de utilización", con(func(b *AltaBien) { b.FechaInicioUtilizacion = "" }), "B4_2000184"},
		{"valor sin porcentaje", con(func(b *AltaBien) { b.PorcentajeAfectacion = "" }), "B4_2000182"},
		{"valor sin sistema", con(func(b *AltaBien) { b.SistemaAmortizacion = "" }), "B4_2000187"},
		{"sistema sin valor", con(func(b *AltaBien) { b.ValorAmortizableInicial = "" }), "B4_2000188"},
		{"descripción larga", con(func(b *AltaBien) { b.Descripcion = strings.Repeat("x", 51) }), "Descripcion"},
		{"porcentaje mal escrito", con(func(b *AltaBien) { b.PorcentajeAfectacion = "100" }), "PorcentajeAfectacion"},
		{"marca de IVA vacía", con(func(b *AltaBien) { b.InversionIVA = "" }), "InversionIVA"},
	}
	for _, caso := range casos {
		if _, err := EscribirAltaBienes(ana, "2024", []AltaBien{caso.bien}); err == nil || !strings.Contains(err.Error(), caso.error) {
			t.Errorf("%s: se esperaba %q y hubo %v", caso.nombre, caso.error, err)
		}
	}
	if _, err := EscribirAltaBienes(ana, "2024", []AltaBien{portatil, portatil}); err == nil || !strings.Contains(err.Error(), "repetid") {
		t.Errorf("referencia repetida: %v", err)
	}
	if _, err := EscribirAltaBienes(ana, "2024", nil); err == nil {
		t.Error("sin bienes no hay petición")
	}
}

func TestLaRespuestaDeUnAltaDeBienesDaElEstadoPorReferencia(t *testing.T) {
	data, err := os.ReadFile("testdata/respuesta-alta-3.1.xml")
	if err != nil {
		t.Fatal(err)
	}
	presentacion, resultados, err := LeerRespuestaBienes(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []Resultado{{ID: "3.1|PORTATIL-1", Estado: "Correcto"},
		{ID: "3.1|MESA", Estado: "Incorrecto", Codigo: "B4_2000195", Descripcion: "La Referencia del Bien ya existe en el alta, en la mejora de un bien o en una agrupación."}}
	if presentacion.NIF != "12345678Z" || !slices.Equal(resultados, want) {
		t.Errorf("%+v %+v", presentacion, resultados)
	}
}

func TestLaVerificacionDeBienesComparaCadaAltaConLoAnotado(t *testing.T) {
	data, err := EscribirAltaBienes(ana, "2024", []AltaBien{portatil, mesa})
	if err != nil {
		t.Fatal(err)
	}
	anotados, err := LeerBienesAnotados(comoConsultaDeBienes(data))
	if err != nil {
		t.Fatal(err)
	}
	if d, err := VerificarAltaBienes(data, anotados); err != nil || len(d) != 0 {
		t.Errorf("tal cual: %+v %v", d, err)
	}
	otra, _ := EscribirAltaBienes(ana, "2024", []AltaBien{func() AltaBien { b := portatil; b.ValorAmortizableInicial = "2961.15"; return b }()})
	cambiados, _ := LeerBienesAnotados(comoConsultaDeBienes(otra))
	d, err := VerificarAltaBienes(data, cambiados)
	if err != nil || len(d) != 2 || !strings.Contains(d[0].Detalle, `ValorAmortizableInicial: enviado "2961.20", anotado "2961.15"`) ||
		d[1].Clave != "3.1|MESA" || !strings.Contains(d[1].Detalle, "no está") {
		t.Errorf("%+v %v", d, err)
	}
}

// Batuz, B4_2000183 y 2000184: sin alquiler ni inicio de utilización el valor amortizable «tiene que ser 0 o estar vacío».
func TestUnValorAmortizableCeroSeAdmiteSinInicioNiEnAlquiler(t *testing.T) {
	alquiler := mesa
	alquiler.Titulo, alquiler.ValorAmortizableInicial, alquiler.PorcentajeAfectacion, alquiler.SistemaAmortizacion = "A", "0.00", "100.00", "L"
	alquiler.FechaInicioUtilizacion = ""
	if err := alquiler.Validar("2024"); err != nil && (strings.Contains(err.Error(), "B4_2000183") || strings.Contains(err.Error(), "B4_2000184")) {
		t.Errorf("%v", err)
	}
}
