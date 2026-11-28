package modelo303

import (
	"fmt"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/datosiva"
	"strconv"
)

type LecturaPresentacion struct {
	Declaraciones []Declaracion
	Campos        []map[string]string
	XML           []byte
	Original      []byte
}

// LeerPresentacion recupera declaraciones de XML/ZIP BILA y conserva todos los campos y bytes originales.
// Reconstruye los hechos que el documento acredita (devolución, criterio de caja y tributación cero en Bizkaia)
// para que Preparar reproduzca el mismo resultado. La procedencia manual no viaja en BILA; se conserva con GenerarIntercambio.
func LeerPresentacion(contenido []byte) (LecturaPresentacion, error) {
	l, err := datosiva.LeerPresentacion(contenido, "303")
	if err != nil {
		return LecturaPresentacion{}, err
	}
	r := LecturaPresentacion{Campos: l.Campos, XML: l.XML, Original: l.Original}
	for _, v := range l.Declaraciones {
		d := Declaracion{Ejercicio: v.Ejercicio, Periodo: v.Periodo, Declarante: Declarante{NIF: v.NIF, Nombre: v.Nombre, CodigoPostal: v.CodigoPostal, Telefono: v.Telefono, Correo: v.Correo}, Actividad: Actividad{Tipo: v.TipoActividad, Epigrafe: v.Epigrafe, Descripcion: v.DescripcionActividad}, Pago: Pago{IBAN: v.IBAN}, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{}, Marcas: v.Marcas, Textos: v.Textos}
		for k, n := range v.Importes {
			d.Casillas[k] = Importe{Centimos: Centimos(n), Presente: true}
		}
		for k, n := range v.Porcentajes {
			d.Porcentajes[k] = Milesimas(n)
		}
		d.Complementaria = d.Marcas["1"] || d.Textos["1"] == "X"
		d.SinActividad = d.Marcas["37"]
		d.PorcentajeProrrataImpresion = int(d.Porcentajes["103"] / 1000)
		if valor := v.Detalle["Declaracion.POR_PRORR_IMP"]; valor != "" {
			porcentaje, err := strconv.Atoi(valor)
			if err != nil || porcentaje < 0 || porcentaje > 100 {
				return LecturaPresentacion{}, fmt.Errorf("porcentaje de impresión inválido %q", valor)
			}
			d.PorcentajeProrrataImpresion = porcentaje
		}
		d.Fraccionamiento.Desde = v.Detalle["Declaracion.FRAC_DESDE"]
		d.Fraccionamiento.Hasta = v.Detalle["Declaracion.FRAC_HASTA"]
		completarHechosDocumento(&d)
		r.Declaraciones = append(r.Declaraciones, d)
	}
	return r, nil
}

func completarHechosDocumento(d *Declaracion) {
	c := d.Casillas
	d.ADevolver = leer(c, "39") != 0
	d.CriterioCaja = d.Marcas["186"] || leer(c, "200") != 0 || leer(c, "201") != 0
	porcentaje, informado := d.Porcentajes["32"]
	d.TributacionCeroBizkaia = informado && porcentaje == 0
	if !informado {
		base, err := suma(leer(c, "31"), leer(c, "45"))
		d.TributacionCeroBizkaia = err == nil && base != 0 && leer(c, "33") == 0
	}
}
