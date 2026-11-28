package modelo349

import (
	"math/big"
	"strconv"
	"strings"
	"time"
)

var longitudesNumericas = map[string][]int{
	"DK": {8}, "FI": {8}, "HU": {8}, "LU": {8}, "MT": {8}, "SI": {8},
	"CZ": {8, 9, 10}, "DE": {9}, "EE": {9}, "EL": {9}, "PT": {9},
	"BG": {9, 10}, "LT": {9, 12}, "BE": {10}, "PL": {10}, "SK": {10},
	"HR": {11}, "IT": {11}, "SE": {12},
}
var longitudesAlfanumericas = map[string][]int{
	"IE": {8, 9}, "AT": {9}, "CY": {9}, "GB": {5, 9, 12}, "XI": {5, 9, 12},
}

const ejercicioNacimientoCheco = 2026

// NIFComunitarioValido comprueba la estructura nacional utilizada por el módulo 349.
func NIFComunitarioValido(pais, nif string) bool {
	pais, nif = strings.ToUpper(pais), strings.ToUpper(nif)
	switch pais {
	case "FR":
		return nifFrancesValido(nif)
	case "NL":
		return nifHolandesValido(nif)
	case "LV":
		return nifLetonValido(nif)
	}
	return nifGeneralValido(pais, nif)
}

func paisValido(pais string, ejercicio, mesFin int) bool {
	if pais == "XI" {
		return ejercicio >= 2021
	}
	if pais == "GB" {
		return ejercicio < 2021 || ejercicio == 2021 && mesFin == 1
	}
	if pais == "FR" || pais == "NL" || pais == "LV" || pais == "RO" {
		return true
	}
	if _, ok := longitudesNumericas[pais]; ok {
		return true
	}
	_, ok := longitudesAlfanumericas[pais]
	return ok
}

func enLongitudes(s string, sizes []int) bool {
	for _, n := range sizes {
		if len(s) == n {
			return true
		}
	}
	return false
}
func digitos(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
func alfanumerico(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' && c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

func digitoNIF(s string, i int) int { return int(s[i] - '0') }
func sumaPonderada(s string, pesos ...int) int {
	n := 0
	for i, peso := range pesos {
		n += digitoNIF(s, i) * peso
	}
	return n
}
func numero(s string) int { n, _ := strconv.Atoi(s); return n }

func nifGeneralValido(pais, s string) bool {
	switch pais {
	case "AT":
		if len(s) != 9 || s[0] != 'U' || !digitos(s[1:]) {
			return false
		}
		sum := 4
		for i := 2; i <= 6; i += 2 {
			n := 2 * digitoNIF(s, i)
			if n >= 10 {
				n -= 9
			}
			sum += n
		}
		for i := 1; i <= 7; i += 2 {
			sum += digitoNIF(s, i)
		}
		return (10-sum%10)%10 == digitoNIF(s, 8)
	case "BE":
		return len(s) == 10 && digitos(s) && (s[0] == '0' || s[0] == '1') && 97-numero(s[:8])%97 == numero(s[8:])
	case "DE":
		if len(s) != 9 || !digitos(s) || s[0] == '0' {
			return false
		}
		v := 10
		for i := 0; i < 8; i++ {
			n := (v + digitoNIF(s, i)) % 10
			if n == 0 {
				n = 10
			}
			v = 2 * n % 11
		}
		check := 11 - v
		if check == 10 {
			check = 0
		}
		return check == digitoNIF(s, 8)
	case "DK":
		return len(s) == 8 && digitos(s) && s[0] != '0' && sumaPonderada(s, 2, 7, 6, 5, 4, 3, 2, 1)%11 == 0
	case "EE":
		if len(s) != 9 || !digitos(s) || s[:2] != "10" {
			return false
		}
		sum := sumaPonderada(s, 3, 7, 1, 3, 7, 1, 3, 7)
		return sum != 0 && (10-sum%10)%10 == digitoNIF(s, 8)
	case "EL":
		if len(s) != 9 || !digitos(s) || numero(s) == 0 {
			return false
		}
		sum := sumaPonderada(s, 256, 128, 64, 32, 16, 8, 4, 2)
		return sum%11%10 == digitoNIF(s, 8)
	case "FI":
		if len(s) != 8 || !digitos(s) {
			return false
		}
		mod := sumaPonderada(s, 7, 9, 10, 5, 8, 4, 2) % 11
		if mod == 1 {
			return false
		}
		if mod > 0 {
			mod = 11 - mod
		}
		return mod == digitoNIF(s, 7)
	case "HR":
		if len(s) != 11 || !digitos(s) {
			return false
		}
		p := 10
		for i := 0; i < 10; i++ {
			n := (digitoNIF(s, i) + p) % 10
			if n == 0 {
				n = 10
			}
			p = 2 * n % 11
		}
		check := 11 - p
		if check == 10 {
			check = 0
		}
		return check == digitoNIF(s, 10)
	case "HU":
		if len(s) != 8 || !digitos(s) {
			return false
		}
		sum := sumaPonderada(s, 9, 7, 3, 1, 9, 7, 3)
		return sum != 0 && (10-sum%10)%10 == digitoNIF(s, 7)
	case "IT":
		if len(s) != 11 || !digitos(s) || numero(s[:7]) == 0 {
			return false
		}
		p := numero(s[7:10])
		if p != 120 && p != 121 && p != 999 && p != 888 && (p < 1 || p > 100) {
			return false
		}
		sum := 0
		for i := 1; i < 10; i += 2 {
			n := 2 * digitoNIF(s, i)
			if n > 9 {
				n -= 9
			}
			sum += n + digitoNIF(s, i-1)
		}
		return (10-sum%10)%10 == digitoNIF(s, 10)
	case "LU":
		return len(s) == 8 && digitos(s) && numero(s[:6])%89 == numero(s[6:])
	case "MT":
		if len(s) != 8 || !digitos(s) || s[0] == '0' || strings.HasPrefix(s, "100000") {
			return false
		}
		return 37-sumaPonderada(s, 3, 4, 6, 7, 8, 9)%37 == numero(s[6:])
	case "PL":
		if len(s) != 10 || !digitos(s) {
			return false
		}
		mod := sumaPonderada(s, 6, 5, 7, 2, 3, 4, 5, 6, 7) % 11
		return mod != 10 && mod == digitoNIF(s, 9)
	case "PT":
		if len(s) != 9 || !digitos(s) || s[0] == '0' {
			return false
		}
		check := 11 - sumaPonderada(s, 9, 8, 7, 6, 5, 4, 3, 2)%11
		if check > 9 {
			check = 0
		}
		return check == digitoNIF(s, 8)
	case "RO":
		if len(s) < 2 || len(s) > 10 || !digitos(s) || s[0] == '0' {
			return false
		}
		s = strings.Repeat("0", 10-len(s)) + s
		check := sumaPonderada(s, 7, 5, 3, 2, 1, 7, 5, 3, 2) * 10 % 11
		if check == 10 {
			check = 0
		}
		return check == digitoNIF(s, 9)
	case "SI":
		if len(s) != 8 || !digitos(s) || s[0] == '0' {
			return false
		}
		check := 11 - sumaPonderada(s, 8, 7, 6, 5, 4, 3, 2)%11
		if check == 10 {
			check = 0
		}
		return check != 11 && check == digitoNIF(s, 7)
	case "SK":
		return len(s) == 10 && digitos(s) && s[0] != '0' && strings.ContainsRune("234789", rune(s[2])) && numero(s)%11 == 0
	case "BG":
		return nifBulgaroValido(s)
	case "CY":
		return nifChipriotaValido(s)
	case "CZ":
		return nifChecoValido(s)
	case "GB", "XI":
		return nifBritanicoValido(s)
	case "IE":
		return nifIrlandesValido(s)
	case "LT":
		return nifLituanoValido(s)
	case "SE":
		return nifSuecoValido(s)
	}
	return false
}

func fechaValida(anio, mes, dia int) bool {
	if mes < 1 || mes > 12 || dia < 1 {
		return false
	}
	d := time.Date(anio, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
	return d.Year() == anio && int(d.Month()) == mes && d.Day() == dia
}

func nifBulgaroValido(s string) bool {
	if !digitos(s) || len(s) != 9 && len(s) != 10 {
		return false
	}
	if len(s) == 9 {
		check := sumaPonderada(s, 1, 2, 3, 4, 5, 6, 7, 8) % 11
		if check == 10 {
			check = sumaPonderada(s, 3, 4, 5, 6, 7, 8, 9, 10) % 11
			if check == 10 {
				check = 0
			}
		}
		return check == digitoNIF(s, 8)
	}
	year, month, day := numero(s[:2]), numero(s[2:4]), numero(s[4:6])
	if month >= 21 && month <= 32 {
		year += 1800
		month -= 20
	} else if month >= 41 && month <= 52 {
		year += 2000
		month -= 40
	} else if month >= 1 && month <= 12 {
		year += 1900
	} else {
		month = 0
	}
	if fechaValida(year, month, day) {
		check := sumaPonderada(s, 2, 4, 8, 5, 10, 9, 7, 3, 6) % 11
		if check == 10 {
			check = 0
		}
		if check == digitoNIF(s, 9) {
			return true
		}
	}
	if sumaPonderada(s, 21, 19, 17, 13, 11, 9, 7, 3, 1)%10 == digitoNIF(s, 9) {
		return true
	}
	check := 11 - sumaPonderada(s, 4, 3, 2, 7, 6, 5, 4, 3, 2)%11
	if check == 11 {
		check = 0
	}
	return check != 10 && check == digitoNIF(s, 9)
}

func nifChipriotaValido(s string) bool {
	if len(s) != 9 || !digitos(s[:8]) || s[8] < 'A' || s[8] > 'Z' || !strings.ContainsRune("01234569", rune(s[0])) || s[:2] == "12" {
		return false
	}
	m := []int{1, 0, 5, 7, 9, 13, 15, 17, 19, 21}
	sum := 0
	for i := 0; i < 8; i++ {
		if i%2 == 0 {
			sum += m[digitoNIF(s, i)]
		} else {
			sum += digitoNIF(s, i)
		}
	}
	return byte('A'+sum%26) == s[8]
}

func nifChecoValido(s string) bool {
	if !digitos(s) {
		return false
	}
	switch len(s) {
	case 8:
		if s[0] == '9' {
			return false
		}
		check := 11 - sumaPonderada(s, 8, 7, 6, 5, 4, 3, 2)%11
		if check == 11 {
			check = 1
		}
		if check == 10 {
			check = 0
		}
		return check == digitoNIF(s, 7)
	case 9:
		if s[0] == '6' {
			check := 11 - sumaPonderada(s[1:], 8, 7, 6, 5, 4, 3, 2)%11
			m := []int{8, 8, 7, 6, 5, 4, 3, 2, 1, 0, 9, 8}
			return check >= 0 && check < len(m) && m[check] == digitoNIF(s, 8)
		}
		y, m, d := numero(s[:2]), numero(s[2:4]), numero(s[4:6])
		if y > 53 {
			return false
		}
		if m > 50 {
			m -= 50
		}
		return fechaValida(y, m, d)
	case 10:
		y, m, d := numero(s[:2]), numero(s[2:4]), numero(s[4:6])
		if y < 54 && ejercicioNacimientoCheco < y+2000 {
			return false
		}
		check := (y + m + d + numero(s[6:8]) + numero(s[8:10])) % 11
		if m > 50 {
			m -= 50
		}
		if m >= 21 && m <= 32 {
			m -= 20
		}
		if y > 53 {
			y += 1900
		} else {
			y += 2000
		}
		return fechaValida(y, m, d) && check == 0
	}
	return false
}

func nifBritanicoValido(s string) bool {
	if len(s) == 5 {
		if !digitos(s[2:]) {
			return false
		}
		n := numero(s[2:])
		return strings.HasPrefix(s, "GD") && n <= 499 || strings.HasPrefix(s, "HA") && n >= 500 && n <= 999
	}
	if len(s) != 9 && (len(s) != 12 || strings.HasSuffix(s, "000")) || !digitos(s) || strings.HasPrefix(s, "000000000") {
		return false
	}
	if s[0] == '0' && s[1] != '0' {
		return false
	}
	check := numero(s[7:9])
	first := numero(s[:7])
	if check > 96 {
		return false
	}
	sum := sumaPonderada(s, 8, 7, 6, 5, 4, 3, 2)
	a := (sum+check)%97 == 0 && !(first >= 100000 && first <= 999999) && !(first >= 9490001 && first <= 9700000) && !(first >= 9990001 && first <= 9999999)
	b := (sum+check+55)%97 == 0 && !(first >= 1 && first <= 32768) && !(first >= 32769 && first <= 1000000)
	return a != b
}

func nifIrlandesValido(s string) bool {
	if len(s) != 8 && len(s) != 9 || s[0] < '0' || s[0] > '9' || !digitos(s[2:7]) {
		return false
	}
	if len(s) == 8 {
		if s[7] < 'A' || s[7] > 'Z' {
			return false
		}
		if s[1] < '0' || s[1] > '9' {
			if !((s[1] >= 'A' && s[1] <= 'Z') || s[1] == '+' || s[1] == '*') || s[0] < '7' {
				return false
			}
			v := "0" + s[2:7] + s[:1] + s[7:]
			return byte("WABCDEFGHIJKLMNOPQRSTUV"[sumaPonderada(v, 8, 7, 6, 5, 4, 3, 2)%23]) == s[7]
		}
		return byte("WABCDEFGHIJKLMNOPQRSTUV"[sumaPonderada(s, 8, 7, 6, 5, 4, 3, 2)%23]) == s[7]
	}
	if s[1] < '0' || s[1] > '9' || s[8] < 'A' || s[8] > 'I' {
		return false
	}
	sum := sumaPonderada(s, 8, 7, 6, 5, 4, 3, 2) + 9*int(s[8]-'A'+1)
	return byte("WABCDEFGHIJKLMNOPQRSTUV"[sum%23]) == s[7]
}

func nifLituanoValido(s string) bool {
	if !digitos(s) || len(s) != 9 && len(s) != 12 {
		return false
	}
	if len(s) == 9 {
		if s[7] != '1' {
			return false
		}
		check := sumaPonderada(s, 1, 2, 3, 4, 5, 6, 7, 8) % 11
		if check == 10 {
			check = sumaPonderada(s, 3, 4, 5, 6, 7, 8, 9, 1) % 11
			if check == 10 {
				check = 0
			}
		}
		return check == digitoNIF(s, 8)
	}
	if s[10] != '1' {
		return false
	}
	check := sumaPonderada(s, 1, 2, 3, 4, 5, 6, 7, 8, 9, 1, 2) % 11
	if check == 10 {
		check = sumaPonderada(s, 3, 4, 5, 6, 7, 8, 9, 1, 2, 3, 4) % 11
		if check == 10 {
			check = 0
		}
	}
	return check == digitoNIF(s, 11)
}

func nifSuecoValido(s string) bool {
	if len(s) != 12 || !digitos(s) {
		return false
	}
	last := numero(s[10:])
	if last < 1 || last > 94 {
		return false
	}
	sum := 0
	for i := 0; i <= 8; i += 2 {
		n := 2 * digitoNIF(s, i)
		if n > 9 {
			n -= 9
		}
		sum += n
	}
	for i := 1; i <= 7; i += 2 {
		sum += digitoNIF(s, i)
	}
	return (10-sum%10)%10 == digitoNIF(s, 9)
}

func nifDeclaranteValido(s string) bool {
	s = strings.ToUpper(s)
	if len(s) != 9 {
		return false
	}
	const letras = "TRWAGMYFPDXBNJZSQVHLCKE"
	if digitos(s[:8]) {
		return s[8] == letras[numero(s[:8])%23]
	}
	if strings.ContainsRune("XYZ", rune(s[0])) && digitos(s[1:8]) {
		prefijo := strings.IndexByte("XYZ", s[0])
		return s[8] == letras[(prefijo*10000000+numero(s[1:8]))%23]
	}
	if strings.ContainsRune("KLM", rune(s[0])) && digitos(s[1:8]) {
		return s[8] == letras[numero(s[1:8])%23]
	}
	if s[0] < 'A' || s[0] > 'Z' || s[0] == 'I' || s[0] == 'O' || !digitos(s[1:8]) {
		return false
	}
	sum := 0
	for i := 1; i <= 7; i++ {
		n := digitoNIF(s, i)
		if i%2 == 1 {
			n *= 2
			n = n/10 + n%10
		}
		sum += n
	}
	check := (10 - sum%10) % 10
	if strings.ContainsRune("PQSRNW", rune(s[0])) {
		return s[8] == "JABCDEFGHI"[check]
	}
	return s[8] == byte('0'+check)
}

func nifFrancesValido(nif string) bool {
	const chars = "0123456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	if len(nif) != 11 || !digitos(nif[2:]) || nif[2:] == "000000000" {
		return false
	}
	a, b := strings.IndexByte(chars, nif[0]), strings.IndexByte(chars, nif[1])
	if a < 0 || b < 0 {
		return false
	}
	siren, _ := strconv.ParseInt(nif[2:], 10, 64)
	if a < 10 && b < 10 {
		key, _ := strconv.Atoi(nif[:2])
		return (siren*100+12)%97 == int64(key)
	}
	tmp := int64(24*a + b - 10)
	if a > 9 {
		tmp = int64(34*a + b - 100)
	}
	return (siren+tmp/11+1)%11 == tmp%11
}

func nifHolandesValido(nif string) bool {
	if len(nif) != 12 {
		return false
	}
	if digitos(nif[:9]) && nif[9] == 'B' && digitos(nif[10:]) && nif[10:] != "00" {
		sum := 0
		for i := 0; i < 8; i++ {
			sum += (9 - i) * int(nif[i]-'0')
		}
		check := sum % 11
		if check != 10 && int(nif[8]-'0') == check {
			return true
		}
	}
	if !digitos(nif[10:]) {
		return false
	}
	check, _ := strconv.Atoi(nif[10:])
	if check < 2 || check > 98 {
		return false
	}
	var decimal strings.Builder
	for _, c := range "NL" + nif {
		switch {
		case c >= '0' && c <= '9':
			decimal.WriteRune(c)
		case c >= 'A' && c <= 'Z':
			decimal.WriteString(strconv.Itoa(int(c-'A') + 10))
		case c == '+':
			decimal.WriteString("36")
		case c == '*':
			decimal.WriteString("37")
		default:
			return false
		}
	}
	n := new(big.Int)
	if _, ok := n.SetString(decimal.String(), 10); !ok {
		return false
	}
	return new(big.Int).Mod(n, big.NewInt(97)).Cmp(big.NewInt(1)) == 0
}

func nifLetonValido(nif string) bool {
	if len(nif) != 11 || !digitos(nif) {
		return false
	}
	if nif[0] > '3' {
		weights := []int{9, 1, 4, 8, 3, 10, 2, 5, 7, 6}
		sum := 0
		for i, w := range weights {
			sum += int(nif[i]-'0') * w
		}
		v := 3 - sum%11
		if v < -1 {
			v += 11
		} else if v == -1 {
			return false
		}
		return int(nif[10]-'0') == v
	}
	if nif[:2] > "31" && nif[0] == '3' {
		return true
	}
	day, _ := strconv.Atoi(nif[:2])
	month, _ := strconv.Atoi(nif[2:4])
	year, _ := strconv.Atoi(nif[4:6])
	if year > 15 {
		year += 1900
	} else {
		year += 2000
	}
	if day < 1 || month < 1 || month > 12 {
		return false
	}
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return d.Year() == year && int(d.Month()) == month && d.Day() == day
}
