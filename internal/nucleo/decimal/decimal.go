// Package decimal da aritmética decimal exacta para los cálculos de IRPF, con los redondeos que fijaron sus
// resultados: céntimos con mitades hacia arriba y presentación con dos decimales al par.
package decimal

import (
	"math/big"
	"strings"
)

// Decimal es un valor exacto e inmutable; el valor cero vale 0.
type Decimal struct{ r *big.Rat }

func New(text string) Decimal {
	value, ok := new(big.Rat).SetString(strings.TrimSpace(text))
	if !ok {
		panic("decimal inválido: " + text)
	}
	return Decimal{value}
}

func Int(n int64) Decimal { return Decimal{big.NewRat(n, 1)} }

func (d Decimal) rat() *big.Rat {
	if d.r == nil {
		return new(big.Rat)
	}
	return d.r
}

func (d Decimal) Add(o Decimal) Decimal { return Decimal{new(big.Rat).Add(d.rat(), o.rat())} }
func (d Decimal) Sub(o Decimal) Decimal { return Decimal{new(big.Rat).Sub(d.rat(), o.rat())} }
func (d Decimal) Mul(o Decimal) Decimal { return Decimal{new(big.Rat).Mul(d.rat(), o.rat())} }
func (d Decimal) Quo(o Decimal) Decimal { return Decimal{new(big.Rat).Quo(d.rat(), o.rat())} }
func (d Decimal) Neg() Decimal          { return Decimal{new(big.Rat).Neg(d.rat())} }
func (d Decimal) Cmp(o Decimal) int     { return d.rat().Cmp(o.rat()) }
func (d Decimal) Sign() int             { return d.rat().Sign() }

func Max(a, b Decimal) Decimal {
	if a.Cmp(b) >= 0 {
		return a
	}
	return b
}

func Min(a, b Decimal) Decimal {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

func Sum(values ...Decimal) Decimal {
	total := Int(0)
	for _, value := range values {
		total = total.Add(value)
	}
	return total
}

// Cents redondea al céntimo con las mitades alejándose de cero (ROUND_HALF_UP).
func (d Decimal) Cents() Decimal {
	return Decimal{new(big.Rat).SetFrac(round(d.rat(), false), big.NewInt(100))}
}

// String presenta dos decimales con las mitades al par, como format(valor, '.2f').
func (d Decimal) String() string {
	cents := round(d.rat(), true)
	sign := ""
	if cents.Sign() < 0 {
		sign = "-"
		cents.Neg(cents)
	}
	digits := cents.String()
	for len(digits) < 3 {
		digits = "0" + digits
	}
	return sign + digits[:len(digits)-2] + "." + digits[len(digits)-2:]
}

func (d Decimal) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

func round(value *big.Rat, halfEven bool) *big.Int {
	scaled := new(big.Rat).Mul(value, big.NewRat(100, 1))
	quotient, remainder := new(big.Int).QuoRem(scaled.Num(), scaled.Denom(), new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(remainder), big.NewInt(2))
	cmp := twice.Cmp(scaled.Denom())
	if cmp > 0 || (cmp == 0 && (!halfEven || quotient.Bit(0) == 1)) {
		quotient.Add(quotient, big.NewInt(int64(scaled.Sign())))
	}
	return quotient
}
