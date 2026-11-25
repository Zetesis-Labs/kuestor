package modelo390

import (
	"fmt"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/datosiva"
	"math/big"
	"strconv"
)

type LecturaPresentacion struct {
	Declaraciones []Declaracion
	Campos        []map[string]string
	XML           []byte
	Original      []byte
}

// LeerPresentacion recupera declaraciones de XML/ZIP BILA y conserva todos los campos y bytes originales.
// Reconstruye los hechos que el documento acredita (devolución, criterio de caja, tributación cero en Bizkaia,
// régimen especial sexies, régimen de grupo por la marca 80 y grupo de entidades cuando la casilla 61 informa la 66)
// para que Preparar reproduzca el mismo resultado. La procedencia manual y los antecedentes no viajan en BILA;
// se conservan con GenerarIntercambio.
func LeerPresentacion(contenido []byte) (LecturaPresentacion, error) {
	l, err := datosiva.LeerPresentacion(contenido, "390")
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
		d.Complementaria = d.Marcas["2"]
		d.SinActividad = d.Marcas["111"]
		d.PorcentajeProrrataImpresion = int(d.Porcentajes["195"] / 1000)
		if err := leerDetallePresentacion(&d, v.Detalle); err != nil {
			return LecturaPresentacion{}, err
		}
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
	d.ADevolver = leer(c, "113") != 0
	d.CriterioCaja = d.Marcas["3"] || leer(c, "130") != 0 || leer(c, "131") != 0
	d.RegimenGrupo = d.Marcas["80"]
	d.RegimenEspecialSexies = false
	for _, codigo := range casillasSexies {
		if leer(c, codigo) != 0 {
			d.RegimenEspecialSexies = true
		}
	}
	deducibleConGrupo, err := sumarCasillas(c, "60", "61", "62", "63", "64", "65")
	d.GrupoEntidades = err == nil && leer(c, "61") != 0 && leer(c, "66") == deducibleConGrupo
	porcentaje, informado := d.Porcentajes["88"]
	d.TributacionCeroBizkaia = informado && porcentaje == 0
	if !informado {
		base, err := suma(leer(c, "95"), leer(c, "120"))
		d.TributacionCeroBizkaia = err == nil && base != 0 && leer(c, "96") == 0
	}
}

func leerDetallePresentacion(d *Declaracion, campos map[string]string) error {
	for i := 1; i <= 9; i++ {
		sufijo := fmt.Sprintf("_%02d", i)
		dato := func(k string) string { return campos["PRORRATA."+k+sufijo] }
		if dato("PR_CNAE") == "" && dato("PR_OBS") == "" && dato("PR_TIPO") == "" && dato("PR_IM_OP") == "" && dato("PR_IM_DED") == "" {
			continue
		}
		total, err := numeroDetalle(dato("PR_IM_OP"), 100)
		if err != nil {
			return err
		}
		ded, err := numeroDetalle(dato("PR_IM_DED"), 100)
		if err != nil {
			return err
		}
		porcentaje, err := numeroDetalle(dato("PR_POR"), 1)
		if err != nil {
			return err
		}
		for len(d.Prorratas) < i {
			d.Prorratas = append(d.Prorratas, Prorrata{})
		}
		d.Prorratas[i-1] = Prorrata{CNAE: dato("PR_CNAE"), Actividad: dato("PR_OBS"), Tipo: dato("PR_TIPO"), Total: Centimos(total), ConDerecho: Centimos(ded), Porcentaje: int(porcentaje)}
	}
	for _, grupo := range []struct {
		prefijo string
		destino *[]RangoFacturas
	}{{"EMI", &d.Facturas.Emitidas}, {"REC", &d.Facturas.Recibidas}} {
		for i := 1; i <= 5; i++ {
			sufijo := fmt.Sprintf("_%02d", i)
			dato := func(k string) string { return campos["FACTURAS."+grupo.prefijo+"_"+k+sufijo] }
			if dato("SERIE") == "" && dato("INICIO") == "" && dato("FIN") == "" {
				continue
			}
			inicio, fin := int64(0), int64(0)
			var err error
			if dato("INICIO") != "" {
				inicio, err = strconv.ParseInt(dato("INICIO"), 10, 32)
				if err != nil {
					return err
				}
			}
			if dato("FIN") != "" {
				fin, err = strconv.ParseInt(dato("FIN"), 10, 32)
				if err != nil {
					return err
				}
			}
			for len(*grupo.destino) < i {
				*grupo.destino = append(*grupo.destino, RangoFacturas{})
			}
			(*grupo.destino)[i-1] = RangoFacturas{Serie: dato("SERIE"), Inicio: int32(inicio), Fin: int32(fin)}
		}
	}
	d.Facturas.ExistenEmitidas = len(d.Facturas.Emitidas) > 0 && d.Facturas.Emitidas[0].Fin > 0
	d.Facturas.ExistenRecibidas = len(d.Facturas.Recibidas) > 0 && d.Facturas.Recibidas[0].Fin > 0
	d.ProrrataGeneral = d.Marcas["193"]
	d.ProrrataEspecial = d.Marcas["194"]
	return nil
}

func numeroDetalle(s string, factor int64) (int64, error) {
	if s == "" {
		return 0, nil
	}
	if len(s) > 32 {
		return 0, fmt.Errorf("importe del detalle fuera de rango")
	}
	n, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, fmt.Errorf("importe del detalle inválido %q", s)
	}
	n.Mul(n, new(big.Rat).SetInt64(factor))
	if !n.IsInt() || !n.Num().IsInt64() {
		return 0, fmt.Errorf("importe del detalle fuera de precisión %q", s)
	}
	return n.Num().Int64(), nil
}
