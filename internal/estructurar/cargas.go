package estructurar

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/extraccion"
	"github.com/Zetesis-Labs/kuestor/internal/holdedapi"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/facturas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	lroeformato "github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/nas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func lookup(object *jsonorden.Object, key string) any {
	value, _ := object.Get(key)
	return value
}

// loadImports registra el inventario de importaciones y las exportaciones de importaciones anteriores que la
// actual ya no usa, para que sigan siendo fuentes alcanzables.
func (b *builder) loadImports() {
	if existe(b.path(inventario.Ruta)) {
		b.sources.add(b.path(inventario.Ruta), "inventario_importaciones")
	}
	current := map[string]bool{}
	for _, entry := range b.current.Archivos {
		current[entry.Ruta] = true
	}
	for _, previous := range b.imports.Importaciones {
		for _, entry := range previous.Archivos {
			if !current[entry.Ruta] {
				b.sources.add(b.path(entry.Ruta), "exportacion_anterior", entry.SHA256)
			}
			if _, consulted := lroeformato.DeRuta(entry.Ruta); consulted {
				trace := b.path(filepath.ToSlash(filepath.Join(filepath.Dir(entry.Ruta), "consulta.json")))
				if _, err := os.Stat(trace); err == nil {
					b.sources.add(trace, "traza_consulta_lroe")
				}
			}
		}
	}
}

// hashLinks guarda, por SHA-256 de factura, las anotaciones que la factura ya enlazó y la fuente de esa factura.
type hashLinks struct {
	order   map[string][]string
	targets map[string]map[string]hashTarget
}

type hashTarget struct {
	documentos *[]registros.Link
	source     string
}

func (h *hashLinks) set(sha, key string, documentos *[]registros.Link, source string) {
	if h.targets[sha] == nil {
		h.targets[sha] = map[string]hashTarget{}
	}
	if _, ok := h.targets[sha][key]; !ok {
		h.order[sha] = append(h.order[sha], key)
	}
	h.targets[sha][key] = hashTarget{documentos, source}
}

func (h *hashLinks) linkCopies(src, sha string) {
	for _, key := range h.order[sha] {
		target := h.targets[sha][key]
		twin := target.source
		*target.documentos = append(*target.documentos,
			registros.Link{Fuente: src, Emparejamiento: "copia_identica", CopiaDe: &twin})
	}
}

func (h *hashLinks) inLroe(sha string) bool {
	return slices.ContainsFunc(h.order[sha], func(key string) bool { return strings.HasPrefix(key, "lroe|") })
}

func (h *hashLinks) linkLroe(sha, src string, anotaciones []*registros.Lroe, emparejamiento string) {
	for _, anotacion := range anotaciones {
		anotacion.DocumentosOriginales = append(anotacion.DocumentosOriginales, registros.Link{Fuente: src, Emparejamiento: emparejamiento})
		h.set(sha, "lroe|"+anotacion.ID, &anotacion.DocumentosOriginales, src)
	}
}

// pendingPDF es una factura PDF que no se pudo enlazar con su anotación del LROE por el número.
type pendingPDF struct{ src, sha, tipo string }

// linkInvoices enlaza cada factura del lote con su anotación del LROE por el número que abre su nombre; devuelve
// cuántas hay, las que quedan por enlazar por su texto y las huellas ya enlazadas.
func (b *builder) linkInvoices(lroe facturas.IndiceLroe) (int, []pendingPDF, *hashLinks) {
	lot := b.path("inventarios/facturas-lote-usuario.csv")
	var rows []archivos.Row
	if existe(lot) {
		b.sources.add(lot, "inventario_facturas")
		rows = csvRows(lot, ',')
	}
	invoices, pending := 0, []pendingPDF{}
	links := &hashLinks{order: map[string][]string{}, targets: map[string]map[string]hashTarget{}}
	for _, row := range rows {
		sha := row.Get("sha256")
		src := b.sources.add(b.path(row.Get("ruta")), "factura_pdf", sha)
		invoices++
		anotaciones, emparejamiento := lroe.DelLote(row.Get("ruta"))
		if len(anotaciones) == 0 {
			folder, _, _ := strings.Cut(row.Get("ruta"), "/")
			pending = append(pending, pendingPDF{src, sha, folder})
		}
		links.linkLroe(sha, src, anotaciones, emparejamiento)
	}
	return invoices, pending, links
}

// linkHoldedPDFs enlaza los PDF bajados de la API de Holded: como copia de la factura del lote con la misma huella o,
// si no la hay, con la anotación del LROE del número del documento en Holded.
func (b *builder) linkHoldedPDFs(links *hashLinks, lroe facturas.IndiceLroe) []pendingPDF {
	inventory := b.path(holdedapi.InventarioAdjuntos)
	pending := []pendingPDF{}
	if _, err := os.Stat(inventory); err != nil {
		return pending
	}
	b.sources.add(inventory, "inventario_adjuntos_holded")
	for _, row := range read[struct {
		Adjuntos []holdedapi.FilaAdjunto `json:"adjuntos"`
	}](inventory).Adjuntos {
		src := b.sources.add(b.path(row.Ruta), "adjunto_holded", row.SHA256)
		if links.inLroe(row.SHA256) {
			links.linkCopies(src, row.SHA256)
			continue
		}
		anotaciones, emparejamiento := lroe.DelNumero(row.Tipo, row.Numero)
		if len(anotaciones) == 0 {
			pending = append(pending, pendingPDF{src, row.SHA256, row.Tipo})
		}
		links.linkLroe(row.SHA256, src, anotaciones, emparejamiento)
	}
	return pending
}

// linkByText enlaza las facturas que quedaron sin anotación buscando en su texto extraído el número de una anotación
// que aún no tiene factura; si entretanto otra factura con la misma huella se enlazó, queda como copia suya. Devuelve
// las fuentes que siguen sin anotación.
func (b *builder) linkByText(links *hashLinks, lroe facturas.IndiceLroe, pending []pendingPDF) []string {
	withoutEntry := []string{}
	hasInvoice := func(record *registros.Lroe) bool { return len(record.DocumentosOriginales) > 0 }
	for _, pdf := range pending {
		if links.inLroe(pdf.sha) {
			links.linkCopies(pdf.src, pdf.sha)
			continue
		}
		path := b.path(extraccion.CarpetaTextosFacturas, pdf.sha+".txt")
		content, err := os.ReadFile(path)
		if err != nil {
			withoutEntry = append(withoutEntry, pdf.src)
			continue
		}
		anotaciones, emparejamiento := lroe.EnElTexto(pdf.tipo, string(content), hasInvoice)
		if len(anotaciones) == 0 {
			withoutEntry = append(withoutEntry, pdf.src)
			continue
		}
		b.sources.add(path, "texto_extraido")
		links.linkLroe(pdf.sha, pdf.src, anotaciones, emparejamiento)
	}
	return withoutEntry
}

func (b *builder) linkAttachments(links *hashLinks) (map[string]string, int, []string) {
	inventory := b.path("inventarios/descargas-verificadas.json")
	var entries []struct {
		Ruta   string `json:"ruta"`
		SHA256 string `json:"sha256"`
	}
	if existe(inventory) {
		b.sources.add(inventory, "inventario_descargas")
		entries = read[[]struct {
			Ruta   string `json:"ruta"`
			SHA256 string `json:"sha256"`
		}](inventory)
	}
	downloads, order := map[string]string{}, []string{}
	for _, entry := range entries {
		if _, ok := downloads[entry.Ruta]; !ok {
			order = append(order, entry.Ruta)
		}
		downloads[entry.Ruta] = entry.SHA256
	}
	attachments, unmatched := 0, []string{}
	for _, path := range order {
		sha := downloads[path]
		if suffix := archivos.Suffix(path); !strings.HasPrefix(path, "originales/holded/") || suffix == ".xlsx" || suffix == ".tsv" {
			continue
		}
		src := b.sources.add(b.path(path), "adjunto_holded", sha)
		attachments++
		if len(links.order[sha]) == 0 {
			unmatched = append(unmatched, src)
		}
		links.linkCopies(src, sha)
	}
	return downloads, attachments, unmatched
}

// loadLroe reúne las anotaciones de las exportaciones y consultas del LROE. Las anotaciones de bienes de ejercicios
// distintos son independientes aunque conserven referencia y fecha de operación; su identidad incluye el ejercicio del libro.
func (b *builder) loadLroe() *byYear[*registros.Lroe] {
	lroe := &byYear[*registros.Lroe]{}
	seen := map[[11]string]bool{}
	var entries []inventario.Entrada
	for _, kind := range []string{importaciones.LroeGastos, importaciones.LroeIngresos, importaciones.LroeBienes} {
		entries = append(entries, b.current.PorTipo(kind)...)
	}
	slices.SortStableFunc(entries, func(a, b inventario.Entrada) int { return strings.Compare(a.Ruta, b.Ruta) })
	for _, entry := range entries {
		path := b.path(entry.Ruta)
		if entry.Filas == nil {
			fail("Exportación LROE sin recuento de filas en el inventario: %s", entry.Ruta)
		}
		kind := map[string]string{importaciones.LroeGastos: "gasto", importaciones.LroeIngresos: "ingreso", importaciones.LroeBienes: "bien"}[entry.Tipo]
		subchapter, consulted := lroeformato.DeRuta(entry.Ruta)
		libro := ""
		if consulted {
			partes := strings.SplitN(filepath.Base(entry.Ruta), "-", 4)
			if len(partes) != 4 || partes[0] != "140" {
				fail("Ruta de consulta LROE inválida: %s", entry.Ruta)
			}
			libro = partes[1]
		}
		sourceKind := "exportacion_lroe"
		if consulted {
			sourceKind = "consulta_lroe"
		}
		src := b.sources.add(path, sourceKind, entry.SHA256)
		var headers []string
		var rows []*jsonorden.Object
		var firstRow int
		if consulted {
			data, err := os.ReadFile(path)
			if err != nil {
				fail("%s: %v", path, err)
			}
			if _, rows, err = lroeformato.Leer(subchapter, data); err != nil {
				fail("%s: %v", path, err)
			}
			for _, row := range rows {
				for _, key := range row.Keys() {
					if !slices.Contains(headers, key) {
						headers = append(headers, key)
					}
				}
			}
			firstRow = 1
		} else {
			records, err := archivos.ReadRecords(path, ';')
			if err != nil || len(records) == 0 {
				fail("%s: %v", path, err)
			}
			headers = records[0]
			if len(slices.Compact(slices.Sorted(slices.Values(headers)))) != len(headers) {
				fail("Cabeceras duplicadas: %s", path)
			}
			for i, values := range records[1:] {
				if len(values) != len(headers) {
					fail("Fila de longitud incorrecta: %s:%d", path, i+2)
				}
				raw := &jsonorden.Object{}
				for j, header := range headers {
					if values[j] != "" {
						raw.Set(header, values[j])
					}
				}
				rows = append(rows, raw)
			}
			firstRow = 2
		}
		b.sources.items[src].Columnas = headers
		read := 0
		for i, raw := range rows {
			number := i + firstRow
			read++
			field := func(key string) string {
				value, _ := raw.Get(key)
				text, _ := value.(string)
				return text
			}
			dateField := "Fecha expedición"
			if kind == "bien" || (consulted && field(dateField) == "") {
				dateField = "Fecha operación"
			}
			anual := consulted && subchapter.Codigo == lroeformato.BienesRegularizacion.Codigo && kind == "bien"
			var issued time.Time
			if !anual {
				issued = dayMonthYear(field(dateField))
			}
			if !consulted && !slices.Contains(entry.Ejercicios, strconv.Itoa(issued.Year())) {
				fail("Ejercicio LROE distinto del inventario: %s", path)
			}
			ejercicioRecepcion := ""
			if kind == "gasto" && (field("Fecha recepción") != "" || field("Número factura") != "") {
				ejercicioRecepcion = strconv.Itoa(issued.Year())
				if field("Fecha recepción") != "" {
					ejercicioRecepcion = strconv.Itoa(dayMonthYear(field("Fecha recepción")).Year())
				}
			}
			operacionBien := field("Tipo operación")
			ejercicioIdentidad := ""
			if kind == "bien" {
				ejercicioIdentidad = strconv.Itoa(issued.Year())
				if consulted {
					ejercicioIdentidad = libro
				}
			}
			candidate := [11]string{kind, field("ID Emisor"), field("ID Destinatario"), field("Serie factura"),
				field("Número factura"), field("Referencia bien"), issued.Format("2006-01-02"),
				field("Concepto 1") + "|" + field("Línea 1") + "|" + field("Importe gasto IRPF 1"), ejercicioRecepcion, operacionBien, ejercicioIdentidad}
			if seen[candidate] {
				fail("Exportaciones solapadas; revisar sin duplicar: %s:%d", path, number)
			}
			seen[candidate] = true
			record := &registros.Lroe{ID: fmt.Sprintf("%s-%d", src, number), Tipo: kind,
				EjercicioDerivadoFecha: issued.Year(), Fecha: issued.Format("2006-01-02"), CampoFechaOrigen: dateField,
				Serie: optional(field("Serie factura")), Numero: optional(field("Número factura")),
				EstadoLroe: optional(field("Estado")), Origen: registros.Origin{Fuente: src, Fila: number}, CamposOrigen: raw}
			if anual {
				ejercicio, err := strconv.Atoi(libro)
				if err != nil {
					fail("Ejercicio de regularización inválido: %s", entry.Ruta)
				}
				record.Fecha, record.FechaIva, record.EjercicioDerivadoFecha, record.CampoFechaOrigen = "", fmt.Sprintf("%04d-12-31", ejercicio), ejercicio, "Ejercicio del libro"
			}
			if vat := declaraciones.FechaIVA(record); vat != record.Fecha {
				record.FechaIva = vat
				record.EjercicioDerivadoFecha, _ = strconv.Atoi(vat[:4])
			}
			if consulted && kind == "bien" {
				ejercicio, err := strconv.Atoi(libro)
				if err != nil {
					fail("Ejercicio de bien inválido: %s", entry.Ruta)
				}
				record.EjercicioDerivadoFecha = ejercicio
			}
			lroe.add(record.EjercicioDerivadoFecha, record)
		}
		if read != *entry.Filas {
			fail("Recuento LROE distinto del inventario: %s", path)
		}
	}
	return lroe
}

type orderedDocuments struct {
	order   []string
	records map[string]*registros.Document
}

func (b *builder) loadDocuments() (*documentsByYear, *orderedDocuments) {
	documents := &documentsByYear{}
	byPath := &orderedDocuments{records: map[string]*registros.Document{}}
	catalog := filepath.Join(b.extractions, "bizkaia/declaraciones-resumen.csv")
	catalogID, catalogRows := "", []archivos.Row(nil)
	if existe(catalog) {
		catalogID, catalogRows = b.sources.add(catalog, "catalogo_documental_historico"), csvRows(catalog, ',')
	}
	folder := b.path("originales/bizkaia")
	entries, err := os.ReadDir(folder)
	if err != nil && !os.IsNotExist(err) {
		fail("%v", err)
	}
	bizkaia := map[string]string{}
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			bizkaia[entry.Name()] = path
		}
	}
	for i, row := range catalogRows {
		path, ok := bizkaia[row.Get("archivo")]
		if !ok {
			fail("Documento del catálogo ausente: %s", row.Get("archivo"))
		}
		key := yearKey{}
		var year *int
		if value := importes.Strip(row.Get("ejercicio")); value != "" {
			number, err := strconv.Atoi(value)
			if err != nil {
				fail("Ejercicio inválido: %s", value)
			}
			key, year = yearKey{true, number}, &number
		}
		src := b.sources.add(path, "documento_bizkaia")
		model := row.Get("modelo")
		record := &registros.Document{ID: src, Fuente: src, EjercicioCatalogado: year, ModeloCatalogado: &model,
			PeriodoCatalogado: optional(row.Get("periodo")), ClaseDocumental: declaraciones.CatalogRole(row.Get("estado_documento"), model),
			Catalog: &registros.Catalog{EstadoSegunCatalogo: row.Get("estado_documento"), RegistroSegunCatalogo: optional(row.Get("registro")),
				ImportesSegunCatalogo: registros.CatalogAmounts{BaseDevengadaNeta: money(row.Get("base_devengada_neta")),
					IvaDevengado: money(row.Get("iva_devengado")), IvaDeducible: money(row.Get("iva_deducible")),
					Resultado: money(row.Get("resultado"))},
				CamposCatalogo: row.Object(), ReferenciaExtraccion: registros.Origin{Fuente: catalogID, Fila: i + 2},
				Observaciones: row.Get("observaciones")},
			EvidenciaAsistencia: []string{}}
		byPath.add(archivos.Relative(b.root, path), record)
		documents.add(key, record)
	}
	assistance := b.path("asistencia/fuentes.json")
	registry := struct {
		Fuentes *jsonorden.Object `json:"fuentes"`
	}{&jsonorden.Object{}}
	if existe(assistance) {
		b.sources.add(assistance, "indice_fuentes_asistencia")
		registry = read[struct {
			Fuentes *jsonorden.Object `json:"fuentes"`
		}](assistance)
	}
	for _, key := range registry.Fuentes.Keys() {
		item, _ := lookup(registry.Fuentes, key).(*jsonorden.Object)
		kind, route := pyStr(lookup(item, "tipo")), pyStr(lookup(item, "ruta"))
		if !declaraciones.AssistanceDocument(kind) {
			continue
		}
		if _, ok := byPath.records[route]; !ok {
			src := b.sources.add(b.path(route), kind)
			record := &registros.Document{ID: src, Fuente: src, ClaseDocumental: kind, EvidenciaAsistencia: []string{}}
			documentKey := yearKey{}
			if raw := lookup(item, "ejercicio"); raw != nil {
				year, err := strconv.Atoi(pyStr(raw))
				if err != nil {
					fail("asistencia/fuentes.json: %s: ejercicio %v no es un año", key, raw)
				}
				record.EjercicioCatalogado, documentKey = &year, yearKey{true, year}
				record.ModeloCatalogado, record.PeriodoCatalogado = optional(textoDeFuente(key, item, "modelo")), optional(textoDeFuente(key, item, "periodo"))
			}
			byPath.add(route, record)
			documents.add(documentKey, record)
		}
		byPath.records[route].EvidenciaAsistencia = append(byPath.records[route].EvidenciaAsistencia, key)
	}
	return documents, byPath
}

// textoDeFuente lee un campo de texto opcional de una entrada de asistencia/fuentes.json; otro tipo es un fallo.
func textoDeFuente(key string, item *jsonorden.Object, field string) string {
	raw := lookup(item, field)
	if raw == nil {
		return ""
	}
	text, ok := raw.(string)
	if !ok {
		fail("asistencia/fuentes.json: %s: %s %v no es un texto", key, field, raw)
	}
	return text
}

func (o *orderedDocuments) add(path string, record *registros.Document) {
	if _, ok := o.records[path]; !ok {
		o.order = append(o.order, path)
	}
	o.records[path] = record
}

type valuesExtraction struct {
	SHA256  string           `json:"sha256"`
	Valores []casillas.Value `json:"valores"`
}

func (b *builder) attachBoxes(byPath *orderedDocuments) {
	for _, route := range byPath.order {
		record := byPath.records[route]
		path := filepath.Join(b.extractions, "bizkaia/casillas", archivos.Stem(filepath.Base(route))+".json")
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		extraction := read[valuesExtraction](path)
		if extraction.SHA256 != b.sources.items[record.Fuente].SHA256 {
			fail("Casillas extraídas de otra versión del PDF: %s", path)
		}
		boxes := declaraciones.DeclaredBoxes(extraction.Valores)
		withoutBox := 0
		for _, value := range extraction.Valores {
			if value.Casilla == nil || *value.Casilla == "" {
				withoutBox++
			}
		}
		var catalog *registros.CatalogAmounts
		if record.Catalog != nil {
			catalog = &record.ImportesSegunCatalogo
		}
		record.BoxesExtraction = &registros.BoxesExtraction{ExtraccionCasillas: b.sources.add(path, "extraccion_casillas"),
			Casillas: boxes, ValoresSinCasilla: withoutBox, Validacion: declaraciones.Validate(record.ModeloCatalogado, boxes, catalog)}
	}
}

func (b *builder) firstPeriod(modelo string) string {
	estado, err := configuracionfiscal.Leer(b.root)
	if err != nil {
		fail("configuración fiscal: %v", err)
	}
	agenda, err := estado.Datos.Obligaciones()
	if err != nil {
		fail("agenda fiscal: %v", err)
	}
	if estado.Ruta != "" {
		b.sources.add(b.path(estado.Ruta), "obligaciones")
	}
	primero := ""
	for _, item := range agenda.Obligaciones {
		if item.Modelo == modelo && (primero == "" || item.Desde < primero) {
			primero = item.Desde
		}
	}
	return primero
}

// attachRegistrations lee del texto de cada justificante su número de registro y la fecha de presentación.
func (b *builder) attachRegistrations(byPath *orderedDocuments) {
	for _, route := range byPath.order {
		record := byPath.records[route]
		if record.ClaseDocumental != "justificante" && record.ClaseDocumental != "justificante_presentacion" {
			continue
		}
		path := filepath.Join(b.extractions, "bizkaia/textos", archivos.Stem(filepath.Base(route))+".txt")
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		registro, presentacion := declaraciones.Justificante(string(content))
		if registro == "" && presentacion == "" {
			continue
		}
		b.sources.add(path, "texto_extraido")
		record.RegistroJustificante, record.FechaPresentacion = optional(registro), optional(presentacion)
	}
}

type NasValues struct {
	NumeroValores int                   `json:"numero_valores"`
	Modelo        *string               `json:"modelo"`
	Casillas      *jsonorden.Object     `json:"casillas"`
	Validacion    *registros.Validation `json:"validacion"`
}

type nasRecord struct {
	ID              string   `json:"id"`
	Fuente          string   `json:"fuente"`
	Ruta            string   `json:"ruta"`
	Categoria       string   `json:"categoria"`
	EjercicioEnRuta *int     `json:"ejercicio_en_ruta"`
	TipoArchivo     *string  `json:"tipo_archivo"`
	CopiaDe         []string `json:"copia_de"`
	Texto           *string  `json:"texto"`
	Valores         *string  `json:"valores"`
	*NasValues
}

type nasExcluded struct {
	Ruta      string `json:"ruta"`
	SHA256    string `json:"sha256"`
	Categoria string `json:"categoria"`
}

type nasCatalog struct {
	Version       int               `json:"version"`
	Clasificacion string            `json:"clasificacion"`
	Criterio      any               `json:"criterio"`
	Resumen       *jsonorden.Object `json:"resumen"`
	Registros     []nasRecord       `json:"registros"`
	Excluidos     []nasExcluded     `json:"excluidos"`
}

func (b *builder) loadNAS(links *hashLinks) nasCatalog {
	classificationPath := b.path("inventarios/smb-clasificacion.json")
	if !existe(classificationPath) {
		return nasCatalog{Version: 1, Clasificacion: "inventarios/smb-clasificacion.json", Resumen: &jsonorden.Object{},
			Registros: []nasRecord{}, Excluidos: []nasExcluded{}}
	}
	b.sources.add(classificationPath, "clasificacion_nas")
	classification := read[struct {
		Inventario string     `json:"inventario"`
		Criterio   any        `json:"criterio"`
		Reglas     []nas.Rule `json:"reglas"`
	}](classificationPath)
	inventory := b.path(classification.Inventario)
	b.sources.add(inventory, "inventario_nas")
	base := b.path("originales/smb")
	textsFolder := filepath.Join(b.extractions, "smb/textos")
	texts, textSet := map[string]string{}, map[string]bool{}
	for _, path := range archivos.Files(textsFolder, ".txt") {
		stem := importes.NFC(archivos.WithSuffix(archivos.Relative(textsFolder, path), ""))
		texts[stem], textSet[stem] = path, true
	}
	originalsByHash := map[string][]string{}
	for _, key := range b.sources.keys {
		if item := b.sources.items[key]; originalTypes[item.Tipo] {
			originalsByHash[item.SHA256] = append(originalsByHash[item.SHA256], key)
		}
	}
	rows := csvRows(inventory, ',')
	pdfStems := map[string]bool{}
	for _, row := range rows {
		if strings.HasSuffix(strings.ToLower(row.Get("destino")), ".pdf") {
			pdfStems[importes.NFC(archivos.WithSuffix(archivos.Relative(base, nasPath(base, row)), ""))] = true
		}
	}
	catalog := nasCatalog{Version: 1, Clasificacion: "inventarios/smb-clasificacion.json", Criterio: classification.Criterio,
		Registros: []nasRecord{}, Excluidos: []nasExcluded{}}
	for _, row := range rows {
		path, sha := nasPath(base, row), row.Get("sha256")
		relative := importes.NFC(archivos.Relative(base, path))
		rule := nas.Classify(relative, classification.Reglas)
		if rule.Excluir {
			if archivos.Digest(path) != sha {
				fail("Original del NAS modificado: %s", relative)
			}
			catalog.Excluidos = append(catalog.Excluidos, nasExcluded{archivos.Relative(b.root, path), sha, rule.Categoria})
			continue
		}
		src := b.sources.add(path, "documento_nas", sha)
		stem := archivos.WithSuffix(relative, "")
		suffix := strings.ToLower(archivos.Suffix(path))
		isPDF := suffix == ".pdf"
		record := nasRecord{ID: src, Fuente: src, Ruta: archivos.Relative(b.root, path), Categoria: rule.Categoria,
			EjercicioEnRuta: nas.YearInPath(relative), TipoArchivo: optional(strings.TrimLeft(suffix, ".")), CopiaDe: []string{}}
		for _, key := range originalsByHash[sha] {
			if key != src {
				record.CopiaDe = append(record.CopiaDe, key)
			}
		}
		if nas.TakesText(stem, isPDF, textSet, pdfStems) {
			text := b.sources.add(texts[stem], "texto_extraido")
			record.Texto = &text
		}
		originalsByHash[sha] = append(originalsByHash[sha], src)
		valuesPath := filepath.Join(b.extractions, "smb/valores", stem+".json")
		if info, err := os.Stat(valuesPath); isPDF && err == nil && info.Mode().IsRegular() {
			extraction := read[valuesExtraction](valuesPath)
			if extraction.SHA256 != sha {
				fail("Valores extraídos de otra versión: %s", valuesPath)
			}
			model := nas.ModelOf(filepath.Base(relative))
			values := b.sources.add(valuesPath, "extraccion_valores")
			boxes := declaraciones.DeclaredBoxes(extraction.Valores)
			record.Valores = &values
			record.NasValues = &NasValues{NumeroValores: len(extraction.Valores), Modelo: model, Casillas: boxes,
				Validacion: declaraciones.Validate(model, boxes, nil)}
		}
		links.linkCopies(src, sha)
		catalog.Registros = append(catalog.Registros, record)
	}
	catalog.Resumen = counter(len(catalog.Registros), func(i int) string { return catalog.Registros[i].Categoria })
	return catalog
}

// nasPath resuelve el fichero del inventario del NAS dentro del árbol actual: el inventario guarda «destino» como
// ruta absoluta de la máquina donde se depuró y «ruta_relativa» respecto a originales/smb; manda la relativa.
func nasPath(base string, row archivos.Row) string {
	if relative := row.Get("ruta_relativa"); relative != "" {
		return filepath.Join(base, filepath.FromSlash(relative))
	}
	return row.Get("destino")
}
