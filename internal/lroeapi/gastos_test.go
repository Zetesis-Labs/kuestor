package lroeapi

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const (
	consultaGuardada = "originales/lroe/servicio/2026-10-22T142654"
	claveTienda      = "2.1|B00000002|2024|4729|2024-10-20"
	claveGasolinera  = "2.1|A00000005|2024|010203/1/24/000111-2|2024-04-12"
)

func consultaDePrueba(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../nucleo/lroe/testdata/consulta-2.1-2024.xml")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func arbolConConsulta(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("sin xmllint")
	}
	root := t.TempDir()
	folder := filepath.Join(root, consultaGuardada)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2024-2.1-p1.xml"), consultaDePrueba(t), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

var ajustesDePrueba = Ajustes{Ejercicio: "2024", Ajustes: []lroe.AjusteGasto{
	{Clave: claveTienda, Lineas: []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{
		"BienAfectoIRPFYOIVA": "N", "Concepto": "629", "CuotaIVADeducible": "10.13", "ImporteGastoIRPF": "101.30"}}}},
	{Clave: claveGasolinera, Lineas: []lroe.AjusteLinea{{Linea: 1, Campos: map[string]string{
		"BienAfectoIRPFYOIVA": "N", "Concepto": "628", "ImporteGastoIRPF": "48.30"}}}},
}}

// comoConsulta convierte una petición del 2.1 en la respuesta de consulta que daría el servicio si la anotó tal cual.
func comoConsulta(peticion []byte) []byte {
	body := string(peticion)
	start, end := strings.Index(body, "<Gastos>"), strings.Index(body, "</Gastos>")
	gastos := strings.ReplaceAll(body[start:end+len("</Gastos>")], "<Gasto>", "<Gasto><DatosGasto>")
	gastos = strings.ReplaceAll(gastos, "</Gasto>", "</DatosGasto><DatosPresentacion><FechaPresentacionAlta>22-10-2026 18:00:00</FechaPresentacionAlta>"+
		"<NIFPresentadorUltModificacion>79732487C</NIFPresentadorUltModificacion><FechaPresentacionUltModificacion>22-10-2026 18:00:00</FechaPresentacionUltModificacion>"+
		"<ModoPresentacionUltModificacion>WEBSERVI</ModoPresentacionUltModificacion></DatosPresentacion>"+
		"<SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Gasto>")
	return []byte(`<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosConFacturaConsultaRespuesta xmlns:r="x">` +
		`<ResultadoConsulta><FechaConsulta>22-10-2026 18:00:01</FechaConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros>` +
		`<Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>2</NumRegistrosTotales></Paginacion>` +
		`</ResultadoConsulta>` + gastos + `</r:LROEPF140GastosConFacturaConsultaRespuesta>`)
}

func respuestaCorrecta(operacion string) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?><r:LROEPF140GastosConFacturaAltaModifRespuesta xmlns:r="x"><DatosPresentacion>` +
		`<FechaPresentacion>22-10-2026 18:00:00</FechaPresentacion><NIFPresentador>79732487C</NIFPresentador></DatosPresentacion><Registros>` +
		`<Registro><IDGasto><SerieFactura>2024</SerieFactura><NumFactura>4729</NumFactura><FechaExpedicionFactura>20-10-2024</FechaExpedicionFactura>` +
		`<EmisorFacturaRecibida><NIF>B00000002</NIF></EmisorFacturaRecibida></IDGasto><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro>` +
		`<Registro><IDGasto><SerieFactura>2024</SerieFactura><NumFactura>010203/1/24/000111-2</NumFactura><FechaExpedicionFactura>12-04-2024</FechaExpedicionFactura>` +
		`<EmisorFacturaRecibida><NIF>A00000005</NIF></EmisorFacturaRecibida></IDGasto><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro>` +
		`</Registros></r:LROEPF140GastosConFacturaAltaModifRespuesta>`)
}

func servicio(t *testing.T, operacion string, respuesta []byte) Envio {
	return func(cabecera string, peticion []byte) (Respuesta, error) {
		if !strings.Contains(cabecera, `"apa":"2.1"`) || !strings.Contains(string(peticion), "<Operacion>"+operacion+"</Operacion>") {
			t.Errorf("cabecera %s con petición %.120s", cabecera, peticion)
		}
		return Respuesta{Tipo: "Correcto", XML: respuesta}, nil
	}
}

func consultaQueDevuelve(data []byte) Envio {
	return func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto", XML: data}, nil }
}

func TestLaSemillaDePruebasCopiaLasFacturasYNuncaVaAlReal(t *testing.T) {
	root := arbolConConsulta(t)
	semilla, err := PrepararGastos(root, now, "gastos-2024-semilla", ane, ajustesDePrueba, lroe.Alta)
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Base != consultaGuardada || semilla.Subcapitulo != "2.1" || len(semilla.Registros) != 2 {
		t.Fatalf("%+v", semilla)
	}
	for _, r := range semilla.Registros {
		if len(r.Cambios) != 0 {
			t.Errorf("la semilla copia sin ajustes: %+v", r)
		}
	}
	if err := Enviar(root, semilla, now, servicio(t, lroe.Alta, respuestaCorrecta(lroe.Alta)), false); err == nil || !strings.Contains(err.Error(), "solo para el entorno de pruebas") {
		t.Errorf("la semilla fue al real: %v", err)
	}
	if err := Enviar(root, semilla, now, servicio(t, lroe.Alta, respuestaCorrecta(lroe.Alta)), true); err != nil {
		t.Fatal(err)
	}
	request, _ := os.ReadFile(filepath.Join(root, semilla.Carpeta(), "peticion.xml"))
	if err := VerificarEnPruebas(root, semilla, now, consultaQueDevuelve(comoConsulta(request))); err != nil {
		t.Fatal(err)
	}
	saved, _ := LeerExpediente(root, semilla.Carpeta())
	if saved.Pruebas.Verificacion == nil || len(saved.Pruebas.Verificacion.Discrepancias) != 0 || saved.Pruebas.Verificacion.Consulta != "2026-10-21T013000-pruebas-consulta-p1.xml" ||
		saved.Pruebas.Registros[0].ID != claveTienda {
		t.Errorf("%+v", saved.Pruebas)
	}
	if _, err := os.Stat(filepath.Join(root, semilla.Carpeta(), "2026-10-21T013000-pruebas-consulta-p1.xml")); err != nil {
		t.Error("la consulta de pruebas se guarda en el expediente:", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "originales/lroe/servicio")); len(entries) != 1 {
		t.Errorf("la consulta de pruebas no puede entrar en las consultas del LROE real: %d carpetas", len(entries))
	}
}

func TestLaModificacionSeEnsayaSeVerificaYAntesDelRealSeCompruebaQueNadieTocoLasFacturas(t *testing.T) {
	root := arbolConConsulta(t)
	modificacion, err := PrepararGastos(root, now, "gastos-2024", ane, ajustesDePrueba, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	if modificacion.SoloPruebas || len(modificacion.Registros[0].Cambios) != 4 || modificacion.Registros[1].Cambios[1] != (lroe.Cambio{Campo: "Línea 1 · Concepto", Despues: "628"}) {
		t.Fatalf("%+v", modificacion.Registros)
	}
	if err := Enviar(root, modificacion, now, servicio(t, lroe.Modificacion, respuestaCorrecta(lroe.Modificacion)), true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, modificacion, now, consultaQueDevuelve(consultaDePrueba(t))); err != nil {
		t.Fatal(err)
	}
	if d := modificacion.Pruebas.Verificacion.Discrepancias; len(d) != 2 || !strings.Contains(d[0].Detalle, `Línea 1 · CuotaIVADeducible: enviado "10.13", anotado ""`) {
		t.Errorf("si pruebas no guardó lo enviado, la verificación lo dice: %+v", d)
	}
	if got := modificacion.Pruebas.Verificacion.Resumen(); !strings.HasPrefix(got, "verificación con 2 diferencias") {
		t.Errorf("resumen %q", got)
	}

	if err := ComprobarVigentes(root, modificacion, consultaQueDevuelve(consultaDePrueba(t))); err != nil {
		t.Errorf("sin cambios en el LROE se puede enviar: %v", err)
	}
	request, _ := os.ReadFile(filepath.Join(root, modificacion.Carpeta(), "peticion.xml"))
	err = ComprobarVigentes(root, modificacion, consultaQueDevuelve(comoConsulta(request)))
	if err == nil || !strings.Contains(err.Error(), "2 facturas cambiaron") {
		t.Errorf("si alguien cambió las facturas no se envía: %v", err)
	}
}

func TestSinAjustesOConClavesQueNoEstanNoHayExpediente(t *testing.T) {
	root := arbolConConsulta(t)
	if _, err := PrepararGastos(root, now, "vacio", ane, Ajustes{Ejercicio: "2024"}, lroe.Modificacion); err == nil {
		t.Error("sin ajustes no hay expediente")
	}
	otra := Ajustes{Ejercicio: "2024", Ajustes: []lroe.AjusteGasto{{Clave: "2.1|B00000004|2024|X-9|2024-12-01"}}}
	if _, err := PrepararGastos(root, now, "anulada", ane, otra, lroe.Modificacion); err == nil {
		t.Error("una factura anulada no se reescribe")
	}
	if _, err := PrepararGastos(t.TempDir(), now, "sin-consulta", ane, ajustesDePrueba, lroe.Modificacion); err == nil || !strings.Contains(err.Error(), "sincroniza") {
		t.Errorf("sin consulta guardada: %v", err)
	}
}

func TestUnGastoConFacturaNoVaAlRealSinEnsayoVerificado(t *testing.T) {
	root := arbolConConsulta(t)
	modificacion, err := PrepararGastos(root, now, "gastos-2024", ane, ajustesDePrueba, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	real := servicio(t, lroe.Modificacion, respuestaCorrecta(lroe.Modificacion))
	if err := Enviar(root, modificacion, now, real, false); err == nil || !strings.Contains(err.Error(), "sin un ensayo") {
		t.Errorf("sin ensayo: %v", err)
	}
	if err := Enviar(root, modificacion, now, real, true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, modificacion, now, consultaQueDevuelve(consultaDePrueba(t))); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, modificacion, now, real, false); err == nil || !strings.Contains(err.Error(), "sin un ensayo") {
		t.Errorf("con diferencias en el ensayo: %v", err)
	}
	request, _ := os.ReadFile(filepath.Join(root, modificacion.Carpeta(), "peticion.xml"))
	if err := VerificarEnPruebas(root, modificacion, now.Add(time.Minute), consultaQueDevuelve(comoConsulta(request))); err != nil {
		t.Fatal(err)
	}
	if saved, _ := LeerExpediente(root, modificacion.Carpeta()); !ensayado(saved) {
		t.Errorf("la última verificación del ensayo es la que vale: %+v", saved.Pruebas.Verificacion)
	}
	if err := Enviar(root, modificacion, now, real, false); err != nil || modificacion.Estado != "enviado" {
		t.Errorf("ensayado y verificado: %v %s", err, modificacion.Estado)
	}
}

func TestLosResumenesAgrupanElMismoErrorEnVezDeRepetirlo(t *testing.T) {
	intento := &Intento{Tipo: "Incorrecto", Codigo: "B4_1000002", Mensaje: "Todos incorrectos"}
	var registros []Registro
	for i := range 34 {
		clave := strings.Repeat("x", i+1)
		registros = append(registros, Registro{Clave: clave, Titulo: "Factura " + clave})
		intento.Registros = append(intento.Registros, lroe.Resultado{ID: clave, Estado: "Incorrecto", Codigo: "B4_2000004", Descripcion: "El registro no existe en el sistema."})
	}
	intento.Registros[0].Codigo, intento.Registros[0].Descripcion = "B4_2000116", "Falta la referencia"
	got := intento.Resumen(registros)
	want := "Incorrecto · B4_1000002 Todos incorrectos; Factura x: Incorrecto B4_2000116 Falta la referencia; 33 anotaciones: Incorrecto B4_2000004 El registro no existe en el sistema."
	if got != want {
		t.Errorf("\n%s\n%s", got, want)
	}
	v := &Verificacion{Discrepancias: []lroe.Discrepancia{{Clave: "a", Detalle: "no está en el LROE"}, {Clave: "b", Detalle: "no está en el LROE"},
		{Clave: "c", Detalle: "no está en el LROE"}, {Clave: "d", Detalle: "no está en el LROE"}, {Clave: "e", Detalle: "está AceptadoConErrores"}}}
	if got := v.Resumen(); got != "verificación con 5 diferencias:\n4 anotaciones: no está en el LROE\ne: está AceptadoConErrores" {
		t.Errorf("%q", got)
	}
}

func TestUnExpedienteRetiradoNoSeEnviaNiAPruebasNiAlReal(t *testing.T) {
	root := arbolConConsulta(t)
	viejo, err := PrepararGastos(root, now, "gastos-2024", ane, ajustesDePrueba, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	ficha := filepath.Join(root, viejo.Carpeta(), "envio.json")
	antes, _ := os.ReadFile(ficha)
	if err := Retirar(root, viejo, now, " "); err == nil {
		t.Error("sin motivo no se retira")
	}
	if err := Retirar(root, viejo, now, "conceptos provisionales"); err != nil {
		t.Fatal(err)
	}
	saved, _ := LeerExpediente(root, viejo.Carpeta())
	if saved.Estado != "retirado" || saved.Retirado != "conceptos provisionales" {
		t.Errorf("%+v", saved)
	}
	if despues, _ := os.ReadFile(ficha); !bytes.Equal(antes, despues) {
		t.Error("retirar no reescribe la ficha")
	}
	if err := Retirar(root, saved, now, "otra vez"); err == nil || !strings.Contains(err.Error(), "ya está retirado") {
		t.Errorf("segunda retirada: %v", err)
	}
	for _, pruebas := range []bool{true, false} {
		if err := Enviar(root, saved, now, servicio(t, lroe.Modificacion, respuestaCorrecta(lroe.Modificacion)), pruebas); err == nil || !strings.Contains(err.Error(), "retirado") {
			t.Errorf("pruebas=%v: %v", pruebas, err)
		}
	}
	saved.Real = &Intento{Tipo: "Correcto"}
	if err := Retirar(root, saved, now, "otra"); err == nil {
		t.Error("un envío real no se retira")
	}
}
