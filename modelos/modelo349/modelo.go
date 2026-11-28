// Package modelo349 representa y verifica declaraciones del modelo 349 de Bizkaia.
package modelo349

// Centimos guarda un importe decimal exacto con dos cifras fraccionarias.
type Centimos int64

// Importe distingue una base ausente de una base declarada igual a cero.
type Importe struct {
	Centimos Centimos
	Presente bool
}

// Persona contiene la identificación de un representante o contacto.
type Persona struct {
	NIF             string
	NombreCompleto  string
	Cargo           string
	CargoEmpleo     string
	Telefono        string
	Correo          string
	Via             string
	SiglasVia       string
	Numero          string
	Piso            string
	Letra           string
	Mano            string
	Escalera        string
	Municipio       string
	Provincia       string
	CodigoProvincia string
	CodigoPostal    string
	Firma           string
}

// Declarante identifica al obligado que presenta el modelo.
type Declarante struct {
	NIF            string
	Nombre         string
	Apellido1      string
	Apellido2      string
	NombreCompleto string
	Telefono       string
	Correo         string
	Representante  *Persona
	Contacto       *Persona
}

// Modalidad distingue una sustitutiva y conserva una referencia previa opcional.
type Modalidad struct {
	Sustitutiva    bool
	NumeroAnterior string
}

// Presentador identifica a quien remite una declaración colectiva o individual.
type Presentador struct {
	Persona
	Contacto          *Persona
	Representante     *Persona
	NumeroDeclarantes int
	NumeroRegistros   int
}

// Operador identifica a una contraparte comunitaria.
type Operador struct {
	Pais   string
	NIF    string
	Nombre string
}

// Operacion recoge una base por operador y clave de operación.
type Operacion struct {
	Operador  Operador
	Clave     string
	Base      Centimos
	Sustituto *Operador
}

// Rectificacion conserva el registro anterior y el nuevo.
type Rectificacion struct {
	Ejercicio       int
	Periodo         string
	Original        Operacion
	Rectificada     Operacion
	PorImporte      bool
	PorOtrosDatos   bool
	BaseRectificada Importe
}

// Totales contiene el número de registros y la suma de sus bases.
type Totales struct {
	NumeroOperaciones     int
	NumeroRectificaciones int
	BaseOperaciones       Centimos
	BaseRectificaciones   Centimos
}

// Declaracion es el intercambio público del paquete, independiente de Kuestor.
type Declaracion struct {
	Ejercicio            int
	Periodo              string
	NumeroIdentificativo string
	Declarante           Declarante
	Presentador          *Presentador
	Modalidad            Modalidad
	CambioPeriodo        string
	Operaciones          []Operacion
	Rectificaciones      []Rectificacion
	Totales              Totales
	TotalesPresentes     bool
	SoporteOriginal      []byte
}

// Incidencia identifica una regla incumplida y el campo afectado.
type Incidencia struct {
	Codigo  string
	Campo   string
	Mensaje string
}
