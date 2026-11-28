package acceso

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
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
	puerto       int
	estado, reto string
	usuario      uuid.UUID
	vence        time.Time
}

type viajesEscritorio struct {
	sync.Mutex
	clave      []byte
	pendientes map[string]viajeEscritorio
}

func (v *viajesEscritorio) firmar(datos string) (string, error) {
	v.Lock()
	defer v.Unlock()
	if v.clave == nil {
		clave, _, err := NuevoToken()
		if err != nil {
			return "", err
		}
		v.clave = []byte(clave)
	}
	mac := hmac.New(sha256.New, v.clave)
	mac.Write([]byte(datos))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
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

// EmpezarEscritorio liga el destino local al viaje OIDC en la cookie del navegador, firmada por el servidor: quien
// empieza una entrada y no la termina no ocupa nada en el servidor.
func (s *Servicio) EmpezarEscritorio(ctx context.Context, puerto int, estado, reto string) (string, *http.Cookie, error) {
	if puerto < 1024 || puerto > 65535 || !TokenEscritorioValido(estado) || !TokenEscritorioValido(reto) {
		return "", nil, ErrEntradaEscritorioInvalida
	}
	destino, cookie, err := s.empezarOIDC(ctx, prefijoEscritorio)
	if err != nil {
		return "", nil, err
	}
	datos := strings.Join([]string{cookie.Value, strconv.Itoa(puerto), estado, reto, strconv.FormatInt(s.now().Add(duracionOIDC).Unix(), 10)}, ".")
	firma, err := s.escritorio.firmar(datos)
	if err != nil {
		return "", nil, err
	}
	cookie.Value = datos + "." + firma
	return destino, cookie, nil
}

func (s *Servicio) viajeDeCookie(r *http.Request) (viajeEscritorio, string, string, error) {
	invalido := func(motivo string) (viajeEscritorio, string, string, error) {
		return viajeEscritorio{}, "", "", fmt.Errorf("%w: %s", ErrEntradaEscritorioInvalida, motivo)
	}
	cookie, err := r.Cookie(NombreCookieOIDC)
	if err != nil {
		return invalido("vuelta sin la cookie del viaje")
	}
	corte := strings.LastIndexByte(cookie.Value, '.')
	if corte < 0 {
		return invalido("cookie del viaje sin firma")
	}
	esperada, err := s.escritorio.firmar(cookie.Value[:corte])
	if err != nil {
		return viajeEscritorio{}, "", "", fmt.Errorf("comprobar la firma del viaje: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(esperada), []byte(cookie.Value[corte+1:])) != 1 {
		return invalido("la firma del viaje no es de este servidor o de este arranque")
	}
	partes := strings.Split(cookie.Value[:corte], ".")
	if len(partes) != 7 {
		return invalido("viaje con un formato inesperado")
	}
	if subtle.ConstantTimeCompare([]byte(partes[0]), []byte(r.URL.Query().Get("state"))) != 1 {
		return invalido("el estado de la vuelta no coincide")
	}
	puerto, err := strconv.Atoi(partes[3])
	if err != nil {
		return invalido("puerto de vuelta no válido")
	}
	vence, err := strconv.ParseInt(partes[6], 10, 64)
	if err != nil {
		return invalido("caducidad no válida")
	}
	if !s.now().Before(time.Unix(vence, 0)) {
		return invalido("el viaje caducó")
	}
	return viajeEscritorio{puerto: puerto, estado: partes[4], reto: partes[5]}, partes[1], partes[2], nil
}

func destinoEscritorio(v viajeEscritorio, clave, valor string) string {
	return "http://127.0.0.1:" + strconv.Itoa(v.puerto) + "/vuelta?" + url.Values{"estado": {v.estado}, clave: {valor}}.Encode()
}

// TerminarEscritorio valida el proveedor y entrega un código efímero sin abrir sesión en el navegador.
func (s *Servicio) TerminarEscritorio(ctx context.Context, r *http.Request) (string, *http.Cookie, error) {
	borrar := s.cookieOIDC("", -1)
	v, nonce, verificador, err := s.viajeDeCookie(r)
	if err != nil {
		return "", borrar, err
	}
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
	if motivo := r.URL.Query().Get("error"); motivo != "" {
		return fallo(fmt.Errorf("%w: el proveedor rechazó la entrada: %q", ErrEntradaEscritorioInvalida, motivo))
	}
	user, err := s.validarIdentidadOIDC(ctx, r.URL.Query().Get("code"), nonce, verificador)
	if err != nil {
		return fallo(err)
	}
	codigo, _, err := NuevoToken()
	if err != nil {
		return fallo(err)
	}
	v.usuario = user.ID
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
