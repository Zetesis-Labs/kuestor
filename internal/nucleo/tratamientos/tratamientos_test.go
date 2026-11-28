package tratamientos

import (
	"slices"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func s(value string) *string { return &value }

func warning(code, severity, box string) modelos.Aviso {
	aviso := modelos.Aviso{Codigo: code, Gravedad: severity, Texto: "texto " + code}
	if box != "" {
		aviso.Casilla = &box
	}
	return aviso
}

func TestRegistrarValidaYConservaElHistorial(t *testing.T) {
	first, err := Registrar(nil, Peticion{Objeto: "aviso", Clave: "k1", Estado: "corregir", Nota: "pedir factura"}, "h1", "2026-10-20")
	if err != nil || len(first) != 1 || first[0].Estado != "corregir" || first[0].Huella != "h1" || len(first[0].Historial) != 1 {
		t.Fatalf("%v %+v", err, first)
	}
	second, err := Registrar(first, Peticion{Objeto: "aviso", Clave: "k1", Estado: "aceptada", Nota: "asumida"}, "h1", "2026-10-21")
	if err != nil || len(second) != 1 || second[0].Estado != "aceptada" || second[0].ActualizadoEl != "2026-10-21" {
		t.Fatalf("%v %+v", err, second)
	}
	if got := second[0].Historial; len(got) != 2 || got[0].Estado != "corregir" || got[1].Nota != "asumida" || got[1].Fecha != "2026-10-21" {
		t.Errorf("%+v", got)
	}
	if len(first[0].Historial) != 1 {
		t.Error("Registrar ha modificado la lista anterior")
	}
	for _, bad := range []Peticion{{Objeto: "aviso", Clave: "", Estado: "corregir"}, {Objeto: "aviso", Clave: "k", Estado: "hecho"},
		{Objeto: "cosa", Clave: "k", Estado: "corregir"}, {Objeto: "discrepancia", Clave: "k", Estado: "corregir"}} {
		if _, err := Registrar(nil, bad, "h", "2026-10-20"); err == nil {
			t.Errorf("%+v debería fallar", bad)
		}
	}
	if _, err := Registrar(nil, Peticion{Objeto: "aviso", Clave: "k", Estado: "corregir", Nota: strings.Repeat("x", 2001)}, "h", "2026-10-20"); err == nil {
		t.Error("una nota de más de 2000 caracteres debería fallar")
	}
}

func TestLaHuellaDeUnAvisoResumeSuFondoYNoSuTexto(t *testing.T) {
	base := warning("casilla_difiere", "alta", "24")
	base.Fondo = []string{"16.07", "7.81"}
	reworded := base
	reworded.Texto, reworded.Gravedad = "otro texto con la misma cifra", "media"
	if HuellaAviso(base) != HuellaAviso(reworded) {
		t.Error("cambiar el texto o la gravedad no cambia lo que se aceptó")
	}
	for name, change := range map[string]func(*modelos.Aviso){
		"el importe": func(a *modelos.Aviso) { a.Fondo = []string{"16.07", "7.80"} },
		"la casilla": func(a *modelos.Aviso) { a.Casilla = s("30") },
		"el código":  func(a *modelos.Aviso) { a.Codigo = "casilla_arrastre" },
	} {
		changed := base
		changed.Fondo = slices.Clone(base.Fondo)
		change(&changed)
		if HuellaAviso(base) == HuellaAviso(changed) {
			t.Errorf("cambiar %s debe desfasar la aceptación", name)
		}
	}
}

func TestLaHuellaDeUnaFacturaSoloMiraElEstadoYElIVA(t *testing.T) {
	const bien = "Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF 1"
	const regimen = "Recargo de equivalencia o Régimen simplificado 1"
	accepted := annotation("A1", "1,00 €")
	accepted.CamposOrigen.Set("Base imponible 1", "10,00 €")
	accepted.CamposOrigen.Set("Actividad 1", "197330")
	irpf := annotation("A1", "1,00 €")
	irpf.CamposOrigen.Set("Base imponible 1", "10,00 €")
	irpf.CamposOrigen.Set("Actividad 1", "276300")
	irpf.CamposOrigen.Set(bien, "R - Adquisición de un bien afecto a la actividad en el IRPF, pero que no es bien de inversión a efectos del IVA")
	irpf.CamposOrigen.Set("Referencia del bien/agrupación 1", "RAM64-SOD")
	irpf.CamposOrigen.Set(regimen, "N - Operación que no está ni en recargo de equivalencia ni en régimen simplificado")
	irpf.CamposOrigen.Set("Concepto 1", "602 - Compras de otros aprovisionamientos")
	irpf.CamposOrigen.Set("Importe gasto IRPF 1", "10,00 €")
	irpf.CamposOrigen.Set("Apellidos y Nombre o Razón Social Emisor", "TIENDA EXTRANJERA")
	if HuellaAnotacion(accepted) != HuellaAnotacion(irpf) {
		t.Error("completar los campos del IRPF o el nombre no cambia el IVA que se aceptó")
	}
	for name, change := range map[string]func(*registros.Lroe){
		"la deducible": func(r *registros.Lroe) { r.CamposOrigen.Set("Cuota IVA deducible 1", "0,00 €") },
		"la base":      func(r *registros.Lroe) { r.CamposOrigen.Set("Base imponible 1", "11,00 €") },
		"el estado":    func(r *registros.Lroe) { r.EstadoLroe = s("Anulado") },
		"el bien de inversión": func(r *registros.Lroe) {
			r.CamposOrigen.Set(bien, "I - Adquisición de un bien de inversión a efectos del IVA")
		},
		"el régimen": func(r *registros.Lroe) { r.CamposOrigen.Set(regimen, "S - Operación en régimen simplificado") },
	} {
		changed := annotation("A1", "1,00 €")
		changed.CamposOrigen.Set("Base imponible 1", "10,00 €")
		change(changed)
		if HuellaAnotacion(accepted) == HuellaAnotacion(changed) {
			t.Errorf("cambiar %s debe desfasar la aceptación", name)
		}
	}
	sinFactura := func(importe string) *registros.Lroe {
		fields := &jsonorden.Object{}
		fields.Set("Concepto 1", "64201")
		fields.Set("Importe gasto IRPF 1", importe)
		return &registros.Lroe{Tipo: "gasto", Fecha: "2026-03-31", EstadoLroe: s("Correcto"), CamposOrigen: fields}
	}
	if HuellaAnotacion(sinFactura("431,37 €")) == HuellaAnotacion(sinFactura("430,00 €")) {
		t.Error("en un gasto sin factura el importe del IRPF es lo que se juzga")
	}
}

func annotation(numero, deducible string) *registros.Lroe {
	fields := &jsonorden.Object{}
	fields.Set("ID Emisor", "DE111222333")
	fields.Set("Apellidos y Nombre o Razón Social Emisor", "TIENDA EXTRANJERA GMBH")
	fields.Set("Serie factura", "2026")
	fields.Set("Número factura", numero)
	fields.Set("Cuota IVA deducible 1", deducible)
	return &registros.Lroe{ID: "src-1", Tipo: "gasto", EjercicioDerivadoFecha: 2026, Fecha: "2026-03-14", Serie: s("2026"),
		Numero: s(numero), EstadoLroe: s("Correcto"), CamposOrigen: fields, DocumentosOriginales: []registros.Link{{Fuente: "src-pdf"}}}
}

func TestLaHuellaAntiguaReconoceLosRotulosDeEntonces(t *testing.T) {
	now := warning("casilla_difiere", "alta", "24")
	now.Texto = "Casilla 24 (IVA deducible en operaciones interiores): declarado 16,07 €, según el libro 7,81 €."
	then := now
	then.Texto = "Casilla 24 (IVA deducible en operaciones interiores corrientes): declarado 16,07 €, según el libro 7,81 €."
	if HuellaAvisoV1(now) != Huella("aviso", then.Codigo, then.Gravedad, "24", then.Texto) {
		t.Error("el rótulo nuevo de la 24 desfasa una aceptación de la versión 1")
	}
}
