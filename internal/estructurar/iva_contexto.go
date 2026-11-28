package estructurar

import (
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

// contextoIVA saca del 390 del ejercicio anterior el saldo a compensar. Vale un justificante con registro; si no lo
// hay y el titular cerró el expediente de ese 390 (confirmado), vale la declaración del archivo (ADR 0014).
func contextoIVA(previous []*registros.Document, confirmado bool) declaraciones.ContextoIVA {
	result := declaraciones.ContextoIVA{}
	latest := ""
	var candidates, declarations []*registros.Document
	for _, d := range previous {
		if d.ModeloCatalogado == nil || *d.ModeloCatalogado != "390" {
			continue
		}
		if d.ClaseDocumental == "declaracion" {
			declarations = append(declarations, d)
			continue
		}
		if (d.ClaseDocumental != "justificante" && d.ClaseDocumental != "justificante_presentacion") || d.RegistroJustificante == nil || *d.RegistroJustificante == "" {
			continue
		}
		candidates = append(candidates, d)
		if d.FechaPresentacion != nil && *d.FechaPresentacion > latest {
			latest = *d.FechaPresentacion
		}
	}
	if len(candidates) == 0 && confirmado {
		candidates = declarations
	}
	for _, d := range candidates {
		if d.FechaPresentacion != nil && *d.FechaPresentacion < latest {
			continue
		}
		if d.Boxes() == nil {
			return declaraciones.ContextoIVA{}
		}
		amount, ok := saldoACompensar(d.Boxes())
		if !ok {
			return declaraciones.ContextoIVA{}
		}
		if amount < 0 || (result.CompensacionAnteriorConocida && result.CompensacionAnterior != amount) {
			return declaraciones.ContextoIVA{}
		}
		if d.Validacion != nil && !d.Validacion.Cumple {
			return declaraciones.ContextoIVA{}
		}
		result.CompensacionAnteriorConocida = true
		result.CompensacionAnterior = amount
		result.FuenteCompensacionAnterior = d.Fuente
	}
	return result
}

// saldoACompensar lee la casilla 112 de un 390 presentado. Sin ella, un resultado de la liquidación (110) a ingresar o
// nulo acredita que no queda nada que compensar; uno negativo no dice si se compensa o se pidió devolución.
func saldoACompensar(boxes *jsonorden.Object) (importes.Cents, bool) {
	importe := func(casilla string) (importes.Cents, bool, bool) {
		value, present := boxes.Get(casilla)
		if !present {
			return 0, false, true
		}
		text, ok := value.(string)
		if !ok {
			return 0, true, false
		}
		money, err := importes.Money(text)
		if err != nil || money == nil {
			return 0, true, false
		}
		return importes.Of(money), true, true
	}
	if amount, present, ok := importe("112"); present || !ok {
		return amount, ok
	}
	if resultado, present, ok := importe("110"); present && ok && resultado >= 0 {
		return 0, true
	}
	return 0, false
}
