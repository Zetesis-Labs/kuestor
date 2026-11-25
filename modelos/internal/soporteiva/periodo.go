package soporteiva

import "fmt"

func Periodo(modelo, codigo string) (string, error) {
	if modelo == "390" {
		if codigo == "0" {
			return "0A", nil
		}
		return "", fmt.Errorf("período BFADAT 390 %q desconocido", codigo)
	}
	if modelo == "303" {
		if len(codigo) == 1 && codigo[0] >= '1' && codigo[0] <= '4' {
			return codigo + "T", nil
		}
		meses := map[string]string{"E": "1M", "F": "2M", "M": "3M", "I": "4M", "Y": "5M", "L": "6M", "U": "7M", "Q": "8M", "S": "9M", "T": "10M", "V": "11M", "W": "12M"}
		if periodo, ok := meses[codigo]; ok {
			return periodo, nil
		}
		return "", fmt.Errorf("período BFADAT 303 %q desconocido", codigo)
	}
	return "", fmt.Errorf("modelo %q desconocido", modelo)
}

func CodigoPeriodo(modelo, periodo string) (string, error) {
	if modelo == "390" && (periodo == "0A" || periodo == "0") {
		return "0", nil
	}
	if modelo == "303" {
		if len(periodo) == 2 && periodo[1] == 'T' && periodo[0] >= '1' && periodo[0] <= '4' {
			return periodo[:1], nil
		}
		meses := map[string]string{"1M": "E", "2M": "F", "3M": "M", "4M": "I", "5M": "Y", "6M": "L", "7M": "U", "8M": "Q", "9M": "S", "10M": "T", "11M": "V", "12M": "W"}
		if codigo, ok := meses[periodo]; ok {
			return codigo, nil
		}
	}
	return "", fmt.Errorf("período %s/%s sin código BFADAT acreditado", modelo, periodo)
}
