package acceso

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

const (
	NombreCookie = "kuestor_sesion"
	duracion     = 30 * 24 * time.Hour
)

// ErrCredenciales se devuelve cuando correo o contraseña no cuadran, sin distinguir cuál.
var ErrCredenciales = errors.New("correo o contraseña incorrectos")

// hashFicticio iguala el tiempo de respuesta cuando el correo no existe, para que no se pueda enumerar.
var hashFicticio, _ = HashContrasena("contraseña ficticia para igualar tiempos")

// ErrSinSesion indica que la petición no trae una sesión válida.
var ErrSinSesion = errors.New("sin sesión")

// Servicio gestiona usuarios y sesiones sobre la base de datos.
type Servicio struct {
	escritorio   viajesEscritorio
	BD           *bd.BD
	CookieSegura bool
	Ahora        func() time.Time
	// OIDC es el proveedor de identidad externo; sin él solo se entra con contraseña.
	OIDC *OIDC
	// Portador reconoce tokens de acceso del proveedor canjeados por una pasarela para el MCP (ADR 0018).
	Portador *Portador
	// OAuth es la entrada OAuth propia del MCP (ADR 0023); sin ella los agentes no se autorizan en este servidor.
	OAuth *OAuth
}

// Obligado es cada obligado al que el usuario tiene acceso, con su rol.
type Obligado struct {
	ID     uuid.UUID `json:"id"`
	NIF    string    `json:"nif"`
	Nombre string    `json:"nombre"`
	Rol    string    `json:"rol"`
}

// Usuario es la identidad que entró.
type Usuario struct {
	ID     uuid.UUID `json:"id"`
	Correo string    `json:"correo"`
	Nombre string    `json:"nombre"`
}

// Estado es la sesión tal como la ve el panel.
type Estado struct {
	Usuario        Usuario    `json:"usuario"`
	Obligados      []Obligado `json:"obligados"`
	ObligadoActivo *uuid.UUID `json:"obligado_activo"`
	sesion         string
}

// SesionID es el identificador interno de la sesión.
func (e *Estado) SesionID() string { return e.sesion }

// RolEn devuelve el rol del usuario en un obligado, o vacío si no pertenece.
func (e *Estado) RolEn(obligado uuid.UUID) string {
	for _, item := range e.Obligados {
		if item.ID == obligado {
			return item.Rol
		}
	}
	return ""
}

func (s *Servicio) now() time.Time {
	if s.Ahora != nil {
		return s.Ahora()
	}
	return time.Now()
}

// CrearUsuario da de alta un usuario con contraseña; el correo se normaliza en minúsculas.
func (s *Servicio) CrearUsuario(ctx context.Context, correo, nombre, contrasena string) (consultas.Usuario, error) {
	hash, err := HashContrasena(contrasena)
	if err != nil {
		return consultas.Usuario{}, err
	}
	return s.BD.Consultas.CrearUsuario(ctx, consultas.CrearUsuarioParams{ID: bd.NuevoID(), Correo: normalizar(correo), Nombre: nombre,
		HashContrasena: pgtype.Text{String: hash, Valid: true}})
}

// CambiarContrasena fija una contraseña nueva.
func (s *Servicio) CambiarContrasena(ctx context.Context, usuario uuid.UUID, contrasena string) error {
	hash, err := HashContrasena(contrasena)
	if err != nil {
		return err
	}
	if err := s.BD.Consultas.CambiarContrasena(ctx, consultas.CambiarContrasenaParams{ID: usuario, HashContrasena: pgtype.Text{String: hash, Valid: true}}); err != nil {
		return err
	}
	return s.BD.Consultas.BorrarSesionesDeUsuario(ctx, usuario)
}

// Limpiar borra las sesiones caducadas; se llama al arrancar el servidor.
func (s *Servicio) Limpiar(ctx context.Context) (int64, error) {
	return s.BD.Consultas.BorrarSesionesCaducadas(ctx)
}

// Entrar comprueba las credenciales, abre una sesión y devuelve su estado y la cookie que la identifica.
func (s *Servicio) Entrar(ctx context.Context, correo, contrasena string) (*Estado, *http.Cookie, error) {
	user, err := s.BD.Consultas.UsuarioPorCorreo(ctx, normalizar(correo))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !user.HashContrasena.Valid) {
		ComprobarContrasena(hashFicticio, contrasena)
		return nil, nil, ErrCredenciales
	}
	if err != nil {
		return nil, nil, err
	}
	if !ComprobarContrasena(user.HashContrasena.String, contrasena) {
		return nil, nil, ErrCredenciales
	}
	return s.abrir(ctx, user)
}

func (s *Servicio) abrir(ctx context.Context, user consultas.Usuario) (*Estado, *http.Cookie, error) {
	token, id, err := NuevoToken()
	if err != nil {
		return nil, nil, err
	}
	obligados, err := s.BD.Consultas.ObligadosDeUsuario(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	var active uuid.NullUUID
	if len(obligados) == 1 {
		active = uuid.NullUUID{UUID: obligados[0].ID, Valid: true}
	}
	session, err := s.BD.Consultas.CrearSesion(ctx, consultas.CrearSesionParams{ID: id, UsuarioID: user.ID, ObligadoActivo: active,
		CaducaEl: pgtype.Timestamptz{Time: s.now().Add(duracion), Valid: true}})
	if err != nil {
		return nil, nil, err
	}
	return s.estado(user, obligados, session), s.cookie(token, s.now().Add(duracion)), nil
}

// SesionDe lee la cookie de la petición y devuelve el estado de la sesión, o ErrSinSesion.
func (s *Servicio) SesionDe(ctx context.Context, r *http.Request) (*Estado, error) {
	cookie, err := r.Cookie(NombreCookie)
	if err != nil || cookie.Value == "" {
		return nil, ErrSinSesion
	}
	session, err := s.BD.Consultas.SesionPorID(ctx, IDDeToken(cookie.Value))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSinSesion
	}
	if err != nil {
		return nil, err
	}
	if !session.CaducaEl.Time.After(s.now()) {
		_ = s.BD.Consultas.BorrarSesion(ctx, session.ID)
		return nil, ErrSinSesion
	}
	user, err := s.BD.Consultas.UsuarioPorID(ctx, session.UsuarioID)
	if err != nil {
		return nil, err
	}
	obligados, err := s.BD.Consultas.ObligadosDeUsuario(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	_ = s.BD.Consultas.TocarSesion(ctx, session.ID)
	return s.estado(user, obligados, session), nil
}

// FijarObligado cambia el obligado activo de la sesión si el usuario pertenece a él.
func (s *Servicio) FijarObligado(ctx context.Context, estado *Estado, obligado uuid.UUID) error {
	if estado.RolEn(obligado) == "" {
		return fmt.Errorf("el usuario no tiene acceso a ese obligado")
	}
	if err := s.BD.Consultas.FijarObligadoActivo(ctx, consultas.FijarObligadoActivoParams{ID: estado.sesion, ObligadoActivo: uuid.NullUUID{UUID: obligado, Valid: true}}); err != nil {
		return err
	}
	estado.ObligadoActivo = &obligado
	return nil
}

// Salir borra la sesión y devuelve la cookie que la anula en el navegador.
func (s *Servicio) Salir(ctx context.Context, estado *Estado) (*http.Cookie, error) {
	if estado != nil {
		if err := s.BD.Consultas.BorrarSesion(ctx, estado.sesion); err != nil {
			return nil, err
		}
	}
	return s.cookie("", time.Unix(0, 0)), nil
}

func (s *Servicio) estado(user consultas.Usuario, rows []consultas.ObligadosDeUsuarioRow, session consultas.Sesion) *Estado {
	estado := &Estado{Usuario: Usuario{ID: user.ID, Correo: user.Correo, Nombre: user.Nombre}, Obligados: []Obligado{}, sesion: session.ID}
	for _, row := range rows {
		estado.Obligados = append(estado.Obligados, Obligado{ID: row.ID, NIF: row.Nif, Nombre: nombreCompleto(row.Nombre, row.Apellido1, row.Apellido2), Rol: row.Rol})
	}
	if session.ObligadoActivo.Valid && estado.RolEn(session.ObligadoActivo.UUID) != "" {
		id := session.ObligadoActivo.UUID
		estado.ObligadoActivo = &id
	}
	return estado
}

func (s *Servicio) cookie(value string, expires time.Time) *http.Cookie {
	return &http.Cookie{Name: NombreCookie, Value: value, Path: "/", HttpOnly: true, Secure: s.CookieSegura,
		SameSite: http.SameSiteStrictMode, Expires: expires}
}

func nombreCompleto(parts ...string) string {
	var out []string
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, " ")
}

func normalizar(correo string) string { return strings.ToLower(strings.TrimSpace(correo)) }
