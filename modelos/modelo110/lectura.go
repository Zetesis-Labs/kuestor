package modelo110

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/formatobila"
)

// Lectura es lo que se recupera de un fichero telemático del 110/111: la declaración, la
// presentación y el contexto con los que GenerarPresentacion lo vuelve a escribir idéntico,
// el nombre del fichero si venía en ZIP, el XML y los bytes leídos. El nombre de la entidad
// bancaria y el lugar y la fecha de firma no viajan en el telemático y quedan vacíos.
type Lectura struct {
	Declaracion  Declaracion
	Presentacion Presentacion
	Contexto     Contexto
	Nombre       string
	XML          []byte
	Original     []byte
}

var (
	patronImporte  = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{3})*,[0-9]{2}$`)
	patronAtributo = regexp.MustCompile(`([A-Z_]+)='([^']*)'`)
)

// LeerPresentacion lee el XML o ZIP telemático de una declaración del módulo y solo la
// acepta si lo leído regenera exactamente el mismo XML: un fichero de otra versión del
// módulo, o con datos que el paquete no escribe, se rechaza en vez de leerse a medias.
func LeerPresentacion(contenido []byte) (Lectura, error) {
	envio, err := formatobila.LeerEnvio(contenido)
	if err != nil {
		return Lectura{}, err
	}
	comunes := envio.Comunes
	if comunes["VERSION"] != versionXML {
		return Lectura{}, fmt.Errorf("XML BILA: versión de formato no admitida %q", comunes["VERSION"])
	}
	modelo := comunes["MOD"]
	if modelo != "110" && modelo != "111" {
		return Lectura{}, fmt.Errorf("XML BILA: modelo %s distinto de 110 y 111", modelo)
	}
	if len(envio.Declaraciones) != 1 {
		return Lectura{}, fmt.Errorf("XML BILA: presentación colectiva del %s no admitida", modelo)
	}
	ejercicio, err := strconv.Atoi(comunes["EJER"])
	if err != nil {
		return Lectura{}, fmt.Errorf("XML BILA: ejercicio %q", comunes["EJER"])
	}
	periodo, ok := periodoDelCodigo(modelo, comunes["PERIODO"])
	if !ok {
		return Lectura{}, fmt.Errorf("XML BILA: periodo %q no válido para el %s", comunes["PERIODO"], modelo)
	}
	rp, err := envio.Declaraciones[0].Unico("RP")
	if err != nil {
		return Lectura{}, err
	}
	campos, err := rp.Campos()
	if err != nil {
		return Lectura{}, err
	}
	host, err := hostDeclarante(envio.Host[0])
	if err != nil {
		return Lectura{}, err
	}
	d := Declaracion{
		Ejercicio:      ejercicio,
		Periodo:        periodo,
		Declarante:     Declarante{NIF: campos["NIFD"], Nombre: campos["NOMD"], DatosEspecificos: true, GranEmpresa: modelo == "111"},
		Filas:          map[Concepto]Fila{},
		Complementaria: campos["COMPLEMENTARIA"] == "X",
	}
	for _, def := range conceptos {
		f, err := filaLeida(campos, def.partidas)
		if err != nil {
			return Lectura{}, err
		}
		if !f.vacia() {
			d.Filas[def.concepto] = f
		}
	}
	if campos["IBAN_1"] != "" {
		d.CuentaIBAN = "ES"
		for i := 1; i <= 6; i++ {
			d.CuentaIBAN += campos[fmt.Sprintf("IBAN_%d", i)]
		}
	}
	d = Preparar(d)
	p := Presentacion{Idioma: host["Declaracion.IDIOMA"], Telematica: true}
	c, err := contextoLeido(comunes, campos["SELLOHOJA"], envio.Impresos[0])
	if err != nil {
		return Lectura{}, err
	}
	nombre := "bila-110." + modelo
	lectura := Lectura{XML: envio.XML, Original: envio.Original}
	if envio.EntradaZIP != "" {
		base := strings.TrimSuffix(envio.EntradaZIP, ".tmp")
		guion := strings.LastIndexByte(base, '_')
		if guion < 1 || base[guion+1:] != modelo {
			return Lectura{}, fmt.Errorf("ZIP BILA: entrada %q sin la extensión del %s", envio.EntradaZIP, modelo)
		}
		nombre = base[:guion] + "." + modelo
		lectura.Nombre = nombre
		c.FechaZIP, c.HoraZIP = envio.MomentoZIP.Format("02/01/2006"), envio.MomentoZIP.Format("15:04:05")
	}
	regenerado, err := GenerarPresentacion(d, nombre, p, c)
	if err != nil {
		return Lectura{}, fmt.Errorf("XML BILA: lo leído no regenera el fichero: %w", err)
	}
	if !bytes.Equal(regenerado.XML, envio.XML) {
		return Lectura{}, fmt.Errorf("XML BILA: lo leído no regenera el XML idéntico; el fichero no es de este módulo o trae datos que el paquete no escribe")
	}
	lectura.Declaracion, lectura.Presentacion, lectura.Contexto = d, p, c
	return lectura, nil
}

func periodoDelCodigo(modelo, codigo string) (string, bool) {
	for _, p := range periodosValidos(modelo) {
		if c, _ := CodigoPeriodo(p); c == codigo {
			return p, true
		}
	}
	return "", false
}

func hostDeclarante(reg formatobila.Nodo) (map[string]string, error) {
	if reg.XMLName.Local != "REG" || len(reg.Hijos) != 1 || reg.Hijos[0].XMLName.Local != "SUBREG" || reg.Hijos[0].Atributo("ORDEN") != "1" {
		return nil, fmt.Errorf("XML BILA: se espera un único registro HOST PDF110")
	}
	e, err := cargarEsquema()
	if err != nil {
		return nil, err
	}
	return formatobila.LeerHost(reg.Hijos[0].Texto, e.Host, "PDF110")
}

func filaLeida(campos map[string]string, partidas Partidas) (Fila, error) {
	var f Fila
	if s := campos[fmt.Sprintf("NUM%03d", partidas.Contribuyentes)]; s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return f, fmt.Errorf("XML BILA: contribuyentes %q de la partida %d", s, partidas.Contribuyentes)
		}
		f.Contribuyentes = n
	}
	var err error
	if f.Abonadas, err = importeLeido(campos, partidas.Abonadas); err != nil {
		return f, err
	}
	if f.Retenciones, err = importeLeido(campos, partidas.Retenciones); err != nil {
		return f, err
	}
	return f, nil
}

func importeLeido(campos map[string]string, partida int) (Centimos, error) {
	s := campos[fmt.Sprintf("PART%03d", partida)]
	if s == "" {
		return 0, nil
	}
	if !patronImporte.MatchString(s) {
		return 0, fmt.Errorf("XML BILA: importe %q de la partida %d", s, partida)
	}
	n, err := strconv.ParseInt(strings.NewReplacer(".", "", ",", "").Replace(s), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("XML BILA: importe %q de la partida %d", s, partida)
	}
	return Centimos(n), nil
}

func contextoLeido(comunes map[string]string, sello string, impresos formatobila.Nodo) (Contexto, error) {
	f, h := comunes["FCREAC"], comunes["HCREAC"]
	if len(f) != 8 || len(h) != 6 {
		return Contexto{}, fmt.Errorf("XML BILA: fecha y hora de creación %q %q", f, h)
	}
	c := Contexto{FechaGeneracion: f[6:] + "/" + f[4:6] + "/" + f[:4], HoraGeneracion: h[:2] + ":" + h[2:4] + ":" + h[4:], Sello: sello}
	if len(impresos.Hijos) == 0 || !strings.HasPrefix(impresos.Hijos[0].Texto, "DOC: ") {
		return Contexto{}, fmt.Errorf("XML BILA: los impresos no empiezan por el registro DOC")
	}
	doc := map[string]string{}
	for _, m := range patronAtributo.FindAllStringSubmatch(impresos.Hijos[0].Texto, -1) {
		doc[m[1]] = m[2]
	}
	c.Referencia = strings.TrimSpace(doc["REFERENCIA"])
	if doc["FECHA"] != c.FechaGeneracion || doc["HORA"] != c.HoraGeneracion {
		c.FechaImpresion, c.HoraImpresion = doc["FECHA"], doc["HORA"]
	}
	return c, nil
}
