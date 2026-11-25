package declaraciones

import (
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

func antecedentesDeclarados303(ejercicio int, trimestres []Quarter) []modelo390.Antecedente303 {
	resultado := []modelo390.Antecedente303{}
	for _, trimestre := range trimestres {
		if trimestre.Declaracion == nil || trimestre.Estado == "solo_borrador" {
			continue
		}
		antecedente := modelo390.Antecedente303{
			Ejercicio:       ejercicio,
			Periodo:         trimestre.Trimestre,
			Resultado:       importeAntecedente303(trimestre.CasillasDeclaradas, "36"),
			SaldoACompensar: importeAntecedente303(trimestre.CasillasDeclaradas, "38"),
			Procedencia:     modelo390.Procedencia{Referencia: *trimestre.Declaracion, Motivo: "Casillas observadas en la declaración; no acreditan ingresos ni devoluciones efectivas"},
		}
		if trimestre.DeclaracionAmbigua {
			antecedente.Resultado = modelo390.Importe{}
			antecedente.SaldoACompensar = modelo390.Importe{}
			antecedente.Procedencia = modelo390.Procedencia{
				Referencia: strings.Join(append([]string{*trimestre.Declaracion}, trimestre.OtrasVersiones...), ", "),
				Motivo:     "Hay versiones incompatibles; ningún resultado ni saldo se considera acreditado hasta resolver su vigencia",
			}
		}
		resultado = append(resultado, antecedente)
	}
	return resultado
}

func importeAntecedente303(casillas *jsonorden.Object, codigo string) modelo390.Importe {
	if casillas == nil {
		return modelo390.Importe{}
	}
	v, existe := casillas.Get(codigo)
	texto, esTexto := v.(string)
	if !existe || !esTexto {
		return modelo390.Importe{}
	}
	importe, err := importes.Money(texto)
	if err != nil || importe == nil {
		return modelo390.Importe{}
	}
	return modelo390.Importe{Centimos: modelo390.Centimos(importes.Of(importe)), Presente: true}
}
