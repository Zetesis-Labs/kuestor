package modelo110

import "github.com/Zetesis-Labs/kuestor/modelos/internal/formatobila"

// Latin1 codifica un texto generado por el paquete (host, RIM) en ISO-8859-1, el juego de
// caracteres de los ficheros del módulo; rechaza controles y caracteres fuera del juego.
func Latin1(s string) ([]byte, error) {
	return formatobila.Latin1(s)
}
