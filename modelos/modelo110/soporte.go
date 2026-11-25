package modelo110

import (
	"fmt"
	"strconv"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/soporteiva"
)

const catalogoSoporte = "110"

// GenerarSoporte escribe el fichero de datos BFADAT que el programa de ayuda entrega al
// módulo de impresión: R01, R02, RA3 si hay cuenta, R04, R05 y una línea por partida con
// valor, en ISO-8859-1 con CRLF. La declaración debe estar preparada.
func GenerarSoporte(d Declaracion, p Presentacion) ([]byte, error) {
	if inc := Validar(d); len(inc) != 0 {
		return nil, fmt.Errorf("declaración inválida: %v", inc)
	}
	if !idiomaValido(p.Idioma) {
		return nil, fmt.Errorf("idioma %q no admitido", p.Idioma)
	}
	doc := soporteiva.Documento{}
	add := func(tipo string, textos map[string]string, numeros map[string]int64) error {
		r, err := soporteiva.NuevoRegistroDe(catalogoSoporte, tipo)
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
		doc.Registros = append(doc.Registros, r)
		return nil
	}
	marca := func(b bool) string {
		if b {
			return "S"
		}
		return ""
	}
	if err := add("R01", map[string]string{"MODELO": d.Modelo(), "PERIODO": d.Periodo, "IDIOMA": p.Idioma, "LOCALIDAD": p.Localidad, "DIA": p.Dia, "MES": p.Mes, "ANYO": p.Anyo}, map[string]int64{"EJERCICIO": int64(d.Ejercicio)}); err != nil {
		return nil, err
	}
	if err := add("R02", map[string]string{"COMPLEM": marca(d.Complementaria), "APLAZAM": marca(d.Aplazamiento), "DEUDA": marca(d.ReconocimientoDeuda)}, nil); err != nil {
		return nil, err
	}
	if d.CuentaIBAN != "" {
		cuenta, err := camposCuenta(d.CuentaIBAN)
		if err != nil {
			return nil, err
		}
		numeros := map[string]int64{}
		for nombre, clave := range map[string]string{"IBAN_DC": "Declaracion.IBAN_DC", "IBAN_CCC_ENTIDAD": "Declaracion.ENTIDAD", "IBAN_CCC_SUCURSAL": "Declaracion.SUCURSAL", "IBAN_CCC_DC": "Declaracion.DC", "IBAN_CCC_CUENTA": "Declaracion.CUENTA"} {
			n, err := strconv.ParseInt(cuenta[clave], 10, 64)
			if err != nil {
				return nil, err
			}
			numeros[nombre] = n
		}
		if err := add("RA3", map[string]string{"IBAN_NOM_ENTIDAD": d.NombreEntidad, "IBAN_PAIS": d.CuentaIBAN[:2]}, numeros); err != nil {
			return nil, err
		}
	}
	if err := add("R04", nil, nil); err != nil {
		return nil, err
	}
	if err := add("R05", map[string]string{"NIF": d.Declarante.NIF, "NOMBRE": d.Declarante.Nombre}, nil); err != nil {
		return nil, err
	}
	for _, partida := range d.Valores() {
		tipo := "P00IM"
		if partida.Contador {
			tipo = "P00N0"
		}
		if err := add(tipo, map[string]string{"SIGNO": "+"}, map[string]int64{"PARTIDA": int64(partida.Numero), "VALOR": partida.Entero}); err != nil {
			return nil, err
		}
	}
	return soporteiva.GenerarDe(catalogoSoporte, doc)
}

// LeerSoporte reconstruye la declaración y los datos de presentación de un BFADAT del
// módulo. Las partidas con valor se reparten en sus filas; los totales se toman del
// fichero y el llamador puede contrastarlos con Preparar. El fichero no lleva los datos
// específicos del declarante (marca de uso y gran empresa): quedan a falso y el llamador
// debe aportarlos antes de ValidarAccion.
func LeerSoporte(data []byte) (Declaracion, Presentacion, error) {
	doc, err := soporteiva.LeerDe(catalogoSoporte, data)
	if err != nil {
		return Declaracion{}, Presentacion{}, err
	}
	d := Declaracion{Filas: map[Concepto]Fila{}}
	var p Presentacion
	texto := func(r soporteiva.Registro, nombre string) string {
		c, _ := r.Campo(nombre)
		return c.Texto
	}
	numero := func(r soporteiva.Registro, nombre string) int64 {
		c, _ := r.Campo(nombre)
		return c.Numero
	}
	conteos := map[string]int{}
	for _, r := range doc.Registros {
		conteos[r.Tipo]++
		switch r.Tipo {
		case "R01":
			d.Ejercicio = int(numero(r, "EJERCICIO"))
			d.Periodo = texto(r, "PERIODO")
			p.Idioma, p.Localidad, p.Dia, p.Mes, p.Anyo = texto(r, "IDIOMA"), texto(r, "LOCALIDAD"), texto(r, "DIA"), texto(r, "MES"), texto(r, "ANYO")
			if modelo := texto(r, "MODELO"); modelo != d.Modelo() {
				return Declaracion{}, Presentacion{}, fmt.Errorf("BFADAT: modelo %s con periodo %s", modelo, d.Periodo)
			}
		case "R02":
			d.Complementaria = texto(r, "COMPLEM") != ""
			d.Aplazamiento = texto(r, "APLAZAM") != ""
			d.ReconocimientoDeuda = texto(r, "DEUDA") != ""
		case "RA3":
			d.NombreEntidad = texto(r, "IBAN_NOM_ENTIDAD")
			d.CuentaIBAN = fmt.Sprintf("%s%02d%04d%04d%02d%010d", texto(r, "IBAN_PAIS"), numero(r, "IBAN_DC"), numero(r, "IBAN_CCC_ENTIDAD"), numero(r, "IBAN_CCC_SUCURSAL"), numero(r, "IBAN_CCC_DC"), numero(r, "IBAN_CCC_CUENTA"))
		case "R05":
			d.Declarante.NIF, d.Declarante.Nombre = texto(r, "NIF"), texto(r, "NOMBRE")
		case "P00N0", "P00IM":
			signo := texto(r, "SIGNO")
			valor := numero(r, "VALOR")
			if signo == "-" {
				valor = -valor
			} else if signo != "+" {
				return Declaracion{}, Presentacion{}, fmt.Errorf("BFADAT: signo %q en la partida %d", signo, numero(r, "PARTIDA"))
			}
			if err := d.fijarPartida(int(numero(r, "PARTIDA")), valor, r.Tipo == "P00N0"); err != nil {
				return Declaracion{}, Presentacion{}, err
			}
		case "R04":
		default:
			return Declaracion{}, Presentacion{}, fmt.Errorf("BFADAT: registro %s no previsto en el 110", r.Tipo)
		}
	}
	for _, tipo := range []string{"R01", "R02", "R04", "R05"} {
		if conteos[tipo] != 1 {
			return Declaracion{}, Presentacion{}, fmt.Errorf("BFADAT: %d registros %s", conteos[tipo], tipo)
		}
	}
	if conteos["RA3"] > 1 {
		return Declaracion{}, Presentacion{}, fmt.Errorf("BFADAT: %d cuentas", conteos["RA3"])
	}
	return d, p, nil
}

func (d *Declaracion) fijarPartida(numero int, valor int64, contador bool) error {
	switch numero {
	case PartidaTotalContribuyentes:
		d.Totales.Contribuyentes = int(valor)
		return nil
	case PartidaTotalAbonadas:
		d.Totales.Abonadas = Centimos(valor)
		return nil
	case PartidaTotalRetenciones:
		d.Totales.Retenciones = Centimos(valor)
		return nil
	case PartidaDeuda:
		d.Totales.Deuda = Centimos(valor)
		return nil
	}
	for _, def := range conceptos {
		f := d.Filas[def.concepto]
		switch numero {
		case def.partidas.Contribuyentes:
			if !contador {
				return fmt.Errorf("BFADAT: la partida %d no es un importe", numero)
			}
			f.Contribuyentes = int(valor)
		case def.partidas.Abonadas:
			f.Abonadas = Centimos(valor)
		case def.partidas.Retenciones:
			f.Retenciones = Centimos(valor)
		default:
			continue
		}
		d.Filas[def.concepto] = f
		return nil
	}
	return fmt.Errorf("BFADAT: partida %d desconocida", numero)
}
