package acceso

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

const (
	NombreCookieOIDC = "kuestor_oidc"
	RutaVueltaOIDC   = "/acceso/oidc/vuelta"
	duracionOIDC     = 10 * time.Minute
)

// ErrSinCuenta indica que el proveedor identificó a alguien que no tiene usuario en el producto: ni una identidad
// vinculada ni un usuario con su correo verificado.
var ErrSinCuenta = errors.New("la identidad no corresponde a ningún usuario")

// ErrProveedor indica que el proveedor de identidad no responde o no publica su configuración.
var ErrProveedor = errors.New("el proveedor de identidad no responde")

// OIDC es un proveedor de identidad externo con el que se puede entrar además de con contraseña. El cliente usa el
// flujo de código con PKCE; el secreto solo hace falta si el proveedor lo registra como confidencial.
type OIDC struct {
	Emisor  string
	Cliente string
	Secreto string
	Nombre  string
	Vuelta  string
	HTTP    *http.Client

	mu        sync.Mutex
	proveedor *oidc.Provider
}

type afirmaciones struct {
	Correo           string `json:"email"`
	CorreoVerificado bool   `json:"email_verified"`
}

func (o *OIDC) contexto(ctx context.Context) context.Context {
	if o.HTTP == nil {
		return ctx
	}
	return oidc.ClientContext(ctx, o.HTTP)
}

func (o *OIDC) descubrir(ctx context.Context) (*oidc.Provider, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.proveedor != nil {
		return o.proveedor, nil
	}
	provider, err := oidc.NewProvider(o.contexto(ctx), o.Emisor)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProveedor, err)
	}
	o.proveedor = provider
	return provider, nil
}

func (o *OIDC) configuracion(provider *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{ClientID: o.Cliente, ClientSecret: o.Secreto, Endpoint: provider.Endpoint(), RedirectURL: o.Vuelta,
		Scopes: []string{oidc.ScopeOpenID, "email", "profile"}}
}

// EmpezarOIDC devuelve la dirección del proveedor a la que mandar al navegador y la cookie que guarda, mientras
// dura el viaje, el estado, el nonce y el verificador PKCE con los que se comprueba la vuelta.
func (s *Servicio) EmpezarOIDC(ctx context.Context) (string, *http.Cookie, error) {
	return s.empezarOIDC(ctx, "")
}

func (s *Servicio) empezarOIDC(ctx context.Context, prefijo string) (string, *http.Cookie, error) {
	provider, err := s.OIDC.descubrir(ctx)
	if err != nil {
		return "", nil, err
	}
	state, _, err := NuevoToken()
	if err != nil {
		return "", nil, err
	}
	state = prefijo + state
	nonce, _, err := NuevoToken()
	if err != nil {
		return "", nil, err
	}
	verifier := oauth2.GenerateVerifier()
	destino := s.OIDC.configuracion(provider).AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(nonce))
	return destino, s.cookieOIDC(strings.Join([]string{state, nonce, verifier}, "."), duracionOIDC), nil
}

// TerminarOIDC comprueba la vuelta del proveedor, canjea el código, verifica el token de identidad y abre una sesión
// para el usuario que corresponda. La primera vez vincula la identidad al usuario con el mismo correo, solo si el
// proveedor lo da por verificado; después la reconoce por su sujeto. Nunca crea usuarios. Devuelve también la cookie
// que borra la del viaje.
func (s *Servicio) TerminarOIDC(ctx context.Context, r *http.Request) (*Estado, *http.Cookie, *http.Cookie, error) {
	borrar := s.cookieOIDC("", -1)
	cookie, err := r.Cookie(NombreCookieOIDC)
	if err != nil {
		return nil, nil, borrar, fmt.Errorf("vuelta sin la cookie del viaje")
	}
	parts := strings.Split(cookie.Value, ".")
	query := r.URL.Query()
	if len(parts) != 3 || subtle.ConstantTimeCompare([]byte(parts[0]), []byte(query.Get("state"))) != 1 {
		return nil, nil, borrar, fmt.Errorf("el estado de la vuelta no coincide")
	}
	if motivo := query.Get("error"); motivo != "" {
		return nil, nil, borrar, fmt.Errorf("el proveedor rechazó la entrada: %q", motivo)
	}
	user, err := s.validarIdentidadOIDC(ctx, query.Get("code"), parts[1], parts[2])
	if err != nil {
		return nil, nil, borrar, err
	}
	estado, sesion, err := s.abrir(ctx, user)
	return estado, sesion, borrar, err
}

func (s *Servicio) validarIdentidadOIDC(ctx context.Context, codigo, nonce, verificador string) (consultas.Usuario, error) {
	provider, err := s.OIDC.descubrir(ctx)
	if err != nil {
		return consultas.Usuario{}, err
	}
	ctx = s.OIDC.contexto(ctx)
	token, err := s.OIDC.configuracion(provider).Exchange(ctx, codigo, oauth2.VerifierOption(verificador))
	if err != nil {
		return consultas.Usuario{}, fmt.Errorf("canje del código: %w", err)
	}
	raw, _ := token.Extra("id_token").(string)
	if raw == "" {
		return consultas.Usuario{}, fmt.Errorf("el proveedor no devolvió token de identidad")
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: s.OIDC.Cliente}).Verify(ctx, raw)
	if err != nil {
		return consultas.Usuario{}, fmt.Errorf("token de identidad: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		return consultas.Usuario{}, fmt.Errorf("el nonce del token no coincide")
	}
	var claims afirmaciones
	if err := idToken.Claims(&claims); err != nil {
		return consultas.Usuario{}, fmt.Errorf("afirmaciones del token: %w", err)
	}
	user, err := s.usuarioDeIdentidad(ctx, idToken.Issuer, idToken.Subject, claims)
	if err != nil {
		return consultas.Usuario{}, err
	}
	return user, nil
}

func (s *Servicio) usuarioDeIdentidad(ctx context.Context, proveedor, sujeto string, claims afirmaciones) (consultas.Usuario, error) {
	identidad, err := s.BD.Consultas.IdentidadPorSujeto(ctx, consultas.IdentidadPorSujetoParams{Proveedor: proveedor, Sujeto: sujeto})
	if err == nil {
		return s.BD.Consultas.UsuarioPorID(ctx, identidad.UsuarioID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return consultas.Usuario{}, err
	}
	if !claims.CorreoVerificado || strings.TrimSpace(claims.Correo) == "" {
		return consultas.Usuario{}, ErrSinCuenta
	}
	user, err := s.BD.Consultas.UsuarioPorCorreo(ctx, normalizar(claims.Correo))
	if errors.Is(err, sql.ErrNoRows) {
		return consultas.Usuario{}, ErrSinCuenta
	}
	if err != nil {
		return consultas.Usuario{}, err
	}
	if _, err := s.BD.Consultas.CrearIdentidad(ctx, consultas.CrearIdentidadParams{ID: bd.NuevoID(), UsuarioID: user.ID,
		Proveedor: proveedor, Sujeto: sujeto}); err != nil {
		return consultas.Usuario{}, err
	}
	return user, nil
}

func (s *Servicio) cookieOIDC(value string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{Name: NombreCookieOIDC, Value: value, Path: "/acceso/oidc/", HttpOnly: true, Secure: s.CookieSegura,
		SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds())}
}
