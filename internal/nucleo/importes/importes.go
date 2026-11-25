// Package importes trata importes con dos decimales exactos y compara textos sin acentos ni puntuación.
package importes

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Cents es un importe en céntimos.
type Cents int64

var decimal = regexp.MustCompile(`^([+-]?)(\d*)(?:\.(\d*))?(?:[eE]([+-]?\d+))?$`)

type parsed struct {
	negative bool
	digits   string
	exponent int
}

func parse(text string) (parsed, bool) {
	match := decimal.FindStringSubmatch(Strip(text))
	if match == nil || match[2]+match[3] == "" {
		return parsed{}, false
	}
	exponent := -len(match[3])
	if match[4] != "" {
		shift, err := strconv.Atoi(match[4])
		if err != nil {
			return parsed{}, false
		}
		exponent += shift
	}
	digits := strings.TrimLeft(match[2]+match[3], "0")
	if digits == "" {
		digits = "0"
	}
	return parsed{match[1] == "-", digits, exponent}, true
}

func (p parsed) rational() *big.Rat {
	value, _ := new(big.Rat).SetString(p.digits)
	scale := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs(p.exponent))), nil))
	if p.exponent >= 0 {
		value.Mul(value, scale)
	} else {
		value.Quo(value, scale)
	}
	if p.negative {
		value.Neg(value)
	}
	return value
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

var (
	hundred   = big.NewRat(100, 1)
	tolerance = big.NewRat(1, 10_000_000)
)

// Money reproduce el redondeo a céntimos del archivo: admite el ruido de los flotantes (hasta 1e-9) y rechaza
// cualquier otra precisión.
func Money(value any) (*string, error) {
	var text string
	switch v := value.(type) {
	case nil:
		return nil, nil
	case string:
		text = v
	case json.Number:
		text = string(v)
	default:
		return nil, fmt.Errorf("importe no numérico: %v", value)
	}
	if text == "" {
		return nil, nil
	}
	number, ok := parse(text)
	if !ok {
		return nil, fmt.Errorf("importe no numérico: %s", text)
	}
	scaled := new(big.Rat).Mul(number.rational(), hundred)
	cents := roundHalfEven(scaled)
	difference := new(big.Rat).Sub(scaled, new(big.Rat).SetInt64(int64(cents)))
	if difference.Abs(difference).Cmp(tolerance) > 0 {
		return nil, fmt.Errorf("Importe con precisión inesperada: %s", text)
	}
	result := cents.String()
	return &result, nil
}

func MustMoney(value any) *string {
	result, err := Money(value)
	if err != nil {
		panic(err)
	}
	return result
}

func roundHalfEven(value *big.Rat) Cents {
	quotient, remainder := new(big.Int).QuoRem(value.Num(), value.Denom(), new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(remainder), big.NewInt(2))
	if cmp := twice.Cmp(value.Denom()); cmp > 0 || (cmp == 0 && quotient.Bit(0) == 1) {
		quotient.Add(quotient, big.NewInt(int64(value.Sign())))
	}
	return Cents(quotient.Int64())
}

// SpanishMoney lee importes como «1.367,25 €».
func SpanishMoney(value string) *string {
	if value == "" {
		return nil
	}
	return MustMoney(Strip(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(value, "€", ""), ".", ""), ",", ".")))
}

// Parse lee un importe exacto de hasta dos decimales.
func Parse(text string) Cents {
	number, ok := parse(text)
	scaled := new(big.Rat).Mul(number.rational(), hundred)
	if !ok || !scaled.IsInt() {
		panic(fmt.Sprintf("importe inválido: %q", text))
	}
	return Cents(scaled.Num().Int64())
}

// Of lee un importe opcional; sin importe vale cero.
func Of(value *string) Cents {
	if value == nil || *value == "" {
		return 0
	}
	return Parse(*value)
}

func (c Cents) Abs() Cents {
	if c < 0 {
		return -c
	}
	return c
}

func (c Cents) String() string {
	sign, value := "", int64(c)
	if value < 0 {
		sign, value = "-", -value
	}
	return fmt.Sprintf("%s%d.%02d", sign, value/100, value%100)
}

// Euros escribe el importe como en los impresos: miles con punto y decimales con coma («-1.234,56»).
func (c Cents) Euros() string {
	text := c.String()
	negative := strings.HasPrefix(text, "-")
	whole, cents, _ := strings.Cut(strings.TrimPrefix(text, "-"), ".")
	var parts []string
	for len(whole) > 3 {
		parts = append([]string{whole[len(whole)-3:]}, parts...)
		whole = whole[:len(whole)-3]
	}
	result := strings.Join(append([]string{whole}, parts...), ".") + "," + cents
	if negative {
		result = "-" + result
	}
	return result
}

func (c Cents) Ptr() *string {
	text := c.String()
	return &text
}

// DecimalString reproduce str(Decimal(literal)) de Python.
func DecimalString(literal string) string {
	number, ok := parse(literal)
	if !ok {
		return literal
	}
	sign := ""
	if number.negative {
		sign = "-"
	}
	digits, exponent := number.digits, number.exponent
	adjusted := exponent + len(digits) - 1
	if exponent <= 0 && adjusted >= -6 {
		if exponent == 0 {
			return sign + digits
		}
		if point := len(digits) + exponent; point > 0 {
			return sign + digits[:point] + "." + digits[point:]
		} else {
			return sign + "0." + strings.Repeat("0", -point) + digits
		}
	}
	mantissa := digits[:1]
	if len(digits) > 1 {
		mantissa += "." + digits[1:]
	}
	return fmt.Sprintf("%s%sE%+d", sign, mantissa, adjusted)
}

func NFC(value string) string {
	return norm.NFC.String(value)
}

// Loose compara sin mayúsculas, acentos combinados sueltos ni puntuación, como re.sub(r'[\W_]', ”, casefold).
func Loose(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, cases.Fold().String(NFC(value)))
}

// Strip quita los blancos de los extremos como str.strip() de Python.
func Strip(value string) string {
	return strings.TrimFunc(value, func(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) })
}
