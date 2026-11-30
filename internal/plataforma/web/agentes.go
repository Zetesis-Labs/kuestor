package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
)

type agentesDelPanel struct {
	Agentes   []acceso.Agente `json:"agentes"`
	Modo      string          `json:"modo"`
	Direccion string          `json:"direccion,omitempty"`
	Local     *agenteLocal    `json:"local,omitempty"`
}

type agenteLocal struct {
	ID         string   `json:"id,omitempty"`
	Orden      string   `json:"orden"`
	Argumentos []string `json:"argumentos"`
}

func (s *Servidor) agentesDe(ctx context.Context, estado *acceso.Estado) (agentesDelPanel, error) {
	agentes, err := s.Acceso.Agentes(ctx, estado.Usuario.ID)
	if err != nil {
		return agentesDelPanel{}, err
	}
	respuesta := agentesDelPanel{Agentes: agentes}
	switch {
	case s.Escritorio:
		respuesta.Modo = "local"
		respuesta.Local = &agenteLocal{Orden: s.Ejecutable, Argumentos: []string{"mcp", "-datos", s.Datos}}
		if local, ok := s.agenteLocalDe(); ok {
			id := acceso.IDDeAgente(local.Token)
			for _, agente := range agentes {
				if agente.ID == id {
					respuesta.Local.ID = id
				}
			}
		}
	case s.Acceso.OAuth != nil:
		respuesta.Modo, respuesta.Direccion = "oauth", s.Acceso.OAuth.Recurso()
	}
	return respuesta, nil
}

func (s *Servidor) agentes(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	respuesta, err := s.agentesDe(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

func (s *Servidor) retirarAgente(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede retirar un agente")
		return
	}
	id := r.PathValue("id")
	if err := s.Acceso.RetirarAgente(r.Context(), estado.Usuario.ID, id); errors.Is(err, acceso.ErrSinAgente) {
		texto(w, http.StatusNotFound, "Ese agente no existe o ya se retiró")
		return
	} else if err != nil {
		s.fallo(w, err)
		return
	}
	if s.Escritorio {
		if local, ok := s.agenteLocalDe(); ok && acceso.IDDeAgente(local.Token) == id {
			if err := escritorio.BorrarAgente(s.Datos); err != nil {
				s.fallo(w, err)
				return
			}
		}
	}
	s.log().Printf("agentes: %s retira un agente", estado.Usuario.Correo)
	respuesta, err := s.agentesDe(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

func (s *Servidor) activarAgenteLocal(w http.ResponseWriter, r *http.Request) {
	estado, err := s.Acceso.SesionDe(r.Context(), r)
	if s.sinSesion(w, err) {
		return
	}
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede activar los agentes de este equipo")
		return
	}
	if anterior, ok := s.agenteLocalDe(); ok {
		if err := s.Acceso.RetirarAgente(r.Context(), estado.Usuario.ID, acceso.IDDeAgente(anterior.Token)); err != nil && !errors.Is(err, acceso.ErrSinAgente) {
			s.fallo(w, err)
			return
		}
	}
	token, err := s.Acceso.AbrirAgenteLocal(r.Context(), estado.Usuario.ID)
	if err != nil {
		s.fallo(w, err)
		return
	}
	if err := escritorio.GuardarAgente(s.Datos, escritorio.AgenteLocal{Puerto: s.PuertoLocal, Token: token}); err != nil {
		if retirada := s.Acceso.RetirarAgente(r.Context(), estado.Usuario.ID, acceso.IDDeAgente(token)); retirada != nil {
			s.log().Printf("agentes: no se pudo retirar la sesión que no llegó a su fichero: %v", retirada)
		}
		s.fallo(w, err)
		return
	}
	s.log().Printf("agentes: %s activa los agentes de este equipo", estado.Usuario.Correo)
	respuesta, err := s.agentesDe(r.Context(), estado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// RenovarAgenteLocal deja el puerto de este arranque en el fichero del agente de este equipo y renueva su sesión. Si
// la sesión ya no existe o el fichero no se puede usar, lo quita: el puente dirá que hay que volver a activarlos. Un
// fallo de lectura o de la base no quita nada.
func (s *Servidor) RenovarAgenteLocal(ctx context.Context) error {
	local, err := escritorio.LeerAgente(s.Datos)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err == nil {
		_, err = s.Acceso.SesionDeAgente(ctx, local.Token)
	}
	if errors.Is(err, escritorio.ErrAgenteDanado) || errors.Is(err, acceso.ErrSinPortador) {
		if borrado := escritorio.BorrarAgente(s.Datos); borrado != nil {
			return errors.Join(err, borrado)
		}
		return fmt.Errorf("los agentes de este equipo se desactivan: %w", err)
	}
	if err != nil {
		return err
	}
	local.Puerto = s.PuertoLocal
	return escritorio.GuardarAgente(s.Datos, local)
}

func (s *Servidor) agenteLocalDe() (escritorio.AgenteLocal, bool) {
	local, err := escritorio.LeerAgente(s.Datos)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		s.log().Printf("agentes de este equipo: %v", err)
	}
	return local, err == nil
}
