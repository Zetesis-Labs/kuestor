package modelo390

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
	Facturas             []FacturaSede
	Prorratas            []ProrrataSede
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

type FacturaSede struct {
	Tipo   string
	Serie  string
	Inicio int64
	Fin    int64
}

type ProrrataSede struct {
	CNAE       string
	Total      Centimos
	ConDerecho Centimos
	Tipo       string
	Porcentaje int64
	Actividad  string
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
func fechaSede(s string) bool   { return s == "" || (len(s) == 8 && digitosSede([]byte(s))) }
func periodoSede(s string) bool { return s == "0" || s == "0A" }

// LeerSede interpreta el diseño v1 de importación 390 sin presentar la declaración.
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
	if len(a) != 83 || string(a[:6]) != "R01390" || !digitosSede(a[6:10]) || !bytes.Equal(a[35:67], bytes.Repeat([]byte{' '}, 32)) {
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
	fase := 0
	for i, a := range lineas[3:] {
		if len(a) < 3 {
			return d, fmt.Errorf("registro %d truncado", i+4)
		}
		switch string(a[:3]) {
		case "P00":
			if fase > 0 {
				return d, fmt.Errorf("P00 fuera de orden en registro %d", i+4)
			}
			p, err := leerPartidaSede(a)
			if err != nil {
				return d, fmt.Errorf("registro %d: %w", i+4, err)
			}
			d.Partidas = append(d.Partidas, p)
		case "F01":
			if fase > 1 {
				return d, fmt.Errorf("F01 fuera de orden en registro %d", i+4)
			}
			fase = 1
			f, err := leerFacturaSede(a)
			if err != nil {
				return d, fmt.Errorf("registro %d: %w", i+4, err)
			}
			d.Facturas = append(d.Facturas, f)
		case "T01":
			fase = 2
			p, err := leerProrrataSede(a)
			if err != nil {
				return d, fmt.Errorf("registro %d: %w", i+4, err)
			}
			d.Prorratas = append(d.Prorratas, p)
		default:
			return d, fmt.Errorf("registro %d desconocido: %q", i+4, a[:3])
		}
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
	case "P3":
		if len(a) != 16 || a[12] != '.' {
			return p, fmt.Errorf("porcentaje P3 inválido")
		}
		n, err := numeroSede(append(append([]byte{}, a[9:12]...), a[13:16]...))
		if err != nil {
			return p, err
		}
		p.PorcentajeMilesimas = n
	case "TX":
		if len(a) != 49 {
			return p, fmt.Errorf("texto de partida inválido")
		}
		p.Texto = strings.TrimRight(decodificarSede(a[9:49]), " ")
	default:
		return p, fmt.Errorf("tipo de partida desconocido %q", p.Tipo)
	}
	return p, nil
}

func leerFacturaSede(a []byte) (FacturaSede, error) {
	var f FacturaSede
	if len(a) != 30 || string(a[:3]) != "F01" || (a[3] != 'E' && a[3] != 'R') {
		return f, fmt.Errorf("F01 inválido")
	}
	inicio, err := numeroSede(a[12:21])
	if err != nil {
		return f, err
	}
	fin, err := numeroSede(a[21:30])
	if err != nil {
		return f, err
	}
	f = FacturaSede{Tipo: string(a[3]), Serie: strings.TrimRight(decodificarSede(a[4:12]), " "), Inicio: inicio, Fin: fin}
	return f, nil
}

func leerProrrataSede(a []byte) (ProrrataSede, error) {
	var p ProrrataSede
	if len(a) != 74 || string(a[:3]) != "T01" || (a[40] != 'G' && a[40] != 'E') {
		return p, fmt.Errorf("T01 inválido")
	}
	total, err := numeroSede(a[10:25])
	if err != nil {
		return p, err
	}
	derecho, err := numeroSede(a[25:40])
	if err != nil {
		return p, err
	}
	porcentaje, err := numeroSede(a[41:44])
	if err != nil {
		return p, err
	}
	p = ProrrataSede{CNAE: strings.TrimRight(decodificarSede(a[3:10]), " "), Total: Centimos(total), ConDerecho: Centimos(derecho), Tipo: string(a[40]), Porcentaje: porcentaje, Actividad: strings.TrimRight(decodificarSede(a[44:74]), " ")}
	return p, nil
}

// GenerarSede genera el TXT v1 de importación 390 con registros CRLF.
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
	fmt.Fprintf(&out, "R01390%04d", d.Ejercicio)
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
	for _, f := range d.Facturas {
		b, err := generarFacturaSede(f)
		if err != nil {
			return nil, err
		}
		out.Write(b)
		out.WriteString("\r\n")
	}
	for _, p := range d.Prorratas {
		b, err := generarProrrataSede(p)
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
	case "P3":
		if p.PorcentajeMilesimas < 0 || p.PorcentajeMilesimas > 999999 {
			return nil, fmt.Errorf("porcentaje P3 inválido")
		}
		n := p.PorcentajeMilesimas
		return []byte(fmt.Sprintf("%s%03d.%03d", pref, n/1000, n%1000)), nil
	case "TX":
		texto, err := campoSede(p.Texto, 40)
		if err != nil {
			return nil, err
		}
		return append([]byte(pref), texto...), nil
	default:
		return nil, fmt.Errorf("tipo de partida desconocido %q", p.Tipo)
	}
}

func generarFacturaSede(f FacturaSede) ([]byte, error) {
	if f.Tipo != "E" && f.Tipo != "R" || f.Inicio < 0 || f.Inicio > 999999999 || f.Fin < 0 || f.Fin > 999999999 {
		return nil, fmt.Errorf("F01 inválido")
	}
	serie, err := campoSede(f.Serie, 8)
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("F01%s%s%09d%09d", f.Tipo, serie, f.Inicio, f.Fin)), nil
}

func generarProrrataSede(p ProrrataSede) ([]byte, error) {
	if p.Tipo != "G" && p.Tipo != "E" || p.Total < 0 || p.Total > 999999999999999 || p.ConDerecho < 0 || p.ConDerecho > 999999999999999 || p.Porcentaje < 0 || p.Porcentaje > 999 {
		return nil, fmt.Errorf("T01 inválido")
	}
	cnae, err := campoSede(p.CNAE, 7)
	if err != nil {
		return nil, err
	}
	actividad, err := campoSede(p.Actividad, 30)
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("T01%s%015d%015d%s%03d%s", cnae, p.Total, p.ConDerecho, p.Tipo, p.Porcentaje, actividad)), nil
}
