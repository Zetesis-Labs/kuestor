// Package registros define la forma de los registros que el archivo vuelca en datos/: el orden de los campos es
// el de los JSON.
package registros

import "github.com/Zetesis-Labs/kuestor/internal/jsonorden"

type Link struct {
	Fuente         string  `json:"fuente"`
	Emparejamiento string  `json:"emparejamiento"`
	CopiaDe        *string `json:"copia_de,opcional"`
}

type Origin struct {
	Fuente string `json:"fuente"`
	Fila   int    `json:"fila"`
}

type Lroe struct {
	ID                     string            `json:"id"`
	Tipo                   string            `json:"tipo"`
	EjercicioDerivadoFecha int               `json:"ejercicio_derivado_fecha"`
	Fecha                  string            `json:"fecha"`
	FechaIva               string            `json:"fecha_iva,opcional"`
	CampoFechaOrigen       string            `json:"campo_fecha_origen"`
	Serie                  *string           `json:"serie"`
	Numero                 *string           `json:"numero"`
	EstadoLroe             *string           `json:"estado_lroe"`
	Origen                 Origin            `json:"origen"`
	CamposOrigen           *jsonorden.Object `json:"campos_origen"`
	DocumentosOriginales   []Link            `json:"documentos_originales,opcional"`
}

type CatalogAmounts struct {
	BaseDevengadaNeta *string `json:"base_devengada_neta_eur"`
	IvaDevengado      *string `json:"iva_devengado_eur"`
	IvaDeducible      *string `json:"iva_deducible_eur"`
	Resultado         *string `json:"resultado_eur"`
}

type Catalog struct {
	EstadoSegunCatalogo   string            `json:"estado_segun_catalogo"`
	RegistroSegunCatalogo *string           `json:"registro_segun_catalogo"`
	ImportesSegunCatalogo CatalogAmounts    `json:"importes_segun_catalogo"`
	CamposCatalogo        *jsonorden.Object `json:"campos_catalogo"`
	ReferenciaExtraccion  Origin            `json:"referencia_extraccion"`
	Observaciones         string            `json:"observaciones"`
}

// BoxConflict es una casilla que el PDF repite con valores distintos: se conservan el primero y el segundo.
type BoxConflict struct {
	Pagina *int   `json:"pagina"`
	Valor  string `json:"valor"`
}

type Rule struct {
	Regla     string  `json:"regla"`
	Declarado *string `json:"declarado"`
	Calculado string  `json:"calculado"`
	Cumple    bool    `json:"cumple"`
}

type Validation struct {
	Modelo string `json:"modelo"`
	Cumple bool   `json:"cumple"`
	Reglas []Rule `json:"reglas"`
}

type BoxesExtraction struct {
	ExtraccionCasillas string            `json:"extraccion_casillas"`
	Casillas           *jsonorden.Object `json:"casillas"`
	ValoresSinCasilla  int               `json:"valores_sin_casilla"`
	Validacion         *Validation       `json:"validacion"`
}

type Document struct {
	ID                  string  `json:"id"`
	Fuente              string  `json:"fuente"`
	EjercicioCatalogado *int    `json:"ejercicio_catalogado"`
	ModeloCatalogado    *string `json:"modelo_catalogado"`
	PeriodoCatalogado   *string `json:"periodo_catalogado"`
	ClaseDocumental     string  `json:"clase_documental"`
	*Catalog
	EvidenciaAsistencia []string `json:"evidencia_asistencia"`
	*BoxesExtraction
	RegistroJustificante *string `json:"registro_justificante,opcional"`
	FechaPresentacion    *string `json:"fecha_presentacion,opcional"`
}

func (d *Document) Boxes() *jsonorden.Object {
	if d.BoxesExtraction == nil {
		return nil
	}
	return d.Casillas
}
