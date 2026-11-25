package lroeapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const claveUno = "2.1|B00000001|2024|F-1|2024-05-27"

func arbolConAjustes(t *testing.T) string {
	t.Helper()
	root := arbolConConsulta(t)
	if err := archivos.WriteJSON(filepath.Join(root, "asistencia", "lroe-gastos-2024.json"), ajustesDePrueba, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func porClaveAjustable(t *testing.T, r RevisionAjustes, clave string) FacturaAjustable {
	t.Helper()
	for _, f := range r.Facturas {
		if f.Clave == clave {
			return f
		}
	}
	t.Fatalf("no está %s", clave)
	return FacturaAjustable{}
}

// aplicarEnLaConsulta guarda una consulta posterior en la que el LROE ya recoge la petición del expediente.
func aplicarEnLaConsulta(t *testing.T, root string, expediente *Expediente) {
	t.Helper()
	request, _ := os.ReadFile(filepath.Join(root, expediente.Carpeta(), "peticion.xml"))
	folder := filepath.Join(root, "originales/lroe/servicio/2026-10-23T090000")
	os.MkdirAll(folder, 0o755)
	if err := os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), comoConsulta(request), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLaRevisionDeAjustesDiceDeCadaFacturaSiSuAjusteEstaPendienteOAplicado(t *testing.T) {
	root := arbolConAjustes(t)
	r, err := RevisarAjustes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if r.Consulta != consultaGuardada || r.Fichero != "asistencia/lroe-gastos-2024.json" || len(r.Facturas) != 5 {
		t.Fatalf("%s %s %d", r.Consulta, r.Fichero, len(r.Facturas))
	}
	tienda := porClaveAjustable(t, r, claveTienda)
	if tienda.Estado != Pendiente || tienda.Ajuste == nil || len(tienda.Cambios) != 4 || tienda.Factura.Numero != "4729" || len(tienda.Lineas) != 1 {
		t.Errorf("tienda %+v", tienda)
	}
	uno := porClaveAjustable(t, r, claveUno)
	if uno.Estado != SinAjuste || uno.Ajuste != nil || len(uno.Avisos) != 1 || !strings.Contains(uno.Avisos[0], "sin concepto") {
		t.Errorf("uno %+v", uno)
	}
	if r.Opciones["Concepto"]["602"] == "" || r.Opciones["BienAfectoIRPFYOIVA"]["R"] == "" || len(r.Ajustables) != 7 || len(r.Completables) != 2 {
		t.Errorf("opciones %v", r.Opciones)
	}

	modificacion, err := PrepararGastos(root, now, "gastos-2024", ane, ajustesDePrueba, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	aplicarEnLaConsulta(t, root, modificacion)
	if r, err = RevisarAjustes(root, "2024"); err != nil {
		t.Fatal(err)
	}
	if tienda := porClaveAjustable(t, r, claveTienda); tienda.Estado != Aplicado || len(tienda.Cambios) != 0 || len(tienda.Avisos) != 0 {
		t.Errorf("tras el envío %+v", tienda)
	}
	if _, err := RevisarAjustes(root, "24"); err == nil {
		t.Error("ejercicio de cuatro cifras")
	}
}

func TestUnAjusteSinSuFacturaSeEnsenaYSePuedeQuitar(t *testing.T) {
	root := arbolConConsulta(t)
	huerfano := Ajustes{Ejercicio: "2024", Ajustes: []lroe.AjusteGasto{{Clave: "2.1|B00000009|2024|Z-1|2024-01-01", Nota: "anulada después"}}}
	archivos.WriteJSON(filepath.Join(root, "asistencia", "lroe-gastos-2024.json"), huerfano, 0o644)
	r, err := RevisarAjustes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if f := porClaveAjustable(t, r, huerfano.Ajustes[0].Clave); f.Estado != SinFactura || f.Ajuste == nil {
		t.Errorf("%+v", f)
	}
	if _, err := GuardarAjuste(root, "2024", huerfano.Ajustes[0].Clave, []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"Concepto": "602"}}}, ""); err == nil {
		t.Error("sin factura solo se quita")
	}
	if _, err := GuardarAjuste(root, "2024", huerfano.Ajustes[0].Clave, nil, ""); err != nil {
		t.Fatal(err)
	}
	var guardado Ajustes
	archivos.ReadJSON(filepath.Join(root, "asistencia", "lroe-gastos-2024.json"), &guardado)
	if len(guardado.Ajustes) != 0 {
		t.Errorf("%+v", guardado)
	}
}

func TestGuardarUnAjusteDesdeElPanelEscribeSoloLoQueCambiaYQuitaElQueNoCambiaNada(t *testing.T) {
	root := arbolConConsulta(t)
	path := filepath.Join(root, "asistencia", "lroe-gastos-2024.json")
	pedido := []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"Epigrafe": "197330", "Concepto": "602", "ImporteGastoIRPF": "98.40", "BienAfectoIRPFYOIVA": "N"}}}
	f, err := GuardarAjuste(root, "2024", claveUno, pedido, "bombillas")
	if err != nil {
		t.Fatal(err)
	}
	if f.Estado != Pendiente || len(f.Ajuste.Lineas[0].Campos) != 3 || f.Ajuste.Nota != "bombillas" {
		t.Errorf("%+v", f)
	}
	var guardado Ajustes
	if err := archivos.ReadJSON(path, &guardado); err != nil || guardado.Ejercicio != "2024" || guardado.Criterio == "" || len(guardado.Ajustes) != 1 {
		t.Fatalf("%+v %v", guardado, err)
	}
	antes, _ := os.ReadFile(path)
	if _, err := GuardarAjuste(root, "2024", claveUno, []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"Concepto": "999"}}}, ""); err == nil {
		t.Error("un concepto que no existe")
	}
	if despues, _ := os.ReadFile(path); string(antes) != string(despues) {
		t.Error("un ajuste que no vale no toca el fichero")
	}
	if _, err := GuardarAjuste(root, "2024", claveTienda, ajustesDePrueba.Ajustes[0].Lineas, ""); err != nil {
		t.Fatal(err)
	}
	vuelta := []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"Concepto": "", "ImporteGastoIRPF": "", "BienAfectoIRPFYOIVA": ""}}}
	if f, err := GuardarAjuste(root, "2024", claveUno, vuelta, ""); err != nil || f.Estado != SinAjuste || f.Ajuste != nil {
		t.Errorf("pedir lo anotado quita el ajuste: %+v %v", f, err)
	}
	archivos.ReadJSON(path, &guardado)
	if len(guardado.Ajustes) != 1 || guardado.Ajustes[0].Clave != claveTienda {
		t.Errorf("%+v", guardado.Ajustes)
	}
	if f, err := GuardarAjuste(root, "2024", claveTienda, nil, ""); err != nil || f.Ajuste != nil || f.Estado != SinAjuste {
		t.Errorf("sin líneas se quita: %+v %v", f, err)
	}
	if _, err := GuardarAjuste(root, "2024", "2.1|X|2024|1|2024-01-01", pedido, ""); err == nil {
		t.Error("una factura que no está")
	}
}

func TestPrepararAjustesFormaLaSemillaYLaModificacionConLosPendientes(t *testing.T) {
	root := arbolConAjustes(t)
	semilla, modificacion, err := PrepararAjustes(root, now, "ajustes-2024", ane, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta || semilla.Nombre != "ajustes-2024-semilla" || len(semilla.Registros) != 2 {
		t.Errorf("semilla %+v", semilla)
	}
	if modificacion.Operacion != lroe.Modificacion || modificacion.Base != consultaGuardada || len(modificacion.Registros) != 2 {
		t.Errorf("modificación %+v", modificacion)
	}
	aplicarEnLaConsulta(t, root, modificacion)
	if _, _, err := PrepararAjustes(root, now.Add(time.Hour), "otra", ane, "2024"); err == nil || !strings.Contains(err.Error(), "no hay ajustes pendientes") {
		t.Errorf("todo aplicado: %v", err)
	}
}

func TestUnAjusteConUnBienSinAltaEnEl31NoSePrepara(t *testing.T) {
	root := arbolConConsulta(t)
	bien := []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"BienAfectoIRPFYOIVA": "R", "ReferenciaBien": "PORTATIL"}}}
	f, err := GuardarAjuste(root, "2024", claveTienda, bien, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Avisos) != 1 || !strings.Contains(f.Avisos[0], "PORTATIL") {
		t.Errorf("%+v", f.Avisos)
	}
	if _, _, err := PrepararAjustes(root, now, "ajustes-2024", ane, "2024"); err == nil || !strings.Contains(err.Error(), "PORTATIL") {
		t.Errorf("bien sin alta: %v", err)
	}
}

// NF-IVA art. 108.Dos.5: por debajo de 3.005,06 € un bien no es de inversión para el IVA.
func TestUnAjusteQueMarcaBienDeInversionPorDebajoDelUmbralAvisa(t *testing.T) {
	root := arbolConConsulta(t)
	bien := []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{"BienAfectoIRPFYOIVA": "I", "ReferenciaBien": "PORTATIL"}}}
	f, err := GuardarAjuste(root, "2024", claveTienda, bien, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(f.Avisos, " "), "3.005,06") {
		t.Errorf("%+v", f.Avisos)
	}
}

// La orden de la terminal prepara directamente desde un fichero de ajustes: tampoco puede preparar un bien sin alta.
func TestPrepararGastosNoAdmiteUnBienSinAltaEnEl31(t *testing.T) {
	root := arbolConConsulta(t)
	ajustes := Ajustes{Ejercicio: "2024", Ajustes: []lroe.AjusteGasto{{Clave: claveTienda, Lineas: []lroe.AjusteLinea{{Linea: 1,
		Campos: map[string]string{"BienAfectoIRPFYOIVA": "R", "ReferenciaBien": "PORTATIL"}}}}}}
	if _, err := PrepararGastos(root, now, "ajustes-2024", ane, ajustes, lroe.Modificacion); err == nil || !strings.Contains(err.Error(), "PORTATIL") {
		t.Errorf("%v", err)
	}
}

func TestGuardarCorreccionDeImportesDeFacturaRecibida(t *testing.T) {
	root := arbolConConsulta(t)
	corregir, total := true, "121.00"
	lineas := []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{
		"BaseImponible": "100.00", "TipoImpositivo": "21.00", "CuotaIVASoportada": "21.00",
		"BienAfectoIRPFYOIVA": "N", "Concepto": "602", "ImporteGastoIRPF": "100.00"}}}
	f, err := GuardarAjusteConImportes(root, "2024", claveTienda, lineas, "Factura cotejada", lroe.AjusteImportes{Correccion: &corregir, ImporteTotal: &total})
	if err != nil {
		t.Fatal(err)
	}
	if f.Estado != Pendiente || f.Ajuste == nil || !f.Ajuste.Correccion || f.Ajuste.ImporteTotal != "121.00" || f.Ajuste.Lineas[0].Campos["TipoImpositivo"] != "21.00" {
		t.Fatalf("corrección guardada: %+v", f)
	}
	guardada, err := RevisarAjustes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if got := porClaveAjustable(t, guardada, claveTienda); got.Estado != Pendiente || got.Ajuste == nil || got.Ajuste.ImporteTotal != "121.00" {
		t.Fatalf("revisión: %+v", got)
	}
	consultados, err := lroe.LeerGastosRecibidos(consultaDePrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	var tienda lroe.GastoRecibido
	for _, g := range consultados {
		if g.Clave == claveTienda {
			tienda = g
		}
	}
	peticion, _, err := lroe.EscribirGastosConFactura(ane, "2024", lroe.Modificacion, []lroe.GastoRecibido{tienda}, []lroe.AjusteGasto{*f.Ajuste})
	if err != nil {
		t.Fatal(err)
	}
	nuevaConsulta := filepath.Join(root, "originales/lroe/servicio/2026-10-26T120000")
	if err := os.MkdirAll(nuevaConsulta, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nuevaConsulta, "140-2024-2.1-p1.xml"), comoConsulta(peticion), 0o600); err != nil {
		t.Fatal(err)
	}
	aplicada, err := RevisarAjustes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if got := porClaveAjustable(t, aplicada, claveTienda); got.Estado != Aplicado || got.Ajuste == nil || !got.Ajuste.Correccion {
		t.Fatalf("corrección aplicada: %+v", got)
	}
}
