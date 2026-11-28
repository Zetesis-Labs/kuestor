package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/perfilfiscal"
)

func guardarLibro349Prueba(t *testing.T, raiz, ejercicio, id, base string) {
	t.Helper()
	ruta := filepath.Join(raiz, "datos", "ejercicios", ejercicio, "lroe.json")
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	contenido := `{"registros":[{"id":"` + id + `","tipo":"gasto","fecha":"` + ejercicio + `-02-10",` +
		`"numero":"F-1","estado_lroe":"Correcto","campos_origen":{` +
		`"Tipo ID Emisor":"02-NIF-IVA","ID Emisor":"FR11123456782","Cod. país Emisor":"FR",` +
		`"Apellidos y Nombre o Razón Social Emisor":"LE BONVIN",` +
		`"Clave régimen de IVA 1":"09 - Adquisiciones intracomunitarias",` +
		`"Base imponible 1":"` + base + ` €"}}]}`
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
}

func obtener349(t *testing.T, handler http.Handler) vista349 {
	t.Helper()
	respuesta := httptest.NewRecorder()
	handler.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/archivo/modelos/349?ejercicio=2026&periodo=1T", nil))
	if respuesta.Code != http.StatusOK {
		t.Fatalf("GET 349: %d %s", respuesta.Code, respuesta.Body)
	}
	var vista vista349
	if err := json.Unmarshal(respuesta.Body.Bytes(), &vista); err != nil {
		t.Fatal(err)
	}
	return vista
}

func TestModelo349ConservaRevisionROISinExcluirOperaciones(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	handler := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	inicial := obtener349(t, handler)
	peticion := map[string]any{
		"periodo":      intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true},
		"huella_libro": inicial.HuellaLibro, "huella_revision": inicial.HuellaRevision,
		"revision_roi": map[string]string{"estado": "no_inscrito", "comprobado_el": "2026-04-10", "fuente": "Consulta censal revisada para el primer trimestre"},
		"clasificaciones": map[string]intracomunitarias.Clasificacion{
			"ue-2026": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"}, FuenteDevengo: "Factura y transporte"}},
	}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	guardado := postPanelJSON(handler, "/archivo/modelos/349", string(cuerpo))
	if guardado.Code != http.StatusOK {
		t.Fatalf("guardar ROI: %d %s", guardado.Code, guardado.Body)
	}
	recargado := obtener349(t, Nuevo(Opciones{Raiz: raiz}))
	if recargado.RevisionROI.Estado != "no_inscrito" || recargado.RevisionROI.Fuente != "Consulta censal revisada para el primer trimestre" {
		t.Fatalf("se perdió la revisión censal: %+v", recargado.RevisionROI)
	}
	if recargado.Borrador.Total != 100000 || len(recargado.Borrador.Operaciones) != 1 {
		t.Fatalf("la falta de ROI ocultó una operación: %+v", recargado.Borrador)
	}
	if !slices.ContainsFunc(recargado.Borrador.Avisos, func(a intracomunitarias.Aviso) bool { return a.Codigo == "roi_no_inscrito" && !a.Bloquea }) {
		t.Fatalf("falta aviso censal: %+v", recargado.Borrador.Avisos)
	}
	respuesta := httptest.NewRecorder()
	handler.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/archivo/modelos/349?ejercicio=2026&periodo=2T", nil))
	if strings.Contains(respuesta.Body.String(), "Consulta censal revisada para el primer trimestre") {
		t.Fatal("la comprobación de un trimestre se aplicó a otro")
	}
}

func TestModelo349PerfilROIConservaProcedenciaSinAcreditarPeriodo(t *testing.T) {
	raiz := t.TempDir()
	if err := os.MkdirAll(filepath.Join(raiz, "asistencia"), 0o700); err != nil {
		t.Fatal(err)
	}
	perfil := `{"roi":{"valor":{"inscrito":true},"estado":"documentado","verificado_el":"2026-04-10","fuentes":["resolucion-alta-2026","consulta-censal-2026"]}}`
	if err := os.WriteFile(filepath.Join(raiz, "asistencia", "perfil-fiscal.json"), []byte(perfil), 0o600); err != nil {
		t.Fatal(err)
	}
	vista := obtener349(t, Nuevo(Opciones{Raiz: raiz}))
	if vista.PerfilROI == nil || !strings.Contains(vista.PerfilROI.Fuente, "resolucion-alta-2026") || vista.PerfilROI.Estado != "inscrito" {
		t.Fatalf("se perdió la procedencia del perfil: %+v", vista.PerfilROI)
	}
	if vista.RevisionROI.Estado != "desconocido" {
		t.Fatalf("el perfil actual se usó como alta histórica: %+v", vista.RevisionROI)
	}
}

func TestModelo349LeeROIVigenteDeConfiguracionGuardada(t *testing.T) {
	raiz := t.TempDir()
	if err := os.MkdirAll(filepath.Join(raiz, "asistencia"), 0o700); err != nil {
		t.Fatal(err)
	}
	legado := `{"roi":{"valor":{"inscrito":false,"alta_solicitada":null},"estado":"confirmado_por_titular","verificado_el":"2026-04-10","fuentes":["titular"]}}`
	if err := os.WriteFile(filepath.Join(raiz, "asistencia/perfil-fiscal.json"), []byte(legado), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, estado := range []string{"solicitado", "baja", "inscrito"} {
		actual, err := configuracionfiscal.Leer(raiz)
		if err != nil {
			t.Fatal(err)
		}
		secciones, err := perfilfiscal.Leer(actual.Datos.Perfil)
		if err != nil {
			t.Fatal(err)
		}
		secciones[3].Valores["estado_roi"] = estado
		secciones[3].Desde = "2026-04-01"
		secciones[3].Hasta = "2026-12-31"
		secciones[3].Fuente = "censo_" + estado
		secciones[3].ComprobadoEl = "2026-04-11"
		datos := actual.Datos
		datos.Perfil, err = perfilfiscal.Aplicar(actual.Datos.Perfil, secciones, "2026-04-11")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := configuracionfiscal.Guardar(raiz, actual.Huella, datos, "2026-04-11T10:00:00Z", "titular", "Cambio censal ROI"); err != nil {
			t.Fatal(err)
		}
		vista := obtener349(t, Nuevo(Opciones{Raiz: raiz}))
		if vista.PerfilROI == nil || vista.PerfilROI.Estado != estado || vista.PerfilROI.Desde != "2026-04-01" || vista.PerfilROI.Hasta != "2026-12-31" || !strings.Contains(vista.PerfilROI.Fuente, "censo_"+estado) {
			t.Fatalf("estado ROI %s no reflejado: %+v", estado, vista.PerfilROI)
		}
		if vista.RevisionROI.Estado != "desconocido" {
			t.Fatalf("perfil tratado como revisión del período: %+v", vista.RevisionROI)
		}
	}
}

func TestModelo349GuardaDecisionesYExportaDesdeLibroActual(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2025", "ue-2025", "50,00")
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	handler := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	inicial := obtener349(t, handler)
	if len(inicial.Borrador.Candidatos) != 2 || !inicial.Borrador.Bloqueado || inicial.Declarante.NIF != "12345678Z" ||
		inicial.Declarante.Nombre != "PRUEBA GOMEZ ANA" || inicial.HuellaLibro == "" {
		t.Fatalf("GET inicial: %+v", inicial)
	}
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	peticion := map[string]any{"periodo": periodo, "huella_libro": inicial.HuellaLibro, "huella_revision": inicial.HuellaRevision,
		"declarante": map[string]string{"telefono": "944123456", "contacto": "ANA PRUEBA"},
		"clasificaciones": map[string]intracomunitarias.Clasificacion{
			"ue-2025": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
				PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2025, Codigo: "02"}, FuenteDevengo: "documento-transporte-2025"},
			"ue-2026": {ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782",
				PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"}, FuenteDevengo: "documento-transporte-2026"}}}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	guardado := postPanelJSON(handler, "/archivo/modelos/349?ejercicio=2026&periodo=1T", string(cuerpo))
	if guardado.Code != http.StatusOK {
		t.Fatalf("guardar: %d %s", guardado.Code, guardado.Body)
	}
	recargado := obtener349(t, handler)
	peticion["huella_revision"] = recargado.HuellaRevision
	cuerpo, err = json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if recargado.Borrador.Bloqueado || recargado.Borrador.Total != 100000 || len(recargado.Clasificaciones) != 2 ||
		!recargado.Borrador.Periodo.TrimestralAcreditado || recargado.Declarante.Telefono != "944123456" {
		t.Fatalf("decisiones recargadas: %+v", recargado)
	}
	fichero, err := os.Stat(filepath.Join(raiz, rutaModelo349))
	if err != nil || fichero.Mode().Perm() != 0o600 {
		t.Fatalf("decisiones 349 no guardadas con modo 0600: %v, %v", fichero, err)
	}
	exportacion := postPanelJSON(handler, "/archivo/modelos/349/exportar", string(cuerpo))
	if exportacion.Code != http.StatusOK || !strings.HasPrefix(exportacion.Header().Get("Content-Disposition"), "attachment;") ||
		len(exportacion.Body.Bytes()) == 0 {
		t.Fatalf("exportar: %d %s", exportacion.Code, exportacion.Body)
	}
	if !strings.Contains(exportacion.Body.String(), "349") || !strings.Contains(exportacion.Body.String(), "FR11123456782") {
		t.Fatalf("TXT 349 sin cabecera u operador: %q", exportacion.Body.String())
	}
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "2.000,00")
	desfasado := obtener349(t, handler)
	if !desfasado.Borrador.Bloqueado || len(desfasado.Clasificaciones) != 1 ||
		!slices.Equal(desfasado.ClasificacionesDesfasadas, []string{"ue-2026"}) {
		t.Fatalf("la anotación cambiada conservó su clasificación: %+v", desfasado)
	}
	peticion["huella_libro"] = desfasado.HuellaLibro
	peticion["huella_revision"] = desfasado.HuellaRevision
	peticion["clasificaciones"] = map[string]intracomunitarias.Clasificacion{}
	pendiente, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349/exportar", string(pendiente)); respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("exportación con clasificación desfasada: %d %s", respuesta.Code, respuesta.Body)
	}
	ruta := filepath.Join(raiz, "datos", "ejercicios", "2026", "lroe.json")
	if err := os.WriteFile(ruta, []byte(`{"registros":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	sinFila := obtener349(t, handler)
	peticion["huella_libro"] = sinFila.HuellaLibro
	peticion["huella_revision"] = sinFila.HuellaRevision
	peticion["descartar_clasificaciones"] = map[string]string{"ue-2026": "La anotación dejó de figurar en la consulta LROE revisada"}
	descarte, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", string(descarte)); respuesta.Code != http.StatusOK {
		t.Fatalf("descarte justificado: %d %s", respuesta.Code, respuesta.Body)
	}
	if vista := obtener349(t, handler); len(vista.ClasificacionesDesfasadas) != 0 {
		t.Fatalf("descarte no aplicado: %+v", vista)
	}
	estado, err := leerArchivo349(raiz)
	if err != nil || len(estado.Descartes) != 1 || estado.Descartes[0].Nota != "La anotación dejó de figurar en la consulta LROE revisada" {
		t.Fatalf("descarte sin historial: %+v, %v", estado.Descartes, err)
	}
}

func TestModelo349RechazaIdentidadClienteYLibroDesfasado(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	handler := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	huella := obtener349(t, handler).HuellaLibro
	manipulado := `{"periodo":{"ejercicio":2026,"codigo":"1T","trimestral_acreditado":true},` +
		`"clasificaciones":{},"declarante":{"nif":"99999999R","telefono":"944123456","contacto":"ANA"},"huella_libro":"` + huella + `","huella_revision":"` + obtener349(t, handler).HuellaRevision + `"}`
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", manipulado); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("NIF del cliente admitido: %d %s", respuesta.Code, respuesta.Body)
	}
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "2.000,00")
	obsoleto := `{"periodo":{"ejercicio":2026,"codigo":"1T","trimestral_acreditado":true},` +
		`"clasificaciones":{},"declarante":{"telefono":"944123456","contacto":"ANA"},"huella_libro":"` + huella + `","huella_revision":"` + obtener349(t, handler).HuellaRevision + `"}`
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", obsoleto); respuesta.Code != http.StatusConflict {
		t.Fatalf("libro desfasado admitido: %d %s", respuesta.Code, respuesta.Body)
	}
	if _, err := os.Stat(filepath.Join(raiz, rutaModelo349)); !os.IsNotExist(err) {
		t.Fatalf("una petición rechazada escribió decisiones: %v", err)
	}
	actual := obtener349(t, handler)
	peticion := map[string]any{
		"periodo": intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true},
		"clasificaciones": map[string]intracomunitarias.Clasificacion{"ue-2026": {ClaveOperacion: "A", Pais: "FR",
			NIFIVA: "FR11123456782", PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"},
			FuenteDevengo: "documento-transporte"}},
		"declarante": map[string]string{"telefono": "944123456", "contacto": "ANA PRUEBA"}, "huella_libro": actual.HuellaLibro,
		"huella_revision": actual.HuellaRevision,
	}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", string(cuerpo)); respuesta.Code != http.StatusOK {
		t.Fatalf("preparar exportación: %d %s", respuesta.Code, respuesta.Body)
	}
	peticion["huella_revision"] = obtener349(t, handler).HuellaRevision
	cuerpo, err = json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	documentos := filepath.Join(raiz, "datos", "ejercicios", "2026", "documentos.json")
	if err := os.WriteFile(documentos, []byte(`{"registros":[{"id":"presentado-349","modelo_catalogado":"349",`+
		`"ejercicio_catalogado":2026,"periodo_catalogado":"1T","clase_documental":"justificante",`+
		`"registro_justificante":"REG-349"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if vista := obtener349(t, handler); !vista.Borrador.Bloqueado || len(vista.Borrador.Avisos) == 0 ||
		vista.Borrador.Avisos[len(vista.Borrador.Avisos)-1].Codigo != "declaracion_ya_presentada" {
		t.Fatalf("349 presentado no bloquea el borrador: %+v", vista.Borrador)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349/exportar", string(cuerpo)); respuesta.Code != http.StatusConflict {
		t.Fatalf("exportación pese al 349 presentado: %d %s", respuesta.Code, respuesta.Body)
	}
	sinIdentidad := Nuevo(Opciones{Raiz: raiz})
	if respuesta := postPanelJSON(sinIdentidad, "/archivo/modelos/349/exportar", string(cuerpo)); respuesta.Code != http.StatusForbidden {
		t.Fatalf("exportación autónoma sin identidad activa: %d %s", respuesta.Code, respuesta.Body)
	}
}

func TestModelo349NoBorraClasificacionDesfasadaSinNota(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	handler := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	inicial := obtener349(t, handler)
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	peticion := map[string]any{"periodo": periodo, "huella_libro": inicial.HuellaLibro,
		"huella_revision": inicial.HuellaRevision,
		"clasificaciones": map[string]any{"ue-2026": intracomunitarias.Clasificacion{ClaveOperacion: "A", Pais: "FR",
			NIFIVA: "FR11123456782", PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "02"},
			FuenteDevengo: "documento transporte"}}}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", string(cuerpo)); respuesta.Code != http.StatusOK {
		t.Fatalf("guardar clasificación: %d %s", respuesta.Code, respuesta.Body)
	}
	ruta := filepath.Join(raiz, "datos", "ejercicios", "2026", "lroe.json")
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	interior := strings.Replace(string(contenido), "09 - Adquisiciones intracomunitarias", "01 - Régimen general", 1)
	if err := os.WriteFile(ruta, []byte(interior), 0o600); err != nil {
		t.Fatal(err)
	}
	desfasado := obtener349(t, handler)
	peticion["huella_libro"] = desfasado.HuellaLibro
	peticion["huella_revision"] = desfasado.HuellaRevision
	peticion["clasificaciones"] = map[string]any{"ue-2026": nil}
	cuerpo, err = json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", string(cuerpo)); respuesta.Code != http.StatusConflict {
		t.Fatalf("borrado desfasado sin nota: %d %s", respuesta.Code, respuesta.Body)
	}
	if vista := obtener349(t, handler); !slices.Equal(vista.ClasificacionesDesfasadas, []string{"ue-2026"}) {
		t.Fatalf("se perdió decisión desfasada: %+v", vista)
	}
}

func TestModelo349RechazaSegundaPestanaConRevisionAnterior(t *testing.T) {
	raiz := t.TempDir()
	guardarLibro349Prueba(t, raiz, "2026", "ue-2026", "1.000,00")
	handler := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "12345678Z", Nombre: "PRUEBA GOMEZ ANA"}})
	inicial := obtener349(t, handler)
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	peticion := map[string]any{"periodo": periodo, "huella_libro": inicial.HuellaLibro,
		"huella_revision": inicial.HuellaRevision,
		"declarante":      map[string]string{"telefono": "944123456", "contacto": "ANA PRUEBA"}}
	cuerpo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", string(cuerpo)); respuesta.Code != http.StatusOK {
		t.Fatalf("primer guardado: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349", string(cuerpo)); respuesta.Code != http.StatusConflict {
		t.Fatalf("segunda pestaña sobrescribió decisiones: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := postPanelJSON(handler, "/archivo/modelos/349/exportar", string(cuerpo)); respuesta.Code != http.StatusConflict {
		t.Fatalf("segunda pestaña exportó revisión antigua: %d %s", respuesta.Code, respuesta.Body)
	}
	actual := obtener349(t, handler)
	if actual.HuellaRevision == inicial.HuellaRevision || actual.Declarante.Contacto != "ANA PRUEBA" {
		t.Fatalf("revisión no avanzó tras guardar: %+v", actual)
	}
}
