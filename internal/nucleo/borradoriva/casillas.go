package borradoriva

import "strings"

func mapaCasillas(modelo string) map[string]string {
	m := make(map[string]string)
	poner := func(prefijo, campos, casillas string) {
		nombres := strings.Fields(campos)
		codigos := strings.Fields(casillas)
		for i, nombre := range nombres {
			m[prefijo+nombre] = codigos[i]
		}
	}
	if modelo == "303" {
		poner("liquidacion.ivaDevengado.regimenGeneral.",
			"base0000 cuota0000 base0400 cuota0400 base0500 cuota0500 base1000 cuota1000 base2100 cuota2100",
			"48 49 03 04 110 111 05 06 07 08")
		poner("liquidacion.ivaDevengado.recargoEquivalencia.",
			"base0050 cuota0050 base0140 cuota0140 base0520 cuota0520 base0175 cuota0175",
			"09 10 11 12 13 14 15 16")
		poner("liquidacion.ivaDevengado.",
			"intracomunitariasBase intracomunitariasCuota inversionSPBase inversionSPCuota modificacionGeneralBase modificacionGeneralCuota modificacionArt80Base modificacionArt80Cuota totalCuotaDevengada",
			"17 18 19 20 21 22 46 47 23")
		poner("liquidacion.ivaDeducible.",
			"operacionesInteriores importaciones intracomunitariasBS compensacionesREAGP regularizacionBienes regularizacionProrrata totalDeducir",
			"24 25 26 27 28 29 30")
		poner("liquidacion.", "diferencia regularizacionArt80 porcentajeBizkaia cuotaBizkaia cuotaCompensar", "31 45 32 33 34")
		poner("resultado.", "regularizacionAnual resultado compensar devolver ingresar ingresadoAnterior devueltoAnterior totalDeuda", "35 36 38 39 40 41 42 43")
		poner("criterioCaja.", "devengadoBase devengadoCuota adquisicionesBase adquisicionesCuota", "200 201 202 203")
		poner("infAdicional.", "totalBase totalCuotaSoportada totalCuotaDeducible", "98 99 100")
		poner("infAdicional.compras.",
			"base0400 cuotaSoportada0400 cuotaDeducible0400 base0500 cuotaSoportada0500 cuotaDeducible0500 base1000 cuotaSoportada1000 cuotaDeducible1000 base2100 cuotaSoportada2100 cuotaDeducible2100 baseOtros cuotaSoportadaOtros cuotaDeducibleOtros baseREAGP cuotaSoportadaREAGP cuotaDeducibleREAGP totalBase totalCuotaSoportada totalCuotaDeducible",
			"50 51 52 112 113 114 53 54 55 56 57 58 62 63 64 59 60 61 65 66 67")
		poner("infAdicional.gastos.",
			"base0400 cuotaSoportada0400 cuotaDeducible0400 base0500 cuotaSoportada0500 cuotaDeducible0500 base1000 cuotaSoportada1000 cuotaDeducible1000 base2100 cuotaSoportada2100 cuotaDeducible2100 baseOtros cuotaSoportadaOtros cuotaDeducibleOtros totalBase totalCuotaSoportada totalCuotaDeducible",
			"68 69 70 115 116 117 71 72 73 74 75 76 77 78 79 80 81 82")
		poner("infAdicional.bienes.",
			"base0400 cuotaSoportada0400 cuotaDeducible0400 base1000 cuotaSoportada1000 cuotaDeducible1000 base2100 cuotaSoportada2100 cuotaDeducible2100 baseOtros cuotaSoportadaOtros cuotaDeducibleOtros totalBase totalCuotaSoportada totalCuotaDeducible",
			"83 84 85 86 87 88 89 90 91 92 93 94 95 96 97")
		poner("opEspecificas.", "exportaciones intracomunitarias noSujLocalizacion sujInversionSP noSujVentanilla sujVentanilla", "104 105 106 107 108 109")
		return m
	}
	poner("liquidacion.ivaDevengado.regimenGeneral.",
		"base0000 cuota0000 base0400 cuota0400 base0500 cuota0500 base1000 cuota1000 base2100 cuota2100",
		"49 50 20 21 51 52 22 23 24 25")
	poner("liquidacion.ivaDevengado.intragrupo.",
		"base0000 cuota0000 base0400 cuota0400 base0500 cuota0500 base1000 cuota1000 base2100 cuota2100",
		"53 54 26 27 55 56 28 29 30 31")
	poner("liquidacion.ivaDevengado.recargoEquivalencia.",
		"base0050 cuota0050 base0062 cuota0062 base0140 cuota0140 base0520 cuota0520 base0175 cuota0175",
		"32 33 57 58 34 35 36 37 38 39")
	poner("liquidacion.ivaDevengado.",
		"intracomunitariasBase intracomunitariasCuota inversionSPBase inversionSPCuota modificacionGeneralBase modificacionGeneralCuota modificacionArt80Base modificacionArt80Cuota totalCuotaDevengada",
		"40 41 42 43 44 45 46 47 48")
	poner("liquidacion.ivaDeducible.",
		"operacionesInteriores operacionesIntragupo importaciones intracomunitariasBS compensacionesREAGP regularizacionBienes totalDeducir",
		"60 61 62 63 64 65 66")
	poner("liquidacion.",
		"volumenComun porcentajeComun volumenAlava porcentajeAlava volumenGipuzkoa porcentajeGipuzkoa volumenBizkaia porcentajeBizkaia volumenNavarra porcentajeNavarra volumenTotal porcentajeTotal diferencia regularizacionArt80 cuotaBizkaia cuotaCompensar diferenciaCuotaBizkaiaCompensar ingresadoDFB devueltoDFB",
		"81 82 83 84 85 86 87 88 89 90 91 92 95 120 96 97 98 99 100")
	poner("resultado.", "resultado compensar devolver ingresar ingresadoAnterior devueltoAnterior totalDeuda", "110 112 113 114 115 116 117")
	poner("criterioCaja.", "devengadoBase devengadoCuota adquisicionesBase adquisicionesCuota", "130 131 132 133")
	poner("infAdicional.existencias.", "iniciales finales", "140 141")
	poner("infAdicional.", "totalBase totalCuotaSoportada totalCuotaDeducible", "190 191 192")
	poner("infAdicional.compras.",
		"base0400 cuotaSoportada0400 cuotaDeducible0400 base0500 cuotaSoportada0500 cuotaDeducible0500 base1000 cuotaSoportada1000 cuotaDeducible1000 base2100 cuotaSoportada2100 cuotaDeducible2100 baseOtros cuotaSoportadaOtros cuotaDeducibleOtros baseREAGP cuotaSoportadaREAGP cuotaDeducibleREAGP totalBase totalCuotaSoportada totalCuotaDeducible",
		"142 143 144 134 135 136 145 146 147 148 149 150 154 155 156 151 152 153 157 158 159")
	poner("infAdicional.gastos.",
		"base0400 cuotaSoportada0400 cuotaDeducible0400 base0500 cuotaSoportada0500 cuotaDeducible0500 base1000 cuotaSoportada1000 cuotaDeducible1000 base2100 cuotaSoportada2100 cuotaDeducible2100 baseOtros cuotaSoportadaOtros cuotaDeducibleOtros totalBase totalCuotaSoportada totalCuotaDeducible",
		"160 161 162 196 197 198 163 164 165 166 167 168 169 170 171 172 173 174")
	poner("infAdicional.bienes.",
		"base0400 cuotaSoportada0400 cuotaDeducible0400 base0500 cuotaSoportada0500 cuotaDeducible0500 base1000 cuotaSoportada1000 cuotaDeducible1000 base2100 cuotaSoportada2100 cuotaDeducible2100 baseOtros cuotaSoportadaOtros cuotaDeducibleOtros totalBase totalCuotaSoportada totalCuotaDeducible",
		"175 176 177 227 228 229 178 179 180 181 182 183 184 185 186 187 188 189")
	poner("volumenOperaciones.",
		"regimenGeneral regimenCC intracomunitarias exportaciones exentas noSujLocalizacion sujInversionSP noSujVentanilla sujVentanilla instalacion regimenSimplificado regimenREAGP recargo bienesUsados agenciasViaje intragrupo inmuebles bienesInversion total",
		"200 201 202 203 204 205 206 207 208 209 210 211 212 213 214 215 216 217 218")
	poner("opEspecificas.", "noSujConDeduccion noSujSinDeduccion subvencionesExplotacion subvencionesCapital", "220 221 222 223")
	return m
}
