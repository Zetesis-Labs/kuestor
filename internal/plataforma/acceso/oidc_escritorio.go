package acceso

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const prefijoEscritorio = "escritorio-"
const limiteEscritorio = 1024

// ErrEntradaEscritorioInvalida indica un intento o código ausente, caducado o sin prueba de posesión.
var ErrEntradaEscritorioInvalida = errors.New("entrada de escritorio inválida o caducada")

type viajeEscritorio struct {
	puerto               int
	estado, reto, cookie string
	usuario              uuid.UUID
	vence                time.Time
}

type viajesEscritorio struct {
	sync.Mutex
	pendientes map[string]viajeEscritorio
}

func (v *viajesEscritorio) limpiar(ahora time.Time) {
	for clave, viaje := range v.pendientes {
		if !ahora.Before(viaje.vence) {
			delete(v.pendientes, clave)
		}
	}
	if v.pendientes == nil {
		v.pendientes = make(map[string]viajeEscritorio)
	}
}

// TokenEscritorioValido reconoce un token canónico base64url de 32 bytes.
func TokenEscritorioValido(valor string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(valor)
	return err == nil && len(raw) == 32 && base64.RawURLEncoding.EncodeToString(raw) == valor
}

// EsVueltaEscritorio distingue el viaje externo aunque haya caducado su contexto.
func EsVueltaEscritorio(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Query().Get("state"), prefijoEscritorio)
}

// EmpezarEscritorio liga el destino local al estado OIDC guardado en el servidor.
func (s *Servicio) EmpezarEscritorio(ctx context.Context, puerto int, estado, reto string) (string, *http.Cookie, error) {
	if puerto < 1024 || puerto > 65535 || !TokenEscritorioValido(estado) || !TokenEscritorioValido(reto) {
		return "", nil, ErrEntradaEscritorioInvalida
	}
	destino, cookie, err := s.empezarOIDC(ctx, prefijoEscritorio)
	if err != nil {
		return "", nil, err
	}
	state, _, _ := strings.Cut(cookie.Value, ".")
	s.escritorio.Lock()
	defer s.escritorio.Unlock()
	s.escritorio.limpiar(s.now())
	if len(s.escritorio.pendientes) >= limiteEscritorio {
		return "", nil, ErrEntradaEscritorioInvalida
	}
	s.escritorio.pendientes[state] = viajeEscritorio{puerto: puerto, estado: estado, reto: reto, cookie: cookie.Value, vence: s.now().Add(duracionOIDC)}
	return destino, cookie, nil
}

func destinoEscritorio(v viajeEscritorio, clave, valor string) string {
	return "http://127.0.0.1:" + strconv.Itoa(v.puerto) + "/vuelta?" + url.Values{"estado": {v.estado}, clave: {valor}}.Encode()
}

// TerminarEscritorio valida el proveedor y entrega un código efímero sin abrir sesión en el navegador.
func (s *Servicio) TerminarEscritorio(ctx context.Context, r *http.Request) (string, *http.Cookie, error) {
	borrar := s.cookieOIDC("", -1)
	state := r.URL.Query().Get("state")
	s.escritorio.Lock()
	s.escritorio.limpiar(s.now())
	v, ok := s.escritorio.pendientes[state]
	cookie, err := r.Cookie(NombreCookieOIDC)
	if !ok || err != nil || subtle.ConstantTimeCompare([]byte(v.cookie), []byte(cookie.Value)) != 1 {
		s.escritorio.Unlock()
		return "", borrar, ErrEntradaEscritorioInvalida
	}
	delete(s.escritorio.pendientes, state)
	s.escritorio.Unlock()
	fallo := func(err error) (string, *http.Cookie, error) {
		clase := "fallo"
		if errors.Is(err, ErrSinCuenta) {
			clase = "sin-cuenta"
		}
		if errors.Is(err, ErrProveedor) {
			clase = "proveedor"
		}
		return destinoEscritorio(v, "error", clase), borrar, err
	}
	if r.URL.Query().Get("error") != "" {
		return fallo(ErrEntradaEscritorioInvalida)
	}
	partes := strings.Split(v.cookie, ".")
	user, err := s.validarIdentidadOIDC(ctx, r.URL.Query().Get("code"), partes[1], partes[2])
	if err != nil {
		return fallo(err)
	}
	codigo, _, err := NuevoToken()
	if err != nil {
		return fallo(err)
	}
	v.usuario = user.ID
	v.cookie = ""
	v.vence = s.now().Add(time.Minute)
	s.escritorio.Lock()
	defer s.escritorio.Unlock()
	s.escritorio.limpiar(s.now())
	if len(s.escritorio.pendientes) >= limiteEscritorio {
		return fallo(ErrEntradaEscritorioInvalida)
	}
	s.escritorio.pendientes[codigo] = v
	return destinoEscritorio(v, "codigo", codigo), borrar, nil
}

// CanjearEscritorio consume una autorización con prueba de posesión y abre la sesión solo entonces.
func (s *Servicio) CanjearEscritorio(ctx context.Context, codigo, verificador string) (*http.Cookie, error) {
	if !TokenEscritorioValido(codigo) || !TokenEscritorioValido(verificador) {
		return nil, ErrEntradaEscritorioInvalida
	}
	suma := sha256.Sum256([]byte(verificador))
	reto := base64.RawURLEncoding.EncodeToString(suma[:])
	s.escritorio.Lock()
	s.escritorio.limpiar(s.now())
	v, ok := s.escritorio.pendientes[codigo]
	if !ok || v.usuario == uuid.Nil || subtle.ConstantTimeCompare([]byte(v.reto), []byte(reto)) != 1 {
		s.escritorio.Unlock()
		return nil, ErrEntradaEscritorioInvalida
	}
	delete(s.escritorio.pendientes, codigo)
	s.escritorio.Unlock()
	user, err := s.BD.Consultas.UsuarioPorID(ctx, v.usuario)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEntradaEscritorioInvalida
	}
	if err != nil {
		return nil, err
	}
	_, cookie, err := s.abrir(ctx, user)
	return cookie, err
}
