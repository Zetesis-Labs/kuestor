package modelo349

import (
	"bytes"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

type campoSoporte struct {
	inicio int
	ancho  int
}

func (c campoSoporte) leer(registro []byte) string {
	bruto := registro[c.inicio-1 : c.inicio-1+c.ancho]
	var texto strings.Builder
	for _, b := range bruto {
		if b < 128 {
			texto.WriteByte(b)
		} else {
			texto.WriteRune(rune(b))
		}
	}
	return strings.TrimSpace(texto.String())
}

func (c campoSoporte) poner(registro []byte, valor string, numerico bool) error {
	var destino []byte
	for _, r := range strings.ToUpper(strings.TrimSpace(valor)) {
		switch {
		case r >= 32 && r <= 126:
			destino = append(destino, byte(r))
		case r == 'Ñ':
			destino = append(destino, 0xd1)
		case strings.ContainsRune("ÁÀÄÂ", r):
			destino = append(destino, 'A')
		case strings.ContainsRune("ÉÈËÊ", r):
			destino = append(destino, 'E')
		case strings.ContainsRune("ÍÌÏÎ", r):
			destino = append(destino, 'I')
		case strings.ContainsRune("ÓÒÖÔ", r):
			destino = append(destino, 'O')
		case strings.ContainsRune("ÚÙÜÛ", r):
			destino = append(destino, 'U')
		case r == 'Ç':
			destino = append(destino, 'C')
		default:
			return fmt.Errorf("carácter %q no representable en el soporte", r)
		}
	}
	if len(destino) > c.ancho {
		return fmt.Errorf("valor %q excede %d posiciones", valor, c.ancho)
	}
	if numerico {
		for _, b := range destino {
			if b < '0' || b > '9' {
				return fmt.Errorf("campo numérico contiene %q", valor)
			}
		}
	}
	for i := 0; i < c.ancho; i++ {
		if numerico {
			registro[c.inicio-1+i] = '0'
		} else {
			registro[c.inicio-1+i] = ' '
		}
	}
	offset := c.inicio - 1
	if numerico {
		offset += c.ancho - len(destino)
	}
	copy(registro[offset:], destino)
	return nil
}

func nuevoRegistro(tipo byte, ejercicio int, nif string) ([]byte, error) {
	r := bytes.Repeat([]byte{' '}, 500)
	r[0] = tipo
	if err := (campoSoporte{2, 3}).poner(r, "349", false); err != nil {
		return nil, err
	}
	if err := (campoSoporte{5, 4}).poner(r, strconv.Itoa(ejercicio), true); err != nil {
		return nil, err
	}
	if err := (campoSoporte{9, 9}).poner(r, nif, false); err != nil {
		return nil, err
	}
	return r, nil
}

func decimalSoporte(valor Centimos, ancho int) (string, error) {
	if valor < 0 {
		return "", fmt.Errorf("importe negativo no representable: %d", valor)
	}
	v := strconv.FormatInt(int64(valor), 10)
	if len(v) > ancho {
		return "", fmt.Errorf("importe %d excede %d posiciones", valor, ancho)
	}
	return v, nil
}

func cuentaRegistrosRectificacion(rectificaciones []Rectificacion) int {
	n := len(rectificaciones)
	for _, r := range rectificaciones {
		if r.PorOtrosDatos {
			n++
		}
	}
	return n
}

func enteroSoporte(valor int, ancho int) (string, error) {
	if valor < 0 {
		return "", fmt.Errorf("contador negativo: %d", valor)
	}
	v := strconv.Itoa(valor)
	if len(v) > ancho {
		return "", fmt.Errorf("contador %d excede %d posiciones", valor, ancho)
	}
	return v, nil
}

func ponerCampos(r []byte, valores ...struct {
	campo  campoSoporte
	valor  string
	numero bool
}) error {
	for _, v := range valores {
		if err := v.campo.poner(r, v.valor, v.numero); err != nil {
			return err
		}
	}
	return nil
}

func dato(inicio, ancho int, valor string) struct {
	campo  campoSoporte
	valor  string
	numero bool
} {
	return struct {
		campo  campoSoporte
		valor  string
		numero bool
	}{campoSoporte{inicio, ancho}, valor, false}
}

func cifra(inicio, ancho int, valor string) struct {
	campo  campoSoporte
	valor  string
	numero bool
} {
	return struct {
		campo  campoSoporte
		valor  string
		numero bool
	}{campoSoporte{inicio, ancho}, valor, true}
}

func conservarCamposAjenos(original, generado []byte) []byte {
	if len(original) != len(generado) || original[0] != generado[0] {
		return generado
	}
	conocidos := [][2]int{{1, 17}}
	switch generado[0] {
	case '0':
		conocidos = append(conocidos, [2]int{18, 176})
	case '1':
		conocidos = append(conocidos, [2]int{18, 120}, [2]int{122, 186}, [2]int{391, 399})
	case '2', '9':
		conocidos = append(conocidos, [2]int{76, 235})
	case '6':
		conocidos = append(conocidos, [2]int{73, 293})
	case '8':
		conocidos = append(conocidos, [2]int{18, 19}, [2]int{138, 298}, [2]int{324, 338}, [2]int{358, 397})
	}
	resultado := bytes.Clone(original)
	for _, tramo := range conocidos {
		copy(resultado[tramo[0]-1:tramo[1]], generado[tramo[0]-1:tramo[1]])
	}
	return resultado
}

func nombreDeclarante(d Declarante) string {
	if d.NombreCompleto != "" {
		return d.NombreCompleto
	}
	return strings.TrimSpace(strings.Join([]string{d.Apellido1, d.Apellido2, d.Nombre}, " "))
}

func nifOperador(o Operador) string {
	return o.NIF
}

func periodoDesdeSoporte(codigo, cambio string) string {
	if len(codigo) == 2 && codigo[0] == '0' && codigo[1] >= '1' && codigo[1] <= '9' {
		if cambio == "X" {
			return string(codigo[1]) + "B"
		}
		return string(codigo[1]) + "M"
	}
	if codigo == "11" {
		if cambio == "X" {
			return "11B"
		}
		return "11M"
	}
	if codigo == "10" || codigo == "12" {
		return codigo + "M"
	}
	return codigo
}

func periodoParaSoporte(periodo string) (string, string, error) {
	if len(periodo) == 2 && periodo[1] == 'M' && periodo[0] >= '1' && periodo[0] <= '9' {
		return "0" + periodo[:1], "", nil
	}
	if len(periodo) == 3 && periodo[2] == 'M' && periodo[:2] >= "10" && periodo[:2] <= "12" {
		return periodo[:2], "", nil
	}
	if periodo == "2B" || periodo == "5B" || periodo == "8B" {
		return "0" + periodo[:1], "X", nil
	}
	if periodo == "11B" {
		return "11", "X", nil
	}
	if len(periodo) == 2 && periodo[1] == 'T' && periodo[0] >= '1' && periodo[0] <= '4' {
		return periodo, "", nil
	}
	return "", "", fmt.Errorf("período %q no representable en soporte 349", periodo)
}

func soporteOperador(r []byte, o Operacion) error {
	if err := ponerCampos(r,
		dato(76, 2, o.Operador.Pais), dato(78, 15, nifOperador(o.Operador)),
		dato(93, 40, o.Operador.Nombre), dato(133, 1, o.Clave)); err != nil {
		return err
	}
	if o.Sustituto != nil {
		return ponerCampos(r, dato(179, 2, o.Sustituto.Pais),
			dato(181, 15, nifOperador(*o.Sustituto)), dato(196, 40, o.Sustituto.Nombre))
	}
	return nil
}

func descomponerSoporte(datos []byte) ([][]byte, error) {
	if len(datos) == 0 {
		return nil, fmt.Errorf("soporte vacío")
	}
	partes := bytes.Split(datos, []byte("\r\n"))
	if len(partes) > 0 && len(partes[len(partes)-1]) == 0 {
		partes = partes[:len(partes)-1]
	}
	if len(partes) == 1 && !bytes.Contains(datos, []byte("\r\n")) && bytes.Contains(datos, []byte{'\n'}) {
		partes = bytes.Split(bytes.TrimSuffix(datos, []byte{'\n'}), []byte{'\n'})
	}
	for i, p := range partes {
		if len(p) == 0 {
			return nil, fmt.Errorf("registro %d vacío", i+1)
		}
		longitud := 500
		if p[0] == '6' {
			longitud = 300
		}
		if p[0] == '8' {
			longitud = 400
		}
		if len(p) != longitud {
			return nil, fmt.Errorf("registro %d: longitud %d; se esperan %d bytes", i+1, len(p), longitud)
		}
		if string(p[1:4]) != "349" {
			return nil, fmt.Errorf("registro %d: modelo distinto de 349", i+1)
		}
	}
	return partes, nil
}

func parsearEntero(r []byte, c campoSoporte) (int, error) {
	v := c.leer(r)
	if v == "" {
		return 0, nil
	}
	for _, b := range []byte(v) {
		if b < '0' || b > '9' {
			return 0, fmt.Errorf("posición %d: cifra no numérica %q", c.inicio, v)
		}
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("posición %d: %w", c.inicio, err)
	}
	return n, nil
}

// LeerSoporte lee los registros posicionales de 500 bytes del modelo 349.
func LeerSoporte(datos []byte) (Declaracion, error) {
	var d Declaracion
	registros, err := descomponerSoporte(datos)
	if err != nil {
		return d, err
	}
	if len(registros) == 0 {
		return d, fmt.Errorf("falta el declarante")
	}
	var cabecera bool
	for i, r := range registros {
		ejercicio, err := parsearEntero(r, campoSoporte{5, 4})
		if err != nil {
			return d, err
		}
		if cabecera && ejercicio != d.Ejercicio {
			return d, fmt.Errorf("registro %d: ejercicio distinto", i+1)
		}
		switch r[0] {
		case '0':
			if cabecera {
				return d, fmt.Errorf("presentador tras el declarante")
			}
			p := &Presentador{}
			p.NIF = (campoSoporte{9, 9}).leer(r)
			p.NombreCompleto = (campoSoporte{18, 40}).leer(r)
			p.SiglasVia = (campoSoporte{58, 2}).leer(r)
			p.Via = (campoSoporte{60, 20}).leer(r)
			p.Numero = (campoSoporte{80, 5}).leer(r)
			p.Escalera = (campoSoporte{85, 2}).leer(r)
			p.Piso = (campoSoporte{87, 2}).leer(r)
			p.Mano = (campoSoporte{89, 2}).leer(r)
			p.CodigoPostal = (campoSoporte{91, 5}).leer(r)
			p.Municipio = (campoSoporte{96, 12}).leer(r)
			p.CodigoProvincia = (campoSoporte{108, 2}).leer(r)
			p.NumeroDeclarantes, err = parsearEntero(r, campoSoporte{110, 5})
			if err != nil {
				return d, err
			}
			p.NumeroRegistros, err = parsearEntero(r, campoSoporte{115, 9})
			if err != nil {
				return d, err
			}
			p.Contacto = &Persona{Telefono: (campoSoporte{125, 9}).leer(r), NombreCompleto: (campoSoporte{134, 40}).leer(r)}
			d.Presentador = p
		case '1':
			if cabecera {
				return d, fmt.Errorf("varios declarantes; el paquete lee una declaración por vez")
			}
			cabecera = true
			d.Ejercicio = ejercicio
			d.Declarante.NIF = (campoSoporte{9, 9}).leer(r)
			d.Declarante.NombreCompleto = (campoSoporte{18, 40}).leer(r)
			d.Declarante.Telefono = (campoSoporte{59, 9}).leer(r)
			d.Declarante.Contacto = &Persona{Telefono: d.Declarante.Telefono, NombreCompleto: (campoSoporte{68, 40}).leer(r)}
			d.Modalidad.Sustitutiva = (campoSoporte{122, 1}).leer(r) == "S"
			d.CambioPeriodo = (campoSoporte{186, 1}).leer(r)
			d.Periodo = periodoDesdeSoporte((campoSoporte{136, 2}).leer(r), d.CambioPeriodo)
			d.Totales.NumeroOperaciones, err = parsearEntero(r, campoSoporte{138, 9})
			if err != nil {
				return d, err
			}
			d.Totales.NumeroRectificaciones, err = parsearEntero(r, campoSoporte{162, 9})
			if err != nil {
				return d, err
			}
			n, err := parsearEntero(r, campoSoporte{147, 15})
			if err != nil {
				return d, err
			}
			d.Totales.BaseOperaciones = Centimos(n)
			n, err = parsearEntero(r, campoSoporte{171, 15})
			if err != nil {
				return d, err
			}
			d.Totales.BaseRectificaciones = Centimos(n)
			d.TotalesPresentes = true
			nifRep := (campoSoporte{391, 9}).leer(r)
			if nifRep != "" {
				d.Declarante.Representante = &Persona{NIF: nifRep}
			}
		case '2', '9':
			if !cabecera {
				return d, fmt.Errorf("operador antes del declarante")
			}
			if (campoSoporte{9, 9}).leer(r) != d.Declarante.NIF {
				return d, fmt.Errorf("registro %d: NIF ajeno al declarante", i+1)
			}
			if r[0] == '9' || (campoSoporte{147, 4}).leer(r) != "" && (campoSoporte{151, 2}).leer(r) != "" {
				re := Rectificacion{}
				re.Original.Operador = Operador{Pais: (campoSoporte{76, 2}).leer(r), NIF: (campoSoporte{78, 15}).leer(r), Nombre: (campoSoporte{93, 40}).leer(r)}
				re.Original.Clave = (campoSoporte{133, 1}).leer(r)
				re.Ejercicio, err = parsearEntero(r, campoSoporte{147, 4})
				if err != nil {
					return d, err
				}
				re.Periodo = periodoDesdeSoporte((campoSoporte{151, 2}).leer(r), "")
				n, err := parsearEntero(r, campoSoporte{153, 13})
				if err != nil {
					return d, err
				}
				re.BaseRectificada = Importe{Centimos: Centimos(n), Presente: true}
				n, err = parsearEntero(r, campoSoporte{166, 13})
				if err != nil {
					return d, err
				}
				re.Original.Base = Centimos(n)
				re.Rectificada = re.Original
				re.Rectificada.Base = re.BaseRectificada.Centimos
				re.PorImporte = re.Original.Base != re.Rectificada.Base
				if pais := (campoSoporte{179, 2}).leer(r); pais != "" {
					re.Original.Sustituto = &Operador{Pais: pais, NIF: (campoSoporte{181, 15}).leer(r), Nombre: (campoSoporte{196, 40}).leer(r)}
					re.Rectificada.Sustituto = re.Original.Sustituto
				}
				d.Rectificaciones = append(d.Rectificaciones, re)
				continue
			}
			o := Operacion{Operador: Operador{Pais: (campoSoporte{76, 2}).leer(r), NIF: (campoSoporte{78, 15}).leer(r), Nombre: (campoSoporte{93, 40}).leer(r)}, Clave: (campoSoporte{133, 1}).leer(r)}
			n, err := parsearEntero(r, campoSoporte{134, 13})
			if err != nil {
				return d, err
			}
			o.Base = Centimos(n)
			if pais := (campoSoporte{179, 2}).leer(r); pais != "" {
				o.Sustituto = &Operador{Pais: pais, NIF: (campoSoporte{181, 15}).leer(r), Nombre: (campoSoporte{196, 40}).leer(r)}
			}
			d.Operaciones = append(d.Operaciones, o)
		case '8':
			if !cabecera {
				return d, fmt.Errorf("representante antes del declarante")
			}
			if (campoSoporte{11, 9}).leer(r) != d.Declarante.NIF {
				return d, fmt.Errorf("registro %d: representante de otro declarante", i+1)
			}
			if nif := (campoSoporte{158, 9}).leer(r); nif != "" {
				p := d.Declarante.Representante
				if p == nil {
					p = &Persona{}
				}
				p.NIF = nif
				p.Cargo = (campoSoporte{138, 20}).leer(r)
				p.NombreCompleto = (campoSoporte{167, 40}).leer(r)
				p.SiglasVia = (campoSoporte{207, 2}).leer(r)
				p.Via = (campoSoporte{209, 33}).leer(r)
				p.Numero = (campoSoporte{242, 6}).leer(r)
				p.Letra = (campoSoporte{248, 2}).leer(r)
				p.Escalera = (campoSoporte{250, 2}).leer(r)
				p.Piso = (campoSoporte{252, 2}).leer(r)
				p.Mano = (campoSoporte{254, 2}).leer(r)
				p.CodigoPostal = (campoSoporte{256, 5}).leer(r)
				p.Telefono = (campoSoporte{261, 9}).leer(r)
				p.Provincia = (campoSoporte{270, 15}).leer(r)
				p.Municipio = (campoSoporte{285, 12}).leer(r)
				p.CodigoProvincia = (campoSoporte{297, 2}).leer(r)
				p.Firma = (campoSoporte{324, 15}).leer(r)
				p.Correo = (campoSoporte{358, 40}).leer(r)
				d.Declarante.Representante = p
			}
		case '6':
			if cabecera {
				return d, fmt.Errorf("representante del presentador tras el declarante")
			}
			if d.Presentador == nil {
				return d, fmt.Errorf("representante sin presentador")
			}
			if (campoSoporte{9, 9}).leer(r) != d.Presentador.NIF {
				return d, fmt.Errorf("registro %d: representante de otro presentador", i+1)
			}
			p := &Persona{
				NIF: (campoSoporte{113, 9}).leer(r), NombreCompleto: (campoSoporte{122, 40}).leer(r),
				CargoEmpleo: (campoSoporte{73, 20}).leer(r), Cargo: (campoSoporte{93, 20}).leer(r),
				SiglasVia: (campoSoporte{162, 2}).leer(r), Via: (campoSoporte{164, 33}).leer(r),
				Numero: (campoSoporte{197, 6}).leer(r), Escalera: (campoSoporte{203, 2}).leer(r),
				Letra: (campoSoporte{205, 2}).leer(r), Piso: (campoSoporte{207, 2}).leer(r),
				Mano: (campoSoporte{209, 2}).leer(r), CodigoPostal: (campoSoporte{211, 5}).leer(r),
				Telefono: (campoSoporte{216, 9}).leer(r), Provincia: (campoSoporte{225, 15}).leer(r),
				Municipio: (campoSoporte{240, 12}).leer(r), Correo: (campoSoporte{254, 40}).leer(r),
			}
			if p.NIF != "" {
				d.Presentador.Representante = p
			}
		case 'A':
			return d, fmt.Errorf("registro adicional A sólo se admite embebido en el declarante")
		default:
			return d, fmt.Errorf("registro %d: tipo %q desconocido", i+1, r[0])
		}
	}
	if !cabecera {
		return d, fmt.Errorf("falta el declarante")
	}
	var rectificaciones []Rectificacion
	for i := 0; i < len(d.Rectificaciones); i++ {
		actual := d.Rectificaciones[i]
		if i+1 < len(d.Rectificaciones) {
			siguiente := d.Rectificaciones[i+1]
			cambioDatos := actual.Original.Clave != siguiente.Original.Clave ||
				!reflect.DeepEqual(actual.Original.Operador, siguiente.Original.Operador) ||
				!reflect.DeepEqual(actual.Original.Sustituto, siguiente.Original.Sustituto)
			if actual.Ejercicio == siguiente.Ejercicio && actual.Periodo == siguiente.Periodo &&
				actual.Original.Base > 0 && actual.BaseRectificada.Centimos == 0 &&
				siguiente.Original.Base == 0 && siguiente.BaseRectificada.Centimos > 0 &&
				cambioDatos {
				actual.Rectificada = siguiente.Rectificada
				actual.BaseRectificada = siguiente.BaseRectificada
				actual.PorOtrosDatos = true
				actual.PorImporte = actual.Original.Base != actual.Rectificada.Base
				rectificaciones = append(rectificaciones, actual)
				i++
				continue
			}
		}
		rectificaciones = append(rectificaciones, actual)
	}
	d.Rectificaciones = rectificaciones
	if d.Totales.NumeroOperaciones != len(d.Operaciones) || d.Totales.NumeroRectificaciones != cuentaRegistrosRectificacion(d.Rectificaciones) {
		return d, fmt.Errorf("contadores de cabecera distintos del detalle")
	}
	calculados, err := CalcularTotales(d)
	if err != nil {
		return d, fmt.Errorf("bases de cabecera: %w", err)
	}
	if d.Totales.BaseOperaciones != calculados.BaseOperaciones || d.Totales.BaseRectificaciones != calculados.BaseRectificaciones {
		return d, fmt.Errorf("bases de cabecera distintas del detalle")
	}
	d.SoporteOriginal = bytes.Clone(datos)
	return d, nil
}

// GenerarSoporte escribe una declaración del modelo 349 en registros de 500 bytes.
func GenerarSoporte(d Declaracion) ([]byte, error) {
	if len(d.SoporteOriginal) != 0 {
		original, err := LeerSoporte(d.SoporteOriginal)
		if err == nil {
			original.SoporteOriginal = nil
			comparada := d
			comparada.SoporteOriginal = nil
			if reflect.DeepEqual(original, comparada) {
				return bytes.Clone(d.SoporteOriginal), nil
			}
		}
	}
	var registros [][]byte
	periodo, cambio, err := periodoParaSoporte(d.Periodo)
	if err != nil {
		return nil, err
	}
	if d.Ejercicio != 2026 {
		return nil, fmt.Errorf("ejercicio %d no comprobado para soporte", d.Ejercicio)
	}
	if d.Presentador != nil {
		r, err := nuevoRegistro('0', d.Ejercicio, d.Presentador.NIF)
		if err != nil {
			return nil, err
		}
		p := d.Presentador
		totalDeclarantes, err := enteroSoporte(p.NumeroDeclarantes, 5)
		if err != nil {
			return nil, err
		}
		totalRegistros, err := enteroSoporte(p.NumeroRegistros, 9)
		if err != nil {
			return nil, err
		}
		contacto := &Persona{}
		if p.Contacto != nil {
			contacto = p.Contacto
		}
		err = ponerCampos(r, dato(18, 40, p.NombreCompleto), dato(58, 2, p.SiglasVia), dato(60, 20, p.Via),
			cifra(80, 5, p.Numero), dato(85, 2, p.Escalera), dato(87, 2, p.Piso), dato(89, 2, p.Mano),
			cifra(91, 5, p.CodigoPostal), dato(96, 12, p.Municipio), cifra(108, 2, p.CodigoProvincia),
			cifra(110, 5, totalDeclarantes), cifra(115, 9, totalRegistros), dato(124, 1, "C"),
			cifra(125, 9, contacto.Telefono), dato(134, 40, contacto.NombreCompleto), dato(174, 2, periodo))
		if err != nil {
			return nil, err
		}
		registros = append(registros, r)
		rep := bytes.Repeat([]byte{' '}, 300)
		rep[0] = '6'
		err = ponerCampos(rep, dato(2, 3, "349"), cifra(5, 4, strconv.Itoa(d.Ejercicio)), dato(9, 9, p.NIF))
		if err != nil {
			return nil, err
		}
		if err := ponerCampos(rep, cifra(33, 2, ""), cifra(45, 4, ""), cifra(211, 5, "")); err != nil {
			return nil, err
		}
		if x := p.Representante; x != nil {
			err = ponerCampos(rep, dato(73, 20, x.CargoEmpleo), dato(93, 20, x.Cargo),
				dato(113, 9, x.NIF), dato(122, 40, x.NombreCompleto), dato(162, 2, x.SiglasVia),
				dato(164, 33, x.Via), dato(197, 6, x.Numero), dato(203, 2, x.Escalera),
				dato(205, 2, x.Letra), dato(207, 2, x.Piso), dato(209, 2, x.Mano),
				cifra(211, 5, x.CodigoPostal), dato(216, 9, x.Telefono), dato(225, 15, x.Provincia),
				dato(240, 12, x.Municipio), dato(254, 40, x.Correo))
			if err != nil {
				return nil, err
			}
		}
		registros = append(registros, rep)
	}
	r, err := nuevoRegistro('1', d.Ejercicio, d.Declarante.NIF)
	if err != nil {
		return nil, err
	}
	contacto := &Persona{}
	if d.Declarante.Contacto != nil {
		copia := *d.Declarante.Contacto
		contacto = &copia
	}
	if contacto.Telefono == "" {
		contacto.Telefono = d.Declarante.Telefono
	}
	nOper, err := enteroSoporte(len(d.Operaciones), 9)
	if err != nil {
		return nil, err
	}
	cuentaRect := len(d.Rectificaciones)
	for _, re := range d.Rectificaciones {
		if re.PorOtrosDatos {
			cuentaRect++
		}
	}
	nRect, err := enteroSoporte(cuentaRect, 9)
	if err != nil {
		return nil, err
	}
	totales, err := CalcularTotales(d)
	if err != nil {
		return nil, err
	}
	sOper, err := decimalSoporte(totales.BaseOperaciones, 15)
	if err != nil {
		return nil, err
	}
	sRect, err := decimalSoporte(totales.BaseRectificaciones, 15)
	if err != nil {
		return nil, err
	}
	modalidad := ""
	if d.Modalidad.Sustitutiva {
		modalidad = "S"
	}
	err = ponerCampos(r, dato(18, 40, nombreDeclarante(d.Declarante)), dato(58, 1, "T"), cifra(59, 9, contacto.Telefono),
		dato(68, 40, contacto.NombreCompleto), cifra(108, 13, "0"), cifra(123, 13, "0"),
		dato(122, 1, modalidad), dato(136, 2, periodo), cifra(138, 9, nOper), cifra(147, 15, sOper),
		cifra(162, 9, nRect), cifra(171, 15, sRect), dato(186, 1, cambio))
	if err != nil {
		return nil, err
	}
	if d.Declarante.Representante != nil {
		if err := (campoSoporte{391, 9}).poner(r, d.Declarante.Representante.NIF, false); err != nil {
			return nil, err
		}
	}
	registros = append(registros, r)
	representante := bytes.Repeat([]byte{' '}, 400)
	representante[0] = '8'
	if err := ponerCampos(representante, dato(2, 3, "349"), cifra(5, 4, strconv.Itoa(d.Ejercicio)),
		dato(9, 2, periodo), dato(11, 9, d.Declarante.NIF),
		cifra(256, 5, ""), cifra(297, 2, ""), cifra(339, 2, ""), cifra(351, 4, "")); err != nil {
		return nil, err
	}
	if p := d.Declarante.Representante; p != nil {
		if err := ponerCampos(representante, dato(138, 20, p.Cargo), dato(158, 9, p.NIF),
			dato(167, 40, p.NombreCompleto), dato(207, 2, p.SiglasVia), dato(209, 33, p.Via),
			dato(242, 6, p.Numero), dato(248, 2, p.Letra), dato(250, 2, p.Escalera),
			dato(252, 2, p.Piso), dato(254, 2, p.Mano), cifra(256, 5, p.CodigoPostal),
			dato(261, 9, p.Telefono), dato(270, 15, p.Provincia), dato(285, 12, p.Municipio),
			cifra(297, 2, p.CodigoProvincia), dato(324, 15, p.Firma), dato(358, 40, p.Correo)); err != nil {
			return nil, err
		}
	}
	registros = append(registros, representante)
	for _, o := range d.Operaciones {
		r, err := nuevoRegistro('2', d.Ejercicio, d.Declarante.NIF)
		if err != nil {
			return nil, err
		}
		if err := soporteOperador(r, o); err != nil {
			return nil, err
		}
		base, err := decimalSoporte(o.Base, 13)
		if err != nil {
			return nil, err
		}
		if err := (campoSoporte{134, 13}).poner(r, base, true); err != nil {
			return nil, err
		}
		registros = append(registros, r)
	}
	for _, re := range d.Rectificaciones {
		baseNueva := re.Rectificada.Base
		if re.BaseRectificada.Presente {
			baseNueva = re.BaseRectificada.Centimos
		}
		periodoAnterior, _, err := periodoParaSoporte(re.Periodo)
		if err != nil {
			return nil, err
		}
		agregar := func(o Operacion, nueva, previa Centimos) error {
			r, err := nuevoRegistro('2', d.Ejercicio, d.Declarante.NIF)
			if err != nil {
				return err
			}
			if err := soporteOperador(r, o); err != nil {
				return err
			}
			sNueva, err := decimalSoporte(nueva, 13)
			if err != nil {
				return err
			}
			sPrevia, err := decimalSoporte(previa, 13)
			if err != nil {
				return err
			}
			if err := ponerCampos(r, cifra(147, 4, strconv.Itoa(re.Ejercicio)), dato(151, 2, periodoAnterior),
				cifra(153, 13, sNueva), cifra(166, 13, sPrevia)); err != nil {
				return err
			}
			registros = append(registros, r)
			return nil
		}
		if re.PorOtrosDatos {
			if err := agregar(re.Original, 0, re.Original.Base); err != nil {
				return nil, err
			}
			if err := agregar(re.Rectificada, baseNueva, 0); err != nil {
				return nil, err
			}
		} else {
			if err := agregar(re.Original, baseNueva, re.Original.Base); err != nil {
				return nil, err
			}
		}
	}
	var salida []byte
	if len(d.SoporteOriginal) != 0 {
		originales, err := descomponerSoporte(d.SoporteOriginal)
		if err == nil && len(originales) == len(registros) {
			for i := range registros {
				registros[i] = conservarCamposAjenos(originales[i], registros[i])
			}
		}
	}
	for _, r := range registros {
		salida = append(salida, r...)
		salida = append(salida, '\r', '\n')
	}
	return salida, nil
}

// LeerSoporteColectivo recupera todas las declaraciones de un soporte con presentador.
func LeerSoporteColectivo(datos []byte) ([]Declaracion, Presentador, error) {
	registros, err := descomponerSoporte(datos)
	if err != nil {
		return nil, Presentador{}, err
	}
	var bloques [][][]byte
	var actual [][]byte
	for _, r := range registros {
		if r[0] == '1' && len(actual) != 0 {
			if actual[0][0] == '1' {
				bloques = append(bloques, actual)
				actual = nil
			} else {
				var soloCabecera [][]byte
				for _, previo := range actual {
					if previo[0] == '1' {
						soloCabecera = append(soloCabecera, previo)
					}
				}
				if len(soloCabecera) != 0 {
					bloques = append(bloques, actual)
					actual = nil
				}
			}
		}
		actual = append(actual, r)
	}
	if len(actual) != 0 {
		bloques = append(bloques, actual)
	}
	var declaraciones []Declaracion
	var presentador Presentador
	for i, bloque := range bloques {
		var linea []byte
		for _, r := range bloque {
			linea = append(linea, r...)
			linea = append(linea, '\r', '\n')
		}
		d, err := LeerSoporte(linea)
		if err != nil {
			return nil, Presentador{}, fmt.Errorf("declaración %d: %w", i+1, err)
		}
		if i == 0 && d.Presentador != nil {
			presentador = *d.Presentador
		}
		if i > 0 && presentador.NIF != "" {
			d.Presentador = &presentador
		}
		declaraciones = append(declaraciones, d)
	}
	if len(declaraciones) == 0 {
		return nil, Presentador{}, fmt.Errorf("soporte sin declarantes")
	}
	if presentador.NIF != "" {
		if incidencias := validarPresentador(presentador); len(incidencias) != 0 {
			return nil, Presentador{}, fmt.Errorf("presentador inválido: %s", incidencias[0].Codigo)
		}
		if presentador.NumeroDeclarantes != len(declaraciones) {
			return nil, Presentador{}, fmt.Errorf("total de declarantes del presentador distinto del detalle")
		}
		registros := 0
		for _, d := range declaraciones {
			registros += len(d.Operaciones) + cuentaRegistrosRectificacion(d.Rectificaciones)
		}
		if presentador.NumeroRegistros != registros {
			return nil, Presentador{}, fmt.Errorf("total de registros del presentador distinto del detalle")
		}
	}
	return declaraciones, presentador, nil
}

// GenerarSoporteColectivo escribe varias declaraciones bajo un presentador común.
func GenerarSoporteColectivo(declaraciones []Declaracion, presentador Presentador) ([]byte, error) {
	if len(declaraciones) < 2 {
		return nil, fmt.Errorf("la presentación colectiva exige dos declarantes")
	}
	if incidencias := validarPresentador(presentador); len(incidencias) != 0 {
		return nil, fmt.Errorf("presentador inválido: %s", incidencias[0].Codigo)
	}
	if presentador.NumeroDeclarantes != len(declaraciones) {
		return nil, fmt.Errorf("total de declarantes distinto del soporte")
	}
	registros := 0
	for _, d := range declaraciones {
		registros += len(d.Operaciones) + cuentaRegistrosRectificacion(d.Rectificaciones)
	}
	if presentador.NumeroRegistros != registros {
		return nil, fmt.Errorf("total de registros del presentador distinto del detalle")
	}
	var salida []byte
	for i, d := range declaraciones {
		if i == 0 {
			d.Presentador = &presentador
		} else {
			d.Presentador = nil
		}
		b, err := GenerarSoporte(d)
		if err != nil {
			return nil, fmt.Errorf("declaración %d: %w", i+1, err)
		}
		salida = append(salida, b...)
	}
	return salida, nil
}

// GenerarHost prepara los registros usados por la impresión PDF417 del 349.
func GenerarHost(d Declaracion) ([]byte, error) {
	d.Presentador = nil
	d.SoporteOriginal = nil
	soporte, err := GenerarSoporte(d)
	if err != nil {
		return nil, err
	}
	registros, err := descomponerSoporte(soporte)
	if err != nil {
		return nil, err
	}
	var host []byte
	for _, r := range registros {
		if r[0] == '8' || r[0] == '0' || r[0] == '6' {
			continue
		}
		if r[0] == '2' && (campoSoporte{147, 4}).leer(r) != "" {
			r = bytes.Clone(r)
			r[0] = '9'
		}
		host = append(host, r...)
		host = append(host, '\r', '\n')
	}
	return host, nil
}
