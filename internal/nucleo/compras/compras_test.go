package compras

import (
	"os"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func anotadas(t *testing.T) map[string]*lroe.GastoRecibido {
	t.Helper()
	data, err := os.ReadFile("testdata/anotadas-2026.xml")
	if err != nil {
		t.Fatal(err)
	}
	gastos, err := lroe.LeerGastosRecibidos(data)
	if err != nil {
		t.Fatal(err)
	}
	porNumero := map[string]*lroe.GastoRecibido{}
	for i := range gastos {
		porNumero[gastos[i].Factura().Numero] = &gastos[i]
	}
	return porNumero
}

var nuevo = Proveedor{Nombre: "Nuevo SL", NIF: "B00000010", Pais: "ES"}

func factura(proveedor Proveedor, numero, fecha string, total int64, lineas ...Linea) Recibida {
	return Recibida{Proveedor: proveedor, Numero: numero, Fecha: fecha, Descripcion: "Compra de prueba", Total: total, Lineas: lineas}
}

func campos(t *testing.T, p Propuesta, n int) map[string]string {
	t.Helper()
	if len(p.Factura.Lineas) <= n {
		t.Fatalf("%d líneas: %+v", len(p.Factura.Lineas), p.Factura)
	}
	return p.Factura.Lineas[n]
}

func iguales(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func contiene(avisos []string, texto string) bool {
	for _, a := range avisos {
		if strings.Contains(a, texto) {
			return true
		}
	}
	return false
}

func TestConLaUltimaAnotacionDelProveedorSeCopiaSuCalificacionYSuIdentificacion(t *testing.T) {
	f := factura(Proveedor{Nombre: "Empresa IA Ltd"}, "AI-2", "2026-09-07", 5201, Linea{Base: 4298, Tipo: 2100})
	p, err := Proponer(f, anotadas(t)["AI-1"], "276300")
	if err != nil {
		t.Fatal(err)
	}
	g := p.Factura
	if g.EmisorPais != "IE" || g.EmisorTipoID != "02" || g.EmisorID != "IE0000009X" || g.EmisorNIF != "" || g.EmisorNombre != "EMPRESA IA LIMITED" ||
		g.Numero != "AI-2" || g.FechaExpedicion != "2026-09-07" || g.FechaRecepcion != "2026-09-07" || g.TipoFactura != "F1" || g.Clave != "01" ||
		g.ImporteTotal != "52.01" || g.Descripcion != "Compra de prueba" || p.Origen != DelProveedor {
		t.Errorf("%+v %s", g, p.Origen)
	}
	want := map[string]string{"Epigrafe": "276300", "BienAfectoIRPFYOIVA": "N", "Concepto": "629", "InversionSujetoPasivo": "N",
		"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": "N", "BaseImponible": "42.98", "TipoImpositivo": "21.00",
		"CuotaIVASoportada": "9.03", "CuotaIVADeducible": "0.00", "ImporteGastoIRPF": "42.98"}
	if got := campos(t, p, 0); !iguales(got, want) {
		t.Errorf("%v", got)
	}
	if err := g.Validar("2026"); err != nil {
		t.Error(err)
	}
}

func TestLaProporcionDeDeducibleYDeGastoIRPFSeAplicaALaCompraNueva(t *testing.T) {
	f := factura(Proveedor{Nombre: "Restaurante", NIF: "B00000008", Pais: "ES"}, "R-2", "2026-02-10", 3300, Linea{Base: 3000, Tipo: 1000})
	f.TipoFactura = "F2"
	p, err := Proponer(f, anotadas(t)["R-1"], "276300")
	if err != nil {
		t.Fatal(err)
	}
	l := campos(t, p, 0)
	if l["ImporteGastoIRPF"] != "15.00" || l["CuotaIVADeducible"] != "0.00" || l["CuotaIVASoportada"] != "3.00" || p.Factura.TipoFactura != "F2" ||
		p.Factura.EmisorNIF != "B00000008" {
		t.Errorf("%v %+v", l, p.Factura)
	}
	if err := p.Factura.Validar("2026"); err != nil {
		t.Error(err)
	}
}

func TestUnBienAfectoComoElAnteriorPideLaReferenciaDelBienNuevo(t *testing.T) {
	f := factura(Proveedor{Nombre: "Tienda", NIF: "ESB00000007", Pais: "ES"}, "E-2", "2026-06-01", 12100, Linea{Base: 10000, Tipo: 2100})
	p, err := Proponer(f, anotadas(t)["E-1"], "276300")
	if err != nil {
		t.Fatal(err)
	}
	l := campos(t, p, 0)
	if l["BienAfectoIRPFYOIVA"] != "R" || l["ReferenciaBien"] != "" || l["Concepto"] != "" || l["CuotaIVADeducible"] != "21.00" ||
		p.Factura.EmisorNIF != "B00000007" || !contiene(p.Avisos, "referencia") {
		t.Errorf("%v %+v %v", l, p.Factura, p.Avisos)
	}
}

func TestSinAnotacionPreviaElTitularEligeElConcepto(t *testing.T) {
	f := factura(nuevo, "N-1", "2026-03-01", 32780, Linea{Base: 18000, Tipo: 2100}, Linea{Base: 10000, Tipo: 1000})
	p, err := Proponer(f, nil, "276300")
	if err != nil {
		t.Fatal(err)
	}
	if p.Origen != Ninguno || len(p.Factura.Lineas) != 2 || p.Factura.TipoFactura != "F1" || p.Factura.Clave != "01" ||
		!contiene(p.Avisos, "proveedor nuevo") || !contiene(p.Avisos, "concepto") {
		t.Fatalf("%+v %v", p.Factura, p.Avisos)
	}
	uno, dos := campos(t, p, 0), campos(t, p, 1)
	if uno["BaseImponible"] != "180.00" || uno["CuotaIVASoportada"] != "37.80" || uno["CuotaIVADeducible"] != "37.80" || uno["Epigrafe"] != "276300" ||
		uno["Concepto"] != "" || uno["ImporteGastoIRPF"] != "" || dos["TipoImpositivo"] != "10.00" || dos["CuotaIVASoportada"] != "10.00" {
		t.Errorf("%v %v", uno, dos)
	}
	if p.Factura.ImporteTotal != "327.80" {
		t.Errorf("total %s", p.Factura.ImporteTotal)
	}
	nd, _ := Proponer(factura(nuevo, "N-4", "2026-03-04", 12100, Linea{Base: 10000, Tipo: 2100, NoDeducible: true}), nil, "276300")
	if l := campos(t, nd, 0); l["CuotaIVASoportada"] != "21.00" || l["CuotaIVADeducible"] != "0.00" {
		t.Errorf("IVA no deducible %v", l)
	}
}

func TestSinNIFNiAnotacionPreviaLaPropuestaNoSePuedeEnviar(t *testing.T) {
	p, err := Proponer(factura(Proveedor{Nombre: "Sin NIF"}, "X-1", "2026-03-01", 1210, Linea{Base: 1000, Tipo: 2100}), nil, "276300")
	if err != nil {
		t.Fatal(err)
	}
	if !contiene(p.Avisos, "NIF") || p.Factura.Validar("2026") == nil {
		t.Errorf("%v", p.Avisos)
	}
	if _, err := Proponer(factura(nuevo, "X-2", "2026-03-01", 1210), nil, "276300"); err == nil {
		t.Error("una factura sin líneas")
	}
	if _, err := Proponer(factura(nuevo, "X-3", "2026-03-01", 1210, Linea{Base: 1000, Tipo: -2100}), nil, "276300"); err == nil {
		t.Error("un tipo de IVA negativo")
	}
}

func TestSiElTotalNoCuadraPorUnCentimoSeAjustaLaCuotaYSiNoSeAvisa(t *testing.T) {
	anterior := anotadas(t)["R-1"]
	p, _ := Proponer(factura(Proveedor{Nombre: "Restaurante", NIF: "B00000008", Pais: "ES"}, "T-1", "2026-03-01", 1211, Linea{Base: 1000, Tipo: 2100}), anterior, "276300")
	if l := campos(t, p, 0); l["CuotaIVASoportada"] != "2.11" || p.Factura.Validar("2026") != nil || !contiene(p.Avisos, "cuota soportada") {
		t.Errorf("%v %v %v", l, p.Factura.Validar("2026"), p.Avisos)
	}
	lejos, _ := Proponer(factura(nuevo, "T-2", "2026-03-01", 2000, Linea{Base: 1000, Tipo: 2100}), nil, "276300")
	if !contiene(lejos.Avisos, "no cuadra") {
		t.Errorf("%v", lejos.Avisos)
	}
}

func TestCadaLineaSeCalificaAparteAunqueTenganElMismoTipo(t *testing.T) {
	p, err := Proponer(factura(nuevo, "L-1", "2026-03-01", 13310, Linea{Base: 10000, Tipo: 2100}, Linea{Base: 1000, Tipo: 2100}), nil, "276300")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Factura.Lineas) != 2 || campos(t, p, 0)["BaseImponible"] != "100.00" || campos(t, p, 1)["BaseImponible"] != "10.00" {
		t.Errorf("%+v", p.Factura.Lineas)
	}
}

func TestUnProveedorExtranjeroVaConSuNIFIVAOConOtroDocumento(t *testing.T) {
	linea := Linea{Base: 1000, Tipo: 2100}
	ue, _ := Proponer(factura(Proveedor{Nombre: "Tienda alemana", NIF: "DE350000000", Pais: "DE"}, "F-1", "2026-03-01", 1210, linea), nil, "276300")
	if f := ue.Factura; f.EmisorPais != "DE" || f.EmisorTipoID != "02" || f.EmisorID != "DE350000000" || f.EmisorNIF != "" {
		t.Errorf("UE %+v", f)
	}
	fuera, _ := Proponer(factura(Proveedor{Nombre: "Fábrica", NIF: "66000000", Pais: "HK"}, "F-1", "2026-03-01", 1210, linea), anotadas(t)["R-1"], "276300")
	if f := fuera.Factura; f.EmisorPais != "HK" || f.EmisorTipoID != "06" || f.EmisorID != "66000000" || f.EmisorNombre != "Fábrica" ||
		f.TipoFactura != "F1" || fuera.Origen != Ninguno || !contiene(fuera.Avisos, "otro proveedor") {
		t.Errorf("la anotación de otro proveedor no se copia: %+v %v", f, fuera.Avisos)
	}
	if err := fuera.Factura.Validar("2026"); err != nil {
		t.Error(err)
	}
}

func cuota(c int64) *int64 { return &c }

// NF-IVA art. 97.Tres: no se deduce más de la cuota consignada en la factura. El descuadre del total solo se tolera
// en céntimos, va a la cuota soportada de una línea con IVA y nunca a la deducible.
func TestElRedondeoNuncaVaALaDeducibleNiAUnaLineaAlCero(t *testing.T) {
	cents, _ := Proponer(factura(nuevo, "D-1", "2026-03-01", 1211, Linea{Base: 1000, Tipo: 2100}), nil, "276300")
	if l := campos(t, cents, 0); l["CuotaIVASoportada"] != "2.11" || l["CuotaIVADeducible"] != "2.10" {
		t.Errorf("%v", l)
	}
	far, _ := Proponer(factura(nuevo, "D-2", "2026-03-01", 1299, Linea{Base: 1000, Tipo: 2100}), nil, "276300")
	if l := campos(t, far, 0); l["CuotaIVASoportada"] != "2.10" || !contiene(far.Avisos, "no cuadra") || far.Factura.Validar("2026") == nil {
		t.Errorf("89 céntimos no son redondeo: %v %v", l, far.Avisos)
	}
	zero, _ := Proponer(factura(nuevo, "D-3", "2026-03-01", 1001, Linea{Base: 1000, Tipo: 0}), nil, "276300")
	if l := campos(t, zero, 0); l["CuotaIVASoportada"] != "0.00" || l["CuotaIVADeducible"] != "0.00" || !contiene(zero.Avisos, "no cuadra") {
		t.Errorf("una línea al 0 %% no recibe cuota: %v %v", l, zero.Avisos)
	}
	typed, _ := Proponer(factura(nuevo, "D-4", "2026-03-01", 1211, Linea{Base: 1000, Tipo: 2100, Cuota: cuota(211)}), nil, "276300")
	if l := campos(t, typed, 0); l["CuotaIVASoportada"] != "2.11" || l["CuotaIVADeducible"] != "2.11" || contiene(typed.Avisos, "cuota soportada") {
		t.Errorf("la cuota tecleada es la de la factura: %v %v", l, typed.Avisos)
	}
}

func TestLaCalificacionCopiadaSeAvisaSiempre(t *testing.T) {
	p, _ := Proponer(factura(Proveedor{Nombre: "Empresa IA Ltd"}, "AI-2", "2026-09-07", 5201, Linea{Base: 4298, Tipo: 2100}), anotadas(t)["AI-1"], "276300")
	if !contiene(p.Avisos, "copiada de la factura AI-1") || !contiene(p.Avisos, "bien") {
		t.Errorf("%v", p.Avisos)
	}
}

func TestFechasSerieYTipoDeFacturaSonLosDeLaFactura(t *testing.T) {
	f := factura(nuevo, "123", "2026-02-27", 1210, Linea{Base: 1000, Tipo: 2100})
	f.Serie, f.Recepcion, f.Operacion, f.TipoFactura = "2026", "2026-03-02", "2026-02-25", "F1"
	p, _ := Proponer(f, nil, "276300")
	if g := p.Factura; g.Serie != "2026" || g.FechaExpedicion != "2026-02-27" || g.FechaRecepcion != "2026-03-02" || g.FechaOperacion != "2026-02-25" ||
		contiene(p.Avisos, "recepción") || contiene(p.Avisos, "NIF del destinatario") {
		t.Errorf("%+v %v", g, p.Avisos)
	}
	if err := p.Factura.Validar("2026"); err != nil {
		t.Error(err)
	}
	sinDatos, _ := Proponer(factura(nuevo, "124", "2026-02-27", 1210, Linea{Base: 1000, Tipo: 2100}), nil, "276300")
	if !contiene(sinDatos.Avisos, "recepción") || !contiene(sinDatos.Avisos, "NIF del destinatario") || sinDatos.Factura.FechaRecepcion != "2026-02-27" {
		t.Errorf("%v", sinDatos.Avisos)
	}
	ticket := factura(nuevo, "125", "2026-02-27", 1210, Linea{Base: 1000, Tipo: 2100})
	ticket.TipoFactura = "F2"
	if l := campos(t, mustPropose(t, ticket), 0); l["CuotaIVADeducible"] != "0.00" {
		t.Errorf("una F2 no tiene cuota deducible: %v", l)
	}
}

func mustPropose(t *testing.T, f Recibida) Propuesta {
	t.Helper()
	p, err := Proponer(f, nil, "276300")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUnAbonoSeDaDeAltaComoRectificativa(t *testing.T) {
	abono := factura(nuevo, "A-7", "2026-03-10", -1210, Linea{Base: -1000, Tipo: 2100})
	abono.Serie, abono.TipoFactura = "AB", "F1"
	abono.Rectifica = &Rectificada{Serie: "2026", Numero: "123", Fecha: "2026-02-27"}
	p := mustPropose(t, abono)
	r := p.Factura.Rectificativa
	if r == nil || r.Codigo != "R1" || r.Tipo != "I" || len(r.Rectificadas) != 1 || r.Rectificadas[0].Numero != "123" || !contiene(p.Avisos, "R1") {
		t.Fatalf("%+v %v", r, p.Avisos)
	}
	if err := p.Factura.Validar("2026"); err != nil {
		t.Error(err)
	}
	suelto := factura(nuevo, "A-8", "2026-03-10", -1210, Linea{Base: -1000, Tipo: 2100})
	p = mustPropose(t, suelto)
	if !contiene(p.Avisos, "rectifica") || p.Factura.Validar("2026") == nil {
		t.Errorf("un importe negativo sin factura rectificada: %v", p.Avisos)
	}
}

func TestPaisesYDocumentosDelProveedor(t *testing.T) {
	linea := Linea{Base: 1000, Tipo: 2100}
	for nif, pais := range map[string]string{"EL123456789": "GR", "XI123456789": "GB"} {
		p := mustPropose(t, factura(Proveedor{Nombre: "Proveedor", NIF: nif}, "P-1", "2026-03-01", 1210, linea))
		if f := p.Factura; f.EmisorPais != pais || f.EmisorID != nif || f.EmisorTipoID != "02" || f.Validar("2026") != nil {
			t.Errorf("%s: %+v %v", nif, f, f.Validar("2026"))
		}
	}
	p := mustPropose(t, factura(Proveedor{Nombre: "Nuevo SL", NIF: "B-00.000.010", Pais: "ES"}, "P-2", "2026-03-01", 1210, linea))
	if p.Factura.EmisorNIF != "B00000010" {
		t.Errorf("%+v", p.Factura)
	}
}

// Preguntas frecuentes de Batuz, n.º 219: la adquisición a un proveedor de la UE sin IVA va con clave 09 y el titular
// calcula la cuota soportada y la deducible.
func TestUnProveedorDeLaUESinIVAAvisaDeLaClave09(t *testing.T) {
	p := mustPropose(t, factura(Proveedor{Nombre: "Tienda alemana", NIF: "DE350000000", Pais: "DE"}, "U-1", "2026-03-01", 1000,
		Linea{Base: 1000, Tipo: 0}))
	if !contiene(p.Avisos, "clave 09") {
		t.Errorf("%v", p.Avisos)
	}
}

func TestUnaLineaMarcadaComoBienDeInversionPorDebajoDelUmbralAvisa(t *testing.T) {
	for marca, base := range map[string]string{"I": "100.00", "R": "3005.06"} {
		if aviso := lroe.AvisoBienDeInversion(marca, base); !strings.Contains(aviso, "3.005,06") {
			t.Errorf("%s %s: %q", marca, base, aviso)
		}
	}
	for marca, base := range map[string]string{"I": "3005.06", "R": "3005.05", "N": "9000.00", "": "9000.00"} {
		if aviso := lroe.AvisoBienDeInversion(marca, base); aviso != "" {
			t.Errorf("%s %s: %q", marca, base, aviso)
		}
	}
}
