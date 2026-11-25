package modelo303

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

type DocumentoSede struct {
	Ejercicio            int
	Periodo              string
	Declarante           Declarante
	Actividad            ActividadSede
	FraccionamientoDesde string
	FraccionamientoHasta string
	Partidas             []PartidaSede
	TerminaCRLF          bool
}

type ActividadSede struct {
	Epigrafe    string
	Descripcion string
}

type PartidaSede struct {
	Tipo                string
	Codigo              string
	Marca               string
	Importe             Centimos
	Signo               string
	PorcentajeMilesimas int64
	Texto               string
}

func decodificarSede(b []byte) string {
	s, _ := charmap.ISO8859_1.NewDecoder().String(string(b))
	return s
}
func campoSede(s string, n int) ([]byte, error) {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return nil, fmt.Errorf("carácter de control U+%04X en campo de Sede", r)
		}
	}
	b, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(s))
	if err != nil {
		return nil, fmt.Errorf("texto no representable en ISO-8859-1: %w", err)
	}
	if len(b) > n {
		return nil, fmt.Errorf("texto de %d bytes excede %d", len(b), n)
	}
	return append(b, bytes.Repeat([]byte{' '}, n-len(b))...), nil
}
func digitosSede(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
func numeroSede(b []byte) (int64, error) {
	if !digitosSede(b) {
		return 0, fmt.Errorf("número inválido %q", b)
	}
	return strconv.ParseInt(string(b), 10, 64)
}
func fechaSede(s string) bool { return s == "" || (len(s) == 8 && digitosSede([]byte(s))) }
func periodoSede(s string) bool {
	if len(s) == 1 && strings.Contains("EFMBYJUGSOND123", s) {
		return true
	}
	if s == "1T" || s == "2T" || s == "3T" || s == "01T" || s == "02T" || s == "03T" {
		return true
	}
	if !strings.HasSuffix(s, "M") {
		return false
	}
	mes := strings.TrimSuffix(s, "M")
	if !digitosSede([]byte(mes)) || len(mes) > 2 {
		return false
	}
	n, err := strconv.Atoi(mes)
	return err == nil && n >= 1 && n <= 12
}

// LeerSede interpreta el diseño v1 de importación 303 sin presentar la declaración.
func LeerSede(contenido []byte) (DocumentoSede, error) {
	var d DocumentoSede
	for _, b := range contenido {
		if b < 0x20 && b != '\r' && b != '\n' || b == 0x7f {
			return d, fmt.Errorf("carácter de control 0x%02X en TXT de Sede", b)
		}
	}
	resto := bytes.ReplaceAll(contenido, []byte("\r\n"), nil)
	if len(contenido) == 0 || bytes.ContainsAny(resto, "\r\n") {
		return d, fmt.Errorf("TXT de Sede requiere registros CRLF")
	}
	d.TerminaCRLF = bytes.HasSuffix(contenido, []byte("\r\n"))
	if d.TerminaCRLF {
		contenido = contenido[:len(contenido)-2]
	}
	lineas := bytes.Split(contenido, []byte("\r\n"))
	if len(lineas) < 3 {
		return d, fmt.Errorf("faltan R01/R05/R06")
	}
	a := lineas[0]
	if len(a) != 83 || string(a[:6]) != "R01303" || !digitosSede(a[6:10]) || !bytes.Equal(a[35:67], bytes.Repeat([]byte{' '}, 32)) {
		return d, fmt.Errorf("R01 inválido")
	}
	e, _ := numeroSede(a[6:10])
	d.Ejercicio = int(e)
	d.Periodo = strings.TrimSpace(decodificarSede(a[10:35]))
	if !periodoSede(d.Periodo) {
		return d, fmt.Errorf("período inválido: %s", d.Periodo)
	}
	d.FraccionamientoDesde = strings.TrimSpace(string(a[67:75]))
	d.FraccionamientoHasta = strings.TrimSpace(string(a[75:83]))
	if !fechaSede(d.FraccionamientoDesde) || !fechaSede(d.FraccionamientoHasta) {
		return d, fmt.Errorf("fecha de fraccionamiento inválida")
	}
	a = lineas[1]
	if len(a) != 246 || string(a[:3]) != "R05" || !bytes.Equal(a[52:], bytes.Repeat([]byte{' '}, 194)) {
		return d, fmt.Errorf("R05 inválido")
	}
	d.Declarante = Declarante{NIF: strings.TrimSpace(decodificarSede(a[3:12])), Nombre: strings.TrimRight(decodificarSede(a[12:52]), " ")}
	if d.Declarante.NIF == "" || d.Declarante.Nombre == "" {
		return d, fmt.Errorf("R05 sin identidad")
	}
	a = lineas[2]
	if len(a) != 36 || string(a[:4]) != "R06 " {
		return d, fmt.Errorf("R06 inválido")
	}
	d.Actividad = ActividadSede{Epigrafe: strings.TrimRight(decodificarSede(a[4:11]), " "), Descripcion: strings.TrimRight(decodificarSede(a[11:36]), " ")}
	for i, a := range lineas[3:] {
		p, err := leerPartidaSede(a)
		if err != nil {
			return d, fmt.Errorf("registro %d: %w", i+4, err)
		}
		d.Partidas = append(d.Partidas, p)
	}
	return d, nil
}

func leerPartidaSede(a []byte) (PartidaSede, error) {
	var p PartidaSede
	if len(a) < 10 || string(a[:3]) != "P00" || !digitosSede(a[5:9]) {
		return p, fmt.Errorf("P00 inválido")
	}
	p.Tipo = string(a[3:5])
	p.Codigo = string(a[5:9])
	switch p.Tipo {
	case "MR":
		if len(a) != 10 || a[9] != 'X' && a[9] != 'S' {
			return p, fmt.Errorf("marca inválida")
		}
		p.Marca = string(a[9])
	case "IM":
		if len(a) != 25 || a[9] != '+' && a[9] != '-' && a[9] != ' ' {
			return p, fmt.Errorf("importe o signo inválido")
		}
		n, err := numeroSede(a[10:25])
		if err != nil {
			return p, err
		}
		if a[9] == '-' {
			n = -n
		}
		p.Importe = Centimos(n)
		p.Signo = string(a[9])
	case "P2":
		if len(a) != 15 || a[12] != '.' {
			return p, fmt.Errorf("porcentaje inválido")
		}
		n, err := numeroSede(append(append([]byte{}, a[9:12]...), a[13:15]...))
		if err != nil {
			return p, err
		}
		p.PorcentajeMilesimas = n * 10
	default:
		return p, fmt.Errorf("tipo de partida desconocido %q", p.Tipo)
	}
	return p, nil
}

// GenerarSede genera el TXT v1 de importación 303 con registros CRLF.
func GenerarSede(d DocumentoSede) ([]byte, error) {
	if d.Ejercicio < 0 || d.Ejercicio > 9999 || !periodoSede(d.Periodo) || !fechaSede(d.FraccionamientoDesde) || !fechaSede(d.FraccionamientoHasta) {
		return nil, fmt.Errorf("cabecera inválida")
	}
	nif, err := campoSede(d.Declarante.NIF, 9)
	if err != nil || d.Declarante.NIF == "" {
		return nil, fmt.Errorf("NIF inválido: %v", err)
	}
	nombre, err := campoSede(d.Declarante.Nombre, 40)
	if err != nil || d.Declarante.Nombre == "" {
		return nil, fmt.Errorf("nombre inválido: %v", err)
	}
	epi, err := campoSede(d.Actividad.Epigrafe, 7)
	if err != nil {
		return nil, err
	}
	act, err := campoSede(d.Actividad.Descripcion, 25)
	if err != nil {
		return nil, err
	}
	per, _ := campoSede(d.Periodo, 25)
	desde, _ := campoSede(d.FraccionamientoDesde, 8)
	hasta, _ := campoSede(d.FraccionamientoHasta, 8)
	var out bytes.Buffer
	fmt.Fprintf(&out, "R01303%04d", d.Ejercicio)
	out.Write(per)
	out.Write(bytes.Repeat([]byte{' '}, 32))
	out.Write(desde)
	out.Write(hasta)
	out.WriteString("\r\n")
	out.WriteString("R05")
	out.Write(nif)
	out.Write(nombre)
	out.Write(bytes.Repeat([]byte{' '}, 194))
	out.WriteString("\r\n")
	out.WriteString("R06 ")
	out.Write(epi)
	out.Write(act)
	out.WriteString("\r\n")
	for _, p := range d.Partidas {
		b, err := generarPartidaSede(p)
		if err != nil {
			return nil, err
		}
		out.Write(b)
		out.WriteString("\r\n")
	}
	resultado := out.Bytes()
	if !d.TerminaCRLF {
		resultado = resultado[:len(resultado)-2]
	}
	return resultado, nil
}

func generarPartidaSede(p PartidaSede) ([]byte, error) {
	if len(p.Codigo) != 4 || !digitosSede([]byte(p.Codigo)) {
		return nil, fmt.Errorf("código de partida inválido %q", p.Codigo)
	}
	pref := "P00" + p.Tipo + p.Codigo
	switch p.Tipo {
	case "MR":
		if p.Marca != "X" && p.Marca != "S" {
			return nil, fmt.Errorf("marca inválida")
		}
		return []byte(pref + p.Marca), nil
	case "IM":
		n := int64(p.Importe)
		if p.Signo != "" && p.Signo != "+" && p.Signo != "-" && p.Signo != " " {
			return nil, fmt.Errorf("signo inválido")
		}
		if n < 0 && p.Signo != "" && p.Signo != "-" || n > 0 && p.Signo == "-" {
			return nil, fmt.Errorf("signo e importe incompatibles")
		}
		signo := "+"
		if n < 0 {
			signo = "-"
			if n == -1<<63 {
				return nil, fmt.Errorf("importe fuera de rango")
			}
			n = -n
		}
		if n > 999999999999999 {
			return nil, fmt.Errorf("importe fuera de 15 dígitos")
		}
		if p.Signo == " " || p.Signo == "-" && n == 0 {
			signo = p.Signo
		}
		return []byte(fmt.Sprintf("%s%s%015d", pref, signo, n)), nil
	case "P2":
		if p.PorcentajeMilesimas < 0 || p.PorcentajeMilesimas > 999990 || p.PorcentajeMilesimas%10 != 0 {
			return nil, fmt.Errorf("porcentaje P2 inválido")
		}
		n := p.PorcentajeMilesimas / 10
		return []byte(fmt.Sprintf("%s%03d.%02d", pref, n/100, n%100)), nil
	default:
		return nil, fmt.Errorf("tipo de partida desconocido %q", p.Tipo)
	}
}
