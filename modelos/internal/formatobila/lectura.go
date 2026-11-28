package formatobila

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
)

// Nodo es un elemento del XML de un envío con sus atributos, su texto y sus hijos.
type Nodo struct {
	XMLName   xml.Name
	Atributos []xml.Attr `xml:",any,attr"`
	Texto     string     `xml:",chardata"`
	Hijos     []Nodo     `xml:",any"`
}

// Atributo devuelve el valor de un atributo del nodo, vacío si no lo tiene.
func (n Nodo) Atributo(nombre string) string {
	for _, a := range n.Atributos {
		if a.Name.Local == nombre {
			return a.Value
		}
	}
	return ""
}

// Unico devuelve el hijo con ese nombre y falla si no hay exactamente uno.
func (n Nodo) Unico(nombre string) (Nodo, error) {
	var encontrado Nodo
	cuenta := 0
	for _, h := range n.Hijos {
		if h.XMLName.Local == nombre {
			encontrado = h
			cuenta++
		}
	}
	if cuenta != 1 {
		return encontrado, fmt.Errorf("XML BILA: se requiere una sección %s, hay %d", nombre, cuenta)
	}
	return encontrado, nil
}

// Campos devuelve el texto de los hijos escalares por su nombre o, en los CMP, por su ID.
func (n Nodo) Campos() (map[string]string, error) {
	r := map[string]string{}
	for _, h := range n.Hijos {
		clave := h.XMLName.Local
		if clave == "CMP" {
			clave = h.Atributo("ID")
		}
		if clave == "" {
			return nil, fmt.Errorf("XML BILA: campo sin identificador")
		}
		if _, ok := r[clave]; ok {
			return nil, fmt.Errorf("XML BILA: campo duplicado %s", clave)
		}
		if len(h.Hijos) > 0 {
			return nil, fmt.Errorf("XML BILA: campo %s no escalar", clave)
		}
		r[clave] = h.Texto
	}
	return r, nil
}

// TamanoMaximo acota en bytes el ZIP o XML que admite LeerEnvio y su entrada
// descomprimida: 8 MiB, unas quince veces el colectivo más grande observado
// (70 declarantes del 349 ocupan 555 KB de XML).
const TamanoMaximo = 8 << 20

// Envio es un fichero telemático de la plataforma leído y comprobado: el XML, el original
// tal cual, la entrada y el momento del ZIP si venía comprimido, y las secciones del sobre.
// Declaraciones, Host e Impresos tienen un elemento por declarante, en el mismo orden.
type Envio struct {
	XML, Original []byte
	EntradaZIP    string
	MomentoZIP    time.Time
	Cabecera      map[string]string
	Comunes       map[string]string
	Declaraciones []Nodo
	Host          []Nodo
	Impresos      []Nodo
}

// LeerEnvio abre un ZIP o XML telemático de la plataforma. Comprueba la huella sobre los
// bytes crudos antes de construir el árbol XML, y que cada declarante tenga sus datos HOST
// y sus impresos en el mismo orden. Lo propio de cada modelo lo comprueba su paquete.
func LeerEnvio(contenido []byte) (Envio, error) {
	if len(contenido) == 0 || len(contenido) > TamanoMaximo {
		return Envio{}, fmt.Errorf("presentación BILA vacía o superior a 8 MiB")
	}
	envio := Envio{Original: bytes.Clone(contenido)}
	bruto := contenido
	if bytes.HasPrefix(contenido, []byte("PK")) {
		var err error
		if bruto, err = descomprimir(contenido, &envio); err != nil {
			return Envio{}, err
		}
	}
	inicio := bytes.Index(bruto, []byte("<R0>"))
	fin := bytes.LastIndex(bruto, []byte("</IMPRESOS>"))
	if inicio < 0 || fin < inicio {
		return Envio{}, fmt.Errorf("XML BILA: faltan datos de declaración o impresos")
	}
	fin += len("</IMPRESOS>")
	esperado, err := archivobila.Huella(bruto[inicio:fin])
	if err != nil {
		return Envio{}, err
	}
	if huellaDeclarada(bruto[:inicio]) != esperado {
		return Envio{}, fmt.Errorf("XML BILA: huella distinta del contenido")
	}
	normalizado, err := protegerHost(bruto)
	if err != nil {
		return Envio{}, err
	}
	var raiz Nodo
	decodificador := xml.NewDecoder(bytes.NewReader(normalizado))
	if err := decodificador.Decode(&raiz); err != nil {
		return Envio{}, fmt.Errorf("XML BILA: %w", err)
	}
	var sobrante Nodo
	if err := decodificador.Decode(&sobrante); err != io.EOF {
		return Envio{}, fmt.Errorf("XML BILA: datos tras el envío")
	}
	if raiz.XMLName.Local != "ENVIO" {
		return Envio{}, fmt.Errorf("XML BILA: raíz desconocida")
	}
	rc, err := raiz.Unico("RC")
	if err != nil {
		return Envio{}, err
	}
	if envio.Cabecera, err = rc.Campos(); err != nil {
		return Envio{}, err
	}
	if envio.Cabecera["HASH"] != esperado {
		return Envio{}, fmt.Errorf("XML BILA: huella distinta del contenido")
	}
	r0, err := raiz.Unico("R0")
	if err != nil {
		return Envio{}, err
	}
	if envio.Comunes, err = r0.Campos(); err != nil {
		return Envio{}, err
	}
	rd, err := raiz.Unico("RD")
	if err != nil {
		return Envio{}, err
	}
	cantidad, err := strconv.Atoi(rd.Atributo("NUMERO"))
	if err != nil || cantidad != len(rd.Hijos) || cantidad < 1 {
		return Envio{}, fmt.Errorf("XML BILA: cantidad de declarantes incoherente")
	}
	host, err := raiz.Unico("DATOS")
	if err != nil {
		return Envio{}, err
	}
	impresos, err := raiz.Unico("IMPRESOS")
	if err != nil {
		return Envio{}, err
	}
	if len(host.Hijos) != cantidad || len(impresos.Hijos) != cantidad {
		return Envio{}, fmt.Errorf("XML BILA: faltan datos o impresos de un declarante")
	}
	for i, declaracion := range rd.Hijos {
		nombre := strconv.Itoa(i + 1)
		if declaracion.XMLName.Local != "DECLAR" || declaracion.Atributo("NAME") != nombre || host.Hijos[i].Atributo("NAME") != nombre || impresos.Hijos[i].Atributo("NAME") != nombre {
			return Envio{}, fmt.Errorf("XML BILA: identidad u orden de declarante incoherente")
		}
	}
	envio.XML = bytes.Clone(bruto)
	envio.Declaraciones, envio.Host, envio.Impresos = rd.Hijos, host.Hijos, impresos.Hijos
	return envio, nil
}

func descomprimir(contenido []byte, envio *Envio) ([]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(contenido), int64(len(contenido)))
	if err != nil {
		return nil, fmt.Errorf("ZIP BILA: %w", err)
	}
	if len(z.File) != 1 {
		return nil, fmt.Errorf("ZIP BILA: se requiere exactamente una entrada")
	}
	f := z.File[0]
	if f.UncompressedSize64 > TamanoMaximo || f.FileInfo().IsDir() || strings.ContainsAny(f.Name, "/\\") || !strings.HasSuffix(f.Name, ".tmp") {
		return nil, fmt.Errorf("ZIP BILA: entrada no admitida")
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	bruto, err := io.ReadAll(io.LimitReader(r, TamanoMaximo+1))
	cierre := r.Close()
	if err != nil {
		return nil, fmt.Errorf("ZIP BILA: %w", err)
	}
	if cierre != nil {
		return nil, cierre
	}
	if len(bruto) > TamanoMaximo {
		return nil, fmt.Errorf("ZIP BILA excede 8 MiB")
	}
	envio.EntradaZIP, envio.MomentoZIP = f.Name, f.Modified
	return bruto, nil
}

func huellaDeclarada(cabecera []byte) string {
	a := bytes.Index(cabecera, []byte("<HASH>"))
	if a < 0 {
		return ""
	}
	a += len("<HASH>")
	b := bytes.Index(cabecera[a:], []byte("</HASH>"))
	if b < 0 {
		return ""
	}
	return string(cabecera[a : a+b])
}

func protegerHost(bruto []byte) ([]byte, error) {
	var salida bytes.Buffer
	salida.Grow(len(bruto) + len(bruto)/8)
	host := false
	resto := bruto
	for {
		linea := resto
		salto := bytes.Index(resto, []byte("\r\n"))
		if salto >= 0 {
			linea = resto[:salto]
		}
		switch {
		case bytes.Equal(linea, []byte("<DATOS>")):
			host = true
		case bytes.Equal(linea, []byte("</DATOS>")):
			host = false
		}
		if host && bytes.HasPrefix(linea, []byte("<SUBREG ")) {
			a, b := bytes.IndexByte(linea, '>'), bytes.LastIndex(linea, []byte("</SUBREG>"))
			if a < 0 || b < a {
				return nil, fmt.Errorf("XML BILA: registro HOST incompleto")
			}
			escribirLatin1(&salida, linea[:a+1], false)
			escribirLatin1(&salida, linea[a+1:b], true)
			escribirLatin1(&salida, linea[b:], false)
		} else {
			escribirLatin1(&salida, linea, false)
		}
		if salto < 0 {
			return salida.Bytes(), nil
		}
		salida.WriteString("\r\n")
		resto = resto[salto+2:]
	}
}

func escribirLatin1(salida *bytes.Buffer, b []byte, escapado bool) {
	for _, c := range b {
		switch {
		case escapado && c == '&':
			salida.WriteString("&amp;")
		case escapado && c == '<':
			salida.WriteString("&lt;")
		case escapado && c == '>':
			salida.WriteString("&gt;")
		case c < 0x80:
			salida.WriteByte(c)
		default:
			salida.WriteRune(rune(c))
		}
	}
}

// AnchoHost es el número de posiciones que ocupa un campo en el registro HOST, con las
// marcas que HostCampo añade a los numéricos con signo.
func AnchoHost(f Campo) int {
	switch f.Tipo {
	case "NNE+-", "NE+-":
		return f.Longitud + 3
	case "NE+", "NNE+":
		return f.Longitud + 4
	}
	return f.Longitud
}

// LeerHost trocea un registro HOST con los campos de su tipo de registro y devuelve, sin
// espacios a los lados, el valor de cada campo con objeto. Falla si la longitud no cuadra o
// si un campo repetido trae valores distintos.
func LeerHost(texto string, campos []Campo, registro string) (map[string]string, error) {
	runas := []rune(texto)
	posicion := 0
	r := map[string]string{}
	for _, f := range campos {
		if f.Registro != registro {
			continue
		}
		ancho := AnchoHost(f)
		if posicion+ancho > len(runas) {
			return nil, fmt.Errorf("XML BILA: registro HOST truncado")
		}
		valor := strings.TrimSpace(string(runas[posicion : posicion+ancho]))
		posicion += ancho
		if f.Objeto == "" {
			continue
		}
		clave := f.Objeto + "." + f.Propiedad
		if anterior, existe := r[clave]; existe && anterior != valor {
			return nil, fmt.Errorf("XML BILA: campo HOST repetido contradictorio %s", clave)
		}
		r[clave] = valor
	}
	if posicion != len(runas) {
		return nil, fmt.Errorf("XML BILA: longitud HOST inesperada")
	}
	return r, nil
}
