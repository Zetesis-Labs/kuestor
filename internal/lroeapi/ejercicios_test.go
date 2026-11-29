package lroeapi

import (
	"slices"
	"testing"
)

func TestConEjerciciosDesdeSumaLosAñosHastaElActualSinPerderLosDeAntes(t *testing.T) {
	for _, c := range []struct {
		nombre string
		base   []string
		desde  int
		quiere []string
	}{
		{"sin desde quedan los de siempre", []string{"2026"}, 0, []string{"2026"}},
		{"una instalación nueva desde 2022", []string{"2026"}, 2022, []string{"2022", "2023", "2024", "2025", "2026"}},
		{"conserva un ejercicio anterior ya importado", []string{"2019", "2026"}, 2024, []string{"2019", "2024", "2025", "2026"}},
		{"solo el año en curso", []string{"2026"}, 2026, []string{"2026"}},
	} {
		got, err := ConEjerciciosDesde(c.base, c.desde, 2026)
		if err != nil || !slices.Equal(got, c.quiere) {
			t.Errorf("%s: %v %v; quería %v", c.nombre, got, err, c.quiere)
		}
	}
}

func TestConEjerciciosDesdeRechazaUnAñoFuturoOMuyAntiguo(t *testing.T) {
	for _, desde := range []int{2027, 2026 - MaximoEjerciciosAnteriores - 1} {
		if got, err := ConEjerciciosDesde([]string{"2026"}, desde, 2026); err == nil {
			t.Errorf("desde %d: %v sin error", desde, got)
		}
	}
	if _, err := ConEjerciciosDesde([]string{"2026"}, 2026-MaximoEjerciciosAnteriores, 2026); err != nil {
		t.Errorf("el más antiguo admitido: %v", err)
	}
}
