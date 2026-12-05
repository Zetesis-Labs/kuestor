// Package interpretaciones define la interpretación de un documento (ADR 0024): el texto que un agente escribe sobre
// lo que contiene un original, ligado a su huella. No es una fuente ni acredita nada; sirve para encontrar y entender.
package interpretaciones

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Carpeta guarda una interpretación por documento, en <huella>.json.
const Carpeta = "analisis/interpretaciones"

const maximoTexto = 8000

// Autor es quien escribió una interpretación: el usuario y el agente que actuó por él.
type Autor struct {
	Correo string `json:"correo"`
	Agente string `json:"agente"`
}

// Interpretacion es lo que un agente entendió de un documento.
type Interpretacion struct {
	Version   int    `json:"version"`
	Ruta      string `json:"ruta"`
	Huella    string `json:"huella"`
	Texto     string `json:"texto"`
	Autor     Autor  `json:"autor"`
	EscritaEl string `json:"escrita_el"`
}

// Nueva valida y forma la interpretación de un documento. Una nueva sustituye a la anterior del mismo documento.
func Nueva(ruta, huella, texto string, autor Autor, momento string) (Interpretacion, error) {
	texto = strings.TrimSpace(texto)
	switch {
	case texto == "":
		return Interpretacion{}, errors.New("la interpretación está vacía")
	case !utf8.ValidString(texto):
		return Interpretacion{}, errors.New("la interpretación no es texto UTF-8")
	case utf8.RuneCountInString(texto) > maximoTexto:
		return Interpretacion{}, fmt.Errorf("la interpretación pasa de %d caracteres: resume", maximoTexto)
	case strings.TrimSpace(autor.Correo) == "" || strings.TrimSpace(autor.Agente) == "":
		return Interpretacion{}, errors.New("falta quién la escribe")
	case len(huella) != 64:
		return Interpretacion{}, errors.New("el documento no tiene huella")
	}
	return Interpretacion{Version: 1, Ruta: ruta, Huella: huella, Texto: texto, Autor: autor, EscritaEl: momento}, nil
}
