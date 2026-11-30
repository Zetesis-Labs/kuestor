package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
)

func conOrigenesAbiertos(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, MCP-Protocol-Version, Mcp-Session-Id, Last-Event-ID")
		w.Header().Set("Access-Control-Expose-Headers", "WWW-Authenticate, Mcp-Session-Id")
		w.Header().Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (s *Servidor) rutasOAuth(mux *http.ServeMux) {
	abiertas := func(patron string, h http.HandlerFunc) { mux.Handle(patron, conOrigenesAbiertos(h)) }
	abiertas("/.well-known/oauth-protected-resource", s.metadatosRecurso)
	abiertas("/.well-known/oauth-protected-resource/mcp", s.metadatosRecurso)
	abiertas("/.well-known/oauth-authorization-server", s.metadatosAutorizacion)
	abiertas("/oauth/registro", s.registrarClienteOAuth)
	abiertas("/oauth/token", s.tokenOAuth)
	mux.HandleFunc("GET /oauth/autorizar", s.autorizarOAuth)
	mux.HandleFunc("GET /oauth/solicitud", s.solicitudOAuth)
	mux.HandleFunc("POST /oauth/decidir", s.decidirOAuth)
}

func (s *Servidor) metadatosRecurso(w http.ResponseWriter, r *http.Request) {
	o := s.Acceso.OAuth
	escribirJSON(w, http.StatusOK, map[string]any{"resource": o.Recurso(), "authorization_servers": []string{o.Emisor},
		"bearer_methods_supported": []string{"header"}, "resource_name": "Kuestor"})
}

func (s *Servidor) metadatosAutorizacion(w http.ResponseWriter, r *http.Request) {
	o := s.Acceso.OAuth
	escribirJSON(w, http.StatusOK, map[string]any{
		"issuer":                                         o.Emisor,
		"authorization_endpoint":                         o.Emisor + "/oauth/autorizar",
		"token_endpoint":                                 o.Emisor + "/oauth/token",
		"registration_endpoint":                          o.Emisor + "/oauth/registro",
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"authorization_response_iss_parameter_supported": true,
	})
}

func errorOAuthJSON(w http.ResponseWriter, status int, codigo, descripcion string) {
	escribirJSON(w, status, map[string]string{"error": codigo, "error_description": descripcion})
}

func (s *Servidor) registrarClienteOAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		texto(w, http.StatusMethodNotAllowed, "Solo POST")
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		errorOAuthJSON(w, http.StatusBadRequest, "invalid_client_metadata", "el registro va en JSON")
		return
	}
	var pedido acceso.RegistroOAuth
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&pedido); err != nil {
		errorOAuthJSON(w, http.StatusBadRequest, "invalid_client_metadata", "registro ilegible")
		return
	}
	cliente, err := acceso.ClienteDeRegistro(pedido)
	var fallo *acceso.ErrorOAuth
	if errors.As(err, &fallo) {
		s.log().Printf("oauth: registro rechazado: %v", err)
		errorOAuthJSON(w, http.StatusBadRequest, fallo.Codigo, fallo.Descripcion)
		return
	}
	id, err := s.Acceso.OAuth.Identificador(cliente)
	if err != nil {
		s.fallo(w, err)
		return
	}
	s.log().Printf("oauth: cliente «%s» registrado, vuelve a %s", cliente.Nombre, strings.Join(cliente.Vueltas, ", "))
	escribirJSON(w, http.StatusCreated, map[string]any{"client_id": id, "client_id_issued_at": s.ahora().Unix(),
		"client_name": cliente.Nombre, "redirect_uris": cliente.Vueltas, "grant_types": []string{"authorization_code"},
		"response_types": []string{"code"}, "token_endpoint_auth_method": "none"})
}

func (s *Servidor) autorizarOAuth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	solicitud, err := s.Acceso.OAuth.LeerSolicitud(r.URL.Query())
	if err != nil {
		s.log().Printf("oauth: autorización rechazada: %v", err)
		if destino, ok := s.vueltaConError(solicitud, err); ok {
			http.Redirect(w, r, destino, http.StatusFound)
			return
		}
		texto(w, http.StatusBadRequest, "Kuestor no puede autorizar a este cliente ("+descripcionDe(err)+"). Quita el conector de tu cliente MCP y vuelve a añadirlo.")
		return
	}
	http.Redirect(w, r, "/#autorizar="+url.QueryEscape(r.URL.RawQuery), http.StatusFound)
}

func (s *Servidor) vueltaConError(solicitud acceso.SolicitudOAuth, err error) (string, bool) {
	var fallo *acceso.ErrorOAuth
	if !errors.As(err, &fallo) || !fallo.AVuelta() {
		return "", false
	}
	return s.Acceso.OAuth.Respuesta(solicitud, url.Values{"error": {fallo.Codigo}, "error_description": {fallo.Descripcion}}), true
}

func descripcionDe(err error) string {
	var fallo *acceso.ErrorOAuth
	if errors.As(err, &fallo) {
		return fallo.Descripcion
	}
	return err.Error()
}

func (s *Servidor) solicitudOAuth(w http.ResponseWriter, r *http.Request) {
	if _, err := s.Acceso.SesionDe(r.Context(), r); s.sinSesion(w, err) {
		return
	}
	solicitud, err := s.Acceso.OAuth.LeerSolicitud(r.URL.Query())
	var fallo *acceso.ErrorOAuth
	if errors.As(err, &fallo) && !fallo.AVuelta() {
		texto(w, http.StatusBadRequest, "Kuestor no puede autorizar a este cliente ("+fallo.Descripcion+"). Quita el conector de tu cliente MCP y vuelve a añadirlo.")
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"cliente": solicitud.Cliente.Nombre, "vuelve_a": destinoVisible(solicitud.Vuelta),
		"valida": err == nil})
}

func destinoVisible(vuelta string) string {
	u, err := url.Parse(vuelta)
	if err != nil {
		return vuelta
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		return u.Host
	}
	return u.Scheme + ":"
}

func (s *Servidor) decidirOAuth(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede autorizar a un agente")
		return
	}
	var body struct {
		Consulta string `json:"consulta"`
		Permitir bool   `json:"permitir"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body); err != nil {
		texto(w, http.StatusBadRequest, "Cuerpo inválido")
		return
	}
	consulta, err := url.ParseQuery(body.Consulta)
	if err != nil {
		texto(w, http.StatusBadRequest, "Petición de autorización ilegible")
		return
	}
	solicitud, err := s.Acceso.OAuth.LeerSolicitud(consulta)
	if err != nil {
		destino, ok := s.vueltaConError(solicitud, err)
		if !ok {
			texto(w, http.StatusBadRequest, "Kuestor no puede autorizar a este cliente ("+descripcionDe(err)+"). Quita el conector de tu cliente MCP y vuelve a añadirlo.")
			return
		}
		escribirJSON(w, http.StatusOK, map[string]string{"destino": destino})
		return
	}
	if !body.Permitir {
		s.log().Printf("oauth: %s no permite a «%s»", estado.Usuario.Correo, solicitud.Cliente.Nombre)
		escribirJSON(w, http.StatusOK, map[string]string{"destino": s.Acceso.OAuth.Denegar(solicitud)})
		return
	}
	destino, err := s.Acceso.AutorizarOAuth(estado, solicitud)
	if err != nil {
		s.log().Printf("oauth: %v", err)
		texto(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	s.log().Printf("oauth: %s permite a «%s», que vuelve a %s", estado.Usuario.Correo, solicitud.Cliente.Nombre, destinoVisible(solicitud.Vuelta))
	escribirJSON(w, http.StatusOK, map[string]string{"destino": destino})
}

func (s *Servidor) tokenOAuth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Pragma", "no-cache")
	if r.Method != http.MethodPost {
		texto(w, http.StatusMethodNotAllowed, "Solo POST")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		errorOAuthJSON(w, http.StatusBadRequest, "invalid_request", "la petición va como formulario")
		return
	}
	valores := r.PostForm
	if usuario, _, ok := r.BasicAuth(); ok && valores.Get("client_id") == "" {
		if cliente, err := url.QueryUnescape(usuario); err == nil {
			valores.Set("client_id", cliente)
		}
	}
	token, segundos, err := s.Acceso.CanjearOAuth(r.Context(), valores)
	var fallo *acceso.ErrorOAuth
	if errors.As(err, &fallo) {
		s.log().Printf("oauth: canje rechazado: %v", err)
		errorOAuthJSON(w, http.StatusBadRequest, fallo.Codigo, fallo.Descripcion)
		return
	}
	if err != nil {
		s.log().Printf("error: oauth: %v", err)
		errorOAuthJSON(w, http.StatusInternalServerError, "server_error", "error interno; el detalle está en el registro")
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": segundos})
}

func (s *Servidor) desafioMCP(r *http.Request) string {
	var partes []string
	if s.Acceso.OAuth != nil {
		partes = append(partes, fmt.Sprintf(`resource_metadata="%s/.well-known/oauth-protected-resource/mcp"`, s.Acceso.OAuth.Emisor))
	}
	if r.Header.Get("Authorization") != "" {
		partes = append(partes, `error="invalid_token"`)
	}
	if len(partes) == 0 {
		return "Bearer"
	}
	return "Bearer " + strings.Join(partes, ", ")
}
