package lroe

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func gastoConFechas(t *testing.T, operacion, recepcion string) GastoRecibido {
	t.Helper()
	data, err := os.ReadFile("testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	cabecera := "<FechaRecepcion>" + recepcion + "</FechaRecepcion>"
	if operacion != "" {
		cabecera = "<FechaOperacion>" + operacion + "</FechaOperacion>" + cabecera
	}
	data = []byte(strings.Replace(string(data), "<FechaRecepcion>27-05-2024</FechaRecepcion>", cabecera, 1))
	gastos, err := LeerGastosRecibidos(data)
	if err != nil {
		t.Fatal(err)
	}
	return porClave(t, gastos, claveUno)
}

func TestAjustarFechasConservaIdentidadImportesYDocumentoOriginal(t *testing.T) {
	g := gastoConFechas(t, "03-07-2024", "03-07-2024")
	var ajuste AjusteGasto
	if err := json.Unmarshal([]byte(`{"fecha_recepcion":"2024-05-28","fecha_operacion":"2024-05-27","nota":"Fechas contrastadas con factura y justificante de recepción"}`), &ajuste); err != nil {
		t.Fatal(err)
	}
	ajuste.Clave = g.Clave
	antes, lineas := g.Factura(), g.Detalles()
	data, escritos, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{g}, []AjusteGasto{ajuste})
	if err != nil {
		t.Fatal(err)
	}
	want := []Cambio{{Campo: "FechaOperacion", Antes: "03-07-2024", Despues: "27-05-2024"}, {Campo: "FechaRecepcion", Antes: "03-07-2024", Despues: "28-05-2024"}}
	if len(escritos) != 1 || escritos[0].Clave != claveUno || !slices.Equal(escritos[0].Cambios, want) {
		t.Fatalf("la modificación solo cambia las dos fechas: %+v", escritos)
	}
	validate(t, esquemaAltaGastos, data)
	if g.Factura() != antes || !reflect.DeepEqual(g.Detalles(), lineas) {
		t.Fatal("la propuesta ha cambiado la anotación original")
	}
	anotado := gastoConFechas(t, "27-05-2024", "28-05-2024")
	if discrepancias, err := VerificarGastosConFactura(data, []GastoRecibido{anotado}); err != nil || len(discrepancias) != 0 {
		t.Fatalf("la consulta debe confirmar exactamente lo enviado: %+v %v", discrepancias, err)
	}
	if cambios, err := anotado.Cambios(ajuste); err != nil || len(cambios) != 0 {
		t.Fatalf("las fechas confirmadas quedan aplicadas: %+v %v", cambios, err)
	}
}

func TestDecidirLineasConservaLasFechasDelAjustePrevio(t *testing.T) {
	g := gastoConFechas(t, "03-07-2024", "03-07-2024")
	operacion := "2024-05-27"
	previo := AjusteGasto{Clave: g.Clave, FechaRecepcion: "2024-05-28", FechaOperacion: &operacion, Nota: "Factura y justificante"}
	nuevo, err := g.Decidir(previo, nil, previo.Nota)
	if err != nil || nuevo.FechaRecepcion != previo.FechaRecepcion || nuevo.FechaOperacion == nil || *nuevo.FechaOperacion != operacion {
		t.Fatalf("guardar las líneas conserva el ajuste de fechas: %+v %v", nuevo, err)
	}
}

func TestDecidirFechasPermiteCorregirConservarYDeshacerSinPerderLineas(t *testing.T) {
	g := gastoConFechas(t, "03-07-2024", "03-07-2024")
	operacion := "2024-05-27"
	previo := ajusteCompleto(g.Clave)
	ajuste, err := g.Decidir(previo, nil, "Factura y recepción contrastadas", AjusteFechas{Recepcion: "2024-05-28", Operacion: &operacion})
	if err != nil || ajuste.FechaRecepcion != "2024-05-28" || ajuste.FechaOperacion == nil || *ajuste.FechaOperacion != operacion || !reflect.DeepEqual(ajuste.Lineas, previo.Lineas) {
		t.Fatalf("corregir fechas conserva las líneas: %+v %v", ajuste, err)
	}
	anotado := aplicado(t, gastoConFechas(t, "27-05-2024", "28-05-2024"), previo)
	conservado, err := anotado.Decidir(ajuste, nil, ajuste.Nota, AjusteFechas{Recepcion: "2024-05-28", Operacion: &operacion})
	if err != nil || !reflect.DeepEqual(conservado, ajuste) {
		t.Fatalf("la decisión aplicada se conserva: %+v %v", conservado, err)
	}
	original := "2024-07-03"
	deshecho, err := g.Decidir(ajuste, nil, "Se retira la propuesta de fechas", AjusteFechas{Recepcion: original, Operacion: &original})
	if err != nil || deshecho.FechaRecepcion != "" || deshecho.FechaOperacion != nil || !reflect.DeepEqual(deshecho.Lineas, previo.Lineas) {
		t.Fatalf("volver a las fechas anotadas retira solo sus ajustes: %+v %v", deshecho, err)
	}
}

func TestAjustarFechasRechazaFechasImposiblesOtroEjercicioYFaltaDeFuente(t *testing.T) {
	g := gastoConFechas(t, "03-07-2024", "03-07-2024")
	casos := []struct {
		nombre, recepcion, operacion, nota, error string
	}{
		{"recepción imposible", "2024-06-31", "2024-05-27", "Factura", "fecha de recepción"},
		{"recepción sin formato ISO", "28/05/2024", "2024-05-27", "Factura", "fecha de recepción"},
		{"recepción antes de expedición", "2024-05-26", "2024-05-25", "Factura", "B4_2000109"},
		{"recepción de otro ejercicio", "2025-01-01", "2024-05-27", "Factura", "traslado entre libros"},
		{"operación imposible", "2024-05-28", "2024-02-30", "Factura", "fecha de operación"},
		{"sin motivo ni fuente", "2024-05-28", "2024-05-27", "  ", "nota"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			ajuste := AjusteGasto{Clave: g.Clave, FechaRecepcion: caso.recepcion, FechaOperacion: &caso.operacion, Nota: caso.nota}
			if _, err := g.Cambios(ajuste); err == nil || !strings.Contains(err.Error(), caso.error) {
				t.Fatalf("la revisión debe rechazar el ajuste con %q: %v", caso.error, err)
			}
			if data, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{g}, []AjusteGasto{ajuste}); err == nil || len(data) != 0 {
				t.Fatalf("no se debe generar una petición inválida: %s %v", data, err)
			}
		})
	}
}

func TestLaFechaDeOperacionSePuedeIncorporarConservarOQuitar(t *testing.T) {
	casos := []struct {
		nombre, antes, despues string
		pedida                 *string
	}{
		{nombre: "incorporar", despues: "27-05-2024", pedida: new("2024-05-27")},
		{nombre: "conservar", antes: "27-05-2024", despues: "27-05-2024"},
		{nombre: "quitar", antes: "27-05-2024", pedida: new("")},
		{nombre: "operación posterior a recepción", despues: "04-07-2024", pedida: new("2024-07-04")},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			g := gastoConFechas(t, caso.antes, "03-07-2024")
			a := AjusteGasto{Clave: g.Clave, FechaOperacion: caso.pedida, Nota: "Fecha de operación documentada"}
			data, _, err := EscribirGastosConFactura(ana, "2024", Modificacion, []GastoRecibido{g}, []AjusteGasto{a})
			if err != nil {
				t.Fatal(err)
			}
			validate(t, esquemaAltaGastos, data)
			anotado := gastoConFechas(t, caso.despues, "03-07-2024")
			if discrepancias, err := VerificarGastosConFactura(data, []GastoRecibido{anotado}); err != nil || len(discrepancias) != 0 {
				t.Fatalf("se debe confirmar la operación solicitada: %+v %v", discrepancias, err)
			}
			if anotado.Factura().Operacion != diaISO(caso.despues) {
				t.Fatalf("la fecha de operación se muestra en ISO: %+v", anotado.Factura())
			}
		})
	}
}
