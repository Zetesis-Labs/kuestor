package modelo349

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
)

// OpcionesXMLImpresion aporta los hechos de impresión externos a la declaración.
type OpcionesXMLImpresion struct {
	FechaCreacion       string
	HoraCreacion        string
	FechaZIP            string
	HoraZIP             string
	Origen              string
	Version             string
	VersionPreimpreso   string
	PeriodoBizkaibai    string
	Entorno             string
	OrigenDeclaracion   string
	SistemaOperativo    string
	VersionPlataforma   string
	AdicionalDeclarante string
	Impresos            []string
	Campos              map[string]string
}

var camposRC = strings.Fields("HASH NENVIO FRECP HRECP FPROC NIFP DISP NOMP IDIOMA")
var camposRI = strings.Fields("RHOST SELLO SECUENCIA")
var camposR0 = strings.Fields("PROC EJER MOD PERIODO FCREAC HCREAC ORIGEN LEUSK LCAST VERSION VER_PREIMP_ORIG")
var camposRP = strings.Fields(`NIFD DISD NOMD CODCALLE DOMI NUMCASA ELEMS TELEFONO MUNICIPIO CODPOSTAL PROVINCIA
NIFR DISR NOMR EMAILR CODCALLER DOMIR NUMCASAR ELEMR TELEFONOR MUNICIPIOR CODPOSTALR PROVINCIAR
NIFC NOMC TELEFONOC EMAILC SUSTITUTIVA NUM001 PART002 NUM003 PART004 NUM005 NUM006 CAMBIOPERIODO
SELLOHOJA IDIOMA PRESIND PRESPRESENT PRESDECLAR CODENTIDAD SUCURSAL DC CUENTA FP RDO IMPORTETOTAL
`)

func xmlEtiqueta(nombre, valor string) string {
	if valor == "" {
		return "<" + nombre + " />"
	}
	return "<" + nombre + ">" + escaparXML(valor) + "</" + nombre + ">"
}

func xmlCampo(nombre, valor string) string {
	base := "<CMP ID='" + nombre + "' IMP='S' PRC='S'"
	if valor == "" {
		return base + " />"
	}
	return base + ">" + escaparXML(valor) + "</CMP>"
}

func escaparXML(valor string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(valor)
}

func bytesLatin1(texto string) ([]byte, error) {
	salida := make([]byte, 0, len(texto))
	for _, r := range texto {
		if r > 255 {
			return nil, fmt.Errorf("carácter %q fuera de Latin-1", r)
		}
		salida = append(salida, byte(r))
	}
	return salida, nil
}

func hashXML349(cuerpo []byte) (string, error) {
	return archivobila.Huella(cuerpo)
}

var camposTecnicosXML = map[string]bool{
	"DISD": true, "DISR": true, "SELLOHOJA": true, "IDIOMA": true, "CODENTIDAD": true,
	"SUCURSAL": true, "DC": true, "CUENTA": true, "FP": true, "RDO": true,
	"IMPORTETOTAL": true, "NUMLIQ": true, "SELLO": true, "FECHAENVIO": true,
	"HORAENVIO": true, "NUMENVIO": true, "VER_PREIMP_ORIG": true,
}

func xmlCuerpo(d Declaracion, o OpcionesXMLImpresion) ([]byte, error) {
	if len(o.Impresos) == 0 {
		return nil, fmt.Errorf("faltan los registros de impresión XML")
	}
	soporte, err := GenerarSoporte(d)
	if err != nil {
		return nil, err
	}
	_, cambio, err := periodoParaSoporte(d.Periodo)
	if err != nil {
		return nil, err
	}
	totales, err := CalcularTotales(d)
	if err != nil {
		return nil, err
	}
	valoresR0 := map[string]string{
		"PROC": "H", "EJER": strconv.Itoa(d.Ejercicio), "MOD": "349", "PERIODO": o.PeriodoBizkaibai,
		"FCREAC": o.FechaCreacion, "HCREAC": o.HoraCreacion, "ORIGEN": o.Origen,
		"VERSION": o.Version, "VER_PREIMP_ORIG": o.VersionPreimpreso,
	}
	valoresRP := map[string]string{
		"NIFD": d.Declarante.NIF, "NOMD": nombreDeclarante(d.Declarante),
		"CAMBIOPERIODO": cambio, "PRESIND": "X", "FP": "3", "RDO": "5", "IMPORTETOTAL": "0,00",
	}
	if totales.NumeroOperaciones != 0 {
		valoresRP["NUM001"] = strconv.Itoa(totales.NumeroOperaciones)
		valoresRP["PART002"] = importeDocumento(totales.BaseOperaciones)
	}
	if totales.NumeroRectificaciones != 0 {
		valoresRP["NUM003"] = strconv.Itoa(totales.NumeroRectificaciones)
		valoresRP["PART004"] = importeDocumento(totales.BaseRectificaciones)
	}
	if d.Modalidad.Sustitutiva {
		valoresRP["SUSTITUTIVA"] = "X"
	}
	if d.Declarante.Representante != nil {
		p := d.Declarante.Representante
		valoresRP["NIFR"] = p.NIF
		valoresRP["NOMR"] = p.NombreCompleto
		valoresRP["TELEFONOR"] = p.Telefono
	}
	if d.Declarante.Contacto != nil {
		p := d.Declarante.Contacto
		valoresRP["NOMC"] = p.NombreCompleto
		valoresRP["TELEFONOC"] = p.Telefono
		valoresRP["EMAILC"] = p.Correo
	}
	if o.Campos != nil {
		for k, v := range o.Campos {
			if !camposTecnicosXML[k] {
				return nil, fmt.Errorf("campo XML externo %q no admitido", k)
			}
			valoresRP[k] = v
			if k == "VER_PREIMP_ORIG" {
				valoresR0[k] = v
			}
		}
	}
	var lineas []string
	lineas = append(lineas, "<R0>")
	for _, k := range camposR0 {
		lineas = append(lineas, xmlEtiqueta(k, valoresR0[k]))
	}
	lineas = append(lineas, xmlEtiqueta("ENTORNO", o.Entorno), xmlEtiqueta("ORIGEN_DECLARACION", o.OrigenDeclaracion),
		xmlEtiqueta("SISTEMA_OPERATIVO", o.SistemaOperativo), xmlEtiqueta("VERSION_PLATAFORMA", o.VersionPlataforma))
	lineas = append(lineas, "</R0>", "<RD NUMERO='1'>", "<DECLAR NAME='1'>", "<RI>")
	for _, k := range camposRI {
		lineas = append(lineas, xmlEtiqueta(k, ""))
	}
	lineas = append(lineas, "</RI>", "<RP>")
	for _, k := range camposRP {
		v := valoresRP[k]
		lineas = append(lineas, xmlCampo(k, v))
	}
	lineas = append(lineas, "</RP>", "</DECLAR>", "</RD>", "<DATOS>", "<REG NAME='1'>")
	registros, err := descomponerSoporte(soporte)
	if err != nil {
		return nil, err
	}
	indice := 0
	for _, r := range registros {
		if r[0] == '0' || r[0] == '6' || r[0] == '8' {
			continue
		}
		if r[0] == '9' {
			r = bytes.Clone(r)
			r[0] = '2'
		}
		if indice == 0 {
			r = bytes.Clone(r)
			r[57] = 'I'
			if o.AdicionalDeclarante != "" {
				adicional, err := bytesLatin1(o.AdicionalDeclarante)
				if err != nil {
					return nil, err
				}
				if len(adicional) != 65 {
					return nil, fmt.Errorf("adicional del declarante: %d bytes; se esperan 65", len(adicional))
				}
				copy(r[422:487], adicional)
			}
		}
		indice++
		lineas = append(lineas, fmt.Sprintf("<SUBREG ORDEN='%d'>%s</SUBREG>", indice, escaparXML(latin1ATexto(r))))
	}
	lineas = append(lineas, "</REG>", "</DATOS>", "<IMPRESOS>", "<REG NAME='1'>")
	for i, rim := range o.Impresos {
		lineas = append(lineas, fmt.Sprintf("<SUBREG ORDEN='%d'>%s</SUBREG>", i+1, escaparXML(rim)))
	}
	lineas = append(lineas, "</REG>", "</IMPRESOS>")
	return bytesLatin1(strings.Join(lineas, "\r\n"))
}

func latin1ATexto(b []byte) string {
	var s strings.Builder
	for _, c := range b {
		s.WriteRune(rune(c))
	}
	return s.String()
}

// GenerarXMLImpresion crea la representación XML de datos e impresos del 349.
// Su uso como fichero telemático requiere los metadatos y registros de impresión
// que proporciona la plataforma de presentación. Las rectificaciones HOST de
// tipo 9 conservan sus datos y se serializan con tipo 2 en BFANET.
func GenerarXMLImpresion(d Declaracion, o OpcionesXMLImpresion) ([]byte, error) {
	registros := 1 + len(d.Operaciones)
	for _, re := range d.Rectificaciones {
		registros++
		if re.PorOtrosDatos {
			registros++
		}
	}
	if registros > 50000 {
		return nil, fmt.Errorf("el fichero telemático excede 50.000 registros")
	}
	cuerpo, err := xmlCuerpo(d, o)
	if err != nil {
		return nil, err
	}
	return envolverXML(cuerpo)
}

func envolverXML(cuerpo []byte) ([]byte, error) {
	hash, err := hashXML349(cuerpo)
	if err != nil {
		return nil, err
	}
	var lineas []string
	lineas = append(lineas, "<ENVIO>", "<RC>")
	for _, k := range camposRC {
		v := ""
		if k == "HASH" {
			v = hash
		}
		lineas = append(lineas, xmlEtiqueta(k, v))
	}
	lineas = append(lineas, "</RC>")
	resultado := []byte(strings.Join(lineas, "\r\n") + "\r\n")
	resultado = append(resultado, cuerpo...)
	resultado = append(resultado, []byte("\r\n</ENVIO>")...)
	return resultado, nil
}

func seccionXML(cuerpo []byte, nombre string) (string, error) {
	inicio := "<" + nombre + ">"
	fin := "</" + nombre + ">"
	a := bytes.Index(cuerpo, []byte(inicio))
	if a < 0 {
		return "", fmt.Errorf("falta sección %s", nombre)
	}
	b := bytes.Index(cuerpo[a:], []byte(fin))
	if b < 0 {
		return "", fmt.Errorf("sección %s sin cierre", nombre)
	}
	return latin1ATexto(cuerpo[a : a+b+len(fin)]), nil
}

func xmlRegistrosRIM(registros [][]string) []string {
	var lineas []string
	for i, rim := range registros {
		lineas = append(lineas, fmt.Sprintf("<REG NAME='%d'>", i+1))
		for j, r := range rim {
			lineas = append(lineas, fmt.Sprintf("<SUBREG ORDEN='%d'>%s</SUBREG>", j+1, escaparXML(r)))
		}
		lineas = append(lineas, "</REG>")
	}
	return lineas
}

// GenerarXMLImpresionColectivo serializa presentador y declarantes en un mismo ENVIO.
// Los registros RIM corresponden, en ese orden, al presentador y a cada declarante.
func GenerarXMLImpresionColectivo(lote LotePresentacion, o OpcionesXMLImpresion, impresos [][]string) ([]byte, error) {
	if len(lote.Declaraciones) < 2 || len(impresos) != len(lote.Declaraciones)+1 {
		return nil, fmt.Errorf("lote o impresos colectivos incompletos")
	}
	if len(lote.Declaraciones) > 70 {
		return nil, fmt.Errorf("el fichero telemático colectivo excede 70 declarantes")
	}
	registrosTotales := 0
	for _, d := range lote.Declaraciones {
		if d.Ejercicio != lote.Declaraciones[0].Ejercicio || d.Periodo != lote.Declaraciones[0].Periodo {
			return nil, fmt.Errorf("ejercicio o período distintos en el lote")
		}
		registrosTotales += len(d.Operaciones) + cuentaRegistrosRectificacion(d.Rectificaciones)
	}
	if registrosTotales > 50000 {
		return nil, fmt.Errorf("el fichero telemático colectivo excede 50.000 registros")
	}
	soporte, err := GenerarSoporteColectivo(lote.Declaraciones, lote.Presentador)
	if err != nil {
		return nil, err
	}
	registros, err := descomponerSoporte(soporte)
	if err != nil {
		return nil, err
	}
	if registros[0][0] != '0' {
		return nil, fmt.Errorf("falta el registro de presentador")
	}
	primera := o
	primera.Impresos = impresos[1]
	cuerpoPrimero, err := xmlCuerpo(lote.Declaraciones[0], primera)
	if err != nil {
		return nil, err
	}
	r0, err := seccionXML(cuerpoPrimero, "R0")
	if err != nil {
		return nil, err
	}
	var lineas []string
	lineas = append(lineas, r0, fmt.Sprintf("<RD NUMERO='%d'>", len(lote.Declaraciones)+1))
	lineas = append(lineas, "<DECLAR NAME='1'>", "<RI>")
	for _, k := range camposRI {
		lineas = append(lineas, xmlEtiqueta(k, ""))
	}
	lineas = append(lineas, "</RI>", "<RP>")
	p := lote.Presentador
	valores := map[string]string{"NIFD": p.NIF, "NOMD": p.NombreCompleto, "NUM005": strconv.Itoa(len(lote.Declaraciones)),
		"NUM006": strconv.Itoa(p.NumeroRegistros), "PRESPRESENT": "X", "FP": "3", "RDO": "5", "IMPORTETOTAL": "0,00"}
	if p.Contacto != nil {
		valores["NOMC"] = p.Contacto.NombreCompleto
		valores["TELEFONOC"] = p.Contacto.Telefono
		valores["EMAILC"] = p.Contacto.Correo
	}
	if p.Representante != nil {
		valores["NIFR"] = p.Representante.NIF
		valores["NOMR"] = p.Representante.NombreCompleto
		valores["TELEFONOR"] = p.Representante.Telefono
	}
	for k, v := range o.Campos {
		if !camposTecnicosXML[k] {
			return nil, fmt.Errorf("campo XML externo %q no admitido", k)
		}
		valores[k] = v
	}
	for _, k := range camposRP {
		lineas = append(lineas, xmlCampo(k, valores[k]))
	}
	lineas = append(lineas, "</RP>", "</DECLAR>")
	for i, d := range lote.Declaraciones {
		opciones := o
		opciones.Impresos = impresos[i+1]
		cuerpo, err := xmlCuerpo(d, opciones)
		if err != nil {
			return nil, err
		}
		declar := latin1ATexto(cuerpo)
		a := strings.Index(declar, "<DECLAR NAME='1'>")
		b := strings.Index(declar, "</DECLAR>")
		if a < 0 || b < a {
			return nil, fmt.Errorf("declaración XML sin bloque")
		}
		parte := declar[a : b+len("</DECLAR>")]
		parte = strings.Replace(parte, "<DECLAR NAME='1'>", fmt.Sprintf("<DECLAR NAME='%d'>", i+2), 1)
		parte = strings.Replace(parte, "<CMP ID='PRESIND' IMP='S' PRC='S'>X</CMP>", "<CMP ID='PRESIND' IMP='S' PRC='S' />", 1)
		parte = strings.Replace(parte, "<CMP ID='PRESDECLAR' IMP='S' PRC='S' />", "<CMP ID='PRESDECLAR' IMP='S' PRC='S'>X</CMP>", 1)
		lineas = append(lineas, parte)
	}
	lineas = append(lineas, "</RD>", "<DATOS>")
	presentadorHost := bytes.Clone(registros[0])
	presentadorHost[123] = 'I'
	lineas = append(lineas, "<REG NAME='1'>", fmt.Sprintf("<SUBREG ORDEN='1'>%s</SUBREG>", escaparXML(latin1ATexto(presentadorHost))), "</REG>")
	for i, d := range lote.Declaraciones {
		opciones := o
		opciones.Impresos = impresos[i+1]
		cuerpo, err := xmlCuerpo(d, opciones)
		if err != nil {
			return nil, err
		}
		seccion, err := seccionXML(cuerpo, "DATOS")
		if err != nil {
			return nil, err
		}
		a := strings.Index(seccion, "<REG NAME='1'>")
		b := strings.Index(seccion, "</REG>")
		if a < 0 || b < a {
			return nil, fmt.Errorf("datos XML sin REG")
		}
		reg := seccion[a : b+len("</REG>")]
		reg = strings.Replace(reg, "<REG NAME='1'>", fmt.Sprintf("<REG NAME='%d'>", i+2), 1)
		lineas = append(lineas, reg)
	}
	lineas = append(lineas, "</DATOS>", "<IMPRESOS>")
	lineas = append(lineas, xmlRegistrosRIM(impresos)...)
	lineas = append(lineas, "</IMPRESOS>")
	cuerpo, err := bytesLatin1(strings.Join(lineas, "\r\n"))
	if err != nil {
		return nil, err
	}
	return envolverXML(cuerpo)
}

// GenerarFicheroTelematico comprime el XML de impresión con el nombre de entrada
// usado por el generador BILA. Requiere que OpcionesXMLImpresion contenga los
// impresos y metadatos aplicables a la presentación.
func GenerarFicheroTelematico(d Declaracion, o OpcionesXMLImpresion, nombre string) ([]byte, error) {
	xml, err := GenerarXMLImpresion(d, o)
	if err != nil {
		return nil, err
	}
	return comprimirXMLImpresion(xml, nombre, o)
}

// GenerarFicheroTelematicoColectivo comprime el envío de varios declarantes.
func GenerarFicheroTelematicoColectivo(lote LotePresentacion, o OpcionesXMLImpresion, impresos [][]string, nombre string) ([]byte, error) {
	xml, err := GenerarXMLImpresionColectivo(lote, o, impresos)
	if err != nil {
		return nil, err
	}
	return comprimirXMLImpresion(xml, nombre, o)
}

func comprimirXMLImpresion(xml []byte, nombre string, o OpcionesXMLImpresion) ([]byte, error) {
	fecha, hora := o.FechaCreacion, o.HoraCreacion
	if o.FechaZIP != "" || o.HoraZIP != "" {
		fecha, hora = o.FechaZIP, o.HoraZIP
	}
	return archivobila.Comprimir(xml, nombre, fecha, hora)
}

type xmlLeido struct {
	XMLName xml.Name `xml:"ENVIO"`
	RC      struct {
		Hash string `xml:"HASH"`
	} `xml:"RC"`
	Datos struct {
		Registros []struct {
			Subregistros []string `xml:"SUBREG"`
		} `xml:"REG"`
	} `xml:"DATOS"`
}

// LeerXMLImpresion comprueba el hash y recupera los registros de datos de
// un XML de impresión con una sola declaración.
func LeerXMLImpresion(datos []byte) (Declaracion, error) {
	documento, err := leerXMLVerificado(datos)
	if err != nil {
		return Declaracion{}, err
	}
	if len(documento.Datos.Registros) != 1 {
		return Declaracion{}, fmt.Errorf("se espera una sección de datos")
	}
	soporte, err := soporteDesdeXML(documento.Datos.Registros)
	if err != nil {
		return Declaracion{}, err
	}
	return LeerSoporte(soporte)
}

func leerXMLVerificado(datos []byte) (xmlLeido, error) {
	var documento xmlLeido
	if err := xml.Unmarshal([]byte(latin1ATexto(datos)), &documento); err != nil {
		return xmlLeido{}, err
	}
	inicio := bytes.Index(datos, []byte("</RC>\r\n"))
	fin := bytes.LastIndex(datos, []byte("\r\n</ENVIO>"))
	if inicio < 0 || fin <= inicio {
		return xmlLeido{}, fmt.Errorf("estructura de ENVIO incompleta")
	}
	cuerpo := datos[inicio+len("</RC>\r\n") : fin]
	huella, err := hashXML349(cuerpo)
	if err != nil {
		return xmlLeido{}, err
	}
	if strings.ToUpper(documento.RC.Hash) != huella {
		return xmlLeido{}, fmt.Errorf("hash de impresión XML incorrecto")
	}
	return documento, nil
}

func soporteDesdeXML(registros []struct {
	Subregistros []string `xml:"SUBREG"`
}) ([]byte, error) {
	var soporte []byte
	for _, registro := range registros {
		for _, linea := range registro.Subregistros {
			for _, r := range linea {
				if r > 255 {
					return nil, fmt.Errorf("carácter fuera de Latin-1 en datos")
				}
				soporte = append(soporte, byte(r))
			}
			soporte = append(soporte, '\r', '\n')
		}
	}
	return soporte, nil
}

// LeerXMLImpresionColectivo verifica la huella y recupera el lote de DATOS.
func LeerXMLImpresionColectivo(datos []byte) (LotePresentacion, error) {
	documento, err := leerXMLVerificado(datos)
	if err != nil {
		return LotePresentacion{}, err
	}
	if len(documento.Datos.Registros) < 3 {
		return LotePresentacion{}, fmt.Errorf("se esperan presentador y al menos dos declarantes")
	}
	soporte, err := soporteDesdeXML(documento.Datos.Registros)
	if err != nil {
		return LotePresentacion{}, err
	}
	declaraciones, presentador, err := LeerSoporteColectivo(soporte)
	if err != nil {
		return LotePresentacion{}, err
	}
	return LotePresentacion{Presentador: presentador, Declaraciones: declaraciones}, nil
}

// LeerFicheroTelematico abre la entrada XML de un ZIP de impresión.
func LeerFicheroTelematico(datos []byte) (Declaracion, error) {
	contenido, err := descomprimirXMLImpresion(datos)
	if err != nil {
		return Declaracion{}, err
	}
	return LeerXMLImpresion(contenido)
}

// LeerFicheroTelematicoColectivo recupera un lote desde su entrada ZIP.
func LeerFicheroTelematicoColectivo(datos []byte) (LotePresentacion, error) {
	contenido, err := descomprimirXMLImpresion(datos)
	if err != nil {
		return LotePresentacion{}, err
	}
	return LeerXMLImpresionColectivo(contenido)
}

func descomprimirXMLImpresion(datos []byte) ([]byte, error) {
	const maximoXMLImpresion = 128 << 20
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, err
	}
	if len(z.File) != 1 {
		return nil, fmt.Errorf("el fichero debe tener una entrada XML")
	}
	if z.File[0].UncompressedSize64 > maximoXMLImpresion {
		return nil, fmt.Errorf("XML comprimido demasiado grande")
	}
	f, err := z.File[0].Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	contenido, err := io.ReadAll(io.LimitReader(f, maximoXMLImpresion+1))
	if err != nil {
		return nil, err
	}
	if len(contenido) > maximoXMLImpresion {
		return nil, fmt.Errorf("XML comprimido demasiado grande")
	}
	return contenido, nil
}
