// Package estructurar organiza los registros existentes en datos/ sin modificar sus fuentes ni calcular impuestos.
// Lee, verifica huellas y escribe; las reglas (enlaces, conciliación, validación, IVA, NAS) están en nucleo/.
package estructurar

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/facturas"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

var (
	originalTypes = map[string]bool{"factura_pdf": true, "adjunto_holded": true, "documento_bizkaia": true,
		"documento_original": true, "justificante_presentacion": true, "borrador_sin_presentar": true, "documento_nas": true}
	limits = []string{
		"Organización por fecha de emisión u operación; la imputación fiscal se decide en cada declaración.",
		"Se conservan abonos y registros anulados; no todos los registros entran en un cálculo fiscal.",
		"El ejercicio en curso está abierto. La presencia de datos no acredita cobertura completa ni deducibilidad.",
		"El catálogo documental no es una lista de liquidaciones vigentes. Consultar estado_fiscal y evidencia.",
		"Los adjuntos de Holded y las facturas del NAS se enlazan a la anotación de la factura del lote que tiene su " +
			"mismo SHA-256 («copia_identica»).",
		"Las facturas PDF anteriores se enlazan a su anotación del LROE por el número que abre el nombre del archivo, o el del " +
			"documento en Holded, con la serie delante o sin ella; si no coincide entero, por el número sin signos ni " +
			"espacios («numero_aproximado»); si tampoco, por el número de una anotación sin factura que aparece en su texto " +
			"(«numero_en_el_texto»). «numero_compartido» significa que varias anotaciones llevan ese número.",
		"Los PDF de facturas recibidas por Kuestor se enlazan solo por la identidad completa de la anotación del 2.1: " +
			"emisor, serie, número y fecha de expedición. Hasta que aparezca en el libro real, el PDF y su expediente " +
			"quedan registrados como fuentes sin anotación enlazada.",
		"El NAS se cataloga según inventarios/smb-clasificacion.json; lo bancario y lo de terceros queda excluido y " +
			"no se sirve.",
	}
)

// Product es un JSON de datos/ con su ruta relativa.
type Product struct {
	Name  string
	Value any
}

type builder struct {
	root, extractions string
	sources           *sources
	imports           inventario.Importaciones
	current           inventario.Importacion
	cerrados          map[string]bool
}

// confirmado dice si el titular cerró el expediente: confirma que esa declaración se presentó (ADR 0014).
func (b *builder) confirmado(modelo string, ejercicio int, periodo string) bool {
	if b.cerrados == nil {
		b.cerrados = map[string]bool{}
		if path := b.path(filepath.FromSlash(expedientes.Ruta)); existe(path) {
			for _, item := range read[expedientes.Archivo](path).Decisiones {
				if item.Estado == "cerrado" {
					b.cerrados[fmt.Sprintf("%s|%d|%s", item.Modelo, item.Ejercicio, item.Periodo)] = true
				}
			}
		}
	}
	return b.cerrados[fmt.Sprintf("%s|%d|%s", modelo, ejercicio, periodo)]
}

func (b *builder) path(parts ...string) string {
	return filepath.Join(append([]string{b.root}, parts...)...)
}

func read[T any](path string) T {
	var value T
	if err := archivos.ReadJSON(path, &value); err != nil {
		fail("%s: %v", path, err)
	}
	return value
}

// existe dice si una entrada opcional del árbol está presente; las que faltan valen como vacías, pero un fichero que
// no se puede consultar es un fallo, no una ausencia.
func existe(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	}
	if !errors.Is(err, fs.ErrNotExist) {
		fail("%s: %v", path, err)
	}
	return false
}

func csvRows(path string, comma rune) []archivos.Row {
	rows, err := archivos.ReadCSV(path, comma)
	if err != nil {
		fail("%s: %v", path, err)
	}
	return rows
}

// pyStr reproduce str() sobre un valor leído con parse_float=Decimal.
func pyStr(value any) string {
	switch v := value.(type) {
	case nil:
		return "None"
	case string:
		return v
	case bool:
		if v {
			return "True"
		}
		return "False"
	case json.Number:
		return decimalOrInteger(v)
	}
	return fmt.Sprint(value)
}

func decimalOrInteger(number json.Number) string {
	if strings.ContainsAny(string(number), ".eE") {
		return importes.DecimalString(string(number))
	}
	return string(number)
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func money(value any) *string {
	result, err := importes.Money(value)
	if err != nil {
		fail("%v", err)
	}
	return result
}

// Build genera los JSON de datos/ a partir de las extracciones y los inventarios.
func Build(root string) (products []Product, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			problem, ok := recovered.(failure)
			if !ok {
				panic(recovered)
			}
			err = problem.error
		}
	}()
	b := &builder{root: root, extractions: filepath.Join(root, "extracciones"), sources: newSources(root)}
	imports, _, err := inventario.Leer(root)
	if err != nil {
		return nil, err
	}
	b.imports = imports
	if n := len(imports.Importaciones); n > 0 {
		b.current = imports.Importaciones[n-1]
	}
	b.loadImports()
	envios := b.loadEnvios()
	lroe := b.loadLroe()
	b.linkRecibidas(lroe)
	b.linkJustificantes(lroe)
	lroeIndex := facturas.IndexarLroe(lroe.all())
	invoices, pending, byHash := b.linkInvoices(lroeIndex)
	withoutEntry := b.linkByText(byHash, lroeIndex, append(pending, b.linkHoldedPDFs(byHash, lroeIndex)...))
	_, attachments, unmatchedAttachments := b.linkAttachments(byHash)
	products = append(products, Product{"lroe-envios.json", envios})
	documents, docByPath := b.loadDocuments()
	b.attachBoxes(docByPath)
	b.attachRegistrations(docByPath)
	products = append(products, Product{"documentos-nas.json", b.loadNAS(byHash)})
	entriesWithoutPDF := []string{}
	for _, record := range lroe.all() {
		if record.Tipo != "bien" && record.Numero != nil && (record.EstadoLroe == nil || *record.EstadoLroe != "Anulado") &&
			len(record.DocumentosOriginales) == 0 {
			entriesWithoutPDF = append(entriesWithoutPDF, record.ID)
		}
	}

	years := map[int]bool{}
	for _, year := range lroe.order {
		years[year] = true
	}
	for _, row := range lroe.all() {
		if row.Tipo == "bien" {
			continue
		}
		if fecha, err := time.Parse(time.DateOnly, modelos.FechaDevengo(row)); err == nil {
			years[fecha.Year()] = true
		}
	}
	for _, key := range documents.order {
		if key.known {
			years[key.year] = true
		}
	}
	first303 := b.firstPeriod("303")
	var summaries []summary
	for _, year := range slices.Sorted(mapsKeys(years)) {
		folder := fmt.Sprintf("ejercicios/%d", year)
		lroeYear, documentsYear := lroe.get(year), documents.get(yearKey{true, year})
		products = append(products,
			Product{folder + "/lroe.json", yearRecords{1, year, lroeYear}},
			Product{folder + "/documentos.json", yearRecords{1, year, documentsYear}},
			Product{folder + "/iva.json", declaraciones.VatYearConContexto(year, b.current.Fecha, documentsYear, lroe.all(), first303, contextoIVA(documents.get(yearKey{true, year - 1}), b.confirmado("390", year-1, "ANUAL")))})
		files := &jsonorden.Object{}
		for _, name := range []string{"lroe", "documentos", "iva"} {
			files.Set(name, fmt.Sprintf("datos/%s/%s.json", folder, name))
		}
		summaries = append(summaries, summary{
			Ejercicio:  year,
			Lroe:       counter(len(lroeYear), func(i int) string { return lroeYear[i].Tipo }),
			Documentos: len(documentsYear),
			Archivos:   files,
		})
	}
	products = append(products,
		Product{"documentos-sin-ejercicio.json", struct {
			Version   int                   `json:"version"`
			Registros []*registros.Document `json:"registros"`
		}{1, documents.get(yearKey{})}},
		Product{"fuentes.json", struct {
			Version   int               `json:"version"`
			BaseRutas string            `json:"base_rutas"`
			Fuentes   *jsonorden.Object `json:"fuentes"`
		}{1, "raiz_del_repositorio", b.sources.object()}})
	var sets []dataset
	for _, folder := range []string{"asistencia", "analisis"} {
		for _, path := range archivos.Files(b.path(folder), ".json") {
			sets = append(sets, dataset{archivos.Relative(root, path), folder})
		}
	}
	reports := make([]string, 0, len(imports.Importaciones))
	for _, item := range imports.Importaciones {
		reports = append(reports, item.Informe)
	}
	products = append(products, Product{"indice.json", index{
		Version: 1, Corte: b.current.Fecha,
		Importaciones: importIndex{inventario.Ruta, b.current.Fecha, b.current.Anterior, b.current.Informe, reports},
		Perfil:        "asistencia/perfil-fiscal.json", Estado: "asistencia/estado-fiscal.json",
		Fuentes: "datos/fuentes.json", Ejercicios: summaries,
		SinEjercicio: "datos/documentos-sin-ejercicio.json",
		Facturas:     invoiceIndex{"inventarios/facturas-lote-usuario.csv", invoices, withoutEntry, entriesWithoutPDF},
		Adjuntos:     attachmentIndex{"inventarios/descargas-verificadas.json", attachments, unmatchedAttachments},
		NAS:          "datos/documentos-nas.json", EnviosLroe: "datos/lroe-envios.json",
		Conjuntos: sets, Limites: limits,
	}})
	return products, nil
}

func mapsKeys(set map[int]bool) func(func(int) bool) {
	return func(yield func(int) bool) {
		for key := range set {
			if !yield(key) {
				return
			}
		}
	}
}

// counter cuenta como collections.Counter: claves en el orden en que aparecen.
func counter(n int, label func(int) string) *jsonorden.Object {
	counts := &jsonorden.Object{}
	for i := range n {
		current, _ := counts.Get(label(i))
		value, _ := current.(int)
		counts.Set(label(i), value+1)
	}
	return counts
}

type yearRecords struct {
	Version   int `json:"version"`
	Ejercicio int `json:"ejercicio"`
	Registros any `json:"registros"`
}

type summary struct {
	Ejercicio  int               `json:"ejercicio"`
	Lroe       *jsonorden.Object `json:"lroe"`
	Documentos int               `json:"documentos_catalogados"`
	Archivos   *jsonorden.Object `json:"archivos"`
	Cobertura  *bool             `json:"cobertura_fiscal_completa"`
}

type invoiceIndex struct {
	Inventario        string   `json:"inventario"`
	Archivos          int      `json:"archivos"`
	SinAnotacion      []string `json:"sin_anotacion_lroe"`
	AnotacionesSinPDF []string `json:"anotaciones_lroe_sin_pdf"`
}

type attachmentIndex struct {
	Inventario string   `json:"inventario"`
	Archivos   int      `json:"archivos"`
	SinCopia   []string `json:"sin_copia_en_el_lote"`
}

type dataset struct {
	Ruta  string `json:"ruta"`
	Grupo string `json:"grupo"`
}

type importIndex struct {
	Inventario string   `json:"inventario"`
	Ultima     string   `json:"ultima"`
	Anterior   *string  `json:"anterior"`
	Informe    string   `json:"informe"`
	Informes   []string `json:"informes"`
}

type index struct {
	Version       int             `json:"version"`
	Corte         string          `json:"corte_exportaciones"`
	Importaciones importIndex     `json:"importaciones"`
	Perfil        string          `json:"perfil"`
	Estado        string          `json:"estado_vigente"`
	Fuentes       string          `json:"fuentes"`
	Ejercicios    []summary       `json:"ejercicios"`
	SinEjercicio  string          `json:"documentos_sin_ejercicio"`
	Facturas      invoiceIndex    `json:"facturas_pdf"`
	Adjuntos      attachmentIndex `json:"adjuntos_holded"`
	NAS           string          `json:"documentos_nas"`
	EnviosLroe    string          `json:"envios_lroe"`
	Conjuntos     []dataset       `json:"conjuntos"`
	Limites       []string        `json:"limites"`
}

// byYear agrupa registros por ejercicio como un defaultdict de Python: los años en el orden en que aparecen,
// también los que solo se consultaron.
type byYear[T any] struct {
	order   []int
	records map[int][]T
}

func (y *byYear[T]) get(year int) []T {
	if y.records == nil {
		y.records = map[int][]T{}
	}
	if _, ok := y.records[year]; !ok {
		y.order = append(y.order, year)
		y.records[year] = []T{}
	}
	return y.records[year]
}

func (y *byYear[T]) add(year int, record T) {
	y.records[year] = append(y.get(year), record)
}

func (y *byYear[T]) all() []T {
	var records []T
	for _, year := range y.order {
		records = append(records, y.records[year]...)
	}
	return records
}

type yearKey struct {
	known bool
	year  int
}

type documentsByYear struct {
	order   []yearKey
	records map[yearKey][]*registros.Document
}

func (d *documentsByYear) get(key yearKey) []*registros.Document {
	if d.records == nil {
		d.records = map[yearKey][]*registros.Document{}
	}
	if _, ok := d.records[key]; !ok {
		d.order = append(d.order, key)
		d.records[key] = []*registros.Document{}
	}
	return d.records[key]
}

func (d *documentsByYear) add(key yearKey, record *registros.Document) {
	d.records[key] = append(d.get(key), record)
}

var dmy = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})$`)

// dayMonthYear lee fechas como strptime('%d/%m/%Y').
func dayMonthYear(value string) time.Time {
	match := dmy.FindStringSubmatch(value)
	if match == nil {
		fail("Fecha inválida: %s", value)
	}
	day, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	year, _ := strconv.Atoi(match[3])
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if date.Day() != day || int(date.Month()) != month {
		fail("Fecha inválida: %s", value)
	}
	return date
}

// Write escribe cada producto en datos/ con permisos 0600 y borra los JSON de datos/ que ya no se producen.
func Write(root string, products []Product) error {
	for _, product := range products {
		path := filepath.Join(root, "datos", product.Name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, append(jsonorden.Marshal(product.Value), '\n'), 0o600); err != nil {
			return err
		}
		if err := os.Chmod(path, 0o600); err != nil {
			return err
		}
	}
	for _, name := range obsolete(root, products) {
		if err := os.Remove(filepath.Join(root, "datos", filepath.FromSlash(name))); err != nil {
			return err
		}
	}
	return nil
}

// Stale da los productos ausentes o distintos de lo que hay escrito en datos/ y los JSON de datos/ que ya no se
// producen.
func Stale(root string, products []Product) []string {
	var stale []string
	for _, product := range products {
		current, err := os.ReadFile(filepath.Join(root, "datos", product.Name))
		if err != nil || !bytes.Equal(current, append(jsonorden.Marshal(product.Value), '\n')) {
			stale = append(stale, product.Name)
		}
	}
	return append(stale, obsolete(root, products)...)
}

// obsolete da los JSON de datos/ que ninguno de los productos escribe; los informes de datos/importaciones/ los
// escribe la importación y no cuentan.
func obsolete(root string, products []Product) []string {
	produced := map[string]bool{}
	for _, product := range products {
		produced[product.Name] = true
	}
	folder := filepath.Join(root, "datos")
	var names []string
	for _, path := range archivos.Files(folder, ".json") {
		name := filepath.ToSlash(archivos.Relative(folder, path))
		if !produced[name] && !strings.HasPrefix(name, "importaciones/") {
			names = append(names, name)
		}
	}
	return names
}

func Summary(products []Product) string {
	var sources int
	var years []summary
	for _, product := range products {
		switch value := product.Value.(type) {
		case index:
			years = value.Ejercicios
		case struct {
			Version   int               `json:"version"`
			BaseRutas string            `json:"base_rutas"`
			Fuentes   *jsonorden.Object `json:"fuentes"`
		}:
			sources = value.Fuentes.Len()
		}
	}
	lines := []string{fmt.Sprintf("OK: %d JSON, %d fuentes. Registros y totales contrastados con inventarios previos.", len(products), sources)}
	for _, year := range years {
		lines = append(lines, fmt.Sprintf("%d: LROE %s; documentos %d", year.Ejercicio, countsRepr(year.Lroe), year.Documentos))
	}
	return strings.Join(lines, "\n")
}

func countsRepr(counts *jsonorden.Object) string {
	var items []string
	for _, key := range counts.Keys() {
		value, _ := counts.Get(key)
		items = append(items, fmt.Sprintf("'%s': %d", key, value))
	}
	return "{" + strings.Join(items, ", ") + "}"
}
