// Package formatobila reúne lo que la plataforma N4 de BILA impone a todos sus módulos: el
// esquema de campos HOST y XML, el formato de cada campo y el sobre <ENVIO> de una presentación.
// Lo que depende de un modelo concreto (qué partidas existen, qué resultado se calcula) queda
// en el motor o el paquete de ese modelo.
package formatobila

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
)

// Campo es una fila de MI_FORMATO_PDF o MI_FORMATO_XML: un campo HOST o una etiqueta XML.
type Campo struct {
	Generable  string `json:"GENERABLE"`
	Nombre     string `json:"NOMBRE"`
	Longitud   int    `json:"LONGITUD"`
	Objeto     string `json:"OBJETO"`
	Propiedad  string `json:"PROPIEDAD"`
	Tipo       string `json:"TIPO_DATO"`
	Registro   string `json:"TIPO_REG"`
	Valor      string `json:"VAL_DEF"`
	Imprimible string `json:"IMPRIMIBLE"`
	Tratable   string `json:"TRATABLE"`
}

// Objeto es una fila de MI_OBJETOS con partida: la propiedad del módulo que la representa.
type Objeto struct {
	Objeto    string `json:"OBJETO"`
	Campo     string `json:"CAMPO"`
	Partida   int    `json:"PARTIDA"`
	Tipo      string `json:"TIPO_DATO"`
	Decimales int    `json:"DECIMALES"`
}

// VersionPlataforma es la versión de N4BILA que la plataforma escribe en <R0>.
const VersionPlataforma = "010162"

// Decimal escribe un entero escalado con el punto decimal en la posición indicada.
func Decimal(v int64, precision int) string {
	s := strconv.FormatInt(v, 10)
	signo := ""
	if strings.HasPrefix(s, "-") {
		signo = "-"
		s = s[1:]
	}
	for len(s) <= precision {
		s = "0" + s
	}
	return signo + s[:len(s)-precision] + "." + s[len(s)-precision:]
}

// Euros pasa un decimal con punto al formato de los campos XML: miles con punto y coma decimal.
func Euros(s string) string {
	p := strings.SplitN(s, ".", 2)
	signo := ""
	if strings.HasPrefix(p[0], "-") {
		signo = "-"
		p[0] = p[0][1:]
	}
	a := p[0]
	for i := len(a) - 3; i > 0; i -= 3 {
		a = a[:i] + "." + a[i:]
	}
	if len(p) == 2 {
		return signo + a + "," + p[1]
	}
	return signo + a
}

// EsControl dice si una runa es un carácter de control C0 o C1, que BILA no admite.
func EsControl(r rune) bool {
	return r < 0x20 || (r >= 0x7f && r <= 0x9f)
}

// EsNumerico dice si una cadena son solo dígitos, con signo inicial opcional si se admite.
func EsNumerico(s string, conSigno bool) bool {
	if conSigno && len(s) > 1 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Ancho rellena un texto con espacios hasta n posiciones, por la izquierda si es reversible.
func Ancho(s string, n int, reversible bool) (string, error) {
	for _, r := range s {
		if EsControl(r) {
			return "", fmt.Errorf("carácter de control en campo HOST")
		}
	}
	if len([]rune(s)) > n {
		return "", fmt.Errorf("campo %q supera %d posiciones", s, n)
	}
	relleno := strings.Repeat(" ", n-len([]rune(s)))
	if reversible {
		return relleno + s, nil
	}
	return s + relleno, nil
}

// HostCampo serializa un campo HOST desde los valores del módulo. Un numérico vacío se emite
// relleno de ceros, como hace la plataforma; un valor no numérico se rechaza.
func HostCampo(f Campo, v map[string]string) (string, error) {
	s := f.Valor
	if f.Objeto != "" {
		s = v[f.Objeto+"."+f.Propiedad]
	}
	for _, r := range s {
		if EsControl(r) {
			return "", fmt.Errorf("carácter de control en campo HOST %s", f.Nombre)
		}
	}
	if f.Tipo == "TXT" {
		return Ancho(s, f.Longitud, false)
	}
	if s == "" {
		s = "0"
	}
	if f.Tipo == "IMP" {
		s = strings.ReplaceAll(s, ".", "")
	}
	if f.Tipo == "NE+-" {
		signo := "+"
		if s[0] == '+' || s[0] == '-' {
			signo, s = s[:1], s[1:]
		}
		if !EsNumerico(s, false) || len(s) > f.Longitud-1 {
			return "", fmt.Errorf("campo HOST %s no numérico o demasiado largo: %q", f.Nombre, s)
		}
		return "*@" + signo + strings.Repeat("0", f.Longitud-1-len(s)) + s + "#", nil
	}
	if !EsNumerico(s, f.Tipo == "NNE+-") {
		return "", fmt.Errorf("campo HOST %s no numérico: %q", f.Nombre, s)
	}
	if f.Tipo == "NNE+-" {
		if len(s) > f.Longitud {
			return "", fmt.Errorf("importe HOST demasiado largo")
		}
		return "*&" + s + strings.Repeat("0", f.Longitud-len(s)) + "#", nil
	}
	if len(s) > f.Longitud {
		return "", fmt.Errorf("campo numérico %s demasiado largo", f.Nombre)
	}
	s = strings.Repeat("0", f.Longitud-len(s)) + s
	if f.Tipo == "NE+" {
		return "*@+" + s + "#", nil
	}
	if f.Tipo == "NNE+" {
		return "*&+" + s + "#", nil
	}
	return s, nil
}

// Escapar protege los tres caracteres que el XML de BILA escapa en el texto de un campo.
func Escapar(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// Tag escribe una etiqueta simple; vacía, en la forma abreviada <K /> que usa la plataforma.
func Tag(k, v string) string {
	if v == "" {
		return "<" + k + " />"
	}
	return "<" + k + ">" + Escapar(v) + "</" + k + ">"
}

// Latin1 codifica el documento en ISO-8859-1 rechazando controles y caracteres fuera del juego.
func Latin1(s string) ([]byte, error) {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		if EsControl(r) && r != '\r' && r != '\n' {
			return nil, fmt.Errorf("carácter de control fuera del formato BILA")
		}
		if r > 255 {
			return nil, fmt.Errorf("carácter %q fuera de Latin-1", r)
		}
		b = append(b, byte(r))
	}
	return b, nil
}

// CMP escribe un campo del registro <RP> con sus marcas de imprimible y tratable.
func CMP(f Campo, valor string) string {
	imp, prc := "N", "N"
	if f.Imprimible == "S" {
		imp = "S"
	}
	if f.Tratable == "S" {
		prc = "S"
	}
	b := fmt.Sprintf("<CMP ID='%s' IMP='%s' PRC='%s'", f.Nombre, imp, prc)
	if valor == "" {
		return b + " />"
	}
	return b + ">" + Escapar(valor) + "</CMP>"
}

// CierreR0 devuelve las etiquetas con que la plataforma termina <R0>: entorno, origen de la
// declaración (EE en los módulos IVA, PL en el 110), sistema operativo y versión.
func CierreR0(origenDeclaracion string) []string {
	return []string{"<ENTORNO>P</ENTORNO>", Tag("ORIGEN_DECLARACION", origenDeclaracion), "<SISTEMA_OPERATIVO>L</SISTEMA_OPERATIVO>", Tag("VERSION_PLATAFORMA", VersionPlataforma), "</R0>"}
}

// AperturaDeclaracion abre la única declaración de una presentación individual hasta <RP>.
func AperturaDeclaracion() []string {
	return []string{"<RD NUMERO='1'>", "<DECLAR NAME='1'>", "<RI>", "<RHOST />", "<SELLO />", "<SECUENCIA />", "</RI>", "<RP>"}
}

// Bloque escribe <DATOS> o <IMPRESOS> con un registro por declaración y un SUBREG por línea;
// los impresos van escapados, los registros HOST no.
func Bloque(nombre string, registros []string, escapado bool) []string {
	lineas := []string{"<" + nombre + ">", "<REG NAME='1'>"}
	for i, s := range registros {
		if escapado {
			s = Escapar(s)
		}
		lineas = append(lineas, fmt.Sprintf("<SUBREG ORDEN='%d'>%s</SUBREG>", i+1, s))
	}
	return append(lineas, "</REG>", "</"+nombre+">")
}

// Envolver añade el sobre <ENVIO> con la huella del cuerpo y los campos vacíos de <RC> que
// cada módulo declara en MI_FORMATO_XML.
func Envolver(cuerpo []byte, camposRC []string) ([]byte, error) {
	huella, err := archivobila.Huella(cuerpo)
	if err != nil {
		return nil, err
	}
	cabecera := []string{"<ENVIO>", "<RC>", fmt.Sprintf("<HASH>%s</HASH>", huella)}
	for _, k := range camposRC {
		cabecera = append(cabecera, Tag(k, ""))
	}
	cabecera = append(cabecera, "</RC>")
	salida := append([]byte(strings.Join(cabecera, "\r\n")+"\r\n"), cuerpo...)
	return append(salida, []byte("\r\n</ENVIO>")...), nil
}
