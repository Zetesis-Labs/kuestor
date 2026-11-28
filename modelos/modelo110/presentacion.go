package modelo110

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/formatobila"
)

//go:embed esquema.json
var esquemaJSON []byte

type esquema struct {
	Host     []formatobila.Campo  `json:"host"`
	XML      []formatobila.Campo  `json:"xml"`
	Objetos  []formatobila.Objeto `json:"objetos"`
	Partidas []json.RawMessage    `json:"partidas"`
}

var (
	esquemaUnaVez sync.Once
	esquemaFijo   esquema
	esquemaError  error
)

func cargarEsquema() (esquema, error) {
	esquemaUnaVez.Do(func() {
		var modelos map[string]json.RawMessage
		if esquemaError = json.Unmarshal(esquemaJSON, &modelos); esquemaError != nil {
			return
		}
		raw, ok := modelos["110"]
		if !ok {
			esquemaError = fmt.Errorf("esquema del 110 ausente")
			return
		}
		esquemaError = json.Unmarshal(raw, &esquemaFijo)
	})
	return esquemaFijo, esquemaError
}

// Versiones del módulo que viajan en los documentos y el XML.
const (
	VersionModulo      = "V1.1.3 1-2018"
	versionXML         = "510103"
	versionOrigenXML   = "V5101"
	versionPDF         = "51"
	subversionPDF      = "1"
	ejercicioPreimpres = "09"
	origenXML110       = "YVM11019"
	origenXML111       = "YVM11119"
)

// Contexto son los datos de generación que el módulo toma del reloj y del azar: fecha y
// hora de creación, sello de la hoja, y opcionalmente la fecha y hora del ZIP. Se reciben
// para que un documento regenerado coincida con el original.
type Contexto struct {
	// FechaGeneracion y HoraGeneracion en la forma del módulo: 02/01/2006 y 15:04:05.
	FechaGeneracion, HoraGeneracion string
	Sello                           string
	Referencia                      string
	FechaZIP, HoraZIP               string
	// FechaImpresion y HoraImpresion son las del registro DOC de los impresos; el módulo las lee
	// del reloj en un instante distinto y pueden diferir en segundos de las de creación.
	FechaImpresion, HoraImpresion string
	// NumeroJustificante son los ocho dígitos y el dígito de control que el módulo deriva de
	// la fecha, la hora y un aleatorio para los códigos de barras del justificante y de los
	// datos contables; sin él esos dos códigos no se calculan.
	NumeroJustificante string
}

// Presentacion son los datos que el programa de ayuda escribe en BFAPAR y en los registros
// R01 y R02: idioma, vía, y lugar y fecha de firma, con el mes en texto.
type Presentacion struct {
	Idioma         string
	Telematica     bool
	Borrador       bool
	Localidad      string
	Dia, Mes, Anyo string
}

type periodoLiteral struct{ castellano, euskera string }

var periodos = map[string]periodoLiteral{
	"1M": {"Enero", "Urtarrila"}, "2M": {"Febrero", "Otsaila"}, "3M": {"Marzo", "Martxoa"}, "4M": {"Abril", "Apirila"},
	"5M": {"Mayo", "Maiatza"}, "6M": {"Junio", "Ekaina"}, "7M": {"Julio", "Uztaila"}, "8M": {"Agosto", "Abuztua"},
	"9M": {"Septiembre", "Iraila"}, "10M": {"Octubre", "Urria"}, "11M": {"Noviembre", "Azaroa"}, "12M": {"Diciembre", "Abendua"},
	"1T": {"1º Trimestre", "Lehen. hiruhilekoa"}, "2T": {"2º Trimestre", "Bi. Hiruhilekoa"}, "3T": {"3º Trimestre", "Hiru. Hiruhilekoa"}, "4T": {"4º Trimestre", "Lau. Hiruhilekoa"},
}

// LiteralPeriodo devuelve la descripción bilingüe del periodo que imprime el módulo.
func LiteralPeriodo(periodo string) (string, bool) {
	p, ok := periodos[periodo]
	if !ok {
		return "", false
	}
	return p.euskera + " / " + p.castellano, true
}

func camposCuenta(iban string) (map[string]string, error) {
	v := map[string]string{"Declaracion.IBAN_PAIS": "ES"}
	if iban == "" {
		return v, nil
	}
	if len(iban) != 24 || !strings.HasPrefix(iban, "ES") || !formatobila.EsNumerico(iban[2:], false) {
		return nil, fmt.Errorf("cuenta IBAN %q no válida", iban)
	}
	v["Declaracion.IBAN_0"] = iban[:2]
	v["Declaracion.IBAN_DC"] = iban[2:4]
	v["Declaracion.IBAN_1"] = iban[2:4]
	for i := 0; i < 5; i++ {
		v[fmt.Sprintf("Declaracion.IBAN_%d", i+2)] = iban[4+4*i : 8+4*i]
	}
	v["Declaracion.ENTIDAD"] = iban[4:8]
	v["Declaracion.SUCURSAL"] = iban[8:12]
	v["Declaracion.DC"] = iban[12:14]
	v["Declaracion.CUENTA"] = iban[14:24]
	return v, nil
}

// IBANConGuiones escribe la cuenta como la imprime el módulo: grupos de cuatro separados por guión.
func IBANConGuiones(iban string) string {
	var partes []string
	for i := 0; i < len(iban); i += 4 {
		fin := i + 4
		if fin > len(iban) {
			fin = len(iban)
		}
		partes = append(partes, iban[i:fin])
	}
	return strings.Join(partes, "-")
}

// SinTildes reproduce la normalización del módulo de impresión sobre el nombre: quita las
// tildes y la diéresis y conserva la eñe. El programa de ayuda escribe el nombre tal cual en
// el fichero de datos; el módulo lo normaliza al componer host, XML e impresos.
func SinTildes(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case 'á', 'à', 'ä', 'â':
			return 'a'
		case 'é', 'è', 'ë', 'ê':
			return 'e'
		case 'í', 'ì', 'ï', 'î':
			return 'i'
		case 'ó', 'ò', 'ö', 'ô':
			return 'o'
		case 'ú', 'ù', 'ü', 'û':
			return 'u'
		case 'Á', 'À', 'Ä', 'Â':
			return 'A'
		case 'É', 'È', 'Ë', 'Ê':
			return 'E'
		case 'Í', 'Ì', 'Ï', 'Î':
			return 'I'
		case 'Ó', 'Ò', 'Ö', 'Ô':
			return 'O'
		case 'Ú', 'Ù', 'Ü', 'Û':
			return 'U'
		}
		return r
	}, s)
}

func anagrama(nombre string) string {
	r := []rune(nombre)
	if len(r) > 4 {
		r = r[:4]
	}
	return string(r)
}

func (d Declaracion) valores(p Presentacion, c Contexto) (map[string]string, error) {
	if !idiomaValido(p.Idioma) {
		return nil, fmt.Errorf("idioma %q no admitido", p.Idioma)
	}
	fecha, err := time.Parse("02/01/2006", c.FechaGeneracion)
	if err != nil {
		return nil, fmt.Errorf("fecha de generación: %w", err)
	}
	hora, err := time.Parse("15:04:05", c.HoraGeneracion)
	if err != nil {
		return nil, fmt.Errorf("hora de generación: %w", err)
	}
	if strings.TrimSpace(c.Sello) == "" {
		return nil, fmt.Errorf("falta el sello de generación")
	}
	codigo, ok := CodigoPeriodo(d.Periodo)
	if !ok {
		return nil, fmt.Errorf("periodo %q no válido", d.Periodo)
	}
	literal, _ := LiteralPeriodo(d.Periodo)
	modelo := d.Modelo()
	v, err := camposCuenta(d.CuentaIBAN)
	if err != nil {
		return nil, err
	}
	for _, def := range conceptos {
		f := d.Filas[def.concepto]
		if f.Contribuyentes != 0 {
			v["Declaracion."+def.campoMI+"_NUM"] = strconv.Itoa(f.Contribuyentes)
		}
		if f.Abonadas != 0 {
			v["Declaracion."+def.campoMI+"_CANT"] = formatobila.Decimal(int64(f.Abonadas), 2)
		}
		if f.Retenciones != 0 {
			v["Declaracion."+def.campoMI+"_RET"] = formatobila.Decimal(int64(f.Retenciones), 2)
		}
	}
	if d.Totales.Contribuyentes != 0 {
		v["Declaracion.TOTAL_NUM"] = strconv.Itoa(d.Totales.Contribuyentes)
	}
	if d.Totales.Abonadas != 0 {
		v["Declaracion.TOTAL_CANT"] = formatobila.Decimal(int64(d.Totales.Abonadas), 2)
	}
	if d.Totales.Retenciones != 0 {
		v["Declaracion.TOTAL_RET"] = formatobila.Decimal(int64(d.Totales.Retenciones), 2)
	}
	if d.Totales.Deuda != 0 {
		v["Declaracion.DEUDA_TRIB"] = formatobila.Decimal(int64(d.Totales.Deuda), 2)
	}
	v["Declaracion.EJERCICIO"] = strconv.Itoa(d.Ejercicio)
	v["Declaracion.PERIODO"] = d.Periodo
	v["Declaracion.IDIOMA"] = p.Idioma
	v["Declaracion.SELLO"] = c.Sello
	v["Declaracion.IBAN_NOM_ENTIDAD"] = d.NombreEntidad
	nombre := SinTildes(d.Declarante.Nombre)
	v["Declarante.NIF"] = d.Declarante.NIF
	v["Declarante.NOMBRE"] = nombre
	deuda := int64(d.Totales.Deuda)
	ingresar := deuda > 0
	entrada, operacion, resultado := "D", "1", ""
	if ingresar {
		operacion, resultado = "3", "3"
		if p.Telematica {
			entrada = "R"
		} else {
			entrada = "F"
		}
	}
	if !p.Telematica {
		resultado = ""
	}
	dia, mes, anyo := p.Dia, strings.ToUpper(p.Mes), p.Anyo
	fechaCorrecta := dia != "" && mes != "" && anyo != "" && fechaValida(dia, mes, anyo)
	if !fechaCorrecta {
		dia, mes, anyo = "", "", ""
	}
	otros := map[string]string{
		"MODELO": modelo, "VERSION": VersionModulo, "PDF_VERSION_COMPLETA": VersionModulo, "PDF_VERSION": versionPDF, "PDF_SUBVERSION": subversionPDF,
		"EJER_PREIMP": ejercicioPreimpres, "ETIQUETA": "I", "PDF_ORIGEN_PDF": "1",
		"FCREAC": fecha.Format("20060102"), "HCREAC": hora.Format("150405"),
		"PDF_FEC_INGRESO_6": fecha.Format("02/01/06"), "PDF_FEC_INGRESO_8": fecha.Format("2006/01/02"),
		"PDF_EJERCICIO_GF": strconv.Itoa(d.Ejercicio % 100), "PERIODO_PDF": codigo, "IMP_LIT_PERIODO": literal,
		"LOCALIDAD": strings.ToUpper(p.Localidad), "DIA": dia, "MES": mes, "ANYO": anyo,
		"PDF_RESULTADO": strconv.FormatInt(deuda, 10), "PDF_TIPO_ENTRADA": entrada, "PDF_TIPO_OPERACION": operacion, "XML_RDO_XML": resultado,
		"XML_IMP_TOT": formatobila.Euros(formatobila.Decimal(deuda, 2)), "DOMIC": "0",
		"CB_BMP_IDENTIFICACION": "90" + "016" + "75024" + d.Declarante.NIF + anagrama(nombre),
	}
	if fechaCorrecta {
		otros["IMP_FECHA"] = dia + " " + mes + " " + anyo
	}
	if c.NumeroJustificante != "" {
		if len(c.NumeroJustificante) != 9 || !formatobila.EsNumerico(c.NumeroJustificante, false) {
			return nil, fmt.Errorf("número de justificante %q: se esperan ocho dígitos y el de control", c.NumeroJustificante)
		}
		certificado := modelo + operacion + c.NumeroJustificante
		otros["CB_BMP_JUSTIFICANTE"] = "90017750240" + certificado
		otros["CB_BMP_DATOS_CONTABLES"] = "9053975024" + certificado + fmt.Sprintf("%012d", deuda) + modelo + fmt.Sprintf("%02d", d.Ejercicio%100) + d.Declarante.NIF + d.Periodo + anagrama(nombre)
	}
	if p.Telematica {
		otros["PDF_CAJA"] = "INTERNET"
		otros["PDF_ORIGEN_GRAB"] = "2"
	} else {
		otros["PDF_ORIGEN_GRAB"] = "1"
		otros["DAT_PDF"] = "P"
		otros["LEID_PDF"] = "S"
	}
	if d.Complementaria {
		otros["COMPLEM"] = "X"
		otros["DEC_COMPLEMENTARIA"] = "COMPLEMENTARIA"
	}
	if d.Aplazamiento {
		otros["APLAZAM"] = "X"
		otros["IMP_LIT_APLA_DEUDA"] = "SOL.APLAZAMIEN."
	} else if d.ReconocimientoDeuda {
		otros["DEUDA"] = "X"
		otros["IMP_LIT_APLA_DEUDA"] = "RECONOC. DEUDA"
	}
	origen := origenXML110
	if modelo == "111" {
		origen = origenXML111
	}
	xmlimp := map[string]string{
		"XML_MODELO": modelo, "XML_EJERCICIO": strconv.Itoa(d.Ejercicio), "XML_COD_PERIODO": codigo, "XML_ORIGEN": origen,
		"XML_VERSIONORIGEN": versionOrigenXML, "XML_VERSION": versionXML, "XML_IDIOMA": "B", "XML_SELLOHOJA": c.Sello,
		"XML_NIF": d.Declarante.NIF, "XML_NOMBRE": nombre, "XML_PERIODO": literal,
		"XML_RESULTADO": formatobila.Euros(formatobila.Decimal(deuda, 2)), "XML_NUMERACION": "1",
	}
	if ingresar {
		xmlimp["XML_TIPO_RESULTADO"] = "I"
	}
	if p.Telematica {
		fp := "3"
		if d.CuentaIBAN != "" {
			fp = "2"
			otros["DOMIC"] = "1"
			xmlimp["XML_FORMA_PAGO"] = IBANConGuiones(d.CuentaIBAN)
			otros["PIE_PAG"] = IBANConGuiones(d.CuentaIBAN)
			if !ingresar {
				fp = "3"
			}
		} else if ingresar {
			fp = "1"
			xmlimp["XML_FORMA_PAGO"] = "Ordain-gutuna/Carta de pago"
		}
		xmlimp["XML_FP"] = fp
	} else if d.CuentaIBAN != "" {
		otros["PIE_PAG"] = IBANConGuiones(d.CuentaIBAN)
	}
	for k, x := range otros {
		v["Otros."+k] = x
	}
	for k, x := range xmlimp {
		v["Xmlimp."+k] = x
	}
	for i := 1; i <= 55; i++ {
		v[fmt.Sprintf("TablaPartidasOUT55.PAR_%04d_NUM", i)] = "9999"
		v[fmt.Sprintf("TablaPartidasOUT55.PAR_%04d_VAL", i)] = "+99999999999"
	}
	for i, partida := range d.ValoresPorNumero() {
		v[fmt.Sprintf("TablaPartidasOUT55.PAR_%04d_NUM", i+1)] = strconv.Itoa(partida.Numero)
		v[fmt.Sprintf("TablaPartidasOUT55.PAR_%04d_VAL", i+1)] = "+" + strconv.FormatInt(partida.Entero, 10)
	}
	return v, nil
}

// GenerarHost serializa el registro host PDF110 que el módulo envía en la sección DATOS del
// fichero telemático y guarda en BFAPDF.txt. No se genera en borrador.
func GenerarHost(d Declaracion, p Presentacion, c Contexto) (string, error) {
	v, err := d.valores(p, c)
	if err != nil {
		return "", err
	}
	return host(v)
}

func host(v map[string]string) (string, error) {
	e, err := cargarEsquema()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, f := range e.Host {
		if f.Registro != "PDF110" {
			continue
		}
		s, err := formatobila.HostCampo(f, v)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// FicheroTelematico es el resultado de una presentación: el XML, su ZIP con la extensión
// del modelo, el registro host y los registros de impresión incluidos.
type FicheroTelematico struct {
	Declaracion Declaracion
	Nombre      string
	XML         []byte
	Fichero     []byte
	Host        string
	RIM         []string
}

// GenerarPresentacion genera el fichero telemático de una declaración preparada: comprueba la
// estructura y las reglas del módulo de impresión, y escribe el XML con el sobre de la
// plataforma y el ZIP cuya única entrada es ese XML. No realiza ningún envío.
func GenerarPresentacion(d Declaracion, nombre string, p Presentacion, c Contexto) (FicheroTelematico, error) {
	if inc := Validar(d); len(inc) != 0 {
		return FicheroTelematico{}, fmt.Errorf("declaración inválida: %v", inc)
	}
	p.Telematica = true
	if inc := Errores(ValidarImpresion(d, p)); len(inc) != 0 {
		return FicheroTelematico{}, fmt.Errorf("el módulo de impresión rechaza la declaración: %v", inc)
	}
	if nombre == "" {
		nombre = "bila-110." + d.Modelo()
	}
	if !strings.HasSuffix(nombre, "."+d.Modelo()) {
		return FicheroTelematico{}, fmt.Errorf("el nombre del fichero debe terminar en .%s", d.Modelo())
	}
	v, err := d.valores(p, c)
	if err != nil {
		return FicheroTelematico{}, err
	}
	registroHost, err := host(v)
	if err != nil {
		return FicheroTelematico{}, err
	}
	rim, err := registrosImpresion(d, v, p, c)
	if err != nil {
		return FicheroTelematico{}, err
	}
	xml, err := generarXML(v, registroHost, rim)
	if err != nil {
		return FicheroTelematico{}, err
	}
	fecha, hora := c.FechaZIP, c.HoraZIP
	if fecha == "" && hora == "" {
		fecha, hora = c.FechaGeneracion, c.HoraGeneracion
	}
	f, err := time.Parse("02/01/2006", fecha)
	if err != nil {
		return FicheroTelematico{}, fmt.Errorf("fecha del ZIP: %w", err)
	}
	h, err := time.Parse("15:04:05", hora)
	if err != nil {
		return FicheroTelematico{}, fmt.Errorf("hora del ZIP: %w", err)
	}
	fichero, err := archivobila.Comprimir(xml, nombre, f.Format("20060102"), h.Format("150405"))
	if err != nil {
		return FicheroTelematico{}, err
	}
	return FicheroTelematico{Declaracion: d, Nombre: nombre, XML: xml, Fichero: fichero, Host: registroHost, RIM: rim}, nil
}

func generarXML(v map[string]string, registroHost string, rim []string) ([]byte, error) {
	e, err := cargarEsquema()
	if err != nil {
		return nil, err
	}
	importes := map[string]bool{}
	for _, o := range e.Objetos {
		if o.Tipo == "IMPORTE" {
			importes[o.Objeto+"."+o.Campo] = true
		}
	}
	valor := func(f formatobila.Campo) string {
		s := v[f.Objeto+"."+f.Propiedad]
		if importes[f.Objeto+"."+f.Propiedad] {
			s = formatobila.Euros(s)
		}
		return s
	}
	lineas := []string{"<R0>"}
	var camposRC []string
	for _, f := range e.XML {
		switch f.Registro {
		case "R0":
			s := valor(f)
			if f.Nombre == "PROC" {
				s = "H"
			}
			lineas = append(lineas, formatobila.Tag(f.Nombre, s))
		case "RC":
			if f.Nombre != "HASH" {
				camposRC = append(camposRC, f.Nombre)
			}
		}
	}
	lineas = append(lineas, formatobila.CierreR0("PL")...)
	lineas = append(lineas, formatobila.AperturaDeclaracion()...)
	for _, f := range e.XML {
		if f.Registro != "RP" || f.Generable == "N" {
			continue
		}
		lineas = append(lineas, formatobila.CMP(f, valor(f)))
	}
	lineas = append(lineas, "</RP>", "</DECLAR>", "</RD>")
	lineas = append(lineas, formatobila.Bloque("DATOS", []string{registroHost}, false)...)
	lineas = append(lineas, formatobila.Bloque("IMPRESOS", rim, true)...)
	cuerpo, err := formatobila.Latin1(strings.Join(lineas, "\r\n"))
	if err != nil {
		return nil, err
	}
	return formatobila.Envolver(cuerpo, camposRC)
}

// Claves devuelve, ordenadas, las claves de los valores calculados para una presentación;
// sirve para contrastar con los valores que captura el laboratorio.
func Claves(d Declaracion, p Presentacion, c Contexto) (map[string]string, error) {
	v, err := d.valores(p, c)
	if err != nil {
		return nil, err
	}
	claves := make([]string, 0, len(v))
	for k := range v {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	res := make(map[string]string, len(v))
	for _, k := range claves {
		res[k] = v[k]
	}
	return res, nil
}
