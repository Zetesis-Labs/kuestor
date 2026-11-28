// Package config lee la configuración del producto de las variables de entorno KUESTOR_*. Un despliegue hecho antes
// del cambio de nombre sigue arrancando con sus variables AGRESS_*: mandan sobre las KUESTOR_* que trae la imagen, y
// si no fijaba el cubo conserva el que usaba por defecto.
package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Config struct {
	ClaveSQLite    []byte
	SQLite         string
	BDURL          string
	ObjetosCarpeta string
	S3Endpoint     string
	S3Region       string
	S3Cubo         string
	S3Clave        string
	S3Secreto      string
	ClaveSecretos  []byte
	Trabajo        string
	Direccion      string
	Panel          string
	CookieSegura   bool
	OIDCEmisor     string
	OIDCCliente    string
	OIDCSecreto    string
	OIDCNombre     string
	URLPublica     string
	MCPAudiencia   string
	// MCPSolicitantes son los clientes del proveedor que pueden pedir tokens para el MCP (la pasarela).
	MCPSolicitantes []string
	// Anteriores son las variables leídas con el prefijo AGRESS_, para avisar de que hay que renombrarlas.
	Anteriores []string
}

// Cargar lee las variables y valida las obligatorias.
func Cargar() (Config, error) {
	l := &lector{}
	entorno, valor := l.entorno, l.valor
	c := Config{
		BDURL:          entorno("BD_URL"),
		ObjetosCarpeta: entorno("OBJETOS_CARPETA"),
		S3Endpoint:     entorno("S3_ENDPOINT"),
		S3Region:       valor("S3_REGION", "us-east-1"),
		S3Cubo:         valor("S3_CUBO", ""),
		S3Clave:        entorno("S3_CLAVE"),
		S3Secreto:      entorno("S3_SECRETO"),
		Trabajo:        valor("TRABAJO", ".trabajo"),
		Direccion:      valor("DIRECCION", "127.0.0.1:5180"),
		Panel:          valor("PANEL", "panel/dist"),
		CookieSegura:   entorno("COOKIE_SEGURA") == "1",
		OIDCEmisor:     valor("OIDC_EMISOR", ""),
		OIDCCliente:    valor("OIDC_CLIENTE", ""),
		OIDCSecreto:    entorno("OIDC_SECRETO"),
		OIDCNombre:     valor("OIDC_NOMBRE", "SSO"),
		URLPublica:     strings.TrimRight(valor("URL_PUBLICA", ""), "/"),
		MCPAudiencia:   valor("MCP_AUDIENCIA", ""),
	}
	for _, solicitante := range strings.Split(entorno("MCP_SOLICITANTES"), ",") {
		if solicitante = strings.TrimSpace(solicitante); solicitante != "" {
			c.MCPSolicitantes = append(c.MCPSolicitantes, solicitante)
		}
	}
	var missing []string
	if c.BDURL == "" {
		missing = append(missing, "KUESTOR_BD_URL")
	}
	if c.ObjetosCarpeta == "" {
		if c.S3Clave == "" {
			missing = append(missing, "KUESTOR_S3_CLAVE")
		}
		if c.S3Secreto == "" {
			missing = append(missing, "KUESTOR_S3_SECRETO")
		}
	} else {
		for _, carpeta := range []string{c.Trabajo, c.Panel} {
			solapan, err := carpetasSolapadas(c.ObjetosCarpeta, carpeta)
			if err != nil {
				return c, fmt.Errorf("comprobar la carpeta de objetos: %w", err)
			}
			if solapan {
				return c, fmt.Errorf("KUESTOR_OBJETOS_CARPETA debe estar separada del panel y del árbol de trabajo")
			}
		}
	}
	if c.OIDCEmisor != "" {
		for _, item := range []struct{ name, value string }{{"KUESTOR_OIDC_CLIENTE", c.OIDCCliente}, {"KUESTOR_URL_PUBLICA", c.URLPublica}} {
			if item.value == "" {
				missing = append(missing, item.name+" (con KUESTOR_OIDC_EMISOR)")
			}
		}
	}
	if c.MCPAudiencia != "" {
		if c.OIDCEmisor == "" {
			missing = append(missing, "KUESTOR_OIDC_EMISOR (con KUESTOR_MCP_AUDIENCIA)")
		}
		if len(c.MCPSolicitantes) == 0 {
			missing = append(missing, "KUESTOR_MCP_SOLICITANTES (con KUESTOR_MCP_AUDIENCIA)")
		}
		if c.URLPublica == "" {
			missing = append(missing, "KUESTOR_URL_PUBLICA (con KUESTOR_MCP_AUDIENCIA)")
		}
	}
	raw := entorno("CLAVE_SECRETOS")
	if raw == "" {
		missing = append(missing, "KUESTOR_CLAVE_SECRETOS")
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("faltan variables de entorno: %s", strings.Join(missing, ", "))
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil || len(key) != 32 {
		return c, fmt.Errorf("KUESTOR_CLAVE_SECRETOS debe ser 32 bytes en base64 (openssl rand -base64 32)")
	}
	c.ClaveSecretos = key
	if c.S3Cubo == "" {
		c.S3Cubo = "kuestor"
		if len(l.anteriores) > 0 {
			c.S3Cubo = "agress"
		}
	}
	sort.Strings(l.anteriores)
	c.Anteriores = l.anteriores
	return c, nil
}

func carpetasSolapadas(primera, segunda string) (bool, error) {
	a, err := rutaFisica(primera)
	if err != nil {
		return false, err
	}
	b, err := rutaFisica(segunda)
	if err != nil {
		return false, err
	}
	if !strings.EqualFold(filepath.VolumeName(a), filepath.VolumeName(b)) {
		return false, nil
	}
	rel, err := filepath.Rel(a, b)
	if err != nil {
		return false, err
	}
	if rel == "." || filepath.IsLocal(rel) {
		return true, nil
	}
	rel, err = filepath.Rel(b, a)
	return filepath.IsLocal(rel), err
}

func rutaFisica(ruta string) (string, error) {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return "", err
	}
	fisica, err := filepath.EvalSymlinks(abs)
	if !os.IsNotExist(err) || filepath.Dir(abs) == abs {
		return fisica, err
	}
	padre, err := rutaFisica(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	return filepath.Join(padre, filepath.Base(abs)), nil
}

const prefijo, prefijoAnterior = "KUESTOR_", "AGRESS_"

type lector struct{ anteriores []string }

func (l *lector) entorno(nombre string) string {
	if v := os.Getenv(prefijoAnterior + nombre); v != "" {
		l.anteriores = append(l.anteriores, prefijoAnterior+nombre)
		return v
	}
	return os.Getenv(prefijo + nombre)
}

func (l *lector) valor(nombre, defecto string) string {
	if v := strings.TrimSpace(l.entorno(nombre)); v != "" {
		return v
	}
	return defecto
}
