package acceso

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	duracionCodigoOAuth = time.Minute
	maximoCodigosOAuth  = 1000
	maximoVueltas       = 10
	maximoNombreCliente = 80
	nombreSinCliente    = "Agente sin nombre"
)

// OAuth es la entrada OAuth del MCP (ADR 0023): Kuestor autoriza a los clientes MCP con la entrada del panel y les
// entrega una sesión de agente como token de acceso.
type OAuth struct {
	// Emisor es la URL pública del servidor, sin barra final; identifica al servidor de autorización.
	Emisor string
	// Clave firma los identificadores de cliente (ClaveDeClientes).
	Clave []byte

	mu      sync.Mutex
	codigos map[string]codigoOAuth
}

type codigoOAuth struct {
	solicitud SolicitudOAuth
	usuario   uuid.UUID
	caduca    time.Time
}

// ClaveDeClientes deriva de la clave de secretos la que firma los identificadores de cliente: cambia si cambia aquella.
func ClaveDeClientes(claveSecretos []byte) []byte {
	mac := hmac.New(sha256.New, claveSecretos)
	mac.Write([]byte("kuestor oauth clientes v1"))
	return mac.Sum(nil)
}

// Recurso es el identificador del MCP como recurso protegido (RFC 8707 y 9728).
func (o *OAuth) Recurso() string { return o.Emisor + "/mcp" }

// ErrorOAuth es un error con su código de OAuth. Si aVuelta, se comunica al cliente en su dirección de vuelta;
// si no, el cliente o la dirección no son de fiar y se le dice a la persona en el navegador.
type ErrorOAuth struct {
	Codigo      string
	Descripcion string
	aVuelta     bool
}

func (e *ErrorOAuth) Error() string { return e.Codigo + ": " + e.Descripcion }

// AVuelta dice si el error se devuelve al cliente en su dirección de vuelta.
func (e *ErrorOAuth) AVuelta() bool { return e.aVuelta }

func errorOAuth(codigo, descripcion string) *ErrorOAuth {
	return &ErrorOAuth{Codigo: codigo, Descripcion: descripcion}
}

// ClienteOAuth es lo que Kuestor sabe de un cliente registrado: viaja firmado en su identificador.
type ClienteOAuth struct {
	Nombre  string   `json:"n"`
	Vueltas []string `json:"v"`
}

// RegistroOAuth es lo que un cliente pide al registrarse (RFC 7591). Kuestor solo registra clientes públicos con
// el flujo de código; el resto de metadatos se ignora.
type RegistroOAuth struct {
	Nombre      string   `json:"client_name"`
	Vueltas     []string `json:"redirect_uris"`
	Concesiones []string `json:"grant_types"`
	Respuestas  []string `json:"response_types"`
}

// ClienteDeRegistro valida un registro y devuelve el cliente que se firmará.
func ClienteDeRegistro(r RegistroOAuth) (ClienteOAuth, error) {
	if len(r.Vueltas) == 0 || len(r.Vueltas) > maximoVueltas {
		return ClienteOAuth{}, errorOAuth("invalid_redirect_uri", fmt.Sprintf("hacen falta entre 1 y %d direcciones de vuelta", maximoVueltas))
	}
	for _, vuelta := range r.Vueltas {
		if !VueltaAdmitida(vuelta) {
			return ClienteOAuth{}, errorOAuth("invalid_redirect_uri", fmt.Sprintf("dirección de vuelta no admitida: %q", vuelta))
		}
	}
	if len(r.Concesiones) > 0 && !slices.Contains(r.Concesiones, "authorization_code") {
		return ClienteOAuth{}, errorOAuth("invalid_client_metadata", "solo se admite el flujo de código (authorization_code)")
	}
	if len(r.Respuestas) > 0 && !slices.Contains(r.Respuestas, "code") {
		return ClienteOAuth{}, errorOAuth("invalid_client_metadata", "solo se admite la respuesta «code»")
	}
	return ClienteOAuth{Nombre: nombreDeCliente(r.Nombre), Vueltas: r.Vueltas}, nil
}

func nombreDeCliente(nombre string) string {
	nombre = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, nombre))
	if nombre == "" {
		return nombreSinCliente
	}
	if utf8.RuneCountInString(nombre) > maximoNombreCliente {
		nombre = string([]rune(nombre)[:maximoNombreCliente]) + "…"
	}
	return nombre
}

// VueltaAdmitida acepta direcciones https, http en el bucle local y esquemas propios de aplicaciones (RFC 8252),
// sin fragmento ni credenciales.
func VueltaAdmitida(valor string) bool {
	if len(valor) > 512 || strings.Contains(valor, "#") {
		return false
	}
	u, err := url.Parse(valor)
	if err != nil || !u.IsAbs() || u.User != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return u.Host != ""
	case "http":
		return esBucleLocal(u.Hostname())
	case "javascript", "data", "file", "vbscript", "blob", "about", "ws", "wss", "ftp":
		return false
	default:
		return u.Host != "" || u.Opaque != "" || u.Path != ""
	}
}

func esBucleLocal(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func coincideVuelta(registrada, pedida string) bool {
	if registrada == pedida {
		return true
	}
	r, err := url.Parse(registrada)
	if err != nil || r.Scheme != "http" || !esBucleLocal(r.Hostname()) {
		return false
	}
	p, err := url.Parse(pedida)
	return err == nil && p.Scheme == "http" && p.Hostname() == r.Hostname() && p.EscapedPath() == r.EscapedPath() &&
		p.RawQuery == r.RawQuery && p.User == nil && p.Fragment == ""
}

// Identificador firma el cliente en su client_id: el registro no guarda nada en el servidor.
func (o *OAuth) Identificador(c ClienteOAuth) (string, error) {
	datos, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	carga := base64.RawURLEncoding.EncodeToString(datos)
	return carga + "." + o.firma(carga), nil
}

func (o *OAuth) firma(carga string) string {
	mac := hmac.New(sha256.New, o.Clave)
	mac.Write([]byte("cliente\x00" + carga))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// Cliente comprueba la firma de un client_id y devuelve su cliente.
func (o *OAuth) Cliente(id string) (ClienteOAuth, error) {
	carga, firma, ok := strings.Cut(id, ".")
	if !ok || len(id) > 8192 || subtle.ConstantTimeCompare([]byte(firma), []byte(o.firma(carga))) != 1 {
		return ClienteOAuth{}, errorOAuth("invalid_client", "cliente desconocido")
	}
	datos, err := base64.RawURLEncoding.DecodeString(carga)
	var cliente ClienteOAuth
	if err != nil || json.Unmarshal(datos, &cliente) != nil || len(cliente.Vueltas) == 0 {
		return ClienteOAuth{}, errorOAuth("invalid_client", "cliente ilegible")
	}
	return cliente, nil
}

// SolicitudOAuth es una petición de autorización ya validada.
type SolicitudOAuth struct {
	ClienteID string
	Cliente   ClienteOAuth
	Vuelta    string
	Reto      string
	Estado    string
	Recurso   string
}

// LeerSolicitud valida los parámetros de una petición de autorización. Un cliente o una vuelta que no cuadran dan
// un error que no se devuelve a la vuelta; los demás, sí (RFC 6749, 4.1.2.1).
func (o *OAuth) LeerSolicitud(q url.Values) (SolicitudOAuth, error) {
	id := q.Get("client_id")
	cliente, err := o.Cliente(id)
	if err != nil {
		return SolicitudOAuth{}, err
	}
	vuelta := q.Get("redirect_uri")
	if vuelta == "" && len(cliente.Vueltas) == 1 {
		vuelta = cliente.Vueltas[0]
	}
	admitida := false
	for _, registrada := range cliente.Vueltas {
		admitida = admitida || coincideVuelta(registrada, vuelta)
	}
	if !admitida {
		return SolicitudOAuth{}, errorOAuth("invalid_request", "la dirección de vuelta no es la registrada")
	}
	s := SolicitudOAuth{ClienteID: id, Cliente: cliente, Vuelta: vuelta, Reto: q.Get("code_challenge"), Estado: q.Get("state"), Recurso: q.Get("resource")}
	devolver := func(codigo, descripcion string) (SolicitudOAuth, error) {
		return s, &ErrorOAuth{Codigo: codigo, Descripcion: descripcion, aVuelta: true}
	}
	switch {
	case q.Get("response_type") != "code":
		return devolver("unsupported_response_type", "solo se admite response_type=code")
	case q.Get("code_challenge_method") != "S256" || !RetoValido(s.Reto):
		return devolver("invalid_request", "hace falta PKCE con code_challenge_method=S256")
	case len(s.Estado) > 1024:
		return devolver("invalid_request", "state demasiado largo")
	case s.Recurso != "" && !o.recursoAdmitido(s.Recurso):
		return devolver("invalid_target", "el recurso no es el MCP de este servidor")
	}
	return s, nil
}

func (o *OAuth) recursoAdmitido(valor string) bool {
	valor = strings.TrimRight(valor, "/")
	return valor == o.Emisor || valor == o.Recurso()
}

// RetoValido reconoce un code_challenge S256 (RFC 7636): 32 bytes en base64url.
func RetoValido(reto string) bool { return TokenValido(reto) }

// VerificadorValido reconoce un code_verifier (RFC 7636, 4.1).
func VerificadorValido(verificador string) bool {
	if len(verificador) < 43 || len(verificador) > 128 {
		return false
	}
	for _, r := range verificador {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("-._~", r)) {
			return false
		}
	}
	return true
}

func retoDe(verificador string) string {
	suma := sha256.Sum256([]byte(verificador))
	return base64.RawURLEncoding.EncodeToString(suma[:])
}

// Respuesta forma la dirección a la que vuelve el navegador con los parámetros dados, más state e iss (RFC 9207).
func (o *OAuth) Respuesta(s SolicitudOAuth, valores url.Values) string {
	destino, err := url.Parse(s.Vuelta)
	if err != nil {
		return s.Vuelta
	}
	q := destino.Query()
	for clave, lista := range valores {
		for _, valor := range lista {
			q.Set(clave, valor)
		}
	}
	if s.Estado != "" {
		q.Set("state", s.Estado)
	}
	q.Set("iss", o.Emisor)
	destino.RawQuery = q.Encode()
	return destino.String()
}

// Denegar forma la vuelta de una autorización que la persona no permitió.
func (o *OAuth) Denegar(s SolicitudOAuth) string {
	return o.Respuesta(s, url.Values{"error": {"access_denied"}, "error_description": {"la persona no lo permitió"}})
}

// Autorizar emite el código de una solicitud que la persona permitió y devuelve la dirección de vuelta con él.
func (o *OAuth) Autorizar(usuario uuid.UUID, s SolicitudOAuth, ahora time.Time) (string, error) {
	codigo, _, err := NuevoToken()
	if err != nil {
		return "", err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.limpiar(ahora)
	if len(o.codigos) >= maximoCodigosOAuth {
		return "", errors.New("hay demasiadas autorizaciones pendientes; espera un minuto")
	}
	o.codigos[codigo] = codigoOAuth{solicitud: s, usuario: usuario, caduca: ahora.Add(duracionCodigoOAuth)}
	return o.Respuesta(s, url.Values{"code": {codigo}}), nil
}

func (o *OAuth) limpiar(ahora time.Time) {
	if o.codigos == nil {
		o.codigos = make(map[string]codigoOAuth)
	}
	for codigo, pendiente := range o.codigos {
		if !ahora.Before(pendiente.caduca) {
			delete(o.codigos, codigo)
		}
	}
}

func (o *OAuth) canjear(q url.Values, ahora time.Time) (uuid.UUID, string, error) {
	if q.Get("grant_type") != "authorization_code" {
		return uuid.Nil, "", errorOAuth("unsupported_grant_type", "solo se admite authorization_code")
	}
	o.mu.Lock()
	o.limpiar(ahora)
	pendiente, ok := o.codigos[q.Get("code")]
	delete(o.codigos, q.Get("code"))
	o.mu.Unlock()
	s := pendiente.solicitud
	switch {
	case !ok:
		return uuid.Nil, "", errorOAuth("invalid_grant", "código desconocido, usado o caducado")
	case q.Get("client_id") != s.ClienteID:
		return uuid.Nil, "", errorOAuth("invalid_grant", "el código es de otro cliente")
	case q.Get("redirect_uri") != "" && q.Get("redirect_uri") != s.Vuelta:
		return uuid.Nil, "", errorOAuth("invalid_grant", "la dirección de vuelta no es la de la autorización")
	case !VerificadorValido(q.Get("code_verifier")) || subtle.ConstantTimeCompare([]byte(retoDe(q.Get("code_verifier"))), []byte(s.Reto)) != 1:
		return uuid.Nil, "", errorOAuth("invalid_grant", "el verificador PKCE no corresponde al reto")
	case q.Get("resource") != "" && (!o.recursoAdmitido(q.Get("resource")) || s.Recurso != "" && strings.TrimRight(q.Get("resource"), "/") != strings.TrimRight(s.Recurso, "/")):
		return uuid.Nil, "", errorOAuth("invalid_target", "el recurso no es el autorizado")
	}
	return pendiente.usuario, s.Cliente.Nombre, nil
}
