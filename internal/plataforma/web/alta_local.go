package web

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
)

type altaLocal struct {
	Token      string
	NIF        string
	Nombre     string
	Correo     string
	Contrasena string
}

var errYaConfigurada = errors.New("la instancia ya tiene un usuario")

func (s *Servidor) altaLocal(w http.ResponseWriter, r *http.Request) {
	var alta altaLocal
	if !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede configurar la instancia")
		return
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&alta); err != nil {
		texto(w, http.StatusBadRequest, "Datos de alta inválidos")
		return
	}
	s.altaLocalMu.Lock()
	defer s.altaLocalMu.Unlock()
	if s.TokenAltaLocal == "" {
		texto(w, http.StatusConflict, errYaConfigurada.Error())
		return
	}
	if subtle.ConstantTimeCompare([]byte(alta.Token), []byte(s.TokenAltaLocal)) != 1 {
		texto(w, http.StatusForbidden, "Vuelve a abrir la ventana de Kuestor para configurar esta instancia")
		return
	}
	alta.Correo = strings.TrimSpace(alta.Correo)
	correo, err := mail.ParseAddress(alta.Correo)
	if err != nil || correo.Address != alta.Correo || strings.TrimSpace(alta.NIF) == "" || strings.TrimSpace(alta.Nombre) == "" || len(alta.Contrasena) < 8 {
		texto(w, http.StatusBadRequest, "Indica el NIF, el nombre del obligado, un correo y una contraseña de al menos 8 caracteres")
		return
	}
	err = s.crearTitularLocal(r.Context(), alta)
	if errors.Is(err, errYaConfigurada) {
		texto(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		s.fallo(w, err)
		return
	}
	s.TokenAltaLocal = ""
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servidor) crearTitularLocal(ctx context.Context, alta altaLocal) error {
	return s.Instancia.BD.EnTransaccion(ctx, func(q consultas.Queries) error {
		usuarios, err := q.ListarUsuarios(ctx)
		if err != nil {
			return err
		}
		if len(usuarios) != 0 {
			return errYaConfigurada
		}
		base := &bd.BD{Consultas: q}
		usuariosLocales := acceso.Servicio{BD: base}
		titular, err := usuariosLocales.CrearUsuario(ctx, alta.Correo, "", alta.Contrasena)
		if err != nil {
			return err
		}
		datos := instancia.Servicio{BD: base, Objetos: s.Instancia.Objetos}
		obligado, err := datos.CrearObligado(ctx, instancia.Alta{NIF: alta.NIF, Nombre: alta.Nombre})
		if err != nil {
			return err
		}
		_, err = q.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: titular.ID, ObligadoID: obligado.ID, Rol: "titular"})
		return err
	})
}
