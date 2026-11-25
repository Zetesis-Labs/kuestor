package modelo110

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/impresioniva"
)

// Nombre de la plantilla oficial de impresión del módulo, común a 110 y 111.
const PlantillaPDF = "YTM11019.PDF"

// TipoDocumentoPDF es uno de los documentos que el módulo lista al imprimir.
type TipoDocumentoPDF string

// Documentos del módulo. NET_IMPRESO solo existe como registros RIM dentro del fichero
// telemático (la Sede imprime esa hoja); HOJA_PDF figura en la lista de impresión en papel
// y en borrador pero no tiene páginas: el módulo lo imprime vacío.
const (
	DocumentoNetImpreso          TipoDocumentoPDF = "NET_IMPRESO"
	DocumentoNetInsIndividual    TipoDocumentoPDF = "NET_INS_IND"
	DocumentoPapelInteresado     TipoDocumentoPDF = "PAPEL_IMPRESO_INT"
	DocumentoPapelAdministracion TipoDocumentoPDF = "PAPEL_IMPRESO_ADM"
	DocumentoHojaPDF             TipoDocumentoPDF = "HOJA_PDF"
)

// DocumentoPDF es el pedido de un documento: tipo, plantilla oficial (se comprueba su
// huella), presentación y contexto de generación. Idioma y Borrador prevalecen sobre los de
// Presentacion cuando se indican; Telematica se deduce del tipo. RutaFichero y TamanoFichero
// (en bytes) identifican el fichero telemático en la hoja informativa NET_INS_IND.
type DocumentoPDF struct {
	Tipo          TipoDocumentoPDF
	Idioma        string
	Borrador      bool
	Plantilla     []byte
	Presentacion  Presentacion
	Contexto      Contexto
	RutaFichero   string
	TamanoFichero int64
}

// TiposDocumentoPDF devuelve los documentos que el módulo imprime para una presentación, en
// su orden: la hoja informativa en telemático, el ejemplar del interesado con marca de agua
// en borrador y los ejemplares para la administración y el interesado en papel. HOJA_PDF se
// lista como el módulo, sin páginas.
func TiposDocumentoPDF(p Presentacion) []TipoDocumentoPDF {
	switch {
	case p.Telematica:
		return []TipoDocumentoPDF{DocumentoNetInsIndividual}
	case p.Borrador:
		return []TipoDocumentoPDF{DocumentoHojaPDF, DocumentoPapelInteresado}
	}
	return []TipoDocumentoPDF{DocumentoPapelAdministracion, DocumentoHojaPDF, DocumentoPapelInteresado}
}

func (pedido DocumentoPDF) presentacion() Presentacion {
	p := pedido.Presentacion
	if pedido.Idioma != "" {
		p.Idioma = pedido.Idioma
	}
	p.Borrador = p.Borrador || pedido.Borrador
	p.Telematica = strings.HasPrefix(string(pedido.Tipo), "NET_")
	return p
}

func ejemplar(tipo TipoDocumentoPDF) (string, string) {
	switch tipo {
	case DocumentoPapelAdministracion:
		return "Ejemplar para la Entidad Colaboradora/Administración", "Erakunde laguntzailearentzako/Administrazioarentzako alea"
	case DocumentoPapelInteresado:
		return "Ejemplar para el Interesado", ""
	}
	return "", ""
}

// TamanoConMiles escribe un tamaño en bytes como lo imprime la hoja informativa: con coma
// de millar.
func TamanoConMiles(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func datosImpresion(d Declaracion, v map[string]string, p Presentacion, c Contexto, indice int) (impresioniva.Datos, impresioniva.Contexto, error) {
	datos := impresioniva.Datos{Modelo: d.Modelo(), Ejercicio: d.Ejercicio, Periodo: d.Periodo, NIF: d.Declarante.NIF, Nombre: SinTildes(d.Declarante.Nombre),
		Casillas: map[string]impresioniva.Valor{}, Enteros: map[string]int64{}, Otros: map[string]string{}}
	for _, partida := range d.Valores() {
		clave := strconv.Itoa(partida.Numero)
		if partida.Contador {
			datos.Enteros[clave] = partida.Entero
		} else {
			datos.Casillas[clave] = impresioniva.Valor{Centimos: partida.Entero, Presente: true}
		}
	}
	campos, err := impresioniva.CamposOtros(datos.Modelo)
	if err != nil {
		return impresioniva.Datos{}, impresioniva.Contexto{}, err
	}
	for _, k := range campos {
		if x := v[k]; x != "" {
			datos.Otros[k] = x
		}
	}
	fecha, hora := c.FechaImpresion, c.HoraImpresion
	if fecha == "" && hora == "" {
		fecha, hora = c.FechaGeneracion, c.HoraGeneracion
	}
	contexto := impresioniva.Contexto{Idioma: p.Idioma, Fecha: fecha, Hora: hora, Sello: c.Sello, Referencia: c.Referencia, VersionOrigen: VersionModulo, PlantillaPDF: PlantillaPDF, Indice: indice}
	return datos, contexto, nil
}

func datosDocumento(d Declaracion, pedido DocumentoPDF) (impresioniva.Datos, impresioniva.Contexto, error) {
	if inc := Validar(d); len(inc) != 0 {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("declaración inválida: %v", inc)
	}
	p := pedido.presentacion()
	if inc := Errores(ValidarImpresion(d, p)); len(inc) != 0 {
		return impresioniva.Datos{}, impresioniva.Contexto{}, fmt.Errorf("el módulo de impresión rechaza la declaración: %v", inc)
	}
	v, err := d.valores(p, pedido.Contexto)
	if err != nil {
		return impresioniva.Datos{}, impresioniva.Contexto{}, err
	}
	datos, contexto, err := datosImpresion(d, v, p, pedido.Contexto, 1)
	if err != nil {
		return impresioniva.Datos{}, impresioniva.Contexto{}, err
	}
	for k, x := range v {
		if x != "" && !strings.HasPrefix(k, "TablaPartidasOUT55.") {
			datos.Otros[k] = x
		}
	}
	datos.Otros["Otros.EJEMPLAR"], datos.Otros["Otros.EJEMPLAR_ADMIN_EUS"] = ejemplar(pedido.Tipo)
	return datos, contexto, nil
}

func registrosImpresion(d Declaracion, v map[string]string, p Presentacion, c Contexto) ([]string, error) {
	datos, contexto, err := datosImpresion(d, v, p, c, 1)
	if err != nil {
		return nil, err
	}
	return impresioniva.GenerarRIM(datos, contexto)
}

// GenerarRegistrosImpresion devuelve los registros RIM de la hoja NET_IMPRESO que el módulo
// incluye en la sección IMPRESOS del fichero telemático.
func GenerarRegistrosImpresion(d Declaracion, p Presentacion, c Contexto) ([]string, error) {
	if inc := Validar(d); len(inc) != 0 {
		return nil, fmt.Errorf("declaración inválida: %v", inc)
	}
	p.Telematica = true
	v, err := d.valores(p, c)
	if err != nil {
		return nil, err
	}
	return registrosImpresion(d, v, p, c)
}
