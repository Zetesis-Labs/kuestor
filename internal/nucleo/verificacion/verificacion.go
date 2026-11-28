// Package verificacion reúne las reglas de coherencia del archivo de asistencia: estructura y evidencia, no
// validación fiscal.
package verificacion

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

var (
	moneyPattern = regexp.MustCompile(`^-?\d+\.\d{2}$`)
	ibanPattern  = regexp.MustCompile(`ES\d{22}`)
	nifPattern   = regexp.MustCompile(`^\d{8}[A-Z]$`)
	Hashed       = map[string]bool{"documento_original": true, "justificante_presentacion": true, "borrador_sin_presentar": true}
	required     = []string{"perfil-fiscal.json", "estado-fiscal.json", "fuentes.json",
		"plantillas/declaracion.json"}
	statuses = map[string]bool{"sin_preparar": true, "en_preparacion": true, "borrador_revisado": true,
		"presentado_por_titular_pendiente_justificante": true, "presentado_verificado": true}
	dateFields = map[string]bool{"fecha_nacimiento": true, "fecha_adquisicion": true, "actualizado_el": true,
		"verificado_el": true, "desde": true, "hasta": true, "fecha_limite": true, "fecha_presentacion": true,
		"presentada_el": true, "efectos_indicados": true}
	profileFacts = []string{"identidad", "domicilio_ultimo_declarado", "actividad", "irpf", "iva", "roi", "vivienda",
		"seguridad_social"}
)

const nifLetters = "TRWAGMYFPDXBNJZSQVHLCKE"

type Source struct{ Tipo, Ruta, SHA256 string }

type Sources struct {
	Keys  []string
	ByKey map[string]Source
}

func NewSources(registry *jsonorden.Object) Sources {
	sources := Sources{ByKey: map[string]Source{}}
	for _, key := range registry.Keys() {
		item := object(registry, key)
		sources.Keys = append(sources.Keys, key)
		sources.ByKey[key] = Source{Tipo: text(item, "tipo"), Ruta: text(item, "ruta"), SHA256: text(item, "sha256")}
	}
	return sources
}

func (s Sources) has(key any) bool {
	name, ok := key.(string)
	_, found := s.ByKey[name]
	return ok && found
}

func (s Sources) kind(key any) string {
	name, _ := key.(string)
	return s.ByKey[name].Tipo
}

// Fact es lo que la cáscara averigua de cada fuente: si el archivo existe, si está dentro del repositorio y
// su SHA-256.
type Fact struct {
	Exists, Inside bool
	SHA256         string
}

func RequiredErrors(names map[string]bool) []string {
	var errors []string
	for _, name := range required {
		if !names[name] {
			errors = append(errors, "Falta "+name)
		}
	}
	return errors
}

func SourceErrors(sources Sources, facts map[string]Fact) []string {
	var errors []string
	for _, key := range sources.Keys {
		source, found := sources.ByKey[key], facts[key]
		if source.Ruta == "" || !found.Exists {
			errors = append(errors, fmt.Sprintf("Fuente %s: archivo inexistente", key))
		}
		if !found.Inside {
			errors = append(errors, fmt.Sprintf("Fuente %s: ruta fuera del repositorio", key))
		}
		if Hashed[source.Tipo] && found.Exists && source.SHA256 != found.SHA256 {
			errors = append(errors, fmt.Sprintf("Fuente %s: SHA-256 ausente o distinto del archivo", key))
		}
	}
	return errors
}

func fieldErrors(value any, location string, sources Sources, field string) []string {
	var errors []string
	if strings.HasSuffix(field, "_eur") && value != nil {
		if amount, ok := value.(string); !ok || !moneyPattern.MatchString(amount) {
			errors = append(errors, location+": importe requiere cadena decimal de dos posiciones")
		}
	}
	if list, ok := value.([]any); ok && (field == "fuentes" || field == "confirmaciones_fuentes") {
		for _, key := range list {
			if !sources.has(key) {
				errors = append(errors, fmt.Sprintf("%s: referencia desconocida %s", location, repr(key)))
			}
		}
	}
	switch v := value.(type) {
	case *jsonorden.Object:
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			errors = append(errors, fieldErrors(item, location+"."+key, sources, key)...)
		}
	case []any:
		for index, item := range v {
			errors = append(errors, fieldErrors(item, fmt.Sprintf("%s[%d]", location, index), sources, "")...)
		}
	case string:
		if dateFields[field] && !isoDate(v) {
			errors = append(errors, location+": fecha ISO inválida")
		}
		if ibanPattern.MatchString(v) {
			errors = append(errors, location+": IBAN fuera del alcance del perfil")
		}
	}
	return errors
}

func periodErrors(name string, doc *jsonorden.Object, sources Sources) []string {
	var errors, missing []string
	for _, key := range []string{"id", "impuesto", "ejercicio", "periodo", "desde", "hasta"} {
		if value, _ := doc.Get(key); !jsonorden.Truthy(value) {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		errors = append(errors, fmt.Sprintf("%s: faltan %s", name, repr(toAny(missing))))
	}
	if tax := text(doc, "impuesto"); tax != "IVA" && tax != "IRPF" {
		errors = append(errors, name+": impuesto inválido")
	}
	if !statuses[text(doc, "estado")] {
		errors = append(errors, name+": estado desconocido")
	}
	from, _ := doc.Get("desde")
	to, _ := doc.Get("hasta")
	if jsonorden.Truthy(from) && jsonorden.Truthy(to) {
		year, _ := doc.Get("ejercicio")
		start, end := text(doc, "desde"), text(doc, "hasta")
		prefix := str(year)
		if start > end || !strings.HasPrefix(start, prefix) || !strings.HasPrefix(end, prefix) {
			errors = append(errors, name+": intervalo incoherente con ejercicio")
		}
	}
	if text(doc, "estado") == "presentado_verificado" {
		submission := object(doc, "presentacion")
		complete := true
		for _, key := range []string{"fecha", "numero_registro", "fuentes"} {
			value, _ := submission.Get(key)
			complete = complete && jsonorden.Truthy(value)
		}
		if !complete {
			errors = append(errors, name+": presentación sin fecha, registro o fuentes")
		}
		if !anyProof(sources, list(submission, "fuentes")) {
			errors = append(errors, name+": presentación sin justificante registrado")
		}
	}
	for _, item := range list(object(doc, "saldos"), "origenes") {
		origin, _ := item.(*jsonorden.Object)
		source, _ := origin.Get("fuente")
		if !sources.has(source) {
			errors = append(errors, name+": origen de saldo desconocido")
		} else if kind := sources.kind(source); (kind == "calculo_propuesto" || kind == "borrador_sin_presentar") &&
			text(origin, "estado") != "propuesto_no_utilizable" {
			errors = append(errors, name+": un borrador o propuesta no es saldo utilizable")
		}
	}
	return errors
}

func DocumentErrors(name string, value any, sources Sources) []string {
	doc, ok := value.(*jsonorden.Object)
	if version, _ := doc.Get("version"); !ok || !isOne(version) {
		return []string{name + ": objeto con version=1 requerido"}
	}
	errors := fieldErrors(doc, name, sources, "")
	if strings.HasPrefix(name, "periodos/") {
		errors = append(errors, periodErrors(name, doc, sources)...)
	}
	return errors
}

func ProfileErrors(value any) []string {
	var errors []string
	profile, _ := value.(*jsonorden.Object)
	nif := text(object(object(profile, "identidad"), "valor"), "nif")
	if !nifPattern.MatchString(nif) || !validLetter(nif) {
		errors = append(errors, "perfil-fiscal.json: NIF o letra inválidos")
	}
	for _, name := range profileFacts {
		fact := object(profile, name)
		for _, key := range []string{"valor", "estado", "verificado_el", "fuentes"} {
			if _, ok := fact.Get(key); !ok {
				errors = append(errors, fmt.Sprintf("perfil-fiscal.json: %s sin evidencia mínima", name))
				break
			}
		}
	}
	return errors
}

func validLetter(nif string) bool {
	number, _ := strconv.Atoi(nif[:8])
	return nifLetters[number%23] == nif[8]
}

func StateErrors(value any, sources Sources) []string {
	state, _ := value.(*jsonorden.Object)
	iva := object(state, "iva")
	if text(iva, "estado") != "presentado_verificado" {
		return nil
	}
	registry, _ := iva.Get("registro")
	if jsonorden.Truthy(registry) && anyProof(sources, list(iva, "fuentes")) {
		return nil
	}
	return []string{"estado-fiscal.json: último IVA sin registro/justificante"}
}

func anyProof(sources Sources, keys []any) bool {
	for _, key := range keys {
		if sources.kind(key) == "justificante_presentacion" {
			return true
		}
	}
	return false
}

// PendingOriginals cuenta, por carpeta, los originales a los que aún no remite ningún JSON.
func PendingOriginals(files, linked []string) map[string]int {
	known := map[string]bool{}
	for _, path := range linked {
		known[norm.NFC.String(path)] = true
	}
	pending := map[string]int{}
	for _, path := range files {
		parts := strings.Split(norm.NFC.String(path), "/")
		if strings.HasPrefix(parts[len(parts)-1], ".") || known[strings.Join(parts, "/")] {
			continue
		}
		folder := parts[0]
		if parts[0] == "originales" && len(parts) > 1 {
			folder = parts[0] + "/" + parts[1]
		}
		pending[folder]++
	}
	return pending
}

var (
	eightDigits = regexp.MustCompile(`^\d{8}$`)
	weekDate    = regexp.MustCompile(`^(\d{4})(-?)W(\d{2})(-?)(\d?)$`)
)

// isoDate acepta lo mismo que date.fromisoformat de Python 3.13: AAAA-MM-DD, AAAAMMDD y las semanas ISO.
func isoDate(value string) bool {
	digits := value
	if len(value) == 10 && value[4] == '-' && value[7] == '-' {
		digits = value[:4] + value[5:7] + value[8:]
	}
	if eightDigits.MatchString(digits) && (len(value) == 8 || digits != value) {
		year, month, day := atoi(digits[:4]), atoi(digits[4:6]), atoi(digits[6:])
		date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		return year >= 1 && date.Year() == year && int(date.Month()) == month && date.Day() == day
	}
	match := weekDate.FindStringSubmatch(value)
	if match == nil || (match[5] == "" && match[4] != "") || (match[5] != "" && match[2] != match[4]) {
		return false
	}
	year, week, day := atoi(match[1]), atoi(match[3]), 1
	if match[5] != "" {
		day = atoi(match[5])
	}
	_, weeks := time.Date(year, 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	return year >= 1 && week >= 1 && week <= weeks && day >= 1 && day <= 7
}

func atoi(text string) int {
	number, _ := strconv.Atoi(text)
	return number
}
