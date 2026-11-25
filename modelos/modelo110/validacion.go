package modelo110

import (
	"fmt"
	"strconv"
	"strings"
)

// Incidencia es un error o aviso con el código del módulo original, las propiedades de
// pantalla afectadas y el texto que mostraría BILA.
type Incidencia struct {
	Codigo  string
	Grave   bool
	Campos  []string
	Mensaje string
}

// Máximos del módulo: los importes de pantalla admiten nueve enteros y dos decimales, los
// contribuyentes seis dígitos; la deuda telemática sin cuenta no supera ocho enteros.
const (
	ImporteMaximo        Centimos = 99999999999
	ContribuyentesMaximo          = 999999
	DeudaMaximaCartaPago Centimos = 9999999999
)

var textosPantalla = map[string]map[string]string{
	"C": {
		"error.cumplimentarFila":          "Debe introducir información en al menos un concepto",
		"error.cantidadesAbonadasVacio":   "Si introduce el número de contribuyentes, debe indicar las cantidades abonadas:",
		"error.numeroContribuyentesVacio": "Si introduce las cantidades abonadas, debe indicar el número de contribuyentes:",
		"error.cantAbonNumContribVacio":   "Si introduce el importe de las retenciones, debe indicar el número de contribuyentes y las cantidades abonadas:",
		"error.retenMayorCantAbonadas":    "La retención introducida debe ser inferior a la cantidad abonada:",
		"error.campoImporteErroneoMax":    "El importe es superior al máximo permitido:",
	},
	"E": {
		"error.cumplimentarFila":          "Gutxienez kontzeptu batean informazioa sartu behar duzu",
		"error.cantidadesAbonadasVacio":   "Zergadunen kopurua sartuz gero, ordaindutako zenbatekoak adierazi behar dituzu:",
		"error.numeroContribuyentesVacio": "Ordaindutako zenbatekoak sartuz gero, zergadunen kopurua adierazi behar duzu:",
		"error.cantAbonNumContribVacio":   "Atxikipenen zenbatekoa sartuz gero, zergadunen kopurua eta ordaindutako zenbatekoak adierazi behar dituzu:",
		"error.retenMayorCantAbonadas":    "Sartutako atxikipenak ordaindutako zenbatekoak baino txikiagoa izan behar du:",
		"error.campoImporteErroneoMax":    "Zenbatekoa onartutako gehienezkoa baino handiagoa da:",
	},
}

var textosAccion = map[string]map[string]string{
	"C": {
		"aviso.declaracionMensualNoGranEmpresa":  "Ha seleccionado un periodo mensual y su situación tributaria no es Gran Empresa. Modifique el periodo o su situación tributaria.",
		"aviso.declaracionTrimestralGranEmpresa": "Por ser gran empresa debería realizar declaraciones mensuales. Modifique el periodo o su situación tributaria.",
		"aviso.informarDatosModeloDeclarantes":   "Para poder continuar con la declaración es necesario que acceda al declarante %s y complete los datos específicos correspondientes al modelo %s",
	},
	"E": {
		"aviso.declaracionMensualNoGranEmpresa":  "Hileko denboraldia hautatu duzu eta zerga-egoera ez da enpresa handiarena. Aldatu denboraldia edo zerga-egoera.",
		"aviso.declaracionTrimestralGranEmpresa": "Enpresa handia izateagatik, hileko aitorpenak egin beharko zenituzke. Aldatu denboraldia edo zerga-egoera.",
		"aviso.informarDatosModeloDeclarantes":   "Aitorpenarekin jarraitu ahal izateko, %s aitortzailera sartu eta %s ereduari dagozkion datu espezifikoak bete behar dituzu",
	},
}

var textosImpresion = map[string]string{
	"004.GRV": "El ejercicio y/o período fiscal está fuera del rango válido",
	"005.GRV": "El modelo de la declaración incorrecto. (110,111)",
	"006.GRV": "El periodo de la declaración es incorrecto.",
	"014.GRV": "El modelo 111 (Grandes Empresas) sólo puede presentarse telemáticamente por Internet",
	"026.AVI": "Lugar y fecha de impresión incompleta",
	"028.AVI": "Fecha del impreso incorrecta",
	"073.GRV": "La deuda tributaria (partida 39) debe ser positiva.",
	"095.GRV": "Falta Dato Obligatorio.",
	"125.GRV": "Error en Registros del Fichero Principal.",
	"153.GRV": "El nº total de contribuyentes no se ajusta a los detalles.",
	"154.GRV": "El total de cantidades abonadas no se ajusta a los detalles.",
	"155.GRV": "El total de retenciones no se ajusta a los detalles.",
	"156.GRV": "La deuda tributaria no se corresponde con los datos de la declaración.",
	"157.GRV": "Importe demasiado grande en la Partida ",
	"203.GRV": "Las declaraciones a transmitir por Internet no deben llevar cumplimentados los conceptos Aplazamiento y Rec. Deuda.",
	"211.GRV": "El importe de la Deuda Tributaria a Ingresar es demasiado grande para presentar por BizkaiBai y con carta de pago",
	"214.GRV": "Debe teclearse información en al menos una fila",
}

func idiomaValido(idioma string) bool { return idioma == "C" || idioma == "E" }

func (d definicionConcepto) texto(idioma string) string {
	if idioma == "E" {
		return d.textoEus
	}
	return d.textoCas
}

// Validar comprueba la estructura de la declaración desde Go: periodo y ejercicio del
// catálogo, identidad mínima, conceptos conocidos y cifras no negativas. No sustituye
// a las validaciones del módulo.
func Validar(d Declaracion) []Incidencia {
	var res []Incidencia
	add := func(codigo, mensaje string) {
		res = append(res, Incidencia{Codigo: codigo, Grave: true, Mensaje: mensaje})
	}
	if !ejercicioEnCatalogo(d.Ejercicio) {
		add("ejercicio", fmt.Sprintf("El ejercicio %d no está asignado a YT19110D en el catálogo", d.Ejercicio))
	} else if d.Ejercicio != EjercicioContrastado {
		add("ejercicio_no_contrastado", fmt.Sprintf("El ejercicio %d no está contrastado con YT19110D 1.1.3", d.Ejercicio))
	}
	if !periodoValido("110", d.Periodo) && !periodoValido("111", d.Periodo) {
		add("periodo", fmt.Sprintf("El periodo %q no es 1T-4T ni 1M-12M", d.Periodo))
	}
	if strings.TrimSpace(d.Declarante.NIF) == "" {
		add("nif", "Falta el NIF del declarante")
	}
	if strings.TrimSpace(d.Declarante.Nombre) == "" {
		add("nombre", "Falta el nombre del declarante")
	}
	for c, f := range d.Filas {
		if _, ok := definicion(c); !ok {
			add("concepto", fmt.Sprintf("Concepto desconocido %q", c))
			continue
		}
		if f.Contribuyentes < 0 || f.Abonadas < 0 || f.Retenciones < 0 {
			add("negativo", fmt.Sprintf("El concepto %s no admite cifras negativas", c))
		}
	}
	if d.Totales.Contribuyentes < 0 || d.Totales.Abonadas < 0 || d.Totales.Retenciones < 0 || d.Totales.Deuda < 0 {
		add("negativo", "Los totales no admiten cifras negativas")
	}
	if d.CuentaIBAN != "" && (len(d.CuentaIBAN) != 24 || !strings.HasPrefix(d.CuentaIBAN, "ES")) {
		add("cuenta", "La cuenta debe ser un IBAN español de 24 caracteres sin separadores")
	}
	return res
}

// ValidarPantalla reproduce validarObjeto del programa de ayuda: máximos de los campos,
// pantalla vacía y, solo si no hubo errores, las reglas por fila en el orden del módulo.
// La retención igual a la cantidad abonada bloquea aquí y no en el módulo de impresión.
func ValidarPantalla(d Declaracion, idioma string) []Incidencia {
	if !idiomaValido(idioma) {
		idioma = "C"
	}
	t := textosPantalla[idioma]
	var res []Incidencia
	for _, c := range conceptos {
		f := d.Filas[c.concepto]
		for _, x := range []struct {
			propiedad string
			valor     Centimos
		}{{c.propiedad + "CantAbonadas", f.Abonadas}, {c.propiedad + "Retenciones", f.Retenciones}} {
			if x.valor > ImporteMaximo {
				res = append(res, Incidencia{Codigo: "ERROR_IMPORTE_MAXIMO", Grave: true, Campos: []string{x.propiedad}, Mensaje: t["error.campoImporteErroneoMax"] + " 999.999.999,99"})
			}
		}
		if f.Contribuyentes > ContribuyentesMaximo {
			res = append(res, Incidencia{Codigo: "ERROR_CONTRIBUYENTES_MAXIMO", Grave: true, Campos: []string{c.propiedad + "Contribuyentes"}, Mensaje: t["error.campoImporteErroneoMax"] + " 999999"})
		}
	}
	vacia := true
	for _, c := range conceptos {
		if !d.Filas[c.concepto].vacia() {
			vacia = false
		}
	}
	if vacia && d.Totales == (Totales{}) {
		res = append(res, Incidencia{Codigo: "ERROR_CUMPLIMENTAR_FILA", Grave: true, Mensaje: t["error.cumplimentarFila"]})
	}
	if len(res) != 0 {
		return res
	}
	for _, c := range conceptos {
		f := d.Filas[c.concepto]
		var codigo, clave string
		var campos []string
		switch {
		case f.Contribuyentes > 0 && f.Abonadas == 0:
			codigo, clave, campos = "ERROR_INFORMAR_CANT_ABONADA", "error.cantidadesAbonadasVacio", []string{c.propiedad + "CantAbonadas"}
		case f.Contribuyentes == 0 && f.Abonadas > 0:
			codigo, clave, campos = "ERROR_INFORMAR_NUM_CONTRIB", "error.numeroContribuyentesVacio", []string{c.propiedad + "Contribuyentes"}
		case f.Contribuyentes == 0 && f.Abonadas == 0 && f.Retenciones > 0:
			codigo, clave, campos = "ERROR_INFORMAR_NUM_CONTRIB_CANT_ABONADA", "error.cantAbonNumContribVacio", []string{c.propiedad + "Contribuyentes", c.propiedad + "CantAbonadas"}
		case f.Retenciones != 0 && f.Abonadas != 0 && f.Retenciones >= f.Abonadas:
			codigo, clave, campos = "ERROR_RETEN_MAYOR_CANT_ABONADA", "error.retenMayorCantAbonadas", []string{c.propiedad + "Retenciones"}
		default:
			continue
		}
		res = append(res, Incidencia{Codigo: codigo, Grave: true, Campos: campos, Mensaje: t[clave] + " " + c.texto(idioma)})
	}
	return res
}

// ValidarAccion reproduce validarAccionDeclaracion: la situación tributaria del
// declarante condiciona el periodo. Los tres avisos son bloqueantes en el original.
func ValidarAccion(d Declaracion, idioma string) []Incidencia {
	if !idiomaValido(idioma) {
		idioma = "C"
	}
	t := textosAccion[idioma]
	switch {
	case !d.Declarante.DatosEspecificos:
		return []Incidencia{{Codigo: "aviso.informarDatosModeloDeclarantes", Grave: true, Mensaje: fmt.Sprintf(t["aviso.informarDatosModeloDeclarantes"], d.Declarante.NIF, "110/111")}}
	case d.Declarante.GranEmpresa && strings.Contains(d.Periodo, "T"):
		return []Incidencia{{Codigo: "aviso.declaracionTrimestralGranEmpresa", Grave: true, Campos: []string{"radioGranEmpresa"}, Mensaje: t["aviso.declaracionTrimestralGranEmpresa"]}}
	case !d.Declarante.GranEmpresa && strings.Contains(d.Periodo, "M"):
		return []Incidencia{{Codigo: "aviso.declaracionMensualNoGranEmpresa", Grave: true, Campos: []string{"radioNoGranEmpresa"}, Mensaje: t["aviso.declaracionMensualNoGranEmpresa"]}}
	}
	return nil
}

var meses = map[string]int{"ENERO": 1, "FEBRERO": 2, "MARZO": 3, "ABRIL": 4, "MAYO": 5, "JUNIO": 6, "JULIO": 7, "AGOSTO": 8, "SEPTIEMBRE": 9, "OCTUBRE": 10, "NOVIEMBRE": 11, "DICIEMBRE": 12,
	"URTARRILA": 1, "OTSAILA": 2, "MARTXOA": 3, "APIRILA": 4, "MAIATZA": 5, "EKAINA": 6, "UZTAILA": 7, "ABUZTUA": 8, "IRAILA": 9, "URRIA": 10, "AZAROA": 11, "ABENDUA": 12}

// ValidarImpresion reproduce las comprobaciones del módulo de impresión (proceso N4MI)
// sobre una declaración ya preparada, en su orden: importes por partida, ejercicio,
// periodo, deuda, totales, deuda telemática, filas, al menos una fila, y los datos de
// presentación. Si hay algún error grave añade al final el resumen 125.GRV, como el
// fichero de errores original. No reproduce las comprobaciones de identidad del
// declarante (010/011) ni las de la cuenta (027/917), que hace la plataforma.
func ValidarImpresion(d Declaracion, p Presentacion) []Incidencia {
	var res []Incidencia
	grave := func(codigo, sufijo string) {
		res = append(res, Incidencia{Codigo: codigo, Grave: true, Mensaje: textosImpresion[codigo] + sufijo})
	}
	aviso := func(codigo string) {
		res = append(res, Incidencia{Codigo: codigo, Mensaje: textosImpresion[codigo]})
	}
	for _, v := range d.Valores() {
		if !v.Contador && v.Entero > int64(ImporteMaximo) {
			grave("157.GRV", strconv.Itoa(v.Numero))
		}
	}
	modelo := d.Modelo()
	if !ejercicioEnCatalogo(d.Ejercicio) {
		grave("004.GRV", "")
	}
	if !periodoValido(modelo, d.Periodo) {
		grave("006.GRV", "")
	}
	if d.Totales.Deuda < 0 {
		grave("073.GRV", "")
	}
	if d.Ejercicio == 0 {
		grave("095.GRV", " EJERCICIO")
	}
	if d.Periodo == "" {
		grave("095.GRV", " PERIODO")
	}
	calculado := Preparar(d).Totales
	if d.Totales.Contribuyentes != calculado.Contribuyentes {
		grave("153.GRV", "")
	}
	if d.Totales.Abonadas != calculado.Abonadas {
		grave("154.GRV", "")
	}
	if d.Totales.Retenciones != calculado.Retenciones {
		grave("155.GRV", "")
	}
	if d.Totales.Deuda != calculado.Retenciones {
		grave("156.GRV", "")
	}
	if d.CuentaIBAN == "" && p.Telematica {
		if d.Totales.Deuda > DeudaMaximaCartaPago {
			grave("211.GRV", "")
		}
	} else if d.Totales.Deuda > ImporteMaximo {
		grave("157.GRV", " Partida 39")
	}
	for _, c := range conceptos {
		f := d.Filas[c.concepto]
		if f.vacia() {
			continue
		}
		num, cant := strconv.Itoa(c.partidas.Contribuyentes), strconv.Itoa(c.partidas.Abonadas)
		switch {
		case f.Retenciones != 0 && f.Contribuyentes == 0:
			grave("095.GRV", " Partida "+num)
		case f.Retenciones != 0 && f.Abonadas == 0:
			grave("095.GRV", " Partida "+cant)
		case f.Retenciones == 0 && f.Abonadas != 0 && f.Contribuyentes == 0:
			grave("095.GRV", " Partida "+num)
		case f.Retenciones == 0 && f.Abonadas == 0 && f.Contribuyentes != 0:
			grave("095.GRV", " Partida "+cant)
		}
	}
	if d.Totales.Contribuyentes == 0 && d.Totales.Abonadas == 0 && d.Totales.Retenciones == 0 {
		grave("214.GRV", "")
	}
	if p.Dia == "" || p.Mes == "" || p.Anyo == "" || p.Localidad == "" {
		aviso("026.AVI")
	} else if !fechaValida(p.Dia, p.Mes, p.Anyo) {
		aviso("028.AVI")
	}
	if modelo == "111" && !p.Telematica {
		grave("014.GRV", "")
	}
	if p.Telematica && (d.ReconocimientoDeuda || d.Aplazamiento) {
		grave("203.GRV", "")
	}
	for _, i := range res {
		if i.Grave {
			grave("125.GRV", "")
			break
		}
	}
	return res
}

func fechaValida(dia, mes, anyo string) bool {
	m, ok := meses[strings.ToUpper(mes)]
	if !ok {
		return false
	}
	dd, err := strconv.Atoi(dia)
	if err != nil {
		return false
	}
	aa, err := strconv.Atoi(anyo)
	if err != nil || aa < 1900 || aa > 2099 {
		return false
	}
	dias := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	limite := dias[m-1]
	if m == 2 && (aa%4 == 0 && aa%100 != 0 || aa%400 == 0) {
		limite = 29
	}
	return dd >= 1 && dd <= limite
}

// Errores filtra las incidencias graves.
func Errores(incidencias []Incidencia) []Incidencia {
	var res []Incidencia
	for _, i := range incidencias {
		if i.Grave {
			res = append(res, i)
		}
	}
	return res
}
