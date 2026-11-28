// Package datosiva serializa los registros telemáticos compartidos por los modelos IVA de BILA.
package datosiva

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/formatobila"
)

type Datos struct {
	IBAN                                          string
	Detalle                                       map[string]string
	TipoActividad, Epigrafe, DescripcionActividad string
	CodigoPostal, Telefono, Correo                string
	Modelo                                        string
	Ejercicio                                     int
	Periodo, NIF, Nombre                          string
	Importes, Porcentajes                         map[string]int64
	Marcas                                        map[string]bool
	Textos                                        map[string]string
}

type Contexto struct{ Idioma, Fecha, Hora, FechaXML, HoraXML, Sello string }

type campo = formatobila.Campo
type objeto = formatobila.Objeto
type esquema struct {
	Host    []campo
	XML     []campo
	Objetos []objeto
}

var (
	hostCampo = formatobila.HostCampo
	ancho     = formatobila.Ancho
	latin1    = formatobila.Latin1
	camposRC  = strings.Fields("NENVIO FRECP HRECP FPROC NIFP DISP NOMP IDIOMA")
)

//go:embed esquema.json
var esquemaJSON []byte

func esquemaModelo(modelo string) (esquema, error) {
	var modelos map[string]esquema
	if err := json.Unmarshal(esquemaJSON, &modelos); err != nil {
		return esquema{}, err
	}
	e, ok := modelos[modelo]
	if !ok {
		return e, fmt.Errorf("modelo IVA desconocido %q", modelo)
	}
	return e, nil
}
func codigo(modelo string, n int) string {
	if modelo == "390" {
		return strconv.Itoa(n)
	}
	if n < 100 {
		return fmt.Sprintf("%02d", n)
	}
	return strconv.Itoa(n)
}
func periodo(p string) (string, error) {
	if p == "0A" {
		return "0", nil
	}
	if len(p) == 2 && p[1] == 'T' && p[0] >= '1' && p[0] <= '3' {
		return p[:1], nil
	}
	if strings.HasSuffix(p, "M") {
		n, e := strconv.Atoi(strings.TrimSuffix(p, "M"))
		if e == nil && n >= 1 && n <= 12 {
			return string("EFMBYJUGSOND"[n-1]), nil
		}
	}
	return "", fmt.Errorf("período IVA inválido: %q", p)
}
func valores(d Datos, c Contexto, e esquema) (map[string]string, error) {
	per, err := periodo(d.Periodo)
	if err != nil {
		return nil, err
	}
	fecha, err := time.Parse("02/01/2006", c.Fecha)
	if err != nil {
		return nil, err
	}
	v := map[string]string{"Declarante.NIF": d.NIF, "Declarante.NOMBRE": d.Nombre, "Declaracion.MODELO": d.Modelo, "Declaracion.EJERCICIO": strconv.Itoa(d.Ejercicio), "Declaracion.PERIODO": per, "Declaracion.IDIOMA": c.Idioma}
	cuenta, err := CamposCuenta(d.IBAN)
	if err != nil {
		return nil, err
	}
	for k, x := range cuenta {
		v[k] = x
	}
	v["Declarante.COD_POS"] = d.CodigoPostal
	v["Declarante.TFNO"] = d.Telefono
	v["Declarante.EMAIL"] = strings.ToUpper(d.Correo)
	for i := 1; i <= 9; i++ {
		v[fmt.Sprintf("PRORRATA.PDF_POR_%02d", i)] = "000000"
	}
	for k, x := range d.Detalle {
		v[k] = x
	}
	v["Declarante.ACT_EPI"] = d.Epigrafe
	v["Declarante.AP_EPIG"] = d.Epigrafe
	v["Declarante.ACT_DES"] = strings.ToUpper(d.DescripcionActividad)
	v["Declarante.ACT_CL"] = d.TipoActividad
	prorrata := "103"
	if d.Modelo == "390" {
		prorrata = "195"
	}
	if x, ok := d.Porcentajes[prorrata]; ok {
		v["Declaracion.POR_PRORR_IMP"] = strconv.FormatInt(x/1000, 10)
	}
	for _, o := range e.Objetos {
		if o.Partida == 0 {
			continue
		}
		k := codigo(d.Modelo, o.Partida)
		key := o.Objeto + "." + o.Campo
		if x, ok := d.Importes[k]; ok {
			v[key] = formatobila.Decimal(x, 2)
		}
		if x, ok := d.Porcentajes[k]; ok {
			precision := o.Decimales
			if precision < 1 {
				precision = 3
			}
			if precision == 2 {
				x /= 10
			}
			v[key] = formatobila.Decimal(x, precision)
		}
		if d.Marcas[strconv.Itoa(o.Partida)] {
			v[key] = "X"
		}
		if x, ok := d.Textos[k]; ok {
			v[key] = x
		}
	}
	if d.Modelo == "303" {
		v["Otros.AUT_COMPL"] = v["DEC_303.AUT_COMP"]
	}
	res, comp, dev, total, sin := "36", "38", "39", "43", "37"
	if d.Modelo == "390" {
		res, comp, dev, total, sin = "110", "112", "113", "117", "111"
	}
	importe := d.Importes[res]
	if d.Importes[total] != 0 {
		importe = d.Importes[total]
	}
	resultado := "2"
	switch {
	case d.Importes[comp] != 0:
		resultado = "0"
	case d.Importes[total] != 0:
		resultado = "3"
	case d.Importes[dev] != 0:
		resultado = "4"
	case d.Marcas[sin]:
		resultado = "1"
	}
	fp := "3"
	if resultado == "3" {
		fp = "1"
	}
	if d.IBAN != "" && (resultado == "3" || resultado == "4") {
		fp = "2"
	}
	origen := "YBM30325"
	if d.Modelo == "390" {
		origen = "YBM39024"
	}
	for k, x := range map[string]string{"XML_MODELO": d.Modelo, "XML_EJERCICIO": strconv.Itoa(d.Ejercicio), "XML_COD_PERIODO": per, "XML_ORIGEN": origen, "FCREAC": c.FechaXML, "HCREAC": c.HoraXML, "VERSION": "510101", "XML_SELLO": c.Sello, "XML_FP_XML": fp, "XML_RDO_XML": resultado, "XML_IMP_TOT": formatobila.Euros(formatobila.Decimal(importe, 2))} {
		v["Xmlimp."+k] = x
	}
	version := "OV1.1.1 2-2026"
	if d.Modelo == "390" {
		version = "OV1.1.1 2-2023"
	} else if d.Periodo == "1M" {
		version = "OV1.1.1 2-2024"
	}
	entrada := "D"
	operacion := "1"
	hostresultado := int64(0)
	if d.Importes[total] > 0 {
		entrada = "R"
		operacion = "3"
		hostresultado = d.Importes[total]
	} else if d.Importes[dev] > 0 {
		hostresultado = -d.Importes[dev]
	}
	for k, x := range map[string]string{"PDF_TIPO_ENTRADA": entrada, "PDF_FEC_INGRESO_8": fecha.Format("20060102"), "PDF_FEC_INGRESO_6": fecha.Format("060102"), "PDF_EJERCICIO_GB": fmt.Sprintf("%02d", d.Ejercicio%100), "PDF_EJ_PREIMP": version[len(version)-2:], "PDF_PERIODO": per, "PDF_TIPO_OPERACION": operacion, "PDF_CAJA": "INTERNET", "PDF_FACTURAS": "P", "PDF_ETIQ": "N", "PDF_ORIGEN_GRAB": "2", "PDF_ORIGEN_PDF": "2", "PDF_VERSION": "1", "PDF_SUBVERSION": "0", "PDF_RESULTADO": fmt.Sprintf("%+012d", hostresultado), "VERSION_ORIGEN": version} {
		v["Otros."+k] = x
	}
	return v, nil
}
func registrosHost(d Datos, e esquema, v map[string]string) ([]string, error) {
	partidas := map[int]int64{}
	for _, o := range e.Objetos {
		if o.Partida == 0 {
			continue
		}
		k := codigo(d.Modelo, o.Partida)
		if x := d.Importes[k]; x != 0 {
			partidas[o.Partida] = x
		}
		if x := d.Porcentajes[k]; x != 0 {
			if (d.Modelo == "390" && o.Partida == 195) || (d.Modelo == "303" && o.Partida == 103) {
				x /= 1000
			}
			partidas[o.Partida] = x
		}
		if d.Marcas[strconv.Itoa(o.Partida)] {
			partidas[o.Partida] = 1
		}
		if o.Objeto == "Declaracion" && o.Campo == "MR_FRACC" && d.Textos[k] == "X" {
			partidas[o.Partida] = 1
		}
	}
	indices := make([]int, 0, len(partidas))
	for k := range partidas {
		indices = append(indices, k)
	}
	sort.Ints(indices)
	if len(indices) > 169 {
		return nil, fmt.Errorf("más de 169 partidas HOST requieren desglose explícito")
	}
	v["DEC_"+d.Modelo+".SIGNO_RDO_PDF"] = "+"
	resultado, err := strconv.ParseInt(v["Otros.PDF_RESULTADO"], 10, 64)
	if err != nil {
		return nil, err
	}
	rdo := strconv.FormatInt(resultado, 10)
	if resultado < 0 {
		v["DEC_"+d.Modelo+".SIGNO_RDO_PDF"] = "-"
		rdo = rdo[1:]
	}
	v["DEC_"+d.Modelo+".RDO_PDF"] = rdo
	v["DEC_"+d.Modelo+".NUM_REG_03"] = strconv.Itoa(len(indices))
	generar := func(tipo string) (string, error) {
		var b strings.Builder
		for _, f := range e.Host {
			if f.Registro != tipo {
				continue
			}
			s, err := hostCampo(f, v)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		}
		return b.String(), nil
	}
	r, err := generar("PDFIVA")
	if err != nil {
		return nil, err
	}
	salida := []string{r}
	for i, k := range indices {
		x := partidas[k]
		s := strconv.FormatInt(x, 10)
		signo := "+"
		if x < 0 {
			signo = "-"
			s = s[1:]
		}
		v["TablaPartidasOUT55.SECUENCIA_PAR"] = strconv.Itoa(i + 1)
		v["TablaPartidasOUT55.NUM_PAR"] = strconv.Itoa(k)
		v["TablaPartidasOUT55.SIGNO_PAR"] = signo
		v["TablaPartidasOUT55.VAL_PAR"] = s
		r, err := generar("PDF" + d.Modelo)
		if err != nil {
			return nil, err
		}
		salida = append(salida, r)
	}
	return salida, nil
}

// GenerarXML genera datos HOST y XML a partir de las casillas y los impresos calculados.
// Como el módulo Java, un campo HOST numérico vacío (por ejemplo el código postal de un
// declarante sin él) se emite relleno de ceros; un valor no numérico se rechaza.
func GenerarXML(d Datos, c Contexto, rim []string) ([]byte, error) {
	e, err := esquemaModelo(d.Modelo)
	if err != nil {
		return nil, err
	}
	v, err := valores(d, c, e)
	if err != nil {
		return nil, err
	}
	host, err := registrosHost(d, e, v)
	if err != nil {
		return nil, err
	}
	valor := func(f campo) string {
		s := v[f.Objeto+"."+f.Propiedad]
		if f.Tipo == "CUR" || f.Tipo == "IMP" || strings.HasPrefix(f.Tipo, "POR") {
			s = formatobila.Euros(s)
		}
		return s
	}
	lineas := []string{"<R0>"}
	for _, f := range e.XML {
		if f.Registro == "R0" {
			s := valor(f)
			if f.Nombre == "PROC" {
				s = "H"
			}
			lineas = append(lineas, formatobila.Tag(f.Nombre, s))
		}
	}
	lineas = append(lineas, formatobila.CierreR0("EE")...)
	lineas = append(lineas, formatobila.AperturaDeclaracion()...)
	for _, f := range e.XML {
		if f.Registro != "RP" || f.Generable == "N" {
			continue
		}
		lineas = append(lineas, formatobila.CMP(f, valor(f)))
	}
	lineas = append(lineas, "</RP>", "</DECLAR>", "</RD>")
	lineas = append(lineas, formatobila.Bloque("DATOS", host, false)...)
	lineas = append(lineas, formatobila.Bloque("IMPRESOS", rim, true)...)
	cuerpo, err := latin1(strings.Join(lineas, "\r\n"))
	if err != nil {
		return nil, err
	}
	return formatobila.Envolver(cuerpo, camposRC)
}

// AgruparXML reúne los documentos generados para una presentación colectiva.
func AgruparXML(documentos [][]byte) ([]byte, error) {
	if len(documentos) < 2 {
		return nil, fmt.Errorf("la presentación colectiva requiere al menos dos declaraciones")
	}
	seccion := func(s, a, b string) (string, error) {
		i := strings.Index(s, a)
		j := strings.Index(s, b)
		if i < 0 || j < i {
			return "", fmt.Errorf("sección interna %s incompleta", a)
		}
		return s[i+len(a) : j], nil
	}
	textos := make([]string, len(documentos))
	for i, b := range documentos {
		r := make([]rune, len(b))
		for j, v := range b {
			r[j] = rune(v)
		}
		textos[i] = string(r)
	}
	r0, err := seccion(textos[0], "<R0>", "</R0>")
	if err != nil {
		return nil, err
	}
	lineas := []string{"<R0>" + r0 + "</R0>", fmt.Sprintf("<RD NUMERO='%d'>", len(documentos))}
	for i, s := range textos {
		declar, err := seccion(s, "<DECLAR NAME='1'>", "</DECLAR>")
		if err != nil {
			return nil, err
		}
		lineas = append(lineas, fmt.Sprintf("<DECLAR NAME='%d'>", i+1)+declar+"</DECLAR>")
	}
	lineas = append(lineas, "</RD>")
	for _, tag := range []string{"DATOS", "IMPRESOS"} {
		lineas = append(lineas, "<"+tag+">")
		for i, s := range textos {
			bloque, err := seccion(s, "<"+tag+">\r\n", "\r\n</"+tag+">")
			if err != nil {
				return nil, err
			}
			bloque = strings.Replace(bloque, "<REG NAME='1'>", fmt.Sprintf("<REG NAME='%d'>", i+1), 1)
			if tag == "IMPRESOS" {
				bloque = strings.ReplaceAll(bloque, "($0001$", fmt.Sprintf("($%04d$", i+1))
			}
			lineas = append(lineas, bloque)
		}
		lineas = append(lineas, "</"+tag+">")
	}
	cuerpo, err := latin1(strings.Join(lineas, "\r\n"))
	if err != nil {
		return nil, err
	}
	return formatobila.Envolver(cuerpo, camposRC)
}
