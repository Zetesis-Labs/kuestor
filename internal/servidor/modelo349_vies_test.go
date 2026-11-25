package servidor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

func TestModelo349ConsultaVIESConservaEvidenciaYNoConfundeCaidaConBaja(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	opciones := Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"},
		ComprobarVIES: func(_ context.Context, pais, numero string) (vies.Resultado, error) {
			return vies.Resultado{Pais: pais, NIFIVA: pais + numero, Estado: vies.NoDisponible, ConsultadoEl: "2026-04-10T10:00:00Z", Motivo: "Servicio temporalmente no disponible"}, nil
		}}
	handler := Nuevo(opciones)
	inicial := obtener349(t, handler)
	peticion := map[string]any{"periodo": inicial.Borrador.Periodo, "destino": "operador", "pais": "FR", "nif_iva": "FR11123456782", "huella_libro": inicial.HuellaLibro, "huella_revision": inicial.HuellaRevision}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	respuesta := postPanelJSON(handler, "/archivo/modelos/349/vies", string(cuerpo))
	if respuesta.Code != http.StatusOK {
		t.Fatalf("VIES: %d %s", respuesta.Code, respuesta.Body)
	}
	if !strings.Contains(respuesta.Body.String(), `"no_disponible"`) || strings.Contains(respuesta.Body.String(), `"no_valido"`) {
		t.Fatalf("una caída no equivale a número no válido: %s", respuesta.Body)
	}
	recargado := httptest.NewRecorder()
	Nuevo(opciones).ServeHTTP(recargado, httptest.NewRequest(http.MethodGet, "/archivo/modelos/349?ejercicio=2026&periodo=1T", nil))
	if !strings.Contains(recargado.Body.String(), "2026-04-10T10:00:00Z") || !strings.Contains(recargado.Body.String(), "FR11123456782") {
		t.Fatalf("se perdió la evidencia: %s", recargado.Body)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349/vies", string(cuerpo)); respuesta.Code != http.StatusConflict {
		t.Fatalf("consulta con revisión desfasada: %d", respuesta.Code)
	}
}

func TestModelo349VIESUsaIdentidadActivaYRechazaConsultasAjenaOSinPanel(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	consultas := 0
	handler := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"},
		ComprobarVIES: func(_ context.Context, pais, numero string) (vies.Resultado, error) {
			consultas++
			if pais != "ES" || numero != "12345678Z" {
				t.Fatalf("identidad ajena enviada a VIES: %s %s", pais, numero)
			}
			return vies.Resultado{Pais: "ES", NIFIVA: "ES12345678Z", Estado: vies.NoValido, ConsultadoEl: "2026-04-10T10:00:00Z", FechaRespuesta: "2026-04-10"}, nil
		}})
	inicial := obtener349(t, handler)
	if consultas != 0 {
		t.Fatal("abrir el panel envió una consulta externa")
	}
	peticion := map[string]any{"periodo": inicial.Borrador.Periodo, "destino": "declarante", "huella_libro": inicial.HuellaLibro, "huella_revision": inicial.HuellaRevision}
	serializar := func() string {
		t.Helper()
		b, e := json.Marshal(peticion)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	sinPanel := httptest.NewRecorder()
	handler.ServeHTTP(sinPanel, httptest.NewRequest(http.MethodPost, "/archivo/modelos/349/vies", strings.NewReader(serializar())))
	if sinPanel.Code != http.StatusForbidden {
		t.Fatalf("consulta sin panel: %d", sinPanel.Code)
	}
	peticion["pais"], peticion["nif_iva"] = "FR", "FR11123456782"
	if r := postPanelJSON(handler, "/archivo/modelos/349/vies", serializar()); r.Code != http.StatusBadRequest {
		t.Fatalf("suplantar declarante: %d", r.Code)
	}
	peticion["destino"], peticion["nif_iva"] = "operador", "FR99999999999"
	if r := postPanelJSON(handler, "/archivo/modelos/349/vies", serializar()); r.Code != http.StatusBadRequest {
		t.Fatalf("consulta ajena al libro: %d", r.Code)
	}
	if consultas != 0 {
		t.Fatal("una petición rechazada llegó a VIES")
	}
	delete(peticion, "pais")
	delete(peticion, "nif_iva")
	peticion["destino"] = "declarante"
	if r := postPanelJSON(handler, "/archivo/modelos/349/vies", serializar()); r.Code != http.StatusOK {
		t.Fatalf("consultar identidad propia: %d %s", r.Code, r.Body)
	}
	recargado := obtener349(t, handler)
	if recargado.VerificacionesVIES["ES12345678Z"].Estado != vies.NoValido || recargado.RevisionROI.Estado != "desconocido" || len(recargado.Borrador.Candidatos) != 1 {
		t.Fatalf("VIES alteró el censo histórico o las operaciones: %+v", recargado)
	}
}

func TestModelo349VIESConservaNIFEspanolDeProveedorConPaisComunitario(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	ruta := filepath.Join(raiz, "datos", "ejercicios", "2026", "lroe.json")
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.ReplaceAll(string(contenido), "FR11123456782", "ESN1234567A")
	texto = strings.ReplaceAll(texto, "09 - Adquisiciones intracomunitarias", "01 - Régimen general")
	texto = strings.ReplaceAll(texto, `"Base imponible 1"`, `"Tipo factura":"F1","Base imponible 1"`)
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	handler := Nuevo(Opciones{Raiz: raiz, ComprobarVIES: func(_ context.Context, pais, numero string) (vies.Resultado, error) {
		if pais != "ES" || numero != "N1234567A" {
			t.Fatalf("se inventó un NIF: %s %s", pais, numero)
		}
		return vies.Resultado{Pais: pais, NIFIVA: pais + numero, Estado: vies.Valido, ConsultadoEl: "2026-04-10T10:00:00Z", FechaRespuesta: "2026-04-10"}, nil
	}})
	inicial := obtener349(t, handler)
	if len(inicial.Borrador.Posibles) != 1 {
		t.Fatalf("falta indicio: %+v", inicial.Borrador)
	}
	peticion := map[string]any{"periodo": inicial.Borrador.Periodo, "destino": "operador", "pais": "FR", "nif_iva": "ESN1234567A", "huella_libro": inicial.HuellaLibro, "huella_revision": inicial.HuellaRevision}
	b, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if r := postPanelJSON(handler, "/archivo/modelos/349/vies", string(b)); r.Code != http.StatusOK {
		t.Fatalf("consultar posible: %d %s", r.Code, r.Body)
	}
	recargado := obtener349(t, handler)
	if len(recargado.Borrador.Operaciones) != 0 || len(recargado.Borrador.Posibles) != 1 || recargado.VerificacionesVIES["ESN1234567A"].Estado != vies.Valido {
		t.Fatalf("VIES reclasificó la factura: %+v", recargado)
	}
	texto = strings.ReplaceAll(texto, "ESN1234567A", "DE123456789")
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	ambiguo := obtener349(t, handler)
	peticion["huella_libro"], peticion["huella_revision"], peticion["nif_iva"] = ambiguo.HuellaLibro, ambiguo.HuellaRevision, "DE123456789"
	b, err = json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if r := postPanelJSON(handler, "/archivo/modelos/349/vies", string(b)); r.Code != http.StatusBadRequest {
		t.Fatalf("no se debe adivinar si es un número francés sin prefijo o alemán completo: %d %s", r.Code, r.Body)
	}
}

func TestVIES349AdmiteSoloOperadoresAdicionalesGuardadosEnElPeriodo(t *testing.T) {
	llamadas := 0
	h := Nuevo(Opciones{Raiz: t.TempDir(), Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, ComprobarVIES: func(_ context.Context, pais, numero string) (vies.Resultado, error) {
		llamadas++
		return vies.Resultado{Pais: pais, NIFIVA: pais + numero, Estado: vies.Valido, ConsultadoEl: "2026-07-01T10:00:00Z"}, nil
	}})
	p := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	v, _ := vistaOficial349(t, h, "2T")
	datos := intracomunitarias.DatosModelo{Operaciones: []intracomunitarias.OperacionAdicional{{ID: "venta", Fuente: "Factura sintética", Datos: intracomunitarias.DatosOperacion{ClaveOperacion: "E", Operador: intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: nifProveedor349Sintetico, Nombre: "CLIENTE SINTETICO"}, BaseCentimos: 100000}}}}
	consultar := func(periodo intracomunitarias.Periodo, vista vista349) int {
		t.Helper()
		cuerpo, err := json.Marshal(map[string]any{"periodo": periodo, "destino": "operador", "pais": "FR", "nif_iva": nifProveedor349Sintetico, "huella_libro": vista.HuellaLibro, "huella_revision": vista.HuellaRevision})
		if err != nil {
			t.Fatal(err)
		}
		return postPanelJSON(h, "/archivo/modelos/349/vies", string(cuerpo)).Code
	}
	if consultar(p, v) != 400 || llamadas != 0 {
		t.Fatal("consultó operador adicional todavía sin guardar")
	}
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, p, v, nil, datos, "")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	v, _ = vistaOficial349(t, h, "2T")
	if consultar(p, v) != 200 || llamadas != 1 {
		t.Fatal("no pudo consultar el operador adicional guardado")
	}
	v, _ = vistaOficial349(t, h, "3T")
	p.Codigo = "3T"
	if consultar(p, v) != 400 || llamadas != 1 {
		t.Fatal("consultó operador adicional de otro período")
	}
}
