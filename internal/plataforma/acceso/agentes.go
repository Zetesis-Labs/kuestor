package acceso

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

const prefijoAgente = "agente:"

// NombreAgenteLocal es el agente del escritorio, el que lanza el puente local.
const NombreAgenteLocal = "Este equipo"

// ErrSinAgente indica que la sesión de agente pedida no existe o no es del usuario.
var ErrSinAgente = errors.New("ese agente no existe o no es tuyo")

// Agente es una sesión de agente tal como la ve su dueño en el panel.
type Agente struct {
	ID        string    `json:"id"`
	Nombre    string    `json:"nombre"`
	CreadoEl  time.Time `json:"creado_el"`
	UltimaVez time.Time `json:"ultima_vez"`
	CaducaEl  time.Time `json:"caduca_el"`
}

// AgenteDe reconoce a quien llama al MCP: una sesión de agente o, si hay pasarela, un token del proveedor (un JWT).
func (s *Servicio) AgenteDe(ctx context.Context, r *http.Request) (*Estado, error) {
	token, err := tokenDe(r)
	if err != nil {
		return nil, err
	}
	if strings.Count(token, ".") == 2 {
		return s.sesionDeProveedor(ctx, token)
	}
	return s.SesionDeAgente(ctx, token)
}

// SesionDeAgente devuelve el estado del usuario de una sesión de agente y la renueva: caduca tras 30 días sin usarse.
func (s *Servicio) SesionDeAgente(ctx context.Context, token string) (*Estado, error) {
	if !TokenValido(token) {
		return nil, fmt.Errorf("%w: el token no es de Kuestor", ErrSinPortador)
	}
	session, err := s.BD.Consultas.SesionPorID(ctx, prefijoAgente+IDDeToken(token))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: sesión de agente desconocida o retirada", ErrSinPortador)
	}
	if err != nil {
		return nil, err
	}
	if !session.CaducaEl.Time.After(s.now()) {
		_ = s.BD.Consultas.BorrarSesion(ctx, session.ID)
		return nil, fmt.Errorf("%w: sesión de agente caducada", ErrSinPortador)
	}
	if err := s.BD.Consultas.RenovarSesion(ctx, consultas.RenovarSesionParams{ID: session.ID, CaducaEl: s.caducidad()}); err != nil {
		return nil, err
	}
	user, err := s.BD.Consultas.UsuarioPorID(ctx, session.UsuarioID)
	if err != nil {
		return nil, err
	}
	estado, err := s.EstadoDeUsuario(ctx, Usuario{ID: user.ID, Correo: user.Correo, Nombre: user.Nombre})
	if err != nil {
		return nil, err
	}
	estado.sesion = session.ID
	return estado, nil
}

func (s *Servicio) caducidad() pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: s.now().Add(duracion), Valid: true}
}

func (s *Servicio) abrirAgente(ctx context.Context, usuario uuid.UUID, nombre string) (string, error) {
	token, id, err := NuevoToken()
	if err != nil {
		return "", err
	}
	if _, err := s.BD.Consultas.CrearSesion(ctx, consultas.CrearSesionParams{ID: prefijoAgente + id, UsuarioID: usuario,
		CaducaEl: s.caducidad(), Agente: pgtype.Text{String: nombre, Valid: true}}); err != nil {
		return "", err
	}
	return token, nil
}

// CanjearOAuth atiende una petición de token (RFC 6749, 4.1.3): consume el código y abre la sesión de agente del
// usuario que lo autorizó. Devuelve el token y los segundos que dura sin usarse.
func (s *Servicio) CanjearOAuth(ctx context.Context, q url.Values) (string, int, error) {
	if s.OAuth == nil {
		return "", 0, errorOAuth("invalid_request", "este servidor no tiene entrada OAuth")
	}
	usuario, nombre, err := s.OAuth.canjear(q, s.now())
	if err != nil {
		return "", 0, err
	}
	token, err := s.abrirAgente(ctx, usuario, nombre)
	if err != nil {
		return "", 0, err
	}
	return token, int(duracion.Seconds()), nil
}

// AutorizarOAuth emite el código para el usuario de la sesión del panel y devuelve la dirección de vuelta.
func (s *Servicio) AutorizarOAuth(estado *Estado, solicitud SolicitudOAuth) (string, error) {
	return s.OAuth.Autorizar(estado.Usuario.ID, solicitud, s.now())
}

// AbrirAgenteLocal abre la sesión del agente de este equipo para el usuario y devuelve su token.
func (s *Servicio) AbrirAgenteLocal(ctx context.Context, usuario uuid.UUID) (string, error) {
	return s.abrirAgente(ctx, usuario, NombreAgenteLocal)
}

// IDDeAgente es la clave en la base de la sesión de agente de un token.
func IDDeAgente(token string) string { return prefijoAgente + IDDeToken(token) }

// Agentes lista las sesiones de agente vigentes del usuario, la más reciente primero.
func (s *Servicio) Agentes(ctx context.Context, usuario uuid.UUID) ([]Agente, error) {
	filas, err := s.BD.Consultas.AgentesDeUsuario(ctx, usuario)
	if err != nil {
		return nil, err
	}
	agentes := []Agente{}
	for _, fila := range filas {
		if fila.CaducaEl.Time.After(s.now()) {
			agentes = append(agentes, Agente{ID: fila.ID, Nombre: fila.Agente.String, CreadoEl: fila.CreadaEl.Time,
				UltimaVez: fila.UltimaVez.Time, CaducaEl: fila.CaducaEl.Time})
		}
	}
	return agentes, nil
}

// RetirarAgente cierra una sesión de agente del usuario.
func (s *Servicio) RetirarAgente(ctx context.Context, usuario uuid.UUID, id string) error {
	if !strings.HasPrefix(id, prefijoAgente) {
		return ErrSinAgente
	}
	session, err := s.BD.Consultas.SesionPorID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || err == nil && (session.UsuarioID != usuario || !session.Agente.Valid) {
		return ErrSinAgente
	}
	if err != nil {
		return err
	}
	return s.BD.Consultas.BorrarSesion(ctx, id)
}
