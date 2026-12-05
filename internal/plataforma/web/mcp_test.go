package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

type conPortador struct{ token string }

func (c conPortador) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

func textoDe(t *testing.T, resultado *mcp.CallToolResult) string {
	t.Helper()
	if len(resultado.Content) != 1 {
		t.Fatalf("contenido inesperado: %v", resultado.Content)
	}
	contenido, ok := resultado.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("el contenido no es texto: %T", resultado.Content[0])
	}
	return contenido.Text
}

// TestAccesoPorMCP necesita KUESTOR_TEST_BD_URL y KUESTOR_TEST_S3_ENDPOINT: un agente entra con el token de un titular
// y recorre una factura recibida de principio a fin (subir el PDF por una dirección de un solo uso, guardar el
// borrador), un lector ve solo las consultas, y por MCP no hay envío real ni contraseña como argumento (ADR 0018).
func TestAccesoPorMCP(t *testing.T) {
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
	almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: "prueba-mcp", Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"),
		Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	idp := nuevoProveedorFalso(t)
	inst := &instancia.Servicio{BD: base, Objetos: almacen, ClaveSecretos: bytes.Repeat([]byte{5}, 32)}
	acc := &acceso.Servicio{BD: base, Portador: &acceso.Portador{Emisor: idp.URL, Audiencia: "kuestor-mcp", Solicitantes: []string{"pasarela"}}}

	obligado, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "T" + uuid.NewString()[:8], Nombre: "Obligada", Apellido1: "Agente"})
	if err != nil {
		t.Fatal(err)
	}
	alta := func(rol string) (string, string) {
		correo := rol + "-" + uuid.NewString()[:8] + "@ejemplo.test"
		user, err := acc.CrearUsuario(ctx, correo, rol, "contraseña-de-prueba")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: rol}); err != nil {
			t.Fatal(err)
		}
		return correo, uuid.NewString()
	}
	correoTitular, sujetoTitular := alta("titular")
	correoLector, sujetoLector := alta("lectura")

	registro := &registroSeguro{}
	servidor := &Servidor{Acceso: acc, Instancia: inst, Trabajo: t.TempDir(), Panel: t.TempDir(), Registro: log.New(registro, "", 0)}
	ts := httptest.NewServer(servidor.Handler())
	defer ts.Close()
	servidor.URLPublica = ts.URL

	token := func(sujeto, correo string, cambios map[string]any) string {
		ahora := time.Now()
		claims := map[string]any{"iss": idp.URL, "aud": "kuestor-mcp", "sub": sujeto, "azp": "pasarela", "typ": "Bearer",
			"iat": ahora.Unix(), "exp": ahora.Add(5 * time.Minute).Unix(), "email": correo, "email_verified": true}
		for nombre, valor := range cambios {
			claims[nombre] = valor
		}
		return idp.firmar(claims)
	}
	estadoCon := func(portador string) int {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if portador != "" {
			req.Header.Set("Authorization", "Bearer "+portador)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	for caso, portador := range map[string]string{
		"sin token":               "",
		"token de otra audiencia": token(sujetoTitular, correoTitular, map[string]any{"aud": "otro-servicio"}),
		"dos audiencias":          token(sujetoTitular, correoTitular, map[string]any{"aud": []string{"kuestor-mcp", "otro-servicio"}}),
		"otro solicitante":        token(sujetoTitular, correoTitular, map[string]any{"azp": "cliente-cualquiera"}),
		"token de identidad":      token(sujetoTitular, correoTitular, map[string]any{"typ": "ID"}),
		"caducado":                token(sujetoTitular, correoTitular, map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}),
		"correo sin verificar":    token(uuid.NewString(), correoTitular, map[string]any{"email_verified": false}),
		"persona sin usuario":     token(uuid.NewString(), "nadie-"+correoTitular, nil),
	} {
		if code := estadoCon(portador); code != http.StatusUnauthorized {
			t.Errorf("%s: %d, se esperaba 401", caso, code)
		}
	}

	conectar := func(sujeto, correo string) *mcp.ClientSession {
		t.Helper()
		cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
		if err := skills.AddMethods(cliente); err != nil {
			t.Fatal(err)
		}
		sesion, err := cliente.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp", DisableStandaloneSSE: true,
			HTTPClient: &http.Client{Transport: conPortador{token(sujeto, correo, nil)}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { sesion.Close() })
		return sesion
	}
	nombres := func(sesion *mcp.ClientSession) map[string]*mcp.Tool {
		t.Helper()
		lista, err := sesion.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		salida := map[string]*mcp.Tool{}
		for _, tool := range lista.Tools {
			salida[tool.Name] = tool
		}
		return salida
	}
	manualesDe := func(sesion *mcp.ClientSession) []string {
		t.Helper()
		salida := []string{}
		for skill, err := range skills.List(ctx, sesion, nil, nil) {
			if err != nil {
				t.Fatal(err)
			}
			pedida, err := skills.Get(ctx, sesion, &skills.GetSkillParams{URI: skill.URI})
			if err != nil {
				t.Fatalf("skills/get %s: %v", skill.URI, err)
			}
			recursos, ok := pedida.Skill.Resources.List()
			if !ok || len(recursos) == 0 {
				t.Fatalf("%s sin manifiesto", skill.URI)
			}
			for _, recurso := range recursos {
				leido, err := sesion.ReadResource(ctx, &mcp.ReadResourceParams{URI: recurso.URI})
				if err != nil || len(leido.Contents) != 1 {
					t.Fatalf("leer %s: %v", recurso.URI, err)
				}
				if err := skills.VerifyResource(pedida.Skill, recurso.URI, []byte(leido.Contents[0].Text)); err != nil {
					t.Error(err)
				}
			}
			salida = append(salida, skill.Frontmatter.Name())
		}
		return salida
	}
	llamar := func(sesion *mcp.ClientSession, nombre string, args map[string]any) (string, bool) {
		t.Helper()
		resultado, err := sesion.CallTool(ctx, &mcp.CallToolParams{Name: nombre, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		return textoDe(t, resultado), resultado.IsError
	}

	titular := conectar(sujetoTitular, correoTitular)
	deTitular := nombres(titular)
	for _, nombre := range []string{"sesion", "cola_de_revision", "tratar_elementos", "expedientes_decidir", "pedir_subida", "factura_recibida_preparar", "lroe_ensayar_envio", "lroe_retirar", "configuracion_fiscal_guardar"} {
		if deTitular[nombre] == nil {
			t.Errorf("el titular no ve %s", nombre)
		}
	}
	if manualesDelTitular := manualesDe(titular); len(manualesDelTitular) != 7 {
		t.Errorf("el titular recibe los manuales %v", manualesDelTitular)
	}
	for nombre, tool := range deTitular {
		if tool.Annotations == nil || tool.Description == "" {
			t.Errorf("%s sin descripción o sin anotaciones", nombre)
		}
		if strings.Contains(strings.ToLower(nombre), "contrasena") || strings.Contains(nombre, "certificado") {
			t.Errorf("%s: el certificado y su contraseña no se tocan por MCP", nombre)
		}
		esquema, _ := json.Marshal(tool.InputSchema)
		if strings.Contains(string(esquema), `"contrasena"`) {
			t.Errorf("%s admite una contraseña como argumento", nombre)
		}
	}
	if identidad, err := base.Consultas.IdentidadPorSujeto(ctx, consultas.IdentidadPorSujetoParams{Proveedor: idp.URL, Sujeto: sujetoTitular}); err != nil || identidad.UsuarioID == uuid.Nil {
		t.Fatalf("la identidad del titular no quedó vinculada: %v", err)
	}

	lector := conectar(sujetoLector, correoLector)
	deLector := nombres(lector)
	if deLector["cola_de_revision"] == nil || deLector["leer_dato"] == nil {
		t.Error("el lector no ve las consultas")
	}
	if manualesDelLector := manualesDe(lector); strings.Join(manualesDelLector, ",") != "calcular,iva-bizkaia,ponerse-al-dia" {
		t.Errorf("el lector recibe los manuales %v; solo le tocan los de consulta", manualesDelLector)
	}
	if _, err := lector.ReadResource(ctx, &mcp.ReadResourceParams{URI: "skill://modelo-349/SKILL.md"}); err == nil {
		t.Error("el lector lee un manual de escritura")
	}
	if _, err := skills.Get(ctx, lector, &skills.GetSkillParams{URI: "skill://modelo-349/SKILL.md"}); err == nil {
		t.Error("el lector pide un manual de escritura")
	}
	if deLector["agentes"] == nil || deLector["agentes_retirar"] == nil {
		t.Error("el lector no puede ver ni retirar sus propios agentes")
	}
	for nombre, tool := range deLector {
		if !tool.Annotations.ReadOnlyHint && nombre != "agentes_retirar" {
			t.Errorf("el lector ve una herramienta que escribe: %s", nombre)
		}
	}
	if _, err := lector.CallTool(ctx, &mcp.CallToolParams{Name: "importar"}); err == nil {
		t.Error("el lector pudo llamar a una herramienta que escribe")
	}

	if texto, mal := llamar(titular, "sesion", nil); mal || !strings.Contains(texto, correoTitular) || !strings.Contains(texto, `"rol": "titular"`) || !strings.Contains(texto, `"contrasena_guardada": false`) {
		t.Fatalf("sesion: %s", texto)
	}
	for _, nombre := range []string{"calendario", "expedientes", "cola_de_revision", "indice", "configuracion_fiscal", "facturas_recibidas", "lroe_envios"} {
		if texto, mal := llamar(titular, nombre, nil); mal {
			t.Errorf("%s en una instancia vacía: %s", nombre, texto)
		}
	}
	if texto, mal := llamar(titular, "cola_de_revision", map[string]any{"campo": "resumen"}); mal || !strings.Contains(texto, "sin_tratar") {
		t.Errorf("recorte por campo: %s", texto)
	}
	if texto, mal := llamar(titular, "cola_de_revision", map[string]any{"campo": "no_existe"}); !mal || !strings.Contains(texto, "elementos") {
		t.Errorf("un campo inexistente debe decir cuáles hay: %s", texto)
	}
	if texto, mal := llamar(titular, "calendario", map[string]any{"obligado": "X0000000X"}); !mal || !strings.Contains(texto, "no perteneces") {
		t.Errorf("obligado ajeno: %s", texto)
	}
	if texto, mal := llamar(titular, "calendario", map[string]any{"inventado": 1}); !mal || !strings.Contains(texto, "desconocido") {
		t.Errorf("argumento desconocido: %s", texto)
	}

	texto, mal := llamar(titular, "pedir_subida", map[string]any{"destino": "originales/facturas-recibidas/compra.pdf"})
	if mal {
		t.Fatalf("pedir_subida: %s", texto)
	}
	var subida struct {
		Direccion string `json:"direccion"`
	}
	if err := json.Unmarshal([]byte(texto), &subida); err != nil || !strings.HasPrefix(subida.Direccion, ts.URL+"/ficheros/vale/") {
		t.Fatalf("dirección de subida: %s", texto)
	}
	poner := func(direccion, contenido string) (int, []byte) {
		req, _ := http.NewRequest(http.MethodPut, direccion, strings.NewReader(contenido))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, body
	}
	code, body := poner(subida.Direccion, "%PDF-1.4\nfactura de prueba\n")
	var entrada struct {
		Ruta   string `json:"ruta"`
		SHA256 string `json:"sha256"`
	}
	if code != http.StatusOK || json.Unmarshal(body, &entrada) != nil || entrada.Ruta != "originales/facturas-recibidas/compra.pdf" || len(entrada.SHA256) != 64 {
		t.Fatalf("subida con la dirección: %d %s", code, body)
	}
	if code, _ := poner(subida.Direccion, "%PDF-1.4\notra\n"); code != http.StatusNotFound {
		t.Errorf("la dirección de subida valió dos veces: %d", code)
	}
	if resp, err := http.Get(subida.Direccion); err != nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("una dirección de subida no sirve para bajar: %v", resp)
	}
	if texto, mal := llamar(titular, "pedir_subida", map[string]any{"destino": "asistencia/obligaciones.json"}); !mal {
		t.Errorf("las obligaciones no se suben como fichero: %s", texto)
	}
	for _, destino := range []string{"../fuera.pdf", ".secretos/lroe/certificado.p12", "asistencia/expedientes.json", "asistencia/lroe-gastos-2026.json",
		"originales/lroe/envios/2026-10-22T030000-x/pruebas-2026.json", "originales/lroe/servicio/2026-10-22/consulta.xml", "datos/indice.json"} {
		if texto, mal := llamar(titular, "pedir_subida", map[string]any{"destino": destino}); !mal {
			t.Errorf("pedir_subida admitió el destino %s: %s", destino, texto)
		}
		if texto, mal := llamar(titular, "subir_texto", map[string]any{"destino": destino, "contenido": "{}"}); !mal {
			t.Errorf("subir_texto admitió el destino %s: %s", destino, texto)
		}
	}
	if texto, mal := llamar(titular, "subir_texto", map[string]any{"destino": "asistencia/tratamientos.json", "contenido": "{}"}); !mal || !strings.Contains(texto, "tratar_elementos") {
		t.Errorf("los tratamientos se cambian con su herramienta: %s", texto)
	}

	if texto, mal := llamar(titular, "facturas_recibidas", map[string]any{"campo": "facturas"}); mal || !strings.Contains(texto, entrada.SHA256) || !strings.Contains(texto, `"estado":"nuevo"`) {
		t.Fatalf("la factura subida no aparece como nueva: %s", texto)
	}
	texto, mal = llamar(titular, "factura_recibida_guardar", map[string]any{"ruta": entrada.Ruta, "sha256": entrada.SHA256, "revision": "", "ejercicio": "2026",
		"factura": map[string]any{"emisor_nombre": "SUMINISTROS DE PRUEBA", "numero": "R01-1"}})
	if mal || !strings.Contains(texto, `"estado":"borrador"`) {
		t.Fatalf("guardar el borrador: %s", texto)
	}
	if texto, mal := llamar(titular, "factura_recibida_preparar", map[string]any{"ruta": entrada.Ruta, "sha256": entrada.SHA256, "revision": "", "ejercicio": "2026",
		"factura": map[string]any{"emisor_nombre": "SUMINISTROS DE PRUEBA", "numero": "R01-1"}}); !mal {
		t.Errorf("preparar sin certificado ni revisión vigente debió fallar: %s", texto)
	}

	valeJustificante := func() string {
		t.Helper()
		texto, mal := llamar(titular, "pedir_subida", map[string]any{"destino": "originales/gastos-sin-factura/wallapop.png"})
		var vale struct {
			Direccion string `json:"direccion"`
		}
		if mal || json.Unmarshal([]byte(texto), &vale) != nil {
			t.Fatalf("pedir_subida de un justificante: %s", texto)
		}
		return vale.Direccion
	}
	if code, body := poner(valeJustificante(), "no es una imagen"); code != http.StatusBadRequest {
		t.Errorf("un justificante que no es PDF, PNG ni JPEG se subió: %d %s", code, body)
	}
	code, body = poner(valeJustificante(), "\x89PNG\r\n\x1a\ncaptura del pago")
	var justificante struct {
		Ruta   string `json:"ruta"`
		SHA256 string `json:"sha256"`
	}
	if code != http.StatusOK || json.Unmarshal(body, &justificante) != nil || justificante.Ruta != "originales/gastos-sin-factura/wallapop.png" {
		t.Fatalf("subida del justificante: %d %s", code, body)
	}
	if texto, mal := llamar(titular, "lroe_preparar_gasto_sin_factura", map[string]any{"ejercicio": "2026", "descripcion": "Cintas LTO a un particular",
		"gasto":         map[string]any{"fecha_operacion": "2026-10-05", "epigrafe": "276300", "concepto": "602", "importe": "45.00"},
		"justificantes": []any{map[string]any{"ruta": justificante.Ruta, "sha256": justificante.SHA256}}}); !mal || !strings.Contains(texto, "certificado") {
		t.Errorf("preparar un gasto sin factura sin certificado debió pedirlo: %s", texto)
	}

	texto, mal = llamar(titular, "pedir_descarga", map[string]any{"ruta": entrada.Ruta})
	if mal {
		t.Fatalf("pedir_descarga: %s", texto)
	}
	var bajada struct {
		Direccion string `json:"direccion"`
	}
	json.Unmarshal([]byte(texto), &bajada)
	resp, err := http.Get(bajada.Direccion)
	if err != nil {
		t.Fatal(err)
	}
	contenido, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(string(contenido), "%PDF-1.4") {
		t.Errorf("bajar el PDF: %d %q", resp.StatusCode, contenido)
	}
	if resp, _ := http.Get(bajada.Direccion); resp.StatusCode != http.StatusNotFound {
		t.Errorf("la dirección de descarga valió dos veces: %d", resp.StatusCode)
	}

	if texto, mal := llamar(titular, "subir_texto", map[string]any{"destino": "analisis/nota.json", "contenido": `{"visto":["a","b","c"]}`}); mal {
		t.Fatalf("subir_texto: %s", texto)
	}
	if texto, mal := llamar(titular, "leer_dato", map[string]any{"ruta": "analisis/nota.json", "campo": "visto", "desde": 1, "limite": 1}); mal || !strings.Contains(texto, `"total":3`) || !strings.Contains(texto, `["b"]`) {
		t.Errorf("leer_dato con paginación: %s", texto)
	}
	if texto, mal := llamar(titular, "leer_dato", map[string]any{"ruta": entrada.Ruta}); !mal || !strings.Contains(texto, "pedir_descarga") {
		t.Errorf("leer un PDF como texto: %s", texto)
	}

	if texto, mal := llamar(titular, "lroe_sincronizar", nil); !mal || !strings.Contains(texto, "No hay contraseña del certificado guardada") {
		t.Errorf("sincronizar sin contraseña guardada: %s", texto)
	}
	if texto, mal := llamar(titular, "lroe_ensayar_envio", map[string]any{"carpeta": "originales/lroe/envios/x"}); !mal || !strings.Contains(texto, "No hay contraseña del certificado guardada") {
		t.Errorf("ensayar sin contraseña guardada: %s", texto)
	}
	if texto, mal := llamar(titular, "lroe_ensayar_envio", map[string]any{"carpeta": "originales/lroe/envios/x", "pruebas": false}); !mal || !strings.Contains(texto, "desconocido") {
		t.Errorf("la herramienta de ensayo no admite elegir el entorno: %s", texto)
	}

	user, _ := base.Consultas.UsuarioPorCorreo(ctx, correoTitular)
	estado := &acceso.Estado{Usuario: acceso.Usuario{ID: user.ID, Correo: correoTitular}, Obligados: []acceso.Obligado{{ID: obligado.ID, Rol: "titular"}}}
	directa := func(metodo, ruta, cuerpo string) (int, string) {
		c := contextoMCP{servidor: servidor, estado: estado, origen: "mcp prueba de " + correoTitular}
		var crudo []byte
		if cuerpo != "" {
			crudo = []byte(cuerpo)
		}
		r := c.llamar(ctx, obligado.ID, llamada{metodo: metodo, ruta: ruta, cuerpo: crudo})
		return r.estado, string(r.cuerpo)
	}
	for _, cuerpo := range []string{`{"carpeta":"originales/lroe/envios/x","contrasena":"secreta"}`, `{"carpeta":"originales/lroe/envios/x","pruebas":false,"contrasena":"secreta"}`,
		`{"carpeta":"originales/lroe/envios/x","pruebas":"true"}`, `{"carpeta":"originales/lroe/envios/x","pruebas":1}`, `{"carpeta":"originales/lroe/envios/x","pruebas":null}`,
		`{"carpeta":"originales/lroe/envios/x","pruebas":true,"pruebas":false}`} {
		if code, texto := directa(http.MethodPost, "/archivo/lroe/enviar", cuerpo); code != http.StatusForbidden || !strings.Contains(texto, "no hay envío real") {
			t.Errorf("un envío real por MCP con %s: %d %s", cuerpo, code, texto)
		}
	}
	for _, cuerpo := range []string{`{"carpeta":"originales/lroe/envios/x","pruebas":true,"Pruebas":false}`, `{"carpeta":"originales/lroe/envios/x","PRUEBAS":false,"pruebas":true}`,
		`{"carpeta":"originales/lroe/envios/x","pruebas":true,"Contrasena":"secreta"}`, `{"carpeta":"originales/lroe/envios/x","pruebas":true} y más`, `["pruebas"]`, `null`} {
		if code, texto := directa(http.MethodPost, "/archivo/lroe/enviar", cuerpo); code != http.StatusBadRequest {
			t.Errorf("un cuerpo que el servidor leería de otra forma, %s: %d %s", cuerpo, code, texto)
		}
	}

	otro, err := inst.CrearObligado(ctx, instancia.Alta{NIF: "T" + uuid.NewString()[:8], Nombre: "Otra", Apellido1: "Obligada"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Consultas.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: otro.ID, Rol: "lectura"}); err != nil {
		t.Fatal(err)
	}
	dos := conectar(sujetoTitular, correoTitular)
	if manualesDeDos := manualesDe(dos); len(manualesDeDos) != 7 {
		t.Errorf("titular de un obligado y lector de otro, recibe los manuales %v", manualesDeDos)
	}
	if texto, mal := llamar(dos, "calendario", nil); !mal || !strings.Contains(texto, "varios obligados") {
		t.Errorf("con dos obligados hay que elegir: %s", texto)
	}
	if texto, mal := llamar(dos, "calendario", map[string]any{"obligado": otro.Nif}); mal {
		t.Errorf("consultar el obligado en el que es lector: %s", texto)
	}
	for nombre, args := range map[string]map[string]any{
		"importar":            {"obligado": otro.Nif},
		"pedir_subida":        {"obligado": otro.Nif, "destino": "originales/x.pdf"},
		"subir_texto":         {"obligado": otro.Nif, "destino": "analisis/x.json", "contenido": "{}"},
		"expedientes_decidir": {"obligado": otro.Nif, "expedientes": []map[string]any{{"modelo": "303", "ejercicio": 2026, "periodo": "1T"}}, "estado": "cerrado", "nota": "x"},
	} {
		if texto, mal := llamar(dos, nombre, args); !mal || !strings.Contains(texto, "lectura") {
			t.Errorf("%s sobre el obligado en el que solo es lector: %s", nombre, texto)
		}
	}

	texto, _ = llamar(dos, "pedir_subida", map[string]any{"obligado": obligado.Nif, "destino": "originales/perdido.pdf"})
	json.Unmarshal([]byte(texto), &subida)
	if _, err := base.Pool.Exec(ctx, "update pertenencia set rol = 'lectura' where usuario_id = $1 and obligado_id = $2", user.ID, obligado.ID); err != nil {
		t.Fatal(err)
	}
	if code, body := poner(subida.Direccion, "%PDF-1.4\n"); code != http.StatusForbidden {
		t.Errorf("una dirección pedida antes de perder el rol siguió valiendo: %d %s", code, body)
	}
	if _, err := base.Pool.Exec(ctx, "update pertenencia set rol = 'titular' where usuario_id = $1 and obligado_id = $2", user.ID, obligado.ID); err != nil {
		t.Fatal(err)
	}
	texto, _ = llamar(dos, "pedir_subida", map[string]any{"obligado": obligado.Nif, "destino": "originales/caducado.pdf"})
	json.Unmarshal([]byte(texto), &subida)
	servidor.Ahora = func() time.Time { return time.Now().Add(duracionVale + time.Minute) }
	if code, body := poner(subida.Direccion, "%PDF-1.4\n"); code != http.StatusNotFound {
		t.Errorf("una dirección caducada siguió valiendo: %d %s", code, body)
	}
	servidor.Ahora = nil
	for ruta, cuerpo := range map[string]string{rutaContrasena: `{"contrasena":"secreta"}`, "/archivo/lroe/certificado": `{}`, "/archivo/iva/borrador/solicitar": `{}`} {
		if code, texto := directa(http.MethodPost, ruta, cuerpo); code != http.StatusForbidden {
			t.Errorf("%s por MCP: %d %s", ruta, code, texto)
		}
	}
	if code, texto := directa(http.MethodGet, rutaContrasena, ""); code != http.StatusOK || !strings.Contains(texto, `"guardada":false`) {
		t.Errorf("consultar si hay contraseña guardada: %d %s", code, texto)
	}

	lineas := registro.String()
	if !strings.Contains(lineas, "mcp factura_recibida_guardar de "+correoTitular+": POST /archivo/lroe/recibidas") {
		t.Errorf("la escritura por MCP no dejó su línea con el origen:\n%s", lineas)
	}
	if !strings.Contains(lineas, "mcp pedir_subida de "+correoTitular+": subido originales/facturas-recibidas/compra.pdf") {
		t.Errorf("la subida por MCP no dejó su línea:\n%s", lineas)
	}
	if strings.Contains(lineas, "secreta") {
		t.Error("el registro recoge una contraseña")
	}
}
