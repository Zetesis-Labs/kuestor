package soporteiva

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Actividad struct {
	Tipo        string
	Epigrafe    string
	Descripcion string
}

type Factura struct {
	Tipo   string
	Serie  string
	Inicio int64
	Fin    int64
}

type Prorrata struct {
	CNAE       string
	Actividad  string
	Tipo       string
	Total      int64
	ConDerecho int64
	Porcentaje int64
}

type Datos struct {
	Modelo, Periodo, Idioma string
	Ejercicio               int
	NIF, Nombre             string
	CodigoPostal            string
	Telefono, Correo        string
	Actividad               Actividad
	Importes                map[string]int64
	Porcentajes             map[string]int64
	Marcas                  map[string]bool
	Textos                  map[string]string
	CuentaIBAN              string
	FraccionDesde           string
	FraccionHasta           string
	Facturas                []Factura
	Prorratas               []Prorrata
}

// DesdeDatos construye los registros BFADAT de una declaración. Como el módulo Java,
// un código postal vacío se escribe como 00000 en R05 en lugar de rechazarse.
func DesdeDatos(d Datos) (Documento, error) {
	periodo, err := CodigoPeriodo(d.Modelo, d.Periodo)
	if err != nil {
		return Documento{}, err
	}
	if d.Idioma != "C" && d.Idioma != "E" {
		return Documento{}, fmt.Errorf("idioma BFADAT %q no admitido", d.Idioma)
	}
	res := Documento{}
	add := func(tipo string, textos map[string]string, numeros map[string]int64) error {
		r, err := NuevoRegistro(tipo)
		if err != nil {
			return err
		}
		for nombre, valor := range textos {
			if err := r.FijarTexto(nombre, valor); err != nil {
				return err
			}
		}
		for nombre, valor := range numeros {
			if err := r.FijarNumero(nombre, valor); err != nil {
				return err
			}
		}
		res.Registros = append(res.Registros, r)
		return nil
	}
	if err := add("R01", map[string]string{"PERIODO": periodo, "IDIOMA": d.Idioma, "FRAC_DESDE": d.FraccionDesde, "FRAC_HASTA": d.FraccionHasta, "MODELO": d.Modelo}, map[string]int64{"EJERCICIO": int64(d.Ejercicio)}); err != nil {
		return Documento{}, err
	}
	if d.CuentaIBAN != "" {
		if len(d.CuentaIBAN) != 24 || !soloDigitos(d.CuentaIBAN[2:]) {
			return Documento{}, fmt.Errorf("IBAN BFADAT requiere país y 22 dígitos")
		}
		texto := map[string]string{"IBAN_PAIS": d.CuentaIBAN[:2]}
		numeros := map[string]int64{}
		anchos := []int{2, 4, 4, 4, 4, 4}
		pos := 2
		for i, ancho := range anchos {
			n, err := strconv.ParseInt(d.CuentaIBAN[pos:pos+ancho], 10, 64)
			if err != nil {
				return Documento{}, err
			}
			numeros[fmt.Sprintf("CODIBAN_%d", i+1)] = n
			pos += ancho
		}
		if err := add("RA3", texto, numeros); err != nil {
			return Documento{}, err
		}
	}
	if err := add("R04", nil, nil); err != nil {
		return Documento{}, err
	}
	cp := d.CodigoPostal
	if cp == "" {
		cp = "00000"
	}
	if err := add("R05", map[string]string{"NIF": d.NIF, "NOMBRE": d.Nombre, "TELEFONO": d.Telefono, "EMAIL": d.Correo, "CP": cp, "PRO_DES": "BIZKAIA"}, nil); err != nil {
		return Documento{}, err
	}
	if err := add("R06", map[string]string{"TIPO_ACT": d.Actividad.Tipo, "ACT_EPI": d.Actividad.Epigrafe, "ACT_DES": d.Actividad.Descripcion}, nil); err != nil {
		return Documento{}, err
	}
	tx, mr := map[string]bool{}, map[string]bool{}
	if d.Modelo == "303" {
		for _, codigo := range []string{"1", "2", "101", "102"} {
			tx[codigo] = d.Marcas[codigo]
		}
	} else {
		for _, codigo := range []string{"2", "80", "193", "194", "9994"} {
			tx[codigo] = d.Marcas[codigo]
		}
	}
	for codigo, valor := range d.Marcas {
		if _, usaTexto := tx[codigo]; !usaTexto && valor {
			mr[codigo] = true
		}
	}
	type partida struct {
		codigo int
		tipo   string
		texto  string
		numero int64
	}
	var partidas []partida
	for codigo, valor := range d.Importes {
		if valor != 0 {
			n, err := strconv.Atoi(codigo)
			if err != nil {
				return Documento{}, err
			}
			partidas = append(partidas, partida{codigo: n, tipo: "P00IM", numero: valor})
		}
	}
	for codigo, valor := range d.Porcentajes {
		if valor != 0 {
			n, err := strconv.Atoi(codigo)
			if err != nil {
				return Documento{}, err
			}
			partidas = append(partidas, partida{codigo: n, tipo: "P00P3", numero: valor})
		}
	}
	for codigo, valor := range tx {
		n, err := strconv.Atoi(codigo)
		if err != nil {
			return Documento{}, err
		}
		texto := "N"
		if valor {
			texto = "S"
		}
		partidas = append(partidas, partida{codigo: n, tipo: "P00TX", texto: texto})
	}
	for codigo := range mr {
		n, err := strconv.Atoi(codigo)
		if err != nil {
			return Documento{}, err
		}
		partidas = append(partidas, partida{codigo: n, tipo: "P00MR", texto: "X"})
	}
	for codigo, valor := range d.Textos {
		if valor != "" {
			n, err := strconv.Atoi(codigo)
			if err != nil {
				return Documento{}, err
			}
			partidas = append(partidas, partida{codigo: n, tipo: "P00TX", texto: valor})
		}
	}
	sort.Slice(partidas, func(i, j int) bool {
		if partidas[i].codigo != partidas[j].codigo {
			return partidas[i].codigo < partidas[j].codigo
		}
		return partidas[i].tipo < partidas[j].tipo
	})
	for _, p := range partidas {
		codigo := map[string]int64{"PARTIDA": int64(p.codigo)}
		texto := map[string]string{}
		switch p.tipo {
		case "P00IM":
			signo := "+"
			valor := p.numero
			if valor < 0 {
				if valor == -1<<63 {
					return Documento{}, fmt.Errorf("importe mínimo no representable")
				}
				signo, valor = "-", -valor
			}
			texto["SIGNO"] = signo
			codigo["VALOR"] = valor
		case "P00P3":
			if p.numero < 0 || p.numero > 999999 {
				return Documento{}, fmt.Errorf("porcentaje %d fuera de P00P3", p.numero)
			}
			codigo["PENTERA"], codigo["PDECIMAL"] = p.numero/1000, p.numero%1000
		case "P00TX":
			texto["DESC_PARTIDA"] = p.texto
		case "P00MR":
			texto["MARCA"] = p.texto
		}
		if err := add(p.tipo, texto, codigo); err != nil {
			return Documento{}, err
		}
	}
	for _, f := range d.Facturas {
		if f.Tipo != "E" && f.Tipo != "R" {
			return Documento{}, fmt.Errorf("tipo F01 %q desconocido", f.Tipo)
		}
		if err := add("F01", map[string]string{"TIPO_FAC": f.Tipo, "SERIE": f.Serie}, map[string]int64{"INICIO": f.Inicio, "FIN": f.Fin}); err != nil {
			return Documento{}, err
		}
	}
	for _, p := range d.Prorratas {
		if err := add("T01", map[string]string{"CNAE": p.CNAE, "TIPO": p.Tipo, "OBS": p.Actividad}, map[string]int64{"TOT_OPER": p.Total, "DER_DED": p.ConDerecho, "PORC": p.Porcentaje}); err != nil {
			return Documento{}, err
		}
	}
	return res, nil
}

func (d Documento) RegistroCuenta() (string, bool, error) {
	var cuenta string
	for _, r := range d.Registros {
		if r.Tipo != "RA3" {
			continue
		}
		if cuenta != "" {
			return "", false, fmt.Errorf("múltiples cuentas RA3")
		}
		pais, _ := r.Campo("IBAN_PAIS")
		var b strings.Builder
		b.WriteString(pais.Texto)
		for i, ancho := range []int{2, 4, 4, 4, 4, 4} {
			campo, _ := r.Campo(fmt.Sprintf("CODIBAN_%d", i+1))
			if campo.Blanco {
				return "", false, fmt.Errorf("RA3 incompleto")
			}
			b.WriteString(fmt.Sprintf("%0*d", ancho, campo.Numero))
		}
		cuenta = b.String()
	}
	return cuenta, cuenta != "", nil
}
