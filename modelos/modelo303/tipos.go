// Package modelo303 calcula declaraciones 303 de Bizkaia sin depender de Kuestor.
package modelo303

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

type Declaracion struct {
	Manuales                    map[string]Procedencia
	Ejercicio                   int
	Periodo                     string
	Declarante                  Declarante
	Actividad                   Actividad
	Casillas                    map[string]Importe
	Porcentajes                 map[string]Milesimas
	PorcentajeProrrataImpresion int
	Marcas                      map[string]bool
	Textos                      map[string]string
	ADevolver                   bool
	SinActividad                bool
	TipoResultado               string
	Complementaria              bool
	DevengoManual               bool
	InformacionManual           bool
	ProrrataGeneral             bool
	ProrrataEspecial            bool
	CriterioCaja                bool
	Hidrocarburos               bool
	Pago                        Pago
	Fraccionamiento             FraccionamientoConcursal
	TributacionCeroBizkaia      bool
}

type Incidencia struct {
	Codigo  string
	Campo   string
	Mensaje string
}

type ContextoValidacionFiscal struct {
	Resumen               bool
	Presentacion          bool
	TipoPresentacion      string
	TieneCuentaDevolucion bool
	DeudaTributaria       Centimos
	GranEmpresa           bool
	Perfil                *PerfilFiscalDeclarante
}

type ResultadoValidacionFiscal struct {
	Errores []Incidencia
	Avisos  []Incidencia
}
