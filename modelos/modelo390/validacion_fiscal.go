package modelo390

import "math/big"
import "strings"

type ContextoValidacionFiscal struct {
	Resumen               bool
	Presentacion          bool
	TipoPresentacion      string
	Colectiva             bool
	GranEmpresa           bool
	Perfil                *PerfilFiscalDeclarante
	TieneCuentaDevolucion bool
	ComprobarFacturas     bool
}

type ResultadoValidacionFiscal struct {
	Errores []Incidencia
	Avisos  []Incidencia
}

func bloqueoTipoInfo390(d Declaracion) bool {
	for _, par := range [][2]string{{"26", "27"}, {"55", "56"}, {"57", "58"}, {"28", "29"}, {"30", "31"}} {
		if (leer(d.Casillas, par[0]) == 0) != (leer(d.Casillas, par[1]) == 0) {
			return true
		}
	}
	for _, par := range [][2]string{{"142", "143"}, {"134", "135"}, {"145", "146"}, {"148", "149"}, {"160", "161"}, {"196", "197"}, {"163", "164"}, {"166", "167"}, {"175", "176"}, {"227", "228"}, {"178", "179"}, {"181", "182"}} {
		base, cuota := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if base == 0 && cuota != 0 || par[0] != "134" && par[0] != "196" && par[0] != "227" && base != 0 && cuota == 0 {
			return true
		}
	}
	return false
}

// ValidarFiscal devuelve los errores críticos de la validación fiscal ordinaria.
func ValidarFiscal(d Declaracion) []Incidencia {
	return EvaluarFiscal(d, ContextoValidacionFiscal{}).Errores
}

// EvaluarFiscal separa errores críticos y avisos del módulo 390 fijado.
func EvaluarFiscal(d Declaracion, contexto ContextoValidacionFiscal) ResultadoValidacionFiscal {
	if contexto.Perfil != nil {
		d.CriterioCaja = contexto.Perfil.CriterioCaja
		d.GrupoEntidades = contexto.Perfil.GrupoEntidades
	}
	r := ResultadoValidacionFiscal{Errores: validarFiscalPrevio(d)}
	agregarError := func(codigo, campo, mensaje string) { r.Errores = append(r.Errores, Incidencia{codigo, campo, mensaje}) }
	agregarAviso := func(codigo, campo, mensaje string) { r.Avisos = append(r.Avisos, Incidencia{codigo, campo, mensaje}) }
	imp := func(codigo string) Centimos { return leer(d.Casillas, codigo) }
	granEmpresa, registroMensual := contexto.GranEmpresa, d.Marcas["80"]
	if contexto.Perfil != nil {
		granEmpresa = contexto.Perfil.GranEmpresa
		registroMensual = contexto.Perfil.RegistroDevolucionMensual
	}
	telematico := contexto.Presentacion && contexto.TipoPresentacion == "1" && !granEmpresa && !registroMensual && len(d.Declarante.NIF) == 9 && strings.ContainsRune("ABCDFGPQSUNWR", rune(d.Declarante.NIF[0]))
	if contexto.Presentacion && contexto.TipoPresentacion == "1" {
		devolucionSinDeuda := !contexto.Colectiva && leer(d.Casillas, "113") != 0 && leer(d.Casillas, "117") == 0
		for i := 0; i < 2; i++ {
			if devolucionSinDeuda {
				agregarAviso("511S.AVI", "casillas.117", "Revise la devolución sin deuda")
			}
			if telematico {
				agregarAviso("aviso.declarante.telematico", "declarante.nif", "Revise la presentación telemática del declarante jurídico")
			}
		}
	}
	por := func(codigo string) Milesimas {
		if v, ok := d.PorcentajesCalculados[codigo]; ok {
			return v
		}
		return d.Porcentajes[codigo]
	}
	for _, codigo := range []string{"81", "83", "85", "89", "87", "91", "99", "100", "95", "98", "97", "96"} {
		if new(big.Int).Abs(big.NewInt(int64(imp(codigo)))).Cmp(big.NewInt(999999999999999)) > 0 {
			agregarError("error.importe.limiteSup", "casillas."+codigo, "Importe de otros datos fuera del límite")
		}
	}
	for _, codigo := range []string{"81", "83", "85", "89", "87", "91", "99", "100", "97"} {
		if imp(codigo) < 0 {
			agregarError("error.importe.negativo", "casillas."+codigo, "Importe negativo en otros datos")
		}
	}
	if por("82")+por("84")+por("86")+por("88")+por("90") != 100000 {
		agregarError("error.porTot.noCien", "porcentajes.92", "Los porcentajes territoriales no suman 100 %")
	}
	if d.TributacionCeroBizkaia && por("88") != 0 {
		agregarError("error.porBiz.informado", "porcentajes.88", "Bizkaia figura con tributación cero y porcentaje informado")
	}
	if !d.TributacionCeroBizkaia && por("88") == 0 {
		agregarError("error.porBiz.noVacio", "porcentajes.88", "Falta el porcentaje de Bizkaia")
	}
	for _, par := range [][2]string{{"81", "82"}, {"83", "84"}, {"85", "86"}, {"89", "90"}} {
		if (imp(par[0]) == 0) != (por(par[1]) == 0) {
			agregarError("error.porcent.volumen", "casillas."+par[0], "Volumen y porcentaje territorial incoherentes")
		}
	}
	if por("88") != 100000 && (imp("87") == 0) != (por("88") == 0) {
		agregarError("error.porcent.volumen", "casillas.87", "Volumen y porcentaje de Bizkaia incoherentes")
	}
	for _, codigo := range []string{"88", "84", "86", "90", "82"} {
		if por(codigo)%10 != 0 {
			agregarError("error.porcentaje.decimales", "porcentajes."+codigo, "El porcentaje territorial admite dos decimales")
		}
	}
	if imp("91") == 0 && por("88") != 100000 {
		agregarError("error.volOperTt.vacio", "casillas.91", "Falta el volumen territorial total")
	}
	for _, codigo := range []string{"60", "61", "62", "63", "64", "65", "66"} {
		v := new(big.Int).Abs(big.NewInt(int64(imp(codigo))))
		if v.Cmp(big.NewInt(999999999999999)) > 0 {
			agregarError("error.importe.limiteSup", "casillas."+codigo, "Importe deducible fuera del límite")
		}
	}
	for _, codigo := range []string{"26", "55", "28", "30", "27", "56", "29", "31", "57", "58"} {
		v := new(big.Int).Abs(big.NewInt(int64(imp(codigo))))
		if v.Cmp(big.NewInt(999999999999999)) > 0 {
			agregarError("error.importe.limiteSup.partida", "casillas."+codigo, "Importe devengado fuera del límite")
		}
	}
	paresComunes := [][2]string{{"20", "21"}, {"51", "52"}, {"22", "23"}, {"24", "25"}, {"32", "33"}, {"34", "35"}, {"36", "37"}, {"38", "39"}}
	comunIncompleta := false
	for _, par := range paresComunes {
		if imp(par[0]) == 0 && imp(par[1]) != 0 {
			agregarError("error.base.vacio.partida", "casillas."+par[0], "La cuota común requiere base")
			comunIncompleta = true
		}
	}
	for _, par := range paresComunes {
		if imp(par[0]) != 0 && imp(par[1]) == 0 {
			agregarError("error.cuota.vacio.partida", "casillas."+par[1], "La base común requiere cuota")
			comunIncompleta = true
		}
	}
	for _, regla := range []struct {
		base, cuota        string
		tasa               Centimos
		inferior, superior int64
	}{
		{"20", "21", 400, 3900, 4100}, {"51", "52", 500, 4900, 5100}, {"22", "23", 1000, 9900, 10100}, {"24", "25", 2100, 20900, 21100},
		{"32", "33", 50, 490, 510}, {"34", "35", 140, 1391, 1409}, {"36", "37", 520, 5100, 5300}, {"38", "39", 175, 1650, 1850},
	} {
		base, cuotaDeclarada := imp(regla.base), imp(regla.cuota)
		if comunIncompleta || base == 0 || cuotaDeclarada == 0 {
			continue
		}
		if fueraTipo390(base, cuotaDeclarada, regla.tasa, regla.inferior, regla.superior) {
			agregarError("error.tipo.rango", "casillas."+regla.cuota, "La cuota supera la tolerancia del tipo aplicable")
		}
		if (base < 0) != (cuotaDeclarada < 0) {
			agregarError("error.cuota.signoBase.partida", "casillas."+regla.base, "Base y cuota tienen signo distinto")
		}
	}
	if imp("51") != 0 || imp("52") != 0 {
		agregarAviso("aviso.importe.noVigente", "casillas.51", "Tipo general 5 % no vigente")
	}
	for _, par := range paresComunes {
		for _, codigo := range par {
			v := new(big.Int).Abs(big.NewInt(int64(imp(codigo))))
			if v.Cmp(big.NewInt(999999999999999)) > 0 {
				agregarError("error.importe.limiteSup.partida", "casillas."+codigo, "Importe devengado fuera del límite")
			}
		}
	}
	if imp("40") != 0 && imp("63") == 0 {
		codigo := "error.devengado.noDeducible"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.40", "Adquisiciones interiores sin deducción")
	}
	if imp("63") > imp("41") {
		codigo := "error.deducibleDevengado.mayor"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.41", "La deducción supera la cuota devengada")
	}
	for _, par := range [][2]string{{"26", "27"}, {"55", "56"}, {"28", "29"}, {"30", "31"}} {
		if !d.RegimenEspecialSexies {
			if imp(par[0]) != 0 {
				agregarError("error.opsIntragrupo.noVacio", "casillas."+par[0], "Operación intragrupo sin régimen")
			}
			if imp(par[1]) != 0 {
				agregarError("error.opsIntragrupo.noVacio", "casillas."+par[1], "Operación intragrupo sin régimen")
			}
		}
	}
	for _, par := range [][2]string{{"26", "27"}, {"55", "56"}, {"57", "58"}, {"28", "29"}, {"30", "31"}} {
		if imp(par[0]) == 0 && imp(par[1]) != 0 {
			agregarError("error.base.vacio.partida", "casillas."+par[0], "La cuota requiere base")
		}
		if imp(par[0]) != 0 && imp(par[1]) == 0 {
			agregarError("error.cuota.vacio.partida", "casillas."+par[1], "La base requiere cuota")
		}
	}
	bloqueoTipoInfo := bloqueoTipoInfo390(d)
	for _, regla := range []struct {
		base, cuota        string
		tasa               Centimos
		inferior, superior int64
	}{
		{"26", "27", 400, 3900, 4100}, {"55", "56", 500, 4900, 5100}, {"57", "58", 62, 610, 630}, {"28", "29", 1000, 9900, 10100}, {"30", "31", 2100, 20900, 21100},
		{"142", "143", 400, 3900, 4100}, {"134", "135", 500, 4900, 5100}, {"145", "146", 1000, 9900, 10100}, {"148", "149", 2100, 20900, 21100},
		{"160", "161", 400, 3900, 4100}, {"196", "197", 500, 4900, 5100}, {"163", "164", 1000, 9900, 10100}, {"166", "167", 2100, 20900, 21100},
		{"175", "176", 400, 3900, 4100}, {"227", "228", 500, 4900, 5100}, {"178", "179", 1000, 9900, 10100}, {"181", "182", 2100, 20900, 21100},
	} {
		base, cuotaDeclarada := imp(regla.base), imp(regla.cuota)
		if bloqueoTipoInfo && (regla.base == "142" || regla.base == "134" || regla.base == "145" || regla.base == "148" || regla.base == "160" || regla.base == "196" || regla.base == "163" || regla.base == "166" || regla.base == "175" || regla.base == "227" || regla.base == "178" || regla.base == "181") {
			continue
		}
		if base == 0 || cuotaDeclarada == 0 {
			continue
		}
		if fueraTipo390(base, cuotaDeclarada, regla.tasa, regla.inferior, regla.superior) {
			agregarError("error.tipo.rango", "casillas."+regla.cuota, "La cuota supera la tolerancia del tipo aplicable")
		}
		if (base < 0) != (cuotaDeclarada < 0) && (regla.base == "26" || regla.base == "55" || regla.base == "57" || regla.base == "28" || regla.base == "30") {
			agregarError("error.cuota.signoBase.partida", "casillas."+regla.base, "Base y cuota intragrupo tienen signo distinto")
		}
	}
	for _, par := range [][2]string{{"134", "135"}, {"196", "197"}, {"227", "228"}} {
		if !bloqueoTipoInfo && imp(par[0]) != 0 && imp(par[1]) == 0 {
			agregarError("error.tipo.rango", "casillas."+par[1], "La cuota 5 % no alcanza el tipo declarado")
		}
	}
	if imp("55") != 0 || imp("56") != 0 {
		agregarAviso("aviso.importe.noVigente", "casillas.55", "Tipo intragrupo 5 % no vigente")
	}
	if imp("57") != 0 || imp("58") != 0 {
		agregarAviso("aviso.importe.noVigente", "casillas.57", "Recargo 0,62 % no vigente")
	}
	if !d.CriterioCaja {
		for _, codigo := range []string{"130", "131"} {
			if imp(codigo) != 0 {
				agregarError("error.ccsp.informado", "casillas."+codigo, "Criterio de caja no activo")
			}
		}
		if !d.Marcas["4"] {
			for _, codigo := range []string{"132", "133"} {
				if imp(codigo) != 0 {
					agregarError("error.ccdest.informado", "casillas."+codigo, "Destinatario de caja no marcado")
				}
			}
		}
	}
	if imp("131") > imp("130") {
		agregarAviso("error.130131.mayor", "casillas.131", "Cuota de caja superior a base")
	}
	if imp("133") > imp("132") {
		codigo := "error.132133.mayor"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.133", "Cuota de destinatario superior a base")
	}
	if d.Marcas["4"] && imp("132") == 0 && imp("133") == 0 {
		codigo := "error.ccdest.vacio"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.132", "Destinatario de caja sin importes")
	}
	for _, codigo := range []string{"130", "131", "132", "133"} {
		if new(big.Int).Abs(big.NewInt(int64(imp(codigo)))).Cmp(big.NewInt(999999999999999)) > 0 {
			agregarError("error.importe.limiteSup", "casillas."+codigo, "Importe de criterio de caja fuera del límite")
		}
	}
	if imp("218") == 0 {
		for _, codigo := range []string{"21", "23", "25", "27", "29", "31", "33", "35", "37", "39", "52", "56", "58"} {
			if imp(codigo) != 0 {
				aviso := "aviso.votot.cero.pantalla"
				if contexto.Resumen {
					aviso = "aviso.votot.cero"
				}
				agregarAviso(aviso, "casillas.218", "Hay IVA devengado sin volumen de operaciones")
				break
			}
		}
	}
	for _, codigo := range []string{"200", "201", "202", "203", "204", "205", "206", "207", "208", "209", "210", "211", "212", "216", "217", "220", "221", "222", "223"} {
		if new(big.Int).Abs(big.NewInt(int64(imp(codigo)))).Cmp(big.NewInt(999999999999999)) > 0 {
			agregarError("error.importe.limiteSup", "casillas."+codigo, "Importe de operaciones específicas fuera del límite")
		}
	}
	for _, codigo := range []string{"200", "201", "202", "203", "204", "205", "206", "207", "208", "209", "210", "211", "212", "216", "217", "220", "221", "222", "223"} {
		if imp(codigo) < 0 {
			agregarError("error.importe.negativo", "casillas."+codigo, "Volumen de operaciones negativo")
		}
	}
	baseDevengada := new(big.Int)
	for _, codigo := range []string{"20", "22", "24", "26", "28", "30", "51", "55", "44", "46"} {
		baseDevengada.Add(baseDevengada, big.NewInt(int64(imp(codigo))))
	}
	volumen := new(big.Int)
	for _, codigo := range []string{"218", "216", "217"} {
		volumen.Add(volumen, big.NewInt(int64(imp(codigo))))
	}
	if baseDevengada.Sub(baseDevengada, volumen).Cmp(big.NewInt(50000)) > 0 {
		codigo := "aviso.votot.ivadev.pantalla"
		if contexto.Resumen {
			codigo = "aviso.votot.ivadev"
		}
		agregarAviso(codigo, "casillas.218", "La base devengada supera el volumen declarado")
	}
	if (d.ProrrataGeneral || d.ProrrataEspecial || d.Marcas["193"] || d.Marcas["194"]) && d.PorcentajeProrrataImpresion == 0 {
		codigo := "error.porProrr.vacio2"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "porcentajeProrrataImpresion", "Falta el porcentaje de prorrata")
	}
	if !(d.ProrrataGeneral || d.ProrrataEspecial || d.Marcas["193"] || d.Marcas["194"]) && por("195") != 0 {
		agregarError("error.103.informado", "porcentajes.195", "Prorrata informada sin régimen")
	}
	if d.SinActividad {
		if d.ProrrataEspecial || d.Marcas["194"] {
			agregarAviso("error.prorratas.sinActividad", "marcas.194", "Prorrata especial incompatible con inactividad")
		}
		if d.ProrrataGeneral || d.Marcas["193"] {
			agregarAviso("error.prorratas.sinActividad", "marcas.193", "Prorrata general incompatible con inactividad")
		}
	}
	general := d.ProrrataGeneral || d.Marcas["193"]
	especial := d.ProrrataEspecial || d.Marcas["194"]
	if len(d.Prorratas) == 0 {
		if especial {
			agregarError("error.prorrata.noVacio", "marcas.194", "Prorrata especial marcada sin filas")
		}
		if general {
			agregarError("error.prorrata.noVacio", "marcas.193", "Prorrata general marcada sin filas")
		}
	} else {
		tieneGeneral, tieneEspecial := false, false
		for _, fila := range d.Prorratas {
			tieneGeneral = tieneGeneral || fila.Tipo == "G"
			tieneEspecial = tieneEspecial || fila.Tipo == "E"
		}
		if tieneGeneral && !general {
			agregarAviso("error.prorrata.marcarGnal", "marcas.193", "Existe prorrata general sin marca")
		}
		if !tieneGeneral && general {
			agregarAviso("error.prorrata.desmarcarGnal", "marcas.193", "Prorrata general marcada sin fila del tipo")
		}
		if tieneEspecial && !especial {
			agregarAviso("error.prorrata.marcarEsp", "marcas.194", "Existe prorrata especial sin marca")
		}
		if !tieneEspecial && especial {
			agregarAviso("error.prorrata.desmarcarEsp", "marcas.194", "Prorrata especial marcada sin fila del tipo")
		}
	}
	sumaDeducible := imp("60") + imp("62") + imp("63") + imp("64")
	if d.GrupoEntidades {
		sumaDeducible += imp("61")
	}
	if imp("192") != sumaDeducible {
		codigo := "error.ivaDeducible.sumatorio"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.192", "La información adicional de deducción no coincide")
	}
	if d.Marcas["80"] && (imp("110") != 0 || imp("112") != 0 || imp("113") != 0 || imp("114") != 0) {
		codigo := "error.resultado.regDevMensual"
		if d.GrupoEntidades {
			codigo = "error.resultado.grupos"
		}
		agregarError(codigo, "casillas.110", "Resultado incompatible con registro o grupo")
	}
	if d.Complementaria && !(imp("114") == 0 && (imp("113") == 0 || imp("116") == 0)) && imp("117") <= 0 {
		agregarError("error.comp.ingresar.negativo390", "casillas.117", "La complementaria exige deuda positiva")
	}
	if d.Complementaria && imp("117") <= 0 && imp("113") != 0 && imp("116") == 0 {
		codigo := "error.comp.dev.importe"
		if contexto.Resumen {
			codigo += ".resumen"
		}
		agregarAviso(codigo, "casillas.117", "Devolución complementaria sin devolución previa")
	}
	if contexto.Presentacion && !contexto.Colectiva && imp("113") != 0 && imp("117") == 0 && contexto.TipoPresentacion != "1" {
		codigo := "511S.AVI"
		if contexto.TipoPresentacion == "2" {
			codigo = "511I.AVI"
		}
		agregarAviso(codigo, "casillas.117", "Revise la devolución sin deuda")
	}
	if imp("117") == 0 && imp("113") != 0 && !contexto.TieneCuentaDevolucion {
		agregarError("error.adev.domiciliacion", "casillas.117", "Falta una cuenta para la devolución")
	}
	if imp("110") < 0 {
		if d.TipoResultado == "" {
			agregarError("error.tipoRes.vacio", "tipoResultado", "Falta el tipo de resultado")
		} else if d.TipoResultado == "C" {
			codigo := "error.tipoRes.vacio.aviso"
			if contexto.Resumen {
				codigo += ".resumen"
			}
			agregarAviso(codigo, "tipoResultado", "Revise la compensación")
		}
	}
	for _, codigo := range []string{"112", "113", "114", "115", "116", "117"} {
		if imp(codigo) < 0 {
			agregarError("error.importe.negativo", "casillas."+codigo, "Resultado negativo fuera de la casilla de resultado")
		}
	}
	for _, codigo := range []string{"110", "114", "115", "116"} {
		if new(big.Int).Abs(big.NewInt(int64(imp(codigo)))).Cmp(big.NewInt(999999999999999)) > 0 {
			agregarError("error.importe.limiteSup", "casillas."+codigo, "Importe de resultado fuera del límite")
		}
	}
	for _, codigo := range []string{"113", "112", "117"} {
		if imp(codigo) > 99999999999 || imp(codigo) < -99999999999 {
			agregarError("error.83.importe.limiteSup", "casillas."+codigo, "Importe del resultado fuera del límite")
		}
	}
	for _, grupo := range [][]string{
		{"142", "143", "144", "134", "135", "136", "145", "146", "147", "148", "149", "150", "151", "152", "153", "154", "155", "156", "157", "158", "159"},
		{"160", "161", "162", "196", "197", "198", "163", "164", "165", "166", "167", "168", "169", "170", "171", "172", "173", "174"},
		{"175", "176", "177", "227", "228", "229", "178", "179", "180", "181", "182", "183", "184", "185", "186", "187", "188", "189"},
		{"190", "191", "192"},
	} {
		for _, codigo := range grupo {
			if new(big.Int).Abs(big.NewInt(int64(imp(codigo)))).Cmp(big.NewInt(999999999999999)) > 0 {
				agregarError("error.importe.limiteSup.partida", "casillas."+codigo, "Importe de información adicional fuera del límite")
			}
		}
	}
	if contexto.ComprobarFacturas {
		validarFacturasFiscal(d, contexto, &r)
	}
	if contexto.Perfil != nil {
		perfil := validarPerfilFiscal390(d, *contexto.Perfil, contexto.Resumen)
		r.Errores = append(r.Errores, perfil.Errores...)
		r.Avisos = append(r.Avisos, perfil.Avisos...)
	}
	return r
}

func validarFacturasFiscal(d Declaracion, contexto ContextoValidacionFiscal, r *ResultadoValidacionFiscal) {
	agregarError := func(codigo, campo, mensaje string) { r.Errores = append(r.Errores, Incidencia{codigo, campo, mensaje}) }
	agregarAviso := func(codigo, campo, mensaje string) { r.Avisos = append(r.Avisos, Incidencia{codigo, campo, mensaje}) }
	for _, grupo := range []struct {
		nombre string
		rangos []RangoFacturas
	}{{"emitidas", d.Facturas.Emitidas}, {"recibidas", d.Facturas.Recibidas}} {
		series := map[string]bool{}
		for i, rango := range grupo.rangos {
			serie := strings.TrimSpace(rango.Serie)
			campo := grupo.nombre + "." + string(rune('1'+i))
			if serie == "" && (rango.Inicio != 0 || rango.Fin != 0) {
				agregarError("error.factura.28", "facturas."+campo+".serie", "Falta la serie de facturas")
			}
			if i > 0 && (serie != "" || rango.Inicio != 0 || rango.Fin != 0) {
				anterior := grupo.rangos[i-1]
				if strings.TrimSpace(anterior.Serie) == "" || anterior.Inicio == 0 || anterior.Fin == 0 {
					agregarError("error.factura.61", "facturas."+grupo.nombre+"."+string(rune('0'+i))+".serie", "Falta una línea de facturas anterior")
				}
			}
			if serie != "" {
				if series[serie] {
					agregarError("error.factura.27", "facturas."+campo+".serie", "Serie de facturas repetida")
				}
				series[serie] = true
			}
		}
	}
	if !d.Facturas.MarcaNoExisten && !d.SinActividad {
		emitida := len(d.Facturas.Emitidas) > 0 && strings.TrimSpace(d.Facturas.Emitidas[0].Serie) != ""
		recibida := len(d.Facturas.Recibidas) > 0 && strings.TrimSpace(d.Facturas.Recibidas[0].Serie) != ""
		if !emitida && !recibida {
			agregarError("error.factura.56", "facturas", "Faltan series de facturas")
		} else {
			devengado := false
			for _, codigo := range []string{"49", "21", "52", "23", "25", "54", "27", "56", "29", "31", "32", "58", "35", "37", "39", "45", "47"} {
				if leer(d.Casillas, codigo) != 0 {
					devengado = true
					break
				}
			}
			if devengado && !emitida {
				agregarError("error.factura.53", "facturas.emitidas.1.serie", "Falta serie emitida con IVA devengado")
			} else if leer(d.Casillas, "66") != 0 && !recibida {
				codigo := "aviso.factura.55"
				if contexto.Resumen {
					codigo += ".resumen"
				}
				agregarAviso(codigo, "facturas.recibidas.1.serie", "Hay deducción sin serie recibida")
			}
		}
	}
}

func fueraTipo390(base, declarada, tasa Centimos, inferior, superior int64) bool {
	esperada, err := cuota(base, tasa)
	if err != nil {
		return true
	}
	diferencia := new(big.Int).Sub(big.NewInt(int64(esperada)), big.NewInt(int64(declarada)))
	diferencia.Abs(diferencia)
	if diferencia.Cmp(big.NewInt(100)) <= 0 {
		return false
	}
	baseAbs := new(big.Int).Abs(big.NewInt(int64(base)))
	cuotaAbs := new(big.Int).Abs(big.NewInt(int64(declarada)))
	relacion := new(big.Int).Mul(cuotaAbs, big.NewInt(100000))
	limiteInferior := new(big.Int).Mul(baseAbs, big.NewInt(inferior))
	limiteSuperior := new(big.Int).Mul(baseAbs, big.NewInt(superior))
	return relacion.Cmp(limiteInferior) < 0 || relacion.Cmp(limiteSuperior) > 0
}
