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

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

func TestPreparacionIVA303YDocumentosSobrevivenPostgreSQLS3(t *testing.T) {
	s := nuevoEscenarioWeb(t)
	t.Setenv("KUESTOR_PLANTILLA_IVA_303", "../../../modelos/internal/impresioniva/testdata/YBIVA25B.PDF")
	semillaConfiguracion(t, s, "datos/ejercicios/2026/iva.json", `{"ejercicio":2026,"trimestres":[{"trimestre":"1T","simulacion_303":{"modelo":"303","casillas":[{"casilla":"03","importe":"100.00"},{"casilla":"04","importe":"4.00"},{"casilla":"36","importe":"4.00"}]}}]}`)
	ts := s.servidor(t)
	titular := clienteWeb(t, ts, s.correo)
	ruta := "/archivo/modelos/iva?modelo=303&ejercicio=2026&periodo=1T"
	estado, contenido := pedirDeclaracion(t, titular, ts.URL, ruta, http.MethodGet, nil, "")
	if estado != http.StatusOK {
		t.Fatalf("leer preparación: %d %s", estado, contenido)
	}
	var vista struct {
		Huella     string `json:"huella"`
		Exportable bool   `json:"exportable"`
		Datos      struct {
			Fuente string `json:"fuente"`
		} `json:"datos"`
	}
	if err := json.Unmarshal(contenido, &vista); err != nil {
		t.Fatal(err)
	}
	datos := map[string]any{
		"codigo_postal": "48001", "actividad_tipo": "1", "actividad_epigrafe": "1",
		"actividad_descripcion": "ACTIVIDAD DE PRUEBA", "fecha_alta": "2020-01-01",
		"regimen_general_revisado": true, "fuente": "Documento sintético revisado", "resultado": "compensar",
		"manuales": []map[string]string{},
	}
	peticion, err := json.Marshal(map[string]any{"modelo": "303", "ejercicio": 2026, "periodo": "1T", "huella": vista.Huella, "datos": datos})
	if err != nil {
		t.Fatal(err)
	}
	estado, contenido = pedirDeclaracion(t, titular, ts.URL, "/archivo/modelos/iva", http.MethodPost, peticion, "application/json")
	if estado != http.StatusOK {
		t.Fatalf("guardar preparación: %d %s", estado, contenido)
	}
	if err := json.Unmarshal(contenido, &vista); err != nil || !vista.Exportable || vista.Datos.Fuente != datos["fuente"] {
		t.Fatalf("preparación no exportable: %v %s", err, contenido)
	}
	detalleRuta := "/archivo/expedientes/detalle?modelo=303&ejercicio=2026&periodo=1T"
	estado, contenido = pedirDeclaracion(t, titular, ts.URL, detalleRuta, http.MethodGet, nil, "")
	if estado != http.StatusOK {
		t.Fatalf("detalle: %d %s", estado, contenido)
	}
	var detalle archivo.Detalle
	if err := json.Unmarshal(contenido, &detalle); err != nil || detalle.Actual == nil || detalle.Actual.Incompleta {
		t.Fatalf("instantánea incompleta: %v %s", err, contenido)
	}
	preparar, err := json.Marshal(map[string]any{"modelo": "303", "ejercicio": 2026, "periodo": "1T", "huella_actual": detalle.HuellaActual})
	if err != nil {
		t.Fatal(err)
	}
	estado, contenido = pedirDeclaracion(t, titular, ts.URL, "/archivo/expedientes/preparar", http.MethodPost, preparar, "application/json")
	if estado != http.StatusOK {
		t.Fatalf("guardar versión: %d %s", estado, contenido)
	}
	if err := json.Unmarshal(contenido, &detalle); err != nil || len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) != 3 {
		t.Fatalf("versión sin tres documentos: %v %s", err, contenido)
	}
	version := detalle.Versiones[0].Version.ID
	archivos := map[string][]byte{}
	for _, documento := range detalle.Versiones[0].Documentos {
		estado, contenido = pedirDeclaracion(t, titular, ts.URL, documento.URL, http.MethodGet, nil, "")
		if estado != http.StatusOK {
			t.Fatalf("leer %s: %d %s", documento.Nombre, estado, contenido)
		}
		archivos[documento.Nombre] = bytes.Clone(contenido)
	}
	for _, extension := range []string{".303", ".json", ".pdf"} {
		presente := false
		for nombre := range archivos {
			presente = presente || strings.HasSuffix(nombre, extension)
		}
		if !presente {
			t.Fatalf("falta %s: %v", extension, archivos)
		}
	}
	ts.Close()
	s.trabajo = t.TempDir()
	ts = s.servidor(t)
	titular = clienteWeb(t, ts, s.correo)
	estado, contenido = pedirDeclaracion(t, titular, ts.URL, ruta, http.MethodGet, nil, "")
	if estado != http.StatusOK || !bytes.Contains(contenido, []byte("Documento sintético revisado")) {
		t.Fatalf("preparación no materializada: %d %s", estado, contenido)
	}
	settings, err := os.ReadFile(filepath.Join(s.trabajo, s.obligado.String(), "asistencia", "modelos-iva.json"))
	if err != nil {
		t.Fatal(err)
	}
	fila, err := s.base.Consultas.FicheroPorRuta(context.Background(), consultas.FicheroPorRutaParams{ObligadoID: s.obligado, Ruta: "asistencia/modelos-iva.json"})
	if err != nil {
		t.Fatalf("settings no persistidos en PostgreSQL: %v", err)
	}
	objeto, err := s.almacen.Abrir(context.Background(), fila.ClaveObjeto)
	if err != nil {
		t.Fatal(err)
	}
	settingsS3, err := io.ReadAll(objeto)
	objeto.Close()
	if err != nil || !bytes.Equal(settingsS3, settings) {
		t.Fatalf("settings difieren en S3: %v", err)
	}
	estado, contenido = pedirDeclaracion(t, titular, ts.URL, detalleRuta, http.MethodGet, nil, "")
	if estado != http.StatusOK {
		t.Fatalf("detalle recuperado: %d %s", estado, contenido)
	}
	detalle = archivo.Detalle{}
	if err := json.Unmarshal(contenido, &detalle); err != nil || len(detalle.Versiones) != 1 || detalle.Versiones[0].Version.ID != version || len(detalle.Versiones[0].Documentos) != 3 {
		t.Fatalf("versión recuperada distinta: %v %s", err, contenido)
	}
	for _, documento := range detalle.Versiones[0].Documentos {
		estado, contenido = pedirDeclaracion(t, titular, ts.URL, documento.URL, http.MethodGet, nil, "")
		if estado != http.StatusOK || !bytes.Equal(contenido, archivos[documento.Nombre]) {
			t.Fatalf("documento %s cambió tras vaciar caché: %d", documento.Nombre, estado)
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
}
