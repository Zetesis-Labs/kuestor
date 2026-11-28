package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

// TestUnaInstanciaVaciaSeUsaDePrincipioAFin necesita KUESTOR_TEST_BD_URL y KUESTOR_TEST_S3_ENDPOINT: da de alta un
// obligado sin archivo previo, entra, lee las pantallas del inicio, sube una exportación del LROE por el panel, importa
// y lee el libro y el IVA que salen de ella. Es la prueba de que el producto no depende del archivo del primer titular.
func TestUnaInstanciaVaciaSeUsaDePrincipioAFin(t *testing.T) {
	url, endpoint := os.Getenv("KUESTOR_TEST_BD_URL"), os.Getenv("KUESTOR_TEST_S3_ENDPOINT")
	if url == "" || endpoint == "" {
		t.Skip("sin KUESTOR_TEST_BD_URL o KUESTOR_TEST_S3_ENDPOINT")
	}
	ctx := context.Background()
	base, err := bd.Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: "prueba-vacia", Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"),
		Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	recorrerInstanciaVacia(t, base, almacen)
}

func TestUnaInstanciaVaciaSeUsaDePrincipioAFinConSQLiteYCarpeta(t *testing.T) {
	ctx := context.Background()
	base, err := bd.AbrirSQLite(ctx, filepath.Join(t.TempDir(), "kuestor.sqlite"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.AbrirCarpeta(filepath.Join(t.TempDir(), "originales"))
	if err != nil {
		t.Fatal(err)
	}
	recorrerInstanciaVacia(t, base, almacen)
}

func recorrerInstanciaVacia(t *testing.T, base *bd.BD, almacen objetos.Almacen) {
	t.Helper()
	ctx := context.Background()
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{7}, 32)}
	acc := &acceso.Servicio{BD: base}

	obligado, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "T" + uuid.NewString()[:8], Nombre: "Obligada", Apellido1: "Nueva"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inst.CrearObligado(ctx, instancia.Alta{NIF: obligado.Nif, Nombre: "Duplicada"}); !errors.Is(err, instancia.ErrObligadoExiste) {
		t.Fatalf("alta duplicada: %v", err)
	}
	correo := "nueva-" + uuid.NewString()[:8] + "@ejemplo.test"
	user, err := acc.CrearUsuario(ctx, correo, "Nueva", "contraseña-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
		t.Fatal(err)
	}

	registro := &registroSeguro{}
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: t.TempDir(), Panel: t.TempDir(), Registro: log.New(registro, "", 0)}
	servidor.Ahora = func() time.Time { return time.Date(2026, 10, 25, 10, 0, 0, 0, time.UTC) }
	servidor.Precalentar(ctx)
	if _, err := os.Stat(filepath.Join(servidor.Trabajo, obligado.ID.String(), "asistencia", "tratamientos.json")); err != nil {
		t.Fatalf("precalentar no materializó el árbol antes de la primera petición: %v", err)
	}
	ts := httptest.NewServer(servidor.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	cliente := &http.Client{Jar: jar}
	pedir := func(metodo, ruta string, cuerpo io.Reader, tipo string) (int, []byte) {
		t.Helper()
		req, err := http.NewRequest(metodo, ts.URL+ruta, cuerpo)
		if err != nil {
			t.Fatal(err)
		}
		if metodo == http.MethodPost {
			req.Header.Set("X-Archivo-Panel", "1")
			req.Header.Set("Content-Type", tipo)
		}
		resp, err := cliente.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, body
	}

	if code, body := pedir(http.MethodGet, "/salud", nil, ""); code != http.StatusOK || !strings.Contains(string(body), `"almacen":"ok"`) {
		t.Fatalf("salud sin sesión: %d %s", code, body)
	}
	if code, body := pedir(http.MethodPost, "/acceso/entrar", strings.NewReader(`{"correo":"`+correo+`","contrasena":"contraseña-de-prueba"}`), "application/json"); code != http.StatusOK {
		t.Fatalf("entrar: %d %s", code, body)
	}
	for _, ruta := range []string{"/archivo/expedientes", "/archivo/cola", "/archivo/calendario", "/archivo/datos/indice.json", "/archivo/configuracion-fiscal", "/archivo/datos/fuentes.json"} {
		if code, body := pedir(http.MethodGet, ruta, nil, ""); code != http.StatusOK {
			t.Errorf("%s en una instancia vacía: %d %s", ruta, code, body)
		}
	}
	var indice struct {
		Ejercicios []any `json:"ejercicios"`
	}
	_, body := pedir(http.MethodGet, "/archivo/datos/indice.json", nil, "")
	if err := json.Unmarshal(body, &indice); err != nil || len(indice.Ejercicios) != 0 {
		t.Fatalf("índice de una instancia vacía: %s (%v)", body, err)
	}

	exportaciones := map[string]string{
		"2026 10 25 Gastos y facturas recibidas.csv": "Fecha expedición;Fecha recepción;Fecha operación;ID Emisor;Tipo ID Emisor;Serie factura;Número factura;Estado;Tipo factura;Clave régimen de IVA 1;Inversión sujeto pasivo 1;Recargo de equivalencia o Régimen simplificado 1;Base imponible 1;Tipo impositivo 1;Cuota IVA soportada 1;Cuota IVA deducible 1\n" +
			"15/02/2026;15/02/2026;15/02/2026;B12345674;01 - NIF;A;7;Correcto;F1;01;N;N;1000,00;21,00;210,00;210,00\n",
		"2026 10 25 Ingresos y facturas emitidas.csv": "Fecha expedición;Fecha operación;ID Destinatario;Serie factura;Número factura;Estado;Importe total;Clave régimen de IVA 1;D.Fact.: Sujeta no exenta.Tipo no exenta 1;D.Fact.: Sujeta no exenta.Base imponible 1;D.Fact.: Sujeta no exenta.Tipo impositivo 1;D.Fact.: Sujeta no exenta.Cuota impuesto 1\n" +
			"20/02/2026;20/02/2026;B87654321;F;1;Correcto;605,00;01;S1;500,00;21,00;105,00\n",
		"2026 10 25 Bienes.csv": "Referencia bien;Referencia bien original;Fecha operación;Tipo operación;Tipo bien;Subtipo bien;Descripción;Titularidad;Estado\n",
	}
	for nombre, contenido := range exportaciones {
		var formulario bytes.Buffer
		escritor := multipart.NewWriter(&formulario)
		escritor.WriteField("destino", "originales/lroe/"+nombre)
		parte, _ := escritor.CreateFormFile("fichero", nombre)
		parte.Write([]byte(contenido))
		escritor.Close()
		if code, body := pedir(http.MethodPost, "/ficheros/subir", &formulario, escritor.FormDataContentType()); code != http.StatusOK {
			t.Fatalf("subir %s: %d %s", nombre, code, body)
		}
	}
	if code, body := pedir(http.MethodPost, "/archivo/importar", strings.NewReader(`{}`), "application/json"); code != http.StatusOK {
		t.Fatalf("importar: %d %s", code, body)
	}
	if !strings.Contains(registro.String(), "POST /archivo/importar de "+obligado.ID.String()+": 200 en ") {
		t.Fatalf("la importación no dejó su línea en el registro:\n%s", registro.String())
	}
	code, body := pedir(http.MethodGet, "/archivo/datos/ejercicios/2026/lroe.json", nil, "")
	if code != http.StatusOK {
		t.Fatalf("libro de 2026: %d %s", code, body)
	}
	var libro struct {
		Registros []struct {
			Numero *string `json:"numero"`
		} `json:"registros"`
	}
	if err := json.Unmarshal(body, &libro); err != nil || len(libro.Registros) != 2 {
		t.Fatalf("libro de 2026: %s (%v)", body, err)
	}
	code, body = pedir(http.MethodGet, "/archivo/datos/ejercicios/2026/iva.json", nil, "")
	if code != http.StatusOK || !strings.Contains(string(body), `"210.00"`) || !strings.Contains(string(body), `"105.00"`) {
		t.Fatalf("IVA de 2026 sin las cuotas de la importación: %d %s", code, body)
	}
	if code, body := pedir(http.MethodGet, "/archivo/cola", nil, ""); code != http.StatusOK {
		t.Fatalf("cola tras importar: %d %s", code, body)
	}
	fila, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: "datos/ejercicios/2026/lroe.json"})
	if err != nil {
		t.Fatalf("el libro derivado no se sincronizó con la base: %v", err)
	}
	if fila.Clase == "" {
		t.Fatal(fila)
	}
}

type registroSeguro struct {
	mu    sync.Mutex
	texto strings.Builder
}

func (r *registroSeguro) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.texto.Write(p)
}

func (r *registroSeguro) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.texto.String()
}
