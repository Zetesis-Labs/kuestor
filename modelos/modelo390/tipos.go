// Package modelo390 calcula declaraciones 390 de Bizkaia sin depender de Kuestor.
package modelo390

type Centimos int64

type Milesimas int64

type Importe struct {
	Centimos Centimos
	Presente bool
}

type Declarante struct {
	NIF          string
	Nombre       string
	CodigoPostal string
	Telefono     string
	Correo       string
}

type Actividad struct {
	Tipo        string
	Epigrafe    string
	Descripcion string
}

type Prorrata struct {
	CNAE       string
	Actividad  string
	Tipo       string
	Total      Centimos
	ConDerecho Centimos
	Porcentaje int
}

type RangoFacturas struct {
	Serie  string
	Inicio int32
	Fin    int32
}

type Facturas struct {
	Emitidas         []RangoFacturas
	Recibidas        []RangoFacturas
	MarcaNoExisten   bool
	ExistenEmitidas  bool
	ExistenRecibidas bool
}

type Declaracion struct {
	Antecedentes                []Antecedente303
	Fraccionamiento             FraccionamientoConcursal
	Pago                        Pago
	Manuales                    map[string]Procedencia
	Ejercicio                   int
	Periodo                     string
	Declarante                  Declarante
	Actividad                   Actividad
	Casillas                    map[string]Importe
	Porcentajes                 map[string]Milesimas
	PorcentajesCalculados       map[string]Milesimas
	Marcas                      map[string]bool
	Textos                      map[string]string
	Prorratas                   []Prorrata
	PorcentajeProrrataImpresion int
	Facturas                    Facturas
	ProrrataGeneral             bool
	ProrrataEspecial            bool
	ADevolver                   bool
	SinActividad                bool
	TipoResultado               string
	Complementaria              bool
	RegimenGrupo                bool
	GrupoEntidades              bool
	RegimenEspecialSexies       bool
	DevengoManual               bool
	InformacionManual           bool
	CriterioCaja                bool
	TributacionCeroBizkaia      bool
	SinExistencias              bool
}

type Incidencia struct {
	Codigo  string
	Campo   string
	Mensaje string
}
