package impresioniva

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

type Valor struct {
	Centimos int64
	Presente bool
}

type Prorrata struct {
	CNAE, Actividad, Tipo string
	Total, ConDerecho     int64
	Porcentaje            int
}

type RangoFacturas struct {
	Serie       string
	Inicio, Fin int32
}

type Datos struct {
	Modelo      string
	Ejercicio   int
	Periodo     string
	NIF         string
	Nombre      string
	Casillas    map[string]Valor
	Enteros     map[string]int64
	Porcentajes map[string]int64
	Marcas      map[string]bool
	Textos      map[string]string
	Otros       map[string]string
	Prorratas   []Prorrata
	Emitidas    []RangoFacturas
	Recibidas   []RangoFacturas
}

type Contexto struct {
	Idioma        string
	Fecha         string
	Hora          string
	Sello         string
	Referencia    string
	VersionOrigen string
	PlantillaPDF  string
	Indice        int
}

// GenerarRIM serializa las páginas NET_IMPRESO desde el esquema oficial fijado y los literales
// del perfil del modelo.
func GenerarRIM(d Datos, c Contexto) ([]string, error) {
	pf, conPerfil := perfiles[d.Modelo]
	if !conPerfil || d.Ejercicio < 1 || d.Ejercicio > 9999 || d.NIF == "" || d.Nombre == "" || c.Fecha == "" || c.Hora == "" || c.Sello == "" || c.VersionOrigen == "" || c.PlantillaPDF == "" || (c.Idioma != "C" && c.Idioma != "E") {
		return nil, fmt.Errorf("datos o contexto RIM incompletos")
	}
	for _, valor := range []struct{ nombre, texto string }{
		{"referencia", c.Referencia}, {"fecha", c.Fecha}, {"hora", c.Hora}, {"sello", c.Sello}, {"versión", c.VersionOrigen}, {"plantilla", c.PlantillaPDF},
	} {
		if err := comprobarSinControles(valor.texto); err != nil {
			return nil, fmt.Errorf("contexto RIM %s: %w", valor.nombre, err)
		}
	}
	ps, err := paginas(d.Modelo)
	if err != nil {
		return nil, err
	}
	if err := validarCobertura(d, ps); err != nil {
		return nil, err
	}
	referencia := c.Referencia
	if pf.referenciaAncho > 0 {
		referencia = fmt.Sprintf("%*s", pf.referenciaAncho, c.Referencia)
	}
	out := []string{fmt.Sprintf("DOC: CODIGO_APLICACION='%s' VERSION_APLICACION='V5101' VERSION_LIBRERIA='1.0.1' TIPO_EJEMPLAR='I' REFERENCIA='%s' FECHA='%s' HORA='%s' PLANTILLA_PDF='%s%s'", pf.codigoAplicacion, referencia, c.Fecha, c.Hora, pf.carpetaPlantilla, c.PlantillaPDF)}
	for _, p := range ps {
		campos := make([]string, 0, len(p.Campos))
		for _, f := range p.Campos {
			valor, ok, err := valorCampo(d, c, f)
			if err != nil {
				return nil, fmt.Errorf("%s/%s.%s: %w", p.ID, f.Objeto, f.Propiedad, err)
			}
			if !ok {
				continue
			}
			tipo := "TXT"
			if f.Tipo == "$" {
				tipo = "IMP"
			} else if f.Tipo == "N" || f.Tipo == "%" {
				tipo = "NUM"
			}
			partida := 0
			if pf.partidaEnCAM && f.Partida != nil {
				partida = *f.Partida
			}
			campos = append(campos, fmt.Sprintf("CAM: PX='%d' PY='%d' VALOR='%s' TIPO='%s' PARTIDA_CONTADOR='%d' PARTIDA_NUMERO='%d' PARTIDA_SECUENCIA='0' PARTIDA_TIPO='' PAGINA_DESGLOSE='0' TAG='' LISTA_MARCA='' LISTA_ID='' LISTA_TIPO='' LISTA_FTO_COMUN=''", f.PX, f.PY, valor, tipo, f.Contador, partida))
		}
		wmf := p.WMFCas
		numPagina := p.PlantillaCas
		desc := p.DescripcionCas
		if c.Idioma == "E" {
			wmf = p.WMFEus
			numPagina = p.PlantillaEus
			desc = p.DescripcionEus
		}
		if pf.descripcionModeloEjercicio {
			desc = fmt.Sprintf("Modelo %s %d", d.Modelo, d.Ejercicio)
		}
		out = append(out, fmt.Sprintf("PAG: COD_PAGINA='%s%s%s' PREIMPRESO_WMF='%s%s' NUM_CAMPOS='%d' NUM_HOJA='%d' DESCRIPCION='%s' GRUPO='' ID_CONTENIDO='' ORIENTACION='V' ESPECIAL='%s' IDENTIFICATIVO='%s' ID_PAG_FTO_COMUN='%d' NUM_PAGINA='%s'", pf.prefijoPagina, p.ID, c.Idioma, pf.rutaWMF, wmf, len(campos), p.Orden, desc, p.Especial, p.ID, p.Orden, numPagina))
		out = append(out, campos...)
	}
	return out, nil
}

func validarCobertura(d Datos, ps []pagina) error {
	if len(d.Prorratas) > 9 {
		return fmt.Errorf("RIM 390: el XML oficial sólo conserva nueve prorratas; se rechaza una presentación que perdería filas")
	}
	if len(d.Emitidas) > 5 || len(d.Recibidas) > 5 {
		return fmt.Errorf("RIM 390: más de cinco rangos de facturas por dirección")
	}
	tipos := make(map[string]string)
	otros := make(map[string]bool)
	for _, p := range ps {
		for _, f := range p.Campos {
			if f.Partida != nil {
				tipos[codigoPartida(d.Modelo, *f.Partida, f.TipoDato)] = f.TipoDato
			} else {
				otros[f.Objeto+"."+f.Propiedad] = true
			}
		}
	}
	for clave, v := range d.Casillas {
		if v.Presente && tipos[clave] != "IMPORTE" {
			return fmt.Errorf("casilla %s sin campo de importe RIM", clave)
		}
	}
	for clave, v := range d.Enteros {
		if v != 0 && tipos[clave] != "ENTERO" {
			return fmt.Errorf("contador %s sin campo entero RIM", clave)
		}
	}
	for clave := range d.Porcentajes {
		if d.Modelo == "390" && clave == "195" || d.Modelo == "303" && clave == "103" {
			continue
		}
		if tipos[clave] != "PORCENTAJE" {
			return fmt.Errorf("porcentaje %s sin campo RIM", clave)
		}
	}
	for clave, v := range d.Marcas {
		if v && tipos[clave] != "LOGICO" {
			return fmt.Errorf("marca %s sin campo RIM", clave)
		}
	}
	for clave, v := range d.Textos {
		if v != "" && tipos[clave] != "TEXTO" {
			return fmt.Errorf("texto %s sin campo RIM", clave)
		}
	}
	for clave, v := range d.Otros {
		if v != "" && !otros[clave] {
			return fmt.Errorf("campo %s sin definición RIM", clave)
		}
	}
	return nil
}

func valorCampo(d Datos, c Contexto, f campo) (string, bool, error) {
	if f.Partida != nil {
		clave := codigoPartida(d.Modelo, *f.Partida, f.TipoDato)
		switch f.TipoDato {
		case "ENTERO":
			v, ok := d.Enteros[clave]
			if !ok || v == 0 {
				return "", false, nil
			}
			s := strconv.FormatInt(v, 10)
			if err := comprobarCampo(s, f.Num); err != nil {
				return "", false, fmt.Errorf("contador excede %d posiciones", f.Num)
			}
			return alinear(s, f), true, nil
		case "IMPORTE":
			v, ok := d.Casillas[clave]
			if !ok || !v.Presente || v.Centimos == 0 {
				return "", false, nil
			}
			s := importe(v.Centimos)
			if err := comprobarCampo(s, f.Num); err != nil {
				return "", false, fmt.Errorf("importe excede %d posiciones", f.Num)
			}
			return alinear(s, f), true, nil
		case "PORCENTAJE":
			v, ok := d.Porcentajes[clave]
			if !ok {
				return "", false, nil
			}
			s := porcentaje(v)
			if err := comprobarCampo(s, f.Num); err != nil {
				return "", false, fmt.Errorf("porcentaje excede %d posiciones", f.Num)
			}
			return alinear(s, f), true, nil
		case "LOGICO":
			if !d.Marcas[clave] {
				return "", false, nil
			}
			return "X", true, nil
		case "TEXTO":
			s, ok := d.Textos[clave]
			if !ok || s == "" {
				return "", false, nil
			}
			if err := comprobarCampo(s, f.Num); err != nil {
				return "", false, err
			}
			return alinear(s, f), true, nil
		}
	}
	clave := f.Objeto + "." + f.Propiedad
	var s string
	var ok bool
	especial := false
	switch clave {
	case "Xmlimp.NUMLIQ":
		s = "($0001$NUM_LIQUIDACION$)"
		ok = true
		especial = true
	case "Xmlimp.PERIODO":
		s = "($0001$PERIODO$)"
		ok = true
		especial = true
	case "Xmlimp.NIFP":
		s = "($0001$NIF_PRESENTADOR$)"
		ok = true
		especial = true
	case "Xmlimp.NOMP":
		s = "($0001$NOMBRE_PRESENTADOR$)"
		ok = true
		especial = true
	case "Xmlimp.EMAILP":
		s = "($0001$EMAIL_PRESENTADOR$)"
		ok = true
		especial = true
	case "Xmlimp.TELEFONOP":
		s = "($0001$TELEFONO_PRESENTADOR$)"
		ok = true
		especial = true
	case "Xmlimp.NOMENT":
		s = "($0001$NOM_ENTIDAD$)"
		ok = true
		especial = true
	case "Xmlimp.FENVIO":
		s = "($0001$FECHA_ENVIO$)"
		ok = true
		especial = true
	case "Xmlimp.HENVIO":
		s = "($0001$HORA_ENVIO$)"
		ok = true
		especial = true
	case "Xmlimp.NENVIO":
		s = "($0001$NUM_ENVIO$)"
		ok = true
		especial = true
	case "Xmlimp.SELLO":
		s = "($0001$SELLO_ELECTRONICO$)"
		ok = true
		especial = true
	case "Xmlimp.XML_EJERCICIO":
		s = strconv.Itoa(d.Ejercicio)
		ok = true
	case "Xmlimp.XML_SELLO", "Xmlimp.XML_SELLOHOJA":
		s = c.Sello
		ok = true
	case "Otros.VERSION_ORIGEN":
		s = c.VersionOrigen
		ok = true
	case "Declarante.NIF":
		s = d.NIF
		ok = true
	case "Declarante.NOMBRE":
		s = d.Nombre
		ok = true
	default:
		if f.Objeto == "PRORRATA" {
			s, ok = valorProrrataRIM(d.Prorratas, f.Propiedad)
		} else if f.Objeto == "FACTURAS" {
			s, ok = valorFacturasRIM(d, f.Propiedad)
		} else {
			s, ok = d.Otros[clave]
		}
	}
	if !ok || s == "" {
		return "", false, nil
	}
	if especial {
		indice := c.Indice
		if indice == 0 {
			indice = 1
		}
		if indice < 1 || indice > 9999 {
			return "", false, fmt.Errorf("índice de declarante fuera de rango")
		}
		s = strings.ReplaceAll(s, "$0001$", fmt.Sprintf("$%04d$", indice))
	}
	if !especial {
		if f.truncar && utf8.RuneCountInString(s) > f.Num {
			s = string([]rune(s)[:f.Num])
		}
		if err := comprobarCampo(s, f.Num); err != nil {
			return "", false, err
		}
		s = alinear(s, f)
	}
	return s, true, nil
}

func indiceFilaRIM(propiedad string) (string, int, bool) {
	separador := strings.LastIndexByte(propiedad, '_')
	if separador < 0 {
		return "", 0, false
	}
	indice, err := strconv.Atoi(propiedad[separador+1:])
	if err != nil || indice < 1 {
		return "", 0, false
	}
	return propiedad[:separador], indice - 1, true
}

func valorProrrataRIM(filas []Prorrata, propiedad string) (string, bool) {
	campo, indice, valido := indiceFilaRIM(propiedad)
	if !valido || indice >= len(filas) {
		return "", false
	}
	fila := filas[indice]
	switch campo {
	case "PR_OBS":
		return strings.ToUpper(fila.Actividad), fila.Actividad != ""
	case "PR_CNAE":
		return fila.CNAE, fila.CNAE != ""
	case "PR_IM_OP":
		return importe(fila.Total), true
	case "PR_IM_DED":
		return importe(fila.ConDerecho), true
	case "PR_TIPO":
		return fila.Tipo, fila.Tipo != ""
	case "PR_POR":
		return strconv.Itoa(fila.Porcentaje), true
	}
	return "", false
}

func valorFacturasRIM(d Datos, propiedad string) (string, bool) {
	campo, indice, valido := indiceFilaRIM(propiedad)
	if !valido {
		return "", false
	}
	var filas []RangoFacturas
	if strings.HasPrefix(campo, "EMI_") {
		filas = d.Emitidas
		campo = strings.TrimPrefix(campo, "EMI_")
	} else if strings.HasPrefix(campo, "REC_") {
		filas = d.Recibidas
		campo = strings.TrimPrefix(campo, "REC_")
	}
	if indice >= len(filas) {
		return "", false
	}
	fila := filas[indice]
	switch campo {
	case "SERIE":
		return fila.Serie, fila.Serie != ""
	case "INICIO":
		return strconv.FormatInt(int64(fila.Inicio), 10), fila.Inicio != 0
	case "FIN":
		return strconv.FormatInt(int64(fila.Fin), 10), fila.Fin != 0
	}
	return "", false
}

func alinear(s string, f campo) string {
	longitud := utf8.RuneCountInString(s)
	switch f.Alineacion {
	case "D":
		return strings.Repeat(" ", f.Num-longitud) + s
	case "C":
		izquierda := (f.Num - longitud) / 2
		return strings.Repeat(" ", izquierda) + s + strings.Repeat(" ", f.Num-longitud-izquierda)
	}
	return s + strings.Repeat(" ", f.Num-longitud)
}

func comprobarCampo(s string, maximo int) error {
	if err := comprobarSinControles(s); err != nil {
		return err
	}
	if _, err := charmap.ISO8859_1.NewEncoder().String(s); err != nil {
		return fmt.Errorf("carácter fuera de ISO-8859-1: %w", err)
	}
	if utf8.RuneCountInString(s) > maximo {
		return fmt.Errorf("valor excede %d posiciones", maximo)
	}
	return nil
}

func comprobarSinControles(s string) error {
	for _, r := range s {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return fmt.Errorf("carácter de control U+%04X en registro RIM", r)
		}
		if r == '\'' {
			return fmt.Errorf("comilla simple no admitida en un atributo RIM: %q", s)
		}
	}
	return nil
}

func importe(v int64) string {
	signo := ""
	var magnitud uint64
	if v < 0 {
		signo = "-"
		magnitud = uint64(-(v + 1)) + 1
	} else {
		magnitud = uint64(v)
	}
	euros := strconv.FormatUint(magnitud/100, 10)
	for i := len(euros) - 3; i > 0; i -= 3 {
		euros = euros[:i] + "." + euros[i:]
	}
	return fmt.Sprintf("%s%s,%02d", signo, euros, magnitud%100)
}

func porcentaje(v int64) string {
	signo := ""
	if v < 0 {
		signo = "-"
		v = -v
	}
	if v%10 == 0 {
		return fmt.Sprintf("%s%d,%02d", signo, v/1000, (v%1000)/10)
	}
	return fmt.Sprintf("%s%d,%03d", signo, v/1000, v%1000)
}
