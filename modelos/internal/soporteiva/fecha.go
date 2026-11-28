package soporteiva

import (
	"fmt"
	"time"
)

func DecodificarFecha(texto string) (string, error) {
	if texto == "" {
		return "", nil
	}
	fecha, err := time.Parse("20060102", texto)
	if err != nil || fecha.Format("20060102") != texto {
		return "", fmt.Errorf("fecha BFADAT %q inválida", texto)
	}
	return fecha.Format("02/01/2006"), nil
}

func CodificarFecha(texto string) (string, error) {
	if texto == "" {
		return "", nil
	}
	fecha, err := time.Parse("02/01/2006", texto)
	if err != nil || fecha.Format("02/01/2006") != texto {
		return "", fmt.Errorf("fecha %q inválida para BFADAT", texto)
	}
	return fecha.Format("20060102"), nil
}
