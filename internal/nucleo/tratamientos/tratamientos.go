// Package tratamientos guarda las decisiones del titular sobre los elementos de la revisión (corregir, pendiente o
// aceptada) con nota, historial y la huella del fondo que se juzgó, y sabe resumir ese fondo.
package tratamientos

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/recurrentes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

const Criterio = "Cada tratamiento se refiere a un aviso de los modelos recompuestos (ejercicio|periodo|modelo|codigo|casilla), " +
	"a una anotación del LROE (tipo|emisor|destinatario|serie|numero|referencia del bien|fecha) sin PDF enlazado " +
	"(justificante), cuyo número de factura figura en otra anotación del mismo emisor (numero) o que el titular marca a " +
	"mano (anotacion; solo entra en la cola cuando se marca), a una factura PDF del archivo que no consta en el LROE " +
	"(factura, por su ruta) o a una anotación que una regla recurrente espera en el LROE y falta, está anulada o difiere " +
	"en importe (clave del gasto: subcapítulo|fecha|epígrafe|concepto|línea), donde aceptada significa que no se " +
	"anotará, o a una declaración presentada sin justificante en el archivo o fuera de plazo (presentacion: " +
	"modelo|ejercicio|periodo|motivo). Las anuladas no cuentan como repetidas ni como faltas de PDF, ni una factura " +
	"anulada por la rectificativa que la anula entera (importe opuesto, mismo emisor y número que empieza por el suyo), " +
	"que tampoco necesita PDF propio. Estados: corregir (hay que arreglarlo en el " +
	"LROE o en el archivo), pendiente (revisar o esperar) y aceptada (se asume y no se tocará). El historial nunca se " +
	"borra. La huella resume el fondo del elemento tratado: de un aviso, su código, su casilla y sus cifras, no el " +
	"texto con que se explica; de una factura del LROE, su estado y su IVA, no los campos del IRPF ni el nombre de la " +
	"contraparte. Si el fondo cambia, el tratamiento queda desfasado y hay que confirmarlo de nuevo. Un elemento que desaparece sale de la cola y su tratamiento pasa a resueltas; así " +
	"pasan las discrepancias con Holded tratadas antes del 23/10/2026. Marcar no modifica el LROE: lo hace el titular."

// Version es la del archivo de tratamientos; la 2 cambió la huella de avisos y anotaciones (ActualizarHuellas).
const Version = 2

var (
	Estados = []string{"corregir", "pendiente", "aceptada"}
	Objetos = []string{"aviso", "justificante", "numero", "factura", "anotacion", "falta", "presentacion"}
)

type Peticion struct {
	Objeto string `json:"objeto"`
	Clave  string `json:"clave"`
	Estado string `json:"estado"`
	Nota   string `json:"nota"`
}

type Paso struct {
	Estado string `json:"estado"`
	Nota   string `json:"nota"`
	Fecha  string `json:"fecha"`
}

type Tratamiento struct {
	Objeto        string `json:"objeto"`
	Clave         string `json:"clave"`
	Estado        string `json:"estado"`
	Nota          string `json:"nota"`
	Huella        string `json:"huella"`
	ActualizadoEl string `json:"actualizado_el"`
	Historial     []Paso `json:"historial"`
}

type Archivo struct {
	Version      int           `json:"version"`
	Criterio     string        `json:"criterio"`
	Tratamientos []Tratamiento `json:"tratamientos"`
}

// Huella resume unas partes en dieciséis caracteres hexadecimales; es la forma de todas las huellas de la cola.
func Huella(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return hex.EncodeToString(sum[:8])
}

// HuellaAviso resume lo que afirma un aviso: código, casilla y fondo.
func HuellaAviso(aviso modelos.Aviso) string {
	box := ""
	if aviso.Casilla != nil {
		box = *aviso.Casilla
	}
	return Huella(append([]string{"aviso", aviso.Codigo, box}, aviso.Fondo...)...)
}

// rotulosV1 devuelve a los avisos los rótulos de casilla con que se calcularon las huellas de la versión 1.
var rotulosV1 = strings.NewReplacer(
	"(IVA deducible en operaciones interiores)", "(IVA deducible en operaciones interiores corrientes)",
	"(Porcentaje de tributación en Bizkaia)", "(Porcentaje de prorrata)",
	"(Cuota atribuible a Bizkaia)", "(Atribuible a la Administración)",
	"(Base imponible al 21 %)", "(Base imponible al 21 %, neta de rectificativas)",
	"(Cuota devengada al 21 %)", "(Cuota devengada al 21 %, neta de rectificativas)",
)

// HuellaAvisoV1 es la huella de un aviso en la versión 1 del archivo, con el texto y la gravedad.
func HuellaAvisoV1(aviso modelos.Aviso) string {
	box := ""
	if aviso.Casilla != nil {
		box = *aviso.Casilla
	}
	return Huella("aviso", aviso.Codigo, aviso.Gravedad, box, rotulosV1.Replace(aviso.Texto))
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func field(record *registros.Lroe, key string) string {
	if record.CamposOrigen == nil {
		return ""
	}
	value, _ := record.CamposOrigen.Get(key)
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

// ClaveAnotacion identifica una anotación del LROE por los mismos campos con los que se comparan las importaciones.
func ClaveAnotacion(record *registros.Lroe) string {
	return strings.Join([]string{record.Tipo, field(record, "ID Emisor"), field(record, "ID Destinatario"), field(record, "Serie factura"),
		field(record, "Número factura"), field(record, "Referencia bien"), record.Fecha}, "|")
}

var (
	camposIRPF = regexp.MustCompile(`^(?:Concepto|Importe gasto IRPF|Actividad|Importe ingreso IRPF/Ganancia patrimonial|` +
		`Referencia del bien/agrupación) \d+$|^Apellidos y Nombre o Razón Social (?:Emisor|Destinatario)$`)
	bienAfecto     = regexp.MustCompile(`^Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF \d+$`)
	regimenRecargo = regexp.MustCompile(`^Recargo de equivalencia o Régimen simplificado \d+$`)
)

// HuellaAnotacion resume una anotación del LROE. De una factura cuenta el estado y lo que pesa en el IVA: quedan fuera
// el concepto, el gasto o ingreso del IRPF, el epígrafe, la referencia del bien y el nombre de la contraparte; del bien
// afecto solo cuenta que sea bien de inversión del IVA («I») y del recargo o régimen simplificado, que no sea «N». Un
// gasto sin factura cuenta entero.
func HuellaAnotacion(record *registros.Lroe) string {
	if record.CamposOrigen == nil || field(record, "Número factura") == "" {
		return HuellaAnotacionV1(record)
	}
	judged := &jsonorden.Object{}
	for _, key := range record.CamposOrigen.Keys() {
		value, _ := record.CamposOrigen.Get(key)
		code, _, _ := strings.Cut(field(record, key), " ")
		switch {
		case camposIRPF.MatchString(key):
			continue
		case bienAfecto.MatchString(key):
			if code != "I" {
				continue
			}
			value = code
		case regimenRecargo.MatchString(key):
			if code == "" || code == "N" {
				continue
			}
			value = code
		}
		judged.Set(key, value)
	}
	return Huella("anotacion", text(record.EstadoLroe), string(jsonorden.Marshal(judged)))
}

// HuellaAnotacionV1 es la huella de una anotación en la versión 1 del archivo, con todos sus campos.
func HuellaAnotacionV1(record *registros.Lroe) string {
	return Huella("anotacion", text(record.EstadoLroe), string(jsonorden.Marshal(record.CamposOrigen)))
}

// Anotacion busca la anotación del LROE con esa clave.
func Anotacion(records []*registros.Lroe, clave string) *registros.Lroe {
	for _, record := range records {
		if ClaveAnotacion(record) == clave {
			return record
		}
	}
	return nil
}

// Registrar añade o actualiza el tratamiento de un elemento sin tocar la lista recibida ni perder el historial.
func Registrar(existing []Tratamiento, request Peticion, huella, fecha string) ([]Tratamiento, error) {
	switch {
	case !slices.Contains(Objetos, request.Objeto):
		return nil, fmt.Errorf("objeto desconocido: %q", request.Objeto)
	case strings.TrimSpace(request.Clave) == "":
		return nil, fmt.Errorf("falta la clave")
	case !slices.Contains(Estados, request.Estado):
		return nil, fmt.Errorf("estado desconocido: %q (válidos: %s)", request.Estado, strings.Join(Estados, ", "))
	case len(request.Nota) > 2000:
		return nil, fmt.Errorf("la nota supera los 2000 caracteres")
	}
	step := Paso{Estado: request.Estado, Nota: request.Nota, Fecha: fecha}
	result := make([]Tratamiento, 0, len(existing)+1)
	found := false
	for _, item := range existing {
		if item.Objeto == request.Objeto && item.Clave == request.Clave {
			updated := item
			updated.Estado, updated.Nota, updated.Huella, updated.ActualizadoEl = request.Estado, request.Nota, huella, fecha
			updated.Historial = append(slices.Clone(item.Historial), step)
			result = append(result, updated)
			found = true
			continue
		}
		result = append(result, item)
	}
	if !found {
		result = append(result, Tratamiento{Objeto: request.Objeto, Clave: request.Clave, Estado: request.Estado, Nota: request.Nota,
			Huella: huella, ActualizadoEl: fecha, Historial: []Paso{step}})
	}
	return result, nil
}

// HuellaFalta resume lo que importa de una anotación esperada: qué le pasa y con qué importes.
func HuellaFalta(item recurrentes.Comparada) string {
	existing := ""
	if item.Existente != nil {
		existing = item.Existente.Importe
	}
	return Huella("falta", item.Estado, item.Gasto.Importe, existing, item.EstadoLroe)
}

// FaltasAceptadas son las claves de las esperadas que el titular aceptó (no se anotarán) y cuya marca sigue vigente.
func FaltasAceptadas(treatments []Tratamiento, compared []recurrentes.Comparada) map[string]bool {
	index := map[string]Tratamiento{}
	for _, item := range treatments {
		if item.Objeto == "falta" {
			index[item.Clave] = item
		}
	}
	result := map[string]bool{}
	for _, item := range compared {
		if treatment, ok := index[item.Gasto.ID()]; ok && treatment.Estado == "aceptada" && treatment.Huella == HuellaFalta(item) {
			result[item.Gasto.ID()] = true
		}
	}
	return result
}
