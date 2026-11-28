package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

const nifProveedor349Sintetico = "FR11123456782"

func guardarCompras349Oficial(t *testing.T, raiz string, bases ...string) {
	t.Helper()
	registros := make([]map[string]any, 0, len(bases))
	for i, base := range bases {
		registros = append(registros, map[string]any{
			"id": "compra-" + string(rune('a'+i)), "tipo": "gasto", "fecha": "2026-05-12",
			"numero": "F-" + string(rune('1'+i)), "estado_lroe": "Correcto",
			"campos_origen": map[string]string{
				"Tipo ID Emisor": "02-NIF-IVA", "ID Emisor": nifProveedor349Sintetico,
				"Cod. país Emisor": "FR", "Apellidos y Nombre o Razón Social Emisor": "PROVEEDOR FRANCES",
				"Clave régimen de IVA 1": "09 - Adquisiciones intracomunitarias", "Base imponible 1": base + " €",
			},
		})
	}
	ruta := filepath.Join(raiz, "datos/ejercicios/2026/lroe.json")
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	contenido, err := json.Marshal(map[string]any{"registros": registros})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, contenido, 0o600); err != nil {
		t.Fatal(err)
	}
}

func vistaOficial349(t *testing.T, h http.Handler, periodo string) (vista349, modelo349.Declaracion) {
	t.Helper()
	r := get(h, "/archivo/modelos/349?ejercicio=2026&periodo="+periodo)
	if r.Code != http.StatusOK {
		t.Fatalf("abrir 349: %d %s", r.Code, r.Body)
	}
	var vista vista349
	if err := json.Unmarshal(r.Body.Bytes(), &vista); err != nil {
		t.Fatal(err)
	}
	var cuerpo struct {
		Declaracion modelo349.Declaracion `json:"declaracion"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &cuerpo); err != nil {
		t.Fatal(err)
	}
	return vista, cuerpo.Declaracion
}

func peticionOficial349(t *testing.T, periodo intracomunitarias.Periodo, vista vista349, clasificaciones map[string]intracomunitarias.Clasificacion, datos intracomunitarias.DatosModelo, formato string) string {
	t.Helper()
	contenido, err := json.Marshal(map[string]any{
		"periodo": periodo, "huella_libro": vista.HuellaLibro, "huella_revision": vista.HuellaRevision,
		"clasificaciones": clasificaciones, "declarante": map[string]string{"telefono": "944123456", "contacto": "ANA PRUEBA"},
		"datos_modelo": datos, "formato": formato,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(contenido)
}

func detalleOficial349(t *testing.T, h http.Handler, periodo string) expedientedeclaracion.Detalle {
	t.Helper()
	r := get(h, "/archivo/expedientes/detalle?modelo=349&ejercicio=2026&periodo="+periodo)
	if r.Code != http.StatusOK {
		t.Fatalf("detalle 349: %d %s", r.Code, r.Body)
	}
	var detalle expedientedeclaracion.Detalle
	if err := json.Unmarshal(r.Body.Bytes(), &detalle); err != nil {
		t.Fatal(err)
	}
	return detalle
}

func TestModelo349EjemploBizkaiaAgrupaYConservaPreparacion(t *testing.T) {
	raiz := t.TempDir()
	guardarCompras349Oficial(t, raiz, "3.455,25", "2.841,91")
	identidad := Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: identidad})
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	inicial, _ := vistaOficial349(t, h, "2T")
	clasificaciones := map[string]intracomunitarias.Clasificacion{}
	for _, id := range []string{"compra-a", "compra-b"} {
		clasificaciones[id] = intracomunitarias.Clasificacion{ClaveOperacion: "A", Pais: "FR", NIFIVA: nifProveedor349Sintetico,
			PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Factura y transporte sintéticos revisados"}
	}
	peticion := peticionOficial349(t, periodo, inicial, clasificaciones, intracomunitarias.DatosModelo{}, "")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticion); r.Code != http.StatusOK {
		t.Fatalf("guardar compras: %d %s", r.Code, r.Body)
	}
	h = Nuevo(Opciones{Raiz: raiz, Identidad349: identidad})
	reabierta, declaracion := vistaOficial349(t, h, "2T")
	if len(declaracion.Operaciones) != 1 || declaracion.Operaciones[0].Clave != "A" || declaracion.Operaciones[0].Base != 629716 ||
		declaracion.Totales.BaseOperaciones != 629716 || reabierta.Borrador.Bloqueado {
		t.Fatalf("el ejemplo oficial no quedó agrupado al reabrir: %+v; %+v", declaracion, reabierta.Borrador)
	}
	peticion = peticionOficial349(t, periodo, reabierta, clasificaciones, intracomunitarias.DatosModelo{}, "txt")
	exportada := postPanelJSON(h, "/archivo/modelos/349/exportar", peticion)
	if exportada.Code != http.StatusOK {
		t.Fatalf("exportar 349: %d %s", exportada.Code, exportada.Body)
	}
	soporte, err := modelo349.LeerSoporte(exportada.Body.Bytes())
	if err != nil || len(soporte.Operaciones) != 1 || soporte.Operaciones[0].Base != 629716 {
		t.Fatalf("soporte no contiene la fila A agregada: %+v, %v", soporte, err)
	}
	fichero := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, periodo, reabierta, clasificaciones, intracomunitarias.DatosModelo{}, "349"))
	if fichero.Code != http.StatusOK {
		t.Fatalf("exportar fichero telemático: %d %s", fichero.Code, fichero.Body)
	}
	telematica, err := modelo349.LeerFicheroTelematico(fichero.Body.Bytes())
	if err != nil || len(telematica.Operaciones) != 1 || telematica.Operaciones[0].Base != 629716 {
		t.Fatalf("fichero telemático perdió la base oficial: %+v, %v", telematica, err)
	}
	detalle := detalleOficial349(t, h, "2T")
	if detalle.HuellaActual == "" {
		t.Fatal("falta la huella para preparar el expediente")
	}
	preparar, err := json.Marshal(map[string]any{"modelo": "349", "ejercicio": 2026, "periodo": "2T", "huella_actual": detalle.HuellaActual})
	if err != nil {
		t.Fatal(err)
	}
	if r := postPanelJSON(h, "/archivo/expedientes/preparar", string(preparar)); r.Code != http.StatusOK {
		t.Fatalf("preparar expediente: %d %s", r.Code, r.Body)
	}
	detalle = detalleOficial349(t, Nuevo(Opciones{Raiz: raiz, Identidad349: identidad}), "2T")
	if len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) == 0 {
		t.Fatalf("preparación o documento perdido al reabrir: %+v", detalle.Versiones)
	}
	instantanea := detalle.Versiones[0].Version.Instantanea
	var calculo struct {
		Declaracion modelo349.Declaracion `json:"declaracion"`
	}
	if err := json.Unmarshal(instantanea.CalculoOriginal, &calculo); err != nil {
		t.Fatal(err)
	}
	if instantanea.Incompleta || len(calculo.Declaracion.Operaciones) != 1 || calculo.Declaracion.Operaciones[0].Base != 629716 {
		t.Fatalf("la versión no congeló el cálculo aceptado: %+v; %+v", instantanea, calculo.Declaracion)
	}
	decisionConHuella := false
	for _, fuente := range instantanea.Fuentes {
		if fuente.Ruta == rutaModelo349 && len(fuente.SHA256) == 64 {
			decisionConHuella = true
		}
	}
	if !decisionConHuella {
		t.Fatalf("la versión no identificó las decisiones 349 que utilizó: %+v", instantanea.Fuentes)
	}
	var documento expedientedeclaracion.Documento
	telematicoConservado := false
	for _, candidato := range detalle.Versiones[0].Documentos {
		if strings.HasSuffix(candidato.Nombre, ".txt") {
			documento = candidato
		}
		if strings.HasSuffix(candidato.Nombre, ".349") && candidato.Documento.Clase == "preparado" {
			telematicoConservado = true
		}
	}
	if documento.Documento.Clase != "preparado" || documento.URL == "" || !telematicoConservado {
		t.Fatalf("los ficheros 349 no quedaron como documentos preparados: %+v", detalle.Versiones[0].Documentos)
	}
	archivo := get(h, documento.URL)
	if archivo.Code != http.StatusOK {
		t.Fatalf("recuperar TXT del expediente: %d %s", archivo.Code, archivo.Body)
	}
	conservada, err := modelo349.LeerSoporte(archivo.Body.Bytes())
	if err != nil || len(conservada.Operaciones) != 1 || conservada.Operaciones[0].Base != 629716 {
		t.Fatalf("archivo del expediente difiere del caso preparado: %+v, %v", conservada, err)
	}
}

func TestModelo349EjemploBizkaiaRectificacionNecesitaAntecedenteYFuente(t *testing.T) {
	raiz := t.TempDir()
	identidad := Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: identidad})
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "3T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	anterior := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T"}
	operador := intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: nifProveedor349Sintetico, Nombre: "PROVEEDOR FRANCES"}
	datos := intracomunitarias.DatosModelo{Rectificaciones: []intracomunitarias.RectificacionAdicional{{ID: "devolucion-1", Periodo: anterior,
		Original:    intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: operador, BaseCentimos: 629716},
		Rectificada: intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: operador, BaseCentimos: 284191}, PorImporte: true}}}
	inicial, _ := vistaOficial349(t, h, "3T")
	peticion := peticionOficial349(t, periodo, inicial, nil, datos, "")
	if r := postPanelJSON(h, "/archivo/modelos/349", peticion); r.Code != http.StatusOK {
		t.Fatalf("guardar antecedente pendiente: %d %s", r.Code, r.Body)
	}
	pendiente, _ := vistaOficial349(t, h, "3T")
	sinFuente := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, periodo, pendiente, nil, datos, "txt"))
	if sinFuente.Code != http.StatusUnprocessableEntity || len(detalleOficial349(t, h, "3T").Versiones) != 0 {
		t.Fatalf("se exportó rectificación sin fuente: %d %s", sinFuente.Code, sinFuente.Body)
	}
	datos.Rectificaciones[0].Fuente = "Declaración previa y devolución sintéticas revisadas"
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, periodo, pendiente, nil, datos, "")); r.Code != http.StatusOK {
		t.Fatalf("guardar rectificación documentada: %d %s", r.Code, r.Body)
	}
	reabierta, declaracion := vistaOficial349(t, Nuevo(Opciones{Raiz: raiz, Identidad349: identidad}), "3T")
	if len(declaracion.Rectificaciones) != 1 || declaracion.Rectificaciones[0].Original.Base != 629716 ||
		declaracion.Rectificaciones[0].Rectificada.Base != 284191 || reabierta.Borrador.Bloqueado {
		t.Fatalf("rectificación de Bizkaia perdida al reabrir: %+v; %+v", declaracion, reabierta.Borrador)
	}
	exportada := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, periodo, reabierta, nil, datos, "txt"))
	if exportada.Code != http.StatusOK {
		t.Fatalf("exportar rectificación: %d %s", exportada.Code, exportada.Body)
	}
	soporte, err := modelo349.LeerSoporte(exportada.Body.Bytes())
	if err != nil || len(soporte.Rectificaciones) != 1 || soporte.Rectificaciones[0].BaseRectificada.Centimos != 284191 || soporte.Rectificaciones[0].Original.Base != 629716 {
		t.Fatalf("bases rectificada/anterior incorrectas: %+v, %v", soporte, err)
	}
	if _, err := os.Stat(filepath.Join(raiz, "originales/declaraciones/349-2026-3T")); !os.IsNotExist(err) {
		t.Fatalf("exportar creó expediente presentado o archivo sin preparar: %v", err)
	}
}

func TestModelo349LibroCambiadoNoProduceNuevoArchivo(t *testing.T) {
	raiz := t.TempDir()
	guardarCompras349Oficial(t, raiz, "1.000,00")
	h := Nuevo(Opciones{Raiz: raiz, Identidad349: Identidad349{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}})
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	inicial, _ := vistaOficial349(t, h, "2T")
	clasificaciones := map[string]intracomunitarias.Clasificacion{"compra-a": {ClaveOperacion: "A", Pais: "FR", NIFIVA: nifProveedor349Sintetico,
		PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Factura y transporte sintéticos"}}
	if r := postPanelJSON(h, "/archivo/modelos/349", peticionOficial349(t, periodo, inicial, clasificaciones, intracomunitarias.DatosModelo{}, "")); r.Code != http.StatusOK {
		t.Fatalf("guardar: %d %s", r.Code, r.Body)
	}
	guardada, _ := vistaOficial349(t, h, "2T")
	guardarCompras349Oficial(t, raiz, "2.000,00")
	r := postPanelJSON(h, "/archivo/modelos/349/exportar", peticionOficial349(t, periodo, guardada, clasificaciones, intracomunitarias.DatosModelo{}, "349"))
	if r.Code != http.StatusConflict || len(detalleOficial349(t, h, "2T").Versiones) != 0 {
		t.Fatalf("el libro cambiado produjo archivo: %d %s", r.Code, r.Body)
	}
	respuesta := httptest.NewRecorder()
	h.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/archivo/modelos/349?ejercicio=2026&periodo=2T", nil))
	if respuesta.Code != http.StatusOK || !strings.Contains(respuesta.Body.String(), "clasificaciones_desfasadas") {
		t.Fatalf("la revisión no indicó cambio de libro: %d %s", respuesta.Code, respuesta.Body)
	}
}
