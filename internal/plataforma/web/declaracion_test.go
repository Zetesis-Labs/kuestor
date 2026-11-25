package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

func TestExpedienteDeclaracionRolesYPersistencia(t *testing.T) {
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
	if err = base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: "prueba-web", Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"), Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = almacen.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{9}, 32)}
	acc := &acceso.Servicio{BD: base}
	nif := "T" + uuid.NewString()[:8]
	obligado, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: nif, Nombre: "Prueba declaración"})
	if err != nil {
		t.Fatal(err)
	}
	correos := map[string]string{}
	for _, rol := range []string{"lectura", "colaborador", "titular"} {
		correo := rol + "-declaracion-" + uuid.NewString()[:8] + "@ejemplo.test"
		usuario, err := acc.CrearUsuario(ctx, correo, rol, "contraseña-de-prueba")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: usuario.ID, ObligadoID: obligado.ID, Rol: rol}); err != nil {
			t.Fatal(err)
		}
		correos[rol] = correo
	}

	clave := expedientes.ClaveDeclaracion{NIF: nif, Modelo: "303", Ejercicio: 2026, Periodo: "3T"}
	origen := t.TempDir()
	iva := `{"ejercicio":2026,"trimestres":[{"trimestre":"3T","simulacion_303":{"modelo":"303","casillas":[{"casilla":"36","importe":"123.45"}],"avisos":[]}}]}`
	rutaIVA := filepath.Join(origen, "datos", "ejercicios", "2026", "iva.json")
	if err = os.MkdirAll(filepath.Dir(rutaIVA), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(rutaIVA, []byte(iva), 0600); err != nil {
		t.Fatal(err)
	}

	instantanea := expedientes.Instantanea{Cifras: map[string]string{"36": "123.45"}, Fuentes: []expedientes.DocumentoDeclaracion{}, CalculoOriginal: json.RawMessage(`{"modelo":"303"}`), Advertencias: []string{}}
	vigente, err := expedientes.PrepararVersion(clave, instantanea, "2026-10-24T09:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = archivo.GuardarVersion(origen, vigente); err != nil {
		t.Fatal(err)
	}
	contenido := []byte("%PDF-1.4\nfixture sintético de prueba\n")
	doc, err := archivo.GuardarDocumento(origen, clave, vigente.ID, "justificante", "presentacion.pdf", contenido, nil)
	if err != nil {
		t.Fatal(err)
	}
	observado := expedientes.DatosDeclaracion{NIF: nif, Modelo: "303", Ejercicio: 2026, Periodo: "3T", Registro: "REG123", FechaPresentacion: "2026-10-24 10:00:00", Cifras: map[string]string{"36": "123.45"}, Bloqueos: []string{}}
	d := doc.Documento
	d.Observado = &observado
	if _, err = archivo.Registrar(origen, clave, vigente.ID, expedientes.HechoDeclaracion{Tipo: "presentacion", VersionID: vigente.ID, Momento: "2026-10-24T10:00:00Z", Actor: "titular", Declaracion: &d, Justificante: &d}); err != nil {
		t.Fatal(err)
	}
	if _, err = inst.Sincronizar(ctx, obligado.ID, origen); err != nil {
		t.Fatal(err)
	}

	trabajo := t.TempDir()
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: trabajo, Regenerar: func(string) (int, error) { return 0, nil }}
	paso := 0
	servidor.Ahora = func() time.Time { paso++; return time.Date(2026, 10, 25, 9, paso, 0, 0, time.UTC) }
	ts := httptest.NewServer(servidor.Handler())
	defer ts.Close()
	clientes := map[string]*http.Client{}
	for rol, correo := range correos {
		jar, _ := cookiejar.New(nil)
		cliente := &http.Client{Jar: jar}
		clientes[rol] = cliente
		code, body := pedirDeclaracion(t, cliente, ts.URL, "/acceso/entrar", "POST", []byte(fmt.Sprintf(`{"correo":%q,"contrasena":"contraseña-de-prueba"}`, correo)), "application/json")
		if code != 200 {
			t.Fatalf("entrar %s: %d %s", rol, code, body)
		}
	}

	for _, rol := range []string{"colaborador", "titular"} {
		for _, destino := range []string{
			"originales/declaraciones/303-2026-3T/versiones/inyeccion-" + rol + "/version.json",
			"originales/declaraciones/303-2026-3T/versiones/" + vigente.ID + "/hecho-inyeccion-" + rol + ".json",
			"originales/../originales/declaraciones/303-2026-3T/versiones/normalizada-" + rol + "/version.json",
		} {
			var cuerpo bytes.Buffer
			tipo := multipartWriter(&cuerpo, destino, path.Base(destino), `{"actor":"titular","tipo":"presentacion","contraste":{"verificado":true}}`)
			code, body := pedirDeclaracion(t, clientes[rol], ts.URL, "/ficheros/subir", "POST", cuerpo.Bytes(), tipo)
			if code != http.StatusForbidden {
				t.Fatalf("%s inyecta %s: %d %s", rol, destino, code, body)
			}
			normalizada := path.Clean(destino)
			if _, err := os.Stat(filepath.Join(trabajo, obligado.ID.String(), filepath.FromSlash(normalizada))); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("subida rechazada dejó fichero %s: %v", normalizada, err)
			}
			if _, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: normalizada}); !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("subida rechazada dejó registro %s: %v", normalizada, err)
			}
		}
	}
	baseRuta := "/archivo/expedientes/"
	consulta := "?modelo=303&ejercicio=2026&periodo=3T"
	code, body := pedirDeclaracion(t, clientes["colaborador"], ts.URL, baseRuta+"detalle"+consulta, "GET", nil, "")
	if code != 200 {
		t.Fatalf("detalle: %d %s", code, body)
	}
	var detalle archivo.Detalle
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if detalle.VigenteID != vigente.ID || detalle.HuellaActual == "" || len(detalle.Versiones) != 1 {
		t.Fatalf("sin versión vigente ni cálculo: %s", body)
	}
	peticion := fmt.Sprintf(`{"modelo":"303","ejercicio":2026,"periodo":"3T","huella_actual":%q,"corrige_version_id":%q,"requiere_resolucion":true}`, detalle.HuellaActual, vigente.ID)
	if code, _ = pedirDeclaracion(t, clientes["lectura"], ts.URL, baseRuta+"preparar", "POST", []byte(peticion), "application/json"); code != 403 {
		t.Fatalf("lectura preparó: %d", code)
	}
	code, body = pedirDeclaracion(t, clientes["colaborador"], ts.URL, baseRuta+"preparar", "POST", []byte(peticion), "application/json")
	if code != 200 {
		t.Fatalf("colaborador prepara: %d %s", code, body)
	}
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if len(detalle.Versiones) != 2 || detalle.VigenteID != vigente.ID {
		t.Fatalf("corrección alteró vigencia: %s", body)
	}
	correccion := detalle.Versiones[1].Version.ID

	var formulario bytes.Buffer
	writer := multipart.NewWriter(&formulario)
	for k, v := range map[string]string{"modelo": "303", "ejercicio": "2026", "periodo": "3T", "version_id": correccion, "clase": "justificante"} {
		if err = writer.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	parte, err := writer.CreateFormFile("fichero", "justificante.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parte.Write(contenido); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	if code, _ = pedirDeclaracion(t, clientes["lectura"], ts.URL, baseRuta+"documento", "POST", formulario.Bytes(), writer.FormDataContentType()); code != 403 {
		t.Fatalf("lectura subió PDF: %d", code)
	}
	code, body = pedirDeclaracion(t, clientes["colaborador"], ts.URL, baseRuta+"documento", "POST", formulario.Bytes(), writer.FormDataContentType())
	if code != 200 {
		t.Fatalf("colaborador sube PDF: %d %s", code, body)
	}
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if len(detalle.Versiones[1].Documentos) != 1 {
		t.Fatalf("falta PDF: %s", body)
	}
	identificador := detalle.Versiones[1].Documentos[0].ID
	acciones := map[string]string{
		"presentacion":   fmt.Sprintf(`{"modelo":"303","ejercicio":2026,"periodo":"3T","version_id":%q,"declaracion_id":%q,"justificante_id":%q}`, correccion, identificador, identificador),
		"pago":           fmt.Sprintf(`{"modelo":"303","ejercicio":2026,"periodo":"3T","version_id":%q,"estado":"pagado","importe":"123.45","fecha":"2026-10-25"}`, correccion),
		"resolucion":     fmt.Sprintf(`{"modelo":"303","ejercicio":2026,"periodo":"3T","version_id":%q,"resultado":"aceptada","documento_id":%q}`, correccion, identificador),
		"decidir":        `{"modelo":"303","ejercicio":2026,"periodo":"3T","estado":"cerrado","nota":"prueba"}`,
		"decidir-bloque": `{"expedientes":[{"modelo":"303","ejercicio":2026,"periodo":"3T"}],"estado":"cerrado","nota":"prueba"}`,
	}
	for accion, payload := range acciones {
		if code, _ = pedirDeclaracion(t, clientes["colaborador"], ts.URL, baseRuta+accion, "POST", []byte(payload), "application/json"); code != 403 {
			t.Fatalf("colaborador %s: %d", accion, code)
		}
	}
	code, body = pedirDeclaracion(t, clientes["titular"], ts.URL, baseRuta+"presentacion", "POST", []byte(acciones["presentacion"]), "application/json")
	if code != 200 {
		t.Fatalf("titular contrasta: %d %s", code, body)
	}
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if detalle.Versiones[1].Estado.Estado != "presentado_pendiente" || detalle.VigenteID != vigente.ID {
		t.Fatalf("PDF sin datos no debe verificar ni cambiar vigencia: %s", body)
	}
	code, body = pedirDeclaracion(t, clientes["titular"], ts.URL, baseRuta+"pago", "POST", []byte(acciones["pago"]), "application/json")
	if code != 200 {
		t.Fatalf("titular paga: %d %s", code, body)
	}
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if detalle.Versiones[1].Estado.Pago.Estado != "pagado" || detalle.VigenteID != vigente.ID {
		t.Fatalf("pago cambió presentación: %s", body)
	}
	formulario.Reset()
	writer = multipart.NewWriter(&formulario)
	for k, v := range map[string]string{"modelo": "303", "ejercicio": "2026", "periodo": "3T", "version_id": correccion, "clase": "resolucion"} {
		if err = writer.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	parte, err = writer.CreateFormFile("fichero", "resolucion.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parte.Write(contenido); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	code, body = pedirDeclaracion(t, clientes["titular"], ts.URL, baseRuta+"documento", "POST", formulario.Bytes(), writer.FormDataContentType())
	if code != 200 {
		t.Fatalf("titular sube resolución: %d %s", code, body)
	}
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if len(detalle.Versiones[1].Documentos) != 2 {
		t.Fatalf("falta resolución: %s", body)
	}
	resolucionID := ""
	for _, doc := range detalle.Versiones[1].Documentos {
		if doc.Documento.Clase == "resolucion" {
			resolucionID = doc.ID
		}
	}
	if resolucionID == "" {
		t.Fatal("falta identificador de resolución")
	}
	peticionResolucion := fmt.Sprintf(`{"modelo":"303","ejercicio":2026,"periodo":"3T","version_id":%q,"resultado":"aceptada","documento_id":%q}`, correccion, resolucionID)
	code, body = pedirDeclaracion(t, clientes["titular"], ts.URL, baseRuta+"resolucion", "POST", []byte(peticionResolucion), "application/json")
	if code != 200 {
		t.Fatalf("titular registra resolución: %d %s", code, body)
	}
	if err = json.Unmarshal(body, &detalle); err != nil {
		t.Fatal(err)
	}
	if detalle.Versiones[1].Estado.Resolucion == nil || detalle.Versiones[1].Estado.Resolucion.Resultado != "aceptada" || detalle.VigenteID != vigente.ID {
		t.Fatalf("resolución sin presentación verificada cambió vigencia: %s", body)
	}

	verificar := func(ruta string, esperado []byte) {
		t.Helper()
		fichero, err := base.Consultas.FicheroPorRuta(ctx, consultas.FicheroPorRutaParams{ObligadoID: obligado.ID, Ruta: ruta})
		if err != nil {
			t.Fatalf("falta en BD %s: %v", ruta, err)
		}
		reader, err := almacen.Abrir(ctx, fichero.ClaveObjeto)
		if err != nil {
			t.Fatal(err)
		}
		guardado, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(guardado, esperado) {
			t.Fatalf("S3 difiere para %s", ruta)
		}
		restaurado := t.TempDir()
		if _, err = inst.Materializar(ctx, obligado.ID, restaurado); err != nil {
			t.Fatal(err)
		}
		leido, err := os.ReadFile(filepath.Join(restaurado, filepath.FromSlash(ruta)))
		if err != nil || !bytes.Equal(leido, esperado) {
			t.Fatalf("rematerialización difiere %s: %v", ruta, err)
		}
	}
	baseVersion := filepath.ToSlash(filepath.Join(archivo.Carpeta, "303-2026-3T", "versiones", correccion))
	verificar(baseVersion+"/version.json", debeLeerDeclaracion(t, filepath.Join(trabajo, obligado.ID.String(), filepath.FromSlash(baseVersion), "version.json")))
	for _, documento := range detalle.Versiones[1].Documentos {
		verificar(documento.Documento.Ruta, contenido)
	}
	for _, hecho := range detalle.Versiones[1].Hechos {
		ruta := baseVersion + "/hecho-" + hecho.ID + ".json"
		verificar(ruta, debeLeerDeclaracion(t, filepath.Join(trabajo, obligado.ID.String(), filepath.FromSlash(ruta))))
	}
	if len(detalle.Versiones[1].Hechos) < 3 {
		t.Fatalf("faltan hechos de presentación, pago y resolución: %+v", detalle.Versiones[1].Hechos)
	}
}

func pedirDeclaracion(t *testing.T, cliente *http.Client, base, ruta, metodo string, cuerpo []byte, tipo string) (int, []byte) {
	t.Helper()
	peticion, err := http.NewRequest(metodo, base+ruta, bytes.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	if metodo == "POST" {
		peticion.Header.Set("X-Archivo-Panel", "1")
		peticion.Header.Set("Content-Type", tipo)
	}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	data, err := io.ReadAll(respuesta.Body)
	if err != nil {
		t.Fatal(err)
	}
	return respuesta.StatusCode, data
}

func debeLeerDeclaracion(t *testing.T, ruta string) []byte {
	t.Helper()
	data, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
