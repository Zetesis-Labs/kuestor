package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
)

const rutaContrasena = "/archivo/lroe/contrasena"

var rutasConContrasena = map[string]bool{
	"/archivo/lroe/sincronizar":       true,
	"/archivo/lroe/enviar":            true,
	"/archivo/lroe/conciliar":         true,
	"/archivo/iva/borrador/solicitar": true,
	"/archivo/iva/borrador/recoger":   true,
}

func usaContrasena(ruta string) bool { return rutasConContrasena[ruta] }

// vedadoPorMCP dice qué escrituras son actos del titular en el panel y no se admiten por MCP (ADR 0018): el
// certificado y los borradores oficiales del IVA. El envío real al LROE se veda aparte, mirando el cuerpo.
func vedadoPorMCP(ruta string) bool {
	return ruta == "/archivo/lroe/certificado" || strings.HasPrefix(ruta, "/archivo/iva/borrador/")
}

// contrasenaCertificado atiende la contraseña guardada del certificado (ADR 0017): GET dice si hay una, POST la guarda
// tras comprobar que abre el certificado y DELETE la borra. Guardar y borrar son del titular y solo desde el panel. La
// contraseña nunca se devuelve.
func (s *Servidor) contrasenaCertificado(w http.ResponseWriter, r *http.Request, estado *acceso.Estado, origen string) {
	obligado := *estado.ObligadoActivo
	if r.Method == http.MethodGet {
		guardada, err := s.Instancia.LeerSecreto(r.Context(), obligado, instancia.SecretoContrasena)
		if err != nil {
			s.fallo(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, map[string]bool{"guardada": guardada != nil})
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		texto(w, http.StatusMethodNotAllowed, "La contraseña guardada se consulta con GET, se guarda con POST y se borra con DELETE")
		return
	}
	if origen != "" || !desdePanel(r) {
		texto(w, http.StatusForbidden, "Solo el panel puede guardar o borrar la contraseña del certificado")
		return
	}
	if estado.RolEn(obligado) != "titular" {
		texto(w, http.StatusForbidden, "Solo el titular puede guardar o borrar la contraseña del certificado")
		return
	}
	if r.Method == http.MethodDelete {
		if err := s.Instancia.BorrarSecreto(r.Context(), obligado, instancia.SecretoContrasena); err != nil {
			s.fallo(w, err)
			return
		}
		s.log().Printf("contraseña del certificado de %s borrada por %s", obligado, estado.Usuario.Correo)
		escribirJSON(w, http.StatusOK, map[string]bool{"guardada": false})
		return
	}
	var pedido struct {
		Contrasena string `json:"contrasena"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&pedido); err != nil || pedido.Contrasena == "" {
		texto(w, http.StatusBadRequest, "Falta la contraseña del certificado")
		return
	}
	space, err := s.espacio(context.WithoutCancel(r.Context()), obligado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	titular, err := lroeapi.Leer(space.secretos.DirCertificado)
	if err != nil {
		s.fallo(w, err)
		return
	}
	if titular == nil {
		texto(w, http.StatusConflict, "Sube antes el certificado")
		return
	}
	if _, err := lroeapi.ConectarA(space.secretos.DirCertificado, pedido.Contrasena, lroeapi.Consulta); err != nil {
		texto(w, http.StatusBadRequest, "La contraseña no abre el certificado guardado: "+err.Error())
		return
	}
	if err := s.Instancia.GuardarSecreto(r.Context(), obligado, instancia.SecretoContrasena, []byte(pedido.Contrasena)); err != nil {
		s.fallo(w, err)
		return
	}
	s.log().Printf("contraseña del certificado de %s guardada por %s", obligado, estado.Usuario.Correo)
	escribirJSON(w, http.StatusOK, map[string]bool{"guardada": true})
}

// conContrasenaGuardada prepara una petición que necesita la contraseña del certificado. Desde el panel, si el cuerpo
// no la trae, pone la guardada. Por MCP nunca se acepta la del cuerpo: se usa la guardada o se rechaza, y un envío al
// LROE que no sea de pruebas se rechaza siempre. Devuelve false si ya respondió.
func (s *Servidor) conContrasenaGuardada(w http.ResponseWriter, r *http.Request, estado *acceso.Estado, origen string) (*http.Request, bool) {
	crudo, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		texto(w, http.StatusBadRequest, "Cuerpo ilegible")
		return r, false
	}
	var cuerpo map[string]json.RawMessage
	if err := json.Unmarshal(crudo, &cuerpo); err != nil || cuerpo == nil {
		if origen != "" {
			texto(w, http.StatusBadRequest, "El cuerpo debe ser un objeto JSON")
			return r, false
		}
		r.Body = io.NopCloser(bytes.NewReader(crudo))
		return r, true
	}
	if origen != "" {
		for clave := range cuerpo {
			if clave != strings.ToLower(clave) {
				texto(w, http.StatusBadRequest, "Campo desconocido «"+clave+"»")
				return r, false
			}
		}
	}
	if origen != "" && r.URL.Path == "/archivo/lroe/enviar" {
		var pruebas bool
		if json.Unmarshal(cuerpo["pruebas"], &pruebas) != nil || !pruebas {
			texto(w, http.StatusForbidden, "Por MCP no hay envío real al LROE: lo acciona el titular en el panel. Por MCP solo se ensaya en el entorno de pruebas")
			return r, false
		}
	}
	var recibida string
	json.Unmarshal(cuerpo["contrasena"], &recibida)
	if origen == "" && recibida != "" {
		r.Body = io.NopCloser(bytes.NewReader(crudo))
		return r, true
	}
	obligado := *estado.ObligadoActivo
	guardada, err := s.Instancia.LeerSecreto(r.Context(), obligado, instancia.SecretoContrasena)
	if err != nil {
		s.fallo(w, err)
		return r, false
	}
	if guardada == nil {
		if origen != "" {
			texto(w, http.StatusConflict, "No hay contraseña del certificado guardada. El titular puede guardarla en el panel (Conexiones › Certificado); por MCP no se acepta como argumento")
			return r, false
		}
		r.Body = io.NopCloser(bytes.NewReader(crudo))
		return r, true
	}
	quien := estado.Usuario.Correo
	if origen != "" {
		quien = origen
	}
	s.log().Printf("contraseña guardada del certificado de %s usada por %s para %s", obligado, quien, r.URL.Path)
	cuerpo["contrasena"], _ = json.Marshal(string(guardada))
	nuevo, _ := json.Marshal(cuerpo)
	r.Body = io.NopCloser(bytes.NewReader(nuevo))
	r.ContentLength = int64(len(nuevo))
	return r, true
}
