package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maximoRespuesta  = 60000
	limitePorDefecto = 50
)

var parametrosDeRecorte = map[string]any{
	"campo": map[string]any{"type": "string",
		"description": "Parte de la respuesta que quieres, como camino separado por puntos (por ejemplo «elementos», «resumen» o «versiones.0.estado»). Sin él se devuelve todo."},
	"contiene": map[string]any{"type": "string",
		"description": "Si la parte elegida es una lista, deja solo los elementos cuyo contenido incluye este texto (sin distinguir mayúsculas)."},
	"desde":  map[string]any{"type": "integer", "description": "Si la parte elegida es una lista, primer elemento que se devuelve (empieza en 0)."},
	"limite": map[string]any{"type": "integer", "description": "Si la parte elegida es una lista, cuántos elementos como máximo (50 por defecto, 500 como tope)."},
}

func conRecorte(parametros map[string]any) map[string]any {
	todos := map[string]any{}
	for nombre, parametro := range parametrosDeRecorte {
		todos[nombre] = parametro
	}
	for nombre, parametro := range parametros {
		todos[nombre] = parametro
	}
	return todos
}

// recortar deja de una respuesta JSON la parte pedida por los argumentos de recorte. Una lista se pagina y dice
// cuántos elementos tiene; lo que aun así no cabe se sustituye por un esbozo de su forma para que quien llama elija.
func recortar(cuerpo []byte, args argumentos) (string, error) {
	for _, nombre := range []string{"desde", "limite"} {
		var numero int
		if raw, ok := args[nombre]; ok && json.Unmarshal(raw, &numero) != nil {
			return "", fmt.Errorf("«%s» tiene que ser un número entero", nombre)
		}
	}
	if len(bytes.TrimSpace(cuerpo)) == 0 {
		return "(respuesta sin contenido)", nil
	}
	decoder := json.NewDecoder(bytes.NewReader(cuerpo))
	decoder.UseNumber()
	var valor any
	if err := decoder.Decode(&valor); err != nil || decoder.More() {
		if len(cuerpo) > maximoRespuesta {
			return entero(cuerpo, maximoRespuesta) + "\n… (recortado: la respuesta no es JSON y supera el tamaño admitido; bájala con «pedir_descarga»)", nil
		}
		return string(cuerpo), nil
	}
	if campo := strings.TrimSpace(args.texto("campo")); campo != "" {
		for _, parte := range strings.Split(campo, ".") {
			switch actual := valor.(type) {
			case map[string]any:
				siguiente, ok := actual[parte]
				if !ok {
					return "", fmt.Errorf("«%s» no existe en esa parte de la respuesta; tiene: %s", parte, strings.Join(claves(actual), ", "))
				}
				valor = siguiente
			case []any:
				indice, err := strconv.Atoi(parte)
				if err != nil || indice < 0 || indice >= len(actual) {
					return "", fmt.Errorf("«%s» no es una posición válida de una lista de %d elementos", parte, len(actual))
				}
				valor = actual[indice]
			default:
				return "", fmt.Errorf("«%s» no se puede buscar dentro de un valor simple", parte)
			}
		}
	}
	if lista, ok := valor.([]any); ok {
		if busca := strings.ToLower(strings.TrimSpace(args.texto("contiene"))); busca != "" {
			var filtrada []any
			for _, elemento := range lista {
				data, _ := json.Marshal(elemento)
				if strings.Contains(strings.ToLower(string(data)), busca) {
					filtrada = append(filtrada, elemento)
				}
			}
			lista = filtrada
		}
		desde := max(args.entero("desde", 0), 0)
		limite := min(max(args.entero("limite", limitePorDefecto), 1), 500)
		total := len(lista)
		desde = min(desde, total)
		hasta := min(desde+limite, total)
		pagina := lista[desde:hasta]
		if pagina == nil {
			pagina = []any{}
		}
		valor = map[string]any{"total": total, "desde": desde, "devueltos": len(pagina), "elementos": pagina}
	}
	data, err := json.Marshal(valor)
	if err != nil {
		return "", err
	}
	if len(data) <= maximoRespuesta {
		return string(data), nil
	}
	forma, _ := json.Marshal(esbozo(valor, 2))
	aviso := fmt.Sprintf("La respuesta ocupa %d caracteres y no cabe. Pide una parte con «campo» (y «contiene», «desde», «limite» si es una lista). Su forma es: %s", len(data), forma)
	if len(aviso) > maximoRespuesta {
		aviso = entero([]byte(aviso), maximoRespuesta) + "… (la forma tampoco cabe entera: pide un «campo» de los que se ven)"
	}
	return aviso, nil
}

// entero corta un texto a lo sumo en el máximo de bytes sin partir un carácter.
func entero(texto []byte, maximo int) string {
	for maximo > 0 && !utf8.RuneStart(texto[maximo]) {
		maximo--
	}
	return string(texto[:maximo])
}

func claves(objeto map[string]any) []string {
	nombres := make([]string, 0, len(objeto))
	for nombre := range objeto {
		nombres = append(nombres, nombre)
	}
	sort.Strings(nombres)
	return nombres
}

func esbozo(valor any, fondo int) any {
	switch actual := valor.(type) {
	case map[string]any:
		if fondo == 0 {
			return fmt.Sprintf("objeto con %d campos", len(actual))
		}
		forma := map[string]any{}
		for nombre, interior := range actual {
			forma[nombre] = esbozo(interior, fondo-1)
		}
		return forma
	case []any:
		if len(actual) == 0 || fondo == 0 {
			return fmt.Sprintf("lista de %d elementos", len(actual))
		}
		return map[string]any{"lista de": len(actual), "cada elemento": esbozo(actual[0], fondo-1)}
	case string:
		return "texto"
	case json.Number:
		return "número"
	case bool:
		return "booleano"
	default:
		return "vacío"
	}
}
