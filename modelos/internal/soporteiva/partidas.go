package soporteiva

import (
	"fmt"
	"math/big"
	"strconv"
)

type Decimal struct {
	Valor  int64
	Escala int
}

type Partidas struct {
	Importes    map[string]int64
	Porcentajes map[string]int64
	Marcas      map[string]bool
	Textos      map[string]string
	Enteros     map[string]int64
	Decimales   map[string]Decimal
	Fechas      map[string]string
	Epigrafes   map[string]string
}

func (d Documento) Partidas() (Partidas, error) {
	p := Partidas{
		Importes: map[string]int64{}, Porcentajes: map[string]int64{}, Marcas: map[string]bool{},
		Textos: map[string]string{}, Enteros: map[string]int64{}, Decimales: map[string]Decimal{},
		Fechas: map[string]string{}, Epigrafes: map[string]string{},
	}
	vistos := map[string]bool{}
	for i, r := range d.Registros {
		if len(r.Tipo) != 5 || r.Tipo[:3] != "P00" {
			continue
		}
		partida, ok := r.Campo("PARTIDA")
		if !ok || partida.Blanco {
			return Partidas{}, fmt.Errorf("registro %d: partida ausente", i+1)
		}
		codigo := strconv.FormatInt(partida.Numero, 10)
		clave := codigo
		if vistos[clave] {
			return Partidas{}, fmt.Errorf("partida duplicada %s", clave)
		}
		vistos[clave] = true
		numero := func(nombre string) (int64, error) {
			campo, existe := r.Campo(nombre)
			if !existe || campo.Blanco {
				return 0, fmt.Errorf("registro %d: %s vacío", i+1, nombre)
			}
			return campo.Numero, nil
		}
		texto := func(nombre string) string {
			campo, _ := r.Campo(nombre)
			return campo.Texto
		}
		signo := func() (int64, error) {
			switch texto("SIGNO") {
			case "+":
				return 1, nil
			case "-":
				return -1, nil
			default:
				return 0, fmt.Errorf("registro %d: signo inválido", i+1)
			}
		}
		switch r.Tipo {
		case "P00IM", "P00N0":
			valor, err := numero("VALOR")
			if err != nil {
				return Partidas{}, err
			}
			s, err := signo()
			if err != nil {
				return Partidas{}, err
			}
			if r.Tipo == "P00IM" {
				p.Importes[codigo] = s * valor
			} else {
				p.Enteros[codigo] = s * valor
			}
		case "P00P2", "P00P3", "P00D2", "P00D3", "P00D6":
			if texto("SEPARADOR") != "." {
				return Partidas{}, fmt.Errorf("registro %d: separador decimal inválido", i+1)
			}
			entera, err := numero("PENTERA")
			if err != nil {
				return Partidas{}, err
			}
			decimal, err := numero("PDECIMAL")
			if err != nil {
				return Partidas{}, err
			}
			escala := 2
			if r.Tipo == "P00P3" || r.Tipo == "P00D3" {
				escala = 3
			} else if r.Tipo == "P00D6" {
				escala = 6
			}
			factor := int64(1)
			for j := 0; j < escala; j++ {
				factor *= 10
			}
			valor := new(big.Int).Mul(big.NewInt(entera), big.NewInt(factor))
			valor.Add(valor, big.NewInt(decimal))
			if !valor.IsInt64() || decimal >= factor {
				return Partidas{}, fmt.Errorf("registro %d: decimal fuera de rango", i+1)
			}
			if r.Tipo == "P00P2" || r.Tipo == "P00P3" {
				if r.Tipo == "P00P2" {
					valor.Mul(valor, big.NewInt(10))
				}
				if !valor.IsInt64() {
					return Partidas{}, fmt.Errorf("registro %d: porcentaje desbordado", i+1)
				}
				p.Porcentajes[codigo] = valor.Int64()
			} else {
				s, err := signo()
				if err != nil {
					return Partidas{}, err
				}
				p.Decimales[codigo] = Decimal{Valor: s * valor.Int64(), Escala: escala}
			}
		case "P00MR":
			marca := texto("MARCA")
			if marca != "X" && marca != "" {
				return Partidas{}, fmt.Errorf("registro %d: marca inválida", i+1)
			}
			p.Marcas[codigo] = marca == "X"
		case "P00TX":
			p.Textos[codigo] = texto("DESC_PARTIDA")
		case "P00FE":
			p.Fechas[codigo] = texto("FECHA")
		case "P00EP":
			p.Epigrafes[codigo] = texto("EPIGRAFE")
		default:
			return Partidas{}, fmt.Errorf("registro %d: partida de tipo %s sin proyección", i+1, r.Tipo)
		}
	}
	return p, nil
}
