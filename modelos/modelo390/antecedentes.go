package modelo390

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Antecedente303 struct {
	Ejercicio       int
	Periodo         string
	Resultado       Importe
	Ingresado       Importe
	Devuelto        Importe
	SaldoACompensar Importe
	Procedencia     Procedencia
}

type ResumenAntecedentes struct {
	Ingresado          Importe
	Devuelto           Importe
	UltimoSaldo        Importe
	PeriodoUltimoSaldo string
}

// ResumirAntecedentes suma pagos y devoluciones acreditados, sin inferirlos del resultado.
// Un total permanece ausente si algún período no acredita su importe, incluso si es cero.
func ResumirAntecedentes(ejercicio int, antecedentes []Antecedente303) (ResumenAntecedentes, error) {
	if errores := validarAntecedentes(ejercicio, antecedentes); len(errores) > 0 {
		return ResumenAntecedentes{}, fmt.Errorf("antecedentes 390: %v", errores)
	}
	r := ResumenAntecedentes{Ingresado: Importe{Presente: len(antecedentes) > 0}, Devuelto: Importe{Presente: len(antecedentes) > 0}}
	ultimo := 0
	for _, a := range antecedentes {
		_, mesFin, _ := mesesAntecedente(a.Periodo)
		if mesFin > ultimo {
			ultimo = mesFin
			r.UltimoSaldo = a.SaldoACompensar
			r.PeriodoUltimoSaldo = a.Periodo
		}
		for _, par := range []struct {
			total *Importe
			valor Importe
		}{{&r.Ingresado, a.Ingresado}, {&r.Devuelto, a.Devuelto}} {
			if !par.valor.Presente {
				par.total.Presente = false
				continue
			}
			total, err := suma(par.total.Centimos, par.valor.Centimos)
			if err != nil {
				return ResumenAntecedentes{}, err
			}
			par.total.Centimos = total
		}
	}
	if !r.Ingresado.Presente {
		r.Ingresado.Centimos = 0
	}
	if !r.Devuelto.Presente {
		r.Devuelto.Centimos = 0
	}
	return r, nil
}

// AplicarAntecedentes conserva el detalle de los 303 y lleva ingresos y devoluciones a 99/100.
// No cambia el saldo del ejercicio anterior (97) ni la declaración anual previa (115/116).
func AplicarAntecedentes(d Declaracion, antecedentes []Antecedente303) (Declaracion, error) {
	r, err := ResumirAntecedentes(d.Ejercicio, antecedentes)
	if err != nil {
		return Declaracion{}, err
	}
	if !r.Ingresado.Presente || !r.Devuelto.Presente {
		return Declaracion{}, fmt.Errorf("antecedentes 390: faltan importes acreditados de ingreso o devolución; un resultado declarado no acredita el pago")
	}
	for _, k := range []string{"99", "100"} {
		if _, manual := d.Manuales[k]; manual {
			return Declaracion{}, fmt.Errorf("antecedentes 390: casilla %s tiene una decisión manual; resuelva el conflicto antes de sustituirla", k)
		}
	}
	d = copiarDeclaracion(d)
	if d.Casillas == nil {
		d.Casillas = map[string]Importe{}
	}
	d.Antecedentes = slices.Clone(antecedentes)
	d.Casillas["99"] = r.Ingresado
	d.Casillas["100"] = r.Devuelto
	return d, nil
}

func validarAntecedentes(ejercicio int, antecedentes []Antecedente303) []Incidencia {
	var errores []Incidencia
	meses := map[int]bool{}
	periodicidades := map[string]bool{}
	for i, a := range antecedentes {
		campo := fmt.Sprintf("antecedentes[%d]", i)
		agregar := func(codigo, mensaje string) { errores = append(errores, Incidencia{codigo, campo, mensaje}) }
		if a.Ejercicio != ejercicio {
			agregar("antecedente_ejercicio", "El 303 debe corresponder al ejercicio del 390")
		}
		inicio, fin, err := mesesAntecedente(a.Periodo)
		if err != nil {
			agregar("antecedente_periodo", err.Error())
		} else {
			periodicidad := a.Periodo[len(a.Periodo)-1:]
			periodicidades[periodicidad] = true
			if len(periodicidades) > 1 {
				agregar("antecedente_periodicidad", "Los antecedentes mezclan 303 trimestrales y mensuales en el mismo ejercicio")
			}
			for mes := inicio; mes <= fin; mes++ {
				if meses[mes] {
					agregar("antecedente_solapado", "Los períodos se duplican o solapan")
					break
				}
			}
			for mes := inicio; mes <= fin; mes++ {
				meses[mes] = true
			}
		}
		if strings.TrimSpace(a.Procedencia.Referencia) == "" || strings.TrimSpace(a.Procedencia.Motivo) == "" {
			agregar("antecedente_fuente", "Cada antecedente requiere referencia y motivo")
		}
		for _, v := range []Importe{a.Ingresado, a.Devuelto, a.SaldoACompensar} {
			if v.Presente && v.Centimos < 0 {
				agregar("antecedente_negativo", "Ingresos, devoluciones y saldo deben ser magnitudes no negativas")
			}
		}
		for _, v := range []Importe{a.Resultado, a.Ingresado, a.Devuelto, a.SaldoACompensar} {
			if !v.Presente && v.Centimos != 0 {
				agregar("antecedente_ausente_con_valor", "Un importe ausente no puede llevar céntimos")
			}
		}
	}
	return errores
}

func mesesAntecedente(periodo string) (int, int, error) {
	if periodo == "4T" {
		return 0, 0, fmt.Errorf("período 303 %q no existe en Bizkaia (catálogo MT_SIN4T): el cuarto trimestre se liquida en el propio 390", periodo)
	}
	if strings.HasSuffix(periodo, "T") {
		n, err := strconv.Atoi(strings.TrimSuffix(periodo, "T"))
		if err == nil && n >= 1 && n <= 3 {
			return (n-1)*3 + 1, n * 3, nil
		}
	}
	if strings.HasSuffix(periodo, "M") {
		n, err := strconv.Atoi(strings.TrimSuffix(periodo, "M"))
		if err == nil && n >= 1 && n <= 12 {
			return n, n, nil
		}
	}
	return 0, 0, fmt.Errorf("período 303 inválido: %q", periodo)
}
