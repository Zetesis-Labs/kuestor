// Package importar baja de Holded el PDF de las facturas emitidas, registra una importación nueva de exportaciones del
// LROE, regenera datos/ y escribe el informe de lo que cambió respecto a la importación anterior; puede haber varias el
// mismo día. Lee, calcula huellas y escribe; las reglas están en nucleo/importaciones.
package importar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/estructurar"
	"github.com/Zetesis-Labs/kuestor/internal/extraccion"
	"github.com/Zetesis-Labs/kuestor/internal/holdedapi"
	"github.com/Zetesis-Labs/kuestor/internal/inventario"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importaciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

type report struct {
	Version   int                  `json:"version"`
	Fecha     string               `json:"fecha"`
	Anterior  *string              `json:"anterior"`
	Criterio  string               `json:"criterio"`
	Archivos  []inventario.Entrada `json:"archivos"`
	Registros *recordChanges       `json:"registros"`
}

type recordChanges struct {
	Lroe importaciones.Diferencias `json:"lroe"`
}

type snapshot struct {
	lroe []importaciones.Fila
}

// Opciones de una importación: Holded baja antes de la API el PDF de las facturas emitidas si hay clave; Hoy es la
// fecha de la bajada.
type Opciones struct {
	Holded      bool
	Hoy         string
	ClaveHolded string
}

// Run importa bajando antes de la API de Holded el PDF de las facturas emitidas cuando hay clave configurada.
func Run(root string) (string, error) {
	return RunConOpciones(root, Opciones{Holded: true, Hoy: time.Now().Format(time.DateOnly)})
}

// RunConOpciones forma la importación con las exportaciones más recientes, la registra, regenera extracciones y
// datos/ y escribe datos/importaciones/<fecha>.json. Si no hay exportaciones nuevas no toca nada.
func RunConOpciones(root string, options Opciones) (string, error) {
	var notes []string
	if options.Holded {
		key := options.ClaveHolded
		if key == "" {
			var err error
			if key, err = holdedapi.Clave(); err != nil {
				return "", err
			}
		}
		if key == "" {
			notes = append(notes, "Sin clave de la API de Holded (HOLDED_API_KEY o ~/.config/archivo-fiscal/holded-api-key): no se bajan los PDF de las facturas emitidas.")
		} else {
			message, _, err := holdedapi.PDFEmitidas(root, options.Hoy, holdedapi.Nuevo(key), 0)
			if err != nil {
				return "", err
			}
			notes = append(notes, message)
		}
	}
	summary, err := importFiles(root)
	if err != nil {
		return "", err
	}
	return strings.Join(append(notes, summary), "\n"), nil
}

func importFiles(root string) (string, error) {
	lote, rows, err := selectExports(root)
	if err != nil {
		return "", err
	}
	inventory, _, err := inventario.Leer(root)
	if err != nil {
		return "", err
	}
	entries, err := describe(root, lote, rows)
	if err != nil {
		return "", err
	}
	var previous *inventario.Importacion
	if n := len(inventory.Importaciones); n > 0 {
		previous = &inventory.Importaciones[n-1]
		if sameFiles(previous.Archivos, entries) {
			message := fmt.Sprintf("Sin exportaciones nuevas: la última importación sigue siendo la del %s.", previous.Fecha)
			changed, err := refresh(root)
			if err != nil {
				return "", err
			}
			if changed > 0 {
				message += fmt.Sprintf("\nDatos regenerados con el criterio actual: cambian %d ficheros de datos/.", changed)
			}
			return message, nil
		}
		if previous.Fecha > lote.Fecha {
			return "", fmt.Errorf("las exportaciones más recientes llevan fecha %s y ya hay una importación del %s con otros archivos",
				lote.Fecha, previous.Fecha)
		}
	}
	var before snapshot
	var anterior *string
	if previous != nil {
		anterior = &previous.Fecha
		if before, err = readSnapshot(root); err != nil {
			return "", err
		}
	}
	current := inventario.Importacion{Fecha: lote.Fecha, Anterior: anterior, Archivos: entries,
		Informe: reportPath(inventory.Importaciones, lote.Fecha)}
	saved := inventory
	inventory.Version, inventory.Criterio = 1, importaciones.Criterio
	inventory.Importaciones = append(slices.Clone(inventory.Importaciones), current)
	if err := inventario.Escribir(root, inventory); err != nil {
		return "", err
	}
	if err := regenerate(root); err != nil {
		if len(saved.Importaciones) > 0 {
			inventario.Escribir(root, saved)
		} else {
			os.Remove(filepath.Join(root, inventario.Ruta))
		}
		return "", fmt.Errorf("%w; la importación no queda registrada y extracciones/ puede haber cambiado: git checkout extracciones/ lo restaura", err)
	}
	after, err := readSnapshot(root)
	if err != nil {
		return "", err
	}
	result := report{Version: 2, Fecha: lote.Fecha, Anterior: anterior, Criterio: importaciones.Criterio, Archivos: entries}
	if previous != nil {
		result.Registros = &recordChanges{Lroe: importaciones.Comparar(before.lroe, after.lroe)}
	}
	if err := archivos.WriteJSON(filepath.Join(root, current.Informe), result, 0o600); err != nil {
		return "", err
	}
	return summary(result, current.Informe), nil
}

// reportPath da a cada importación su informe; la segunda del mismo día y siguientes llevan -2, -3…
func reportPath(previous []inventario.Importacion, date string) string {
	sameDay := 0
	for _, item := range previous {
		if item.Fecha == date {
			sameDay++
		}
	}
	if sameDay == 0 {
		return "datos/importaciones/" + date + ".json"
	}
	return fmt.Sprintf("datos/importaciones/%s-%d.json", date, sameDay+1)
}

// selectExports clasifica las exportaciones presentes, lee de cada CSV del LROE sus filas y ejercicios, y forma el
// lote; devuelve también el recuento de filas por ruta.
func selectExports(root string) (importaciones.Lote, map[string]int, error) {
	var candidates []importaciones.Archivo
	rows := map[string]int{}
	for _, path := range archivos.Files(filepath.Join(root, "originales/lroe"), "") {
		candidate, ok := importaciones.Clasificar(filepath.ToSlash(archivos.Relative(root, path)))
		if !ok {
			continue
		}
		count, years, err := lroeFacts(path, candidate.Tipo)
		if err != nil {
			return importaciones.Lote{}, nil, err
		}
		rows[candidate.Ruta] = count
		if years != nil {
			candidate.Ejercicios = years
		}
		candidates = append(candidates, candidate)
	}
	lote, err := importaciones.Seleccionar(candidates)
	return lote, rows, err
}

// describe calcula huella y tamaño de cada exportación y anota sus filas y ejercicios; conserva el
// origen anotado en inventarios/lroe-exportaciones.json cuando existe.
func describe(root string, lote importaciones.Lote, rows map[string]int) ([]inventario.Entrada, error) {
	origins := map[string]string{}
	var legacy []struct {
		Archivo string `json:"archivo"`
		Origen  string `json:"origen"`
	}
	if archivos.ReadJSON(filepath.Join(root, "inventarios/lroe-exportaciones.json"), &legacy) == nil {
		for _, item := range legacy {
			origins[item.Archivo] = item.Origen
		}
	}
	entries := make([]inventario.Entrada, 0, len(lote.Archivos))
	for _, file := range lote.Archivos {
		path := filepath.Join(root, file.Ruta)
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		count := rows[file.Ruta]
		entry := inventario.Entrada{Ruta: file.Ruta, Tipo: file.Tipo, FechaExportacion: file.Fecha,
			SHA256: archivos.Digest(path), Bytes: info.Size(), Filas: &count, Ejercicios: file.Ejercicios}
		if origin, ok := origins[file.Ruta]; ok {
			entry.Origen = &origin
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

var dmy = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})$`)

// lroeFacts cuenta las filas de una exportación del LROE y, en un CSV, los ejercicios de sus fechas; una página de
// una consulta al servicio ya lleva su ejercicio en la ruta.
func lroeFacts(path, kind string) (int, []string, error) {
	if subchapter, ok := lroe.DeRuta(filepath.ToSlash(path)); ok {
		data, err := os.ReadFile(path)
		if err != nil {
			return 0, nil, err
		}
		_, rows, err := lroe.Leer(subchapter, data)
		if err != nil {
			return 0, nil, fmt.Errorf("%s: %w", path, err)
		}
		return len(rows), nil, nil
	}
	records, err := archivos.ReadRecords(path, ';')
	if err != nil || len(records) == 0 {
		return 0, nil, fmt.Errorf("%s: %v", path, err)
	}
	dateField := "Fecha expedición"
	if kind == importaciones.LroeBienes {
		dateField = "Fecha operación"
	}
	column := slices.Index(records[0], dateField)
	if column < 0 {
		return 0, nil, fmt.Errorf("%s: falta la columna %s", path, dateField)
	}
	var years []string
	for i, values := range records[1:] {
		if column >= len(values) {
			return 0, nil, fmt.Errorf("%s:%d: fila corta", path, i+2)
		}
		match := dmy.FindStringSubmatch(values[column])
		if match == nil {
			return 0, nil, fmt.Errorf("%s:%d: fecha inválida %q", path, i+2, values[column])
		}
		if !slices.Contains(years, match[3]) {
			years = append(years, match[3])
		}
	}
	slices.Sort(years)
	return len(records) - 1, years, nil
}

func sameFiles(previous, current []inventario.Entrada) bool {
	if len(previous) != len(current) {
		return false
	}
	seen := map[string]bool{}
	for _, entry := range previous {
		seen[entry.Ruta+"|"+entry.SHA256] = true
	}
	for _, entry := range current {
		if !seen[entry.Ruta+"|"+entry.SHA256] {
			return false
		}
	}
	return true
}

// regenerate vuelve a extraer y estructurar; un pánico se convierte en error para que Run deshaga el registro.
func regenerate(root string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("regenerando datos/: %v", recovered)
		}
	}()
	if _, err := extraccion.Bizkaia(root); err != nil {
		return err
	}
	if _, err := extraccion.Facturas(root); err != nil {
		return err
	}
	if _, err := extraccion.Textos(root); err != nil {
		return err
	}
	products, err := estructurar.Build(root)
	if err != nil {
		return err
	}
	return estructurar.Write(root, products)
}

// Regenerar vuelve a extraer y estructurar con el criterio del código en marcha, sin importación nueva, y escribe
// datos/ solo si da otra cosa; devuelve cuántos ficheros de datos/ cambian. Sin ninguna importación solo genera un
// datos/ vacío la primera vez, para que el panel tenga qué servir.
func Regenerar(root string) (int, error) {
	inventory, _, err := inventario.Leer(root)
	if err != nil {
		return 0, err
	}
	if len(inventory.Importaciones) == 0 {
		if _, err := os.Stat(filepath.Join(root, "datos", "indice.json")); err == nil {
			return 0, nil
		}
	}
	return refresh(root)
}

// refresh vuelve a extraer y estructurar sin importación nueva y escribe datos/ solo si el criterio actual da otra
// cosa; devuelve cuántos ficheros de datos/ cambian.
func refresh(root string) (changed int, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("regenerando datos/: %v", recovered)
		}
	}()
	if _, err := extraccion.Bizkaia(root); err != nil {
		return 0, err
	}
	if _, err := extraccion.Facturas(root); err != nil {
		return 0, err
	}
	if _, err := extraccion.Textos(root); err != nil {
		return 0, err
	}
	products, err := estructurar.Build(root)
	if err != nil {
		return 0, err
	}
	stale := estructurar.Stale(root, products)
	if len(stale) == 0 {
		return 0, nil
	}
	return len(stale), estructurar.Write(root, products)
}

type lroeRecord struct {
	Tipo   string            `json:"tipo"`
	Fecha  string            `json:"fecha"`
	Campos *jsonorden.Object `json:"campos_origen"`
}

// readSnapshot reduce las anotaciones del LROE de datos/ejercicios a filas comparables.
func readSnapshot(root string) (snapshot, error) {
	var result snapshot
	folders, _ := filepath.Glob(filepath.Join(root, "datos/ejercicios/*"))
	slices.Sort(folders)
	for _, folder := range folders {
		var declared struct {
			Registros []lroeRecord `json:"registros"`
		}
		if err := archivos.ReadJSON(filepath.Join(folder, "lroe.json"), &declared); err != nil {
			return result, err
		}
		for _, record := range declared.Registros {
			field := func(name string) string {
				value, _ := record.Campos.Get(name)
				return str(value)
			}
			key := strings.Join([]string{record.Tipo, field("ID Emisor"), field("ID Destinatario"), field("Serie factura"),
				field("Número factura"), field("Referencia bien"), record.Fecha}, "|")
			row := importaciones.Fila{Clave: key}
			for _, name := range record.Campos.Keys() {
				row.Campos = append(row.Campos, importaciones.Campo{Nombre: name, Valor: field(name)})
			}
			result.lroe = append(result.lroe, row)
		}
	}
	return result, nil
}

func summary(result report, informe string) string {
	lines := []string{fmt.Sprintf("Importación del %s registrada: %d archivos; informe en %s.", result.Fecha,
		len(result.Archivos), informe)}
	if result.Registros == nil {
		lines = append(lines, "Primera importación: sin anterior con la que comparar registros.")
	} else {
		diff := result.Registros.Lroe
		lines = append(lines, fmt.Sprintf("LROE respecto al %s: %d nuevos, %d modificados, %d desaparecidos.", *result.Anterior,
			len(diff.Nuevos), len(diff.Modificados), len(diff.Desaparecidos)))
	}
	return strings.Join(lines, "\n")
}

func str(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case json.Number:
		return string(v)
	case bool:
		return strconv.FormatBool(v)
	}
	return fmt.Sprint(value)
}
