package intracomunitarias_test

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func declaranteModelo() intracomunitarias.Declarante {
	return intracomunitarias.Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Telefono: "944123456", Contacto: "ANA PRUEBA"}
}

func TestModeloIntegraLibroYOperacionesDocumentadasConImportesExactos(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	b := intracomunitarias.Preparar([]*registros.Lroe{compra("factura", "F-1", "100,01 €")}, periodo, map[string]intracomunitarias.Clasificacion{
		"factura": {ClaveOperacion: "A", PeriodoDevengo: periodo, FuenteDevengo: "factura F-1"},
	})
	extra := intracomunitarias.DatosModelo{Operaciones: []intracomunitarias.OperacionAdicional{{ID: "aduana-1", Fuente: "documento aduanero 1", Datos: intracomunitarias.DatosOperacion{
		ClaveOperacion: "A", Operador: intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "11123456782", Nombre: "PROVEEDOR FRANCÉS"}, BaseCentimos: 4999,
	}}}}
	d, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), extra)
	if len(avisos) != 0 || len(d.Operaciones) != 1 || d.Operaciones[0].Base != 15000 || d.Totales.BaseOperaciones != 15000 || d.Periodo != "2M" {
		t.Fatalf("libro y adicionales no agregados: %+v; %+v", d, avisos)
	}
	soporte, err := modelo349.GenerarSoporte(d)
	if err != nil {
		t.Fatal(err)
	}
	recuperada, err := modelo349.LeerSoporte(soporte)
	if err != nil || len(recuperada.Operaciones) != 1 || recuperada.Operaciones[0].Base != 15000 {
		t.Fatalf("soporte: %+v; %v", recuperada, err)
	}
}

func TestClasificaAdquisicionesYEntregasEnSuSentidoDocumentado(t *testing.T) {
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	for _, caso := range []struct{ tipo, clave string }{{"gasto", "A"}, {"gasto", "I"}, {"ingreso", "H"}, {"ingreso", "M"}, {"ingreso", "E"}, {"ingreso", "S"}, {"ingreso", "T"}} {
		t.Run(caso.tipo+caso.clave, func(t *testing.T) {
			fila := compra("f", "F-1", "100,01 €")
			if caso.tipo == "ingreso" {
				fila = apunte("f", "ingreso", "V-1", "2026-02-12", "Correcto", "Tipo ID Destinatario", "02-NIF-IVA", "ID Destinatario", "FR11123456782", "Cod. país Destinatario", "FR", "Apellidos y Nombre o Razón Social Destinatario", "CLIENTE FRANCÉS")
				if caso.clave == "S" {
					fila.CamposOrigen.Set("D.Prest.Servicios: No sujeta.Causa no sujeción 1", "RL - No sujeto por reglas de localización")
					fila.CamposOrigen.Set("D.Prest.Servicios: No sujeta.Importe 1", "100,01 €")
				} else {
					fila.CamposOrigen.Set("D.Entr.Bienes: Sujeta exenta.Causa 1", "E5 - Exenta por el artículo 25 de la Norma Foral del IVA")
					fila.CamposOrigen.Set("D.Entr.Bienes: Sujeta exenta.Base imponible exenta 1", "100,01 €")
				}
			}
			b := intracomunitarias.Preparar([]*registros.Lroe{fila}, periodo, map[string]intracomunitarias.Clasificacion{"f": {ClaveOperacion: caso.clave, PeriodoDevengo: periodo, FuenteDevengo: "factura y transporte"}})
			if b.Bloqueado || len(b.Operaciones) != 1 || b.Operaciones[0].ClaveOperacion != caso.clave || b.Total != 10001 {
				t.Fatalf("clave sin integrar: %+v", b)
			}
		})
	}
}

func TestRectificacionAnteriorSeIntegraYVinculaElAbonoDelLibro(t *testing.T) {
	actual := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	anterior := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "01"}
	abono := compra("abono", "R-1", "-20,00 €")
	clasificaciones := map[string]intracomunitarias.Clasificacion{"abono": {ClaveOperacion: "A", PeriodoDevengo: actual, FuenteDevengo: "abono R-1", PeriodoRectificado: &anterior, RectificacionID: "correccion-enero"}}
	b := intracomunitarias.Preparar([]*registros.Lroe{abono}, actual, clasificaciones)
	operador := intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCÉS"}
	extra := intracomunitarias.DatosModelo{Rectificaciones: []intracomunitarias.RectificacionAdicional{{ID: "correccion-enero", Periodo: anterior, PorImporte: true, Fuente: "declaración enero y abono R-1",
		Original: intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: operador, BaseCentimos: 10000}, Rectificada: intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: operador, BaseCentimos: 8000},
	}}}
	d, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), extra)
	if b.Bloqueado || len(avisos) != 0 || len(d.Operaciones) != 0 || len(d.Rectificaciones) != 1 || d.Rectificaciones[0].Periodo != "1M" || d.Rectificaciones[0].Rectificada.Base != 8000 {
		t.Fatalf("rectificación anterior perdida: %+v, %+v, %+v", b, d, avisos)
	}
	_, avisos = intracomunitarias.PrepararModelo(b, declaranteModelo(), intracomunitarias.DatosModelo{})
	if !tieneBloqueo(avisos, "rectificacion_no_encontrada") {
		t.Fatalf("se perdió abono no vinculado: %+v", avisos)
	}
	extra.Rectificaciones[0].Rectificada.BaseCentimos = 9000
	_, avisos = intracomunitarias.PrepararModelo(b, declaranteModelo(), extra)
	if !tieneBloqueo(avisos, "rectificacion_importe_discrepante") {
		t.Fatalf("se aceptó una rectificación distinta al abono: %+v", avisos)
	}
}

func tieneBloqueo(avisos []intracomunitarias.Aviso, codigo string) bool {
	for _, aviso := range avisos {
		if aviso.Codigo == codigo && aviso.Bloquea {
			return true
		}
	}
	return false
}

func TestModeloNoOcultaBloqueosNiPierdeLaProcedenciaDeDatosManuales(t *testing.T) {
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	operacion := intracomunitarias.OperacionAdicional{ID: "manual-1", Fuente: "contrato 1", Datos: intracomunitarias.DatosOperacion{ClaveOperacion: "R", Operador: intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "CLIENTE FRANCÉS"}, BaseCentimos: 10000}}
	for _, caso := range []struct {
		nombre, codigo string
		cambiar        func(*intracomunitarias.Borrador, *intracomunitarias.DatosModelo)
	}{
		{"fuente ausente", "fuente_adicional_faltante", func(_ *intracomunitarias.Borrador, e *intracomunitarias.DatosModelo) { e.Operaciones[0].Fuente = " " }},
		{"identificador ausente", "identificador_adicional_invalido", func(_ *intracomunitarias.Borrador, e *intracomunitarias.DatosModelo) { e.Operaciones[0].ID = "" }},
		{"identificador repetido", "identificador_adicional_duplicado", func(_ *intracomunitarias.Borrador, e *intracomunitarias.DatosModelo) {
			e.Operaciones = append(e.Operaciones, e.Operaciones[0])
		}},
		{"negativo oculto en agregado", "base_adicional_invalida", func(_ *intracomunitarias.Borrador, e *intracomunitarias.DatosModelo) {
			otra := e.Operaciones[0]
			otra.ID = "manual-2"
			otra.Datos.BaseCentimos = -2000
			e.Operaciones = append(e.Operaciones, otra)
		}},
		{"confirmación eliminada", "declaracion_previa_no_descartada", func(b *intracomunitarias.Borrador, _ *intracomunitarias.DatosModelo) {
			b.Periodo.DeclaracionNoPresentada = false
		}},
		{"bloqueo sin detalle", "borrador_bloqueado", func(b *intracomunitarias.Borrador, _ *intracomunitarias.DatosModelo) { b.Bloqueado = true }},
		{"periodicidad sin acreditar", "periodo_invalido", func(b *intracomunitarias.Borrador, _ *intracomunitarias.DatosModelo) { b.Periodo.Codigo = "1T" }},
		{"total inconsistente", "total_discrepante", func(b *intracomunitarias.Borrador, _ *intracomunitarias.DatosModelo) { b.Total = 1 }},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			b := intracomunitarias.Borrador{Periodo: p}
			e := intracomunitarias.DatosModelo{Operaciones: []intracomunitarias.OperacionAdicional{operacion}}
			caso.cambiar(&b, &e)
			_, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
			if !tieneBloqueo(avisos, caso.codigo) {
				t.Fatalf("falta bloqueo %s: %+v", caso.codigo, avisos)
			}
		})
	}
}

func TestSustitutivaExigeAntecedenteYMantieneOtrosBloqueos(t *testing.T) {
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"}
	b := intracomunitarias.Preparar([]*registros.Lroe{compra("f", "F-1", "100,00 €")}, p, map[string]intracomunitarias.Clasificacion{"f": {ClaveOperacion: "A", PeriodoDevengo: p, FuenteDevengo: "factura"}})
	e := intracomunitarias.DatosModelo{Sustitutiva: true, ReferenciaAnterior: "justificante-enero-123", Motivo: "sustituir declaración con operador omitido"}
	d, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
	if len(avisos) != 0 || !d.Modalidad.Sustitutiva || d.Modalidad.NumeroAnterior != e.ReferenciaAnterior {
		t.Fatalf("sustitutiva documentada: %+v %+v", d, avisos)
	}
	b.Avisos = append(b.Avisos, intracomunitarias.Aviso{Codigo: "fuente_desfasada", Bloquea: true, Mensaje: "La factura ha cambiado"})
	_, avisos = intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
	if !tieneBloqueo(avisos, "fuente_desfasada") {
		t.Fatalf("se ocultó cambio de fuente: %+v", avisos)
	}
	e.ReferenciaAnterior = ""
	e.Motivo = ""
	_, avisos = intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
	if !tieneBloqueo(avisos, "sustitutiva_sin_antecedente") {
		t.Fatalf("sustitutiva sin trazabilidad: %+v", avisos)
	}
}

func TestConsignaConservaDestinatarioSustitutoYRechazaCambiosIncompatibles(t *testing.T) {
	b := intracomunitarias.Borrador{Periodo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}}
	operador := intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "DESTINATARIO ORIGINAL"}
	sustituto := intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR15345678901", Nombre: "DESTINATARIO SUSTITUTO"}
	e := intracomunitarias.DatosModelo{Operaciones: []intracomunitarias.OperacionAdicional{
		{ID: "transferencia", Fuente: "acuerdo consigna", Datos: intracomunitarias.DatosOperacion{ClaveOperacion: "R", Operador: operador, BaseCentimos: 10000}},
		{ID: "devolucion", Fuente: "devolución documentada", Datos: intracomunitarias.DatosOperacion{ClaveOperacion: "D", Operador: operador, BaseCentimos: 2000}},
		{ID: "cambio", Fuente: "sustitución destinatario", Datos: intracomunitarias.DatosOperacion{ClaveOperacion: "C", Operador: operador, BaseCentimos: 8000, Sustituto: &sustituto}},
	}}
	d, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
	if len(avisos) != 0 || len(d.Operaciones) != 3 || d.Totales.BaseOperaciones != 20000 || d.Operaciones[0].Clave != "C" || d.Operaciones[0].Sustituto == nil || d.Operaciones[0].Sustituto.NIF != "15345678901" {
		t.Fatalf("consigna incompleta: %+v %+v", d, avisos)
	}
	e.Operaciones[2].Datos.Sustituto = nil
	_, avisos = intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
	bloquea := false
	for _, aviso := range avisos {
		bloquea = bloquea || aviso.Bloquea
	}
	if !bloquea {
		t.Fatal("se aceptó C sin sustituto")
	}
}

func TestRectificacionesDeImporteYCambioDeOperadorConservanElDetalle(t *testing.T) {
	b := intracomunitarias.Borrador{Periodo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}}
	original := intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "OPERADOR ORIGINAL"}, BaseCentimos: 10000}
	for _, caso := range []struct {
		nombre string
		base   int64
		otros  bool
		cuenta int
	}{{"anulación total", 0, false, 1}, {"cambio operador", 10000, true, 2}, {"importe y operador", 8000, true, 2}} {
		t.Run(caso.nombre, func(t *testing.T) {
			nueva := original
			nueva.BaseCentimos = caso.base
			if caso.otros {
				nueva.Operador = intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR15345678901", Nombre: "OPERADOR CORREGIDO"}
			}
			e := intracomunitarias.DatosModelo{Rectificaciones: []intracomunitarias.RectificacionAdicional{{ID: "corrección", Fuente: "declaración y facturas anteriores", Periodo: intracomunitarias.Periodo{Ejercicio: 2025, Codigo: "4T"}, Original: original, Rectificada: nueva, PorImporte: caso.base != 10000, PorOtrosDatos: caso.otros}}}
			d, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), e)
			if len(avisos) != 0 || len(d.Rectificaciones) != 1 || d.Totales.NumeroRectificaciones != caso.cuenta || d.Rectificaciones[0].Rectificada.Base != modelo349.Centimos(caso.base) || d.Rectificaciones[0].Original.Base != 10000 {
				t.Fatalf("rectificación: %+v %+v", d, avisos)
			}
		})
	}
}

func TestModeloNoCompensaImportesInvalidosNiAceptaPeriodoRectificadoAmbiguo(t *testing.T) {
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	original := intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCÉS"}, BaseCentimos: 10000}
	b := intracomunitarias.Borrador{Periodo: p, Total: 8000, Operaciones: []intracomunitarias.Operacion{{ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCÉS", Base: 10000}, {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCÉS", Base: -2000}}}
	_, avisos := intracomunitarias.PrepararModelo(b, declaranteModelo(), intracomunitarias.DatosModelo{})
	if !tieneBloqueo(avisos, "base_libro_invalida") {
		t.Fatalf("un saldo negativo agrupado del libro se ocultó: %+v", avisos)
	}
	nueva := original
	nueva.BaseCentimos = 8000
	e := intracomunitarias.DatosModelo{Rectificaciones: []intracomunitarias.RectificacionAdicional{{ID: "corrección", Fuente: "declaración anterior", Periodo: intracomunitarias.Periodo{Ejercicio: 2025, Codigo: "4T", BimestreTruncado: true}, Original: original, Rectificada: nueva, PorImporte: true}}}
	_, avisos = intracomunitarias.PrepararModelo(intracomunitarias.Borrador{Periodo: p}, declaranteModelo(), e)
	if !tieneBloqueo(avisos, "periodo_rectificado_invalido") {
		t.Fatalf("se perdió marca bimestral incompatible: %+v", avisos)
	}
}

func TestLibroRechazaDesbordamientoSinConvertirloEnOtraBase(t *testing.T) {
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02", DeclaracionNoPresentada: true}
	for _, caso := range []struct{ nombre, primera, segunda string }{{"importe no representable", "92.233.720.368.547.758,08 €", ""}, {"suma no representable", "92.233.720.368.547.758,07 €", "0,01 €"}} {
		t.Run(caso.nombre, func(t *testing.T) {
			f := compra("f", "F-1", caso.primera)
			if caso.segunda != "" {
				f.CamposOrigen.Set("Base imponible 2", caso.segunda)
			}
			b := intracomunitarias.Preparar([]*registros.Lroe{f}, p, map[string]intracomunitarias.Clasificacion{"f": {ClaveOperacion: "A", PeriodoDevengo: p, FuenteDevengo: "factura"}})
			if !tieneBloqueo(b.Avisos, "base_invalida") || len(b.Operaciones) != 0 {
				t.Fatalf("base desbordada utilizada: %+v", b)
			}
		})
	}
}
