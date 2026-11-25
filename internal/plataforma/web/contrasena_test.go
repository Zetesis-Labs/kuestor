package web

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"io"
	"log"
	"math/big"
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
	"software.sslmate.com/src/go-pkcs12"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

func certificadoDePrueba(t *testing.T, contrasena string) []byte {
	t.Helper()
	clave, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ahora := time.Now()
	plantilla := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: ahora.AddDate(-1, 0, 0), NotAfter: ahora.AddDate(1, 0, 0),
		Subject: pkix.Name{CommonName: "ARRIOLA LEJARDI ANE - 79732487C", SerialNumber: "IDCES-79732487C",
			ExtraNames: []pkix.AttributeTypeAndValue{{Type: asn1.ObjectIdentifier{2, 5, 4, 42}, Value: "ANE"},
				{Type: asn1.ObjectIdentifier{2, 5, 4, 4}, Value: "ARRIOLA LEJARDI"}}},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	hoja, _ := x509.ParseCertificate(der)
	datos, err := pkcs12.Modern.Encode(clave, hoja, nil, contrasena)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// TestContrasenaGuardadaDelCertificado necesita KUESTOR_TEST_BD_URL y KUESTOR_TEST_S3_ENDPOINT: el titular guarda la
// contraseña del certificado, las operaciones que la piden la toman de la base cuando no se teclea, por MCP nunca
// vale la que llegue en el cuerpo, y no aparece en claro en la base, en el árbol ni en el registro (ADR 0017).
func TestContrasenaGuardadaDelCertificado(t *testing.T) {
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
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: "prueba-contrasena", Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"),
		Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{3}, 32)}
	acc := &acceso.Servicio{BD: base}
	obligado, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "T" + uuid.NewString()[:8], Nombre: "Obligada", Apellido1: "Guardada"})
	if err != nil {
		t.Fatal(err)
	}
	const buena = "contraseña-del-certificado-7Q"
	var mu sync.Mutex
	var recibidas []string
	registro := &registroSeguro{}
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: t.TempDir(), Panel: t.TempDir(), Registro: log.New(registro, "", 0),
		ConectarLROE: func(_, contrasena, _ string) (lroeapi.Envio, error) {
			mu.Lock()
			recibidas = append(recibidas, contrasena)
			mu.Unlock()
			return nil, fmt.Errorf("conexión simulada")
		}}
	ts := httptest.NewServer(servidor.Handler())
	defer ts.Close()

	entrar := func(rol string) (*http.Client, *acceso.Estado) {
		correo := rol + "-" + uuid.NewString()[:8] + "@ejemplo.test"
		user, err := acc.CrearUsuario(ctx, correo, rol, "contraseña-de-prueba")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: rol}); err != nil {
			t.Fatal(err)
		}
		jar, _ := cookiejar.New(nil)
		cliente := &http.Client{Jar: jar}
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/acceso/entrar", strings.NewReader(`{"correo":"`+correo+`","contrasena":"contraseña-de-prueba"}`))
		req.Header.Set("X-Archivo-Panel", "1")
		resp, err := cliente.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("entrar como %s: %v %v", rol, resp, err)
		}
		resp.Body.Close()
		return cliente, &acceso.Estado{Usuario: acceso.Usuario{ID: user.ID, Correo: correo}, Obligados: []acceso.Obligado{{ID: obligado.ID, Rol: rol}}}
	}
	pedir := func(cliente *http.Client, metodo, ruta string, cuerpo io.Reader, tipo string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(metodo, ts.URL+ruta, cuerpo)
		req.Header.Set("X-Archivo-Panel", "1")
		if tipo != "" {
			req.Header.Set("Content-Type", tipo)
		}
		resp, err := cliente.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	json := func(cliente *http.Client, metodo, ruta, cuerpo string) (int, string) {
		t.Helper()
		return pedir(cliente, metodo, ruta, strings.NewReader(cuerpo), "application/json")
	}
	subirCertificado := func(cliente *http.Client) {
		t.Helper()
		var formulario bytes.Buffer
		escritor := multipart.NewWriter(&formulario)
		parte, _ := escritor.CreateFormFile("archivo", "certificado.p12")
		parte.Write(certificadoDePrueba(t, buena))
		escritor.WriteField("contrasena", buena)
		escritor.Close()
		if code, body := pedir(cliente, http.MethodPost, "/archivo/lroe/certificado", &formulario, escritor.FormDataContentType()); code != http.StatusOK {
			t.Fatalf("subir el certificado: %d %s", code, body)
		}
	}
	ultima := func() string {
		mu.Lock()
		defer mu.Unlock()
		if len(recibidas) == 0 {
			return ""
		}
		return recibidas[len(recibidas)-1]
	}

	titular, estadoTitular := entrar("titular")
	colaborador, _ := entrar("colaborador")

	if code, body := json(titular, http.MethodPost, rutaContrasena, `{"contrasena":"`+buena+`"}`); code != http.StatusConflict {
		t.Errorf("guardar sin certificado: %d %s", code, body)
	}
	subirCertificado(titular)
	if code, body := json(titular, http.MethodGet, rutaContrasena, ""); code != http.StatusOK || !strings.Contains(body, `"guardada":false`) {
		t.Fatalf("sin guardar: %d %s", code, body)
	}
	if code, body := json(colaborador, http.MethodPost, rutaContrasena, `{"contrasena":"`+buena+`"}`); code != http.StatusForbidden {
		t.Errorf("un colaborador guardó la contraseña: %d %s", code, body)
	}
	if code, body := json(titular, http.MethodPost, rutaContrasena, `{"contrasena":"otra"}`); code != http.StatusBadRequest || !strings.Contains(body, "no abre el certificado") {
		t.Errorf("guardar una contraseña que no abre el certificado: %d %s", code, body)
	}
	if code, body := json(titular, http.MethodPost, "/archivo/lroe/sincronizar", `{"contrasena":""}`); code == http.StatusOK || ultima() != "" {
		t.Errorf("sincronizar sin contraseña ni guardada: %d %s (%q)", code, body, ultima())
	}
	if code, body := json(titular, http.MethodPost, rutaContrasena, `{"contrasena":"`+buena+`"}`); code != http.StatusOK || !strings.Contains(body, `"guardada":true`) || strings.Contains(body, buena) {
		t.Fatalf("guardar: %d %s", code, body)
	}
	if code, body := json(colaborador, http.MethodGet, rutaContrasena, ""); code != http.StatusOK || !strings.Contains(body, `"guardada":true`) || strings.Contains(body, buena) {
		t.Errorf("consultar: %d %s", code, body)
	}
	fila, err := base.Consultas.SecretoPorClase(ctx, consultas.SecretoPorClaseParams{ObligadoID: obligado.ID, Clase: instancia.SecretoContrasena})
	if err != nil || bytes.Contains(fila.Cifrado, []byte(buena)) {
		t.Fatalf("la contraseña no está cifrada en la base: %v", err)
	}
	filepath.WalkDir(filepath.Join(servidor.Trabajo, obligado.ID.String()), func(ruta string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if datos, _ := os.ReadFile(ruta); bytes.Contains(datos, []byte(buena)) {
				t.Errorf("la contraseña está en el árbol de trabajo: %s", ruta)
			}
		}
		return nil
	})

	json(titular, http.MethodPost, "/archivo/lroe/sincronizar", `{"contrasena":""}`)
	if ultima() != buena {
		t.Errorf("sincronizar sin teclearla no usó la guardada: %q", ultima())
	}
	json(colaborador, http.MethodPost, "/archivo/lroe/sincronizar", `{}`)
	if ultima() != buena {
		t.Errorf("un colaborador no pudo consultar con la guardada: %q", ultima())
	}
	json(titular, http.MethodPost, "/archivo/lroe/sincronizar", `{"contrasena":"tecleada"}`)
	if ultima() != "tecleada" {
		t.Errorf("la tecleada en el panel no se respetó: %q", ultima())
	}
	agente := contextoMCP{servidor: servidor, estado: estadoTitular, origen: "mcp lroe_sincronizar de " + estadoTitular.Usuario.Correo}
	agente.llamar(ctx, obligado.ID, llamada{metodo: http.MethodPost, ruta: "/archivo/lroe/sincronizar", cuerpo: []byte(`{"contrasena":"inyectada"}`)})
	if ultima() != buena {
		t.Errorf("por MCP se aceptó la contraseña del cuerpo: %q", ultima())
	}
	if r := agente.llamar(ctx, obligado.ID, llamada{metodo: http.MethodPost, ruta: "/archivo/lroe/enviar", cuerpo: []byte(`{"carpeta":"originales/lroe/envios/x","pruebas":false}`)}); r.estado != http.StatusForbidden {
		t.Errorf("envío real por MCP con contraseña guardada: %d %s", r.estado, r.cuerpo)
	}
	if r := agente.llamar(ctx, obligado.ID, llamada{metodo: http.MethodDelete, ruta: rutaContrasena}); r.estado != http.StatusForbidden {
		t.Errorf("borrar la contraseña por MCP: %d", r.estado)
	}

	lineas := registro.String()
	if strings.Contains(lineas, buena) || strings.Contains(lineas, "tecleada") || strings.Contains(lineas, "inyectada") {
		t.Error("el registro recoge una contraseña")
	}
	if !strings.Contains(lineas, "usada por mcp lroe_sincronizar de "+estadoTitular.Usuario.Correo+" para /archivo/lroe/sincronizar") {
		t.Errorf("el uso de la contraseña guardada no quedó en el registro:\n%s", lineas)
	}

	subirCertificado(titular)
	if code, body := json(titular, http.MethodGet, rutaContrasena, ""); code != http.StatusOK || !strings.Contains(body, `"guardada":false`) {
		t.Errorf("cambiar el certificado no retiró la contraseña guardada: %d %s", code, body)
	}
	json(titular, http.MethodPost, rutaContrasena, `{"contrasena":"`+buena+`"}`)
	if code, body := json(colaborador, http.MethodDelete, rutaContrasena, ""); code != http.StatusForbidden {
		t.Errorf("un colaborador borró la contraseña: %d %s", code, body)
	}
	if code, body := json(titular, http.MethodDelete, rutaContrasena, ""); code != http.StatusOK || !strings.Contains(body, `"guardada":false`) {
		t.Errorf("borrar: %d %s", code, body)
	}
}
