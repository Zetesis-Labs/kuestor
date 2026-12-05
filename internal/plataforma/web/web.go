// Package web es el servidor HTTP del producto: acceso con sesión, un árbol de trabajo por obligado sobre el que
// corre la cáscara actual (internal/servidor) y el panel estático. Tras cada escritura del panel sincroniza el árbol
// con la base de datos y el almacén de objetos; al cargar el árbol, o cuando la base cambia desde fuera, regenera
// datos/ con el criterio del código en marcha y sincroniza lo que cambie.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Zetesis-Labs/kuestor/internal/ivaborrador"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/servidor"
	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

// Servidor reúne acceso, instancias y panel.
type Servidor struct {
	TokenAltaLocal string
	altaLocalMu    sync.Mutex
	ClienteIVA     func(string, string) (*http.Client, error)
	Acceso         *acceso.Servicio
	Instancia      *instancia.Servicio
	Trabajo        string
	Panel          string
	Registro       *log.Logger
	ConectarLROE   func(dir, password, url string) (lroeapi.Envio, error)
	ConsultaLROE   string
	Ahora          func() time.Time
	// ComprobarVIES consulta un NIF-IVA; si falta, el servidor usa el servicio oficial.
	ComprobarVIES func(context.Context, string, string) (vies.Resultado, error)
	// Regenerar rehace datos/ de un árbol y dice cuántos ficheros cambian; si falta, servidor.Regenerar.
	Regenerar func(raiz string) (int, error)
	// URLPublica es la dirección con la que se llega al servidor desde fuera; las direcciones de un solo uso que
	// entrega el MCP para subir y bajar ficheros se forman con ella.
	URLPublica string
	// Version es la del producto, tal como se anuncia por MCP.
	Version string
	// Escritorio indica que el servidor es el proceso local de la ventana; ahí la copia se hace desde la ventana.
	Escritorio bool
	// Datos es la carpeta de datos del escritorio, donde el puente local busca su acceso (ADR 0023).
	Datos string
	// PuertoLocal es el puerto en el que escucha el servidor de la ventana en este arranque.
	PuertoLocal int
	// Ejecutable es la ruta de este programa, la que el cliente MCP lanza como puente local.
	Ejecutable string

	mu        sync.Mutex
	espacios  map[uuid.UUID]*espacio
	vales     vales
	descargas descargasDeCopia
}

type espacio struct {
	mu        sync.RWMutex
	raiz      string
	handler   http.Handler
	secretos  instancia.Secretos
	version   string
	conocidos map[string]string
	listo     bool
}

// respuestaDiferida retiene la respuesta de la cáscara hasta que la sincronización termina, para no decir «hecho»
// si lo escrito no llegó a la base y al almacén.
type respuestaDiferida struct {
	cabeceras http.Header
	estado    int
	cuerpo    []byte
}

func (r *respuestaDiferida) Header() http.Header { return r.cabeceras }

func (r *respuestaDiferida) WriteHeader(status int) {
	if r.estado == 0 {
		r.estado = status
	}
}

func (r *respuestaDiferida) Write(data []byte) (int, error) {
	if r.estado == 0 {
		r.estado = http.StatusOK
	}
	r.cuerpo = append(r.cuerpo, data...)
	return len(data), nil
}

func (r *respuestaDiferida) volcar(w http.ResponseWriter) {
	for key, values := range r.cabeceras {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	if r.estado == 0 {
		r.estado = http.StatusOK
	}
	w.WriteHeader(r.estado)
	w.Write(r.cuerpo)
}

// Handler monta las rutas del producto.
func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", s.salud)
	mux.HandleFunc("GET /acceso/sesion", s.sesion)
	mux.HandleFunc("POST /acceso/entrar", s.entrar)
	if s.TokenAltaLocal != "" {
		mux.HandleFunc("POST /acceso/alta-local", s.altaLocal)
	}
	mux.HandleFunc("POST /acceso/salir", s.salir)
	mux.HandleFunc("GET /acceso/oidc", s.oidc)
	mux.HandleFunc("GET /acceso/oidc/entrar", s.entrarOIDC)
	mux.HandleFunc("GET /acceso/oidc/escritorio", s.entrarEscritorio)
	mux.HandleFunc("POST /acceso/oidc/escritorio/canjear", s.canjearEscritorio)
	mux.HandleFunc("GET "+acceso.RutaVueltaOIDC, s.vueltaOIDC)
	mux.HandleFunc("POST /acceso/obligado", s.obligado)
	mux.HandleFunc("POST /ficheros/subir", s.subir)
	mux.HandleFunc("/archivo/", s.archivo)
	mux.HandleFunc("GET /copia", s.copiaDisponible)
	mux.HandleFunc("POST /copia/preparar", s.prepararCopia)
	mux.HandleFunc("GET /copia/bajar/{vale}", s.bajarCopia)
	mux.HandleFunc("GET /acceso/agentes", s.agentes)
	mux.HandleFunc("DELETE /acceso/agentes/{id}", s.retirarAgente)
	if s.Escritorio {
		mux.HandleFunc("POST /acceso/agentes/local", s.activarAgenteLocal)
	}
	if s.Acceso.OAuth != nil {
		s.rutasOAuth(mux)
	}
	if s.Acceso.Portador != nil || s.Acceso.OAuth != nil || s.Escritorio {
		mcp := s.mcp()
		if s.Acceso.OAuth != nil {
			mcp = conOrigenesAbiertos(mcp)
		}
		mux.Handle("/mcp", mcp)
		mux.HandleFunc("PUT /ficheros/vale/{vale}", s.subirConVale)
		mux.HandleFunc("GET /ficheros/vale/{vale}", s.bajarConVale)
	}
	mux.HandleFunc("/", s.panel)
	return mux
}

func (s *Servidor) log() *log.Logger {
	if s.Registro != nil {
		return s.Registro
	}
	return log.Default()
}

// registrarEscritura deja una línea por cada escritura bajo /archivo/ con su estado y duración, más el resumen que
// devuelva (importar, sincronizar o enviar al LROE) o el texto del fallo. Nunca el cuerpo de la petición: puede llevar
// la contraseña del certificado.
func (s *Servidor) registrarEscritura(obligado uuid.UUID, r *http.Request, respuesta *respuestaDiferida, duracion time.Duration, origen string) {
	estado := respuesta.estado
	if estado == 0 {
		estado = http.StatusOK
	}
	linea := fmt.Sprintf("%s %s de %s: %d en %s", r.Method, r.URL.Path, obligado, estado, duracion.Round(time.Millisecond))
	if origen != "" {
		linea = origen + ": " + linea
	}
	if detalle := detalleRespuesta(estado, respuesta.cuerpo); detalle != "" {
		linea += ": " + detalle
	}
	s.log().Print(linea)
}

func detalleRespuesta(estado int, cuerpo []byte) string {
	partes := []string{string(cuerpo)}
	if estado < http.StatusBadRequest {
		var respuesta struct {
			Resumen json.RawMessage `json:"resumen"`
		}
		var frase string
		partes = nil
		if json.Unmarshal(cuerpo, &respuesta) == nil && json.Unmarshal(respuesta.Resumen, &partes) != nil && json.Unmarshal(respuesta.Resumen, &frase) == nil {
			partes = []string{frase}
		}
	}
	var lineas []string
	for _, parte := range partes {
		for _, linea := range strings.Split(parte, "\n") {
			if linea = strings.TrimSpace(linea); linea != "" {
				lineas = append(lineas, linea)
			}
		}
	}
	detalle := []rune(strings.Join(lineas, " | "))
	if len(detalle) > 1000 {
		return string(detalle[:1000]) + "…"
	}
	return string(detalle)
}

// salud responde a las sondas sin sesión: 200 si la base y el almacén contestan, 503 si alguno no.
func (s *Servidor) salud(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	estado := map[string]string{"base": "ok", "almacen": "ok"}
	status := http.StatusOK
	if err := s.Instancia.BD.Ping(ctx); err != nil {
		estado["base"], status = "sin respuesta", http.StatusServiceUnavailable
		s.log().Printf("salud: base de datos: %v", err)
	}
	if err := s.Instancia.Objetos.Comprobar(ctx); err != nil {
		estado["almacen"], status = "sin respuesta", http.StatusServiceUnavailable
		s.log().Printf("salud: almacén de objetos: %v", err)
	}
	w.Header().Set("Cache-Control", "no-store")
	escribirJSON(w, status, estado)
}

func (s *Servidor) sesion(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	escribirJSON(w, http.StatusOK, estado)
}

func (s *Servidor) entrar(w http.ResponseWriter, r *http.Request) {
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede iniciar sesión")
		return
	}
	var body struct {
		Correo     string `json:"correo"`
		Contrasena string `json:"contrasena"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil {
		texto(w, http.StatusBadRequest, "Cuerpo inválido")
		return
	}
	estado, cookie, err := s.Acceso.Entrar(r.Context(), body.Correo, body.Contrasena)
	if errors.Is(err, acceso.ErrCredenciales) {
		texto(w, http.StatusUnauthorized, "Correo o contraseña incorrectos")
		return
	}
	if err != nil {
		s.fallo(w, err)
		return
	}
	http.SetCookie(w, cookie)
	escribirJSON(w, http.StatusOK, estado)
}

func (s *Servidor) oidc(w http.ResponseWriter, r *http.Request) {
	if s.Acceso.OIDC == nil {
		texto(w, http.StatusNotFound, "Sin proveedor de identidad")
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"nombre": s.Acceso.OIDC.Nombre, "escritorio": true})
}

func (s *Servidor) entrarOIDC(w http.ResponseWriter, r *http.Request) {
	if s.Acceso.OIDC == nil {
		texto(w, http.StatusNotFound, "Sin proveedor de identidad")
		return
	}
	destino, cookie, err := s.Acceso.EmpezarOIDC(r.Context())
	if err != nil {
		s.log().Printf("acceso oidc: %v", err)
		s.volverAEntrada(w, r, codigoEntrada(err))
		return
	}
	http.SetCookie(w, cookie)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, destino, http.StatusFound)
}

func (s *Servidor) vueltaOIDC(w http.ResponseWriter, r *http.Request) {
	if s.Acceso.OIDC == nil {
		texto(w, http.StatusNotFound, "Sin proveedor de identidad")
		return
	}
	if acceso.EsVueltaEscritorio(r) {
		s.vueltaEscritorio(w, r)
		return
	}
	_, sesion, borrar, err := s.Acceso.TerminarOIDC(r.Context(), r)
	http.SetCookie(w, borrar)
	if err != nil {
		s.log().Printf("acceso oidc: %v", err)
		s.volverAEntrada(w, r, codigoEntrada(err))
		return
	}
	http.SetCookie(w, sesion)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Servidor) volverAEntrada(w http.ResponseWriter, r *http.Request, codigo string) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/?entrada="+codigo, http.StatusFound)
}

func codigoEntrada(err error) string {
	switch {
	case errors.Is(err, acceso.ErrSinCuenta):
		return "sin-cuenta"
	case errors.Is(err, acceso.ErrProveedor):
		return "proveedor"
	default:
		return "fallo"
	}
}

func (s *Servidor) salir(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if err != nil && !errors.Is(err, acceso.ErrSinSesion) {
		s.fallo(w, err)
		return
	}
	cookie, err := s.Acceso.Salir(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servidor) obligado(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede cambiar de obligado")
		return
	}
	var body struct {
		ObligadoID string `json:"obligado_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&body); err != nil {
		texto(w, http.StatusBadRequest, "Cuerpo inválido")
		return
	}
	id, err := uuid.Parse(body.ObligadoID)
	if err != nil {
		texto(w, http.StatusBadRequest, "Obligado inválido")
		return
	}
	if estado.RolEn(id) == "" {
		texto(w, http.StatusForbidden, "El usuario no tiene acceso a ese obligado")
		return
	}
	if err := s.Acceso.FijarObligado(r.Context(), estado, id); err != nil {
		s.fallo(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, estado)
}

func (s *Servidor) archivo(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	s.atender(w, r, estado, "")
}

// atender resuelve una petición bajo /archivo/ para un usuario ya reconocido, venga del panel con su sesión o de una
// herramienta del MCP (origen «mcp <herramienta> de <correo>»). Comprueba el rol, pasa la petición a la cáscara sobre
// el árbol del obligado activo y, si escribe, sincroniza antes de responder.
func (s *Servidor) atender(w http.ResponseWriter, r *http.Request, estado *acceso.Estado, origen string) {
	if estado.ObligadoActivo == nil {
		texto(w, http.StatusConflict, "Elige un obligado")
		return
	}
	escribe := r.Method != http.MethodGet && r.Method != http.MethodHead
	if escribe && estado.RolEn(*estado.ObligadoActivo) == "lectura" {
		texto(w, http.StatusForbidden, "El rol de lectura no puede modificar el archivo")
		return
	}
	if r.URL.Path == rutaContrasena {
		s.contrasenaCertificado(w, r, estado, origen)
		return
	}
	if origen == "" && r.Method == http.MethodPost && r.URL.Path == "/archivo/interpretaciones" {
		texto(w, http.StatusForbidden, "Las interpretaciones las escriben los agentes por MCP; en el panel solo se leen y se borran")
		return
	}
	if origen != "" && escribe && vedadoPorMCP(r.URL.Path) {
		texto(w, http.StatusForbidden, "Esta operación es del titular en el panel; por MCP no se puede")
		return
	}
	if escribe && r.URL.Path == "/archivo/configuracion-fiscal" && estado.RolEn(*estado.ObligadoActivo) != "titular" {
		texto(w, http.StatusForbidden, "Solo el titular puede cambiar el perfil y las obligaciones")
		return
	}
	if r.URL.Path == "/archivo/lroe/enviar" && estado.RolEn(*estado.ObligadoActivo) != "titular" {
		texto(w, http.StatusForbidden, "Solo el titular puede enviar al LROE")
		return
	}
	if r.URL.Path == "/archivo/lroe/conciliar" && estado.RolEn(*estado.ObligadoActivo) != "titular" {
		texto(w, http.StatusForbidden, "Solo el titular puede conciliar envíos al LROE")
		return
	}
	if escribe && (r.URL.Path == "/archivo/expedientes/presentacion" || r.URL.Path == "/archivo/expedientes/pago" || r.URL.Path == "/archivo/expedientes/resolucion" || r.URL.Path == "/archivo/expedientes/decidir" || r.URL.Path == "/archivo/expedientes/decidir-bloque") && estado.RolEn(*estado.ObligadoActivo) != "titular" {
		texto(w, http.StatusForbidden, "Solo el titular puede confirmar presentaciones, pagos, resoluciones o cierres")
		return
	}
	if escribe && strings.HasPrefix(r.URL.Path, "/archivo/iva/borrador/") && estado.RolEn(*estado.ObligadoActivo) != "titular" {
		texto(w, http.StatusForbidden, "Solo el titular puede solicitar o recoger borradores oficiales")
		return
	}
	// Materializar el árbol no depende de que el navegador siga esperando: si se cancela a medias, la siguiente
	// petición empezaría de cero. Las que lleguen mientras tanto esperan al cerrojo del espacio.
	space, err := s.espacio(context.WithoutCancel(r.Context()), *estado.ObligadoActivo)
	if err != nil {
		s.fallo(w, err)
		return
	}
	if !escribe {
		space.mu.RLock()
		defer space.mu.RUnlock()
		space.handler.ServeHTTP(w, r)
		return
	}
	if usaContrasena(r.URL.Path) {
		var seguir bool
		if r, seguir = s.conContrasenaGuardada(w, r, estado, origen); !seguir {
			return
		}
	}
	space.mu.Lock()
	defer space.mu.Unlock()
	buffered := &respuestaDiferida{cabeceras: http.Header{}}
	r = r.WithContext(ivaborrador.ConActor(r.Context(), estado.Usuario.ID.String()))
	inicio := time.Now()
	space.handler.ServeHTTP(buffered, r)
	s.registrarEscritura(*estado.ObligadoActivo, r, buffered, time.Since(inicio), origen)
	ctx := context.WithoutCancel(r.Context())
	obligado := *estado.ObligadoActivo
	if err := s.Instancia.RecogerSecretos(ctx, obligado, space.raiz); err != nil {
		s.log().Printf("secretos de %s tras %s %s: %v", obligado, r.Method, r.URL.Path, err)
		texto(w, http.StatusInternalServerError, "La operación se aplicó en el árbol de trabajo pero el certificado no se pudo guardar en la base; repite la operación")
		return
	}
	if r.URL.Path == "/archivo/lroe/certificado" && escribe && buffered.estado == http.StatusOK {
		if err := s.Instancia.BorrarSecreto(ctx, obligado, instancia.SecretoContrasena); err != nil {
			s.log().Printf("contraseña guardada de %s tras cambiar el certificado: %v", obligado, err)
			texto(w, http.StatusInternalServerError, "El certificado nuevo está guardado, pero no se pudo retirar la contraseña guardada del anterior. Olvídala desde el panel antes de seguir")
			return
		}
	}
	resumen, err := s.Instancia.SincronizarConocidos(ctx, obligado, space.raiz, space.conocidos)
	if err != nil {
		s.log().Printf("sincronización de %s tras %s %s: %v", obligado, r.Method, r.URL.Path, err)
		texto(w, http.StatusInternalServerError, "La operación se aplicó en el árbol de trabajo pero no se pudo sincronizar con la base y el almacén; se reintentará con la siguiente escritura")
		return
	}
	space.conocidos = resumen.Conocidos
	s.anotarVersion(ctx, obligado, space)
	if resumen.Subidos+resumen.Borrados > 0 {
		s.log().Printf("sincronizado %s tras %s %s: %s", obligado, r.Method, r.URL.Path, resumen)
	}
	if r.URL.Path == "/archivo/configuracion-fiscal" && buffered.estado == http.StatusOK {
		regenerar := s.Regenerar
		if regenerar == nil {
			regenerar = servidor.Regenerar
		}
		if _, err := regenerar(space.raiz); err != nil {
			s.log().Printf("regenerar tras guardar configuración fiscal de %s: %v", obligado, err)
			texto(w, http.StatusInternalServerError, "La configuración está guardada, pero no se pudieron recalcular los datos del libro. Recarga la configuración y revisa el error antes de usar los cálculos.")
			return
		}
		actualizados, err := s.Instancia.SincronizarConocidos(ctx, obligado, space.raiz, space.conocidos)
		if err != nil {
			s.log().Printf("sincronizar derivados tras configuración fiscal de %s: %v", obligado, err)
			texto(w, http.StatusInternalServerError, "La configuración está guardada, pero los cálculos actualizados no se pudieron sincronizar. Se reintentará con la siguiente escritura.")
			return
		}
		space.conocidos = actualizados.Conocidos
		s.anotarVersion(ctx, obligado, space)
	}
	buffered.volcar(w)
}

// subir incorpora un fichero a la instancia del obligado activo por la misma vía que «kuestor ficheros subir»; el
// árbol de trabajo lo recoge en la siguiente petición al cambiar la versión.
func (s *Servidor) subir(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede subir ficheros")
		return
	}
	if estado.ObligadoActivo == nil {
		texto(w, http.StatusConflict, "Elige un obligado")
		return
	}
	if estado.RolEn(*estado.ObligadoActivo) == "lectura" {
		texto(w, http.StatusForbidden, "El rol de lectura no puede subir ficheros")
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		texto(w, http.StatusBadRequest, "Formulario inválido: "+err.Error())
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("fichero")
	if err != nil {
		texto(w, http.StatusBadRequest, "Falta el fichero")
		return
	}
	defer file.Close()
	destino, status, mensaje := destinoDeSubida(r.FormValue("destino"), header.Filename)
	if status != 0 {
		texto(w, status, mensaje)
		return
	}
	entry, status, err := s.incorporar(r.Context(), estado, *estado.ObligadoActivo, destino, file, "")
	if err != nil {
		if status == http.StatusInternalServerError {
			s.fallo(w, err)
			return
		}
		texto(w, status, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, entry)
}

type subido struct {
	Ruta   string `json:"ruta"`
	Clase  string `json:"clase"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// destinoDeSubida normaliza el destino pedido para un fichero y rechaza los que solo se cambian por su propia ruta.
// Devuelve un estado HTTP distinto de cero con su mensaje si no se admite.
func destinoDeSubida(destino, nombre string) (string, int, string) {
	destino = strings.TrimSpace(destino)
	if destino == "" || strings.HasSuffix(destino, "/") {
		destino = strings.TrimSuffix(destino, "/") + "/" + path.Base(nombre)
		destino = strings.TrimPrefix(destino, "/")
	}
	destinoNormalizado := path.Clean("/" + destino)
	if destinoNormalizado == "/asistencia/configuracion-fiscal.json" || destinoNormalizado == "/asistencia/obligaciones.json" || destinoNormalizado == "/asistencia/perfil-fiscal.json" || destinoNormalizado == "/originales/configuracion-fiscal" || strings.HasPrefix(destinoNormalizado, "/originales/configuracion-fiscal/") {
		return "", http.StatusForbidden, "El perfil y las obligaciones se cambian desde la configuración fiscal"
	}
	if destinoNormalizado == "/originales/declaraciones" || strings.HasPrefix(destinoNormalizado, "/originales/declaraciones/") {
		return "", http.StatusForbidden, "Los documentos y hechos de una declaración se incorporan desde su expediente"
	}
	return destino, 0, ""
}

// incorporar guarda en la instancia del obligado el contenido recibido, por la misma vía que «kuestor ficheros subir»;
// el árbol de trabajo lo recoge en la siguiente petición al cambiar la versión. El estado HTTP acompaña al error.
func (s *Servidor) incorporar(ctx context.Context, estado *acceso.Estado, obligado uuid.UUID, destino string, contenido io.Reader, origen string) (subido, int, error) {
	temp, err := os.CreateTemp("", "kuestor-subida-")
	if err != nil {
		return subido{}, http.StatusInternalServerError, err
	}
	defer os.Remove(temp.Name())
	if _, err := io.Copy(temp, contenido); err != nil {
		temp.Close()
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			return subido{}, http.StatusRequestEntityTooLarge, fmt.Errorf("El fichero supera el tamaño admitido")
		}
		return subido{}, http.StatusInternalServerError, err
	}
	if err := temp.Close(); err != nil {
		return subido{}, http.StatusInternalServerError, err
	}
	if strings.HasPrefix(path.Clean("/"+destino), "/"+lroeapi.CarpetaRecibidas+"/") {
		if err := validarSubidaRecibida(temp.Name(), destino); err != nil {
			return subido{}, http.StatusBadRequest, err
		}
	}
	if strings.HasPrefix(path.Clean("/"+destino), "/"+lroeapi.CarpetaJustificantesSinFactura+"/") {
		if err := validarSubidaJustificante(temp.Name(), destino); err != nil {
			return subido{}, http.StatusBadRequest, err
		}
	}
	entry, err := s.Instancia.Subir(ctx, obligado, temp.Name(), destino)
	if err != nil {
		if origen != "" {
			s.log().Printf("%s: no se subió %s a %s: %v", origen, destino, obligado, err)
		}
		return subido{}, http.StatusBadRequest, err
	}
	linea := fmt.Sprintf("subido %s a %s (%d bytes) por %s", entry.Ruta, obligado, entry.Bytes, estado.Usuario.Correo)
	if origen != "" {
		linea = origen + ": " + linea
	}
	s.log().Print(linea)
	return subido{Ruta: entry.Ruta, Clase: entry.Clase, Bytes: entry.Bytes, SHA256: entry.SHA256}, http.StatusOK, nil
}

// Precalentar materializa el árbol de trabajo de cada obligado de la instancia, para que el primer acceso tras
// arrancar no espere a bajar sus ficheros del almacén. Un fallo con un obligado no impide los demás.
func (s *Servidor) Precalentar(ctx context.Context) {
	obligados, err := s.Instancia.BD.Consultas.ListarObligados(ctx)
	if err != nil {
		s.log().Printf("precalentar: %v", err)
		return
	}
	for _, obligado := range obligados {
		inicio := time.Now()
		if _, err := s.espacio(ctx, obligado.ID); err != nil {
			s.log().Printf("precalentar %s: %v", obligado.ID, err)
			continue
		}
		s.log().Printf("árbol de %s listo en %s", obligado.ID, time.Since(inicio).Round(time.Second))
	}
}

// espacio devuelve el árbol de trabajo del obligado, materializándolo la primera vez.
func (s *Servidor) espacio(ctx context.Context, obligado uuid.UUID) (*espacio, error) {
	s.mu.Lock()
	if s.espacios == nil {
		s.espacios = map[uuid.UUID]*espacio{}
	}
	space, ok := s.espacios[obligado]
	if !ok {
		space = &espacio{raiz: filepath.Join(s.Trabajo, obligado.String())}
		s.espacios[obligado] = space
	}
	s.mu.Unlock()
	space.mu.Lock()
	defer space.mu.Unlock()
	version, err := s.Instancia.Version(ctx, obligado)
	if err != nil {
		return nil, err
	}
	if space.listo && space.version == version {
		return space, nil
	}
	if !space.listo {
		if pending, err := instancia.Recorrer(space.raiz); err == nil && len(pending) > 0 {
			subida, err := s.Instancia.SincronizarPrevio(ctx, obligado, space.raiz)
			if err != nil {
				return nil, fmt.Errorf("sincronizar el árbol previo de %s: %w", obligado, err)
			}
			s.log().Printf("árbol previo de %s en %s: %s", obligado, space.raiz, subida)
			if version, err = s.Instancia.Version(ctx, obligado); err != nil {
				return nil, err
			}
		}
	}
	resumen, err := s.Instancia.Materializar(ctx, obligado, space.raiz)
	if err != nil {
		return nil, fmt.Errorf("materializar %s: %w", obligado, err)
	}
	space.conocidos = resumen.Conocidos
	if !space.listo {
		space.secretos, err = s.Instancia.MaterializarSecretos(ctx, obligado, space.raiz)
		if err != nil {
			return nil, fmt.Errorf("secretos de %s: %w", obligado, err)
		}
		identidad, err := s.Instancia.BD.Consultas.ObligadoPorID(ctx, obligado)
		if err != nil {
			return nil, fmt.Errorf("identidad del obligado %s: %w", obligado, err)
		}
		dir := space.secretos.DirCertificado
		space.handler = servidor.Nuevo(servidor.Opciones{Raiz: space.raiz, ClaveHolded: space.secretos.ClaveHolded,
			ConfirmarIntencionIVA: func(ctx context.Context) error {
				ctx = context.WithoutCancel(ctx)
				resumen, err := s.Instancia.SincronizarConocidos(ctx, obligado, space.raiz, space.conocidos)
				if err != nil {
					return err
				}
				space.conocidos = resumen.Conocidos
				s.anotarVersion(ctx, obligado, space)
				return nil
			},
			ClienteIVA:    s.ClienteIVA,
			ComprobarVIES: s.ComprobarVIES,
			IdentidadIVA:  borradoriva.Persona{NIF: identidad.Nif, NombreRazonSocial: identidad.Nombre, Apellido1: identidad.Apellido1, Apellido2: identidad.Apellido2},
			Identidad349: servidor.Identidad349{NIF: identidad.Nif,
				Nombre: strings.Join(strings.Fields(strings.Join([]string{identidad.Apellido1, identidad.Apellido2, identidad.Nombre}, " ")), " ")},
			ConectarLROE: s.ConectarLROE, ConsultaLROE: s.ConsultaLROE, Ahora: s.Ahora,
			DirCertificado: func() (string, error) { return dir, nil }})
		space.listo = true
	}
	space.version = version
	s.log().Printf("árbol de %s en %s: %s", obligado, space.raiz, resumen)
	s.regenerar(ctx, obligado, space)
	return space, nil
}

// regenerar rehace datos/ con el criterio del código en marcha y, si cambia algo, lo sincroniza como una escritura del
// panel, bajas incluidas. Si falla, el árbol se sirve como estaba y queda en el registro.
func (s *Servidor) regenerar(ctx context.Context, obligado uuid.UUID, space *espacio) {
	regenerar := s.Regenerar
	if regenerar == nil {
		regenerar = servidor.Regenerar
	}
	cambiados, err := regenerar(space.raiz)
	if err != nil {
		s.log().Printf("regenerar datos/ de %s: %v", obligado, err)
		return
	}
	if cambiados == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	resumen, err := s.Instancia.SincronizarConocidos(ctx, obligado, space.raiz, space.conocidos)
	if err != nil {
		s.log().Printf("sincronización de %s tras regenerar datos/: %v", obligado, err)
		return
	}
	space.conocidos = resumen.Conocidos
	s.anotarVersion(ctx, obligado, space)
	s.log().Printf("datos/ de %s regenerados con el criterio actual (%d ficheros): %s", obligado, cambiados, resumen)
}

// anotarVersion deja registrada la versión que el propio servidor acaba de producir al sincronizar, para no volver
// a materializar lo que ya está en disco.
func (s *Servidor) anotarVersion(ctx context.Context, obligado uuid.UUID, space *espacio) {
	if version, err := s.Instancia.Version(ctx, obligado); err == nil {
		space.version = version
	}
}

func (s *Servidor) panel(w http.ResponseWriter, r *http.Request) {
	if _, err := os.Stat(filepath.Join(s.Panel, "index.html")); err != nil {
		texto(w, http.StatusNotFound, "Panel sin compilar: cd panel && pnpm build")
		return
	}
	name := path.Clean("/" + r.URL.Path)
	full := filepath.Join(s.Panel, filepath.FromSlash(name))
	if info, err := os.Stat(full); err != nil || info.IsDir() {
		name = "/index.html"
	}
	http.ServeFile(w, r, filepath.Join(s.Panel, filepath.FromSlash(name)))
}

func (s *Servidor) sinSesion(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, acceso.ErrSinSesion) {
		texto(w, http.StatusUnauthorized, "Sin sesión")
		return true
	}
	s.fallo(w, err)
	return true
}

func (s *Servidor) fallo(w http.ResponseWriter, err error) {
	s.log().Printf("error: %v", err)
	texto(w, http.StatusInternalServerError, "Error interno del servidor; el detalle está en el registro")
}

func desdePanel(r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host != r.Host {
			return false
		}
	}
	return r.Header.Get("X-Archivo-Panel") == "1"
}

func escribirJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func texto(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	io.WriteString(w, strings.TrimSpace(message))
}
