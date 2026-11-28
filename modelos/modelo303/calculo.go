package modelo303

import (
	"fmt"
	"maps"
	"math/big"
	"strconv"
	"strings"
)

var catalogo303 = map[string]map[string]bool{
	"importe":    conjunto("3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 33 34 35 36 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 71 72 73 74 75 76 77 78 79 80 81 82 83 84 85 86 87 88 89 90 91 92 93 94 95 96 97 98 99 100 104 105 106 107 108 109 110 111 112 113 114 115 116 117 200 201 202 203"),
	"marca":      conjunto("1 2 37 101 102 186 187 188 189"),
	"porcentaje": conjunto("32 103"),
	"texto":      conjunto("185"),
}

func conjunto(lista string) map[string]bool {
	r := make(map[string]bool)
	for _, codigo := range strings.Fields(lista) {
		r[codigo] = true
	}
	return r
}

func codigoCatalogo(codigo string) string {
	n := strings.TrimLeft(codigo, "0")
	if n == "" {
		return "0"
	}
	return n
}

func codigoCanonico(codigo string) string {
	return codigoCatalogo(codigo)
}

func codigoImporteCanonico(codigo string) string {
	n := codigoCatalogo(codigo)
	if len(n) == 1 && n >= "0" && n <= "9" {
		return "0" + n
	}
	return n
}

func periodo303Valido(periodo string) bool {
	if periodo == "1T" || periodo == "2T" || periodo == "3T" {
		return true
	}
	if !strings.HasSuffix(periodo, "M") {
		return false
	}
	mes, err := strconv.Atoi(strings.TrimSuffix(periodo, "M"))
	return err == nil && mes >= 1 && mes <= 12 && periodo == strconv.Itoa(mes)+"M"
}

func suma(valores ...Centimos) (Centimos, error) {
	total := new(big.Int)
	for _, valor := range valores {
		total.Add(total, big.NewInt(int64(valor)))
	}
	if !total.IsInt64() || total.BitLen() > 63 {
		return 0, fmt.Errorf("desbordamiento de importe")
	}
	return Centimos(total.Int64()), nil
}

func cuota(base, porcentaje Centimos) (Centimos, error) {
	producto := new(big.Int).Mul(big.NewInt(int64(base)), big.NewInt(int64(porcentaje)))
	divisor := big.NewInt(10000)
	valor, resto := new(big.Int).QuoRem(producto, divisor, new(big.Int))
	doble := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if doble.Cmp(divisor) >= 0 {
		if producto.Sign() < 0 {
			valor.Sub(valor, big.NewInt(1))
		} else {
			valor.Add(valor, big.NewInt(1))
		}
	}
	if !valor.IsInt64() || valor.BitLen() > 63 {
		return 0, fmt.Errorf("desbordamiento de cuota")
	}
	return Centimos(valor.Int64()), nil
}

func cuotaMilesimas(base Centimos, porcentaje Milesimas) (Centimos, error) {
	producto := new(big.Int).Mul(big.NewInt(int64(base)), big.NewInt(int64(porcentaje)))
	divisor := big.NewInt(100000)
	valor, resto := new(big.Int).QuoRem(producto, divisor, new(big.Int))
	doble := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if doble.Cmp(divisor) >= 0 {
		if producto.Sign() < 0 {
			valor.Sub(valor, big.NewInt(1))
		} else {
			valor.Add(valor, big.NewInt(1))
		}
	}
	if !valor.IsInt64() || valor.BitLen() > 63 {
		return 0, fmt.Errorf("desbordamiento de cuota")
	}
	return Centimos(valor.Int64()), nil
}

func leer(c map[string]Importe, codigo string) Centimos { return c[codigo].Centimos }
func fijar(c map[string]Importe, codigo string, valor Centimos) {
	c[codigo] = Importe{Centimos: valor, Presente: true}
}

func manualesTiene(manuales map[string]Procedencia, codigo string) bool {
	_, existe := manuales[codigo]
	return existe
}

func sumarCasillas(c map[string]Importe, codigos ...string) (Centimos, error) {
	valores := make([]Centimos, len(codigos))
	for i, codigo := range codigos {
		valores[i] = leer(c, codigo)
	}
	return suma(valores...)
}

func sinActividad(c map[string]Importe) bool {
	for _, codigo := range []string{"48", "03", "05", "07", "09", "11", "13", "16", "17", "19", "21", "46", "23", "24", "25", "26", "27", "28", "29", "30", "104", "105", "106", "107", "108", "109"} {
		if leer(c, codigo) != 0 {
			return false
		}
	}
	return true
}

func informacion(c map[string]Importe, manual bool, fijarValor func(string, Centimos)) error {
	for _, grupo := range []struct {
		filas   [][4]string
		totales [3]string
	}{
		{[][4]string{{"50", "51", "52", "4"}, {"112", "113", "114", "5"}, {"53", "54", "55", "10"}, {"56", "57", "58", "21"}, {"62", "63", "64", "0"}, {"59", "60", "61", "0"}}, [3]string{"65", "66", "67"}},
		{[][4]string{{"68", "69", "70", "4"}, {"115", "116", "117", "5"}, {"71", "72", "73", "10"}, {"74", "75", "76", "21"}, {"77", "78", "79", "0"}}, [3]string{"80", "81", "82"}},
		{[][4]string{{"83", "84", "85", "4"}, {"86", "87", "88", "10"}, {"89", "90", "91", "21"}, {"92", "93", "94", "0"}}, [3]string{"95", "96", "97"}},
	} {
		var bases, soportadas, deducibles []Centimos
		for _, fila := range grupo.filas {
			if !manual && c[fila[0]].Presente && fila[3] != "0" {
				var tipo Centimos
				switch fila[3] {
				case "4":
					tipo = 400
				case "5":
					tipo = 500
				case "10":
					tipo = 1000
				case "21":
					tipo = 2100
				}
				v, err := cuota(leer(c, fila[0]), tipo)
				if err != nil {
					return err
				}
				fijarValor(fila[1], v)
				fijarValor(fila[2], v)
			}
			bases = append(bases, leer(c, fila[0]))
			soportadas = append(soportadas, leer(c, fila[1]))
			deducibles = append(deducibles, leer(c, fila[2]))
		}
		for i, valores := range [][]Centimos{bases, soportadas, deducibles} {
			v, err := suma(valores...)
			if err != nil {
				return err
			}
			fijarValor(grupo.totales[i], v)
		}
	}
	for i, fuentes := range [][]string{{"65", "80", "95"}, {"66", "81", "96"}, {"67", "82", "97"}} {
		v, err := sumarCasillas(c, fuentes...)
		if err != nil {
			return err
		}
		fijarValor([]string{"98", "99", "100"}[i], v)
	}
	return nil
}

// Preparar calcula las casillas derivadas que se han contrastado con YB25BEZD 1.1.1.
func Preparar(d Declaracion) (Declaracion, error) {
	if errores := validarPartidas(d); len(errores) != 0 {
		return d, fmt.Errorf("%s: %s", errores[0].Codigo, errores[0].Campo)
	}
	if errores := validarManuales(d); len(errores) != 0 {
		return d, fmt.Errorf("%s: %s", errores[0].Codigo, errores[0].Campo)
	}
	manuales := make(map[string]Procedencia, len(d.Manuales))
	for codigo, fuente := range d.Manuales {
		manuales[codigo] = fuente
	}
	d.Manuales = manuales
	d.Textos = maps.Clone(d.Textos)
	c := make(map[string]Importe, len(d.Casillas)+32)
	for clave, valor := range d.Casillas {
		if clave != codigoImporteCanonico(clave) {
			return d, fmt.Errorf("casilla %s no usa código canónico", clave)
		}
		if int64(valor.Centimos) == -1<<63 {
			return d, fmt.Errorf("desbordamiento de importe en casilla %s", clave)
		}
		c[clave] = valor
	}
	d.Casillas = c
	fijarValor := func(codigo string, valor Centimos) {
		if _, manual := manuales[codigo]; !manual {
			fijar(c, codigo, valor)
		}
	}
	for codigo := range d.Porcentajes {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("porcentaje %s no usa código canónico", codigo)
		}
		if d.Porcentajes[codigo] < 0 || d.Porcentajes[codigo] > 100000 {
			return d, fmt.Errorf("porcentaje %s fuera de 0 a 100", codigo)
		}
	}
	for codigo := range d.Marcas {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("marca %s no usa código canónico", codigo)
		}
	}
	for codigo := range d.Textos {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("texto %s no usa código canónico", codigo)
		}
	}
	p := make(map[string]Milesimas, len(d.Porcentajes)+1)
	for codigo, valor := range d.Porcentajes {
		p[codigo] = valor
	}
	d.Porcentajes = p
	marcas := make(map[string]bool, len(d.Marcas)+2)
	for codigo, valor := range d.Marcas {
		marcas[codigo] = valor
	}
	d.ProrrataGeneral = d.ProrrataGeneral || marcas["101"]
	d.ProrrataEspecial = d.ProrrataEspecial || marcas["102"]
	if d.ProrrataGeneral {
		marcas["101"] = true
	}
	if d.ProrrataEspecial {
		marcas["102"] = true
	}
	if d.CriterioCaja {
		marcas["186"] = true
	} else {
		delete(marcas, "186")
	}
	d.Marcas = marcas
	if !d.CriterioCaja {
		fijarValor("200", 0)
		fijarValor("201", 0)
	}
	for _, par := range [][3]string{{"48", "49", "0"}, {"03", "04", "4"}, {"110", "111", "5"}, {"05", "06", "10"}, {"07", "08", "21"}, {"09", "10", "0.5"}, {"11", "12", "1.4"}, {"13", "14", "5.2"}, {"15", "16", "1.75"}} {
		if d.DevengoManual || !c[par[0]].Presente {
			continue
		}
		var tipo Centimos
		switch par[2] {
		case "0":
			tipo = 0
		case "4":
			tipo = 400
		case "5":
			tipo = 500
		case "10":
			tipo = 1000
		case "21":
			tipo = 2100
		case "0.5":
			tipo = 50
		case "1.4":
			tipo = 140
		case "5.2":
			tipo = 520
		case "1.75":
			tipo = 175
		}
		valor, err := cuota(leer(c, par[0]), tipo)
		if err != nil {
			return d, err
		}
		fijarValor(par[1], valor)
	}
	calculos := []struct {
		destino string
		fuentes []string
	}{
		{"23", []string{"49", "04", "111", "06", "08", "10", "12", "14", "16", "18", "20", "22", "47"}},
		{"30", []string{"24", "25", "26", "27", "28", "29"}},
	}
	for _, calculo := range calculos {
		valor, err := sumarCasillas(c, calculo.fuentes...)
		if err != nil {
			return d, err
		}
		fijarValor(calculo.destino, valor)
	}
	diferencia, err := suma(leer(c, "23"), -leer(c, "30"))
	if err != nil {
		return d, err
	}
	fijarValor("31", diferencia)
	porcentaje, hayPorcentaje := d.Porcentajes["32"]
	if manualesTiene(manuales, "32") {
		porcentaje = p["32"]
	} else if d.TributacionCeroBizkaia {
		porcentaje = 0
	} else if !hayPorcentaje || porcentaje == 0 {
		porcentaje = 100000
	}
	p["32"] = porcentaje
	baseAtribuida, err := suma(leer(c, "31"), leer(c, "45"))
	if err != nil {
		return d, err
	}
	atribucion, err := cuotaMilesimas(baseAtribuida, porcentaje)
	if err != nil {
		return d, err
	}
	fijarValor("33", atribucion)
	resultado, err := suma(leer(c, "33"), -leer(c, "34"), leer(c, "35"), -leer(c, "44"))
	if err != nil {
		return d, err
	}
	fijarValor("36", resultado)
	resultado = leer(c, "36")
	for _, codigo := range []string{"38", "39", "40"} {
		fijarValor(codigo, 0)
	}
	d.SinActividad = sinActividad(c)
	switch {
	case resultado < 0 && d.ADevolver:
		fijarValor("39", -resultado)
		d.TipoResultado = "D"
	case resultado < 0:
		fijarValor("38", -resultado)
		d.TipoResultado = "C"
	case resultado > 0:
		fijarValor("40", resultado)
		d.TipoResultado = "I"
	case d.SinActividad:
		d.TipoResultado = "S"
	default:
		d.TipoResultado = "Z"
	}
	if !d.Complementaria || leer(c, "38") != 0 {
		fijarValor("41", 0)
		fijarValor("42", 0)
	}
	if d.Complementaria {
		var deuda Centimos
		switch {
		case leer(c, "40") > 0:
			deuda, err = suma(leer(c, "40"), -leer(c, "41"), leer(c, "42"))
		case leer(c, "39") > 0 && (leer(c, "41") != 0 || leer(c, "42") != 0):
			deuda, err = suma(leer(c, "42"), -leer(c, "39"), -leer(c, "41"))
		case leer(c, "38") != 0 || leer(c, "39") > 0:
			deuda = 0
		default:
			deuda, err = suma(leer(c, "42"), -leer(c, "41"))
		}
		if err != nil {
			return d, err
		}
		fijarValor("43", deuda)
	} else {
		fijarValor("43", leer(c, "40"))
	}
	if err := informacion(c, d.InformacionManual, fijarValor); err != nil {
		return d, err
	}
	if !d.ProrrataGeneral && !d.ProrrataEspecial && !manualesTiene(manuales, "103") {
		p["103"] = 0
	}
	d.PorcentajeProrrataImpresion = int(p["103"] / 1000)
	return d, nil
}

// Validar informa de incompatibilidades comprobables antes de generar salidas.
func Validar(d Declaracion) []Incidencia {
	var errores []Incidencia
	errores = append(errores, validarManuales(d)...)
	errores = append(errores, validarFraccionamiento(d)...)
	if d.PorcentajeProrrataImpresion < 0 || d.PorcentajeProrrataImpresion > 100 {
		errores = append(errores, Incidencia{"porcentaje", "porcentajeProrrataImpresion", "Porcentaje de prorrata fuera de 0 a 100"})
	}
	if d.Ejercicio != 2026 {
		errores = append(errores, Incidencia{"ejercicio", "ejercicio", "El módulo fijado solo acredita 303/2026"})
	}
	if !periodo303Valido(d.Periodo) {
		errores = append(errores, Incidencia{"periodo", "periodo", "Período no incluido en MT_SIN4T para 303/2026"})
	}
	if d.Declarante.NIF == "" {
		errores = append(errores, Incidencia{"nif", "declarante.nif", "Falta el NIF"})
	}
	return append(errores, validarPartidas(d)...)
}

func validarPartidas(d Declaracion) []Incidencia {
	var errores []Incidencia
	for codigo, importe := range d.Casillas {
		if codigo != codigoImporteCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "casillas." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo303["importe"][codigoCatalogo(codigo)] {
			errores = append(errores, Incidencia{"tipo_casilla", "casillas." + codigo, "La casilla no es un importe del 303"})
		}
		if !importe.Presente && importe.Centimos != 0 {
			errores = append(errores, Incidencia{"importe_ausente", "casillas." + codigo, "Una casilla ausente no puede tener importe"})
		}
	}
	for codigo, valor := range d.Porcentajes {
		if codigo != codigoCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "porcentajes." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo303["porcentaje"][codigoCatalogo(codigo)] {
			errores = append(errores, Incidencia{"tipo_casilla", "porcentajes." + codigo, "La casilla no es un porcentaje del 303"})
		}
		if valor < 0 || valor > 100000 {
			errores = append(errores, Incidencia{"porcentaje", "porcentajes." + codigo, "Porcentaje fuera de 0 a 100"})
		}
	}
	for codigo := range d.Marcas {
		if codigo != codigoCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "marcas." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo303["marca"][codigoCatalogo(codigo)] {
			errores = append(errores, Incidencia{"tipo_casilla", "marcas." + codigo, "La casilla no es una marca del 303"})
		}
	}
	for codigo := range d.Textos {
		if codigo != codigoCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "textos." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo303["texto"][codigoCatalogo(codigo)] {
			errores = append(errores, Incidencia{"tipo_casilla", "textos." + codigo, "La casilla no es un texto del 303"})
		}
	}
	return errores
}

func validarFiscalActual(d Declaracion) []Incidencia {
	var errores []Incidencia
	if leer(d.Casillas, "30") != 0 && (leer(d.Casillas, "24") != 0 || leer(d.Casillas, "25") != 0 || leer(d.Casillas, "26") != 0 || leer(d.Casillas, "27") != 0) && leer(d.Casillas, "100") == 0 {
		errores = append(errores, Incidencia{"error.cuotaDeducible.vacio", "casillas.100", "Falta el total de cuota deducible en información adicional"})
	}
	for _, par := range [][2]string{{"50", "51"}, {"112", "113"}, {"53", "54"}, {"56", "57"}, {"68", "69"}, {"115", "116"}, {"71", "72"}, {"74", "75"}, {"83", "84"}, {"86", "87"}, {"89", "90"}} {
		base, cuota := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if cuota != 0 && base == 0 {
			errores = append(errores, Incidencia{"error.base.vacio.partida", "casillas." + par[0], "La cuota soportada requiere base"})
		}
		if base != 0 && cuota == 0 {
			errores = append(errores, Incidencia{"error.cuota.vacio.partida", "casillas." + par[1], "La base requiere cuota soportada"})
		}
		if base != 0 && cuota != 0 && !informacionIncompleta(d.Casillas) && !errorPrevioInformacion(d) && (base < 0) != (cuota < 0) {
			errores = append(errores, Incidencia{"error.cuota.signoBase.partida", "casillas." + par[0], "La cuota soportada tiene signo distinto de la base"})
		}
	}
	for _, par := range [][2]string{{"51", "52"}, {"113", "114"}, {"54", "55"}, {"57", "58"}, {"60", "61"}, {"63", "64"}, {"69", "70"}, {"116", "117"}, {"72", "73"}, {"75", "76"}, {"78", "79"}, {"84", "85"}, {"87", "88"}, {"90", "91"}, {"93", "94"}} {
		soportada, deducible := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if deducible > 0 && deducible > soportada {
			errores = append(errores, Incidencia{"error.cuotaDeducible.soportada.mayor.partida", "casillas." + par[1], "La cuota deducible supera la soportada"})
		}
		if par[0] != "113" && par[0] != "116" && deducible < 0 && soportada < 0 && deducible < soportada {
			errores = append(errores, Incidencia{"error.cuotaDeducible.soportada.rango.partida", "casillas." + par[1], "La cuota deducible negativa excede la soportada"})
		}
	}
	if leer(d.Casillas, "44") != 0 && !d.Hidrocarburos {
		errores = append(errores, Incidencia{"error.importe.hidrocarburos", "casillas.44", "El importe de hidrocarburos requiere régimen de hidrocarburos"})
	}
	if leer(d.Casillas, "39") != 0 && !d.Marcas["2"] {
		errores = append(errores, Incidencia{"error.rdm.devolver", "casillas.39", "La devolución requiere registro de devolución mensual"})
	}
	if d.Marcas["188"] && d.Marcas["189"] {
		errores = append(errores, Incidencia{"error.prorrata.soloUno", "marcas.188", "No se pueden marcar a la vez opción y revocación de prorrata especial"})
	}
	if !d.Marcas["2"] {
		for _, codigo := range []string{"188", "189"} {
			if d.Marcas[codigo] {
				errores = append(errores, Incidencia{"error.prorrata.RDMinformado", "marcas." + codigo, "La opción requiere registro de devolución mensual"})
			}
		}
	}
	return errores
}
