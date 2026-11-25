package modelos

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

type casillasCompra struct {
	trimestre, anual int
	concepto         string
}

var desgloseCompras = map[string]map[string]casillasCompra{
	"compras":   {"4": {50, 142, "Compras de bienes corrientes al 4 %"}, "5": {112, 134, "Compras de bienes corrientes al 5 %"}, "10": {53, 145, "Compras de bienes corrientes al 10 %"}, "21": {56, 148, "Compras de bienes corrientes al 21 %"}, "OT": {62, 154, "Compras de bienes corrientes a otros tipos"}},
	"gastos":    {"4": {68, 160, "Gastos al 4 %"}, "5": {115, 196, "Gastos al 5 %"}, "10": {71, 163, "Gastos al 10 %"}, "21": {74, 166, "Gastos al 21 %"}, "OT": {77, 169, "Gastos a otros tipos"}},
	"inversion": {"4": {83, 175, "Bienes de inversión al 4 %"}, "5": {118, 227, "Bienes de inversión al 5 %"}, "10": {86, 178, "Bienes de inversión al 10 %"}, "21": {89, 181, "Bienes de inversión al 21 %"}, "OT": {92, 184, "Bienes de inversión a otros tipos"}},
}

var totalesCompras = map[string]casillasCompra{"compras": {65, 157, "Total compras de bienes corrientes"}, "gastos": {80, 172, "Total gastos"}, "inversion": {95, 187, "Total bienes de inversión"}}

func claseCompra(record *registros.Lroe, item line) string {
	if codigo(field(record, "Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF "+item.index)) == "I" {
		return "inversion"
	}
	if slices.Contains([]string{"600", "601", "602", "606", "608", "609"}, codigo(field(record, "Concepto "+item.index))) {
		return "compras"
	}
	return "gastos"
}

func acumularCompra(destino map[string]*sum, record *registros.Lroe, item line) {
	clase := claseCompra(record, item)
	tipo := item.rate
	if _, ok := desgloseCompras[clase][tipo]; !ok {
		tipo = "OT"
	}
	casillas := desgloseCompras[clase][tipo]
	for i, valor := range []sum{{amount: item.base}, {amount: item.supported}, {amount: item.deductible}} {
		for _, inicio := range []int{casillas.trimestre, totalesCompras[clase].trimestre} {
			clave := strconv.Itoa(inicio + i)
			if destino[clave] == nil {
				destino[clave] = &sum{}
			}
			destino[clave].add(valor.amount, record.ID)
		}
	}
}

func casillasDesglose(valores map[string]*sum, anual bool) []Casilla {
	resultado := []Casilla{}
	for _, clase := range []string{"compras", "gastos", "inversion"} {
		grupos := []casillasCompra{}
		for _, tipo := range []string{"4", "5", "10", "21", "OT"} {
			grupos = append(grupos, desgloseCompras[clase][tipo])
		}
		grupos = append(grupos, totalesCompras[clase])
		for _, grupo := range grupos {
			for i, concepto := range []string{"base imponible", "cuota soportada", "cuota deducible"} {
				clave := strconv.Itoa(grupo.trimestre + i)
				valor := valores[clave]
				if valor == nil {
					continue
				}
				if anual {
					clave = strconv.Itoa(grupo.anual + i)
				}
				resultado = append(resultado, Casilla{Casilla: clave, Concepto: fmt.Sprintf("%s: %s", grupo.concepto, concepto), Importe: valor.amount.String(), Registros: valor.records})
			}
		}
	}
	return resultado
}

func codigosDesglose() map[string]bool {
	codigos := map[string]bool{}
	for _, grupos := range desgloseCompras {
		for _, grupo := range grupos {
			for i := range 3 {
				codigos[strconv.Itoa(grupo.trimestre+i)] = true
			}
		}
	}
	for _, grupo := range totalesCompras {
		for i := range 3 {
			codigos[strconv.Itoa(grupo.trimestre+i)] = true
		}
	}
	return codigos
}

func indiceFamiliasDesglose(anual bool) map[string]string {
	familias := map[string]string{}
	for familia, grupos := range desgloseCompras {
		for _, grupo := range grupos {
			inicio := grupo.trimestre
			if anual {
				inicio = grupo.anual
			}
			for i := range 3 {
				familias[strconv.Itoa(inicio+i)] = familia
			}
		}
	}
	for familia, grupo := range totalesCompras {
		inicio := grupo.trimestre
		if anual {
			inicio = grupo.anual
		}
		for i := range 3 {
			familias[strconv.Itoa(inicio+i)] = familia
		}
	}
	return familias
}

var familiasDesglose = map[string]map[string]string{
	"303": indiceFamiliasDesglose(false),
	"390": indiceFamiliasDesglose(true),
}

func familiaDesglose(modelo, casilla string) string {
	return familiasDesglose[modelo][casilla]
}
