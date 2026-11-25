package soporteiva

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

type Campo struct {
	Nombre string
	Tipo   string
	Texto  string
	Numero int64
	Blanco bool
}

type Registro struct {
	Tipo   string
	Campos []Campo
}

// CatalogoIVA es el catálogo BFADAT de los módulos IVA (YB25BEZD), el que usan las
// funciones sin sufijo De.
const CatalogoIVA = "iva"

func NuevoRegistro(tipo string) (Registro, error) {
	return NuevoRegistroDe(CatalogoIVA, tipo)
}

// NuevoRegistroDe crea un registro vacío del catálogo indicado con los valores por defecto
// de MI_FORMATO_ENTRADA; un numérico con valor por defecto (el EJERCICIO de R01 en el 110)
// nace con ese número en lugar de en blanco.
func NuevoRegistroDe(catalogo, tipo string) (Registro, error) {
	s, err := cargarCatalogo(catalogo)
	if err != nil {
		return Registro{}, err
	}
	def, ok := s.Registros[tipo]
	if !ok {
		return Registro{}, fmt.Errorf("tipo BFADAT %q desconocido en el catálogo %s", tipo, catalogo)
	}
	r := Registro{Tipo: tipo, Campos: make([]Campo, len(def))}
	for i, campo := range def {
		c := Campo{Nombre: campo.Nombre, Tipo: campo.Tipo, Texto: campo.Defecto, Blanco: campo.Tipo != "TXT" && campo.Defecto == ""}
		if campo.Tipo != "TXT" && campo.Defecto != "" {
			n, err := strconv.ParseInt(campo.Defecto, 10, 64)
			if err != nil {
				return Registro{}, fmt.Errorf("valor por defecto de %s.%s no numérico: %q", tipo, campo.Nombre, campo.Defecto)
			}
			c.Texto, c.Numero = "", n
		}
		r.Campos[i] = c
	}
	return r, nil
}

func (r *Registro) FijarTexto(nombre, valor string) error {
	for i := range r.Campos {
		if r.Campos[i].Nombre == nombre && r.Campos[i].Tipo == "TXT" {
			r.Campos[i].Texto = valor
			return nil
		}
	}
	return fmt.Errorf("campo de texto %q ausente en %s", nombre, r.Tipo)
}

func (r *Registro) FijarNumero(nombre string, valor int64) error {
	for i := range r.Campos {
		if r.Campos[i].Nombre == nombre && r.Campos[i].Tipo != "TXT" {
			r.Campos[i].Numero = valor
			r.Campos[i].Blanco = false
			return nil
		}
	}
	return fmt.Errorf("campo numérico %q ausente en %s", nombre, r.Tipo)
}

func (r Registro) Campo(nombre string) (Campo, bool) {
	for _, c := range r.Campos {
		if c.Nombre == nombre {
			return c, true
		}
	}
	return Campo{}, false
}

type Documento struct {
	Registros        []Registro
	TerminadoConCRLF bool
}

// ValidarDeclaracion comprueba los registros singulares de un BFADAT de IVA.
func ValidarDeclaracion(d Documento, modelo string) error {
	conteos := map[string]int{}
	for _, registro := range d.Registros {
		conteos[registro.Tipo]++
		if registro.Tipo == "R01" {
			campo, ok := registro.Campo("MODELO")
			if !ok || campo.Texto != modelo {
				return fmt.Errorf("BFADAT no corresponde al modelo %s", modelo)
			}
		}
	}
	for _, tipo := range []string{"R01", "R05", "R06"} {
		if conteos[tipo] != 1 {
			return fmt.Errorf("BFADAT requiere exactamente un registro %s; encontrados %d", tipo, conteos[tipo])
		}
	}
	if conteos["RA3"] > 1 {
		return fmt.Errorf("BFADAT contiene %d cuentas RA3", conteos["RA3"])
	}
	if _, err := d.Partidas(); err != nil {
		return err
	}
	return nil
}

func (d Documento) Importe(casilla string) (int64, bool) {
	valor, encontrado := int64(0), false
	for _, r := range d.Registros {
		if r.Tipo != "P00IM" {
			continue
		}
		partida, ok := r.Campo("PARTIDA")
		if !ok || strconv.FormatInt(partida.Numero, 10) != casilla {
			continue
		}
		if encontrado {
			return 0, false
		}
		n, ok := r.Campo("VALOR")
		if !ok || n.Blanco {
			return 0, false
		}
		signo, ok := r.Campo("SIGNO")
		if !ok || (signo.Texto != "+" && signo.Texto != "-") {
			return 0, false
		}
		valor = n.Numero
		if signo.Texto == "-" {
			valor = -valor
		}
		encontrado = true
	}
	return valor, encontrado
}

type definicionCampo struct {
	Nombre   string `json:"nombre"`
	Longitud int    `json:"longitud"`
	Tipo     string `json:"tipo"`
	Orden    int    `json:"orden"`
	Defecto  string `json:"defecto"`
}

type catalogo struct {
	Fuente    string                       `json:"fuente"`
	Registros map[string][]definicionCampo `json:"registros"`
}

type esquema struct {
	Catalogos map[string]catalogo `json:"catalogos"`
}

//go:embed esquema.json
var esquemaJSON []byte

var esquemaUnaVez sync.Once
var esquemaActual esquema
var esquemaError error

var registrosPorCatalogo = map[string]int{CatalogoIVA: 20, "110": 15}

func cargarCatalogo(nombre string) (catalogo, error) {
	esquemaUnaVez.Do(func() {
		esquemaError = json.Unmarshal(esquemaJSON, &esquemaActual)
		for c, n := range registrosPorCatalogo {
			if esquemaError == nil && len(esquemaActual.Catalogos[c].Registros) != n {
				esquemaError = fmt.Errorf("catálogo BFADAT %s incompleto", c)
			}
		}
	})
	if esquemaError != nil {
		return catalogo{}, esquemaError
	}
	c, ok := esquemaActual.Catalogos[nombre]
	if !ok {
		return catalogo{}, fmt.Errorf("catálogo BFADAT %q desconocido", nombre)
	}
	return c, nil
}

func tipoRegistro(linea []byte) string {
	if len(linea) >= 5 && bytes.Equal(linea[:3], []byte("P00")) {
		return string(linea[:5])
	}
	if len(linea) < 3 {
		return ""
	}
	return string(linea[:3])
}

func Leer(data []byte) (Documento, error) {
	return LeerDe(CatalogoIVA, data)
}

// LeerDe interpreta un BFADAT con el diseño de registros del catálogo indicado.
func LeerDe(catalogo string, data []byte) (Documento, error) {
	s, err := cargarCatalogo(catalogo)
	if err != nil {
		return Documento{}, err
	}
	if len(data) == 0 {
		return Documento{}, fmt.Errorf("BFADAT vacío")
	}
	terminado := bytes.HasSuffix(data, []byte("\r\n"))
	if terminado {
		data = data[:len(data)-2]
	}
	lineas := bytes.Split(data, []byte("\r\n"))
	d := Documento{Registros: make([]Registro, 0, len(lineas)), TerminadoConCRLF: terminado}
	for i, linea := range lineas {
		if bytes.ContainsAny(linea, "\r\n") {
			return Documento{}, fmt.Errorf("registro %d: salto de línea no CRLF", i+1)
		}
		tipo := tipoRegistro(linea)
		def, ok := s.Registros[tipo]
		if !ok {
			return Documento{}, fmt.Errorf("registro %d: tipo %q desconocido", i+1, tipo)
		}
		largo := 0
		for _, c := range def {
			largo += c.Longitud
		}
		if len(linea) != largo {
			return Documento{}, fmt.Errorf("registro %d %s: longitud %d; esperada %d", i+1, tipo, len(linea), largo)
		}
		r := Registro{Tipo: tipo, Campos: make([]Campo, 0, len(def))}
		inicio := 0
		for _, c := range def {
			trozo := linea[inicio : inicio+c.Longitud]
			campo, err := leerCampo(c, trozo)
			if err != nil {
				return Documento{}, fmt.Errorf("registro %d %s campo %s: %w", i+1, tipo, c.Nombre, err)
			}
			r.Campos = append(r.Campos, campo)
			inicio += c.Longitud
		}
		if cabecera, ok := r.Campo("TIPO_REG"); !ok || cabecera.Texto != tipo {
			return Documento{}, fmt.Errorf("registro %d: cabecera inconsistente", i+1)
		}
		d.Registros = append(d.Registros, r)
	}
	return d, nil
}

func leerCampo(def definicionCampo, raw []byte) (Campo, error) {
	c := Campo{Nombre: def.Nombre, Tipo: def.Tipo}
	switch def.Tipo {
	case "TXT":
		r := make([]rune, len(raw))
		for i, b := range raw {
			if b < 32 || (b >= 127 && b <= 159) {
				return Campo{}, fmt.Errorf("control en texto")
			}
			r[i] = rune(b)
		}
		c.Texto = strings.TrimRight(string(r), " ")
	case "NUM", "IMP":
		if bytes.Equal(raw, bytes.Repeat([]byte{' '}, len(raw))) {
			c.Blanco = true
			return c, nil
		}
		texto := string(raw)
		if def.Tipo == "IMP" && len(texto) > 0 && (texto[0] == '-' || texto[0] == '+') {
			if len(texto) == 1 || !soloDigitos(texto[1:]) {
				return Campo{}, fmt.Errorf("importe no numérico")
			}
		} else if !soloDigitos(texto) {
			return Campo{}, fmt.Errorf("número no numérico")
		}
		valor, err := strconv.ParseInt(texto, 10, 64)
		if err != nil {
			return Campo{}, err
		}
		c.Numero = valor
	default:
		return Campo{}, fmt.Errorf("tipo de dato %q desconocido", def.Tipo)
	}
	return c, nil
}

func soloDigitos(texto string) bool {
	if texto == "" {
		return false
	}
	for i := range texto {
		if texto[i] < '0' || texto[i] > '9' {
			return false
		}
	}
	return true
}

func Generar(d Documento) ([]byte, error) {
	return GenerarDe(CatalogoIVA, d)
}

// GenerarDe escribe un BFADAT con el diseño de registros del catálogo indicado.
func GenerarDe(catalogo string, d Documento) ([]byte, error) {
	s, err := cargarCatalogo(catalogo)
	if err != nil {
		return nil, err
	}
	var salida bytes.Buffer
	for i, r := range d.Registros {
		cabecera, existe := r.Campo("TIPO_REG")
		if !existe || cabecera.Texto != r.Tipo {
			return nil, fmt.Errorf("registro %d: cabecera inconsistente", i+1)
		}
		if i > 0 {
			salida.WriteString("\r\n")
		}
		def, ok := s.Registros[r.Tipo]
		if !ok || len(r.Campos) != len(def) {
			return nil, fmt.Errorf("registro %d: tipo o número de campos inválido", i+1)
		}
		for j, c := range r.Campos {
			if c.Nombre != def[j].Nombre || c.Tipo != def[j].Tipo {
				return nil, fmt.Errorf("registro %d: campo %d no sigue el esquema", i+1, j+1)
			}
			v, err := generarCampo(c, def[j])
			if err != nil {
				return nil, fmt.Errorf("registro %d %s: %w", i+1, c.Nombre, err)
			}
			salida.Write(v)
		}
	}
	if d.TerminadoConCRLF {
		salida.WriteString("\r\n")
	}
	return salida.Bytes(), nil
}

func generarCampo(c Campo, def definicionCampo) ([]byte, error) {
	if c.Tipo == "TXT" {
		b := make([]byte, 0, def.Longitud)
		for _, r := range c.Texto {
			if r < 32 || (r >= 127 && r <= 159) || r > 255 {
				return nil, fmt.Errorf("carácter no representable en ISO-8859-1")
			}
			b = append(b, byte(r))
		}
		if len(b) > def.Longitud {
			return nil, fmt.Errorf("texto supera %d bytes", def.Longitud)
		}
		return append(b, bytes.Repeat([]byte{' '}, def.Longitud-len(b))...), nil
	}
	if c.Blanco {
		return bytes.Repeat([]byte{' '}, def.Longitud), nil
	}
	if c.Tipo == "NUM" && c.Numero < 0 {
		return nil, fmt.Errorf("número negativo sin campo de signo")
	}
	valor := strconv.FormatInt(c.Numero, 10)
	if strings.HasPrefix(valor, "-") || strings.HasPrefix(valor, "+") {
		if c.Tipo != "IMP" || len(valor) > def.Longitud {
			return nil, fmt.Errorf("importe no representable")
		}
		return []byte(valor[:1] + strings.Repeat("0", def.Longitud-len(valor)) + valor[1:]), nil
	}
	if len(valor) > def.Longitud {
		return nil, fmt.Errorf("número supera %d dígitos", def.Longitud)
	}
	return []byte(strings.Repeat("0", def.Longitud-len(valor)) + valor), nil
}
