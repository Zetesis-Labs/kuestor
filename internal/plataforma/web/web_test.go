package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	mp "mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/ivaborrador"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

// TestFlujoCompleto necesita KUESTOR_TEST_BD_URL y KUESTOR_TEST_S3_ENDPOINT (con KUESTOR_TEST_S3_CLAVE y
// KUESTOR_TEST_S3_SECRETO): sube una instancia mínima, entra con usuario y contraseña, materializa el árbol, sirve los
// ficheros byte a byte, rechaza lo que no toca y sincroniza una escritura del panel hacia la base.
func TestFlujoCompleto(t *testing.T) {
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
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: "prueba-web", Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"),
		Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	clave := bytes.Repeat([]byte{9}, 32)
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: clave}
	acc := &acceso.Servicio{BD: base}

	nif := "T" + uuid.NewString()[:8]
	obligado, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: nif, Nombre: "Prueba"})
	if err != nil {
		t.Fatal(err)
	}
	correo := "prueba-" + uuid.NewString()[:8] + "@ejemplo.test"
	user, err := acc.CrearUsuario(ctx, correo, "Prueba", "contraseña-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
		t.Fatal(err)
	}
	lector, _ := acc.CrearUsuario(ctx, "lector-"+correo, "Lector", "contraseña-de-prueba")
	base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: lector.ID, ObligadoID: obligado.ID, Rol: "lectura"})
	colaborador, err := acc.CrearUsuario(ctx, "colaborador-"+correo, "Colaborador", "contraseña-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: colaborador.ID, ObligadoID: obligado.ID, Rol: "colaborador"}); err != nil {
		t.Fatal(err)
	}

	origen := t.TempDir()
	write := func(ruta, content string) {
		path := filepath.Join(origen, filepath.FromSlash(ruta))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(content), 0o644)
	}
	indice := "{\n  \"version\": 1,\n  \"fuentes\": \"datos/fuentes.json\"\n}\n"
	write("datos/ejercicios/2026/iva.json", `{"ejercicio":2026,"trimestres":[{"trimestre":"3T","simulacion_303":{"modelo":"303","casillas":[{"casilla":"07","importe":"100.11"}]}}]}`)
	write("datos/indice.json", indice)
	write("datos/fuentes.json", `{"version":1,"fuentes":{"src-1":{"ruta":"datos/indice.json"},"src-2":{"ruta":"originales/bizkaia/a.pdf"}}}`)
	write("asistencia/fuentes.json", `{"version":1,"fuentes":{"tratamientos":{"ruta":"asistencia/tratamientos.json"}}}`)
	write("asistencia/tratamientos.json", `{"version":1,"criterio":"c","tratamientos":[]}`)
	write("originales/bizkaia/a.pdf", "%PDF-1.4 prueba")
	write("panel/dist/index.html", "<html>no debe subir</html>")
	if _, err := inst.Sincronizar(ctx, obligado.ID, origen); err != nil {
		t.Fatal(err)
	}
	if err := inst.GuardarSecreto(ctx, obligado.ID, instancia.SecretoHolded, []byte("clave-holded")); err != nil {
		t.Fatal(err)
	}

	trabajo := t.TempDir()
	regeneraciones := 0
	regenerar := func(raiz string) (int, error) {
		regeneraciones++
		destino := filepath.Join(raiz, "datos", "regenerado.json")
		contenido := fmt.Sprintf(`{"version":%d}`, regeneraciones)
		if regeneraciones > 2 {
			return 0, nil
		}
		return 1, os.WriteFile(destino, []byte(contenido), 0o644)
	}
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: trabajo, Panel: filepath.Join(origen, "panel", "dist"), Regenerar: regenerar}
	llamadasIVA := 0
	servidor.Ahora = func() time.Time { return time.Date(2026, 10, 15, 10, 0, 0, 0, time.UTC) }
	servidor.ClienteIVA = func(_ string, password string) (*http.Client, error) {
		if password != "certificado-prueba" {
			return nil, fmt.Errorf("contraseña incorrecta")
		}
		return &http.Client{Transport: transporteBorrador(func(r *http.Request) (*http.Response, error) {
			llamadasIVA++
			if r.Method == "POST" {
				saved, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: ivaborrador.Carpeta + "/303-2026-3T-2026-10-15/solicitud.json"})
				if err != nil {
					t.Fatal("intención no guardada en BD antes de red", err)
				}
				reader, err := almacen.Abrir(ctx, saved.ClaveObjeto)
				if err != nil {
					t.Fatal("intención no guardada en S3 antes de red", err)
				}
				data, err := io.ReadAll(reader)
				reader.Close()
				if err != nil || !strings.Contains(string(data), user.ID.String()) {
					t.Fatal("intención sin actor autenticado", err)
				}
			}
			body := `{"schema":"https://api.bizkaia.eus/IVA/v1/individual/borradores/esquemas/respuestaSolicitud","idSolicitudBorrador":312,"fechaHoraDisponibilidad":"2026-10-15T14:00:00"}`
			if r.Method == "GET" {
				data, err := os.ReadFile("../../nucleo/borradoriva/testdata/borrador-303-valido.json")
				if err != nil {
					return nil, err
				}
				body = strings.ReplaceAll(string(data), "12345678Z", nif)
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}, nil
	}

	regenerado := func() string {
		t.Helper()
		fichero, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: "datos/regenerado.json"})
		if err != nil {
			t.Fatalf("lo regenerado no llegó a la base: %v", err)
		}
		reader, err := almacen.Abrir(ctx, fichero.ClaveObjeto)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		data, _ := io.ReadAll(reader)
		return string(data)
	}
	ts := httptest.NewServer(servidor.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	cliente := &http.Client{Jar: jar}
	get := func(path string) (int, []byte) {
		resp, err := cliente.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, body
	}
	post := func(path, body string, panel bool) (int, []byte) {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if panel {
			req.Header.Set("X-Archivo-Panel", "1")
		}
		resp, err := cliente.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}

	if code, _ := get("/acceso/sesion"); code != http.StatusUnauthorized {
		t.Fatalf("sesión sin cookie: %d", code)
	}
	if code, _ := get("/archivo/datos/indice.json"); code != http.StatusUnauthorized {
		t.Fatalf("datos sin sesión: %d", code)
	}
	if code, _ := post("/acceso/entrar", `{"correo":"`+correo+`","contrasena":"mala"}`, true); code != http.StatusUnauthorized {
		t.Fatalf("contraseña mala: %d", code)
	}
	if code, _ := post("/acceso/entrar", `{"correo":"`+correo+`","contrasena":"contraseña-de-prueba"}`, false); code != http.StatusForbidden {
		t.Fatalf("entrar sin cabecera del panel: %d", code)
	}
	code, body := post("/acceso/entrar", `{"correo":"`+strings.ToUpper(correo)+`","contrasena":"contraseña-de-prueba"}`, true)
	if code != http.StatusOK {
		t.Fatalf("entrar: %d %s", code, body)
	}
	var estado struct {
		Usuario        struct{ Correo string } `json:"usuario"`
		Obligados      []struct{ Nif, Rol string }
		ObligadoActivo *string `json:"obligado_activo"`
	}
	json.Unmarshal(body, &estado)
	if estado.Usuario.Correo != correo || len(estado.Obligados) != 1 || estado.Obligados[0].Rol != "titular" || estado.ObligadoActivo == nil {
		t.Fatalf("estado: %s", body)
	}
	if code, body := get("/archivo/datos/indice.json"); code != http.StatusOK || string(body) != indice {
		t.Fatalf("índice: %d %q", code, body)
	}
	if regeneraciones != 1 || regenerado() != `{"version":1}` {
		t.Fatalf("al cargar el árbol se regenera datos/ y se sincroniza: %d", regeneraciones)
	}
	if code, body := get("/archivo/originales/bizkaia/a.pdf"); code != http.StatusOK || string(body) != "%PDF-1.4 prueba" {
		t.Fatalf("pdf: %d %q", code, body)
	}
	if code, _ := get("/archivo/panel/dist/index.html"); code != http.StatusNotFound {
		t.Fatalf("ruta no registrada: %d", code)
	}
	if code, body := get("/"); code != http.StatusOK || !strings.Contains(string(body), "no debe subir") {
		t.Fatalf("panel: %d", code)
	}
	if _, err := os.Stat(filepath.Join(trabajo, obligado.ID.String(), "panel")); err == nil {
		t.Fatal("panel/ se subió como parte de la instancia")
	}

	arbol := filepath.Join(trabajo, obligado.ID.String())
	cambiado := `{"version":1,"criterio":"c","tratamientos":[{"objeto":"aviso","clave":"2026|3T|x","estado":"aceptada","nota":"prueba","huella":"h","actualizado_el":"2026-10-22","historial":[]}]}`
	if err := os.WriteFile(filepath.Join(arbol, "asistencia", "tratamientos.json"), []byte(cambiado), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, body = post("/archivo/tratar", `{"objeto":"aviso","clave":"2026|3T|x","estado":"aceptada"}`, true); code != http.StatusNotFound {
		t.Fatalf("tratar fuera de la cola debería dar 404: %d %s", code, body)
	}
	tratamientos, err := base.Consultas.ListarTratamientos(ctx, obligado.ID)
	if err != nil || len(tratamientos) != 1 || tratamientos[0].Clave != "2026|3T|x" {
		t.Fatalf("tratamiento no proyectado: %+v %v", tratamientos, err)
	}
	fichero, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: "asistencia/tratamientos.json"})
	if err != nil {
		t.Fatal(err)
	}
	reader, err := almacen.Abrir(ctx, fichero.ClaveObjeto)
	if err != nil {
		t.Fatal(err)
	}
	subido, _ := io.ReadAll(reader)
	reader.Close()
	if !strings.Contains(string(subido), "2026|3T|x") {
		t.Fatalf("el almacén no tiene el tratamiento: %s", subido)
	}

	otro := t.TempDir()
	if _, err := inst.Materializar(ctx, obligado.ID, otro); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(otro, "asistencia", "tratamientos.json")); !bytes.Equal(data, subido) {
		t.Fatal("materializar en otro árbol no devuelve lo sincronizado")
	}
	secretos, err := inst.MaterializarSecretos(ctx, obligado.ID, otro)
	if err != nil || secretos.ClaveHolded != "clave-holded" {
		t.Fatalf("secretos: %+v %v", secretos, err)
	}

	var multipart bytes.Buffer
	writer := multipartWriter(&multipart, "originales/bizkaia/", "nuevo.pdf", "%PDF-1.4 subido")
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/ficheros/subir", &multipart)
	req.Header.Set("Content-Type", writer)
	req.Header.Set("X-Archivo-Panel", "1")
	resp, err := cliente.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	uploaded, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(uploaded), `"ruta":"originales/bizkaia/nuevo.pdf"`) {
		t.Fatalf("subir: %d %s", resp.StatusCode, uploaded)
	}
	get("/archivo/datos/indice.json")
	if data, err := os.ReadFile(filepath.Join(arbol, "originales", "bizkaia", "nuevo.pdf")); err != nil || string(data) != "%PDF-1.4 subido" {
		t.Fatalf("el árbol no recogió la subida: %v %q", err, data)
	}
	if regeneraciones != 2 || regenerado() != `{"version":2}` {
		t.Fatalf("un cambio desde fuera vuelve a regenerar datos/: %d", regeneraciones)
	}
	get("/archivo/datos/indice.json")
	if regeneraciones != 2 {
		t.Fatalf("sin cambios en la base no se regenera otra vez: %d", regeneraciones)
	}
	multipart.Reset()
	writer = multipartWriter(&multipart, "panel/dist/", "malo.html", "x")
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/ficheros/subir", &multipart)
	req.Header.Set("Content-Type", writer)
	req.Header.Set("X-Archivo-Panel", "1")
	if resp, err := cliente.Do(req); err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("subir fuera de la instancia: %v %d", err, resp.StatusCode)
	}

	t.Run("borrador se conserva en BD y S3 y se recupera sin red", func(t *testing.T) {
		input := `{"modelo":"303","ejercicio":"2026","periodo":"3T","contrasena":"certificado-prueba"}`
		if code, body := post("/archivo/iva/borrador/solicitar", input, true); code != 200 {
			t.Fatalf("solicitar: %d %s", code, body)
		}
		input = `{"modelo":"303","ejercicio":"2026","periodo":"3T","contrasena":"certificado-prueba","id_solicitud":"312"}`
		code, body := post("/archivo/iva/borrador/recoger", input, true)
		if code != 200 {
			t.Fatalf("recoger: %d %s", code, body)
		}
		var state ivaborrador.Estado
		if err := json.Unmarshal(body, &state); err != nil || state.Estado != "recogido" {
			t.Fatalf("estado: %s %v", body, err)
		}
		ruta := ivaborrador.Carpeta + "/" + state.CarpetaLocal + "/" + state.Original
		file, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: ruta})
		if err != nil {
			t.Fatal(err)
		}
		reader, err := almacen.Abrir(ctx, file.ClaveObjeto)
		if err != nil {
			t.Fatal(err)
		}
		stored, err := io.ReadAll(reader)
		reader.Close()
		if err != nil || !strings.Contains(string(stored), nif) {
			t.Fatal("original no conservado en S3", err)
		}
		restored := t.TempDir()
		if _, err := inst.Materializar(ctx, obligado.ID, restored); err != nil {
			t.Fatal(err)
		}
		recovered, err := ivaborrador.Leer(restored, borradoriva.Periodo{Modelo: "303", Ejercicio: "2026", Periodo: "3T"})
		if err != nil || recovered.Estado != "recogido" || llamadasIVA != 2 {
			t.Fatal("restauración sin red", recovered, err, llamadasIVA)
		}
		original, err := ivaborrador.Original(restored, state.CarpetaLocal)
		if err != nil || !bytes.Equal(original, stored) {
			t.Fatal("original restaurado", err)
		}
	})
	if code, _ := post("/acceso/salir", "", true); code != http.StatusNoContent {
		t.Fatalf("salir: %d", code)
	}
	if code, _ := get("/acceso/sesion"); code != http.StatusUnauthorized {
		t.Fatalf("sesión tras salir: %d", code)
	}
	if code, _ := post("/acceso/entrar", `{"correo":"lector-`+correo+`","contrasena":"contraseña-de-prueba"}`, true); code != http.StatusOK {
		t.Fatalf("entrar lector: %d", code)
	}
	if code, _ := get("/archivo/datos/indice.json"); code != http.StatusOK {
		t.Fatalf("lector lee: %d", code)
	}
	for _, accion := range []string{"solicitar", "recoger", "resolver"} {
		if code, _ := post("/archivo/iva/borrador/"+accion, `{"modelo":"303","ejercicio":"2026","periodo":"3T"}`, true); code != 403 {
			t.Fatalf("lector %s: %d", accion, code)
		}
	}
	if code, _ := get("/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=3T"); code != 200 {
		t.Fatal("lector no puede consultar borrador guardado", code)
	}
	if code, _ := post("/archivo/tratar", `{"objeto":"aviso","clave":"y","estado":"aceptada"}`, true); code != http.StatusForbidden {
		t.Fatalf("lector escribe: %d", code)
	}
	if code, _ := post("/acceso/salir", "", true); code != http.StatusNoContent {
		t.Fatal(code)
	}
	if code, _ := post("/acceso/entrar", `{"correo":"colaborador-`+correo+`","contrasena":"contraseña-de-prueba"}`, true); code != http.StatusOK {
		t.Fatal(code)
	}
	for _, accion := range []string{"solicitar", "recoger", "resolver"} {
		if code, _ := post("/archivo/iva/borrador/"+accion, `{"modelo":"303","ejercicio":"2026","periodo":"3T"}`, true); code != 403 {
			t.Fatalf("colaborador %s: %d", accion, code)
		}
	}
	if llamadasIVA != 2 {
		t.Fatal("un rol no titular contactó con el servicio", llamadasIVA)
	}
}

func multipartWriter(buffer *bytes.Buffer, destino, nombre, contenido string) string {
	writer := mp.NewWriter(buffer)
	writer.WriteField("destino", destino)
	part, _ := writer.CreateFormFile("fichero", nombre)
	part.Write([]byte(contenido))
	writer.Close()
	return writer.FormDataContentType()
}

type transporteBorrador func(*http.Request) (*http.Response, error)

func (f transporteBorrador) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
