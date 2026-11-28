package web

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
)

func (s *Servidor) entrarEscritorio(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if s.Acceso.OIDC == nil {
		texto(w, http.StatusNotFound, "Sin proveedor de identidad")
		return
	}
	q := r.URL.Query()
	puerto, err := strconv.Atoi(q.Get("puerto"))
	if err != nil || puerto < 1024 || puerto > 65535 || !acceso.TokenEscritorioValido(q.Get("estado")) || !acceso.TokenEscritorioValido(q.Get("reto")) {
		texto(w, http.StatusBadRequest, "Petición de escritorio inválida")
		return
	}
	destino, cookie, err := s.Acceso.EmpezarEscritorio(r.Context(), puerto, q.Get("estado"), q.Get("reto"))
	if err != nil {
		s.log().Printf("acceso escritorio: inicio rechazado (%s): %v", codigoEntrada(err), err)
		destino = "http://127.0.0.1:" + strconv.Itoa(puerto) + "/vuelta?" + url.Values{"estado": {q.Get("estado")}, "error": {codigoEntrada(err)}}.Encode()
	} else {
		http.SetCookie(w, cookie)
	}
	http.Redirect(w, r, destino, http.StatusFound)
}

func (s *Servidor) vueltaEscritorio(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	destino, borrar, err := s.Acceso.TerminarEscritorio(r.Context(), r)
	if err != nil {
		s.log().Printf("acceso escritorio: vuelta rechazada (%s): %v", codigoEntrada(err), err)
	}
	http.SetCookie(w, borrar)
	if destino == "" {
		texto(w, http.StatusBadRequest, "Entrada inválida o caducada")
		return
	}
	http.Redirect(w, r, destino, http.StatusFound)
}

func (s *Servidor) canjearEscritorio(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	origen, err := url.Parse(r.Header.Get("Origin"))
	esquema := "http"
	if r.TLS != nil || s.Acceso.CookieSegura {
		esquema = "https"
	}
	host := r.Host
	if s.Acceso.OIDC != nil && s.Acceso.OIDC.Vuelta != "" {
		vuelta, fallo := url.Parse(s.Acceso.OIDC.Vuelta)
		if fallo != nil || (vuelta.Scheme != "https" && vuelta.Scheme != "http") || vuelta.Host == "" {
			texto(w, http.StatusInternalServerError, "Configuración de entrada inválida")
			return
		}
		esquema, host = vuelta.Scheme, vuelta.Host
	}
	if err != nil || origen.Scheme != esquema || origen.Host != host || r.Host != host || origen.User != nil || origen.Path != "" || origen.RawQuery != "" || origen.Fragment != "" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		texto(w, http.StatusForbidden, "Origen no permitido")
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		texto(w, http.StatusUnsupportedMediaType, "Se requiere JSON")
		return
	}
	var entrada struct {
		Codigo      string `json:"codigo"`
		Verificador string `json:"verificador"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	dec.DisallowUnknownFields()
	if dec.Decode(&entrada) != nil || dec.Decode(new(any)) != io.EOF {
		texto(w, http.StatusBadRequest, "Petición inválida")
		return
	}
	cookie, err := s.Acceso.CanjearEscritorio(r.Context(), entrada.Codigo, entrada.Verificador)
	if err != nil {
		if !errors.Is(err, acceso.ErrEntradaEscritorioInvalida) {
			s.log().Printf("acceso escritorio: fallo interno al abrir la sesión: %v", err)
			texto(w, http.StatusInternalServerError, "No se pudo abrir la sesión")
			return
		}
		texto(w, http.StatusUnauthorized, "Entrada inválida o caducada")
		return
	}
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusNoContent)
}
