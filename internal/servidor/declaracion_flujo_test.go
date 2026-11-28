package servidor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
)

type lineaPDF struct {
	X, Y, Tamano int
	Texto        string
}

func pdfDeclaracionSintetica(nif, periodo, cifra string) []byte {
	lineas := []lineaPDF{
		{50, 800, 12, "Modelo 303"},
		{50, 780, 12, "Ejercicio 2025"},
		{50, 760, 12, "Periodo " + periodo},
		{50, 740, 12, "NIF declarante: " + nif},
		{50, 720, 12, "Numero de registro: G123456789E"},
		{50, 700, 12, "Fecha y hora de presentacion: 28/04/2025 10:00:00"},
		{80, 660, 8, "36"},
		{130, 660, 12, cifra},
	}
	var contenido strings.Builder
	for _, linea := range lineas {
		fmt.Fprintf(&contenido, "BT /F1 %d Tf %d %d Td (%s) Tj ET\n", linea.Tamano, linea.X, linea.Y, linea.Texto)
	}
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", contenido.Len(), contenido.String()),
	}
	var salida bytes.Buffer
	salida.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for i, objeto := range objetos {
		offsets = append(offsets, salida.Len())
		fmt.Fprintf(&salida, "%d 0 obj\n%s\nendobj\n", i+1, objeto)
	}
	inicioXref := salida.Len()
	fmt.Fprintf(&salida, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&salida, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&salida, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), inicioXref)
	return salida.Bytes()
}

func flujoDeclaracion(t *testing.T) (http.Handler, string) {
	t.Helper()
	raiz := t.TempDir()
	dir := filepath.Join(raiz, "datos/ejercicios/2025")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	iva := `{"ejercicio":2025,"trimestres":[{"trimestre":"1T","simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","concepto":"Resultado","importe":"100.00"}],"avisos":[]}}]}`
	if err := os.WriteFile(filepath.Join(dir, "iva.json"), []byte(iva), 0600); err != nil {
		t.Fatal(err)
	}
	ahora := func() time.Time { return time.Date(2026, 4, 28, 10, 0, 0, 0, time.UTC) }
	return Nuevo(Opciones{Raiz: raiz, Ahora: ahora, Identidad349: Identidad349{NIF: "00000000T", Nombre: "CASO SINTETICO"}}), raiz
}

func detalleFlujo(t *testing.T, h http.Handler) expedientedeclaracion.Detalle {
	t.Helper()
	r := get(h, "/archivo/expedientes/detalle?modelo=303&ejercicio=2025&periodo=1T")
	if r.Code != http.StatusOK {
		t.Fatalf("detalle: %d %s", r.Code, r.Body)
	}
	var d expedientedeclaracion.Detalle
	if err := json.Unmarshal(r.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func prepararFlujo(t *testing.T, h http.Handler) string {
	t.Helper()
	d := detalleFlujo(t, h)
	if d.HuellaActual == "" {
		t.Fatalf("falta huella actual: %+v", d)
	}
	peticion := fmt.Sprintf(`{"modelo":"303","ejercicio":2025,"periodo":"1T","huella_actual":%q,"estado":"verificado"}`, d.HuellaActual)
	r := postPanelJSON(h, "/archivo/expedientes/preparar", peticion)
	if r.Code != http.StatusOK {
		t.Fatalf("preparar: %d %s", r.Code, r.Body)
	}
	if d = detalleFlujo(t, h); len(d.Versiones) != 1 || d.Versiones[0].Estado.Estado == "verificado" {
		t.Fatalf("el cliente marcó verificado sin evidencia: %+v", d)
	}
	return d.Versiones[0].Version.ID
}

func subirPDFDeclaracion(t *testing.T, h http.Handler, version string, pdf []byte) string {
	t.Helper()
	var cuerpo bytes.Buffer
	form := multipart.NewWriter(&cuerpo)
	for clave, valor := range map[string]string{"modelo": "303", "ejercicio": "2025", "periodo": "1T", "version_id": version, "clase": "justificante"} {
		if err := form.WriteField(clave, valor); err != nil {
			t.Fatal(err)
		}
	}
	fichero, err := form.CreateFormFile("fichero", "justificante-sintetico.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fichero.Write(pdf); err != nil {
		t.Fatal(err)
	}
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/archivo/expedientes/documento", &cuerpo)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("X-Archivo-Panel", "1")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("subir PDF: %d %s", response.Code, response.Body)
	}
	d := detalleFlujo(t, h)
	if len(d.Versiones) != 1 || len(d.Versiones[0].Documentos) != 1 {
		t.Fatalf("documento no conservado: %+v", d)
	}
	return d.Versiones[0].Documentos[0].ID
}

func presentarFlujo(t *testing.T, h http.Handler, version, documento string) expedientedeclaracion.Detalle {
	t.Helper()
	peticion := fmt.Sprintf(`{"modelo":"303","ejercicio":2025,"periodo":"1T","version_id":%q,"declaracion_id":%q,"justificante_id":%q,"estado":"verificado"}`, version, documento, documento)
	r := postPanelJSON(h, "/archivo/expedientes/presentacion", peticion)
	if r.Code != http.StatusOK {
		t.Fatalf("registrar presentación: %d %s", r.Code, r.Body)
	}
	return detalleFlujo(t, h)
}

func TestFlujoHTTPDeclaracionConJustificanteYAnexo(t *testing.T) {
	h, _ := flujoDeclaracion(t)
	d := detalleFlujo(t, h)
	if d.Actual == nil || d.Actual.Cifras["36"] != "100.00" {
		t.Fatalf("cálculo inicial ausente: %+v", d)
	}
	version := prepararFlujo(t, h)
	id := subirPDFDeclaracion(t, h, version, pdfDeclaracionSintetica("00000000T", "1T", "100,00"))
	subido := detalleFlujo(t, h).Versiones[0].Documentos[0].Documento.Observado
	if subido == nil || subido.NIF != "00000000T" || subido.Registro != "G123456789E" {
		t.Fatalf("la lectura del justificante no extrajo identidad y registro: %+v", subido)
	}
	d = presentarFlujo(t, h, version, id)
	if d.Versiones[0].Estado.Estado != "verificado" || d.VigenteID != version {
		t.Fatalf("el justificante con anexo no verificó la versión: %+v", d.Versiones[0].Estado)
	}
	presentacion := d.Versiones[0].Estado.Presentacion
	if presentacion == nil || presentacion.Declaracion == nil || presentacion.Declaracion.Observado == nil || presentacion.Declaracion.Observado.Cifras["36"] != "100.00" {
		t.Fatalf("el anexo no aportó la cifra de la declaración: %+v", presentacion)
	}
	r := get(h, d.Versiones[0].Documentos[0].URL)
	if r.Code != http.StatusOK || !bytes.Equal(r.Body.Bytes(), pdfDeclaracionSintetica("00000000T", "1T", "100,00")) {
		t.Fatalf("descarga ajena a la versión: %d", r.Code)
	}
	if r := get(h, strings.Replace(d.Versiones[0].Documentos[0].URL, "version_id="+version, "version_id="+strings.Repeat("0", 64), 1)); r.Code != http.StatusNotFound {
		t.Fatalf("descarga sin límite de versión: %d", r.Code)
	}
}

func TestFlujoHTTPDiferenciasQuedanPendientes(t *testing.T) {
	for _, caso := range []struct{ nombre, nif, periodo, cifra string }{
		{"otro obligado", "00000001R", "1T", "100,00"},
		{"otro período", "00000000T", "2T", "100,00"},
		{"otra cifra", "00000000T", "1T", "101,00"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			h, _ := flujoDeclaracion(t)
			version := prepararFlujo(t, h)
			id := subirPDFDeclaracion(t, h, version, pdfDeclaracionSintetica(caso.nif, caso.periodo, caso.cifra))
			d := presentarFlujo(t, h, version, id)
			if d.Versiones[0].Estado.Estado != "presentado_pendiente" || d.Versiones[0].Estado.Contraste == nil || len(d.Versiones[0].Estado.Contraste.Pendientes) == 0 {
				t.Fatalf("se verificó evidencia discrepante: %+v", d.Versiones[0].Estado)
			}
		})
	}
}

func TestFlujoHTTPRechazaHuellaDesfasada(t *testing.T) {
	h, _ := flujoDeclaracion(t)
	r := postPanelJSON(h, "/archivo/expedientes/preparar", `{"modelo":"303","ejercicio":2025,"periodo":"1T","huella_actual":"caducada"}`)
	if r.Code != http.StatusConflict || len(detalleFlujo(t, h).Versiones) != 0 {
		t.Fatalf("huella desfasada aceptada: %d %s", r.Code, r.Body)
	}
}
