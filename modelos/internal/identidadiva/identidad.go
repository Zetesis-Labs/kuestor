package identidadiva

import (
	"regexp"
	"strconv"
	"strings"
)

type Datos struct {
	NIF          string
	Nombre       string
	Epigrafe     string
	Internet     bool
	NIFDuplicado bool
}

type Incidencia struct {
	Codigo string
	Campo  string
}

type Resultado struct {
	Errores []Incidencia
	Avisos  []Incidencia
}

var separadorNombre = regexp.MustCompile(`\s+`)

// Evaluar reproduce las reglas de identidad comunes al imprimir IVA 303 y 390.
func Evaluar(d Datos) Resultado {
	var r Resultado
	nif := strings.ToUpper(d.NIF)
	if nif == "" {
		r.Errores = append(r.Errores, Incidencia{"095.GRV", "NIF"})
	} else {
		if !NIFValido(nif) {
			r.Errores = append(r.Errores, Incidencia{"010.GRV", "NIF"})
		}
		if !d.Internet && juridico(nif) && (len(nif) == 8 || len(nif) == 9) && strings.ContainsAny(nif[:1], "ABCDFGPQSUNWR") {
			r.Avisos = append(r.Avisos, Incidencia{"189.AVI", "NIF"})
		}
	}
	if d.NIFDuplicado {
		r.Errores = append(r.Errores, Incidencia{"110.GRV", "NIF"})
	}
	if d.Nombre == "" {
		r.Errores = append(r.Errores, Incidencia{"095.GRV", "NOMBRE"})
	} else if nif != "" && fisico(nif) {
		palabras := separadorNombre.Split(strings.ReplaceAll(d.Nombre, ",", ""), -1)
		for len(palabras) != 0 && palabras[len(palabras)-1] == "" {
			palabras = palabras[:len(palabras)-1]
		}
		if extranjero(nif) {
			if len(palabras) < 2 {
				r.Errores = append(r.Errores, Incidencia{"013.GRV", "NOMBRE"})
			}
		} else if len(palabras) < 3 {
			r.Errores = append(r.Errores, Incidencia{"012.GRV", "NOMBRE"})
		}
	}
	if d.Epigrafe != "" {
		if _, err := strconv.ParseInt(d.Epigrafe, 10, 32); err != nil {
			r.Errores = append(r.Errores, Incidencia{"028.GRV", "ACT_EPI"})
		} else if !strings.ContainsAny(d.Epigrafe[:1], "1234") {
			r.Errores = append(r.Errores, Incidencia{"132.GRV", "ACT_EPI"})
		} else if d.Epigrafe[0] == '2' && juridico(nif) {
			r.Errores = append(r.Errores, Incidencia{"571.GRV", "ACT_EPI"})
		}
	}
	return r
}

// NIFValido comprueba los dígitos de control admitidos por la impresión BILA.
func NIFValido(nif string) bool {
	nif = strings.ToUpper(nif)
	if len(nif) != 9 {
		return false
	}
	if fisico(nif) {
		numero := nif[:8]
		switch nif[0] {
		case 'X':
			numero = "0" + nif[1:8]
		case 'Y':
			numero = "1" + nif[1:8]
		case 'Z':
			numero = "2" + nif[1:8]
		case 'K', 'L', 'M', 'T':
			numero = nif[1:8]
		}
		for _, c := range numero {
			if c < '0' || c > '9' {
				return false
			}
		}
		valor, err := strconv.Atoi(numero)
		return err == nil && nif[8] == "TRWAGMYFPDXBNJZSQVHLCKE"[valor%23]
	}
	if !juridico(nif) || nif[0] < 'A' || nif[0] > 'Z' {
		return false
	}
	for i := 1; i < 8; i++ {
		if nif[i] < '0' || nif[i] > '9' {
			return false
		}
	}
	suma := 0
	for i := 1; i < 8; i++ {
		valor := int(nif[i] - '0')
		if i%2 == 1 {
			valor *= 2
			valor = valor/10 + valor%10
		}
		suma += valor
	}
	control := (10 - suma%10) % 10
	if strings.ContainsAny(nif[:1], "PQSRNW") {
		return nif[8] == "JABCDEFGHI"[control]
	}
	return nif[8] == byte('0'+control)
}

func fisico(nif string) bool {
	return nif != "" && strings.ContainsAny(nif[:1], "0123456789XYLKMZT")
}

func juridico(nif string) bool {
	return nif != "" && !fisico(nif) && nif[0] != 'I' && nif[0] != 'O'
}

func extranjero(nif string) bool {
	return (len(nif) == 8 || len(nif) == 9) && strings.ContainsAny(nif[:1], "XYZMT")
}
