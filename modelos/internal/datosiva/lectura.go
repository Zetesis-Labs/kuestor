package datosiva

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/formatobila"
)

type Lectura struct {
	Declaraciones []Datos
	Campos        []map[string]string
	XML           []byte
	Original      []byte
}

// TamanoMaximo es el tope de formatobila.LeerEnvio para el ZIP o XML y su entrada descomprimida.
const TamanoMaximo = formatobila.TamanoMaximo

// LeerPresentacion recupera los datos fiscales y conserva íntegro el XML o ZIP original.
// Comprueba la huella sobre los bytes crudos antes de construir el árbol XML.
func LeerPresentacion(contenido []byte, modelo string) (Lectura, error) {
	envio, err := formatobila.LeerEnvio(contenido)
	if err != nil {
		return Lectura{}, err
	}
	comunes := envio.Comunes
	if comunes["MOD"] != modelo {
		return Lectura{}, fmt.Errorf("XML BILA: modelo %s distinto de %s", comunes["MOD"], modelo)
	}
	if comunes["VERSION"] != "510101" {
		return Lectura{}, fmt.Errorf("XML BILA: versión de formato no admitida %q", comunes["VERSION"])
	}
	e, err := esquemaModelo(modelo)
	if err != nil {
		return Lectura{}, err
	}
	resultado := Lectura{XML: envio.XML, Original: envio.Original}
	for i, declaracion := range envio.Declaraciones {
		rp, err := declaracion.Unico("RP")
		if err != nil {
			return Lectura{}, err
		}
		campos, err := rp.Campos()
		if err != nil {
			return Lectura{}, err
		}
		camposHost, err := leerHostPrincipal(envio.Host[i], e)
		if err != nil {
			return Lectura{}, err
		}
		datos, err := datosLeidos(modelo, comunes, campos, e)
		if err != nil {
			return Lectura{}, fmt.Errorf("declarante %d: %w", i+1, err)
		}
		if camposHost["Declarante.NIF"] != datos.NIF || camposHost["Declarante.NOMBRE"] != datos.Nombre {
			return Lectura{}, fmt.Errorf("XML BILA: identidad distinta entre HOST y RP")
		}
		datos.CodigoPostal = camposHost["Declarante.COD_POS"]
		datos.TipoActividad = camposHost["Declarante.ACT_CL"]
		partidaProrrata := "103"
		if modelo == "390" {
			partidaProrrata = "195"
		}
		if texto := datos.Detalle["Declaracion.POR_PRORR_IMP"]; texto != "" {
			n, err := strconv.ParseInt(texto, 10, 64)
			if err != nil || n < 0 || n > 100 {
				return Lectura{}, fmt.Errorf("porcentaje de impresión inválido %q", texto)
			}
			datos.Porcentajes[partidaProrrata] = n * 1000
		}
		valoresRP, err := valores(datos, Contexto{Fecha: "01/01/2000"}, e)
		if err != nil {
			return Lectura{}, err
		}
		hostEsperado, err := registrosHost(datos, e, valoresRP)
		if err != nil {
			return Lectura{}, err
		}
		camposRP := map[string]bool{"Otros.PDF_RESULTADO": true, "Otros.AUT_COMPL": true, "DEC_" + modelo + ".RDO_PDF": true, "DEC_" + modelo + ".SIGNO_RDO_PDF": true, "DEC_" + modelo + ".NUM_REG_03": true}
		for _, campo := range e.XML {
			if campo.Registro == "RP" {
				camposRP[campo.Objeto+"."+campo.Propiedad] = true
			}
		}
		for _, campo := range e.Host {
			clave := campo.Objeto + "." + campo.Propiedad
			if campo.Objeto == "" || campo.Registro != "PDFIVA" || !camposRP[clave] {
				continue
			}
			esperado, err := hostCampo(campo, valoresRP)
			if err != nil {
				return Lectura{}, err
			}
			if strings.TrimSpace(esperado) != camposHost[clave] {
				return Lectura{}, fmt.Errorf("XML BILA: campo HOST %s distinto de RP", clave)
			}
		}
		if len(envio.Host[i].Hijos) != len(hostEsperado) {
			return Lectura{}, fmt.Errorf("XML BILA: cantidad de partidas HOST distinta de RP")
		}
		for j := 1; j < len(hostEsperado); j++ {
			registro := envio.Host[i].Hijos[j]
			if registro.XMLName.Local != "SUBREG" || registro.Atributo("ORDEN") != strconv.Itoa(j+1) || registro.Texto != hostEsperado[j] {
				return Lectura{}, fmt.Errorf("XML BILA: partida HOST %d distinta de RP", j)
			}
		}
		for k, v := range camposHost {
			if _, ok := datos.Detalle[k]; !ok {
				datos.Detalle[k] = v
			}
		}
		resultado.Declaraciones = append(resultado.Declaraciones, datos)
		resultado.Campos = append(resultado.Campos, campos)
	}
	return resultado, nil
}

func datosLeidos(modelo string, comunes, campos map[string]string, e esquema) (Datos, error) {
	ejercicio, err := strconv.Atoi(comunes["EJER"])
	if err != nil {
		return Datos{}, err
	}
	periodo, err := periodoLeido(comunes["PERIODO"])
	if err != nil {
		return Datos{}, err
	}
	d := Datos{Modelo: modelo, Ejercicio: ejercicio, Periodo: periodo, Importes: map[string]int64{}, Porcentajes: map[string]int64{}, Marcas: map[string]bool{}, Textos: map[string]string{}, Detalle: map[string]string{}}
	objetos := map[string]objeto{}
	for _, o := range e.Objetos {
		if o.Partida != 0 {
			objetos[o.Objeto+"."+o.Campo] = o
		}
	}
	for _, f := range e.XML {
		if f.Registro != "RP" {
			continue
		}
		valor, ok := campos[f.Nombre]
		if !ok || valor == "" {
			continue
		}
		clave := f.Objeto + "." + f.Propiedad
		if o, ok := objetos[clave]; ok {
			k := codigo(modelo, o.Partida)
			switch o.Tipo {
			case "IMPORTE":
				n, err := numeroLeido(valor, 100)
				if err != nil {
					return d, fmt.Errorf("%s: %w", f.Nombre, err)
				}
				d.Importes[k] = n
			case "PORCENTAJE":
				n, err := numeroLeido(valor, 1000)
				if err != nil {
					return d, fmt.Errorf("%s: %w", f.Nombre, err)
				}
				d.Porcentajes[k] = n
			case "LOGICO":
				if valor != "X" && valor != "S" {
					return d, fmt.Errorf("marca desconocida %s=%q", f.Nombre, valor)
				}
				d.Marcas[strconv.Itoa(o.Partida)] = true
			case "TEXTO":
				d.Textos[k] = valor
			default:
				return d, fmt.Errorf("tipo de partida XML no reconocido %s", o.Tipo)
			}
		} else {
			if f.Tipo == "CUR" || f.Tipo == "IMP" || strings.HasPrefix(f.Tipo, "POR") {
				if _, err := numeroLeido(valor, 1000000); err != nil {
					return d, fmt.Errorf("%s: %w", f.Nombre, err)
				}
				valor = strings.ReplaceAll(strings.ReplaceAll(valor, ".", ""), ",", ".")
			}
			d.Detalle[clave] = valor
		}
	}
	d.NIF = d.Detalle["Declarante.NIF"]
	d.Nombre = d.Detalle["Declarante.NOMBRE"]
	d.Correo = d.Detalle["Declarante.EMAIL"]
	d.Telefono = d.Detalle["Declarante.TFNO"]
	d.CodigoPostal = d.Detalle["Declarante.COD_POS"]
	d.TipoActividad = d.Detalle["Declarante.ACT_CL"]
	d.DescripcionActividad = d.Detalle["Declarante.ACT_DES"]
	d.Epigrafe = d.Detalle["Declarante.ACT_EPI"]
	if d.Epigrafe == "" {
		d.Epigrafe = d.Detalle["Declarante.AP_EPIG"]
	}
	for i := 1; i <= 6; i++ {
		d.IBAN += d.Detalle[fmt.Sprintf("Declarante.CODIBAN%d", i)]
	}
	if d.NIF == "" || d.Nombre == "" {
		return d, fmt.Errorf("XML BILA sin identidad de declarante")
	}
	return d, nil
}

var patronNumeroXML = regexp.MustCompile(`^[+-]?(?:[0-9]{1,3}(?:\.[0-9]{3})*|[0-9]+)(?:,[0-9]+)?$`)

func numeroLeido(s string, factor int64) (int64, error) {
	if len(s) > 32 || !patronNumeroXML.MatchString(s) {
		return 0, fmt.Errorf("número XML no válido: %q", s)
	}
	normal := strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	n, ok := new(big.Rat).SetString(normal)
	if !ok {
		return 0, fmt.Errorf("número inválido %q", s)
	}
	n.Mul(n, new(big.Rat).SetInt64(factor))
	if !n.IsInt() || !n.Num().IsInt64() {
		return 0, fmt.Errorf("número fuera de precisión o rango: %q", s)
	}
	return n.Num().Int64(), nil
}
func periodoLeido(s string) (string, error) {
	if s == "0" {
		return "0A", nil
	}
	if len(s) == 1 && s[0] >= '1' && s[0] <= '3' {
		return s + "T", nil
	}
	if len(s) == 1 {
		if i := strings.IndexByte("EFMBYJUGSOND", s[0]); i >= 0 {
			return strconv.Itoa(i+1) + "M", nil
		}
	}
	return "", fmt.Errorf("período BILA desconocido %q", s)
}

func leerHostPrincipal(reg formatobila.Nodo, e esquema) (map[string]string, error) {
	if reg.XMLName.Local != "REG" || len(reg.Hijos) == 0 {
		return nil, fmt.Errorf("XML BILA: falta registro HOST")
	}
	principal := reg.Hijos[0]
	if principal.XMLName.Local != "SUBREG" || principal.Atributo("ORDEN") != "1" {
		return nil, fmt.Errorf("XML BILA: orden HOST inválido")
	}
	return formatobila.LeerHost(principal.Texto, e.Host, "PDFIVA")
}
