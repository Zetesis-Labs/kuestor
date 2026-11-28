package modelo390

import (
	"fmt"
	"maps"
	"math/big"
	"strings"
	"unicode/utf8"
)

var catalogo390 = map[string]map[string]bool{
	"importe":    conjunto("20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 60 61 62 63 64 65 66 81 83 85 87 89 91 95 96 97 98 99 100 110 112 113 114 115 116 117 120 130 131 132 133 134 135 136 140 141 142 143 144 145 146 147 148 149 150 151 152 153 154 155 156 157 158 159 160 161 162 163 164 165 166 167 168 169 170 171 172 173 174 175 176 177 178 179 180 181 182 183 184 185 186 187 188 189 190 191 192 196 197 198 200 201 202 203 204 205 206 207 208 209 210 211 212 213 214 215 216 217 218 220 221 222 223 227 228 229"),
	"marca":      conjunto("2 3 4 5 6 7 80 111 193 194 9994"),
	"porcentaje": conjunto("82 84 86 88 90 92 195"),
	"texto":      conjunto("1 9991"),
}

var casillasSexies = []string{"53", "54", "26", "27", "55", "56", "28", "29", "30", "31"}

func conjunto(lista string) map[string]bool {
	r := make(map[string]bool)
	for _, codigo := range strings.Fields(lista) {
		r[codigo] = true
	}
	return r
}

func codigoCanonico(codigo string) string {
	n := strings.TrimLeft(codigo, "0")
	if n == "" {
		return "0"
	}
	return n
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

func porcentajeProrrata(total, conDerecho Centimos) (int, error) {
	if total == 0 {
		return 0, nil
	}
	if total < 0 || conDerecho < 0 {
		return 0, fmt.Errorf("importes negativos en prorrata")
	}
	numerador := new(big.Int).Mul(big.NewInt(int64(conDerecho)), big.NewInt(1000000))
	denominador := big.NewInt(int64(total))
	cociente, resto := new(big.Int).QuoRem(numerador, denominador, new(big.Int))
	if new(big.Int).Mul(resto, big.NewInt(2)).Cmp(denominador) >= 0 {
		cociente.Add(cociente, big.NewInt(1))
	}
	if cociente.Cmp(big.NewInt(1000000)) > 0 {
		return 0, nil
	}
	porcentaje := new(big.Int).Mul(cociente, big.NewInt(100))
	porcentaje.Add(porcentaje, big.NewInt(999999))
	porcentaje.Div(porcentaje, big.NewInt(1000000))
	if !porcentaje.IsInt64() {
		return 0, fmt.Errorf("porcentaje de prorrata fuera de rango")
	}
	return int(porcentaje.Int64()), nil
}
func leer(c map[string]Importe, codigo string) Centimos { return c[codigo].Centimos }
func fijar(c map[string]Importe, codigo string, valor Centimos) {
	c[codigo] = Importe{Centimos: valor, Presente: true}
}
func fijarCalculado(c map[string]Importe, manuales map[string]Procedencia, codigo string, valor Centimos) {
	if _, manual := manuales[codigo]; !manual {
		fijar(c, codigo, valor)
	}
}
func sumarCasillas(c map[string]Importe, codigos ...string) (Centimos, error) {
	valores := make([]Centimos, len(codigos))
	for i, codigo := range codigos {
		valores[i] = leer(c, codigo)
	}
	return suma(valores...)
}

func sinActividad(c map[string]Importe) bool {
	for _, codigo := range []string{"49", "53", "20", "22", "24", "26", "28", "30", "32", "34", "36", "38", "40", "42", "44", "46", "48", "60", "61", "62", "63", "64", "65", "66", "214", "213", "209", "206", "205", "204", "203", "202", "201", "220", "221", "222", "223"} {
		if leer(c, codigo) != 0 {
			return false
		}
	}
	return true
}

func prepararFacturas(f Facturas) Facturas {
	emitidas := make([]RangoFacturas, len(f.Emitidas))
	recibidas := make([]RangoFacturas, len(f.Recibidas))
	copy(emitidas, f.Emitidas)
	copy(recibidas, f.Recibidas)
	if f.MarcaNoExisten {
		for i := 0; i < len(emitidas) && i < 5; i++ {
			emitidas[i] = RangoFacturas{}
		}
		for i := 0; i < len(recibidas) && i < 5; i++ {
			recibidas[i] = RangoFacturas{}
		}
	}
	if len(emitidas) >= 5 && emitidas[4].Serie == "RESTOFAC" {
		emitidas[4].Inicio = 1
	}
	if len(recibidas) >= 5 && recibidas[4].Serie == "RESTOFAC" {
		recibidas[4].Inicio = 1
	}
	f.Emitidas = emitidas
	f.Recibidas = recibidas
	f.ExistenEmitidas = len(emitidas) > 0 && emitidas[0].Fin > 0
	f.ExistenRecibidas = len(recibidas) > 0 && recibidas[0].Fin > 0
	return f
}

func informacion(c map[string]Importe, manual bool, manuales map[string]Procedencia) error {
	for _, grupo := range []struct {
		filas   [][4]string
		totales [3]string
	}{
		{[][4]string{{"142", "143", "144", "4"}, {"134", "135", "136", "5"}, {"145", "146", "147", "10"}, {"148", "149", "150", "21"}, {"154", "155", "156", "0"}, {"151", "152", "153", "0"}}, [3]string{"157", "158", "159"}},
		{[][4]string{{"160", "161", "162", "4"}, {"196", "197", "198", "5"}, {"163", "164", "165", "10"}, {"166", "167", "168", "21"}, {"169", "170", "171", "0"}}, [3]string{"172", "173", "174"}},
		{[][4]string{{"175", "176", "177", "4"}, {"227", "228", "229", "5"}, {"178", "179", "180", "10"}, {"181", "182", "183", "21"}, {"184", "185", "186", "0"}}, [3]string{"187", "188", "189"}},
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
				fijarCalculado(c, manuales, fila[1], v)
				fijarCalculado(c, manuales, fila[2], v)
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
			fijarCalculado(c, manuales, grupo.totales[i], v)
		}
	}
	for i, fuentes := range [][]string{{"157", "172", "187"}, {"158", "173", "188"}, {"159", "174", "189"}} {
		v, err := sumarCasillas(c, fuentes...)
		if err != nil {
			return err
		}
		fijarCalculado(c, manuales, []string{"190", "191", "192"}[i], v)
	}
	return nil
}

// Preparar calcula las casillas derivadas contrastadas del 390/2025.
func Preparar(d Declaracion) (Declaracion, error) {
	if incidencias := validarManuales(d); len(incidencias) != 0 {
		return d, fmt.Errorf("casillas manuales inválidas: %v", incidencias)
	}
	if incidencias := validarAntecedentes(d.Ejercicio, d.Antecedentes); len(incidencias) != 0 {
		return d, fmt.Errorf("antecedentes inválidos: %v", incidencias)
	}
	d.Antecedentes = append([]Antecedente303(nil), d.Antecedentes...)
	manuales := make(map[string]Procedencia, len(d.Manuales))
	for codigo, fuente := range d.Manuales {
		manuales[codigo] = fuente
	}
	d.Manuales = manuales
	c := make(map[string]Importe, len(d.Casillas)+32)
	for codigo, importe := range d.Casillas {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("casilla %s no usa código canónico", codigo)
		}
		if !catalogo390["importe"][codigo] {
			return d, fmt.Errorf("casilla %s no es un importe del 390", codigo)
		}
		if !importe.Presente && importe.Centimos != 0 {
			return d, fmt.Errorf("casilla %s ausente con importe", codigo)
		}
		if int64(importe.Centimos) == -1<<63 {
			return d, fmt.Errorf("desbordamiento de importe en casilla %s", codigo)
		}
		c[codigo] = importe
	}
	d.Casillas = c
	for codigo := range d.Porcentajes {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("porcentaje %s no usa código canónico", codigo)
		}
		if !catalogo390["porcentaje"][codigo] {
			return d, fmt.Errorf("casilla %s no es un porcentaje del 390", codigo)
		}
		if d.Porcentajes[codigo] < 0 || d.Porcentajes[codigo] > 100000 {
			return d, fmt.Errorf("porcentaje %s fuera de 0 a 100", codigo)
		}
	}
	for codigo := range d.Marcas {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("marca %s no usa código canónico", codigo)
		}
		if !catalogo390["marca"][codigo] {
			return d, fmt.Errorf("casilla %s no es una marca del 390", codigo)
		}
	}
	for codigo := range d.Textos {
		if codigo != codigoCanonico(codigo) {
			return d, fmt.Errorf("texto %s no usa código canónico", codigo)
		}
		if !catalogo390["texto"][codigo] {
			return d, fmt.Errorf("casilla %s no es un texto del 390", codigo)
		}
	}
	d.Textos = maps.Clone(d.Textos)
	p := make(map[string]Milesimas, len(d.Porcentajes)+2)
	for codigo, valor := range d.Porcentajes {
		p[codigo] = valor
	}
	d.Porcentajes = p
	marcas := make(map[string]bool, len(d.Marcas)+2)
	for codigo, valor := range d.Marcas {
		marcas[codigo] = valor
	}
	d.ProrrataGeneral = d.ProrrataGeneral || marcas["193"]
	d.ProrrataEspecial = d.ProrrataEspecial || marcas["194"]
	if d.ProrrataGeneral {
		marcas["193"] = true
	}
	if d.ProrrataEspecial {
		marcas["194"] = true
	}
	if d.CriterioCaja {
		marcas["3"] = true
	} else {
		delete(marcas, "3")
	}
	d.Marcas = marcas
	d.Facturas = prepararFacturas(d.Facturas)
	q := make(map[string]Milesimas, len(d.PorcentajesCalculados)+6)
	for codigo, valor := range d.PorcentajesCalculados {
		q[codigo] = valor
	}
	d.PorcentajesCalculados = q
	if !d.CriterioCaja {
		fijarCalculado(c, manuales, "130", 0)
		fijarCalculado(c, manuales, "131", 0)
	}
	if !d.RegimenEspecialSexies {
		for _, codigo := range casillasSexies {
			fijarCalculado(c, manuales, codigo, 0)
		}
	}
	for _, par := range [][3]string{{"49", "50", "0"}, {"20", "21", "4"}, {"51", "52", "5"}, {"22", "23", "10"}, {"24", "25", "21"}, {"53", "54", "0"}, {"26", "27", "4"}, {"55", "56", "5"}, {"28", "29", "10"}, {"30", "31", "21"}, {"32", "33", "0.5"}, {"57", "58", "0.62"}, {"34", "35", "1.4"}, {"36", "37", "5.2"}, {"38", "39", "1.75"}} {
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
		case "0.62":
			tipo = 62
		case "1.4":
			tipo = 140
		case "5.2":
			tipo = 520
		case "1.75":
			tipo = 175
		}
		v, err := cuota(leer(c, par[0]), tipo)
		if err != nil {
			return d, err
		}
		fijarCalculado(c, manuales, par[1], v)
	}
	for _, paso := range []struct {
		destino string
		fuentes []string
	}{
		{"48", []string{"50", "21", "52", "23", "25", "54", "27", "56", "29", "31", "33", "35", "37", "39", "41", "43", "45", "47", "58"}},
		{"66", []string{"60", "62", "63", "64", "65"}},
	} {
		v, err := sumarCasillas(c, paso.fuentes...)
		if err != nil {
			return d, err
		}
		fijarCalculado(c, manuales, paso.destino, v)
	}
	if d.GrupoEntidades {
		v, err := suma(leer(c, "66"), leer(c, "61"))
		if err != nil {
			return d, err
		}
		fijarCalculado(c, manuales, "66", v)
	}
	volumen, err := sumarCasillas(c, "200", "201", "202", "203", "204", "205", "206", "207", "208", "209", "210", "211", "212", "213", "214", "215")
	if err != nil {
		return d, err
	}
	volumen, err = suma(volumen, -leer(c, "216"), -leer(c, "217"))
	if err != nil {
		return d, err
	}
	fijarCalculado(c, manuales, "218", volumen)
	volumenTerritorial, err := sumarCasillas(c, "81", "83", "85", "87", "89")
	if err != nil {
		return d, err
	}
	fijarCalculado(c, manuales, "91", volumenTerritorial)
	diferencia, err := suma(leer(c, "48"), -leer(c, "66"))
	if err != nil {
		return d, err
	}
	fijarCalculado(c, manuales, "95", diferencia)
	porcentaje, hayPorcentaje := d.Porcentajes["88"]
	if d.TributacionCeroBizkaia {
		porcentaje = 0
	} else if !hayPorcentaje || porcentaje == 0 {
		porcentaje = 100000
	}
	base, err := suma(leer(c, "95"), leer(c, "120"))
	if err != nil {
		return d, err
	}
	atribucion, err := cuotaMilesimas(base, porcentaje)
	if err != nil {
		return d, err
	}
	fijarCalculado(c, manuales, "96", atribucion)
	var totalPorcentaje Milesimas
	for _, codigo := range []string{"82", "84", "86", "88", "90"} {
		v := p[codigo]
		if codigo == "88" {
			v = porcentaje
		}
		if v >= 0 {
			v = ((v + 5) / 10) * 10
		} else {
			v = -(((-v + 5) / 10) * 10)
		}
		q[codigo] = v
		totalPorcentaje += v
	}
	q["92"] = totalPorcentaje
	cuotaNeta, err := suma(leer(c, "96"), -leer(c, "97"))
	if err != nil {
		return d, err
	}
	fijarCalculado(c, manuales, "98", cuotaNeta)
	if d.RegimenGrupo {
		fijarCalculado(c, manuales, "99", 0)
		fijarCalculado(c, manuales, "100", 0)
	}
	resultado, err := suma(leer(c, "98"), -leer(c, "99"), leer(c, "100"))
	if err != nil {
		return d, err
	}
	if d.RegimenGrupo {
		resultado = 0
	}
	fijarCalculado(c, manuales, "110", resultado)
	resultado = leer(c, "110")
	for _, codigo := range []string{"112", "113", "114"} {
		fijarCalculado(c, manuales, codigo, 0)
	}
	d.SinActividad = sinActividad(c)
	switch {
	case resultado < 0 && d.ADevolver:
		fijarCalculado(c, manuales, "113", -resultado)
		d.TipoResultado = "D"
	case resultado < 0:
		fijarCalculado(c, manuales, "112", -resultado)
		d.TipoResultado = "C"
	case resultado > 0:
		fijarCalculado(c, manuales, "114", resultado)
		d.TipoResultado = "I"
	case d.SinActividad:
		d.TipoResultado = "S"
	default:
		d.TipoResultado = "Z"
	}
	if !d.Complementaria || d.RegimenGrupo || leer(c, "112") != 0 {
		fijarCalculado(c, manuales, "115", 0)
		fijarCalculado(c, manuales, "116", 0)
	}
	if d.Complementaria {
		var deuda Centimos
		switch {
		case leer(c, "114") > 0:
			deuda, err = suma(leer(c, "114"), -leer(c, "115"), leer(c, "116"))
		case leer(c, "113") > 0 && (leer(c, "115") != 0 || leer(c, "116") != 0):
			deuda, err = suma(leer(c, "116"), -leer(c, "113"), -leer(c, "115"))
		case leer(c, "112") != 0 || leer(c, "113") > 0:
			deuda = 0
		default:
			deuda, err = suma(leer(c, "116"), -leer(c, "115"))
		}
		if err != nil {
			return d, err
		}
		fijarCalculado(c, manuales, "117", deuda)
	} else {
		fijarCalculado(c, manuales, "117", leer(c, "114"))
	}
	if err := informacion(c, d.InformacionManual, d.Manuales); err != nil {
		return d, err
	}
	if d.SinExistencias {
		fijarCalculado(c, manuales, "140", 0)
		fijarCalculado(c, manuales, "141", 0)
	}
	if !d.ProrrataGeneral && !d.ProrrataEspecial {
		q["195"] = 0
		d.Prorratas = nil
	} else {
		if valor, ok := p["195"]; ok {
			q["195"] = valor
		}
		filas := make([]Prorrata, len(d.Prorratas))
		copy(filas, d.Prorratas)
		for i := range filas {
			v, err := porcentajeProrrata(filas[i].Total, filas[i].ConDerecho)
			if err != nil {
				return d, err
			}
			filas[i].Porcentaje = v
		}
		d.Prorratas = filas
	}
	return d, nil
}

// Validar informa de incompatibilidades comprobables antes de generar salidas.
func Validar(d Declaracion) []Incidencia {
	var errores []Incidencia
	errores = append(errores, validarManuales(d)...)
	errores = append(errores, validarAntecedentes(d.Ejercicio, d.Antecedentes)...)
	if d.PorcentajeProrrataImpresion < 0 || d.PorcentajeProrrataImpresion > 100 {
		errores = append(errores, Incidencia{"porcentaje", "porcentajeProrrataImpresion", "Porcentaje de prorrata fuera de 0 a 100"})
	}
	if len(d.Facturas.Emitidas) > 5 {
		errores = append(errores, Incidencia{"facturas", "facturas.emitidas", "El modelo 390 admite hasta cinco rangos de facturas emitidas"})
	}
	if len(d.Facturas.Recibidas) > 5 {
		errores = append(errores, Incidencia{"facturas", "facturas.recibidas", "El modelo 390 admite hasta cinco rangos de facturas recibidas"})
	}
	for _, grupo := range []struct {
		nombre string
		rangos []RangoFacturas
	}{{"emitidas", d.Facturas.Emitidas}, {"recibidas", d.Facturas.Recibidas}} {
		for i, rango := range grupo.rangos {
			campo := fmt.Sprintf("facturas.%s.%d", grupo.nombre, i+1)
			if utf8.RuneCountInString(rango.Serie) > 8 {
				errores = append(errores, Incidencia{"error.factura.29", campo + ".serie", "La serie de facturas supera ocho caracteres"})
			}
			if rango.Inicio < 0 || rango.Inicio > 999999999 {
				errores = append(errores, Incidencia{"error.factura.31", campo + ".inicio", "El inicio debe tener entre cero y nueve dígitos"})
			}
			if rango.Fin < 0 || rango.Fin > 999999999 {
				errores = append(errores, Incidencia{"error.factura.31", campo + ".fin", "El fin debe tener entre cero y nueve dígitos"})
			}
			if rango.Inicio > 0 && rango.Fin > 0 && rango.Fin < rango.Inicio {
				errores = append(errores, Incidencia{"error.factura.32", campo + ".fin", "El fin es anterior al inicio"})
			}
		}
	}
	if d.Ejercicio != 2025 {
		errores = append(errores, Incidencia{"ejercicio", "ejercicio", "El módulo fijado solo acredita 390/2025"})
	}
	if d.Periodo != "0" && d.Periodo != "0A" {
		errores = append(errores, Incidencia{"periodo", "periodo", "El 390 requiere período anual"})
	}
	if d.Declarante.NIF == "" {
		errores = append(errores, Incidencia{"nif", "declarante.nif", "Falta el NIF"})
	}
	for codigo, importe := range d.Casillas {
		if codigo != codigoCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "casillas." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo390["importe"][codigo] {
			errores = append(errores, Incidencia{"tipo_casilla", "casillas." + codigo, "La casilla no es un importe del 390"})
		}
		if !importe.Presente && importe.Centimos != 0 {
			errores = append(errores, Incidencia{"importe_ausente", "casillas." + codigo, "Una casilla ausente no puede tener importe"})
		}
	}
	for _, grupo := range []struct {
		nombre  string
		valores map[string]Milesimas
	}{{"porcentajes", d.Porcentajes}, {"porcentajesCalculados", d.PorcentajesCalculados}} {
		for codigo, valor := range grupo.valores {
			if codigo != codigoCanonico(codigo) {
				errores = append(errores, Incidencia{"codigo_casilla", grupo.nombre + "." + codigo, "Código de casilla no canónico"})
			}
			if !catalogo390["porcentaje"][codigo] {
				errores = append(errores, Incidencia{"tipo_casilla", grupo.nombre + "." + codigo, "La casilla no es un porcentaje del 390"})
			}
			if valor < 0 || valor > 100000 {
				errores = append(errores, Incidencia{"porcentaje", grupo.nombre + "." + codigo, "Porcentaje fuera de 0 a 100"})
			}
		}
	}
	for codigo := range d.Marcas {
		if codigo != codigoCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "marcas." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo390["marca"][codigo] {
			errores = append(errores, Incidencia{"tipo_casilla", "marcas." + codigo, "La casilla no es una marca del 390"})
		}
	}
	for codigo := range d.Textos {
		if codigo != codigoCanonico(codigo) {
			errores = append(errores, Incidencia{"codigo_casilla", "textos." + codigo, "Código de casilla no canónico"})
		}
		if !catalogo390["texto"][codigo] {
			errores = append(errores, Incidencia{"tipo_casilla", "textos." + codigo, "La casilla no es un texto del 390"})
		}
	}
	return errores
}

func validarFiscalPrevio(d Declaracion) []Incidencia {
	errores := Validar(d)
	bloqueoTipoInfo := bloqueoTipoInfo390(d)
	if leer(d.Casillas, "66") != 0 && (leer(d.Casillas, "60") != 0 || leer(d.Casillas, "61") != 0 || leer(d.Casillas, "62") != 0 || leer(d.Casillas, "63") != 0 || leer(d.Casillas, "64") != 0) && leer(d.Casillas, "192") == 0 {
		errores = append(errores, Incidencia{"error.cuotaDeducible.vacio", "casillas.192", "Falta el total de cuota deducible en información adicional"})
	}
	for _, par := range [][2]string{{"142", "143"}, {"134", "135"}, {"145", "146"}, {"148", "149"}, {"160", "161"}, {"196", "197"}, {"163", "164"}, {"166", "167"}, {"175", "176"}, {"227", "228"}, {"178", "179"}, {"181", "182"}} {
		base, cuota := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if cuota != 0 && base == 0 {
			errores = append(errores, Incidencia{"error.base.vacio.partida", "casillas." + par[0], "La cuota soportada requiere base"})
		}
		if par[0] != "134" && par[0] != "196" && par[0] != "227" && base != 0 && cuota == 0 {
			errores = append(errores, Incidencia{"error.cuota.vacio.partida", "casillas." + par[1], "La base requiere cuota soportada"})
		}
		if !bloqueoTipoInfo && base != 0 && cuota != 0 && (base < 0) != (cuota < 0) {
			errores = append(errores, Incidencia{"error.cuota.signoBase.partida", "casillas." + par[0], "La cuota soportada tiene signo distinto de la base"})
		}
	}
	if d.PorcentajeProrrataImpresion < 0 || d.PorcentajeProrrataImpresion > 100 {
		errores = append(errores, Incidencia{"error.porcentaje.rango", "porcentajeProrrataImpresion", "Porcentaje de prorrata fuera de 0 a 100"})
	}
	for _, par := range [][2]string{{"143", "144"}, {"146", "147"}, {"149", "150"}, {"152", "153"}, {"155", "156"}, {"161", "162"}, {"164", "165"}, {"167", "168"}, {"170", "171"}, {"176", "177"}, {"179", "180"}, {"182", "183"}, {"185", "186"}} {
		soportada, deducible := leer(d.Casillas, par[0]), leer(d.Casillas, par[1])
		if deducible > 0 && deducible > soportada {
			errores = append(errores, Incidencia{"error.cuotaDeducible.soportada.mayor.partida", "casillas." + par[1], "La cuota deducible supera la soportada"})
		}
		if deducible < 0 && soportada < 0 && deducible < soportada {
			errores = append(errores, Incidencia{"error.cuotaDeducible.soportada.rango.partida", "casillas." + par[1], "La cuota deducible negativa excede la soportada"})
		}
	}
	if d.Marcas["5"] && d.Marcas["6"] {
		errores = append(errores, Incidencia{"error.prorrata.soloUno", "marcas.5", "No se pueden marcar a la vez opción y revocación de prorrata especial"})
	}
	if leer(d.Casillas, "66") != 0 && !d.SinExistencias && leer(d.Casillas, "140") == 0 && leer(d.Casillas, "141") == 0 {
		errores = append(errores, Incidencia{"error.existencias.vacio", "casillas.140", "Debe informar existencias o marcar su ausencia"})
	}
	if leer(d.Casillas, "218") < 0 {
		errores = append(errores, Incidencia{"error.votot.negativo", "casillas.218", "El volumen total de operaciones es negativo"})
	}
	return errores
}
