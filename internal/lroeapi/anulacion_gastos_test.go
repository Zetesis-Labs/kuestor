package lroeapi

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func huellaTienda(t *testing.T) string {
	t.Helper()
	gastos, err := lroe.LeerGastosRecibidos(consultaDePrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gastos {
		if g.Clave == claveTienda {
			return lroe.HuellaGastoRecibido(g)
		}
	}
	t.Fatal("sin factura")
	return ""
}

func arbolConConsultaAnulacion(t *testing.T) string {
	t.Helper()
	root := arbolConConsulta(t)
	path := filepath.Join(root, consultaGuardada, "140-2024-2.1-p1.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "<NIF>12345678Z</NIF>", "<NIF>"+ane.NIF+"</NIF>", 1))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func consultaTiendaAnulada(t *testing.T) []byte {
	t.Helper()
	s := string(consultaDePrueba(t))
	i := strings.Index(s, "<NumFactura>4729</NumFactura>")
	if i < 0 {
		t.Fatal("sin tienda")
	}
	j := strings.Index(s[i:], "<EstadoRegistro>Correcto</EstadoRegistro>")
	if j < 0 {
		t.Fatal("sin estado")
	}
	j += i
	return []byte(s[:j] + "<EstadoRegistro>Anulado</EstadoRegistro>" + s[j+len("<EstadoRegistro>Correcto</EstadoRegistro>"):])
}

func acuseAnulacionTienda() []byte {
	return []byte(`<?xml version="1.0"?><r:LROEPF140GastosConFacturaAnulacionRespuesta xmlns:r="x"><DatosPresentacion><FechaPresentacion>25-10-2026 12:00:00</FechaPresentacion><NIFPresentador>12345678Z</NIFPresentador></DatosPresentacion><Registros><Registro><IDGasto><SerieFactura>2024</SerieFactura><NumFactura>4729</NumFactura><FechaExpedicionFactura>20-10-2024</FechaExpedicionFactura><EmisorFacturaRecibida><NIF>B00000002</NIF></EmisorFacturaRecibida></IDGasto><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></r:LROEPF140GastosConFacturaAnulacionRespuesta>`)
}

func TestAnulacionGastosSeEnsayaVerificaYConciliaSinAcuse(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	_, e, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "Factura duplicada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	acuse := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: acuseAnulacionTienda()}, nil
	}
	if err := Enviar(root, e, now.Add(2*time.Second), acuse, true); err != nil {
		t.Fatal(err)
	}
	if len(e.Pruebas.Registros) != 1 || e.Pruebas.Registros[0].ID != claveTienda {
		t.Fatalf("acuse AN0: %+v", e.Pruebas)
	}
	if err := VerificarEnPruebas(root, e, now.Add(3*time.Second), consultaQueDevuelve(consultaDePrueba(t))); err != nil {
		t.Fatal(err)
	}
	if len(e.Pruebas.Verificacion.Discrepancias) != 1 {
		t.Fatalf("estado Correcto no acredita anulación: %+v", e.Pruebas.Verificacion)
	}
	if err := VerificarEnPruebas(root, e, now.Add(4*time.Second), consultaQueDevuelve(consultaTiendaAnulada(t))); err != nil {
		t.Fatal(err)
	}
	if len(e.Pruebas.Verificacion.Discrepancias) != 0 {
		t.Fatalf("estado Anulado acredita anulación: %+v", e.Pruebas.Verificacion)
	}
	if err := Enviar(root, e, now.Add(time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }, false); !errors.Is(err, ErrSinRespuesta) {
		t.Fatalf("sin respuesta: %v", err)
	}
	consultaReal := strings.Replace(string(consultaTiendaAnulada(t)), "<NIF>12345678Z</NIF>", "<NIF>"+ane.NIF+"</NIF>", 1)
	if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve([]byte(consultaReal)), Consulta); err != nil {
		t.Fatal(err)
	}
	if e.Estado != "confirmado_por_consulta" || e.Conciliacion.Resultado != "coincide" || e.Real.Tipo != tipoSinRespuesta {
		t.Fatalf("conciliación: %+v", e)
	}
}

func TestPrepararAnulacionGastosConSemillaYMotivoInmutable(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	semilla, anulacion, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "Factura duplicada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta || semilla.Base != consultaGuardada {
		t.Fatalf("semilla: %+v", semilla)
	}
	if anulacion.SoloPruebas || anulacion.Operacion != lroe.Anulacion || anulacion.Esquema != lroe.EsquemaAnulacionGastosConFactura || anulacion.Motivo != "Factura duplicada" || anulacion.Base != consultaGuardada {
		t.Fatalf("anulación: %+v", anulacion)
	}
	if len(anulacion.Registros) != 1 || anulacion.Registros[0].Clave != claveTienda {
		t.Fatalf("registros: %+v", anulacion.Registros)
	}
	peticion, err := os.ReadFile(filepath.Join(root, anulacion.Carpeta(), "peticion.xml"))
	if err != nil || !strings.Contains(string(peticion), "<Operacion>AN0</Operacion>") {
		t.Fatalf("petición: %s %v", peticion, err)
	}
	releido, err := LeerExpediente(root, anulacion.Carpeta())
	if err != nil || releido.Motivo != "Factura duplicada" {
		t.Fatalf("motivo: %+v %v", releido, err)
	}
	otraSemilla, otraAnulacion, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "Factura duplicada", huellaTienda(t))
	if err != nil || otraSemilla.Carpeta() != semilla.Carpeta() || otraAnulacion.Carpeta() != anulacion.Carpeta() {
		t.Fatalf("reintento: %+v %+v %v", otraSemilla, otraAnulacion, err)
	}
}

func TestPrepararAnulacionGastosRechazaOrigenDesfasadoYNoVigente(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	if _, _, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "duplicada", "otra-huella"); !errors.Is(err, ErrOrigenDesfasado) {
		t.Errorf("huella: %v", err)
	}
	if _, _, err := PrepararAnulacionGastos(root, now, "anula-anulada", ane, "2024", "2.1|B00000004|2024|X-9|2024-12-01", "duplicada", "otra-huella"); err == nil {
		t.Error("anulada")
	}
	if _, _, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "", huellaTienda(t)); err == nil {
		t.Error("sin motivo")
	}
	if _, _, err := PrepararAnulacionGastos(arbolConConsulta(t), now, "anula-ajena", ane, "2024", claveTienda, "duplicada", huellaTienda(t)); err == nil || !strings.Contains(err.Error(), "no corresponde al obligado") {
		t.Errorf("consulta de otro obligado: %v", err)
	}
}

func TestReintentoTrasFalloEntreSemillaYAnulacionConservaSemilla(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	preexistente, err := Preparar(root, now.Add(time.Second), "anula-tienda", ane, "2026", lroe.Alta, []lroe.GastoSinFactura{reta("2026-01-31")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	colision := filepath.Join(root, preexistente.Carpeta())
	if _, _, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "Factura duplicada", huellaTienda(t)); err == nil {
		t.Fatal("falta colisión")
	}
	semillaRuta := filepath.Join(root, CarpetaEnvios, now.Format("2006-01-02T150405")+"-anula-tienda-semilla")
	antes, err := os.ReadFile(filepath.Join(semillaRuta, expedienteFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(colision, expedienteFile)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(colision, peticionFile)); err != nil {
		t.Fatal(err)
	}
	semilla, anulacion, err := PrepararAnulacionGastos(root, now.Add(time.Minute), "anula-tienda", ane, "2024", claveTienda, "Factura duplicada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	despues, err := os.ReadFile(filepath.Join(semillaRuta, expedienteFile))
	if err != nil || string(antes) != string(despues) || semilla.Momento != now.Format(time.RFC3339) || anulacion.Momento != now.Add(time.Second).Format(time.RFC3339) {
		t.Fatalf("recuperación: %+v %+v %v", semilla, anulacion, err)
	}
}

func TestPreflightAnulacionNoPermiteAnularFacturaCambiada(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	_, e, err := PrepararAnulacionGastos(root, now, "anula-tienda", ane, "2024", claveTienda, "Factura duplicada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join(root, consultaGuardada, "140-2024-2.1-p1.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ComprobarVigentes(root, e, consultaQueDevuelve(base)); err != nil {
		t.Fatalf("consulta vigente: %v", err)
	}
	if err := ComprobarVigentes(root, e, consultaQueDevuelve(consultaTiendaAnulada(t))); err == nil || !strings.Contains(err.Error(), "cambiaron") {
		t.Fatalf("factura cambiada: %v", err)
	}
}
