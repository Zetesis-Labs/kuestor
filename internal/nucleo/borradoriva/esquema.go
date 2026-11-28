package borradoriva

import (
	"embed"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
)

//go:embed esquemas/iva-individual-esquema-respuestaRecogida.json esquemas/iva-resumenAnual-esquema-respuestaRecogida.json
var esquemas embed.FS

func validarRespuestaOficial(modelo string, valor map[string]any) error {
	nombre := "iva-individual-esquema-respuestaRecogida.json"
	if modelo == "390" {
		nombre = "iva-resumenAnual-esquema-respuestaRecogida.json"
	}
	data, err := esquemas.ReadFile("esquemas/" + nombre)
	if err != nil {
		return err
	}
	var esquema map[string]any
	if err := json.Unmarshal(data, &esquema); err != nil {
		return err
	}
	return validarNodo(esquema, valor, "$", true)
}

func validarNodo(esquema map[string]any, valor any, ruta string, presente bool) error {
	if !presente {
		return fmt.Errorf("campo obligatorio ausente: %s", ruta)
	}
	tipo, _ := esquema["type"].(string)
	switch tipo {
	case "object":
		objeto, ok := valor.(map[string]any)
		if !ok {
			return fmt.Errorf("%s debe ser objeto", ruta)
		}
		props, _ := esquema["properties"].(map[string]any)
		for _, requerido := range listaCadenas(esquema["required"]) {
			if _, ok := objeto[requerido]; !ok {
				return fmt.Errorf("campo obligatorio ausente: %s.%s", ruta, requerido)
			}
		}
		for nombre, dato := range objeto {
			sub, ok := props[nombre].(map[string]any)
			if !ok {
				continue
			}
			if err := validarNodo(sub, dato, ruta+"."+nombre, true); err != nil {
				return err
			}
		}
	case "string":
		cadena, ok := valor.(string)
		if !ok {
			return fmt.Errorf("%s debe ser texto", ruta)
		}
		longitud := utf8.RuneCountInString(cadena)
		if minimo, ok := esquema["minLength"].(float64); ok && longitud < int(minimo) {
			return fmt.Errorf("%s es demasiado corto", ruta)
		}
		if maximo, ok := esquema["maxLength"].(float64); ok && longitud > int(maximo) {
			return fmt.Errorf("%s es demasiado largo", ruta)
		}
		if patron, ok := esquema["pattern"].(string); ok {
			re, err := regexp.Compile(patron)
			if err != nil {
				return err
			}
			if !re.MatchString(cadena) {
				return fmt.Errorf("%s no cumple el formato oficial", ruta)
			}
		}
		if esquema["format"] == "date" {
			if _, err := time.Parse(time.DateOnly, cadena); err != nil {
				return fmt.Errorf("%s no contiene fecha válida", ruta)
			}
		}
		if constante, ok := esquema["const"].(string); ok && cadena != constante {
			return fmt.Errorf("%s difiere del modelo oficial", ruta)
		}
		if valores := listaCadenas(esquema["enum"]); len(valores) > 0 {
			valido := false
			for _, posible := range valores {
				if cadena == posible {
					valido = true
				}
			}
			if !valido {
				return fmt.Errorf("%s fuera de los valores oficiales", ruta)
			}
		}
	case "integer", "number":
		numero, ok := valor.(json.Number)
		if !ok {
			return fmt.Errorf("%s debe ser número", ruta)
		}
		literal := string(numero)
		if len(literal) > 64 {
			return fmt.Errorf("%s excede el rango numérico admitido", ruta)
		}
		if i := strings.IndexAny(literal, "eE"); i >= 0 {
			exponente, err := strconv.Atoi(literal[i+1:])
			if err != nil || exponente < -20 || exponente > 20 {
				return fmt.Errorf("%s excede el rango numérico admitido", ruta)
			}
		}
		racional, ok := new(big.Rat).SetString(literal)
		if !ok || tipo == "integer" && !racional.IsInt() {
			return fmt.Errorf("%s debe ser %s válido", ruta, tipo)
		}
		if esquema["minimum"] == float64(0) && racional.Sign() < 0 {
			return fmt.Errorf("%s debe ser no negativo", ruta)
		}
		if esquema["multipleOf"] == float64(0.01) {
			centimos := new(big.Rat).Mul(racional, big.NewRat(100, 1))
			if !centimos.IsInt() || !centimos.Num().IsInt64() {
				return fmt.Errorf("%s supera dos decimales", ruta)
			}
			if _, err := importes.Money(numero); err != nil {
				return fmt.Errorf("%s: %w", ruta, err)
			}
		}
	case "boolean":
		if _, ok := valor.(bool); !ok {
			return fmt.Errorf("%s debe ser marca booleana", ruta)
		}
	}
	return nil
}

func listaCadenas(valor any) []string {
	array, ok := valor.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(array))
	for _, item := range array {
		if texto, ok := item.(string); ok {
			out = append(out, texto)
		}
	}
	return out
}
