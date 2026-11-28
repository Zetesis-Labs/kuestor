package impresioniva

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/phpdave11/gofpdf"
	"github.com/phpdave11/gofpdf/contrib/gofpdi"
	"golang.org/x/text/encoding/charmap"
)

//go:embed pdf.json
var esquemaPDF []byte

var pdfUnaVez sync.Once
var pdfEsquema struct {
	Modelos map[string]map[string][]paginaPDF `json:"modelos"`
}
var pdfError error

type campoPDF struct {
	campo
	Lista string `json:"lista"`
	Vital string `json:"vital"`
}
type paginaPDF struct {
	ID           string     `json:"id"`
	Vital        string     `json:"vital"`
	PlantillaCas string     `json:"plantilla_cas"`
	PlantillaEus string     `json:"plantilla_eus"`
	Especial     string     `json:"especial"`
	Campos       []campoPDF `json:"campos"`
}
type PedidoPDF struct {
	Tipo                                                 string
	Plantilla                                            []byte
	Borrador                                             bool
	RutaFichero, TamanoFichero, FechaFichero, FechaFirma string
}

// ErrDocumentoSinPaginas señala un documento que el módulo lista pero para el que pdf.json no
// define ninguna página, como HOJA_PDF en el 110: el módulo lo imprime vacío.
var ErrDocumentoSinPaginas = errors.New("PDF IVA: documento sin páginas")

// GenerarPDF compone las páginas del módulo IVA sobre su plantilla oficial exacta.
func GenerarPDF(declaraciones []Datos, contextos []Contexto, pedido PedidoPDF) ([]byte, error) {
	if len(declaraciones) == 0 || len(declaraciones) != len(contextos) {
		return nil, fmt.Errorf("PDF IVA: declaraciones y contextos incompletos")
	}
	d, c := declaraciones[0], contextos[0]
	if strings.TrimSpace(c.Sello) == "" {
		return nil, fmt.Errorf("PDF IVA: falta sello de generación")
	}
	if _, err := time.Parse("02/01/2006", c.Fecha); err != nil {
		return nil, fmt.Errorf("PDF IVA: fecha de generación inválida")
	}
	if pedido.Tipo == "NET_INS_IND" || pedido.Tipo == "NET_INS_COL" {
		if pedido.RutaFichero == "" || pedido.TamanoFichero == "" {
			return nil, fmt.Errorf("PDF IVA: faltan ruta o tamaño del fichero telemático")
		}
	}
	if c.Idioma != "C" && c.Idioma != "E" {
		return nil, fmt.Errorf("PDF IVA: idioma no admitido")
	}
	if pedido.Tipo == "NET_IMPRESO" {
		return nil, fmt.Errorf("PDF IVA: NET_IMPRESO es NOIMPRIMIBLE; sus registros se incluyen en el ZIP y la Sede imprime la hoja")
	}
	pf, conPerfil := perfiles[d.Modelo]
	if !conPerfil {
		return nil, fmt.Errorf("PDF IVA: modelo sin perfil de impresión: %s", d.Modelo)
	}
	if (strings.HasPrefix(pedido.Tipo, "PAPEL_") || pedido.Tipo == "HOJA_PDF") && !pedido.Borrador && !pf.papelOficial {
		return nil, fmt.Errorf("PDF IVA: impreso oficial no admitido para este ejercicio (570.GRV)")
	}
	if len(declaraciones) > 1 && pedido.Tipo != "NET_INS_COL" {
		return nil, fmt.Errorf("PDF IVA: el lote requiere NET_INS_COL")
	}
	if pedido.Tipo == "NET_INS_COL" && len(declaraciones) < 2 {
		return nil, fmt.Errorf("PDF IVA: la carátula colectiva requiere al menos dos declaraciones")
	}
	pdfUnaVez.Do(func() { pdfError = json.Unmarshal(esquemaPDF, &pdfEsquema) })
	if pdfError != nil {
		return nil, pdfError
	}
	ps := pdfEsquema.Modelos[d.Modelo][pedido.Tipo]
	if len(ps) == 0 {
		return nil, fmt.Errorf("%w: %s para %s", ErrDocumentoSinPaginas, pedido.Tipo, d.Modelo)
	}
	huella, conocida := pf.plantillas[c.PlantillaPDF]
	if !conocida {
		return nil, fmt.Errorf("PDF IVA: nombre de plantilla desconocido")
	}
	if fmt.Sprintf("%x", sha256.Sum256(pedido.Plantilla)) != huella {
		return nil, fmt.Errorf("PDF IVA: huella de plantilla no reconocida")
	}
	for i, dd := range declaraciones {
		cc := contextos[i]
		if dd.Modelo != d.Modelo || dd.Ejercicio != d.Ejercicio || dd.Periodo != d.Periodo || cc.Idioma != c.Idioma || cc.PlantillaPDF != c.PlantillaPDF {
			return nil, fmt.Errorf("PDF IVA: lote heterogéneo")
		}
		declaraciones[i] = pf.datosPDF(dd, cc, pedido, len(declaraciones), i+1)
	}
	pdf := gofpdf.NewCustom(&gofpdf.InitType{OrientationStr: "P", UnitStr: "pt", Size: gofpdf.SizeType{Wd: 595.27563, Ht: 841.88977}})
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetCompression(false)
	lector := io.ReadSeeker(bytes.NewReader(pedido.Plantilla))
	importador := gofpdi.NewImporter()
	for _, p := range ps {
		if !paginaActiva(p, declaraciones[0], c) {
			continue
		}
		num := p.PlantillaCas
		if c.Idioma == "E" {
			num = p.PlantillaEus
		}
		pagina, err := strconv.Atoi(num)
		if err != nil {
			return nil, fmt.Errorf("PDF IVA: página de plantilla inválida: %w", err)
		}
		plantilla, err := importarPagina(importador, pdf, &lector, pagina)
		if err != nil {
			return nil, err
		}
		cantidad := 1
		if p.Especial == "L" {
			cantidad = (len(declaraciones) + 49) / 50
		}
		for pag := 0; pag < cantidad; pag++ {
			pdf.AddPage()
			importador.UseImportedTemplate(pdf, plantilla, 0, -0.11023, 595, 842)
			pdf.SetFont("Courier", "", 8)
			for _, f := range p.Campos {
				if f.Lista != "" {
					fin := min((pag+1)*50, len(declaraciones))
					for i := pag * 50; i < fin; i++ {
						ff := f.campo
						ff.PY += (i - pag*50) * 225
						if err := pintarCampoPDF(pdf, declaraciones[i], contextos[i], ff, pedido.Borrador, pf.imagenesOmitidas); err != nil {
							return nil, err
						}
					}
				} else if err := pintarCampoPDF(pdf, declaraciones[0], c, f.campo, pedido.Borrador, pf.imagenesOmitidas); err != nil {
					return nil, err
				}
			}
			if pedido.Borrador {
				marcaBorradorPDF(pdf)
			}
		}
	}
	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, fmt.Errorf("PDF IVA: %w", err)
	}
	return salida.Bytes(), nil
}

func pintarCampoPDF(pdf *gofpdf.Fpdf, d Datos, c Contexto, f campo, borrador, imagenesOmitidas bool) error {
	if borrador && f.Propiedad == "PDF_BMP_01" {
		return nil
	}
	f.truncar = true
	valor, ok, err := valorCampo(d, c, f)
	if err != nil {
		return fmt.Errorf("PDF IVA %s.%s: %w", f.Objeto, f.Propiedad, err)
	}
	if !ok {
		return nil
	}
	if f.Tipo == "B" || f.Tipo == "B2" {
		if imagenesOmitidas {
			return nil
		}
		return fmt.Errorf("PDF IVA: imagen codificada inesperada en %s", f.Propiedad)
	}
	texto, err := charmap.Windows1252.NewEncoder().String(valor)
	if err != nil {
		return err
	}
	x := float64(f.PX)/20 + float64(f.Num)*4.95 + 13 - pdf.GetStringWidth(texto)
	y := float64(f.PY)/20 + 23.88977
	pdf.Text(x, y, texto)
	return nil
}

func datosPDF(d Datos, c Contexto, p PedidoPDF, total, indice int) Datos {
	d.Otros = maps.Clone(d.Otros)
	if d.Otros == nil {
		d.Otros = map[string]string{}
	}
	o := d.Otros
	if p.Borrador {
		o["Otros.PDF_BMP_01"] = "generado"
	}
	o["Xmlimp.XML_MODELO"] = d.Modelo
	o["Xmlimp.XML_NIF"] = d.NIF
	o["Xmlimp.XML_NOMBRE"] = d.Nombre
	o["Xmlimp.XML_VERSION"] = c.VersionOrigen
	o["Otros.SELLODIGITAL"] = c.Sello
	o["Xmlimp.XML_NOM_FIC_AJUSTADO"] = p.RutaFichero
	if ruta := []rune(p.RutaFichero); len(ruta) > 55 {
		o["Xmlimp.XML_NOM_FIC_AJUSTADO"] = "..." + string(ruta[len(ruta)-52:])
	}
	o["Xmlimp.XML_FIC_TAM"] = p.TamanoFichero
	o["Xmlimp.FECHA_INT"] = p.FechaFichero
	if p.FechaFichero == "" {
		o["Xmlimp.FECHA_INT"] = c.Fecha
	}
	o["Xmlimp.NUM_DECL"] = strconv.Itoa(total)
	o["Xmlimp.NUM_LIST"] = strconv.Itoa(indice)
	o["Xmlimp.XML_PERIODO"] = descripcionPeriodo(d.Periodo, c.Idioma)
	o["Declaracion.PER_DES"] = o["Xmlimp.XML_PERIODO"]
	o["Declaracion.EJERCICIO"] = strconv.Itoa(d.Ejercicio)
	o["Declaracion.FIRMA_FEC"] = p.FechaFirma
	if d.Modelo == "303" {
		o["Declarante.ACT_EPI"] = o["Declarante.AP_EPIG"]
	}
	resultado, totalClave, compensar, devolver, ingresar, marca, complementaria := "36", "43", "38", "39", "40", "37", "1"
	if d.Modelo == "390" {
		resultado, totalClave, compensar, devolver, ingresar, marca, complementaria = "110", "117", "112", "113", "114", "111", "2"
	}
	valor := d.Casillas[totalClave].Centimos
	if valor == 0 {
		valor = d.Casillas[resultado].Centimos
	}
	if valor != 0 {
		o["Xmlimp.RESULTADO"] = importe(valor)
	}
	tipo := "Z"
	if d.Casillas[compensar].Centimos != 0 {
		tipo = "C"
	} else if d.Casillas[ingresar].Centimos != 0 {
		tipo = "I"
	} else if d.Casillas[devolver].Centimos != 0 {
		tipo = "D"
	} else if d.Marcas[marca] {
		tipo = "S"
	}
	o["Xmlimp.TIPO_RESULTADO"] = tipo
	o["Xmlimp.TIPO_DEC"] = "Normal"
	if d.Marcas[complementaria] {
		o["Xmlimp.TIPO_DEC"] = "Complementaria"
	}
	if c.Idioma == "E" {
		o["Xmlimp.TIPO_DEC"] = "Arrunta"
		if d.Marcas[complementaria] {
			o["Xmlimp.TIPO_DEC"] = "Osagarria"
		}
	}
	if tipo == "I" || tipo == "D" {
		var cuenta []string
		for i := 1; i <= 6; i++ {
			if s := o[fmt.Sprintf("Declarante.CODIBAN%d", i)]; s != "" {
				cuenta = append(cuenta, s)
			}
		}
		if len(cuenta) == 6 {
			o["Xmlimp.FORMA_PAGO"] = strings.Join(cuenta, "-")
		} else if tipo == "I" {
			o["Xmlimp.FORMA_PAGO"] = "387.MEN"
			if indice > 1 {
				o["Xmlimp.FORMA_PAGO"] = "Carta de pago"
				if c.Idioma == "E" {
					o["Xmlimp.FORMA_PAGO"] = "Ordain-gutuna"
				}
			}
		}
	}
	if strings.HasPrefix(p.Tipo, "PAPEL_") {
		o["Otros.EJEMPLAR"] = "Ejemplar para el interesado/a"
		if p.Tipo == "PAPEL_IMPRESO_ADM" {
			o["Otros.EJEMPLAR"] = "Ejemplar para la administración"
		}
		if c.Idioma == "E" {
			o["Otros.EJEMPLAR"] = "Interesatuarentzako alea"
			if p.Tipo == "PAPEL_IMPRESO_ADM" {
				o["Otros.EJEMPLAR"] = "ADMINISTRAZIOArentzako alea"
			}
		}
	}
	return d
}

func datosFicheroPDF(d Datos, c Contexto, p PedidoPDF, total, _ int) Datos {
	d.Otros = maps.Clone(d.Otros)
	if d.Otros == nil {
		d.Otros = map[string]string{}
	}
	if p.RutaFichero == "" && p.TamanoFichero == "" {
		return d
	}
	o := d.Otros
	o["Xmlimp.XML_FIC_NOM"] = p.RutaFichero
	o["Xmlimp.XML_NOM_FIC_AJUSTADO"] = p.RutaFichero
	if ruta := []rune(p.RutaFichero); len(ruta) > 55 {
		o["Xmlimp.XML_NOM_FIC_AJUSTADO"] = "..." + string(ruta[len(ruta)-52:])
	}
	o["Xmlimp.XML_FIC_TAM"] = p.TamanoFichero
	o["Xmlimp.XML_FIC_FECHA"] = p.FechaFichero
	if p.FechaFichero == "" {
		o["Xmlimp.XML_FIC_FECHA"] = c.Fecha
	}
	o["Xmlimp.XML_NUM_DEC"] = strconv.Itoa(total)
	return d
}

func descripcionPeriodo(p, idioma string) string {
	if p == "0A" || p == "0" || p == "ANUAL" {
		if idioma == "E" {
			return "Urtekoa"
		}
		return "Anual"
	}
	if strings.HasSuffix(p, "T") {
		n, _ := strconv.Atoi(strings.TrimSuffix(p, "T"))
		if n >= 1 && n <= 4 {
			if idioma == "E" {
				return []string{"Lehenengo hiruhilekoa", "Bigarren hiruhilekoa", "Hirugarren hiruhilekoa", "Laugarren hiruhilekoa"}[n-1]
			}
			return []string{"Primer trimestre", "Segundo trimestre", "Tercer trimestre", "Cuarto trimestre"}[n-1]
		}
	}
	n, _ := strconv.Atoi(strings.TrimSuffix(p, "M"))
	if n >= 1 && n <= 12 {
		if idioma == "E" {
			return []string{"Urtarrila", "Otsaila", "Martxoa", "Apirila", "Maiatza", "Ekaina", "Uztaila", "Abuztua", "Iraila", "Urria", "Azaroa", "Abendua"}[n-1]
		}
		return []string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"}[n-1]
	}
	return p
}

func marcaBorradorPDF(pdf *gofpdf.Fpdf) {
	pdf.SetFont("Helvetica", "I", 18)
	for i, texto := range []string{"Ejemplar no válido para su presentación", "Ale honek ez du balio aurkezteko", "Ejemplar no válido para su presentación"} {
		texto, _ = charmap.Windows1252.NewEncoder().String(texto)
		y := float64((i + 1) * 180)
		pdf.TransformBegin()
		pdf.TransformRotate(math.Mod(25*180/math.Pi, 360), 150, y)
		pdf.Text(150, y, texto)
		pdf.TransformEnd()
	}
}

func paginaActiva(p paginaPDF, d Datos, c Contexto) bool {
	if p.Vital == "S" {
		return true
	}
	for _, f := range p.Campos {
		if f.Vital != "S" {
			continue
		}
		s, ok, err := valorCampo(d, c, f.campo)
		if err != nil {
			return true
		}
		if ok && strings.Trim(s, " 0.,") != "" {
			return true
		}
	}
	return false
}
