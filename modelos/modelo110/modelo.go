// Package modelo110 implementa el modelo 110/111 de Bizkaia (retenciones e ingresos a
// cuenta del IRPF) contrastado con el módulo oficial YT19110D 1.1.3 para el ejercicio
// 2026. Recibe los hechos de forma explícita, calcula totales y deuda, reproduce las
// validaciones de pantalla, de acción y del módulo de impresión, y genera los formatos
// y documentos del módulo. No depende de Kuestor, de Java ni de la red.
package modelo110

import (
	"sort"
	"strconv"
	"strings"
)

// Centimos es un importe exacto en céntimos de euro.
type Centimos int64

// Concepto identifica una de las doce filas de la declaración.
type Concepto string

// Conceptos de la declaración en el orden de pantalla y de cálculo del módulo.
const (
	Trabajo            Concepto = "trabajo"
	Consejeros         Concepto = "consejeros"
	ConsejerosVolumen  Concepto = "consejeros_volumen"
	Temporada          Concepto = "temporada"
	Desempleo          Concepto = "desempleo"
	Pensiones          Concepto = "pensiones"
	Profesionales      Concepto = "profesionales"
	EstimacionObjetiva Concepto = "estimacion_objetiva"
	Agricolas          Concepto = "agricolas"
	Especie            Concepto = "especie"
	Premios            Concepto = "premios"
	Otros              Concepto = "otros"
)

// Partidas de una fila: número de contribuyentes, cantidades abonadas y retenciones.
type Partidas struct {
	Contribuyentes, Abonadas, Retenciones int
}

type definicionConcepto struct {
	concepto  Concepto
	partidas  Partidas
	propiedad string
	campoMI   string
	etiqueta  string
	textoCas  string
	textoEus  string
}

var conceptos = []definicionConcepto{
	{Trabajo, Partidas{1, 12, 23}, "impTrabajo", "RENDIM_PROC", "rendimientosTrabajo", "Rendimientos del Trabajo", "Lanaren etekinak"},
	{Consejeros, Partidas{2, 13, 24}, "impConsejeros", "RETRIB_MIEMBROS", "retribucionesConsejeros", "Retribuciones de personas administradoras,miembros de Consejeros", "Administratzaileen, Kontseiluko kideen ordainsariak"},
	{ConsejerosVolumen, Partidas{3, 14, 25}, "impConsejerosVO", "RETRIB_PERSONAS", "retribucionesConsejerosVO", "Retribuciones de personas administradoras,miembros de Consejeros V.O.", "Administratzaileen, Kontseiluko kideen ordainsariak J.B."},
	{Temporada, Partidas{4, 15, 26}, "impTemporada", "RENDIM_TRAB", "trabajosTemporada", "Trabajos de Temporada", "Sasoiko lanak"},
	{Desempleo, Partidas{5, 16, 27}, "impDesempleo", "PRESTACIONES", "prestacionesDesempleo", "Prestaciones por desempleo", "Langabezi prestazioak"},
	{Pensiones, Partidas{6, 17, 28}, "impPensiones", "PENSIONES", "pensionesHaberesPasivos", "Pensiones y haberes pasivos", "Pentsioak eta hartzeko pasiboak"},
	{Profesionales, Partidas{7, 18, 29}, "impActArtisticas", "RENDIM_SATISF", "actividadesArtisticas", "Rendimentos de actividades profesionales", "Jarduera profesionalen etekinak"},
	{EstimacionObjetiva, Partidas{50, 51, 52}, "impActEconomicas", "RENDIM_ACT", "rendimientosActEconomicas", "Rendimientos de actividades económicas en estimación objetiva", "Ekonomia-jardueren etekinak zenbatespen objektiboan"},
	{Agricolas, Partidas{8, 19, 30}, "impActAgricolas", "RETENCIONES", "actividadesAgricolas", "Rendimientos de actividades agricolas, ganaderas y forestales", "Nekazaritza, abeltzaintza eta basogintzako jardueren etekinak"},
	{Especie, Partidas{9, 20, 31}, "impEspecie", "RETRIB_ESPECIE", "retribucionesEspecie", "Retribuciones en especie", "GAUZAZKO ORDAINKETAK"},
	{Premios, Partidas{10, 21, 32}, "impPremios", "PREMIOS", "premios", "Premios", "Sariak"},
	{Otros, Partidas{11, 22, 33}, "impOtrosRendimientos", "RENDIM_NO_COMP", "otrosRendimientos", "Otros Rendimientos", "Beste etekin batzuk"},
}

// Partidas de los totales y de la deuda tributaria.
const (
	PartidaTotalContribuyentes = 34
	PartidaTotalAbonadas       = 35
	PartidaTotalRetenciones    = 36
	PartidaDeuda               = 39
)

// Conceptos devuelve las doce filas en el orden del módulo.
func Conceptos() []Concepto {
	res := make([]Concepto, len(conceptos))
	for i, c := range conceptos {
		res[i] = c.concepto
	}
	return res
}

// PartidasDe devuelve los números de partida de un concepto.
func PartidasDe(c Concepto) (Partidas, bool) {
	for _, d := range conceptos {
		if d.concepto == c {
			return d.partidas, true
		}
	}
	return Partidas{}, false
}

func definicion(c Concepto) (definicionConcepto, bool) {
	for _, d := range conceptos {
		if d.concepto == c {
			return d, true
		}
	}
	return definicionConcepto{}, false
}

// Fila son las tres cifras declaradas por un concepto.
type Fila struct {
	Contribuyentes int
	Abonadas       Centimos
	Retenciones    Centimos
}

func (f Fila) vacia() bool {
	return f.Contribuyentes == 0 && f.Abonadas == 0 && f.Retenciones == 0
}

// Declarante es el retenedor. Los datos específicos de la familia 110/111 los recoge
// la pantalla de declarante de BILA y condicionan el periodo admitido.
type Declarante struct {
	NIF, Nombre string
	// DatosEspecificos indica que el declarante tiene la marca de uso de la familia 110/111.
	DatosEspecificos bool
	GranEmpresa      bool
}

// Totales son las partidas calculadas 34, 35, 36 y 39.
type Totales struct {
	Contribuyentes int
	Abonadas       Centimos
	Retenciones    Centimos
	Deuda          Centimos
}

// Declaracion es una autoliquidación 110 (trimestral) o 111 (mensual, gran empresa).
type Declaracion struct {
	Ejercicio  int
	Periodo    string
	Declarante Declarante
	Filas      map[Concepto]Fila
	// Totales los calcula Preparar; el módulo original no deja editarlos.
	Totales             Totales
	Complementaria      bool
	Aplazamiento        bool
	ReconocimientoDeuda bool
	// CuentaIBAN vacía significa carta de pago.
	CuentaIBAN    string
	NombreEntidad string
}

// Modelo devuelve 111 para los periodos mensuales y 110 para el resto, como el original.
func (d Declaracion) Modelo() string {
	if strings.Contains(d.Periodo, "M") {
		return "111"
	}
	return "110"
}

// Fila devuelve las cifras de un concepto, vacías si no se declaró.
func (d Declaracion) Fila(c Concepto) Fila {
	return d.Filas[c]
}

// TipoResultado reproduce el tipo de resultado de la cabecera: 1 si la deuda es cero y
// 3 si hay importe a ingresar.
func (d Declaracion) TipoResultado() string {
	if d.Totales.Deuda > 0 {
		return "3"
	}
	return "1"
}

func periodosValidos(modelo string) []string {
	if modelo == "111" {
		res := make([]string, 0, 12)
		for i := 1; i <= 12; i++ {
			res = append(res, strconv.Itoa(i)+"M")
		}
		return res
	}
	return []string{"1T", "2T", "3T", "4T"}
}

func periodoValido(modelo, periodo string) bool {
	for _, p := range periodosValidos(modelo) {
		if p == periodo {
			return true
		}
	}
	return false
}

// CodigoPeriodo devuelve el código de un carácter que el módulo usa en el XML y el host:
// 1 a 4 para los trimestres y E F M B Y J U G S O N D para los meses.
func CodigoPeriodo(periodo string) (string, bool) {
	if periodoValido("110", periodo) {
		return periodo[:1], true
	}
	if periodoValido("111", periodo) {
		n, _ := strconv.Atoi(strings.TrimSuffix(periodo, "M"))
		return string("EFMBYJUGSOND"[n-1]), true
	}
	return "", false
}

// EjerciciosCatalogo son los ejercicios que el catálogo oficial asigna a YT19110D.
func EjerciciosCatalogo() []int {
	return []int{2019, 2020, 2021, 2022, 2023, 2024, 2025, 2026}
}

// EjercicioContrastado es el único ejercicio cuyo comportamiento se ha contrastado con el módulo.
const EjercicioContrastado = 2026

func ejercicioEnCatalogo(e int) bool {
	for _, x := range EjerciciosCatalogo() {
		if x == e {
			return true
		}
	}
	return false
}

// Valores devuelve las partidas con valor distinto de cero en el orden del fichero de
// datos: concepto a concepto (contribuyentes, abonadas, retenciones) y después los
// totales y la deuda. El registro host las ordena por número.
func (d Declaracion) Valores() []Partida {
	var res []Partida
	for _, c := range conceptos {
		f := d.Filas[c.concepto]
		if f.Contribuyentes != 0 {
			res = append(res, Partida{Numero: c.partidas.Contribuyentes, Entero: int64(f.Contribuyentes), Contador: true})
		}
		if f.Abonadas != 0 {
			res = append(res, Partida{Numero: c.partidas.Abonadas, Entero: int64(f.Abonadas)})
		}
		if f.Retenciones != 0 {
			res = append(res, Partida{Numero: c.partidas.Retenciones, Entero: int64(f.Retenciones)})
		}
	}
	if d.Totales.Contribuyentes != 0 {
		res = append(res, Partida{Numero: PartidaTotalContribuyentes, Entero: int64(d.Totales.Contribuyentes), Contador: true})
	}
	if d.Totales.Abonadas != 0 {
		res = append(res, Partida{Numero: PartidaTotalAbonadas, Entero: int64(d.Totales.Abonadas)})
	}
	if d.Totales.Retenciones != 0 {
		res = append(res, Partida{Numero: PartidaTotalRetenciones, Entero: int64(d.Totales.Retenciones)})
	}
	if d.Totales.Deuda != 0 {
		res = append(res, Partida{Numero: PartidaDeuda, Entero: int64(d.Totales.Deuda)})
	}
	return res
}

// ValoresPorNumero devuelve las partidas con valor ordenadas por número de partida.
func (d Declaracion) ValoresPorNumero() []Partida {
	res := d.Valores()
	sort.SliceStable(res, func(i, j int) bool { return res[i].Numero < res[j].Numero })
	return res
}

// Partida es un valor con número de partida; Contador distingue los números de
// contribuyentes (enteros) de los importes en céntimos.
type Partida struct {
	Numero   int
	Entero   int64
	Contador bool
}
