package datosiva

import (
	"fmt"
	"strconv"
	"strings"
)

// CamposCuenta valida la cuenta nacional del registro RA3 y devuelve sus campos originales.
func CamposCuenta(iban string) (map[string]string, error) {
	valores := map[string]string{}
	if iban == "" {
		return valores, nil
	}
	fallo := fmt.Errorf("025.GRV: cuenta IBAN nacional inválida")
	if len(iban) != 24 || !strings.HasPrefix(iban, "ES") {
		return nil, fallo
	}
	for _, c := range iban[2:] {
		if c < '0' || c > '9' {
			return nil, fallo
		}
	}
	if iban[4:8] == "0000" || iban[14:] == "0000000000" {
		return nil, fallo
	}
	control := func(s string) byte {
		suma := 0
		for i, peso := range []int{1, 2, 4, 8, 5, 10, 9, 7, 3, 6} {
			suma += int(s[i]-'0') * peso
		}
		n := 11 - suma%11
		if n == 11 {
			n = 0
		} else if n == 10 {
			n = 1
		}
		return byte(n) + '0'
	}
	if iban[12] != control("00"+iban[4:12]) || iban[13] != control(iban[14:]) {
		return nil, fallo
	}
	resto := 0
	for _, c := range iban[4:] + "1428" + iban[2:4] {
		resto = (resto*10 + int(c-'0')) % 97
	}
	if resto != 1 {
		return nil, fallo
	}
	for i := 0; i < 6; i++ {
		valores["Declarante.CODIBAN"+strconv.Itoa(i+1)] = iban[i*4 : (i+1)*4]
	}
	valores["Declaracion.CODENT"] = iban[4:8]
	valores["Declaracion.CODSUC"] = iban[8:12]
	valores["Declaracion.DIGCON"] = iban[12:14]
	valores["Declaracion.NUMCTA"] = iban[14:]
	valores["Otros.PDF_DOMICILIACION"] = "S"
	return valores, nil
}
