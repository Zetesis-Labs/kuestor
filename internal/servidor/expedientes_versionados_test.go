package servidor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
)

func TestListadoIncluye349SinInventarVencimiento(t *testing.T) {
	raiz := t.TempDir()
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "349", Ejercicio: 2026, Periodo: "1T"}
	v, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"total": "10.00", "operadores": "1"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := expedientedeclaracion.GuardarVersion(raiz, v); err != nil {
		t.Fatal(err)
	}
	h := handler(raiz, func() time.Time { return time.Date(2026, 4, 2, 12, 0, 0, 0, time.UTC) }, defaultImport)
	respuesta := get(h, "/archivo/expedientes")
	if respuesta.Code != http.StatusOK {
		t.Fatal(respuesta.Body.String())
	}
	var datos expedientesData
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatal(err)
	}
	if len(datos.Expedientes) != 1 || datos.Expedientes[0].Modelo != "349" || datos.Expedientes[0].PlazoFin != "" {
		t.Fatalf("expediente ausente o plazo inventado: %+v", datos)
	}
	observado := &expedientes.DatosDeclaracion{NIF: clave.NIF, Modelo: clave.Modelo, Ejercicio: clave.Ejercicio, Periodo: clave.Periodo, Registro: "R1", FechaPresentacion: "2026-04-02", Cifras: v.Instantanea.Cifras}
	doc, err := expedientedeclaracion.GuardarDocumento(raiz, clave, v.ID, "declaracion", "declaracion.pdf", []byte("%PDF-1.4 prueba"), observado)
	if err != nil {
		t.Fatal(err)
	}
	_, err = expedientedeclaracion.Registrar(raiz, clave, v.ID, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &doc.Documento, Justificante: &doc.Documento})
	if err != nil {
		t.Fatal(err)
	}
	respuesta = get(h, "/archivo/expedientes")
	if respuesta.Code != http.StatusOK {
		t.Fatal(respuesta.Body.String())
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatal(err)
	}
	if datos.Expedientes[0].Estado != "verificado" || datos.Expedientes[0].Registro != "R1" {
		t.Fatalf("presentación no reflejada: %+v", datos)
	}
	presentado, err := modelo349Presentado(raiz, intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T"})
	if err != nil || !presentado {
		t.Fatalf("expediente verificado no protege clasificación: %v %v", presentado, err)
	}
	correccion, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"total": "20.00", "operadores": "1"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-03T12:00:00Z", "titular", v.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := expedientedeclaracion.GuardarVersion(raiz, correccion); err != nil {
		t.Fatal(err)
	}
	_, err = expedientedeclaracion.Registrar(raiz, clave, v.ID, expedientes.HechoDeclaracion{Tipo: "pago", VersionID: v.ID, Momento: "2026-04-03T12:00:00Z", Actor: "titular", Pago: &expedientes.PagoDeclaracion{Estado: "no_procede"}})
	if err != nil {
		t.Fatal(err)
	}
	respuesta = get(h, "/archivo/expedientes")
	if respuesta.Code != http.StatusOK {
		t.Fatal(respuesta.Body.String())
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatal(err)
	}
	e := datos.Expedientes[0]
	if e.VersionID != v.ID || e.VersionVigenteID != v.ID || !e.CorreccionPendiente || e.Estado != "verificado" || e.Pago == nil || e.Pago.Estado != "no_procede" {
		t.Fatalf("corrección pendiente sustituyó efectiva o perdió pago: %+v", e)
	}

}

func TestCalendarioUsaPresentacionEfectivaYListadoMuestraImporteObservado(t *testing.T) {
	raiz := t.TempDir()
	if err := os.MkdirAll(filepath.Join(raiz, "asistencia"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "asistencia", "obligaciones.json"), []byte(`{"territorio":"bizkaia","obligaciones":[{"modelo":"303","nombre":"IVA","periodicidad":"trimestral","primer_periodo":"2026-1T"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}
	v, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"36": "100.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := expedientedeclaracion.GuardarVersion(raiz, v); err != nil {
		t.Fatal(err)
	}
	observado := &expedientes.DatosDeclaracion{NIF: clave.NIF, Modelo: clave.Modelo, Ejercicio: clave.Ejercicio, Periodo: clave.Periodo, Registro: "R1", FechaPresentacion: "2026-04-02", Cifras: map[string]string{"36": "999.00"}}
	doc, err := expedientedeclaracion.GuardarDocumento(raiz, clave, v.ID, "declaracion", "declaracion.pdf", []byte("%PDF-1.4 declaracion diferente"), observado)
	if err != nil {
		t.Fatal(err)
	}
	_, err = expedientedeclaracion.Registrar(raiz, clave, v.ID, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-02T12:00:00Z", Actor: "titular", Declaracion: &doc.Documento, Justificante: &doc.Documento})
	if err != nil {
		t.Fatal(err)
	}
	h := handler(raiz, func() time.Time { return time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC) }, defaultImport)
	leerCalendario := func() calendarData {
		t.Helper()
		r := get(h, "/archivo/calendario")
		if r.Code != 200 {
			t.Fatal(r.Body.String())
		}
		var d calendarData
		if err := json.Unmarshal(r.Body.Bytes(), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, e := range leerCalendario().Vencimientos {
		if e.Modelo == "303" && e.Periodo == "1T" && e.Estado == "presentada" {
			t.Fatal("PDF discrepante cerró calendario")
		}
	}
	respuesta := get(h, "/archivo/expedientes")
	if respuesta.Code != 200 {
		t.Fatal(respuesta.Body.String())
	}
	var datos expedientesData
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatal(err)
	}
	for _, e := range datos.Expedientes {
		if e.Modelo == "303" && e.Periodo == "1T" {
			if e.ResultadoDeclarado == nil || *e.ResultadoDeclarado != "999.00" {
				t.Fatalf("confunde aceptado con declarado: %+v", e)
			}
		}
	}
	observado.Cifras = map[string]string{"36": "100.00"}
	observado.Registro = "R2"
	doc, err = expedientedeclaracion.GuardarDocumento(raiz, clave, v.ID, "declaracion", "correcta.pdf", []byte("%PDF-1.4 declaracion concordante"), observado)
	if err != nil {
		t.Fatal(err)
	}
	_, err = expedientedeclaracion.Registrar(raiz, clave, v.ID, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: v.ID, Momento: "2026-04-03T12:00:00Z", Actor: "titular", Declaracion: &doc.Documento, Justificante: &doc.Documento})
	if err != nil {
		t.Fatal(err)
	}
	encontrado := false
	for _, e := range leerCalendario().Vencimientos {
		if e.Modelo == "303" && e.Periodo == "1T" {
			encontrado = true
			if e.Estado != "presentada" || e.Registro != "R2" || e.Justificante == "" {
				t.Fatalf("calendario desconoce presentación verificada: %+v", e)
			}
		}
	}
	if !encontrado {
		t.Fatal("no existe vencimiento")
	}
}
