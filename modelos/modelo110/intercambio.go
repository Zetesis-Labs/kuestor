package modelo110

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// VersionIntercambio identifica el formato JSON propio del paquete.
const VersionIntercambio = 1

type filaIntercambio struct {
	Concepto       Concepto `json:"concepto"`
	Contribuyentes int      `json:"contribuyentes"`
	Abonadas       Centimos `json:"abonadas"`
	Retenciones    Centimos `json:"retenciones"`
}

type declaracionIntercambio struct {
	Ejercicio           int               `json:"ejercicio"`
	Periodo             string            `json:"periodo"`
	NIF                 string            `json:"nif"`
	Nombre              string            `json:"nombre"`
	DatosEspecificos    bool              `json:"datos_especificos"`
	GranEmpresa         bool              `json:"gran_empresa"`
	Filas               []filaIntercambio `json:"filas"`
	Totales             Totales           `json:"totales"`
	Complementaria      bool              `json:"complementaria"`
	Aplazamiento        bool              `json:"aplazamiento"`
	ReconocimientoDeuda bool              `json:"reconocimiento_deuda"`
	CuentaIBAN          string            `json:"cuenta_iban"`
	NombreEntidad       string            `json:"nombre_entidad"`
}

type sobreIntercambio struct {
	Modelo      string                 `json:"modelo"`
	Version     int                    `json:"version"`
	Declaracion declaracionIntercambio `json:"declaracion"`
}

// GenerarIntercambio serializa el estado completo de la declaración, también sin
// preparar, en el JSON versionado del paquete. Los importes van en céntimos.
func GenerarIntercambio(d Declaracion) ([]byte, error) {
	filas := make([]filaIntercambio, 0, len(d.Filas))
	for c, f := range d.Filas {
		if _, ok := definicion(c); !ok {
			return nil, fmt.Errorf("intercambio 110: concepto desconocido %q", c)
		}
		filas = append(filas, filaIntercambio{Concepto: c, Contribuyentes: f.Contribuyentes, Abonadas: f.Abonadas, Retenciones: f.Retenciones})
	}
	orden := map[Concepto]int{}
	for i, c := range conceptos {
		orden[c.concepto] = i
	}
	sort.Slice(filas, func(i, j int) bool { return orden[filas[i].Concepto] < orden[filas[j].Concepto] })
	sobre := sobreIntercambio{Modelo: "110", Version: VersionIntercambio, Declaracion: declaracionIntercambio{
		Ejercicio: d.Ejercicio, Periodo: d.Periodo, NIF: d.Declarante.NIF, Nombre: d.Declarante.Nombre,
		DatosEspecificos: d.Declarante.DatosEspecificos, GranEmpresa: d.Declarante.GranEmpresa, Filas: filas,
		Totales: d.Totales, Complementaria: d.Complementaria, Aplazamiento: d.Aplazamiento,
		ReconocimientoDeuda: d.ReconocimientoDeuda, CuentaIBAN: d.CuentaIBAN, NombreEntidad: d.NombreEntidad,
	}}
	return json.MarshalIndent(sobre, "", "  ")
}

// LeerIntercambio reconstruye la declaración desde el JSON del paquete y rechaza otras
// versiones o modelos y los conceptos desconocidos o repetidos.
func LeerIntercambio(datos []byte) (Declaracion, error) {
	var sobre sobreIntercambio
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&sobre); err != nil {
		return Declaracion{}, fmt.Errorf("intercambio 110: %w", err)
	}
	if sobre.Modelo != "110" || sobre.Version != VersionIntercambio {
		return Declaracion{}, fmt.Errorf("intercambio 110: modelo %q versión %d no admitidos", sobre.Modelo, sobre.Version)
	}
	s := sobre.Declaracion
	d := Declaracion{Ejercicio: s.Ejercicio, Periodo: s.Periodo, Declarante: Declarante{NIF: s.NIF, Nombre: s.Nombre, DatosEspecificos: s.DatosEspecificos, GranEmpresa: s.GranEmpresa},
		Filas: make(map[Concepto]Fila, len(s.Filas)), Totales: s.Totales, Complementaria: s.Complementaria, Aplazamiento: s.Aplazamiento,
		ReconocimientoDeuda: s.ReconocimientoDeuda, CuentaIBAN: s.CuentaIBAN, NombreEntidad: s.NombreEntidad}
	for _, f := range s.Filas {
		if _, ok := definicion(f.Concepto); !ok {
			return Declaracion{}, fmt.Errorf("intercambio 110: concepto desconocido %q", f.Concepto)
		}
		if _, repetido := d.Filas[f.Concepto]; repetido {
			return Declaracion{}, fmt.Errorf("intercambio 110: concepto repetido %q", f.Concepto)
		}
		d.Filas[f.Concepto] = Fila{Contribuyentes: f.Contribuyentes, Abonadas: f.Abonadas, Retenciones: f.Retenciones}
	}
	return d, nil
}
