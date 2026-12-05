package web

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/escritorio"
)

type agenteVisto struct {
	acceso.Agente
	Actual bool `json:"actual"`
}

func herramientasDeAgentes() []herramienta {
	return []herramienta{
		{nombre: "agentes", titulo: "Agentes que pueden actuar como tú", propia: true,
			descripcion: "Los agentes que tu usuario ha autorizado a entrar en Kuestor (ADR 0023), como en Conexiones › Agentes: su «id», su nombre, cuándo se autorizaron, cuándo se usaron por última vez y cuándo caducan si no se usan (30 días sin uso). «actual» marca el que hace esta llamada. Autorizar un agente nuevo se hace siempre en el navegador.",
			ejecutar:    listarAgentes},
		{nombre: "agentes_retirar", titulo: "Retirar un agente", propia: true, escribe: true,
			descripcion: "Corta el acceso de un agente de tu usuario, por su «id» de «agentes». Deja de entrar al instante y, para volver, hay que autorizarlo otra vez en el navegador. Si retiras el que hace esta llamada, esta es su última respuesta.",
			parametros:  map[string]any{"id": txt("El «id» del agente, de «agentes».")}, requeridos: []string{"id"}, ejecutar: retirarAgentePorMCP},
	}
}

func listarAgentes(ctx context.Context, c contextoMCP, _ argumentos) (*mcp.CallToolResult, error) {
	agentes, err := c.servidor.Acceso.Agentes(ctx, c.estado.Usuario.ID)
	if err != nil {
		return nil, err
	}
	vistos := []agenteVisto{}
	for _, agente := range agentes {
		vistos = append(vistos, agenteVisto{Agente: agente, Actual: agente.ID == c.estado.SesionID()})
	}
	return exitoJSON(map[string]any{"agentes": vistos}), nil
}

func retirarAgentePorMCP(ctx context.Context, c contextoMCP, args argumentos) (*mcp.CallToolResult, error) {
	id := strings.TrimSpace(args.texto("id"))
	if err := c.servidor.Acceso.RetirarAgente(ctx, c.estado.Usuario.ID, id); errors.Is(err, acceso.ErrSinAgente) {
		return fallo("Ese agente no existe, no es tuyo o ya se retiró (mira «agentes»)"), nil
	} else if err != nil {
		return nil, err
	}
	if c.servidor.Escritorio {
		if local, ok := c.servidor.agenteLocalDe(); ok && acceso.IDDeAgente(local.Token) == id {
			if err := escritorio.BorrarAgente(c.servidor.Datos); err != nil {
				return nil, err
			}
		}
	}
	c.servidor.log().Printf("%s: retira un agente", c.origen)
	if id == c.estado.SesionID() {
		return exito("Retirado. Era este mismo agente: deja de tener acceso desde ahora."), nil
	}
	return exito("Retirado: ese agente ya no puede entrar."), nil
}
