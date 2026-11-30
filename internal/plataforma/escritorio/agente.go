package escritorio

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// FicheroAgente es el fichero de la carpeta de datos con el que el puente local llega al MCP de la ventana
// (ADR 0023). Solo existe si la persona activó los agentes de este equipo.
const FicheroAgente = "mcp-local.json"

// ErrAgenteDanado indica que el fichero del agente local existe pero no se puede usar.
var ErrAgenteDanado = errors.New(FicheroAgente + " está dañado")

// AgenteLocal es lo que el puente necesita: el puerto del arranque en curso y el token de la sesión de agente.
type AgenteLocal struct {
	Puerto int    `json:"puerto"`
	Token  string `json:"token"`
}

// LeerAgente lee el fichero del agente local; si no existe, el error es os.ErrNotExist, y si no se puede usar,
// ErrAgenteDanado. Cualquier otro error es de lectura y puede ser pasajero.
func LeerAgente(datos string) (AgenteLocal, error) {
	contenido, err := os.ReadFile(filepath.Join(datos, FicheroAgente))
	if err != nil {
		return AgenteLocal{}, err
	}
	var agente AgenteLocal
	if err := json.Unmarshal(contenido, &agente); err != nil || agente.Token == "" || agente.Puerto < 1 || agente.Puerto > 65535 {
		return AgenteLocal{}, ErrAgenteDanado
	}
	return agente, nil
}

// GuardarAgente escribe el fichero del agente local, legible solo por su dueño.
func GuardarAgente(datos string, agente AgenteLocal) error {
	contenido, err := json.Marshal(agente)
	if err != nil {
		return err
	}
	return guardarPrivado(filepath.Join(datos, FicheroAgente), contenido)
}

// BorrarAgente quita el fichero del agente local, si está.
func BorrarAgente(datos string) error {
	err := os.Remove(filepath.Join(datos, FicheroAgente))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
