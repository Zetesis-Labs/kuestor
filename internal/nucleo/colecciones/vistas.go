package colecciones

import (
	"fmt"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

// CifraIVA compara una cifra del IVA de un trimestre según el libro con la declarada.
type CifraIVA struct {
	Libro     int64  `json:"libro" doc:"según el libro, céntimos"`
	Declarado *int64 `json:"declarado" doc:"según el 303 presentado; null si no se conoce"`
	Cuadra    *bool  `json:"cuadra" doc:"si coinciden con dos céntimos de margen; null sin declarado"`
}

// CifrasIVA son la base y la cuota devengadas y el IVA deducible de un trimestre.
type CifrasIVA struct {
	BaseDevengada  CifraIVA `json:"base_devengada"`
	CuotaDevengada CifraIVA `json:"cuota_devengada"`
	IVADeducible   CifraIVA `json:"iva_deducible"`
}

// TotalesIVA son la base y la cuota devengadas y el IVA deducible de un año.
type TotalesIVA struct {
	BaseDevengada  int64 `json:"base_devengada" doc:"céntimos"`
	CuotaDevengada int64 `json:"cuota_devengada" doc:"céntimos"`
	IVADeducible   int64 `json:"iva_deducible" doc:"céntimos"`
}

// Casilla es una casilla calculada por el producto.
type Casilla struct {
	Casilla     string   `json:"casilla"`
	Concepto    string   `json:"concepto"`
	Importe     *int64   `json:"importe" doc:"céntimos; null si la casilla no es un importe (va en «valor»)"`
	Valor       string   `json:"valor,omitempty"`
	Anotaciones []string `json:"anotaciones" doc:"id de las anotaciones del libro que suma"`
}

// Diferencia es una casilla calculada que no coincide con la declarada.
type Diferencia struct {
	Casilla    string `json:"casilla"`
	Concepto   string `json:"concepto"`
	Calculado  int64  `json:"calculado"`
	Declarado  *int64 `json:"declarado"`
	Diferencia *int64 `json:"diferencia"`
	Clase      string `json:"clase" doc:"difiere (cambia lo que se declara), redondeo, arrastre, desglose (casillas informativas) o sin_dato (no se conoce lo declarado)"`
}

// Aviso es una advertencia del cálculo.
type Aviso struct {
	Codigo      string   `json:"codigo"`
	Gravedad    string   `json:"gravedad"`
	Texto       string   `json:"texto"`
	Casilla     string   `json:"casilla,omitempty"`
	Anotaciones []string `json:"anotaciones"`
}

// Calculo es un modelo (303 o 390) calculado desde el libro con el criterio del producto.
type Calculo struct {
	Modelo      string       `json:"modelo"`
	Incompleto  bool         `json:"incompleto" doc:"falta algo para dar el modelo por bueno; los avisos dicen qué"`
	Casillas    []Casilla    `json:"casillas"`
	Diferencias []Diferencia `json:"diferencias" doc:"frente a lo declarado, si se conoce"`
	Avisos      []Aviso      `json:"avisos"`
}

// TrimestreIVA es el IVA de un trimestre: lo que da el libro, lo declarado y el 303 calculado.
type TrimestreIVA struct {
	Trimestre          string         `json:"trimestre" doc:"1T a 4T"`
	Estado             string         `json:"estado" doc:"sin_303, cuadra, difiere…"`
	Fin                string         `json:"fin" doc:"último día del trimestre"`
	Cifras             CifrasIVA      `json:"cifras"`
	Resultado303       *int64         `json:"resultado_303" doc:"resultado del 303 presentado, céntimos; null si no se conoce"`
	Calculo303         *Calculo       `json:"calculo_303"`
	CasillasDeclaradas map[string]any `json:"casillas_declaradas" doc:"casilla → céntimos del 303 presentado; los porcentajes y lo que no es un importe, como texto"`
}

// AnualIVA es el IVA del año: lo que da el libro, la suma de los 303 y el 390.
type AnualIVA struct {
	Libro              TotalesIVA     `json:"libro"`
	Suma303            TotalesIVA     `json:"suma_303" doc:"suma de los 303 presentados"`
	Resultado390       *int64         `json:"resultado_390" doc:"del 390 presentado; null si no se conoce"`
	Calculo390         *Calculo       `json:"calculo_390"`
	CasillasDeclaradas map[string]any `json:"casillas_declaradas" doc:"casilla → céntimos del 390 presentado; los porcentajes y lo que no es un importe, como texto"`
}

// IVA es el IVA de un ejercicio recompuesto desde el libro, como lo enseña el producto.
type IVA struct {
	Ejercicio  int            `json:"ejercicio"`
	Criterio   string         `json:"criterio" doc:"cómo se calcula y qué no acredita"`
	Trimestres []TrimestreIVA `json:"trimestres"`
	Anual      AnualIVA       `json:"anual"`
}

// DeIVA convierte el IVA de un ejercicio tal como lo guarda datos/ejercicios/<año>/iva.json. Un importe que no se
// puede leer es un error, nunca un cero.
func DeIVA(ano declaraciones.Year) (IVA, error) {
	l := &lectura{}
	resultado := IVA{Ejercicio: ano.Ejercicio, Criterio: ano.Criterio, Trimestres: []TrimestreIVA{}}
	for _, t := range ano.Trimestres {
		trimestre := TrimestreIVA{Trimestre: t.Trimestre, Estado: t.Estado, Fin: t.FinTrimestre,
			Cifras: CifrasIVA{BaseDevengada: l.cifra(t.Importes.BaseDevengada, t.Trimestre+" base devengada"),
				CuotaDevengada: l.cifra(t.Importes.CuotaDevengada, t.Trimestre+" cuota devengada"),
				IVADeducible:   l.cifra(t.Importes.IvaDeducible, t.Trimestre+" IVA deducible")},
			Resultado303: l.opcional(t.Resultado303, t.Trimestre+" resultado del 303"), CasillasDeclaradas: Casillas("303", t.CasillasDeclaradas)}
		if t.Simulacion303 != nil {
			calculo := l.calculo(*t.Simulacion303)
			trimestre.Calculo303 = &calculo
		}
		resultado.Trimestres = append(resultado.Trimestres, trimestre)
	}
	resultado.Anual = AnualIVA{Libro: l.totales(ano.Anual.Lroe, "libro del año"), Suma303: l.totales(ano.Anual.Suma303, "suma de los 303"),
		Resultado390: l.opcional(ano.Anual.Resultado390, "resultado del 390"), CasillasDeclaradas: Casillas("390", ano.Anual.CasillasDeclaradas)}
	if ano.Anual.Simulacion390 != nil {
		calculo := l.calculo(*ano.Anual.Simulacion390)
		resultado.Anual.Calculo390 = &calculo
	}
	return resultado, l.err
}

type lectura struct{ err error }

func (l *lectura) centimos(texto, campo string) int64 {
	importe, err := Centimos(texto)
	if err != nil && l.err == nil {
		l.err = fmt.Errorf("%s: %q no es un importe", campo, texto)
	}
	return importe
}

func (l *lectura) opcional(texto *string, campo string) *int64 {
	if texto == nil || *texto == "" {
		return nil
	}
	importe := l.centimos(*texto, campo)
	return &importe
}

func (l *lectura) cifra(f declaraciones.Figure, campo string) CifraIVA {
	return CifraIVA{Libro: l.centimos(f.Lroe, campo), Declarado: l.opcional(f.Declarado, campo+" declarada"), Cuadra: f.CuadraConLroe}
}

func (l *lectura) totales(t declaraciones.Totals, campo string) TotalesIVA {
	return TotalesIVA{BaseDevengada: l.centimos(t.BaseDevengada, campo+", base devengada"), CuotaDevengada: l.centimos(t.CuotaDevengada, campo+", cuota devengada"),
		IVADeducible: l.centimos(t.IvaDeducible, campo+", IVA deducible")}
}

func (l *lectura) calculo(s modelos.Simulacion) Calculo {
	resultado := Calculo{Modelo: s.Modelo, Incompleto: s.Incompleta, Casillas: []Casilla{}, Diferencias: []Diferencia{}, Avisos: []Aviso{}}
	for _, c := range s.Casillas {
		casilla := Casilla{Casilla: c.Casilla, Concepto: c.Concepto, Anotaciones: lista(c.Registros)}
		if c.Unidad == "" {
			importe := l.centimos(c.Importe, s.Modelo+" casilla "+c.Casilla)
			casilla.Importe = &importe
		} else {
			casilla.Valor = c.Importe
		}
		resultado.Casillas = append(resultado.Casillas, casilla)
	}
	for _, d := range s.Diferencias {
		resultado.Diferencias = append(resultado.Diferencias, Diferencia{Casilla: d.Casilla, Concepto: d.Concepto,
			Calculado: l.centimos(d.Simulado, s.Modelo+" diferencia en la casilla "+d.Casilla), Declarado: l.opcional(d.Declarado, s.Modelo+" casilla declarada "+d.Casilla),
			Diferencia: l.opcional(d.Diferencia, s.Modelo+" diferencia en la casilla "+d.Casilla), Clase: d.Clase})
	}
	for _, a := range s.Avisos {
		aviso := Aviso{Codigo: a.Codigo, Gravedad: a.Gravedad, Texto: a.Texto, Anotaciones: lista(a.Registros)}
		if a.Casilla != nil {
			aviso.Casilla = *a.Casilla
		}
		resultado.Avisos = append(resultado.Avisos, aviso)
	}
	return resultado
}

// Pago es el estado del pago de una declaración.
type Pago struct {
	Estado     string `json:"estado" doc:"pendiente, pagado o no_procede"`
	Importe    *int64 `json:"importe" doc:"céntimos"`
	Fecha      string `json:"fecha"`
	Referencia string `json:"referencia"`
}

// Expediente es el estado de preparación y presentación de un vencimiento, como en Declaraciones › Expedientes.
type Expediente struct {
	Modelo               string `json:"modelo"`
	Nombre               string `json:"nombre"`
	Ejercicio            int    `json:"ejercicio"`
	Periodo              string `json:"periodo"`
	PlazoInicio          string `json:"plazo_inicio"`
	PlazoFin             string `json:"plazo_fin"`
	Dias                 int    `json:"dias" doc:"días hasta el fin del plazo; negativos si ya pasó"`
	Estado               string `json:"estado" doc:"en_curso, en_preparacion, preparado, vencido, presentado, presentado_difiere o cerrado (cierre vigente del titular)"`
	EstadoDerivado       string `json:"estado_derivado" doc:"el estado que sale del archivo, antes de la decisión del titular"`
	Siguiente            string `json:"siguiente" doc:"qué falta para avanzar"`
	Presentado           bool   `json:"presentado"`
	FechaPresentacion    string `json:"fecha_presentacion"`
	FueraDePlazo         bool   `json:"fuera_de_plazo"`
	Registro             string `json:"registro"`
	Declaracion          string `json:"declaracion" doc:"ruta del PDF de la declaración, si consta"`
	Justificante         string `json:"justificante" doc:"ruta del justificante, si consta"`
	ResultadoDeclarado   *int64 `json:"resultado_declarado" doc:"céntimos"`
	ResultadoLibro       *int64 `json:"resultado_libro" doc:"céntimos"`
	Diferencias          int    `json:"diferencias"`
	DiferenciasDesglose  int    `json:"diferencias_desglose"`
	ComparacionesSinDato int    `json:"comparaciones_sin_dato"`
	AvisosAltos          int    `json:"avisos_altos"`
	AvisosMedios         int    `json:"avisos_medios"`
	AvisosAceptados      int    `json:"avisos_aceptados"`
	AvisosPendientes     int    `json:"avisos_pendientes"`
	Decision             string `json:"decision" doc:"cerrado o abierto, decidido por el titular"`
	NotaDecision         string `json:"nota_decision"`
	DecididoEl           string `json:"decidido_el" doc:"cuándo decidió el titular"`
	CierreDesfasado      bool   `json:"cierre_desfasado"`
	VersionID            string `json:"version_id" doc:"versión preparada que cuenta para el estado (la vigente o la última); vacía si no hay; su ficha, con «expediente_detalle»"`
	VersionVigenteID     string `json:"version_vigente_id" doc:"versión presentada vigente; vacía si no hay"`
	ActualDifiere        bool   `json:"actual_difiere" doc:"el cálculo actual del libro ya no coincide con esa versión"`
	CorreccionPendiente  bool   `json:"correccion_pendiente" doc:"hay una corrección de la versión vigente que aún no es efectiva"`
	Pago                 *Pago  `json:"pago"`
}

// DeExpediente convierte un expediente del producto. Un importe que no se puede leer es un error.
func DeExpediente(e expedientes.Expediente) (Expediente, error) {
	l := &lectura{}
	campo := fmt.Sprintf("expediente %s %d %s", e.Modelo, e.Ejercicio, e.Periodo)
	resultado := Expediente{Modelo: e.Modelo, Nombre: e.Nombre, Ejercicio: e.Ejercicio, Periodo: e.Periodo, PlazoInicio: e.PlazoInicio,
		PlazoFin: e.PlazoFin, Dias: e.Dias, Estado: e.Estado, Siguiente: e.Siguiente, Presentado: e.Presentado, FechaPresentacion: e.FechaPresentacion,
		FueraDePlazo: e.FueraDePlazo, Registro: e.Registro, Declaracion: e.Declaracion, Justificante: e.Justificante, EstadoDerivado: e.EstadoDerivado,
		ResultadoDeclarado: l.opcional(e.ResultadoDeclarado, campo+", resultado declarado"), ResultadoLibro: l.opcional(e.ResultadoLibro, campo+", resultado del libro"), Diferencias: e.Diferencias,
		DiferenciasDesglose: e.DiferenciasDesglose, ComparacionesSinDato: e.SinDato, AvisosAltos: e.AvisosAltos, AvisosMedios: e.AvisosMedios,
		AvisosAceptados: e.AvisosAceptados, AvisosPendientes: e.AvisosPendientes, Decision: e.Decision, NotaDecision: e.NotaDecision, DecididoEl: e.DecididoEl,
		CierreDesfasado: e.CierreDesfasado, VersionID: e.VersionID, VersionVigenteID: e.VersionVigenteID, ActualDifiere: e.ActualDifiere,
		CorreccionPendiente: e.CorreccionPendiente}
	if e.Pago != nil {
		resultado.Pago = &Pago{Estado: e.Pago.Estado, Fecha: e.Pago.Fecha, Referencia: e.Pago.Referencia,
			Importe: l.opcional(&e.Pago.Importe, campo+", importe pagado")}
	}
	return resultado, l.err
}

// Declaracion es una declaración presentada o un documento de una: un PDF catalogado del archivo o una versión
// presentada desde un expediente de Kuestor.
type Declaracion struct {
	Origen            string         `json:"origen" doc:"documento (PDF catalogado del archivo) o expediente (versión presentada desde Kuestor)"`
	Ruta              string         `json:"ruta" doc:"ruta del PDF; en un expediente, la del justificante"`
	Modelo            string         `json:"modelo"`
	Ejercicio         int            `json:"ejercicio" doc:"0 si no se sabe"`
	Periodo           string         `json:"periodo"`
	Clase             string         `json:"clase" doc:"declaracion, justificante, borrador, administrativo…"`
	Estado            string         `json:"estado"`
	Registro          string         `json:"registro" doc:"número de registro de la presentación"`
	FechaPresentacion string         `json:"fecha_presentacion"`
	Resultado         *int64         `json:"resultado" doc:"resultado de la liquidación, céntimos"`
	Casillas          map[string]any `json:"casillas" doc:"casilla → céntimos; los porcentajes y lo que no es un importe, como texto; una casilla que el PDF repite con valores distintos lleva la lista"`
	Valida            *bool          `json:"valida" doc:"si cumple las reglas de validación del modelo; null si no se comprobó"`
}

// DeDocumento convierte un documento catalogado; rutas resuelve su fuente. Un resultado que no se puede leer es un
// error; una casilla que no es un importe se deja como texto.
func DeDocumento(d *registros.Document, rutas map[string]string) (Declaracion, error) {
	l := &lectura{}
	resultado := Declaracion{Origen: "documento", Ruta: rutas[d.Fuente], Clase: d.ClaseDocumental}
	if d.ModeloCatalogado != nil {
		resultado.Modelo = *d.ModeloCatalogado
	}
	resultado.Casillas = Casillas(resultado.Modelo, d.Boxes())
	if d.EjercicioCatalogado != nil {
		resultado.Ejercicio = *d.EjercicioCatalogado
	}
	if d.PeriodoCatalogado != nil {
		resultado.Periodo = *d.PeriodoCatalogado
	}
	if d.Catalog != nil {
		resultado.Estado = d.EstadoSegunCatalogo
		resultado.Resultado = l.opcional(d.ImportesSegunCatalogo.Resultado, "resultado de "+resultado.Ruta)
		if d.RegistroSegunCatalogo != nil {
			resultado.Registro = *d.RegistroSegunCatalogo
		}
	}
	if d.RegistroJustificante != nil && *d.RegistroJustificante != "" {
		resultado.Registro = *d.RegistroJustificante
	}
	if d.FechaPresentacion != nil {
		resultado.FechaPresentacion = *d.FechaPresentacion
	}
	if d.BoxesExtraction != nil && d.Validacion != nil {
		cumple := d.Validacion.Cumple
		resultado.Valida = &cumple
	}
	return resultado, l.err
}

// Casillas convierte las casillas de una declaración: los importes a céntimos; los porcentajes y lo que no es un
// importe, como texto.
func Casillas(modelo string, casillas *jsonorden.Object) map[string]any {
	resultado := map[string]any{}
	if casillas == nil {
		return resultado
	}
	for _, clave := range casillas.Keys() {
		valor, _ := casillas.Get(clave)
		switch actual := valor.(type) {
		case string:
			resultado[clave] = valorDeCasilla(modelo, clave, actual)
		case []any:
			var valores []any
			for _, elemento := range actual {
				if conflicto, ok := elemento.(map[string]any); ok {
					texto, _ := conflicto["valor"].(string)
					valores = append(valores, valorDeCasilla(modelo, clave, texto))
				}
			}
			resultado[clave] = valores
		case []registros.BoxConflict:
			var valores []any
			for _, conflicto := range actual {
				valores = append(valores, valorDeCasilla(modelo, clave, conflicto.Valor))
			}
			resultado[clave] = valores
		default:
			resultado[clave] = actual
		}
	}
	return resultado
}

func valorDeCasilla(modelo, casilla, texto string) any {
	if modelos.EsPorcentaje(modelo, casilla) {
		return texto
	}
	if importe, ok := leer(texto); ok {
		return importe
	}
	return texto
}

func leer(texto string) (int64, bool) {
	if texto == "" {
		return 0, false
	}
	importe, err := Centimos(texto)
	return importe, err == nil
}

func lista(valores []string) []string {
	if valores == nil {
		return []string{}
	}
	return valores
}
