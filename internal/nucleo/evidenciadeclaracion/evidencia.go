// Package evidenciadeclaracion contrasta el texto extraído de declaraciones y justificantes con un expediente.
package evidenciadeclaracion

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
)

type Clase string

const (
	Declaracion  Clase = "declaracion"
	Justificante Clase = "justificante"
)

type Clave struct {
	Obligado  string `json:"obligado"`
	Modelo    string `json:"modelo"`
	Ejercicio int    `json:"ejercicio"`
	Periodo   string `json:"periodo"`
}

type Resumen349 struct {
	Operadores          string `json:"operadores,omitempty"`
	Total               string `json:"total,omitempty"`
	Rectificaciones     string `json:"rectificaciones,omitempty"`
	BaseRectificaciones string `json:"base_rectificaciones,omitempty"`
}

type Informe struct {
	Clase             Clase             `json:"clase"`
	Observada         Clave             `json:"observada"`
	Registro          string            `json:"registro,omitempty"`
	FechaPresentacion string            `json:"fecha_presentacion,omitempty"`
	Casillas          map[string]string `json:"casillas,omitempty"`
	Resumen349        Resumen349        `json:"resumen_349,omitempty"`
	Bloqueos          []string          `json:"bloqueos"`
}

var (
	modeloRe              = regexp.MustCompile(`(?im)^\s*(?:modelo|eredua)\s*[:.]?\s*(303|390|349)\b`)
	modeloCabeceraRe      = regexp.MustCompile(`(?im)^\s*(303|390|349)\s+(?:Impuesto|Declaraci[oó]n)\b`)
	ejercicioRe           = regexp.MustCompile(`(?im)^\s*(?:ejercicio|ekitaldia)\s*[:.]?\s*(20\d{2})\b`)
	periodoRe             = regexp.MustCompile(`(?im)^\s*(?:per[ií]odo|zergaldia)\s*[:.]?\s*(1T|2T|3T|4T|TRIM[1-4]|MES(?:0[1-9]|1[0-2])|0[1-9]|1[0-2]|ANUAL|A)\b`)
	periodoTablaRe        = regexp.MustCompile(`(?im)^\s*Ejercicio\s+Per[ií]odo\b[^\n]*\n\s*(20\d{2})\s+(1T|2T|3T|4T|TRIM[1-4]|MES(?:0[1-9]|1[0-2])|0[1-9]|1[0-2]|ANUAL|A)\b`)
	obligadoRe            = regexp.MustCompile(`(?im)^\s*(?:NIF\s+(?:del?\s+)?(?:obligado(?:\s+tributario)?|declarante)|(?:obligado(?:\s+tributario)?|declarante)\s*[-:]?\s*NIF)\s*[:.]?\s*([A-Z0-9]{8,10})\b`)
	interesadoRe          = regexp.MustCompile(`(?im)^\s*(?:Interesduna\s*/\s*)?Persona interesada\s*\n\s*IFZ\s*/\s*NIF\s*\n\s*([A-Z0-9]{8,10})\b`)
	nifTablaRe            = regexp.MustCompile(`(?im)^\s*NIF\s+Apellidos y nombre[^\n]*\n\s*([A-Z0-9]{8,10})\b`)
	registroRe            = regexp.MustCompile(`(?im)^\s*(?:.*?[/]\s*)?N[uú]mero de registro\s*:\s*([A-Z0-9]{8,30})\s*$`)
	fechaRe               = regexp.MustCompile(`(?im)^\s*(?:.*?[/]\s*)?Fecha y hora de presentaci[oó]n\s*:\s*(\d{2})[/-](\d{2})[/-](\d{4})\s+(\d{2}:\d{2}:\d{2})\s*$`)
	operadoresRe          = regexp.MustCompile(`(?im)^\s*(?:N[uú]mero|N[º°]\.?)\s+(?:total\s+)?de\s+operadores(?:\s+intracomunitarios)?\s*:\s*(\d+)\s*$`)
	totalRe               = regexp.MustCompile(`(?im)^\s*(?:(?:Importe|Base)\s+total\s+(?:de\s+operaciones|declarado)|Importe\s+de\s+las\s+operaciones\s+intracomunitarias)\s*:\s*(-?[\d.,]+)\s*(?:€)?\s*$`)
	rectificacionesRe     = regexp.MustCompile(`(?im)^\s*(?:N[uú]mero|N[º°]\.?)\s+(?:total\s+)?de\s+operadores(?:\s+intracomunitarios)?\s+con\s+rectificaciones\s*:\s*(\d+)\s*$`)
	baseRectificacionesRe = regexp.MustCompile(`(?im)^\s*Importe\s+de\s+las\s+rectificaciones\s*:\s*(-?[\d.,]+)\s*(?:€)?\s*$`)
	importeRe             = regexp.MustCompile(`^-?\d+(?:[.,]\d{1,2})?$`)
	enteroResumenRe       = regexp.MustCompile(`^\d+$`)
	ejercicioValorRe      = regexp.MustCompile(`^20\d{2}$`)
	periodoValorRe        = regexp.MustCompile(`^(?:[1-4]T|TRIM[1-4]|MES(?:0[1-9]|1[0-2])|0[1-9]|1[0-2]|ANUAL|A)$`)
)

// Analizar lee únicamente hechos explícitos del documento; esperado sirve solo para detectar discrepancias.
func Analizar(texto string, valores []casillas.Value, clase Clase, esperado Clave) Informe {
	return AnalizarConPalabras(texto, nil, valores, clase, esperado)
}

// AnalizarConPalabras lee además los valores bajo las cabeceras de ejercicio y período cuando el texto pierde el orden de columnas.
func AnalizarConPalabras(texto string, palabras []casillas.Word, valores []casillas.Value, clase Clase, esperado Clave) Informe {
	r := Informe{Clase: clase, Casillas: map[string]string{}, Bloqueos: []string{}}
	modelo, conflict := unico(modeloRe, texto)
	cabecera, conflictoCabecera := unico(modeloCabeceraRe, texto)
	modelo, conflict = combinar(modelo, conflict, cabecera, conflictoCabecera)
	r.Observada.Modelo = modelo
	r.contrastar("modelo", modelo, esperado.Modelo, conflict, clase == Justificante)
	ejercicio, conflict := unico(ejercicioRe, texto)
	if fila := periodoTablaRe.FindStringSubmatch(texto); fila != nil {
		ejercicio, conflict = combinar(ejercicio, conflict, fila[1], false)
	}
	espacial, incompatible := campoEspacial(palabras, "EJERCICIO", ejercicioValorRe)
	ejercicio, conflict = combinar(ejercicio, conflict, espacial, incompatible)
	r.Observada.Ejercicio, _ = strconv.Atoi(ejercicio)
	r.contrastar("ejercicio", ejercicio, strconv.Itoa(esperado.Ejercicio), conflict, clase == Justificante)
	periodo, conflict := unico(periodoRe, texto)
	periodo = normalizarPeriodo(periodo)
	if fila := periodoTablaRe.FindStringSubmatch(texto); fila != nil {
		periodo, conflict = combinar(periodo, conflict, normalizarPeriodo(fila[2]), false)
	}
	espacial, incompatible = campoEspacial(palabras, "PERÍODO", periodoValorRe)
	periodo, conflict = combinar(periodo, conflict, normalizarPeriodo(espacial), incompatible)
	r.Observada.Periodo = periodo
	r.contrastar("período", periodo, esperado.Periodo, conflict, clase == Justificante)
	mayusculas := strings.ToUpper(texto)
	obligado, conflict := unico(obligadoRe, mayusculas)
	interesado, conflictoInteresado := unico(interesadoRe, mayusculas)
	obligado, conflict = combinar(obligado, conflict, interesado, conflictoInteresado)
	anterior := mayusculas
	if i := strings.Index(mayusculas, "PRESENTADOR/A"); i >= 0 {
		anterior = mayusculas[:i]
	}
	tabular, conflictoTabular := unico(nifTablaRe, anterior)
	obligado, conflict = combinar(obligado, conflict, tabular, conflictoTabular)
	r.Observada.Obligado = obligado
	r.contrastar("NIF del obligado", obligado, strings.ToUpper(esperado.Obligado), conflict, false)
	if clase == Justificante {
		r.Registro, conflict = unico(registroRe, texto)
		if r.Registro == "" || conflict {
			r.Bloqueos = append(r.Bloqueos, "registro ausente o contradictorio")
		}
		fechas := fechaRe.FindAllStringSubmatch(texto, -1)
		if len(fechas) == 1 {
			f := fechas[0]
			fecha := f[3] + "-" + f[2] + "-" + f[1] + " " + f[4]
			if instante, err := time.Parse("2006-01-02 15:04:05", fecha); err == nil && instante.Format("2006-01-02 15:04:05") == fecha {
				r.FechaPresentacion = fecha
			}
		}
		if r.FechaPresentacion == "" {
			r.Bloqueos = append(r.Bloqueos, "fecha de presentación ausente o contradictoria")
		}
	} else if clase == Declaracion {
		if strings.Contains(strings.ToLower(texto), "ejemplar no válido para su presentación") ||
			strings.Contains(strings.ToLower(texto), "ejemplar no valido para su presentacion") {
			r.Bloqueos = append(r.Bloqueos, "ejemplar no válido para presentación")
		}
		r.Registro, conflict = unico(registroRe, texto)
		if conflict {
			r.Bloqueos = append(r.Bloqueos, "registro contradictorio en declaración")
		}
		for _, valor := range valores {
			if valor.Casilla == nil || *valor.Casilla == "" {
				continue
			}
			if actual, ok := r.Casillas[*valor.Casilla]; ok && actual != valor.Valor {
				r.Bloqueos = append(r.Bloqueos, "casilla "+*valor.Casilla+" contradictoria")
			} else {
				r.Casillas[*valor.Casilla] = valor.Valor
			}
		}
		if modelo == "349" {
			r.Resumen349.Operadores, conflict = numeroResumen349(operadoresRe, texto, valores, "01")
			if r.Resumen349.Operadores == "" || conflict {
				r.Bloqueos = append(r.Bloqueos, "número de operadores 349 ausente o contradictorio")
			}
			r.Resumen349.Total, conflict = importeResumen349(totalRe, texto, valores, "02")
			if r.Resumen349.Total == "" || conflict {
				r.Bloqueos = append(r.Bloqueos, "total 349 ausente o contradictorio")
			}
			r.Resumen349.Rectificaciones, conflict = numeroResumen349(rectificacionesRe, texto, valores, "03")
			if conflict {
				r.Bloqueos = append(r.Bloqueos, "número de rectificaciones 349 contradictorio")
			}
			r.Resumen349.BaseRectificaciones, conflict = importeResumen349(baseRectificacionesRe, texto, valores, "04")
			if conflict {
				r.Bloqueos = append(r.Bloqueos, "base de rectificaciones 349 contradictoria")
			}
			if r.Resumen349.Rectificaciones != "" && r.Resumen349.Rectificaciones != "0" && r.Resumen349.BaseRectificaciones == "" ||
				r.Resumen349.BaseRectificaciones != "" && r.Resumen349.Rectificaciones == "" {
				r.Bloqueos = append(r.Bloqueos, "resumen de rectificaciones 349 incompleto")
			}
		} else {
			resultado := map[string]string{"303": "36", "390": "110"}[modelo]
			if resultado == "" || r.Casillas[resultado] == "" {
				r.Bloqueos = append(r.Bloqueos, "casilla de resultado ausente")
			}
		}
	} else {
		r.Bloqueos = append(r.Bloqueos, "clase documental desconocida")
	}
	return r
}

func (r *Informe) contrastar(campo, observado, esperado string, contradictorio, ausenciaPermitida bool) {
	if (observado == "" && !ausenciaPermitida) || contradictorio {
		r.Bloqueos = append(r.Bloqueos, campo+" ausente o contradictorio")
	} else if observado != "" && observado != esperado {
		r.Bloqueos = append(r.Bloqueos, fmt.Sprintf("%s distinto del expediente", campo))
	}
}

func unico(re *regexp.Regexp, texto string) (string, bool) {
	var primero string
	for _, match := range re.FindAllStringSubmatch(texto, -1) {
		if primero == "" {
			primero = strings.ToUpper(match[1])
		} else if primero != strings.ToUpper(match[1]) {
			return primero, true
		}
	}
	return primero, false
}

func combinar(a string, conflictoA bool, b string, conflictoB bool) (string, bool) {
	if a == "" {
		return b, conflictoA || conflictoB
	}
	return a, conflictoA || conflictoB || (b != "" && a != b)
}

func campoEspacial(palabras []casillas.Word, etiqueta string, valor *regexp.Regexp) (string, bool) {
	primero := ""
	conflicto := false
	for _, cabecera := range palabras {
		if strings.ToUpper(cabecera.Texto) != etiqueta {
			continue
		}
		mejor := ""
		distancia := 40.0
		for _, candidata := range palabras {
			if candidata.Pagina != cabecera.Pagina || candidata.Y <= cabecera.Y+3 || candidata.Y >= cabecera.Y+35 ||
				candidata.X < cabecera.X-12 || candidata.X > cabecera.X+90 || !valor.MatchString(strings.ToUpper(candidata.Texto)) {
				continue
			}
			if delta := candidata.Y - cabecera.Y; delta < distancia {
				mejor, distancia = strings.ToUpper(candidata.Texto), delta
			}
		}
		if mejor == "" {
			continue
		}
		mejor = normalizarPeriodo(mejor)
		if primero == "" {
			primero = mejor
		} else if primero != mejor {
			conflicto = true
		}
	}
	return primero, conflicto
}

func normalizarPeriodo(periodo string) string {
	if strings.HasPrefix(periodo, "TRIM") {
		return strings.TrimPrefix(periodo, "TRIM") + "T"
	}
	if strings.HasPrefix(periodo, "MES") {
		return strings.TrimPrefix(periodo, "MES")
	}
	if periodo == "A" {
		return "ANUAL"
	}
	return periodo
}

// Valida indica que los campos exigidos de este documento coinciden con el expediente.
func (r Informe) Valida() bool { return len(r.Bloqueos) == 0 }

// CoincideCifras exige cada casilla de una versión aceptada con importe exacto en la declaración observada.
func (r Informe) CoincideCifras(esperadas map[string]string) bool {
	if !r.Valida() || r.Clase != Declaracion || len(esperadas) == 0 {
		return false
	}
	for clave, importe := range esperadas {
		if normalizarImporte(r.Casillas[clave]) == "" || normalizarImporte(r.Casillas[clave]) != normalizarImporte(importe) {
			return false
		}
	}
	return true
}

// Coincide349 contrasta el resumen publicado con las cifras presentes en la versión aceptada.
func (r Informe) Coincide349(esperado Resumen349) bool {
	if !r.Valida() || r.Clase != Declaracion || r.Observada.Modelo != "349" || esperado.Operadores == "" ||
		(esperado.Rectificaciones == "") != (esperado.BaseRectificaciones == "") ||
		esperado.Rectificaciones != "" && (r.Resumen349.Rectificaciones == "" || r.Resumen349.Rectificaciones != esperado.Rectificaciones) ||
		esperado.BaseRectificaciones != "" && (r.Resumen349.BaseRectificaciones == "" || normalizarImporte(r.Resumen349.BaseRectificaciones) != normalizarImporte(esperado.BaseRectificaciones)) {
		return false
	}
	if esperado.Rectificaciones == "" && (r.Resumen349.Rectificaciones != "" && r.Resumen349.Rectificaciones != "0" ||
		r.Resumen349.BaseRectificaciones != "" && r.Resumen349.BaseRectificaciones != "0.00") {
		return false
	}
	return r.Resumen349.Operadores == esperado.Operadores && normalizarImporte(r.Resumen349.Total) != "" &&
		normalizarImporte(r.Resumen349.Total) == normalizarImporte(esperado.Total)
}

func numeroResumen349(re *regexp.Regexp, texto string, valores []casillas.Value, casilla string) (string, bool) {
	linea, conflicto := unico(re, texto)
	impreso, conflictoImpreso := valorCasilla349(valores, casilla)
	valor, conflicto := combinar(linea, conflicto, impreso, conflictoImpreso)
	if valor != "" && !enteroResumenRe.MatchString(valor) {
		conflicto = true
	}
	return valor, conflicto
}

func importeResumen349(re *regexp.Regexp, texto string, valores []casillas.Value, casilla string) (string, bool) {
	linea, conflicto := unico(re, texto)
	impreso, conflictoImpreso := valorCasilla349(valores, casilla)
	if linea != "" {
		if normalizado := normalizarImporte(linea); normalizado != "" {
			linea = normalizado
		} else {
			conflicto = true
		}
	}
	if impreso != "" {
		if normalizado := normalizarImporte(impreso); normalizado != "" {
			impreso = normalizado
		} else {
			conflictoImpreso = true
		}
	}
	return combinar(linea, conflicto, impreso, conflictoImpreso)
}

func valorCasilla349(valores []casillas.Value, casilla string) (string, bool) {
	valor := ""
	conflicto := false
	for _, candidato := range valores {
		if candidato.Pagina != 1 || candidato.Casilla == nil || *candidato.Casilla != casilla {
			continue
		}
		if valor == "" {
			valor = candidato.Valor
		} else if valor != candidato.Valor {
			conflicto = true
		}
	}
	return valor, conflicto
}

func normalizarImporte(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "€", ""))
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	}
	if !importeRe.MatchString(s) {
		return ""
	}
	partes := strings.SplitN(s, ".", 2)
	if len(partes) == 1 {
		return partes[0] + ".00"
	}
	return partes[0] + "." + partes[1] + strings.Repeat("0", 2-len(partes[1]))
}
