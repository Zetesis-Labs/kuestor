package facturas

import (
	"reflect"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func anotacion(id, tipo, serie, numero string) *registros.Lroe {
	return &registros.Lroe{ID: id, Tipo: tipo, Serie: &serie, Numero: &numero}
}

var indiceLroe = IndexarLroe([]*registros.Lroe{
	anotacion("venta", "ingreso", "F23", "0001"),
	anotacion("abono", "ingreso", "CN23", "0001"),
	anotacion("restaurante-1", "gasto", "2025", "55"),
	anotacion("restaurante-2", "gasto", "2025", "55"),
	anotacion("imprenta", "gasto", "", "F23 1234"),
	anotacion("tienda", "gasto", "DS-AEU-INV-ES-2024", "1234567"),
	anotacion("compra-mismo-numero", "gasto", "F23", "0001"),
	anotacion("bien", "bien", "", "F23 0001"),
})

func enlazadas(t *testing.T, got []*registros.Lroe, emparejamiento, wantEmparejamiento string, want ...string) {
	t.Helper()
	ids := []string{}
	for _, r := range got {
		ids = append(ids, r.ID)
	}
	if want == nil {
		want = []string{}
	}
	if !reflect.DeepEqual(ids, want) || emparejamiento != wantEmparejamiento {
		t.Errorf("%v %q, quería %v %q", ids, emparejamiento, want, wantEmparejamiento)
	}
}

func TestUnPDFDelLoteSeEnlazaConLaAnotacionDeSuSerieYNumero(t *testing.T) {
	got, e := indiceLroe.DelLote("facturas-venta/F230001 Cliente SL.pdf")
	enlazadas(t, got, e, Numero, "venta")
	got, e = indiceLroe.DelLote("facturas-compra/F230001 Cliente SL.pdf")
	enlazadas(t, got, e, Numero, "compra-mismo-numero")
	got, e = indiceLroe.DelLote("facturas-compra/55 Restaurante (Restaurante).pdf")
	enlazadas(t, got, e, NumeroCompartido, "restaurante-1", "restaurante-2")
}

func TestSiElNumeroSeEscribioDistintoSeEnlazaSinSignosNiEspacios(t *testing.T) {
	got, e := indiceLroe.DelLote("facturas-compra/F-23/1234 Imprenta Koop.pdf")
	enlazadas(t, got, e, NumeroAproximado, "imprenta")
	got, e = indiceLroe.DelLote("facturas-compra/DS-AEU-INV-ES-2024-1234567 TIENDA SARL.pdf")
	enlazadas(t, got, e, NumeroAproximado, "tienda")
}

func TestElNumeroDeLaFacturaDebeSerEntero(t *testing.T) {
	got, e := indiceLroe.DelLote("facturas-venta/F2300011 Cliente SL.pdf")
	enlazadas(t, got, e, "")
	got, e = indiceLroe.DelLote("facturas-compra/ Sin número.pdf")
	enlazadas(t, got, e, "")
	got, e = indiceLroe.DelLote("otra-carpeta/F230001 Cliente SL.pdf")
	enlazadas(t, got, e, "")
}

func TestUnAdjuntoDeHoldedSeEnlazaPorSuNumeroDeDocumento(t *testing.T) {
	got, e := indiceLroe.DelNumero("ingreso", "CN230001")
	enlazadas(t, got, e, Numero, "abono")
	got, e = indiceLroe.DelNumero("compra", "F23 1234")
	enlazadas(t, got, e, Numero, "imprenta")
	got, e = indiceLroe.DelNumero("compra", "")
	enlazadas(t, got, e, "")
}

func TestSiElNombreNoTraeElNumeroSeBuscaEnElTextoDeLaFactura(t *testing.T) {
	texto := "FACTURA\nNº factura: DS-AEU-INV-ES-2024-1234567\nTotal 12,10 €\nPedido 55"
	sinFactura := func(*registros.Lroe) bool { return false }
	got, e := indiceLroe.EnElTexto("compra", texto, sinFactura)
	enlazadas(t, got, e, NumeroEnElTexto, "tienda")
	conFactura := func(r *registros.Lroe) bool { return r.ID == "tienda" }
	got, e = indiceLroe.EnElTexto("compra", texto, conFactura)
	enlazadas(t, got, e, "")
	got, e = indiceLroe.EnElTexto("ingreso", texto, sinFactura)
	enlazadas(t, got, e, "")
}
