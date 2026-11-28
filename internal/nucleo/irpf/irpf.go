// Package irpf lleva las escalas del IRPF de Bizkaia que el producto conoce. No liquida una renta.
package irpf

import "github.com/Zetesis-Labs/kuestor/internal/nucleo/decimal"

var d = decimal.New

// Quota2024 aplica la escala general de 2024.
func Quota2024(base decimal.Decimal) decimal.Decimal {
	total, previous := decimal.Int(0), decimal.Int(0)
	for _, bracket := range []struct {
		upper int64
		rate  string
	}{{17720, ".23"}, {35440, ".28"}, {53160, ".35"}, {75910, ".40"}, {105130, ".45"}, {140130, ".46"}, {204270, ".47"}, {0, ".49"}} {
		top := base
		if bracket.upper != 0 {
			top = decimal.Min(base, decimal.Int(bracket.upper))
		}
		total = total.Add(decimal.Max(decimal.Int(0), top.Sub(previous)).Mul(d(bracket.rate)))
		if bracket.upper == 0 || base.Cmp(decimal.Int(bracket.upper)) <= 0 {
			break
		}
		previous = decimal.Int(bracket.upper)
	}
	return total.Cents()
}

// SavingsTax2025 aplica la escala del ahorro de 2025.
func SavingsTax2025(base decimal.Decimal) decimal.Decimal {
	remaining, result := base, decimal.Int(0)
	for _, bracket := range [][2]string{{"2500", ".20"}, {"7500", ".21"}, {"5000", ".22"}, {"15000", ".23"}} {
		tranche := decimal.Min(remaining, d(bracket[0]))
		result = result.Add(tranche.Mul(d(bracket[1])))
		remaining = remaining.Sub(tranche)
	}
	return result.Add(remaining.Mul(d(".25"))).Cents()
}
