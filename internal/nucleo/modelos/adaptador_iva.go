package modelos

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

var regexpImporteSimulado = regexp.MustCompile(`^-?\d+(?:\.\d{1,2})?$`)

func importeSimulado(c Casilla) (importes.Cents, error) {
	if !regexpImporteSimulado.MatchString(c.Importe) {
		return 0, fmt.Errorf("casilla %s: importe inválido %q", c.Casilla, c.Importe)
	}
	texto := strings.ReplaceAll(c.Importe, ".", "")
	if !strings.Contains(c.Importe, ".") {
		texto += "00"
	} else if len(strings.Split(c.Importe, ".")[1]) == 1 {
		texto += "0"
	}
	v, err := strconv.ParseInt(texto, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("casilla %s: %w", c.Casilla, err)
	}
	return importes.Cents(v), nil
}

// Declaracion303DesdeSimulacion prepara las cifras del libro sin recalcular sus cuotas ni cambiar el ejercicio.
func Declaracion303DesdeSimulacion(s Simulacion, ejercicio int, periodo string) (modelo303.Declaracion, error) {
	d, err := declaracion303DesdeSimulacion(s, ejercicio, periodo)
	if err != nil {
		return modelo303.Declaracion{}, err
	}
	for _, c := range s.Casillas {
		if c.Casilla == "98" || c.Casilla == "99" || c.Casilla == "100" {
			v, _ := importeSimulado(c)
			if v != importes.Cents(d.Casillas[c.Casilla].Centimos) {
				return modelo303.Declaracion{}, fmt.Errorf("casilla %s: total observado sin desglose representable", c.Casilla)
			}
		}
	}
	return d, nil
}

func declaracion303DesdeSimulacion(s Simulacion, ejercicio int, periodo string) (modelo303.Declaracion, error) {
	d := modelo303.Declaracion{Ejercicio: ejercicio, Periodo: periodo, DevengoManual: true, InformacionManual: true, Casillas: map[string]modelo303.Importe{}, Porcentajes: map[string]modelo303.Milesimas{"32": 100000}}
	if s.Modelo != "303" {
		return d, fmt.Errorf("la simulación no es del 303")
	}
	vistos := map[string]bool{}
	for _, c := range s.Casillas {
		if vistos[c.Casilla] {
			return d, fmt.Errorf("casilla duplicada %s", c.Casilla)
		}
		vistos[c.Casilla] = true
		v, err := importeSimulado(c)
		if err != nil {
			return d, err
		}
		if c.Unidad == "porcentaje" || c.Casilla == "32" {
			if v < 0 || v > 10000 {
				return d, fmt.Errorf("porcentaje %s fuera de rango", c.Casilla)
			}
			d.Porcentajes[c.Casilla] = modelo303.Milesimas(v * 10)
		} else {
			d.Casillas[c.Casilla] = modelo303.Importe{Centimos: modelo303.Centimos(v), Presente: true}
		}
	}
	return modelo303.Preparar(d)
}

// Declaracion390DesdeSimulacion prepara el cálculo anual propuesto; las cifras no acreditan pagos ni presentación.
func Declaracion390DesdeSimulacion(s Simulacion, ejercicio int) (modelo390.Declaracion, error) {
	d, err := declaracion390DesdeSimulacion(s, ejercicio)
	if err != nil {
		return modelo390.Declaracion{}, err
	}
	for _, c := range s.Casillas {
		if c.Casilla == "190" || c.Casilla == "191" || c.Casilla == "192" {
			v, _ := importeSimulado(c)
			if v != importes.Cents(d.Casillas[c.Casilla].Centimos) {
				return modelo390.Declaracion{}, fmt.Errorf("casilla %s: total observado sin desglose representable", c.Casilla)
			}
		}
	}
	return d, nil
}

func declaracion390DesdeSimulacion(s Simulacion, ejercicio int) (modelo390.Declaracion, error) {
	d := modelo390.Declaracion{Ejercicio: ejercicio, Periodo: "0A", DevengoManual: true, InformacionManual: true, Casillas: map[string]modelo390.Importe{}, Porcentajes: map[string]modelo390.Milesimas{"88": 100000}}
	if s.Modelo != "390" {
		return d, fmt.Errorf("la simulación no es del 390")
	}
	vistos := map[string]bool{}
	for _, c := range s.Casillas {
		if vistos[c.Casilla] {
			return d, fmt.Errorf("casilla duplicada %s", c.Casilla)
		}
		vistos[c.Casilla] = true
		v, err := importeSimulado(c)
		if err != nil {
			return d, err
		}
		if c.Unidad == "porcentaje" || c.Casilla == "88" {
			if v < 0 || v > 10000 {
				return d, fmt.Errorf("porcentaje %s fuera de rango", c.Casilla)
			}
			d.Porcentajes[c.Casilla] = modelo390.Milesimas(v * 10)
		} else {
			d.Casillas[c.Casilla] = modelo390.Importe{Centimos: modelo390.Centimos(v), Presente: true}
		}
	}
	return modelo390.Preparar(d)
}
