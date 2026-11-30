package escritorio

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"
)

const maximoRespuestaPuente = 64 << 20

// Puente pasa al MCP de la ventana abierta los mensajes JSON-RPC que el cliente MCP escribe en la entrada, uno por
// línea, y escribe sus respuestas en la salida (ADR 0023). Relee el fichero del agente en cada mensaje porque la
// ventana cambia de puerto en cada arranque. Termina cuando se cierra la entrada.
func Puente(ctx context.Context, entrada io.Reader, salida io.Writer, datos string, cliente *http.Client) error {
	p := &puente{datos: datos, cliente: cliente, salida: bufio.NewWriter(salida)}
	lector := bufio.NewReader(entrada)
	for {
		linea, err := lector.ReadBytes('\n')
		if mensaje := bytes.TrimSpace(linea); len(mensaje) > 0 {
			if fallo := p.reenviar(ctx, mensaje); fallo != nil {
				return fallo
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

type puente struct {
	datos   string
	cliente *http.Client
	salida  *bufio.Writer
	version string
}

func (p *puente) reenviar(ctx context.Context, mensaje []byte) error {
	var cabecera struct {
		ID     json.RawMessage `json:"id"`
		Metodo string          `json:"method"`
	}
	if err := json.Unmarshal(mensaje, &cabecera); err != nil {
		return p.error(json.RawMessage("null"), -32700, "El mensaje no es JSON-RPC: "+err.Error())
	}
	peticion := len(cabecera.ID) > 0 && string(cabecera.ID) != "null" && cabecera.Metodo != ""
	responder := func(texto string) error {
		if !peticion {
			return nil
		}
		return p.error(cabecera.ID, -32000, texto)
	}
	agente, err := LeerAgente(p.datos)
	if errors.Is(err, os.ErrNotExist) {
		return responder("Los agentes de este equipo no están activados: actívalos en Kuestor, en Conexiones › Agentes.")
	}
	if err != nil {
		return responder("No se puede leer el acceso de los agentes de este equipo: " + err.Error())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/mcp", agente.Puerto), bytes.NewReader(mensaje))
	if err != nil {
		return responder(err.Error())
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+agente.Token)
	if p.version != "" {
		req.Header.Set("MCP-Protocol-Version", p.version)
	}
	resp, err := p.cliente.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return responder("Kuestor no está abierto en este equipo: ábrelo y vuelve a intentarlo.")
	}
	defer resp.Body.Close()
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoRespuestaPuente))
	if err != nil {
		return responder("Kuestor cortó la respuesta: " + err.Error())
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return responder("Kuestor ya no reconoce el acceso de este equipo: vuelve a activar los agentes en Conexiones › Agentes.")
	case resp.StatusCode == http.StatusAccepted || resp.StatusCode == http.StatusNoContent:
		return nil
	case resp.StatusCode != http.StatusOK:
		return responder(fmt.Sprintf("Kuestor respondió %d: %s", resp.StatusCode, recortar(string(cuerpo))))
	}
	tipo, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	mensajes := [][]byte{cuerpo}
	if tipo == "text/event-stream" {
		mensajes = datosDeEventos(cuerpo)
	}
	if len(mensajes) == 0 {
		return responder("Kuestor respondió sin contenido.")
	}
	for _, respuesta := range mensajes {
		if !json.Valid(respuesta) {
			return responder("Kuestor respondió algo que no es JSON: " + recortar(string(respuesta)))
		}
	}
	for _, respuesta := range mensajes {
		if cabecera.Metodo == "initialize" {
			p.recordarVersion(respuesta)
		}
		if err := p.escribir(respuesta); err != nil {
			return err
		}
	}
	return nil
}

func (p *puente) recordarVersion(respuesta []byte) {
	var inicio struct {
		Resultado struct {
			Version string `json:"protocolVersion"`
		} `json:"result"`
	}
	if json.Unmarshal(respuesta, &inicio) == nil && inicio.Resultado.Version != "" {
		p.version = inicio.Resultado.Version
	}
}

func (p *puente) escribir(mensaje []byte) error {
	var compacto bytes.Buffer
	if err := json.Compact(&compacto, mensaje); err != nil {
		return fmt.Errorf("respuesta de Kuestor ilegible: %w", err)
	}
	compacto.WriteByte('\n')
	if _, err := p.salida.Write(compacto.Bytes()); err != nil {
		return err
	}
	return p.salida.Flush()
}

func (p *puente) error(id json.RawMessage, codigo int, texto string) error {
	mensaje, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": codigo, "message": texto}})
	if err != nil {
		return err
	}
	return p.escribir(mensaje)
}

func datosDeEventos(cuerpo []byte) [][]byte {
	var mensajes [][]byte
	var actual []string
	cerrar := func() {
		if len(actual) > 0 {
			mensajes = append(mensajes, []byte(strings.Join(actual, "\n")))
			actual = nil
		}
	}
	for linea := range strings.SplitSeq(strings.ReplaceAll(string(cuerpo), "\r\n", "\n"), "\n") {
		switch {
		case linea == "":
			cerrar()
		case strings.HasPrefix(linea, "data:"):
			actual = append(actual, strings.TrimPrefix(strings.TrimPrefix(linea, "data:"), " "))
		}
	}
	cerrar()
	return mensajes
}

func recortar(texto string) string {
	texto = strings.TrimSpace(texto)
	if runas := []rune(texto); len(runas) > 300 {
		return string(runas[:300]) + "…"
	}
	return texto
}
