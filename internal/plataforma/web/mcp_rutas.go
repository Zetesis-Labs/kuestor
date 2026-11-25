package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func txt(descripcion string) map[string]any {
	return map[string]any{"type": "string", "description": descripcion}
}

func num(descripcion string) map[string]any {
	return map[string]any{"type": "integer", "description": descripcion}
}

func boo(descripcion string) map[string]any {
	return map[string]any{"type": "boolean", "description": descripcion}
}

func enu(descripcion string, valores ...string) map[string]any {
	return map[string]any{"type": "string", "description": descripcion, "enum": valores}
}

func lista(descripcion string, elemento map[string]any) map[string]any {
	return map[string]any{"type": "array", "description": descripcion, "items": elemento}
}

func obj(descripcion string, propiedades map[string]any, requeridos ...string) map[string]any {
	esquema := map[string]any{"type": "object", "properties": propiedades}
	if descripcion != "" {
		esquema["description"] = descripcion
	}
	if len(requeridos) > 0 {
		esquema["required"] = requeridos
	}
	return esquema
}

func libre(descripcion string) map[string]any {
	return map[string]any{"type": "object", "description": descripcion, "additionalProperties": true}
}

// rutaDe forma la ruta bajo /archivo/ de una plantilla como «lroe/ajustes/{ejercicio}», tomando cada tramo entre
// llaves de los argumentos. Devuelve también los nombres que ha consumido.
func rutaDe(plantilla string, args argumentos) (string, map[string]bool, error) {
	usados := map[string]bool{}
	partes := strings.Split(plantilla, "/")
	for i, parte := range partes {
		if !strings.HasPrefix(parte, "{") {
			continue
		}
		nombre := strings.Trim(parte, "{}")
		valor := strings.TrimSpace(args.texto(nombre))
		if valor == "" || strings.ContainsAny(valor, "/\\") || valor == "." || valor == ".." {
			return "", nil, fmt.Errorf("«%s» está vacío o no es válido", nombre)
		}
		usados[nombre] = true
		partes[i] = valor
	}
	return "/archivo/" + strings.Join(partes, "/"), usados, nil
}

// porRuta hace de una ruta del producto una herramienta: los tramos entre llaves y los parámetros de consulta salen
// de los argumentos, y el resto de argumentos forma el cuerpo JSON tal cual. La respuesta pasa por el recorte.
func porRuta(metodo, plantilla string, enConsulta ...string) func(context.Context, contextoMCP, argumentos) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, c contextoMCP, args argumentos) (*mcp.CallToolResult, error) {
		obligado, err := c.obligadoDe(args)
		if err != nil {
			return fallo(err.Error()), nil
		}
		ruta, usados, err := rutaDe(plantilla, args)
		if err != nil {
			return fallo(err.Error()), nil
		}
		consulta := url.Values{}
		for _, nombre := range enConsulta {
			usados[nombre] = true
			if valor := args.texto(nombre); valor != "" {
				consulta.Set(nombre, valor)
			}
		}
		l := llamada{metodo: metodo, ruta: ruta, query: consulta}
		if metodo != http.MethodGet {
			cuerpo := map[string]json.RawMessage{}
			for nombre, valor := range args {
				if _, recorte := parametrosDeRecorte[nombre]; !recorte && !usados[nombre] && nombre != "obligado" {
					cuerpo[nombre] = valor
				}
			}
			l.cuerpo, _ = json.Marshal(cuerpo)
		}
		return resultado(c.llamar(ctx, obligado, l), args), nil
	}
}

func resultado(r respuestaInterna, args argumentos) *mcp.CallToolResult {
	if r.estado >= http.StatusBadRequest {
		return fallo(fmt.Sprintf("%s (%d)", strings.TrimSpace(string(r.cuerpo)), r.estado))
	}
	recortado, err := recortar(r.cuerpo, args)
	if err != nil {
		return fallo(err.Error())
	}
	return exito(recortado)
}
