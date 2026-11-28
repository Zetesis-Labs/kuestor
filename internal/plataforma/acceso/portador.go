package acceso

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// ErrSinPortador indica que la petición no trae un token de acceso válido para este servicio. No dice por qué: el
// motivo queda en el error envuelto, para el registro.
var ErrSinPortador = errors.New("sin token de acceso válido")

// Portador reconoce a un usuario por un token de acceso del proveedor de identidad, sin sesión ni cookie. El token
// tiene que venir del emisor, llevar como única audiencia la de este servicio y haberlo pedido uno de los
// solicitantes admitidos.
type Portador struct {
	Emisor       string
	Audiencia    string
	Solicitantes []string
	HTTP         *http.Client
	Ahora        func() time.Time

	mu          sync.Mutex
	verificador *oidc.IDTokenVerifier
}

type afirmacionesPortador struct {
	Tipo        string `json:"typ"`
	Solicitante string `json:"azp"`
	afirmaciones
}

func (p *Portador) verificar(ctx context.Context, crudo string) (*oidc.IDToken, error) {
	p.mu.Lock()
	if p.verificador == nil {
		if p.HTTP != nil {
			ctx = oidc.ClientContext(ctx, p.HTTP)
		}
		proveedor, err := oidc.NewProvider(ctx, p.Emisor)
		if err != nil {
			p.mu.Unlock()
			return nil, fmt.Errorf("%w: %v", ErrProveedor, err)
		}
		p.verificador = proveedor.Verifier(&oidc.Config{ClientID: p.Audiencia, Now: p.Ahora})
	}
	verificador := p.verificador
	p.mu.Unlock()
	return verificador.Verify(ctx, crudo)
}

// SesionDePortador devuelve el estado del usuario al que corresponde el token de la cabecera Authorization, con sus
// obligados y sin obligado activo salvo que solo tenga uno. Reconoce al usuario por emisor y sujeto con la regla de
// la entrada OIDC: una identidad ya vinculada o, la primera vez, el usuario con el mismo correo verificado.
func (s *Servicio) SesionDePortador(ctx context.Context, r *http.Request) (*Estado, error) {
	if s.Portador == nil {
		return nil, ErrSinPortador
	}
	valores := r.Header.Values("Authorization")
	if len(valores) != 1 || len(valores[0]) > 32<<10 {
		return nil, fmt.Errorf("%w: cabecera Authorization ausente o repetida", ErrSinPortador)
	}
	campos := strings.Fields(valores[0])
	if len(campos) != 2 || !strings.EqualFold(campos[0], "Bearer") {
		return nil, fmt.Errorf("%w: la cabecera no es Bearer", ErrSinPortador)
	}
	token, err := s.Portador.verificar(ctx, campos[1])
	if errors.Is(err, ErrProveedor) {
		return nil, err
	}
	if err != nil && strings.Contains(err.Error(), "fetching keys") {
		return nil, fmt.Errorf("%w: %v", ErrProveedor, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSinPortador, err)
	}
	var claims afirmacionesPortador
	if err := token.Claims(&claims); err != nil {
		return nil, fmt.Errorf("%w: afirmaciones ilegibles", ErrSinPortador)
	}
	if len(token.Audience) != 1 || token.Audience[0] != s.Portador.Audiencia {
		return nil, fmt.Errorf("%w: audiencia %q", ErrSinPortador, token.Audience)
	}
	if claims.Tipo != "Bearer" || !slices.Contains(s.Portador.Solicitantes, claims.Solicitante) {
		return nil, fmt.Errorf("%w: tipo %q pedido por %q", ErrSinPortador, claims.Tipo, claims.Solicitante)
	}
	if strings.TrimSpace(token.Subject) == "" {
		return nil, fmt.Errorf("%w: sin sujeto", ErrSinPortador)
	}
	user, err := s.usuarioDeIdentidad(ctx, token.Issuer, token.Subject, claims.afirmaciones)
	if errors.Is(err, ErrSinCuenta) {
		return nil, fmt.Errorf("%w: %v", ErrSinPortador, err)
	}
	if err != nil {
		return nil, err
	}
	return s.EstadoDeUsuario(ctx, Usuario{ID: user.ID, Correo: user.Correo, Nombre: user.Nombre})
}

// EstadoDeUsuario devuelve el estado sin sesión de un usuario con sus pertenencias tal como están ahora en la base.
// Sirve para volver a comprobar el rol de quien pidió algo hace un rato, como una dirección de un solo uso.
func (s *Servicio) EstadoDeUsuario(ctx context.Context, usuario Usuario) (*Estado, error) {
	obligados, err := s.BD.Consultas.ObligadosDeUsuario(ctx, usuario.ID)
	if err != nil {
		return nil, err
	}
	estado := &Estado{Usuario: usuario, Obligados: []Obligado{}}
	for _, row := range obligados {
		estado.Obligados = append(estado.Obligados, Obligado{ID: row.ID, NIF: row.Nif, Nombre: nombreCompleto(row.Nombre, row.Apellido1, row.Apellido2), Rol: row.Rol})
	}
	if len(estado.Obligados) == 1 {
		id := estado.Obligados[0].ID
		estado.ObligadoActivo = &id
	}
	return estado, nil
}
