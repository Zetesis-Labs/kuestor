// Package archivos reúne la lectura y escritura de archivos de las órdenes, con la semántica de pathlib y csv de
// Python que fijó los datos.
package archivos

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

func Digest(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return DigestBytes(data)
}

func DigestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func Relative(base, path string) string {
	name, err := filepath.Rel(base, path)
	if err != nil || name == ".." || strings.HasPrefix(name, "../") {
		panic(path + " no está dentro de " + base)
	}
	return filepath.ToSlash(name)
}

// ReadJSON lee conservando los números como json.Number.
func ReadJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode(target)
}

func ReadValue(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jsonorden.Decode(data)
}

// Row es una fila de CSV con sus cabeceras, como csv.DictReader.
type Row struct {
	Headers []string
	Values  []string
}

func (r Row) Get(header string) string {
	for i, name := range r.Headers {
		if name == header && i < len(r.Values) {
			return r.Values[i]
		}
	}
	return ""
}

// Object conserva el orden de las cabeceras; las columnas que faltan valen null.
func (r Row) Object() *jsonorden.Object {
	object := &jsonorden.Object{}
	for i, name := range r.Headers {
		if i < len(r.Values) {
			object.Set(name, r.Values[i])
		} else {
			object.Set(name, nil)
		}
	}
	return object
}

// ReadCSV lee un CSV en UTF-8 con o sin BOM; la primera fila son las cabeceras.
func ReadCSV(path string, comma rune) ([]Row, error) {
	records, err := ReadRecords(path, comma)
	if err != nil || len(records) == 0 {
		return nil, err
	}
	rows := make([]Row, 0, len(records)-1)
	for _, record := range records[1:] {
		if len(record) == 1 && record[0] == "" {
			continue
		}
		rows = append(rows, Row{Headers: records[0], Values: record})
	}
	return rows, nil
}

func ReadRecords(path string, comma rune) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = comma, -1, true
	var records [][]string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return records, nil
		}
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
}

func WriteJSON(path string, value any, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(jsonorden.Marshal(value), '\n'), mode)
}

// CrearNuevo escribe un fichero que no existía, con sus carpetas; si ya existe falla sin tocarlo, que es como se
// guarda un original.
func CrearNuevo(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// CrearJSON es CrearNuevo de un valor en JSON con el formato de WriteJSON.
func CrearJSON(path string, value any) error {
	return CrearNuevo(path, append(jsonorden.Marshal(value), '\n'))
}

// Files lista los archivos bajo base, siguiendo enlaces a archivos pero no a carpetas interiores, ordenados por
// ruta, como Path.rglob de Python.
func Files(base, suffix string) []string {
	var paths []string
	start, err := filepath.EvalSymlinks(base)
	if err != nil {
		return nil
	}
	filepath.WalkDir(start, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, suffix) {
			return nil
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			paths = append(paths, filepath.Join(base, Relative(start, path)))
		}
		return nil
	})
	slices.Sort(paths)
	return paths
}

// SplitLines parte como str.splitlines de Python.
func SplitLines(text string) []string {
	var lines []string
	start := 0
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', ' ', ' ':
			lines = append(lines, string(runes[start:i]))
			start = i + 1
		case '\r':
			lines = append(lines, string(runes[start:i]))
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			start = i + 1
		}
	}
	if start < len(runes) {
		lines = append(lines, string(runes[start:]))
	}
	return lines
}

// Round reproduce round(x, n) de Python para flotantes: redondeo correcto del valor binario.
func Round(x float64, digits int) float64 {
	rounded, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', digits, 64), 64)
	return rounded
}

// Suffix, Stem y WithSuffix siguen a PurePath de Python sobre el último componente de la ruta.
func Suffix(path string) string {
	name := filepath.Base(filepath.ToSlash(path))
	if i := strings.LastIndex(name, "."); i > 0 && i < len(name)-1 {
		return name[i:]
	}
	return ""
}

func Stem(name string) string {
	return strings.TrimSuffix(name, Suffix(name))
}

func WithSuffix(path, suffix string) string {
	return strings.TrimSuffix(path, Suffix(path)) + suffix
}

// WriteCSV escribe como csv.DictWriter de Python: columnas en orden de aparición, fin de línea \r\n y comillas
// solo cuando hacen falta. Sin filas no escribe nada.
func WriteCSV(path string, rows []*jsonorden.Object) error {
	if len(rows) == 0 {
		return nil
	}
	var columns []string
	seen := map[string]bool{}
	for _, row := range rows {
		for _, key := range row.Keys() {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}
	var b strings.Builder
	writeRecord(&b, columns)
	for _, row := range rows {
		fields := make([]string, len(columns))
		for i, column := range columns {
			value, _ := row.Get(column)
			fields[i] = PyStr(value)
		}
		writeRecord(&b, fields)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeRecord(b *strings.Builder, fields []string) {
	for i, field := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		if strings.ContainsAny(field, ",\"\r\n") || (len(fields) == 1 && field == "") {
			b.WriteString(`"` + strings.ReplaceAll(field, `"`, `""`) + `"`)
		} else {
			b.WriteString(field)
		}
	}
	b.WriteString("\r\n")
}

// PyStr reproduce str() de Python para los valores que escriben las órdenes.
func PyStr(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "True"
		}
		return "False"
	case float64:
		return jsonorden.FloatRepr(v)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case encoding.TextMarshaler:
		text, _ := v.MarshalText()
		return string(text)
	}
	return fmt.Sprint(value)
}
