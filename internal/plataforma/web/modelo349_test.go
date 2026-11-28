package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

func leerVista349Web(t *testing.T, cliente *http.Client, base string) (intracomunitarias.Borrador, string, string, modelo349.Declaracion) {
	t.Helper()
	estado, contenido := pedirDeclaracion(t, cliente, base, "/archivo/modelos/349?ejercicio=2026&periodo=2T", http.MethodGet, nil, "")
	if estado != http.StatusOK {
		t.Fatalf("abrir 349: %d %s", estado, contenido)
	}
	var vista struct {
		Borrador       intracomunitarias.Borrador `json:"borrador"`
		HuellaLibro    string                     `json:"huella_libro"`
		HuellaRevision string                     `json:"huella_revision"`
		Declaracion    modelo349.Declaracion      `json:"declaracion"`
	}
	if err := json.Unmarshal(contenido, &vista); err != nil {
		t.Fatal(err)
	}
	return vista.Borrador, vista.HuellaLibro, vista.HuellaRevision, vista.Declaracion
}

func leerDetalle349Web(t *testing.T, cliente *http.Client, base string) expedientedeclaracion.Detalle {
	t.Helper()
	estado, contenido := pedirDeclaracion(t, cliente, base, "/archivo/expedientes/detalle?modelo=349&ejercicio=2026&periodo=2T", http.MethodGet, nil, "")
	if estado != http.StatusOK {
		t.Fatalf("detalle 349: %d %s", estado, contenido)
	}
	var detalle expedientedeclaracion.Detalle
	if err := json.Unmarshal(contenido, &detalle); err != nil {
		t.Fatal(err)
	}
	return detalle
}

func TestModelo349GuardaManualRectificacionYDocumentosTrasVaciarCache(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	semillaConfiguracion(t, s, "datos/ejercicios/2026/lroe.json", `{"registros":[{"id":"compra-oficial-6","tipo":"gasto","fecha":"2026-05-12","numero":"F-1","estado_lroe":"Correcto","campos_origen":{"Tipo ID Emisor":"02-NIF-IVA","ID Emisor":"FR11123456782","Cod. país Emisor":"FR","Apellidos y Nombre o Razón Social Emisor":"PROVEEDOR FRANCES","Clave régimen de IVA 1":"09 - Adquisiciones intracomunitarias","Base imponible 1":"1.000,00 €","Importe total":"1.210,00 €","Cuota IVA soportada 1":"210,00 €","Cuota IVA deducible 1":"210,00 €"}}]}`)
	ts := s.servidor(t)
	titular := clienteWeb(t, ts, s.correo)
	lector := clienteWeb(t, ts, s.lector)
	ajeno := clienteWeb(t, ts, s.ajeno)
	_, huellaLibro, huellaRevision, _ := leerVista349Web(t, titular, ts.URL)
	periodo := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "2T", TrimestralAcreditado: true, DeclaracionNoPresentada: true}
	anterior := intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "1T"}
	proveedor := intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "PROVEEDOR FRANCES"}
	manual := intracomunitarias.OperacionAdicional{ID: "entrega-documentada", Fuente: "Factura y transporte sintéticos revisados", Datos: intracomunitarias.DatosOperacion{
		ClaveOperacion: "E", Operador: intracomunitarias.OperadorModelo{Pais: "FR", NIFIVA: "FR11123456782", Nombre: "CLIENTE FRANCES"}, BaseCentimos: 334455}}
	rectificacion := intracomunitarias.RectificacionAdicional{ID: "devolucion-documentada", Periodo: anterior,
		Original:    intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: proveedor, BaseCentimos: 629716},
		Rectificada: intracomunitarias.DatosOperacion{ClaveOperacion: "A", Operador: proveedor, BaseCentimos: 284191},
		PorImporte:  true, Fuente: "Declaración anterior y devolución sintéticas revisadas"}
	peticion, err := json.Marshal(map[string]any{
		"periodo": periodo, "huella_libro": huellaLibro, "huella_revision": huellaRevision,
		"declarante": map[string]string{"telefono": "944123456", "contacto": "ANA PRUEBA"},
		"clasificaciones": map[string]intracomunitarias.Clasificacion{"compra-oficial-6": {
			ClaveOperacion: "A", Pais: "FR", NIFIVA: "FR11123456782", PeriodoDevengo: intracomunitarias.Periodo{Ejercicio: 2026, Codigo: "05"}, FuenteDevengo: "Factura y transporte sintéticos revisados"}},
		"datos_modelo": intracomunitarias.DatosModelo{Operaciones: []intracomunitarias.OperacionAdicional{manual}, Rectificaciones: []intracomunitarias.RectificacionAdicional{rectificacion}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if estado, _ := pedirDeclaracion(t, lector, ts.URL, "/archivo/modelos/349", http.MethodPost, peticion, "application/json"); estado != http.StatusForbidden {
		t.Fatalf("lector guardó datos fiscales: %d", estado)
	}
	if estado, contenido := pedirDeclaracion(t, titular, ts.URL, "/archivo/modelos/349", http.MethodPost, peticion, "application/json"); estado != http.StatusOK {
		t.Fatalf("guardar 349: %d %s", estado, contenido)
	}
	_, _, _, declaracion := leerVista349Web(t, titular, ts.URL)
	if declaracion.Totales.BaseOperaciones != 434455 || declaracion.Totales.BaseRectificaciones != 284191 ||
		len(declaracion.Operaciones) != 2 || len(declaracion.Rectificaciones) != 1 || declaracion.Rectificaciones[0].Original.Base != 629716 {
		t.Fatalf("la integración perdió las operaciones y la rectificación: %+v", declaracion)
	}
	detalle := leerDetalle349Web(t, titular, ts.URL)
	if detalle.HuellaActual == "" || detalle.Actual == nil || detalle.Actual.Incompleta {
		t.Fatalf("preparación 349 incompleta: %+v", detalle)
	}
	preparar, err := json.Marshal(map[string]any{"modelo": "349", "ejercicio": 2026, "periodo": "2T", "huella_actual": detalle.HuellaActual})
	if err != nil {
		t.Fatal(err)
	}
	if estado, _ := pedirDeclaracion(t, lector, ts.URL, "/archivo/expedientes/preparar", http.MethodPost, preparar, "application/json"); estado != http.StatusForbidden {
		t.Fatalf("lector preparó expediente: %d", estado)
	}
	if estado, contenido := pedirDeclaracion(t, titular, ts.URL, "/archivo/expedientes/preparar", http.MethodPost, preparar, "application/json"); estado != http.StatusOK {
		t.Fatalf("preparar expediente: %d %s", estado, contenido)
	}
	detalle = leerDetalle349Web(t, titular, ts.URL)
	if len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) < 3 {
		t.Fatalf("faltan versión o TXT/JSON/349 preparados: %+v", detalle.Versiones)
	}
	version := detalle.Versiones[0].Version.ID
	archivos := map[string][]byte{}
	for _, documento := range detalle.Versiones[0].Documentos {
		if documento.Documento.Clase != "preparado" {
			t.Fatalf("documento tratado como presentación: %+v", documento)
		}
		estado, contenido := pedirDeclaracion(t, titular, ts.URL, documento.URL, http.MethodGet, nil, "")
		if estado != http.StatusOK {
			t.Fatalf("leer %s: %d %s", documento.Nombre, estado, contenido)
		}
		archivos[documento.Nombre] = contenido
	}
	for _, extension := range []string{".txt", ".json", ".349"} {
		presente := false
		for nombre := range archivos {
			presente = presente || strings.HasSuffix(nombre, extension)
		}
		if !presente {
			t.Fatalf("falta formato preparado %s: %v", extension, archivos)
		}
	}
	if estado, contenido := pedirDeclaracion(t, ajeno, ts.URL, "/archivo/expedientes/detalle?modelo=349&ejercicio=2026&periodo=2T", http.MethodGet, nil, ""); estado != http.StatusOK || bytes.Contains(contenido, []byte(version)) {
		t.Fatalf("otro obligado ve el expediente ajeno: %d %s", estado, contenido)
	}
	ts.Close()
	s.trabajo = t.TempDir()
	ts = s.servidor(t)
	titular = clienteWeb(t, ts, s.correo)
	lector = clienteWeb(t, ts, s.lector)
	_, _, _, recuperada := leerVista349Web(t, titular, ts.URL)
	if recuperada.Totales != declaracion.Totales || len(recuperada.Rectificaciones) != 1 || recuperada.Rectificaciones[0].Original.Base != 629716 {
		t.Fatalf("la reapertura sin caché perdió la declaración: %+v", recuperada)
	}
	detalle = leerDetalle349Web(t, titular, ts.URL)
	if len(detalle.Versiones) != 1 || detalle.Versiones[0].Version.ID != version {
		t.Fatalf("la versión cambió tras recuperar PostgreSQL/S3: %+v", detalle.Versiones)
	}
	for _, documento := range detalle.Versiones[0].Documentos {
		estado, contenido := pedirDeclaracion(t, titular, ts.URL, documento.URL, http.MethodGet, nil, "")
		if estado != http.StatusOK || !bytes.Equal(contenido, archivos[documento.Nombre]) {
			t.Fatalf("el archivo %s cambió tras vaciar caché: %d", documento.Nombre, estado)
		}
		if estado, _ := pedirDeclaracion(t, lector, ts.URL, documento.URL, http.MethodGet, nil, ""); estado != http.StatusOK {
			t.Fatalf("lector no puede leer el borrador: %d", estado)
		}
		if estado, _ := pedirDeclaracion(t, ajeno, ts.URL, documento.URL, http.MethodGet, nil, ""); estado != http.StatusNotFound {
			t.Fatalf("otro obligado lee el documento: %d", estado)
		}
		fila, err := s.base.Consultas.FicheroPorRuta(context.Background(), consultas.FicheroPorRutaParams{ObligadoID: s.obligado, Ruta: documento.Documento.Ruta})
		if err != nil {
			t.Fatalf("documento %s no persistido en PostgreSQL: %v", documento.Nombre, err)
		}
		objeto, err := s.almacen.Abrir(context.Background(), fila.ClaveObjeto)
		if err != nil {
			t.Fatal(err)
		}
		contenidoS3, err := io.ReadAll(objeto)
		objeto.Close()
		if err != nil || !bytes.Equal(contenidoS3, archivos[documento.Nombre]) {
			t.Fatalf("documento %s difiere en S3: %v", documento.Nombre, err)
		}
	}
	if _, err := os.Stat(filepath.Join(s.trabajo, s.obligado.String(), "asistencia/modelo349.json")); err != nil {
		t.Fatalf("decisiones no materializadas desde PostgreSQL/S3: %v", err)
	}
}
