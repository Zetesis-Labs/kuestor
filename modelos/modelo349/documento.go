package modelo349

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"github.com/phpdave11/gofpdf"
	"github.com/phpdave11/gofpdf/contrib/gofpdi"
	"golang.org/x/text/encoding/charmap"
)

// TipoDocumentoPDF identifica una de las salidas definidas por YB20349D 1.1.5.
type TipoDocumentoPDF string

const (
	DocumentoHojaPDF          TipoDocumentoPDF = "HOJA_PDF"
	DocumentoSoporte          TipoDocumentoPDF = "SOPORTE"
	DocumentoNetImpreso       TipoDocumentoPDF = "NET_IMPRESO"
	DocumentoNetInsColectivo  TipoDocumentoPDF = "NET_INS_COL"
	DocumentoNetInsIndividual TipoDocumentoPDF = "NET_INS_IND"
	DocumentoPapelDeclarante  TipoDocumentoPDF = "PAPEL_IMPRESO_DECLAR"
	DocumentoPapelPresentador TipoDocumentoPDF = "PAPEL_IMPRESO_PRESEN"
)

// ContextoDocumento recoge datos que aporta la presentación o su soporte externo.
type ContextoDocumento struct {
	FechaFirma           string
	LocalidadFirma       string
	FechaGeneracion      string
	HoraGeneracion       string
	FechaCreacionFichero string
	HoraCreacionFichero  string
	FechaCreacionZIP     string
	HoraCreacionZIP      string
	ReferenciaImpresion  string
	SelloElectronico     string
	FechaEnvio           string
	HoraEnvio            string
	NumeroEnvio          string
	NumeroLiquidacion    string
	NombreFichero        string
	RutaFichero          string
	FechaFichero         string
	TamanoFichero        string
}

// DocumentoPDF fija la modalidad, idioma y plantilla externa exacta del módulo.
type DocumentoPDF struct {
	Tipo      TipoDocumentoPDF
	Idioma    string
	Plantilla []byte
	Borrador  bool
	Contexto  ContextoDocumento
}

// LotePresentacion representa una presentación colectiva con su presentador y declarantes.
type LotePresentacion struct {
	Presentador   Presentador
	Declaraciones []Declaracion
}

const huellaPlantilla349 = "ecee8a38c594df57adf4fb6909de0101984cd98d826c83a6b2dbedadb829f51e"

// GenerarRegistrosImpresion prepara las líneas RIM de la hoja telemática 34921.
func GenerarRegistrosImpresion(d Declaracion, pedido DocumentoPDF) ([]string, error) {
	return generarRegistrosImpresion(d, pedido, 1, false, false)
}

// GenerarRegistrosImpresionColectivo devuelve un documento RIM por cada sujeto,
// primero el presentador y luego los declarantes, como los REG de BFANET.
func GenerarRegistrosImpresionColectivo(lote LotePresentacion, pedido DocumentoPDF) ([][]string, error) {
	contextos := make([]ContextoDocumento, len(lote.Declaraciones)+1)
	for i := range contextos {
		contextos[i] = pedido.Contexto
	}
	return generarRegistrosImpresionColectivo(lote, pedido, contextos)
}

func generarRegistrosImpresionColectivo(lote LotePresentacion, pedido DocumentoPDF, contextos []ContextoDocumento) ([][]string, error) {
	if len(lote.Declaraciones) < 2 {
		return nil, fmt.Errorf("RIM colectivo 349: se requieren al menos dos declarantes")
	}
	if incidencias := validarPresentador(lote.Presentador); len(incidencias) != 0 {
		return nil, fmt.Errorf("RIM colectivo 349: presentador inválido: %s (%s)", incidencias[0].Codigo, incidencias[0].Campo)
	}
	if lote.Presentador.NumeroDeclarantes != len(lote.Declaraciones) {
		return nil, fmt.Errorf("RIM colectivo 349: número de declarantes incoherente")
	}
	registros := 0
	for _, d := range lote.Declaraciones {
		registros += len(d.Operaciones) + cuentaRegistrosRectificacion(d.Rectificaciones)
	}
	if lote.Presentador.NumeroRegistros != registros {
		return nil, fmt.Errorf("RIM colectivo 349: número de registros incoherente")
	}
	for _, d := range lote.Declaraciones {
		if d.Ejercicio != lote.Declaraciones[0].Ejercicio || d.Periodo != lote.Declaraciones[0].Periodo {
			return nil, fmt.Errorf("RIM colectivo 349: ejercicio o período distintos")
		}
	}
	var todos [][]string
	for indice := 0; indice <= len(lote.Declaraciones); indice++ {
		var d Declaracion
		if indice == 0 {
			d = Declaracion{
				Ejercicio: lote.Declaraciones[0].Ejercicio, Periodo: lote.Declaraciones[0].Periodo,
				Declarante: Declarante{NIF: lote.Presentador.NIF, NombreCompleto: lote.Presentador.NombreCompleto,
					Contacto: lote.Presentador.Contacto},
			}
		} else {
			d = lote.Declaraciones[indice-1]
		}
		d.Presentador = &lote.Presentador
		pedido.Contexto = contextos[indice]
		lineas, err := generarRegistrosImpresion(d, pedido, indice+1, true, indice == 0)
		if err != nil {
			return nil, err
		}
		todos = append(todos, lineas)
	}
	return todos, nil
}

func generarRegistrosImpresion(d Declaracion, pedido DocumentoPDF, indice int, colectiva, esPresentador bool) ([]string, error) {
	if d.Ejercicio != 2026 || pedido.Tipo != DocumentoNetImpreso || (pedido.Idioma != "C" && pedido.Idioma != "E") {
		return nil, fmt.Errorf("RIM 349: ejercicio, tipo o idioma no admitido")
	}
	if !colectiva && d.Presentador != nil && d.Presentador.NumeroDeclarantes > 1 {
		return nil, fmt.Errorf("RIM 349: la presentación colectiva requiere el lote completo de declarantes")
	}
	totales, err := CalcularTotales(d)
	if err != nil {
		return nil, err
	}
	if d.Totales != totales {
		return nil, fmt.Errorf("RIM 349: totales distintos del detalle")
	}
	if incidencias := Validar(d); !esPresentador && len(incidencias) != 0 {
		return nil, fmt.Errorf("RIM 349: declaración inválida: %s", incidencias[0].Codigo)
	}
	c := pedido.Contexto
	if c.FechaGeneracion == "" || c.HoraGeneracion == "" || c.SelloElectronico == "" {
		return nil, fmt.Errorf("RIM 349: falta fecha, hora o sello de generación")
	}
	var campos []string
	agregar := func(px, py int, valor string, contador, numero string) {
		if valor == "" {
			return
		}
		campos = append(campos, fmt.Sprintf("CAM: PX='%d' PY='%d' VALOR='%s' TIPO='TXT' PARTIDA_CONTADOR='%s' PARTIDA_NUMERO='%s' PARTIDA_SECUENCIA='0' PARTIDA_TIPO='' PAGINA_DESGLOSE='0' TAG='' LISTA_MARCA='' LISTA_ID='' LISTA_TIPO='' LISTA_FTO_COMUN=''", px, py, valor, contador, numero))
	}
	marcador := fmt.Sprintf("$%04d$", indice)
	agregar(8935, 2405, "("+marcador+"NUM_LIQUIDACION$)", "1585", "0")
	agregar(525, 3100, fmt.Sprint(d.Ejercicio), "25", "0")
	agregar(1605, 3100, "("+marcador+"PERIODO$)", "1589", "0")
	if d.CambioPeriodo != "" {
		agregar(8135, 3100, "X", "913", "0")
	}
	if d.Modalidad.Sustitutiva {
		agregar(10225, 3120, "X", "928", "0")
	}
	agregar(410, 4200, d.Declarante.NIF, "28", "0")
	agregar(2570, 4200, fmt.Sprintf("%-40s", documentoNombre(d, false)), "29", "0")
	if d.Declarante.Contacto != nil {
		agregar(2570, 4900, fmt.Sprintf("%-40s", d.Declarante.Contacto.NombreCompleto), "37", "0")
		agregar(410, 5430, d.Declarante.Contacto.Telefono, "36", "0")
		if d.Declarante.Contacto.Correo != "" {
			agregar(2570, 5430, fmt.Sprintf("%-40s", d.Declarante.Contacto.Correo), "38", "0")
		}
	}
	if !esPresentador && d.Totales.NumeroOperaciones != 0 {
		agregar(8600, 6290, fmt.Sprintf("%20d", d.Totales.NumeroOperaciones), "30", "0")
		agregar(8600, 6640, fmt.Sprintf("%20s", importeDocumento(d.Totales.BaseOperaciones)), "99901", "31")
	}
	if !esPresentador && d.Totales.NumeroRectificaciones != 0 {
		agregar(8600, 7010, fmt.Sprintf("%20d", d.Totales.NumeroRectificaciones), "34", "0")
		agregar(8600, 7395, fmt.Sprintf("%20s", importeDocumento(d.Totales.BaseRectificaciones)), "99902", "78")
	}
	if d.Declarante.Representante != nil {
		r := d.Declarante.Representante
		agregar(410, 9905, r.NIF, "148", "0")
		agregar(2495, 9905, fmt.Sprintf("%-40s", r.NombreCompleto), "149", "0")
		agregar(410, 10190, r.Telefono, "94", "0")
	}
	if esPresentador {
		agregar(8585, 8395, fmt.Sprintf("%20d", d.Presentador.NumeroDeclarantes), "933", "0")
		agregar(8585, 8730, fmt.Sprintf("%20d", d.Presentador.NumeroRegistros), "934", "0")
		agregar(7100, 11710, "X", "144", "0")
	} else if colectiva {
		agregar(7100, 12070, "X", "145", "0")
	} else if d.Presentador == nil {
		agregar(7100, 11355, "X", "143", "0")
	} else {
		agregar(8585, 8395, fmt.Sprintf("%20d", d.Presentador.NumeroDeclarantes), "144", "0")
		agregar(8585, 8730, fmt.Sprintf("%20d", d.Presentador.NumeroRegistros), "145", "0")
		agregar(7100, 11710, "X", "146", "0")
	}
	agregar(6280, 13285, "("+marcador+"SELLO_ELECTRONICO$)", "1583", "0")
	agregar(1220, 13287, "("+marcador+"FECHA_ENVIO$)", "1584", "0")
	agregar(4130, 13287, "("+marcador+"HORA_ENVIO$)", "1590", "0")
	agregar(5315, 13287, "("+marcador+"NUM_ENVIO$)", "1588", "0")
	agregar(7500, 15015, fmt.Sprintf("%-15s", c.SelloElectronico), "915", "0")
	agregar(9100, 15015, fmt.Sprintf("%-15s", "V1.1.5 2-2020"), "1003", "0")
	pagina, _ := paginaDocumento(DocumentoNetImpreso, pedido.Idioma)
	sufijo := pedido.Idioma
	resultado := []string{
		fmt.Sprintf("DOC: CODIGO_APLICACION='YBM34920' VERSION_APLICACION='V5101' VERSION_LIBRERIA='1.0.1' TIPO_EJEMPLAR='I' REFERENCIA='%10s' FECHA='%s' HORA='%s' PLANTILLA_PDF='YBM34920\\V5101\\YB34920.pdf'", c.ReferenciaImpresion, c.FechaGeneracion, c.HoraGeneracion),
		fmt.Sprintf("PAG: COD_PAGINA='YB34921%s' PREIMPRESO_WMF='C:\\BFA\\MOD_349\\XXXX\\MODIMP\\_WMF\\YB34921%s.WMF' NUM_CAMPOS='%d' NUM_HOJA='2' DESCRIPCION='Datos de la Declaración' GRUPO='' ID_CONTENIDO='' ORIENTACION='V' ESPECIAL='NOIMPRIMIBLE' IDENTIFICATIVO='34921' ID_PAG_FTO_COMUN='2' NUM_PAGINA='%d'", sufijo, sufijo, len(campos), pagina),
	}
	return append(resultado, campos...), nil
}

// GenerarDocumentoPDF compone una hoja del 349 sobre la plantilla oficial 2026.
func GenerarDocumentoPDF(d Declaracion, pedido DocumentoPDF) ([]byte, error) {
	if d.Ejercicio == 2026 && pedido.Tipo == DocumentoPapelPresentador {
		return nil, fmt.Errorf("impreso de presentador en papel 349/2026 no accesible (908.GRV)")
	}
	if d.Ejercicio == 2026 && !pedido.Borrador && esPapel(pedido.Tipo) {
		return nil, fmt.Errorf("impreso en papel 349/2026 no admitido fuera del borrador (908.GRV)")
	}
	return generarPaginasPDF(d, pedido, []TipoDocumentoPDF{pedido.Tipo})
}

// GenerarImpresoPDF reúne las hojas de declarante, códigos y soporte del recorrido en papel.
func GenerarImpresoPDF(d Declaracion, pedido DocumentoPDF) ([]byte, error) {
	if d.Ejercicio == 2026 && !pedido.Borrador {
		return nil, fmt.Errorf("impreso en papel 349/2026 no admitido fuera del borrador (908.GRV)")
	}
	return generarPaginasPDF(d, pedido, []TipoDocumentoPDF{DocumentoPapelDeclarante, DocumentoHojaPDF, DocumentoSoporte})
}

// GenerarImpresoColectivoPDF compone dos hojas por declarante y una hoja de soporte.
func GenerarImpresoColectivoPDF(lote LotePresentacion, pedido DocumentoPDF) ([]byte, error) {
	if !pedido.Borrador || len(lote.Declaraciones) < 2 {
		return nil, fmt.Errorf("borrador colectivo 349: se requieren al menos dos declarantes")
	}
	if incidencias := validarPresentador(lote.Presentador); len(incidencias) != 0 {
		return nil, fmt.Errorf("borrador colectivo 349: presentador inválido: %s (%s)", incidencias[0].Codigo, incidencias[0].Campo)
	}
	if pedido.Contexto.SelloElectronico == "" {
		return nil, fmt.Errorf("borrador colectivo 349: falta sello de generación")
	}
	if pedido.Idioma != "C" && pedido.Idioma != "E" {
		return nil, fmt.Errorf("idioma PDF %q no admitido", pedido.Idioma)
	}
	h := sha256.Sum256(pedido.Plantilla)
	if hex.EncodeToString(h[:]) != huellaPlantilla349 {
		return nil, fmt.Errorf("huella de plantilla PDF no reconocida")
	}
	if lote.Presentador.NumeroDeclarantes != len(lote.Declaraciones) {
		return nil, fmt.Errorf("borrador colectivo 349: número de declarantes incoherente")
	}
	base := lote.Declaraciones[0]
	registros := 0
	for _, d := range lote.Declaraciones {
		if d.Ejercicio != 2026 || d.Ejercicio != base.Ejercicio || d.Periodo != base.Periodo {
			return nil, fmt.Errorf("borrador colectivo 349: ejercicio o período distintos")
		}
		totales, err := CalcularTotales(d)
		if err != nil {
			return nil, err
		}
		if totales != d.Totales {
			return nil, fmt.Errorf("borrador colectivo 349: totales distintos del detalle")
		}
		if incidencias := Validar(d); len(incidencias) != 0 {
			return nil, fmt.Errorf("borrador colectivo 349: declaración inválida: %s", incidencias[0].Codigo)
		}
		registros += len(d.Operaciones) + cuentaRegistrosRectificacion(d.Rectificaciones)
	}
	if lote.Presentador.NumeroRegistros != registros {
		return nil, fmt.Errorf("borrador colectivo 349: número de registros incoherente")
	}
	pdf := gofpdf.New("P", "pt", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	lector := io.ReadSeeker(bytes.NewReader(pedido.Plantilla))
	importador := gofpdi.NewImporter()
	agregar := func(d Declaracion, tipo TipoDocumentoPDF) error {
		pagina, err := paginaDocumento(tipo, pedido.Idioma)
		if err != nil {
			return err
		}
		pantalla := importador.ImportPageFromStream(pdf, &lector, pagina, "/MediaBox")
		pdf.AddPage()
		importador.UseImportedTemplate(pdf, pantalla, 0, 0, 595, 842)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFont("Helvetica", "", 8)
		pedido.Tipo = tipo
		pintarDocumento(pdf, d, pedido)
		marcaBorrador(pdf)
		return nil
	}
	for _, d := range lote.Declaraciones {
		if err := agregar(d, DocumentoPapelDeclarante); err != nil {
			return nil, err
		}
		if err := agregar(d, DocumentoHojaPDF); err != nil {
			return nil, err
		}
	}
	base.Presentador = &lote.Presentador
	base.Totales.NumeroOperaciones = registros
	base.Totales.NumeroRectificaciones = 0
	if err := agregar(base, DocumentoSoporte); err != nil {
		return nil, err
	}
	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, fmt.Errorf("generar borrador colectivo 349: %w", err)
	}
	return salida.Bytes(), nil
}

// GenerarCaratulaColectivaPDF compone el resumen informativo de un envío colectivo.
func GenerarCaratulaColectivaPDF(lote LotePresentacion, pedido DocumentoPDF) ([]byte, error) {
	if pedido.Tipo != DocumentoNetInsColectivo || len(lote.Declaraciones) < 2 {
		return nil, fmt.Errorf("carátula colectiva 349: tipo o lote inválido")
	}
	if incidencias := validarPresentador(lote.Presentador); len(incidencias) != 0 {
		return nil, fmt.Errorf("carátula colectiva 349: presentador inválido: %s (%s)", incidencias[0].Codigo, incidencias[0].Campo)
	}
	if lote.Presentador.NumeroDeclarantes != len(lote.Declaraciones) || lote.Presentador.NIF == "" || lote.Presentador.NombreCompleto == "" {
		return nil, fmt.Errorf("carátula colectiva 349: presentador o número de declarantes inválido")
	}
	if pedido.Contexto.NombreFichero == "" || pedido.Contexto.FechaFichero == "" || pedido.Contexto.TamanoFichero == "" {
		return nil, fmt.Errorf("carátula colectiva 349: faltan metadatos del fichero")
	}
	if pedido.Idioma != "C" && pedido.Idioma != "E" {
		return nil, fmt.Errorf("idioma PDF %q no admitido", pedido.Idioma)
	}
	h := sha256.Sum256(pedido.Plantilla)
	if hex.EncodeToString(h[:]) != huellaPlantilla349 {
		return nil, fmt.Errorf("huella de plantilla PDF no reconocida")
	}
	d := lote.Declaraciones[0]
	if d.Ejercicio != 2026 {
		return nil, fmt.Errorf("carátula colectiva 349: ejercicio no contrastado")
	}
	var totalRegistros int
	for _, actual := range lote.Declaraciones {
		if actual.Ejercicio != d.Ejercicio || actual.Periodo != d.Periodo {
			return nil, fmt.Errorf("carátula colectiva 349: ejercicio o período distintos")
		}
		totales, err := CalcularTotales(actual)
		if err != nil {
			return nil, err
		}
		if totales != actual.Totales {
			return nil, fmt.Errorf("carátula colectiva 349: totales distintos del detalle")
		}
		if incidencias := Validar(actual); len(incidencias) != 0 {
			return nil, fmt.Errorf("carátula colectiva 349: declaración inválida: %s", incidencias[0].Codigo)
		}
		totalRegistros += len(actual.Operaciones) + cuentaRegistrosRectificacion(actual.Rectificaciones)
	}
	if lote.Presentador.NumeroRegistros != totalRegistros {
		return nil, fmt.Errorf("carátula colectiva 349: número de registros incoherente")
	}
	d.Presentador = &lote.Presentador
	d.Totales.NumeroOperaciones = totalRegistros
	d.Totales.NumeroRectificaciones = 0
	pdf := gofpdf.New("P", "pt", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	lector := io.ReadSeeker(bytes.NewReader(pedido.Plantilla))
	importador := gofpdi.NewImporter()
	pagina, _ := paginaDocumento(DocumentoNetInsColectivo, pedido.Idioma)
	plantilla := importador.ImportPageFromStream(pdf, &lector, pagina, "/MediaBox")
	pdf.AddPage()
	importador.UseImportedTemplate(pdf, plantilla, 0, 0, 595, 842)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Helvetica", "", 8)
	pintarDocumento(pdf, d, pedido)
	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, fmt.Errorf("generar carátula colectiva 349: %w", err)
	}
	return salida.Bytes(), nil
}

func esPapel(tipo TipoDocumentoPDF) bool {
	switch tipo {
	case DocumentoPapelDeclarante, DocumentoPapelPresentador, DocumentoHojaPDF, DocumentoSoporte:
		return true
	}
	return false
}

func generarPaginasPDF(d Declaracion, pedido DocumentoPDF, tipos []TipoDocumentoPDF) ([]byte, error) {
	if len(pedido.Plantilla) == 0 {
		return nil, fmt.Errorf("falta la plantilla PDF oficial YB34920")
	}
	h := sha256.Sum256(pedido.Plantilla)
	if hex.EncodeToString(h[:]) != huellaPlantilla349 {
		return nil, fmt.Errorf("huella de plantilla PDF no reconocida")
	}
	if d.Ejercicio != 2026 {
		return nil, fmt.Errorf("documento PDF: ejercicio %d no contrastado", d.Ejercicio)
	}
	totales, err := CalcularTotales(d)
	if err != nil {
		return nil, err
	}
	if d.Totales != totales {
		return nil, fmt.Errorf("documento PDF: totales distintos del detalle; prepare la declaración")
	}
	if incidencias := Validar(d); len(incidencias) != 0 {
		return nil, fmt.Errorf("documento PDF: declaración inválida: %s (%s)", incidencias[0].Codigo, incidencias[0].Campo)
	}
	if pedido.Idioma != "C" && pedido.Idioma != "E" {
		return nil, fmt.Errorf("idioma PDF %q no admitido", pedido.Idioma)
	}
	pdf := gofpdf.New("P", "pt", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	lector := io.ReadSeeker(bytes.NewReader(pedido.Plantilla))
	importador := gofpdi.NewImporter()
	for _, tipo := range tipos {
		pedido.Tipo = tipo
		pagina, err := paginaDocumento(tipo, pedido.Idioma)
		if err != nil {
			return nil, err
		}
		if err := validarContextoDocumento(d, pedido); err != nil {
			return nil, err
		}
		plantilla := importador.ImportPageFromStream(pdf, &lector, pagina, "/MediaBox")
		pdf.AddPage()
		importador.UseImportedTemplate(pdf, plantilla, 0, 0, 595, 842)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFont("Helvetica", "", 8)
		pintarDocumento(pdf, d, pedido)
		if pedido.Borrador {
			marcaBorrador(pdf)
		}
	}
	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, fmt.Errorf("generar PDF 349: %w", err)
	}
	return salida.Bytes(), nil
}

func paginaDocumento(tipo TipoDocumentoPDF, idioma string) (int, error) {
	paginas := map[TipoDocumentoPDF]int{
		DocumentoPapelDeclarante:  1,
		DocumentoHojaPDF:          3,
		DocumentoNetInsColectivo:  5,
		DocumentoNetInsIndividual: 5,
		DocumentoSoporte:          7,
		DocumentoPapelPresentador: 9,
		DocumentoNetImpreso:       11,
	}
	pagina, ok := paginas[tipo]
	if !ok {
		return 0, fmt.Errorf("tipo de documento PDF %q no admitido", tipo)
	}
	if idioma == "E" {
		pagina++
	}
	return pagina, nil
}

func validarContextoDocumento(d Declaracion, pedido DocumentoPDF) error {
	c := pedido.Contexto
	switch pedido.Tipo {
	case DocumentoPapelDeclarante, DocumentoPapelPresentador, DocumentoHojaPDF, DocumentoSoporte:
		if !pedido.Borrador {
			return fmt.Errorf("impreso en papel 349/2026 no admitido fuera del borrador (908.GRV)")
		}
		if c.SelloElectronico == "" {
			return fmt.Errorf("impreso en papel 349/2026: falta sello de generación")
		}
		if pedido.Tipo != DocumentoPapelPresentador {
			return nil
		}
		if d.Presentador == nil {
			return fmt.Errorf("el impreso de presentador exige datos de presentador")
		}
	case DocumentoNetInsColectivo, DocumentoNetInsIndividual:
		if pedido.Tipo == DocumentoNetInsColectivo {
			return fmt.Errorf("la carátula colectiva requiere un lote de declarantes; no admite declaración individual")
		}
		if d.Presentador != nil && d.Presentador.NumeroDeclarantes > 1 {
			return fmt.Errorf("el lote colectivo no puede imprimirse como individual")
		}
		if c.NombreFichero == "" || c.FechaFichero == "" || c.TamanoFichero == "" {
			return fmt.Errorf("el impreso de fichero exige nombre, fecha y tamaño del fichero")
		}
	case DocumentoNetImpreso:
		if c.FechaEnvio == "" || c.HoraEnvio == "" || c.NumeroEnvio == "" || c.NumeroLiquidacion == "" || c.SelloElectronico == "" {
			return fmt.Errorf("la carátula telemática exige los datos acreditados del envío")
		}
	}
	return nil
}

func pintarDocumento(pdf *gofpdf.Fpdf, d Declaracion, pedido DocumentoPDF) {
	c := pedido.Contexto
	switch pedido.Tipo {
	case DocumentoPapelDeclarante, DocumentoPapelPresentador:
		presentador := pedido.Tipo == DocumentoPapelPresentador
		if presentador {
			ponerCampo(pdf, 495, 3670, 4, fmt.Sprint(d.Ejercicio))
			ponerCampo(pdf, 1280, 3670, 30, periodoTexto(d.Periodo, pedido.Idioma))
			ponerCampo(pdf, 350, 4835, 9, documentoNIF(d, true))
			ponerCampo(pdf, 2900, 4835, 40, documentoNombre(d, true))
			ponerCampo(pdf, 8605, 8120, 20, fmt.Sprint(d.Presentador.NumeroDeclarantes))
			ponerCampo(pdf, 8605, 8470, 20, fmt.Sprint(d.Presentador.NumeroRegistros))
			if d.Presentador.Representante != nil {
				ponerCampo(pdf, 350, 9730, 10, d.Presentador.Representante.NIF)
				ponerCampo(pdf, 2900, 9730, 40, d.Presentador.Representante.NombreCompleto)
				ponerCampo(pdf, 350, 10190, 10, d.Presentador.Representante.Telefono)
			}
		} else {
			y := func(py int) float64 { return float64(py)/20 + 24 }
			ponerDerecha(pdf, 59.80, y(3680), fmt.Sprint(d.Ejercicio))
			poner(pdf, 83.50, y(3680), periodoTexto(d.Periodo, pedido.Idioma))
			poner(pdf, 33.60, y(4805), d.Declarante.NIF)
			poner(pdf, 162.75, y(4805), documentoNombre(d, false))
			ponerDerecha(pdf, 542.25, y(5770), fmt.Sprint(d.Totales.NumeroOperaciones))
			ponerDerecha(pdf, 542.25, y(6175), importeDocumento(d.Totales.BaseOperaciones))
			if d.Totales.NumeroRectificaciones != 0 {
				ponerDerecha(pdf, 542.25, y(6610), fmt.Sprint(d.Totales.NumeroRectificaciones))
				ponerDerecha(pdf, 542.25, y(7045), importeDocumento(d.Totales.BaseRectificaciones))
			}
			if d.Declarante.Representante != nil {
				poner(pdf, 33.60, y(9770), d.Declarante.Representante.NIF)
				poner(pdf, 162.75, y(9770), d.Declarante.Representante.NombreCompleto)
				poner(pdf, 33.60, y(10190), d.Declarante.Representante.Telefono)
			}
		}
		if d.Modalidad.Sustitutiva {
			ponerCampo(pdf, 10045, 3585, 1, "X")
		}
		if d.CambioPeriodo != "" {
			ponerCampo(pdf, 7865, 3565, 1, "X")
		}
		ponerCampo(pdf, 3400, 185, 15, c.ReferenciaImpresion)
		if c.FechaFirma != "" {
			ponerCampo(pdf, 760, 13292, 40, strings.TrimSpace(c.LocalidadFirma+", "+c.FechaFirma))
		}
		poner(pdf, 84.50, float64(13832)/20+24, documentoNombre(d, presentador))
		ponerCampo(pdf, 7595, 11600, 1, "X")
		ponerCampo(pdf, 10415, 15050, 1, "X")
		ponerCampo(pdf, 255, 14925, 13, c.SelloElectronico)
		ponerCampo(pdf, 245, 15125, 15, "V1.1.5 2-2020")
	case DocumentoNetImpreso:
		ponerCampo(pdf, 8935, 2405, 15, c.NumeroLiquidacion)
		ponerCampo(pdf, 525, 3100, 4, fmt.Sprint(d.Ejercicio))
		ponerCampo(pdf, 1605, 3100, 30, periodoTexto(d.Periodo, pedido.Idioma))
		if d.CambioPeriodo != "" {
			ponerCampo(pdf, 8135, 3100, 1, "X")
		}
		if d.Modalidad.Sustitutiva {
			ponerCampo(pdf, 10225, 3120, 1, "X")
		}
		ponerCampo(pdf, 410, 4200, 9, d.Declarante.NIF)
		ponerCampo(pdf, 2570, 4200, 40, documentoNombre(d, false))
		if d.Declarante.Contacto != nil {
			ponerCampo(pdf, 2570, 4900, 40, d.Declarante.Contacto.NombreCompleto)
			ponerCampo(pdf, 410, 5430, 9, d.Declarante.Contacto.Telefono)
			ponerCampo(pdf, 2570, 5430, 40, d.Declarante.Contacto.Correo)
		}
		ponerCampo(pdf, 8600, 6290, 20, fmt.Sprint(d.Totales.NumeroOperaciones))
		ponerCampo(pdf, 8600, 6640, 20, importeDocumento(d.Totales.BaseOperaciones))
		if d.Totales.NumeroRectificaciones != 0 {
			ponerCampo(pdf, 8600, 7010, 20, fmt.Sprint(d.Totales.NumeroRectificaciones))
			ponerCampo(pdf, 8600, 7395, 20, importeDocumento(d.Totales.BaseRectificaciones))
		}
		if d.Declarante.Representante != nil {
			ponerCampo(pdf, 410, 9905, 9, d.Declarante.Representante.NIF)
			ponerCampo(pdf, 2495, 9905, 40, d.Declarante.Representante.NombreCompleto)
			ponerCampo(pdf, 410, 10190, 9, d.Declarante.Representante.Telefono)
		}
		if d.Presentador != nil {
			ponerCampo(pdf, 8585, 8395, 20, fmt.Sprint(d.Presentador.NumeroDeclarantes))
			ponerCampo(pdf, 8585, 8730, 20, fmt.Sprint(d.Presentador.NumeroRegistros))
			ponerCampo(pdf, 7100, 11710, 1, "X")
		} else {
			ponerCampo(pdf, 7100, 11355, 1, "X")
		}
		ponerCampo(pdf, 1220, 13287, 30, c.FechaEnvio)
		ponerCampo(pdf, 4130, 13287, 12, c.HoraEnvio)
		ponerCampo(pdf, 5315, 13287, 9, c.NumeroEnvio)
		ponerCampo(pdf, 6280, 13285, 32, c.SelloElectronico)
		ponerCampo(pdf, 7500, 15015, 15, c.SelloElectronico)
		ponerCampo(pdf, 9100, 15015, 15, "1.1.5")
	case DocumentoNetInsColectivo, DocumentoNetInsIndividual:
		colectiva := pedido.Tipo == DocumentoNetInsColectivo
		tipo := "Individual"
		identificador := "DECLARANTE"
		if pedido.Idioma == "E" {
			tipo = "Banakoa"
			identificador = "AITORTZAILEA"
		}
		if colectiva {
			tipo = "Colectiva"
			identificador = "PRESENTADOR"
			if pedido.Idioma == "E" {
				tipo = "Taldekakoa"
				identificador = "AURKEZLEA"
			}
		}
		modo := "Normal"
		if pedido.Idioma == "E" {
			modo = "Normala"
		}
		if d.Modalidad.Sustitutiva {
			modo = "Sustitutiva"
			if pedido.Idioma == "E" {
				modo = "Ordezkoa"
			}
		}
		y := func(py int) float64 { return float64(py)/20 + 24 }
		ponerDerecha(pdf, 133.05, y(3530), fmt.Sprint(d.Ejercicio))
		poner(pdf, 167.80, y(3530), periodoTexto(d.Periodo, pedido.Idioma))
		ponerDerecha(pdf, 383.35, y(3530), tipo)
		if !colectiva {
			poner(pdf, 465.15, y(3530), modo)
		}
		poner(pdf, 47.50, y(4030), c.RutaFichero)
		poner(pdf, 40.75, y(4480), c.NombreFichero)
		ponerDerecha(pdf, 399.50, y(4480), c.FechaFichero)
		ponerDerecha(pdf, 507.50, y(4480), enteroConMiles(c.TamanoFichero, ","))
		ponerDerecha(pdf, 135.05, y(4930), identificador)
		ponerDerecha(pdf, 244.70, y(4930), documentoNIF(d, colectiva))
		poner(pdf, 284.75, y(4930), documentoNombre(d, colectiva))
		totalDeclarantes := 1
		if colectiva {
			totalDeclarantes = d.Presentador.NumeroDeclarantes
		}
		ponerDerecha(pdf, 531.50, y(5345), fmt.Sprint(totalDeclarantes))
		ponerDerecha(pdf, 531.50, y(5815), fmt.Sprint(d.Totales.NumeroOperaciones+d.Totales.NumeroRectificaciones))
	case DocumentoSoporte:
		y := func(py int) float64 { return float64(py)/20 + 24 }
		ponerDerecha(pdf, 156.55, y(2930), fmt.Sprint(d.Ejercicio))
		poner(pdf, 203.75, y(2940), periodoTexto(d.Periodo, pedido.Idioma))
		tipo := "Individual"
		if d.Presentador != nil {
			tipo = "Colectiva"
		}
		if pedido.Idioma == "E" {
			if d.Presentador == nil {
				tipo = "Banakoa"
			} else {
				tipo = "Taldekakoa"
			}
		}
		poner(pdf, 118.55, y(3490), tipo)
		if d.Presentador == nil {
			modo := "Normal"
			if pedido.Idioma == "E" {
				modo = "Normala"
			}
			if d.Modalidad.Sustitutiva {
				modo = "Sustitutiva"
				if pedido.Idioma == "E" {
					modo = "Ordezkoa"
				}
			}
			poner(pdf, 236.15, y(3490), modo)
		}
		ponerDerecha(pdf, 164.55, y(4200), documentoNIF(d, d.Presentador != nil))
		poner(pdf, 203.90, y(4200), documentoNombre(d, d.Presentador != nil))
		contacto := d.Declarante.Contacto
		declarantes := 1
		if d.Presentador != nil {
			contacto = d.Presentador.Contacto
			declarantes = d.Presentador.NumeroDeclarantes
		}
		if contacto != nil {
			poner(pdf, 122.10, y(4865), contacto.NombreCompleto)
			poner(pdf, 297.60, y(4850), contacto.Telefono)
		}
		operaciones := d.Totales.NumeroOperaciones + d.Totales.NumeroRectificaciones
		registros := operaciones + declarantes
		if d.Presentador != nil {
			registros++
		}
		ponerDerecha(pdf, 279.25, y(5375), fmt.Sprint(declarantes))
		ponerDerecha(pdf, 281.00, y(5915), fmt.Sprint(operaciones))
		ponerDerecha(pdf, 281.00, y(6410), fmt.Sprint(registros))
		poner(pdf, 295.95, 32.85, c.SelloElectronico)
	case DocumentoHojaPDF:
		poner(pdf, 50.25, float64(1245)/20+24, d.Declarante.NIF)
		poner(pdf, 160.50, float64(1245)/20+24, documentoNombre(d, false))
	}
}

func documentoNIF(d Declaracion, presentador bool) string {
	if presentador && d.Presentador != nil {
		return d.Presentador.NIF
	}
	return d.Declarante.NIF
}

func documentoNombre(d Declaracion, presentador bool) string {
	if presentador && d.Presentador != nil {
		return d.Presentador.NombreCompleto
	}
	if d.Declarante.NombreCompleto != "" {
		return d.Declarante.NombreCompleto
	}
	return strings.TrimSpace(d.Declarante.Apellido1 + " " + d.Declarante.Apellido2 + " " + d.Declarante.Nombre)
}

func importeDocumento(c Centimos) string {
	signo := ""
	if c < 0 {
		signo = "-"
		c = -c
	}
	return fmt.Sprintf("%s%s,%02d", signo, enteroConMiles(fmt.Sprint(c/100), "."), c%100)
}

func enteroConMiles(tamano, separador string) string {
	for _, r := range tamano {
		if r < '0' || r > '9' {
			return tamano
		}
	}
	if len(tamano) <= 3 {
		return tamano
	}
	primero := len(tamano) % 3
	if primero == 0 {
		primero = 3
	}
	resultado := tamano[:primero]
	for i := primero; i < len(tamano); i += 3 {
		resultado += separador + tamano[i:i+3]
	}
	return resultado
}

func periodoTexto(periodo, idioma string) string {
	meses := []string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"}
	if idioma == "E" {
		meses = []string{"Urtarrila", "Otsaila", "Martxoa", "Apirila", "Maiatza", "Ekaina", "Uztaila", "Abuztua", "Iraila", "Urria", "Azaroa", "Abendua"}
	}
	var mes int
	if _, err := fmt.Sscanf(periodo, "%dM", &mes); err == nil && mes >= 1 && mes <= 12 {
		return meses[mes-1]
	}
	return periodo
}

func ponerCampo(pdf *gofpdf.Fpdf, px, py, longitud int, valor string) {
	if valor == "" {
		return
	}
	texto, err := charmap.Windows1252.NewEncoder().String(valor)
	if err != nil {
		pdf.SetError(fmt.Errorf("texto PDF fuera de Windows-1252: %w", err))
		return
	}
	x := float64(px)/20 + float64(longitud)*4.95 + 13 - pdf.GetStringWidth(texto)
	y := float64(py)/20 + 24
	pdf.Text(x, y, texto)
}

func poner(pdf *gofpdf.Fpdf, x, y float64, valor string) {
	if valor == "" {
		return
	}
	texto, err := charmap.Windows1252.NewEncoder().String(valor)
	if err != nil {
		pdf.SetError(fmt.Errorf("texto PDF fuera de Windows-1252: %w", err))
		return
	}
	pdf.Text(x, y, texto)
}

func ponerDerecha(pdf *gofpdf.Fpdf, extremo, y float64, valor string) {
	if valor == "" {
		return
	}
	texto, err := charmap.Windows1252.NewEncoder().String(valor)
	if err != nil {
		pdf.SetError(fmt.Errorf("texto PDF fuera de Windows-1252: %w", err))
		return
	}
	pdf.Text(extremo-pdf.GetStringWidth(texto), y, texto)
}

func marcaBorrador(pdf *gofpdf.Fpdf) {
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Helvetica", "I", 18)
	for i, texto := range []string{
		"Ejemplar no válido para su presentación",
		"Ale honek ez du balio aurkezteko",
		"Ejemplar no válido para su presentación",
	} {
		y := float64(180 + 180*i)
		pdf.TransformBegin()
		pdf.TransformRotate(-25, 150, y)
		poner(pdf, 150, y, texto)
		pdf.TransformEnd()
	}
}
