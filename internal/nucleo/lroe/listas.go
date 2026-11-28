package lroe

import (
	_ "embed"
	"slices"
	"strings"
	"sync"
)

//go:embed listas/epigrafes.txt
var epigrafesPermitidos string

var (
	tiposPermitidos = []string{"0.00", "2.00", "4.00", "5.00", "7.50", "10.00", "21.00", "1.75"}
	epigrafes       = sync.OnceValue(func() map[string]bool {
		result := map[string]bool{}
		for _, code := range strings.Fields(epigrafesPermitidos) {
			result[code] = true
		}
		return result
	})
)

// EpigrafePermitido dice si el epígrafe está en la lista de Batuz (regla B4_2000080).
func EpigrafePermitido(code string) bool {
	return epigrafes()[code]
}

// TipoPermitido dice si el tipo impositivo, con punto y dos decimales, está en la lista de Batuz (regla B4_2000031).
func TipoPermitido(rate string) bool {
	return slices.Contains(tiposPermitidos, rate)
}

const umbralBienDeInversion = 300506

// AvisoBienDeInversion dice qué no cuadra entre la marca de bien de una línea del 2.1 y el umbral del bien de
// inversión del IVA: «I» con una base por debajo de 3.005,06 € o «R» con una que llega; vacío si cuadra.
func AvisoBienDeInversion(marca, base string) string {
	switch amount := abs(centimos(base)); {
	case marca == "I" && amount < umbralBienDeInversion:
		return "marcada como bien de inversión del IVA («I») con una base por debajo de 3.005,06 € (NF-IVA art. 108.Dos.5): " +
			"debería ser «R» si es un bien afecto al IRPF"
	case marca == "R" && amount >= umbralBienDeInversion:
		return "marcada «R» con una base que llega a 3.005,06 €: comprueba si es bien de inversión del IVA («I», NF-IVA art. 108)"
	}
	return ""
}
