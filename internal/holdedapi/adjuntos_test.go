package holdedapi

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
)

const contenidoPDF = "%PDF-1.4\ncontenido de prueba\n%%EOF"

func servidorAdjuntos(t *testing.T, peticiones *atomic.Int32) *httptest.Server {
	t.Helper()
	var intentos429 atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticiones.Add(1)
		if r.Header.Get("Authorization") != "Bearer secreto" {
			http.Error(w, "{}", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/invoices/i1/pdf":
			if intentos429.Add(1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			w.Header().Set("Content-Type", "application/pdf")
			io.WriteString(w, contenidoPDF)
		case "/credit-notes/n1/pdf":
			fmt.Fprint(w, `{"data":"`+base64.StdEncoding.EncodeToString([]byte(contenidoPDF))+`"}`)
		case "/invoices/i2/pdf":
			http.NotFound(w, r)
		case "/invoices/i3/pdf":
			fmt.Fprint(w, "<html>no es un pdf</html>")
		default:
			http.NotFound(w, r)
		}
	}))
}

func preparar(t *testing.T) {
	t.Helper()
	pausaEntreDescargas = time.Millisecond
	esperaReintento = time.Millisecond
}

func TestBajaElPDFDeCadaEmitidaYApuntaLosFallos(t *testing.T) {
	preparar(t)
	var peticiones atomic.Int32
	servidor := servidorAdjuntos(t, &peticiones)
	defer servidor.Close()
	raiz := t.TempDir()
	cliente := Cliente{Base: servidor.URL, HTTP: servidor.Client(), Clave: "secreto"}
	documentos := []DocumentoAdjunto{
		{"i1", TipoIngreso, "invoices", "F1", "Cliente SL"},
		{"n1", TipoIngreso, "credit-notes", "A1", "Cliente SL"},
		{"i2", TipoIngreso, "invoices", "F2", "Cliente SL"},
		{"i3", TipoIngreso, "invoices", "F3", "Cliente SL"},
	}
	resumen, nuevos, err := bajar(raiz, "2026-10-22", &cliente, documentos, 0)
	if err != nil {
		t.Fatal(err)
	}
	if nuevos != 2 {
		t.Fatalf("nuevos = %d, resumen: %s", nuevos, resumen)
	}
	for _, parte := range []string{"2 nuevos", "2 fallos", "ingreso i2 (F2): HTTP 404", "ingreso i3 (F3): la respuesta no es un PDF"} {
		if !strings.Contains(resumen, parte) {
			t.Errorf("el resumen no menciona %q:\n%s", parte, resumen)
		}
	}
	esperada := archivos.DigestBytes([]byte(contenidoPDF))
	for _, ruta := range []string{"ingreso/i1.pdf", "ingreso/n1.pdf"} {
		completa := filepath.Join(raiz, CarpetaAdjuntos, ruta)
		if archivos.Digest(completa) != esperada {
			t.Errorf("%s: huella distinta", ruta)
		}
	}
	for _, ruta := range []string{"ingreso/i2.pdf", "ingreso/i3.pdf"} {
		if _, err := os.Stat(filepath.Join(raiz, CarpetaAdjuntos, ruta)); err == nil {
			t.Errorf("%s no debería existir", ruta)
		}
	}
	filas, err := leerInventarioAdjuntos(raiz)
	if err != nil || len(filas) != 2 {
		t.Fatalf("filas = %v, %v", filas, err)
	}
	fila := filas[0]
	if fila.ID != "i1" || fila.Tipo != "ingreso" || fila.Numero != "F1" || fila.Contraparte != "Cliente SL" ||
		fila.Adjunto != "" || fila.Ruta != CarpetaAdjuntos+"/ingreso/i1.pdf" || fila.SHA256 != esperada ||
		fila.Bytes != int64(len(contenidoPDF)) || fila.FechaDescarga != "2026-10-22" {
		t.Errorf("fila = %+v", fila)
	}
}

func TestNoSobrescribeYConservaFilas(t *testing.T) {
	preparar(t)
	var peticiones atomic.Int32
	servidor := servidorAdjuntos(t, &peticiones)
	defer servidor.Close()
	raiz := t.TempDir()
	cliente := Cliente{Base: servidor.URL, HTTP: servidor.Client(), Clave: "secreto"}
	primero := []DocumentoAdjunto{{"i1", TipoIngreso, "invoices", "F1", "Cliente SL"}}
	if _, nuevos, err := bajar(raiz, "2026-10-22", &cliente, primero, 0); err != nil || nuevos != 1 {
		t.Fatalf("primera: %d, %v", nuevos, err)
	}
	antes := peticiones.Load()
	segundo := append(primero, DocumentoAdjunto{"n1", TipoIngreso, "credit-notes", "A1", "Cliente SL"})
	resumen, nuevos, err := bajar(raiz, "2026-10-23", &cliente, segundo, 0)
	if err != nil || nuevos != 1 {
		t.Fatalf("segunda: %d, %v", nuevos, err)
	}
	if peticiones.Load()-antes != 1 || !strings.Contains(resumen, "1 ya bajados") {
		t.Errorf("volvió a pedir lo ya bajado: %d peticiones; %s", peticiones.Load()-antes, resumen)
	}
	filas, _ := leerInventarioAdjuntos(raiz)
	if len(filas) != 2 || filas[0].FechaDescarga != "2026-10-22" || filas[1].FechaDescarga != "2026-10-23" {
		t.Errorf("filas = %+v", filas)
	}
}

func TestMaximoYClaveInvalida(t *testing.T) {
	preparar(t)
	var peticiones atomic.Int32
	servidor := servidorAdjuntos(t, &peticiones)
	defer servidor.Close()
	raiz := t.TempDir()
	cliente := Cliente{Base: servidor.URL, HTTP: servidor.Client(), Clave: "secreto"}
	documentos := []DocumentoAdjunto{
		{"i1", TipoIngreso, "invoices", "F1", "C"},
		{"n1", TipoIngreso, "credit-notes", "A1", "C"},
	}
	if _, nuevos, err := bajar(raiz, "2026-10-22", &cliente, documentos, 1); err != nil || nuevos != 1 {
		t.Fatalf("máximo: %d, %v", nuevos, err)
	}
	mala := Cliente{Base: servidor.URL, HTTP: servidor.Client(), Clave: "otra"}
	if _, _, err := bajar(t.TempDir(), "2026-10-22", &mala, documentos, 0); err == nil {
		t.Fatal("con clave inválida debía fallar")
	}
}

func TestPDFEmitidasBajaSoloElPDFDeLasFacturasYAbonosDeVenta(t *testing.T) {
	preparar(t)
	var peticiones atomic.Int32
	adjuntos := servidorAdjuntos(t, &peticiones)
	defer adjuntos.Close()
	var rutas []string
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rutas = append(rutas, r.URL.Path)
		lista := func(items ...string) {
			fmt.Fprint(w, `{"items":[`+strings.Join(items, ",")+`],"cursor":null,"has_more":false}`)
		}
		switch r.URL.Path {
		case "/invoices":
			lista(`{"id":"i1","document_number":"F1","contact_name":"Cliente SL","draft":false}`,
				`{"id":"i9","document_number":"","contact_name":"Cliente SL","draft":true}`)
		case "/credit-notes":
			lista(`{"id":"n1","document_number":"A1","contact_name":"Cliente SL","draft":false}`)
		default:
			adjuntos.Config.Handler.ServeHTTP(w, r)
		}
	}))
	defer servidor.Close()
	raiz := t.TempDir()
	cliente := Cliente{Base: servidor.URL, HTTP: servidor.Client(), Clave: "secreto"}
	resumen, nuevos, err := PDFEmitidas(raiz, "2026-10-23", cliente, 0)
	if err != nil || nuevos != 2 {
		t.Fatalf("%d, %v: %s", nuevos, err, resumen)
	}
	for _, ruta := range rutas {
		if strings.HasPrefix(ruta, "/purchases") || ruta == "/contacts" || ruta == "/ledger-entries" || ruta == "/accounting-accounts" {
			t.Errorf("pidió %s a Holded", ruta)
		}
	}
	if _, err := os.Stat(filepath.Join(raiz, "originales/holded/api")); err == nil {
		t.Error("no debe guardar los datos de Holded, solo el PDF")
	}
	filas, _ := leerInventarioAdjuntos(raiz)
	if len(filas) != 2 || filas[0].Numero != "F1" || filas[1].Ruta != CarpetaAdjuntos+"/ingreso/n1.pdf" {
		t.Errorf("filas = %+v", filas)
	}
	otra, nuevos, err := PDFEmitidas(raiz, "2026-10-24", cliente, 0)
	if err != nil || nuevos != 0 || !strings.Contains(otra, "2 ya bajados") {
		t.Errorf("segunda: %d, %v: %s", nuevos, err, otra)
	}
}

func TestDecodificarPDF(t *testing.T) {
	codificado := base64.StdEncoding.EncodeToString([]byte(contenidoPDF))
	for nombre, entrada := range map[string]string{
		"binario": contenidoPDF,
		"base64":  codificado,
		"json":    `{"data":"` + codificado + `"}`,
	} {
		if string(decodificarPDF([]byte(entrada))) != contenidoPDF {
			t.Errorf("%s: no decodifica", nombre)
		}
	}
	if decodificarPDF([]byte(base64.StdEncoding.EncodeToString([]byte("hola")))) != nil || decodificarPDF([]byte("@@@")) != nil {
		t.Error("lo que no es PDF debe dar nil")
	}
}
