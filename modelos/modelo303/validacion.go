package modelo303

import (
	"math/big"
	"strings"
)

func informacionIncompleta(c map[string]Importe) bool {
	for _, par := range [][2]string{{"50", "51"}, {"112", "113"}, {"53", "54"}, {"56", "57"}, {"68", "69"}, {"115", "116"}, {"71", "72"}, {"74", "75"}, {"83", "84"}, {"86", "87"}, {"89", "90"}} {
		if (leer(c, par[0]) == 0) != (leer(c, par[1]) == 0) {
			return true
		}
	}
	return false
}

func errorPrevioInformacion(d Declaracion) bool {
	const limite Centimos = 999999999999999
	for _, codigo := range []string{"29", "104", "105", "106", "107", "108", "109", "200", "201", "202", "203"} {
		valor := leer(d.Casillas, codigo)
		if valor > limite || valor < -limite {
			return true
		}
	}
	if leer(d.Casillas, "44") != 0 && !d.Hidrocarburos {
		return true
	}
	if d.Marcas["188"] && d.Marcas["189"] || !d.Marcas["2"] && (d.Marcas["188"] || d.Marcas["189"]) {
		return true
	}
	if !d.CriterioCaja && (leer(d.Casillas, "200") != 0 || leer(d.Casillas, "201") != 0 || !d.Marcas["187"] && (leer(d.Casillas, "202") != 0 || leer(d.Casillas, "203") != 0)) {
		return true
	}
	return false
}

// ValidarFiscal devuelve los errores fiscales para la validación ordinaria.
func ValidarFiscal(d Declaracion) []Incidencia {
	return EvaluarFiscal(d, ContextoValidacionFiscal{}).Errores
}

// EvaluarFiscal separa los rechazos de los avisos del módulo Java 303.
func EvaluarFiscal(d Declaracion, contexto ContextoValidacionFiscal) ResultadoValidacionFiscal {
	if contexto.Perfil != nil {
		perfil := contexto.Perfil
		marcas := make(map[string]bool, len(d.Marcas)+1)
		for codigo, valor := range d.Marcas {
			marcas[codigo] = valor
		}
		marcas["2"] = perfil.RegistroDevolucionMensual
		d.Marcas = marcas
		d.Hidrocarburos = perfil.Hidrocarburos
		d.CriterioCaja = perfil.CriterioCaja
		contexto.GranEmpresa = perfil.GranEmpresa
	}
	estructurales := Validar(d)
	r := ResultadoValidacionFiscal{Errores: validarFiscalActual(d)}
	agregarError := func(codigo, campo string) {
		r.Errores = append(r.Errores, Incidencia{Codigo: codigo, Campo: campo, Mensaje: codigo})
	}
	agregarAviso := func(codigo, campo string) {
		r.Avisos = append(r.Avisos, Incidencia{Codigo: codigo, Campo: campo, Mensaje: codigo})
	}
	const limiteImporte Centimos = 999999999999999
	const limiteResultado Centimos = 99999999999
	var erroresComunes []Incidencia
	for _, codigo := range []string{"03", "04", "05", "06", "07", "08", "09", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31", "33", "34", "35", "36", "38", "39", "40", "41", "42", "43", "46", "47", "50", "51", "52", "53", "54", "55", "56", "57", "58", "59", "60", "61", "62", "63", "64", "65", "66", "67", "68", "69", "70", "71", "72", "73", "74", "75", "76", "77", "78", "79", "80", "81", "82", "83", "84", "85", "86", "87", "88", "89", "90", "91", "92", "93", "94", "95", "96", "97", "98", "99", "100", "104", "105", "106", "107", "108", "109", "110", "111", "112", "113", "114", "115", "116", "117", "200", "201", "202", "203"} {
		valor := leer(d.Casillas, codigo)
		if valor > limiteImporte || valor < -limiteImporte {
			nombre := "error.importe.limiteSup"
			if len(codigo) == 2 && (codigo >= "03" && codigo <= "16" || codigo >= "50" && codigo <= "64" || codigo >= "68" && codigo <= "79" || codigo >= "83" && codigo <= "94") || codigo == "110" || codigo == "111" || codigo >= "112" && codigo <= "117" {
				nombre += ".partida"
			}
			incidencia := Incidencia{Codigo: nombre, Campo: "casillas." + codigo, Mensaje: nombre}
			if len(codigo) == 2 && (codigo >= "03" && codigo <= "28" || codigo >= "30" && codigo <= "31" || codigo >= "33" && codigo <= "34" || codigo >= "46" && codigo <= "47") || codigo == "110" || codigo == "111" {
				erroresComunes = append(erroresComunes, incidencia)
			} else {
				r.Errores = append(r.Errores, incidencia)
			}
		}
	}
	for _, codigo := range []string{"38", "39", "40", "41", "42", "43"} {
		if leer(d.Casillas, codigo) < 0 {
			agregarError("error.importe.negativo", "casillas."+codigo)
		}
	}
	for _, codigo := range []string{"38", "39", "43"} {
		valor := leer(d.Casillas, codigo)
		if valor > limiteResultado || valor < -limiteResultado {
			agregarError("error.importe.limiteSupAbsoluto", "casillas."+codigo)
		}
	}
	if contexto.DeudaTributaria == 0 && leer(d.Casillas, "39") > 0 && !contexto.TieneCuentaDevolucion {
		agregarError("error.adev.domiciliacion", "casillas.39")
	}
	if d.Complementaria && leer(d.Casillas, "43") <= 0 {
		if leer(d.Casillas, "40") != 0 || leer(d.Casillas, "39") != 0 && leer(d.Casillas, "42") != 0 {
			agregarError("error.comp.ingresar.negativo303", "casillas.43")
		}
		if leer(d.Casillas, "39") != 0 && leer(d.Casillas, "42") == 0 {
			codigo := "error.comp.dev.importe"
			if contexto.Resumen {
				codigo += ".resumen"
			}
			agregarAviso(codigo, "casillas.39")
		}
	}
	if leer(d.Casillas, "36") < 0 && d.TipoResultado == "C" && d.Marcas["2"] {
		codigo := "error.tipoRes.vacio.aviso"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.36")
	}
	if (d.Marcas["188"] || d.Marcas["189"]) && d.Periodo != "12M" {
		codigo := "aviso.prorrata.diciembre"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		if d.Marcas["188"] {
			agregarAviso(codigo, "marcas.188")
		}
		if d.Marcas["189"] {
			agregarAviso(codigo, "marcas.189")
		}
	}
	if !d.CriterioCaja {
		for _, codigo := range []string{"200", "201"} {
			if leer(d.Casillas, codigo) != 0 {
				agregarError("error.ccsp.informado", "casillas."+codigo)
			}
		}
		if !d.Marcas["187"] {
			for _, codigo := range []string{"202", "203"} {
				if leer(d.Casillas, codigo) != 0 {
					agregarError("error.ccdest.informado", "casillas."+codigo)
				}
			}
		}
	}
	if d.Marcas["187"] && leer(d.Casillas, "202") == 0 && leer(d.Casillas, "203") == 0 {
		codigo := "error.ccdest.vacio"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.202")
	}
	for _, par := range [][3]string{{"200", "201", "error.200201.mayor"}, {"202", "203", "error.202203.mayor"}} {
		if leer(d.Casillas, par[1]) > leer(d.Casillas, par[0]) {
			codigo := par[2]
			if contexto.Resumen {
				codigo += ".resumen"
			}
			agregarAviso(codigo, "casillas."+par[1])
		}
	}
	if !d.ProrrataGeneral && !d.ProrrataEspecial && d.Porcentajes["103"] != 0 {
		agregarError("error.103.informado", "porcentajes.103")
	}
	if d.Porcentajes["103"] < 0 || d.Porcentajes["103"] > 100000 {
		agregarError("error.porcentaje.rango", "porcentajes.103")
	}
	if (d.ProrrataGeneral || d.ProrrataEspecial) && d.PorcentajeProrrataImpresion == 0 {
		codigo := "error.porProrr.vacio"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "porcentajes.103")
	}
	sumaDeduccion, err := suma(leer(d.Casillas, "24"), leer(d.Casillas, "25"), leer(d.Casillas, "26"), leer(d.Casillas, "27"))
	if err == nil && leer(d.Casillas, "100") != sumaDeduccion {
		codigo := "error.ivaDeducible.sumatorio.303"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.100")
	}
	for _, par := range [][4]string{{"50", "51", "4", "51"}, {"112", "113", "5", "113"}, {"53", "54", "10", "54"}, {"56", "57", "21", "57"}, {"68", "69", "4", "69"}, {"115", "116", "5", "116"}, {"71", "72", "10", "72"}, {"74", "75", "21", "75"}, {"83", "84", "4", "84"}, {"86", "87", "10", "87"}, {"89", "90", "21", "90"}} {
		if informacionIncompleta(d.Casillas) || errorPrevioInformacion(d) {
			break
		}
		base, soportada := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if base == 0 || soportada == 0 {
			continue
		}
		tasa, _ := new(big.Int).SetString(par[2], 10)
		esperada, err := cuota(base, Centimos(tasa.Int64()*100))
		if err != nil {
			continue
		}
		diferencia := new(big.Int).Sub(big.NewInt(int64(soportada)), big.NewInt(int64(esperada)))
		diferencia.Abs(diferencia)
		fueraTolerancia := diferencia.Cmp(big.NewInt(100)) > 0
		tasaEfectiva := new(big.Int).Mul(big.NewInt(int64(soportada)), big.NewInt(1000))
		tasaEfectiva.Abs(tasaEfectiva)
		baseAbs := new(big.Int).Abs(big.NewInt(int64(base)))
		inferior := new(big.Int).Mul(baseAbs, big.NewInt(tasa.Int64()*10-1))
		superior := new(big.Int).Mul(baseAbs, big.NewInt(tasa.Int64()*10+1))
		if fueraTolerancia && (tasaEfectiva.Cmp(inferior) < 0 || tasaEfectiva.Cmp(superior) > 0) {
			agregarError("error.tipo.rango", "casillas."+par[3])
		}
	}
	if contexto.Presentacion && contexto.TipoPresentacion == "1" {
		nif := d.Declarante.NIF
		if !d.Marcas["2"] && !contexto.GranEmpresa && len(nif) == 9 && strings.ContainsRune("ABCDFGPQSUNWR", rune(nif[0])) {
			agregarAviso("aviso.declarante.telematico", "declarante.nif")
		}
		r.Errores = append(r.Errores, append([]Incidencia(nil), r.Errores...)...)
		r.Avisos = append(r.Avisos, append([]Incidencia(nil), r.Avisos...)...)
	}
	r.Errores = append(r.Errores, erroresComunes...)
	r.Errores = append(r.Errores, estructurales...)
	devengo := [][5]string{{"03", "04", "4", "39000", "41000"}, {"110", "111", "5", "49000", "51000"}, {"05", "06", "10", "99000", "101000"}, {"07", "08", "21", "209000", "211000"}, {"09", "10", "0.5", "4900", "5100"}, {"11", "12", "1.4", "13910", "14090"}, {"13", "14", "5.2", "51000", "53000"}, {"15", "16", "1.75", "16500", "18500"}}
	baseOCuotaVacia := false
	for _, par := range devengo {
		base, cuotaDeclarada := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if base == 0 && cuotaDeclarada != 0 {
			agregarError("error.base.vacio.partida", "casillas."+par[0])
			baseOCuotaVacia = true
		}
		if base != 0 && cuotaDeclarada == 0 {
			agregarError("error.cuota.vacio.partida", "casillas."+par[1])
			baseOCuotaVacia = true
		}
	}
	if !baseOCuotaVacia {
		for _, par := range devengo {
			base, declarada := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
			if base == 0 && declarada == 0 {
				continue
			}
			var tasa Centimos
			switch par[2] {
			case "4":
				tasa = 400
			case "5":
				tasa = 500
			case "10":
				tasa = 1000
			case "21":
				tasa = 2100
			case "0.5":
				tasa = 50
			case "1.4":
				tasa = 140
			case "5.2":
				tasa = 520
			case "1.75":
				tasa = 175
			}
			esperada, err := cuota(base, tasa)
			if err == nil {
				diferencia := new(big.Int).Sub(big.NewInt(int64(declarada)), big.NewInt(int64(esperada)))
				diferencia.Abs(diferencia)
				porcentaje := new(big.Int).Mul(new(big.Int).Abs(big.NewInt(int64(declarada))), big.NewInt(1000000))
				baseAbs := new(big.Int).Abs(big.NewInt(int64(base)))
				inferior, _ := new(big.Int).SetString(par[3], 10)
				superior, _ := new(big.Int).SetString(par[4], 10)
				inferior.Mul(inferior, baseAbs)
				superior.Mul(superior, baseAbs)
				if diferencia.Cmp(big.NewInt(100)) > 0 && (porcentaje.Cmp(inferior) < 0 || porcentaje.Cmp(superior) > 0) {
					agregarError("error.tipo.rango", "casillas."+par[1])
				}
			}
			if (base < 0) != (declarada < 0) {
				if par[0] == "09" {
					agregarAviso("error.cuota.signoBase.partida", "casillas."+par[0])
				} else {
					agregarError("error.cuota.signoBase.partida", "casillas."+par[0])
				}
			}
		}
	}
	if leer(d.Casillas, "110") != 0 || leer(d.Casillas, "111") != 0 {
		agregarAviso("aviso.importe.noVigente", "casillas.110")
	}
	if leer(d.Casillas, "17") != 0 && leer(d.Casillas, "26") == 0 {
		codigo := "error.devengado.noDeducible"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.17")
	}
	if leer(d.Casillas, "26") > leer(d.Casillas, "18") {
		codigo := "error.deducibleDevengado.mayor"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.18")
	}
	porcentajeBiz, existePorcentaje := d.Porcentajes["32"]
	if !existePorcentaje {
		porcentajeBiz = 0
	}
	if porcentajeBiz < 0 || porcentajeBiz > 100000 {
		agregarError("error.porcentaje.rango", "porcentajes.32")
	}
	if porcentajeBiz%10 != 0 {
		agregarError("error.porcentaje.decimales", "porcentajes.32")
	}
	if d.TributacionCeroBizkaia && porcentajeBiz != 0 {
		agregarError("error.porBiz.informado", "porcentajes.32")
	}
	if !d.TributacionCeroBizkaia && porcentajeBiz == 0 {
		agregarError("error.porBiz.noVacio", "porcentajes.32")
	}
	if leer(d.Casillas, "34") < 0 {
		agregarError("error.importe.negativo", "casillas.34")
	}
	if contexto.Perfil != nil {
		perfil := validarPerfilFiscal303(d, *contexto.Perfil, contexto.Resumen)
		r.Errores = append(r.Errores, perfil.Errores...)
		r.Avisos = append(r.Avisos, perfil.Avisos...)
	}
	return r
}
