package servidor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

func servidorIVA303(t *testing.T) (http.Handler, string) {
	t.Helper()
	raiz := t.TempDir()
	directorio := filepath.Join(raiz, "datos", "ejercicios", "2026")
	if err := os.MkdirAll(directorio, 0700); err != nil {
		t.Fatal(err)
	}
	sim := modelos.Simulacion{Modelo: "303", Casillas: []modelos.Casilla{{Casilla: "03", Importe: "100.00"}, {Casilla: "04", Importe: "4.00"}, {Casilla: "36", Importe: "4.00"}}}
	year := declaraciones.Year{Ejercicio: 2026, Trimestres: []declaraciones.Quarter{{Trimestre: "1T", Simulacion303: &sim}}}
	b, err := json.Marshal(year)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directorio, "iva.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUESTOR_PLANTILLA_IVA_303", "../../modelos/internal/impresioniva/testdata/YBIVA25B.PDF")
	ahora := func() time.Time { return time.Date(2026, 4, 28, 10, 0, 0, 0, time.UTC) }
	return Nuevo(Opciones{Raiz: raiz, Ahora: ahora, Identidad349: Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}}), raiz
}

func servidorIVA390(t *testing.T) (http.Handler, string) {
	t.Helper()
	raiz := t.TempDir()
	directorio := filepath.Join(raiz, "datos", "ejercicios", "2025")
	if err := os.MkdirAll(directorio, 0700); err != nil {
		t.Fatal(err)
	}
	sim := modelos.Simulacion{Modelo: "390", Casillas: []modelos.Casilla{{Casilla: "110", Importe: "0.00"}}}
	year := declaraciones.Year{Ejercicio: 2025, Anual: declaraciones.Annual{Simulacion390: &sim}}
	b, err := json.Marshal(year)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directorio, "iva.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUESTOR_PLANTILLA_IVA_390", "../../modelos/internal/impresioniva/testdata/YBIVA25.PDF")
	ahora := func() time.Time { return time.Date(2026, 4, 28, 10, 0, 0, 0, time.UTC) }
	return Nuevo(Opciones{Raiz: raiz, Ahora: ahora, Identidad349: Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}}), raiz
}

func vistaIVA303(t *testing.T, h http.Handler) vistaPreparacionIVA {
	t.Helper()
	r := get(h, "/archivo/modelos/iva?modelo=303&ejercicio=2026&periodo=1T")
	if r.Code != http.StatusOK {
		t.Fatalf("vista IVA: %d %s", r.Code, r.Body)
	}
	var vista vistaPreparacionIVA
	if err := json.Unmarshal(r.Body.Bytes(), &vista); err != nil {
		t.Fatal(err)
	}
	return vista
}

func TestPreparacionIVAConservaSettingsYRechazaHuellaDesfasada(t *testing.T) {
	h, raiz := servidorIVA303(t)
	v := vistaIVA303(t, h)
	if v.Exportable || v.Huella == "" {
		t.Fatalf("preparación inicial inválida: %+v", v)
	}
	datos := datosPreparacionIVA{CodigoPostal: "48001", Telefono: "944000000", Correo: "prueba@example.invalid", ActividadTipo: "1", ActividadEpigrafe: "1", ActividadDescripcion: "ACTIVIDAD DE PRUEBA", FechaAlta: "2020-01-01", RegimenGeneralRevisado: true, Fuente: "documento sintético", Resultado: "compensar"}
	b, err := json.Marshal(peticionPreparacionIVA{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Huella: v.Huella, Datos: datos})
	if err != nil {
		t.Fatal(err)
	}
	r := postPanelJSON(h, "/archivo/modelos/iva", string(b))
	if r.Code != http.StatusOK {
		t.Fatalf("guardar preparación: %d %s", r.Code, r.Body)
	}
	v = vistaIVA303(t, h)
	if !v.Exportable || v.Datos.Fuente != datos.Fuente || v.Huella == "" {
		t.Fatalf("preparación no recuperada: %+v", v)
	}
	if r := postPanelJSON(h, "/archivo/modelos/iva", string(b)); r.Code != http.StatusConflict {
		t.Fatalf("huella desfasada aceptada: %d %s", r.Code, r.Body)
	}
	antes, err := os.ReadFile(filepath.Join(raiz, rutaPreparacionIVA))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Regenerar(raiz); err != nil {
		t.Fatal(err)
	}
	despues, err := os.ReadFile(filepath.Join(raiz, rutaPreparacionIVA))
	if err != nil || !bytes.Equal(antes, despues) {
		t.Fatalf("Regenerar alteró la preparación: %v", err)
	}
	if r := postPanelJSON(h, "/archivo/modelos/iva", `{"modelo":"303","ejercicio":2026,"periodo":"1T","huella":"x","datos":{},"inesperado":true}`); r.Code != http.StatusBadRequest {
		t.Fatalf("campo desconocido aceptado: %d", r.Code)
	}
}

func TestPreparacionIVAVersionYDocumentosInmutables(t *testing.T) {
	h, raiz := servidorIVA303(t)
	v := vistaIVA303(t, h)
	datos := datosPreparacionIVA{CodigoPostal: "48001", ActividadTipo: "1", ActividadEpigrafe: "1", ActividadDescripcion: "ACTIVIDAD DE PRUEBA", FechaAlta: "2020-01-01", RegimenGeneralRevisado: true, Fuente: "documento sintético", Resultado: "compensar"}
	b, _ := json.Marshal(peticionPreparacionIVA{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Huella: v.Huella, Datos: datos})
	if r := postPanelJSON(h, "/archivo/modelos/iva", string(b)); r.Code != http.StatusOK {
		t.Fatalf("guardar: %d %s", r.Code, r.Body)
	}
	detalle := get(h, "/archivo/expedientes/detalle?modelo=303&ejercicio=2026&periodo=1T")
	if detalle.Code != http.StatusOK {
		t.Fatalf("detalle: %d %s", detalle.Code, detalle.Body)
	}
	var d archivo.Detalle
	if err := json.Unmarshal(detalle.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Actual == nil || d.Actual.Incompleta {
		t.Fatalf("instantánea no exportable: %+v; problema=%s", d.Actual, d.ProblemaActual)
	}
	peticion, _ := json.Marshal(peticionDeclaracion{Modelo: "303", Ejercicio: 2026, Periodo: "1T", HuellaActual: d.HuellaActual})
	r := postPanelJSON(h, "/archivo/expedientes/preparar", string(peticion))
	if r.Code != http.StatusOK {
		t.Fatalf("versión: %d %s", r.Code, r.Body)
	}
	if err := json.Unmarshal(r.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Versiones) != 1 || len(d.Versiones[0].Documentos) != 3 || d.Versiones[0].Estado.Estado == "verificado" {
		t.Fatalf("documentos o estado incorrectos: %+v", d)
	}
	original := d.Versiones[0].Version.Instantanea.CalculoOriginal
	v = vistaIVA303(t, h)
	v.Datos.CodigoPostal = "48002"
	b, _ = json.Marshal(peticionPreparacionIVA{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Huella: v.Huella, Datos: v.Datos})
	if r := postPanelJSON(h, "/archivo/modelos/iva", string(b)); r.Code != http.StatusOK {
		t.Fatalf("cambiar código postal: %d %s", r.Code, r.Body)
	}
	r = get(h, "/archivo/expedientes/detalle?modelo=303&ejercicio=2026&periodo=1T")
	if err := json.Unmarshal(r.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if !d.Versiones[0].Estado.ActualDifiere || string(d.Versiones[0].Version.Instantanea.CalculoOriginal) != string(original) {
		t.Fatalf("código postal modificado no desfasó la versión: %+v", d.Versiones[0])
	}
	yearPath := filepath.Join(raiz, "datos", "ejercicios", "2026", "iva.json")
	contenido, err := os.ReadFile(yearPath)
	if err != nil {
		t.Fatal(err)
	}
	contenido = []byte(strings.ReplaceAll(string(contenido), "100.00", "200.00"))
	if err := os.WriteFile(yearPath, contenido, 0600); err != nil {
		t.Fatal(err)
	}
	d = archivo.Detalle{}
	r = get(h, "/archivo/expedientes/detalle?modelo=303&ejercicio=2026&periodo=1T")
	if err := json.Unmarshal(r.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Versiones) != 1 || string(d.Versiones[0].Version.Instantanea.CalculoOriginal) != string(original) || !d.Versiones[0].Estado.ActualDifiere {
		t.Fatalf("libro alteró versión conservada: %+v", d)
	}
}

func TestVersion303HistoricaConservaEjercicioSinExportacion(t *testing.T) {
	h, _ := flujoDeclaracion(t)
	detalle := detalleFlujo(t, h)
	if detalle.Actual == nil || detalle.Actual.Incompleta || detalle.Actual.Cifras["36"] != "100.00" {
		t.Fatalf("cálculo histórico completo alterado: %+v", detalle.Actual)
	}
	if !strings.Contains(strings.Join(detalle.Actual.Advertencias, " "), "no genera fichero para este ejercicio") {
		t.Fatalf("falta aviso del catálogo: %+v", detalle.Actual.Advertencias)
	}
	version := prepararFlujo(t, h)
	detalle = detalleFlujo(t, h)
	if len(detalle.Versiones) != 1 || detalle.Versiones[0].Version.ID != version ||
		detalle.Versiones[0].Version.Instantanea.Incompleta || len(detalle.Versiones[0].Documentos) != 0 ||
		detalle.Versiones[0].Version.Clave.Ejercicio != 2025 {
		t.Fatalf("versión histórica falseada o exportada: %+v", detalle.Versiones)
	}
}

func TestVersion390FueraDeCatalogoNoExigeAntecedentesNiGeneraDocumentos(t *testing.T) {
	raiz := t.TempDir()
	directorio := filepath.Join(raiz, "datos", "ejercicios", "2026")
	if err := os.MkdirAll(directorio, 0700); err != nil {
		t.Fatal(err)
	}
	sim := modelos.Simulacion{Modelo: "390", Casillas: []modelos.Casilla{{Casilla: "110", Importe: "0.00"}}}
	year := declaraciones.Year{Ejercicio: 2026, Anual: declaraciones.Annual{Simulacion390: &sim}}
	b, err := json.Marshal(year)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directorio, "iva.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}})
	ruta := "/archivo/expedientes/detalle?modelo=390&ejercicio=2026&periodo=ANUAL"
	r := get(h, ruta)
	if r.Code != http.StatusOK {
		t.Fatalf("detalle histórico: %d %s", r.Code, r.Body)
	}
	var detalle archivo.Detalle
	if err := json.Unmarshal(r.Body.Bytes(), &detalle); err != nil {
		t.Fatal(err)
	}
	if detalle.Actual == nil || detalle.Actual.Incompleta || detalle.Actual.Cifras["110"] != "0.00" ||
		!strings.Contains(strings.Join(detalle.Actual.Advertencias, " "), "no genera fichero para este ejercicio") {
		t.Fatalf("cálculo anual fuera de catálogo alterado: %+v", detalle.Actual)
	}
	peticion, err := json.Marshal(peticionDeclaracion{Modelo: "390", Ejercicio: 2026, Periodo: "ANUAL", HuellaActual: detalle.HuellaActual})
	if err != nil {
		t.Fatal(err)
	}
	r = postPanelJSON(h, "/archivo/expedientes/preparar", string(peticion))
	if r.Code != http.StatusOK {
		t.Fatalf("guardar versión histórica: %d %s", r.Code, r.Body)
	}
	if err := json.Unmarshal(r.Body.Bytes(), &detalle); err != nil || len(detalle.Versiones) != 1 ||
		detalle.Versiones[0].Version.Instantanea.Incompleta || len(detalle.Versiones[0].Documentos) != 0 ||
		detalle.Versiones[0].Version.Clave.Ejercicio != 2026 {
		t.Fatalf("anual histórico falseado o exportado: %v %s", err, r.Body)
	}
}

func TestPreparacionIVA390ExigeAntecedentesOPagosRevisados(t *testing.T) {
	h, _ := servidorIVA390(t)
	ruta := "/archivo/modelos/iva?modelo=390&ejercicio=2025&periodo=ANUAL"
	r := get(h, ruta)
	if r.Code != http.StatusOK {
		t.Fatalf("vista 390: %d %s", r.Code, r.Body)
	}
	var v vistaPreparacionIVA
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	datos := datosPreparacionIVA{CodigoPostal: "48001", ActividadTipo: "1", ActividadEpigrafe: "1", ActividadDescripcion: "ACTIVIDAD DE PRUEBA", FechaAlta: "2020-01-01", RegimenGeneralRevisado: true, Fuente: "documento sintético", Resultado: "compensar"}
	b, _ := json.Marshal(peticionPreparacionIVA{Modelo: "390", Ejercicio: 2025, Periodo: "ANUAL", Huella: v.Huella, Datos: datos})
	r = postPanelJSON(h, "/archivo/modelos/iva", string(b))
	if r.Code != http.StatusOK {
		t.Fatalf("guardar sin pagos: %d %s", r.Code, r.Body)
	}
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.Exportable || len(v.Errores) == 0 {
		t.Fatalf("se infirieron pagos de una cifra anual: %+v", v)
	}
	datos.Manuales = []manualIVA{{Casilla: "99", Importe: "0.00", Referencia: "certificado sintético", Motivo: "Sin ingresos 303"}, {Casilla: "100", Importe: "0.00", Referencia: "certificado sintético", Motivo: "Sin devoluciones 303"}}
	b, _ = json.Marshal(peticionPreparacionIVA{Modelo: "390", Ejercicio: 2025, Periodo: "ANUAL", Huella: v.Huella, Datos: datos})
	r = postPanelJSON(h, "/archivo/modelos/iva", string(b))
	if r.Code != http.StatusOK {
		t.Fatalf("guardar pagos revisados: %d %s", r.Code, r.Body)
	}
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if !v.Exportable {
		t.Fatalf("revisión de ceros no exportable: errores=%v", v.Errores)
	}
	r = get(h, "/archivo/expedientes/detalle?modelo=390&ejercicio=2025&periodo=ANUAL")
	if r.Code != http.StatusOK {
		t.Fatalf("detalle anual: %d %s", r.Code, r.Body)
	}
	var detalle archivo.Detalle
	if err := json.Unmarshal(r.Body.Bytes(), &detalle); err != nil {
		t.Fatal(err)
	}
	peticion, _ := json.Marshal(peticionDeclaracion{Modelo: "390", Ejercicio: 2025, Periodo: "ANUAL", HuellaActual: detalle.HuellaActual})
	r = postPanelJSON(h, "/archivo/expedientes/preparar", string(peticion))
	if r.Code != http.StatusOK {
		t.Fatalf("versión anual: %d %s", r.Code, r.Body)
	}
	if err := json.Unmarshal(r.Body.Bytes(), &detalle); err != nil {
		t.Fatal(err)
	}
	if len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) != 3 {
		t.Fatalf("faltan documentos anuales: %+v", detalle)
	}
}

func TestPreparacionIVAErrorDeCalculoNoGuardaSettings(t *testing.T) {
	raiz := t.TempDir()
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}})
	r := postPanelJSON(h, "/archivo/modelos/iva", `{"modelo":"303","ejercicio":2026,"periodo":"1T","huella":"obsoleta","datos":{"fuente":"prueba"}}`)
	if r.Code != http.StatusConflict {
		t.Fatalf("calculo ausente: %d %s", r.Code, r.Body)
	}
	if _, err := os.Stat(filepath.Join(raiz, rutaPreparacionIVA)); !os.IsNotExist(err) {
		t.Fatalf("settings persistidos tras error: %v", err)
	}
}

func TestPreparacionIVARechazaEscrituraSinPanelYSettingsCorruptos(t *testing.T) {
	h, raiz := servidorIVA303(t)
	v := vistaIVA303(t, h)
	b, _ := json.Marshal(peticionPreparacionIVA{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Huella: v.Huella})
	peticion := httptest.NewRequest(http.MethodPost, "/archivo/modelos/iva", bytes.NewReader(b))
	respuesta := httptest.NewRecorder()
	h.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusForbidden {
		t.Fatalf("escritura sin panel aceptada: %d", respuesta.Code)
	}
	ruta := filepath.Join(raiz, rutaPreparacionIVA)
	if _, err := os.Stat(ruta); !os.IsNotExist(err) {
		t.Fatalf("escritura no autorizada persistida: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(`{"version":1,"periodos":`), 0600); err != nil {
		t.Fatal(err)
	}
	if r := get(h, "/archivo/modelos/iva?modelo=303&ejercicio=2026&periodo=1T"); r.Code != http.StatusInternalServerError {
		t.Fatalf("settings corruptos aceptados en lectura: %d", r.Code)
	}
	if r := postPanelJSON(h, "/archivo/modelos/iva", string(b)); r.Code != http.StatusInternalServerError {
		t.Fatalf("settings corruptos sobrescritos: %d", r.Code)
	}
}

func TestPreparacionIVAExigeEjercicioFijadoYFechaISO(t *testing.T) {
	sim := modelos.Simulacion{Modelo: "303", Casillas: []modelos.Casilla{{Casilla: "36", Importe: "0.00"}}}
	datos := datosPreparacionIVA{CodigoPostal: "48001", ActividadTipo: "1", ActividadEpigrafe: "1", ActividadDescripcion: "ACTIVIDAD DE PRUEBA", FechaAlta: "01/01/2020", RegimenGeneralRevisado: true, Fuente: "documento sintético", Resultado: "compensar"}
	v := prepararIVA("303", 2026, "1T", Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}, sim, datos, "", nil)
	if v.Exportable || !strings.Contains(strings.Join(v.Errores, " "), "AAAA-MM-DD") {
		t.Fatalf("fecha no ISO admitida: %+v", v)
	}
	datos.FechaAlta = "2020-01-01"
	v = prepararIVA("303", 2025, "1T", Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}, sim, datos, "", nil)
	if v.Exportable || len(v.Declaracion) != 0 || !strings.Contains(strings.Join(v.Errores, " "), "ejercicio") {
		t.Fatalf("303 histórico presentado como 2026: %+v", v)
	}
}

func simulacion390ConDeducible(t *testing.T) modelos.Simulacion {
	t.Helper()
	estado := "Correcto"
	fila := func(id, tipo, fecha string, campos ...string) *registros.Lroe {
		origen := &jsonorden.Object{}
		for i := 0; i < len(campos); i += 2 {
			origen.Set(campos[i], campos[i+1])
		}
		return &registros.Lroe{ID: id, Tipo: tipo, EstadoLroe: &estado, Fecha: fecha, CamposOrigen: origen}
	}
	var trimestres []modelos.Simulacion
	for i, mes := range []string{"02", "05", "08", "11"} {
		venta := fila(fmt.Sprintf("v%d", i), "ingreso", "2025-"+mes+"-10", "Importe total", "1.210,00 €", "D.Prest.Servicios: Sujeta no exenta.Base imponible 1", "1.000,00 €", "D.Prest.Servicios: Sujeta no exenta.Tipo impositivo 1", "21,00 %", "D.Prest.Servicios: Sujeta no exenta.Cuota impuesto 1", "210,00 €")
		compra := fila(fmt.Sprintf("c%d", i), "gasto", "2025-"+mes+"-12", "Base imponible 1", "100,00 €", "Tipo impositivo 1", "21,00 %", "Cuota IVA soportada 1", "21,00 €", "Cuota IVA deducible 1", "21,00 €")
		trimestres = append(trimestres, modelos.Simular303([]*registros.Lroe{venta, compra}, 0, ""))
	}
	return modelos.Simular390(trimestres, []string{"189.00", "189.00", "189.00"})
}

func datos390Completos() datosPreparacionIVA {
	return datosPreparacionIVA{CodigoPostal: "48001", Telefono: "944000000", Correo: "prueba@example.invalid", ActividadTipo: "1", ActividadEpigrafe: "1", ActividadDescripcion: "ACTIVIDAD DE PRUEBA", FechaAlta: "2020-01-01", RegimenGeneralRevisado: true, Fuente: "documento sintético", Resultado: "compensar",
		Manuales: []manualIVA{{Casilla: "100", Importe: "0.00", Referencia: "certificado sintético", Motivo: "Sin devoluciones 303"}}}
}

func antecedentes390Pagados() []modelo390.Antecedente303 {
	var antecedentes []modelo390.Antecedente303
	for _, periodo := range []string{"1T", "2T", "3T"} {
		antecedentes = append(antecedentes, modelo390.Antecedente303{Ejercicio: 2025, Periodo: periodo, Resultado: modelo390.Importe{Centimos: 18900, Presente: true}, Ingresado: modelo390.Importe{Centimos: 18900, Presente: true}, Procedencia: modelo390.Procedencia{Referencia: "expediente 303", Motivo: "pago acreditado"}})
	}
	return antecedentes
}

func TestPreparacion390ConDeducibleExigeExistenciasYLaMarcaDeAusenciaLaResuelve(t *testing.T) {
	sim := simulacion390ConDeducible(t)
	identidad := Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}
	sinMarca := prepararIVA("390", 2025, "ANUAL", identidad, sim, datos390Completos(), "h", antecedentes390Pagados())
	if sinMarca.Exportable || !strings.Contains(strings.Join(sinMarca.Errores, " | "), "existencias") {
		t.Fatalf("un 390 con deducible debe pedir existencias: exportable=%v errores=%v", sinMarca.Exportable, sinMarca.Errores)
	}
	datos := datos390Completos()
	datos.SinExistencias = true
	conMarca := prepararIVA("390", 2025, "ANUAL", identidad, sim, datos, "h", antecedentes390Pagados())
	if !conMarca.Exportable {
		t.Fatalf("la marca de ausencia de existencias no basta: errores=%v", conMarca.Errores)
	}
	cifras := cifrasPreparacionIVA(conMarca)
	if cifras["140"] != "0.00" || cifras["141"] != "0.00" || cifras["66"] == "0.00" {
		t.Fatalf("existencias o deducible inesperados: %v", cifras)
	}
}

func TestPreparacion390ADevolverExportaSoloConIBAN(t *testing.T) {
	sim := simulacion390ConDeducible(t)
	identidad := Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}
	datos := datos390Completos()
	datos.SinExistencias = true
	datos.Resultado = "devolver"
	datos.Manuales = append(datos.Manuales, manualIVA{Casilla: "97", Importe: "5000.00", Referencia: "390 anterior", Motivo: "saldo a compensar del ejercicio anterior"})
	sinIBAN := prepararIVA("390", 2025, "ANUAL", identidad, sim, datos, "h", antecedentes390Pagados())
	if sinIBAN.Exportable || !strings.Contains(strings.Join(sinIBAN.Errores, " | "), "cuenta para la devolución") {
		t.Fatalf("sin IBAN debe faltar la cuenta: exportable=%v errores=%v", sinIBAN.Exportable, sinIBAN.Errores)
	}
	datos.IBAN = "ES9121000418450200051332"
	conIBAN := prepararIVA("390", 2025, "ANUAL", identidad, sim, datos, "h", antecedentes390Pagados())
	if !conIBAN.Exportable {
		t.Fatalf("con IBAN la devolución debe exportar: errores=%v", conIBAN.Errores)
	}
	cifras := cifrasPreparacionIVA(conIBAN)
	if cifras["113"] == "0.00" || cifras["112"] != "0.00" {
		t.Fatalf("la devolución no llegó a la casilla 113: %v", cifras)
	}
}

func TestPreparacion303ADevolverNoAcreditaCuentaSinIBAN(t *testing.T) {
	sim := modelos.Simulacion{Modelo: "303", Casillas: []modelos.Casilla{{Casilla: "03", Importe: "100.00"}, {Casilla: "04", Importe: "4.00"}, {Casilla: "24", Importe: "50.00"}}}
	datos := datosPreparacionIVA{CodigoPostal: "48001", ActividadTipo: "1", ActividadEpigrafe: "1", ActividadDescripcion: "ACTIVIDAD DE PRUEBA", FechaAlta: "2020-01-01", RegimenGeneralRevisado: true, Fuente: "documento sintético", Resultado: "devolver"}
	sinIBAN := prepararIVA("303", 2026, "1T", Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}, sim, datos, "h", nil)
	if !strings.Contains(strings.Join(sinIBAN.Errores, " | "), "error.adev.domiciliacion") {
		t.Fatalf("sin IBAN debe faltar la cuenta: %v", sinIBAN.Errores)
	}
	datos.IBAN = "ES9121000418450200051332"
	conIBAN := prepararIVA("303", 2026, "1T", Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}, sim, datos, "h", nil)
	if strings.Contains(strings.Join(conIBAN.Errores, " | "), "error.adev.domiciliacion") {
		t.Fatalf("con IBAN no debe faltar la cuenta: %v", conIBAN.Errores)
	}
}

func TestPreparacion390RechazaIBANInvalidoYNormalizaEspacios(t *testing.T) {
	sim := simulacion390ConDeducible(t)
	identidad := Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}
	datos := datos390Completos()
	datos.SinExistencias = true
	datos.IBAN = "ES9121000418450200051333"
	invalido := prepararIVA("390", 2025, "ANUAL", identidad, sim, datos, "h", antecedentes390Pagados())
	if invalido.Exportable || !strings.Contains(strings.Join(invalido.Errores, " | "), "IBAN") {
		t.Fatalf("un IBAN con control erróneo no puede quedar preparado: exportable=%v errores=%v", invalido.Exportable, invalido.Errores)
	}
	datos.IBAN = " es91 2100 0418 4502 0005 1332 "
	conEspacios := prepararIVA("390", 2025, "ANUAL", identidad, sim, datos, "h", antecedentes390Pagados())
	if !conEspacios.Exportable {
		t.Fatalf("el IBAN con espacios debe normalizarse: %v", conEspacios.Errores)
	}
	var d modelo390.Declaracion
	if err := json.Unmarshal(conEspacios.Declaracion, &d); err != nil || d.Pago.IBAN != "ES9121000418450200051332" {
		t.Fatalf("IBAN conservado %q (%v)", d.Pago.IBAN, err)
	}
}

func TestPreparacion390NoAdmiteAusenciaDeExistenciasConAjusteDeExistencias(t *testing.T) {
	sim := simulacion390ConDeducible(t)
	datos := datos390Completos()
	datos.SinExistencias = true
	datos.Manuales = append(datos.Manuales, manualIVA{Casilla: "140", Importe: "100.00", Referencia: "inventario", Motivo: "existencias iniciales"})
	v := prepararIVA("390", 2025, "ANUAL", Identidad349{NIF: "00000000T", Nombre: "ANA GOMEZ PEREZ"}, sim, datos, "h", antecedentes390Pagados())
	if v.Exportable || !strings.Contains(strings.Join(v.Errores, " | "), "casilla 140") {
		t.Fatalf("la marca y el ajuste de existencias se contradicen: exportable=%v errores=%v", v.Exportable, v.Errores)
	}
	cifras := cifrasPreparacionIVA(v)
	if cifras["140"] != "" && cifras["140"] != "0.00" {
		t.Fatalf("no deben publicarse existencias con la marca de ausencia: %v", cifras)
	}
}
