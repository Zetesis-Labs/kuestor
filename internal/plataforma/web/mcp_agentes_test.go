package web

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
)

// TestUnAgenteVeYRetiraLosAgentesDeSuUsuario: por MCP se ven y se retiran los agentes del propio usuario, nunca los de
// otra persona, y un agente puede retirarse a sí mismo.
func TestUnAgenteVeYRetiraLosAgentesDeSuUsuario(t *testing.T) {
	enCadaMotor(t, func(t *testing.T, base *bd.BD) {
		inst := servidorConOAuth(t, base)
		ctx := context.Background()
		titular, otra := entrarEnPanel(t, inst.url, inst.titular), entrarEnPanel(t, inst.url, inst.otra)
		tokenA, _ := autorizarAgente(t, inst, titular, true)
		tokenB, _ := autorizarAgente(t, inst, titular, true)
		tokenC, _ := autorizarAgente(t, inst, otra, true)
		conectar := func(token string) *mcp.ClientSession {
			t.Helper()
			sesion, err := conectarAgente(t, inst, token)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { sesion.Close() })
			return sesion
		}
		llamar := func(sesion *mcp.ClientSession, nombre string, args map[string]any) (string, bool) {
			t.Helper()
			resultado, err := sesion.CallTool(ctx, &mcp.CallToolParams{Name: nombre, Arguments: args})
			if err != nil {
				t.Fatal(err)
			}
			return textoDe(t, resultado), resultado.IsError
		}
		type lista struct {
			Agentes []struct {
				ID     string `json:"id"`
				Actual bool   `json:"actual"`
			} `json:"agentes"`
		}
		leer := func(sesion *mcp.ClientSession) lista {
			t.Helper()
			texto, fallo := llamar(sesion, "agentes", nil)
			var l lista
			if fallo || json.Unmarshal([]byte(texto), &l) != nil {
				t.Fatalf("agentes: %s", texto)
			}
			return l
		}
		a, c := conectar(tokenA), conectar(tokenC)
		propios := leer(a)
		if len(propios.Agentes) != 2 || propios.Agentes[0].Actual == propios.Agentes[1].Actual {
			t.Fatalf("la titular ve: %+v", propios)
		}
		otro := propios.Agentes[0].ID
		if propios.Agentes[0].Actual {
			otro = propios.Agentes[1].ID
		}
		ajenos := leer(c)
		if len(ajenos.Agentes) != 1 || !ajenos.Agentes[0].Actual {
			t.Fatalf("la otra persona ve: %+v", ajenos)
		}
		if texto, fallo := llamar(a, "agentes_retirar", map[string]any{"id": ajenos.Agentes[0].ID}); !fallo || !strings.Contains(texto, "no es tuyo") {
			t.Fatalf("retiró el agente de otra persona: %s", texto)
		}
		if texto, fallo := llamar(a, "agentes_retirar", map[string]any{"id": otro}); fallo {
			t.Fatalf("retirar el otro agente: %s", texto)
		}
		if _, err := conectarAgente(t, inst, tokenB); err == nil {
			t.Fatal("el agente retirado sigue entrando")
		}
		if l := leer(a); len(l.Agentes) != 1 || !l.Agentes[0].Actual {
			t.Fatalf("tras retirar: %+v", l)
		}
		if texto, fallo := llamar(a, "agentes_retirar", map[string]any{"id": leer(a).Agentes[0].ID}); fallo || !strings.Contains(texto, "este mismo agente") {
			t.Fatalf("retirarse a sí mismo: %s", texto)
		}
		if _, err := conectarAgente(t, inst, tokenA); err == nil {
			t.Fatal("el agente que se retiró a sí mismo sigue entrando")
		}
		if l := leer(c); len(l.Agentes) != 1 {
			t.Fatalf("la otra persona perdió su agente: %+v", l)
		}
		if !strings.Contains(inst.registro.String(), "mcp agentes_retirar de "+inst.titular+": retira un agente") {
			t.Fatalf("la retirada no quedó en el registro: %s", inst.registro.String())
		}
	})
}
