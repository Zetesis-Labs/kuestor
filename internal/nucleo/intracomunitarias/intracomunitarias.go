// Package intracomunitarias prepara las operaciones comunitarias para el modelo 349 de Bizkaia.
package intracomunitarias

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

type Periodo struct {
	Ejercicio               int    `json:"ejercicio"`
	Codigo                  string `json:"codigo"`
	TrimestralAcreditado    bool   `json:"trimestral_acreditado"`
	BimestreTruncado        bool   `json:"bimestre_truncado"`
	DeclaracionNoPresentada bool   `json:"declaracion_no_presentada"`
}

type Clasificacion struct {
	RectificacionID    string   `json:"rectificacion_id,omitempty"`
	ClaveOperacion     string   `json:"clave_operacion"`
	Pais               string   `json:"pais"`
	NIFIVA             string   `json:"nif_iva"`
	PeriodoDevengo     Periodo  `json:"periodo_devengo"`
	FuenteDevengo      string   `json:"fuente_devengo"`
	PeriodoRectificado *Periodo `json:"periodo_rectificado,omitempty"`
}

type Candidato struct {
	Rectificativa  bool    `json:"rectificativa,omitempty"`
	Tipo           string  `json:"tipo"`
	RegistroID     string  `json:"registro_id"`
	Fecha          string  `json:"fecha"`
	Numero         string  `json:"numero"`
	Nombre         string  `json:"nombre"`
	Pais           string  `json:"pais"`
	NIFIVA         string  `json:"nif_iva"`
	Base           string  `json:"base"`
	ClaveOperacion string  `json:"clave_operacion,omitempty"`
	PeriodoDevengo Periodo `json:"periodo_devengo"`
	FuenteDevengo  string  `json:"fuente_devengo,omitempty"`
}

type Posible struct {
	RegistroID string `json:"registro_id"`
	Fecha      string `json:"fecha"`
	Numero     string `json:"numero"`
	Nombre     string `json:"nombre"`
	Pais       string `json:"pais"`
	NIFIVA     string `json:"nif_iva"`
	Base       string `json:"base"`
	Motivo     string `json:"motivo"`
}

type Operacion struct {
	ClaveOperacion string         `json:"clave_operacion"`
	Pais           string         `json:"pais"`
	NIFIVA         string         `json:"nif_iva"`
	Nombre         string         `json:"nombre"`
	Base           importes.Cents `json:"base_centimos"`
	Registros      []string       `json:"registros"`
}

type Aviso struct {
	Codigo     string `json:"codigo"`
	RegistroID string `json:"registro_id,omitempty"`
	Mensaje    string `json:"mensaje"`
	Bloquea    bool   `json:"bloquea"`
}

type RectificacionLROE struct {
	RegistroID      string    `json:"registro_id"`
	RectificacionID string    `json:"rectificacion_id"`
	Periodo         Periodo   `json:"periodo"`
	Operacion       Operacion `json:"operacion"`
}

type Borrador struct {
	RectificacionesLROE []RectificacionLROE `json:"rectificaciones_lroe,omitempty"`
	Periodo             Periodo             `json:"periodo"`
	Candidatos          []Candidato         `json:"candidatos"`
	Posibles            []Posible           `json:"posibles"`
	Operaciones         []Operacion         `json:"operaciones"`
	Total               importes.Cents      `json:"total_centimos"`
	Avisos              []Aviso             `json:"avisos"`
	Bloqueado           bool                `json:"bloqueado"`
}

var importe = regexp.MustCompile(`^-?(?:\d{1,3}(?:\.\d{3})*|\d{1,12}),\d{2} €$`)

var paisesUE = map[string]bool{
	"AT": true, "BE": true, "BG": true, "CY": true, "CZ": true, "DE": true, "DK": true, "EE": true,
	"EL": true, "FI": true, "FR": true, "HR": true, "HU": true, "IE": true, "IT": true, "LT": true,
	"LU": true, "LV": true, "MT": true, "NL": true, "PL": true, "PT": true, "RO": true, "SE": true,
	"SI": true, "SK": true, "XI": true,
}

type formatoIVA struct {
	numerico   bool
	longitudes []int
	minimo     int
	maximo     int
}

var formatosIVA = map[string]formatoIVA{
	"AT": {longitudes: []int{9}}, "BE": {numerico: true, longitudes: []int{10}},
	"BG": {numerico: true, longitudes: []int{9, 10}}, "CY": {longitudes: []int{9}},
	"CZ": {numerico: true, longitudes: []int{8, 9, 10}}, "DE": {numerico: true, longitudes: []int{9}},
	"DK": {numerico: true, longitudes: []int{8}}, "EE": {numerico: true, longitudes: []int{9}},
	"EL": {numerico: true, longitudes: []int{9}}, "FI": {numerico: true, longitudes: []int{8}},
	"FR": {longitudes: []int{11}}, "HR": {numerico: true, longitudes: []int{11}},
	"HU": {numerico: true, longitudes: []int{8}}, "IE": {longitudes: []int{8, 9}},
	"IT": {numerico: true, longitudes: []int{11}}, "LT": {numerico: true, longitudes: []int{9, 12}},
	"LU": {numerico: true, longitudes: []int{8}}, "LV": {numerico: true, longitudes: []int{11}},
	"MT": {numerico: true, longitudes: []int{8}}, "NL": {longitudes: []int{12}},
	"PL": {numerico: true, longitudes: []int{10}}, "PT": {numerico: true, longitudes: []int{9}},
	"RO": {numerico: true, minimo: 2, maximo: 10}, "SE": {numerico: true, longitudes: []int{12}},
	"SI": {numerico: true, longitudes: []int{8}}, "SK": {numerico: true, longitudes: []int{9, 10}},
	"XI": {longitudes: []int{5, 9, 12}},
}

func nifIVAValido(pais, nif string) bool {
	formato, existe := formatosIVA[pais]
	if !existe || !strings.HasPrefix(nif, pais) || len(nif) < 4 || len(nif) > 17 {
		return false
	}
	numero := nif[2:]
	if len(formato.longitudes) > 0 && !slices.Contains(formato.longitudes, len(numero)) ||
		formato.minimo > 0 && (len(numero) < formato.minimo || len(numero) > formato.maximo) {
		return false
	}
	for i := 0; i < len(numero); i++ {
		caracter := numero[i]
		if caracter >= '0' && caracter <= '9' {
			continue
		}
		if formato.numerico || caracter < 'A' || caracter > 'Z' {
			return false
		}
	}
	if pais == "FR" {
		siren, err := strconv.ParseInt(numero[2:], 10, 64)
		if err != nil || siren == 0 {
			return false
		}
		clave, err := strconv.ParseInt(numero[:2], 10, 64)
		if err == nil {
			return (siren*100+12)%97 == clave
		}
	}
	if pais == "IE" {
		if numero[len(numero)-1] < 'A' || numero[len(numero)-1] > 'Z' {
			return false
		}
		var digitos, letras int
		for i := 0; i < len(numero); i++ {
			if numero[i] >= '0' && numero[i] <= '9' {
				digitos++
			} else {
				letras++
			}
		}
		return digitos == 7 && letras == 1 || digitos == 6 && letras == 2 ||
			digitos == 7 && letras == 2 && len(numero) == 9
	}
	return true
}

func campo(fila *registros.Lroe, nombre string) string {
	if fila == nil || fila.CamposOrigen == nil {
		return ""
	}
	valor, _ := fila.CamposOrigen.Get(nombre)
	texto, _ := valor.(string)
	return strings.TrimSpace(texto)
}

func codigo(valor string) string {
	parte, _, _ := strings.Cut(valor, "-")
	return strings.TrimSpace(parte)
}

func candidato(fila *registros.Lroe) (Candidato, bool) {
	if fila == nil || fila.CamposOrigen == nil || fila.EstadoLroe != nil && *fila.EstadoLroe == "Anulado" {
		return Candidato{}, false
	}
	var tipoID, nif, pais, nombre string
	switch fila.Tipo {
	case "gasto":
		tipoID, nif, pais, nombre = campo(fila, "Tipo ID Emisor"), campo(fila, "ID Emisor"),
			campo(fila, "Cod. país Emisor"), campo(fila, "Apellidos y Nombre o Razón Social Emisor")
	case "ingreso":
		tipoID, nif, pais, nombre = campo(fila, "Tipo ID Destinatario"), campo(fila, "ID Destinatario"),
			campo(fila, "Cod. país Destinatario"), campo(fila, "Apellidos y Nombre o Razón Social Destinatario")
	default:
		return Candidato{}, false
	}
	nif = strings.ToUpper(nif)
	pais = strings.ToUpper(pais)
	if pais == "" && len(nif) >= 2 {
		pais = nif[:2]
	}
	if pais == "GR" {
		pais = "EL"
		if strings.HasPrefix(nif, "GR") {
			nif = "EL" + nif[2:]
		}
	}
	if pais == "GB" && strings.HasPrefix(nif, "XI") {
		pais = "XI"
	}
	prefijado := strings.HasPrefix(nif, pais)
	if paisesUE[pais] && nif != "" && !strings.HasPrefix(nif, pais) {
		nif = pais + nif
	}
	comunitaria := paisesUE[pais] && (codigo(tipoID) == "02" || prefijado)
	if fila.Tipo == "gasto" {
		comunitaria = comunitaria || clave09(fila)
	}
	if !comunitaria {
		return Candidato{}, false
	}
	numero := ""
	if fila.Numero != nil {
		numero = *fila.Numero
	}
	return Candidato{Tipo: fila.Tipo, RegistroID: fila.ID, Fecha: fila.Fecha, Numero: numero, Nombre: nombre,
		Pais: pais, NIFIVA: nif}, true
}

func posible(fila *registros.Lroe) (Posible, bool) {
	if fila == nil || fila.Tipo != "gasto" || fila.CamposOrigen == nil || clave09(fila) ||
		fila.EstadoLroe != nil && *fila.EstadoLroe == "Anulado" || campo(fila, "Tipo factura") == "" {
		return Posible{}, false
	}
	paisOrigen := strings.ToUpper(campo(fila, "Cod. país Emisor"))
	nif := strings.ToUpper(campo(fila, "ID Emisor"))
	pais := paisOrigen
	if pais == "GR" {
		pais = "EL"
	}
	if pais == "GB" && strings.HasPrefix(nif, "XI") {
		pais = "XI"
	}
	prefijoComunitario := len(nif) >= 4 && paisesUE[nif[:2]]
	if paisOrigen != "" && !paisesUE[pais] && !(paisOrigen == "ES" && prefijoComunitario) {
		return Posible{}, false
	}
	motivo := "El país del emisor es comunitario; revisar si la operación es interior o intracomunitaria y su clave LROE"
	if paisOrigen == "" {
		if !prefijoComunitario {
			return Posible{}, false
		}
		pais = nif[:2]
		motivo = "El ID del emisor tiene prefijo comunitario, pero falta el país; revisar factura y clave LROE"
	} else if len(nif) >= 2 && paisesUE[nif[:2]] && nif[:2] != pais {
		motivo = "El país y el prefijo del ID del emisor discrepan; revisar identidad y clave LROE"
	}
	if pais == "XI" {
		motivo = "El prefijo XI de Irlanda del Norte solo puede declararse como bienes; revisar factura y clave LROE"
	}
	numero := ""
	if fila.Numero != nil {
		numero = *fila.Numero
	}
	p := Posible{RegistroID: fila.ID, Fecha: fila.Fecha, Numero: numero,
		Nombre: campo(fila, "Apellidos y Nombre o Razón Social Emisor"), Pais: pais, NIFIVA: nif, Motivo: motivo}
	if importe, bien := base(fila); bien {
		p.Base = importe.String()
	}
	return p, true
}

func periodoValido(periodo Periodo) bool {
	if periodo.Ejercicio < 2000 || periodo.Ejercicio > 9999 {
		return false
	}
	if periodo.BimestreTruncado && (!slices.Contains([]string{"02", "05", "08", "11"}, periodo.Codigo) || periodo.TrimestralAcreditado) {
		return false
	}
	if periodo.TrimestralAcreditado && (len(periodo.Codigo) != 2 || periodo.Codigo[1] != 'T') {
		return false
	}
	if len(periodo.Codigo) == 2 && periodo.Codigo[0] >= '0' && periodo.Codigo[0] <= '1' &&
		periodo.Codigo[1] >= '0' && periodo.Codigo[1] <= '9' && periodo.Codigo >= "01" && periodo.Codigo <= "12" {
		return true
	}
	return len(periodo.Codigo) == 2 && periodo.Codigo[0] >= '1' && periodo.Codigo[0] <= '4' && periodo.Codigo[1] == 'T' &&
		periodo.TrimestralAcreditado
}

func devengoValido(periodo Periodo) bool {
	return periodoValido(periodo) && len(periodo.Codigo) == 2 && periodo.Codigo[0] >= '0' && periodo.Codigo[0] <= '1' &&
		periodo.Codigo[1] >= '0' && periodo.Codigo[1] <= '9' && !periodo.TrimestralAcreditado && !periodo.BimestreTruncado
}

func enPeriodo(devengo, declaracion Periodo) bool {
	if !devengoValido(devengo) || !periodoValido(declaracion) || devengo.Ejercicio != declaracion.Ejercicio {
		return false
	}
	if len(declaracion.Codigo) == 2 && declaracion.Codigo[1] == 'T' {
		inicio := int(declaracion.Codigo[0]-'0')*3 - 2
		mes := int(devengo.Codigo[0]-'0')*10 + int(devengo.Codigo[1]-'0')
		return mes >= inicio && mes <= inicio+2
	}
	if declaracion.BimestreTruncado {
		ultimo := int(declaracion.Codigo[0]-'0')*10 + int(declaracion.Codigo[1]-'0')
		mes := int(devengo.Codigo[0]-'0')*10 + int(devengo.Codigo[1]-'0')
		return mes == ultimo-1 || mes == ultimo
	}
	return devengo.Codigo == declaracion.Codigo
}

func mismaDeclaracion(a, b Periodo) bool {
	return a.Ejercicio == b.Ejercicio && a.Codigo == b.Codigo && a.BimestreTruncado == b.BimestreTruncado
}

func base(fila *registros.Lroe) (importes.Cents, bool) {
	var suma importes.Cents
	var encontrada bool
	for i := 1; i <= 100; i++ {
		texto := campo(fila, fmt.Sprintf("Base imponible %d", i))
		if texto == "" {
			continue
		}
		valor, bien := centimos(texto)
		if !bien {
			return 0, false
		}
		siguiente, cabe := sumar(suma, valor)
		if !cabe {
			return 0, false
		}
		suma = siguiente
		encontrada = true
	}
	return suma, encontrada
}

type lineaVenta struct {
	causa   string
	importe importes.Cents
}

const (
	lineaExenta   = ": Sujeta exenta.Base imponible exenta "
	lineaNoSujeta = ": No sujeta.Importe "
	causaEntrega  = "exenta E5"
	causaServicio = "no sujeta RL"
)

// lineasVenta son las bases de una factura emitida que pueden ir al 349: las líneas exentas y las no sujetas de su
// desglose, cada una con su causa. Una factura emitida no trae «Base imponible N» sin prefijo, que es de los gastos.
func lineasVenta(fila *registros.Lroe) ([]lineaVenta, bool) {
	if fila == nil || fila.CamposOrigen == nil {
		return nil, true
	}
	var lineas []lineaVenta
	for _, clave := range fila.CamposOrigen.Keys() {
		var clase, causa string
		switch {
		case strings.Contains(clave, lineaExenta):
			prefijo, numero, _ := strings.Cut(clave, lineaExenta)
			clase, causa = "exenta", campo(fila, prefijo+": Sujeta exenta.Causa "+numero)
		case strings.Contains(clave, lineaNoSujeta):
			prefijo, numero, _ := strings.Cut(clave, lineaNoSujeta)
			clase, causa = "no sujeta", campo(fila, prefijo+": No sujeta.Causa no sujeción "+numero)
		default:
			continue
		}
		texto := campo(fila, clave)
		if texto == "" {
			continue
		}
		valor, bien := centimos(texto)
		if !bien {
			return nil, false
		}
		lineas = append(lineas, lineaVenta{causa: clase + " " + codigo(causa), importe: valor})
	}
	return lineas, true
}

// baseVenta suma las líneas de una venta. Con causa, exige que todas la lleven: es la que corresponde a la clave 349
// con que se declara la operación.
func baseVenta(fila *registros.Lroe, causa string) (suma importes.Cents, legible, corresponde bool) {
	lineas, bien := lineasVenta(fila)
	if !bien || len(lineas) == 0 {
		return 0, false, true
	}
	for _, linea := range lineas {
		if causa != "" && linea.causa != causa {
			return 0, true, false
		}
		siguiente, cabe := sumar(suma, linea.importe)
		if !cabe {
			return 0, false, true
		}
		suma = siguiente
	}
	return suma, true, true
}

func centimos(texto string) (importes.Cents, bool) {
	if !importe.MatchString(texto) {
		return 0, false
	}
	literal := strings.ReplaceAll(strings.TrimSuffix(texto, " €"), ".", "")
	literal = strings.ReplaceAll(literal, ",", "")
	valor, err := strconv.ParseInt(literal, 10, 64)
	if err != nil {
		return 0, false
	}
	return importes.Cents(valor), true
}

func cuotaRepercutida(fila *registros.Lroe) bool {
	if fila == nil || fila.CamposOrigen == nil {
		return false
	}
	for _, clave := range fila.CamposOrigen.Keys() {
		if !strings.Contains(clave, ": Sujeta no exenta.Cuota impuesto ") {
			continue
		}
		valor, bien := centimos(campo(fila, clave))
		if !bien || valor != 0 {
			return true
		}
	}
	return false
}

func desgloseVentaMixto(fila *registros.Lroe) bool {
	if fila == nil || fila.CamposOrigen == nil {
		return false
	}
	var noExenta, exentaONoSujeta bool
	for _, clave := range fila.CamposOrigen.Keys() {
		switch {
		case strings.Contains(clave, ": Sujeta no exenta.Base imponible "):
			noExenta = true
		case strings.Contains(clave, ": Sujeta exenta."), strings.Contains(clave, ": No sujeta."):
			exentaONoSujeta = true
		}
	}
	return noExenta && exentaONoSujeta
}

func clave09(fila *registros.Lroe) bool {
	if fila == nil || fila.CamposOrigen == nil {
		return false
	}
	for _, clave := range fila.CamposOrigen.Keys() {
		if strings.HasPrefix(clave, "Clave régimen de IVA ") && codigo(campo(fila, clave)) == "09" {
			return true
		}
	}
	return false
}

func clavesMixtas(fila *registros.Lroe) bool {
	if !clave09(fila) {
		return false
	}
	for _, clave := range fila.CamposOrigen.Keys() {
		if strings.HasPrefix(clave, "Clave régimen de IVA ") && codigo(campo(fila, clave)) != "09" {
			return true
		}
	}
	return false
}

func (b *Borrador) avisar(codigo, registro, mensaje string) {
	b.Avisos = append(b.Avisos, Aviso{Codigo: codigo, RegistroID: registro, Mensaje: mensaje, Bloquea: true})
	b.Bloqueado = true
}

func (b *Borrador) observar(codigo, registro, mensaje string) {
	b.Avisos = append(b.Avisos, Aviso{Codigo: codigo, RegistroID: registro, Mensaje: mensaje})
}

func sumar(a, b importes.Cents) (importes.Cents, bool) {
	if b > 0 && a > importes.Cents(math.MaxInt64)-b || b < 0 && a < importes.Cents(math.MinInt64)-b {
		return 0, false
	}
	return a + b, true
}

// Preparar agrupa las adquisiciones comunitarias confirmadas para el período 349 y muestra los candidatos pendientes.
func Preparar(filas []*registros.Lroe, periodo Periodo, clasificaciones map[string]Clasificacion) Borrador {
	b := Borrador{Periodo: periodo, Candidatos: []Candidato{}, Posibles: []Posible{}, Operaciones: []Operacion{}, Avisos: []Aviso{}}
	if !periodoValido(periodo) {
		b.avisar("periodo_invalido", "", "El período 349 no es válido o falta acreditar la periodicidad trimestral")
	}
	if !periodo.DeclaracionNoPresentada {
		b.avisar("declaracion_previa_no_descartada", "", "Confirma que no hay una declaración 349 presentada para este período")
	}
	grupos := map[string]*Operacion{}
	vistos := map[string]bool{}
	for _, fila := range filas {
		if fila != nil && fila.Tipo == "gasto" && !clave09(fila) &&
			(fila.EstadoLroe == nil || *fila.EstadoLroe != "Anulado") {
			if p, bien := posible(fila); bien {
				b.Posibles = append(b.Posibles, p)
				b.observar("posible_intracomunitaria", fila.ID, p.Motivo)
			}
			if _, elegido := clasificaciones[fila.ID]; elegido {
				b.avisar("clave_lroe_no_09", fila.ID, "La clasificación no convierte una factura sin clave LROE 09 en adquisición comunitaria")
			}
			continue
		}
		c, ok := candidato(fila)
		if !ok {
			if fila != nil {
				if _, elegido := clasificaciones[fila.ID]; elegido && (fila.EstadoLroe == nil || *fila.EstadoLroe != "Anulado") {
					b.avisar("no_intracomunitaria", fila.ID, "La anotación clasificada no acredita una operación comunitaria")
				}
			}
			continue
		}
		if vistos[fila.ID] {
			b.avisar("anotacion_duplicada", fila.ID, "La misma anotación aparece más de una vez en el libro")
			continue
		}
		vistos[fila.ID] = true
		clasificacion, elegido := clasificaciones[fila.ID]
		c.ClaveOperacion = clasificacion.ClaveOperacion
		c.PeriodoDevengo = clasificacion.PeriodoDevengo
		c.FuenteDevengo = clasificacion.FuenteDevengo
		if valor, bien := base(fila); bien {
			c.Base = valor.String()
		}
		if fila.Tipo == "ingreso" {
			c.Base = ""
			if valor, bien, _ := baseVenta(fila, ""); bien {
				c.Base = valor.String()
			}
		}
		c.Rectificativa = campo(fila, "Código rectificativa") != "" || campo(fila, "Tipo rectificativa") != ""
		b.Candidatos = append(b.Candidatos, c)
		if fila.EstadoLroe == nil || *fila.EstadoLroe != "Correcto" {
			b.avisar("estado_no_correcto", fila.ID, "La anotación comunitaria no está en estado Correcto")
			continue
		}
		if fila.Tipo == "gasto" && clavesMixtas(fila) {
			b.avisar("claves_lroe_mixtas", fila.ID, "La factura combina la clave 09 con otras claves sin desglosar sus bases")
			continue
		}
		if fila.Tipo == "ingreso" && desgloseVentaMixto(fila) {
			b.avisar("desglose_venta_mixto", fila.ID, "La venta combina líneas sujetas no exentas con exentas o no sujetas sin desglosar la base del 349")
			continue
		}
		if fila.Tipo == "ingreso" && cuotaRepercutida(fila) {
			if elegido {
				b.avisar("cuota_repercutida", fila.ID, "La clasificación no convierte en intracomunitaria una venta con IVA repercutido")
			} else {
				b.observar("cuota_repercutida", fila.ID, "Cliente de la UE con IVA repercutido; revisar si corresponde al 349")
			}
			continue
		}
		if fila.Tipo == "gasto" && !clave09(fila) {
			if elegido {
				b.avisar("clave_lroe_no_09", fila.ID, "Un proveedor de la UE no convierte una factura sin clave LROE 09 en adquisición comunitaria")
			} else {
				b.observar("clave_lroe_no_09", fila.ID, "Proveedor de la UE con factura sin clave LROE 09; revisar si corresponde al 349")
			}
			continue
		}
		if !elegido || clasificacion.ClaveOperacion == "" {
			b.avisar("falta_clasificacion", fila.ID, "Falta confirmar la clave y el devengo del modelo 349")
			continue
		}
		if fila.Tipo == "gasto" && !slices.Contains([]string{"A", "I"}, clasificacion.ClaveOperacion) || fila.Tipo == "ingreso" && !slices.Contains([]string{"E", "S", "T", "H", "M"}, clasificacion.ClaveOperacion) {
			b.avisar("operacion_no_soportada", fila.ID, "La clave 349 no corresponde al tipo de anotación: gastos A/I; ingresos E/S/T/H/M")
			continue
		}
		if !devengoValido(clasificacion.PeriodoDevengo) {
			b.avisar("devengo_sin_confirmar", fila.ID, "Falta confirmar el período de devengo del modelo 349")
			continue
		}
		if strings.TrimSpace(clasificacion.FuenteDevengo) == "" {
			b.avisar("fuente_devengo_faltante", fila.ID, "Falta identificar la fuente del período de devengo confirmado")
			continue
		}
		if !enPeriodo(clasificacion.PeriodoDevengo, periodo) {
			continue
		}
		pais := strings.ToUpper(strings.TrimSpace(clasificacion.Pais))
		nif := strings.ToUpper(strings.TrimSpace(clasificacion.NIFIVA))
		if pais == "" {
			pais = c.Pais
		}
		if nif == "" {
			nif = strings.ToUpper(c.NIFIVA)
		}
		if c.Pais == "" || c.NIFIVA == "" {
			b.avisar("identidad_incompleta", fila.ID, "El LROE no acredita el país y NIF-IVA del operador comunitario")
			continue
		}
		paisCoincide := c.Pais == "" || pais == c.Pais || c.Pais == "GB" && pais == "XI"
		nifCoincide := c.NIFIVA == "" || nif == strings.ToUpper(c.NIFIVA) ||
			c.Pais == "" && strings.TrimPrefix(nif, pais) == strings.ToUpper(c.NIFIVA)
		if !paisCoincide || !nifCoincide {
			b.avisar("identidad_discrepante", fila.ID, "El país o NIF-IVA elegido difiere del registro de origen")
			continue
		}
		if !nifIVAValido(pais, nif) || c.Nombre == "" {
			b.avisar("identidad_incompleta", fila.ID, "Falta un país, NIF-IVA comunitario o nombre de operador válido")
			continue
		}
		if pais == "XI" && (clasificacion.ClaveOperacion == "I" || clasificacion.ClaveOperacion == "S") {
			b.avisar("xi_servicios_no_soportados", fila.ID, "El 349 de Bizkaia solo admite XI para operaciones con bienes")
			continue
		}
		importe, bien := base(fila)
		if fila.Tipo == "ingreso" {
			causa, pide := causaEntrega, "Una entrega (claves E, T, M y H) solo lleva al 349 líneas exentas por el artículo 25; revisar la factura o la clave"
			if clasificacion.ClaveOperacion == "S" {
				causa, pide = causaServicio, "Una prestación de servicios (clave S) solo lleva al 349 líneas no sujetas por reglas de localización; revisar la factura o la clave"
			}
			var corresponde bool
			if importe, bien, corresponde = baseVenta(fila, causa); !corresponde {
				b.avisar("causa_no_corresponde", fila.ID, pide)
				continue
			}
		}
		if !bien {
			b.avisar("base_invalida", fila.ID, "Falta la base imponible o tiene un formato inválido")
			continue
		}
		if campo(fila, "Tipo rectificativa") != "" && codigo(campo(fila, "Tipo rectificativa")) != "I" {
			b.avisar("rectificativa_no_soportada", fila.ID, "Una rectificativa por sustitución necesita revisión individual")
			continue
		}
		if importe < 0 || campo(fila, "Código rectificativa") != "" {
			if clasificacion.PeriodoRectificado == nil {
				b.avisar("rectificacion_sin_periodo", fila.ID, "La rectificación necesita su período original confirmado")
				continue
			}
			if !mismaDeclaracion(*clasificacion.PeriodoRectificado, periodo) {
				if strings.TrimSpace(clasificacion.RectificacionID) == "" {
					b.avisar("rectificacion_periodo_anterior", fila.ID, "Vincula el abono a una rectificación documentada del período anterior")
				} else {
					b.RectificacionesLROE = append(b.RectificacionesLROE, RectificacionLROE{RegistroID: fila.ID, RectificacionID: strings.TrimSpace(clasificacion.RectificacionID), Periodo: *clasificacion.PeriodoRectificado, Operacion: Operacion{ClaveOperacion: clasificacion.ClaveOperacion, Pais: pais, NIFIVA: nif, Nombre: c.Nombre, Base: importe, Registros: []string{fila.ID}}})
				}
				continue
			}
		}
		clave := pais + "|" + nif + "|" + clasificacion.ClaveOperacion
		grupo := grupos[clave]
		if grupo == nil {
			grupo = &Operacion{ClaveOperacion: clasificacion.ClaveOperacion, Pais: pais, NIFIVA: nif, Nombre: c.Nombre}
			grupos[clave] = grupo
		} else if grupo.Nombre != c.Nombre {
			b.avisar("nombre_inconsistente", fila.ID, "El mismo operador comunitario figura con nombres distintos")
			continue
		}
		suma, cabe := sumar(grupo.Base, importe)
		if !cabe {
			b.avisar("base_fuera_de_rango", fila.ID, "La base agrupada excede el rango de céntimos exactos")
			continue
		}
		grupo.Base = suma
		grupo.Registros = append(grupo.Registros, fila.ID)
	}
	claves := make([]string, 0, len(grupos))
	for clave := range grupos {
		claves = append(claves, clave)
	}
	slices.Sort(claves)
	for _, clave := range claves {
		if grupos[clave].Base < 0 {
			b.avisar("base_neta_negativa", grupos[clave].Registros[0], "El saldo del operador y clave es negativo y no cabe en el soporte ordinario")
		}
		suma, cabe := sumar(b.Total, grupos[clave].Base)
		if !cabe {
			b.avisar("total_fuera_de_rango", "", "La suma de bases excede el rango de céntimos exactos")
			continue
		}
		b.Operaciones = append(b.Operaciones, *grupos[clave])
		b.Total = suma
	}
	return b
}
