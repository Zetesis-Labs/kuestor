package lroe

import (
	"strings"
	"testing"
)

func TestAnularGastoConFacturaUsaSoloLaIdentidadDelLibro(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveTienda)
	peticion, err := AnularGastosConFactura(ana, "2024", []GastoRecibido{g})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, EsquemaAnulacionGastosConFactura, peticion)
	s := string(peticion)
	for _, fragmento := range []string{"<Operacion>AN0</Operacion>", "<Subcapitulo>2.1</Subcapitulo>", "<IDGasto>", "<NumFactura>4729</NumFactura>", "<NIF>B00000002</NIF>"} {
		if !strings.Contains(s, fragmento) {
			t.Errorf("falta %s en %s", fragmento, s)
		}
	}
	if strings.Contains(s, "<RentaIVA>") || strings.Contains(s, "<DatosFactura>") {
		t.Errorf("AN0 lleva datos mutables: %s", s)
	}
}

func TestAnularGastoConFacturaRechazaAnuladaYEjercicioAjeno(t *testing.T) {
	if _, err := AnularGastosConFactura(ana, "2024", []GastoRecibido{porClave(t, gastosDePrueba(t), claveAnulada)}); err == nil {
		t.Error("anulada")
	}
	if _, err := AnularGastosConFactura(ana, "2025", []GastoRecibido{porClave(t, gastosDePrueba(t), claveTienda)}); err == nil {
		t.Error("ejercicio ajeno")
	}
}

func TestVerificarAnulacionGastoExigeEstadoAnuladoExplicito(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveTienda)
	peticion, err := AnularGastosConFactura(ana, "2024", []GastoRecibido{g})
	if err != nil {
		t.Fatal(err)
	}
	anotados := gastosDePrueba(t)
	d, err := VerificarGastosConFactura(peticion, anotados)
	if err != nil || len(d) != 1 {
		t.Fatalf("sin anulación: %+v %v", d, err)
	}
	d, err = VerificarGastosConFactura(peticion, nil)
	if err != nil || len(d) != 1 || d[0].Detalle != "no está en el LROE" {
		t.Fatalf("ausencia no confirma: %+v %v", d, err)
	}
	anotados[1].Estado = "Anulado"
	d, err = VerificarGastosConFactura(peticion, anotados)
	if err != nil || len(d) != 0 {
		t.Fatalf("anulación explícita: %+v %v", d, err)
	}
}

func TestLeerAcuseAnulacionGastosConFacturaExigeRaizAN0(t *testing.T) {
	respuesta := `<?xml version="1.0"?><r:LROEPF140GastosConFacturaAnulacionRespuesta xmlns:r="x"><DatosPresentacion><FechaPresentacion>25-10-2026 12:00:00</FechaPresentacion><NIFPresentador>79732487C</NIFPresentador></DatosPresentacion><Registros><Registro><IDGasto><SerieFactura>2024</SerieFactura><NumFactura>4729</NumFactura><FechaExpedicionFactura>20-10-2024</FechaExpedicionFactura><EmisorFacturaRecibida><NIF>B00000002</NIF></EmisorFacturaRecibida></IDGasto><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></r:LROEPF140GastosConFacturaAnulacionRespuesta>`
	_, registros, err := LeerRespuestaAnulacionGastosConFactura([]byte(respuesta))
	if err != nil || len(registros) != 1 || registros[0].ID != claveTienda || registros[0].Estado != "Correcto" {
		t.Fatalf("acuse: %+v %v", registros, err)
	}
	if _, _, err := LeerRespuestaGastosConFactura([]byte(respuesta)); err == nil {
		t.Error("acuse AN0 leído como M00")
	}
}

func TestVerificarAnulacionRechazaConsultaDuplicada(t *testing.T) {
	g := porClave(t, gastosDePrueba(t), claveTienda)
	peticion, err := AnularGastosConFactura(ana, "2024", []GastoRecibido{g})
	if err != nil {
		t.Fatal(err)
	}
	anulada := g
	anulada.Estado = "Anulado"
	if _, err := VerificarGastosConFactura(peticion, []GastoRecibido{g, anulada}); err == nil {
		t.Error("dos estados de la misma factura no prueban anulación")
	}
	if d := Vigentes([]GastoRecibido{g}, []GastoRecibido{g, anulada}, []string{g.Clave}); len(d) != 1 {
		t.Fatalf("preflight ambiguo: %+v", d)
	}
}
