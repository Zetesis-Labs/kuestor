package modelo390

import (
	"fmt"
	"strings"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/soporteiva"
)

type DocumentoSoporte = soporteiva.Documento
type RegistroSoporte = soporteiva.Registro
type CampoSoporte = soporteiva.Campo

// LeerSoporte lee un BFADAT 390 preservando todos los registros y campos.
func LeerSoporte(data []byte) (DocumentoSoporte, error) {
	d, err := soporteiva.Leer(data)
	if err != nil {
		return DocumentoSoporte{}, err
	}
	if err := validarModeloSoporte390(d); err != nil {
		return DocumentoSoporte{}, err
	}
	return d, nil
}

// GenerarSoporte serializa un documento BFADAT 390 con el esquema fijado.
func GenerarSoporte(d DocumentoSoporte) ([]byte, error) {
	if err := validarModeloSoporte390(d); err != nil {
		return nil, err
	}
	return soporteiva.Generar(d)
}

func validarModeloSoporte390(d DocumentoSoporte) error {
	return soporteiva.ValidarDeclaracion(d, "390")
}

// SoporteDesdeDeclaracion construye los registros representables por Declaracion.
func SoporteDesdeDeclaracion(d Declaracion, idioma string) (DocumentoSoporte, error) {
	desde, err := soporteiva.CodificarFecha(d.Fraccionamiento.Desde)
	if err != nil {
		return DocumentoSoporte{}, err
	}
	hasta, err := soporteiva.CodificarFecha(d.Fraccionamiento.Hasta)
	if err != nil {
		return DocumentoSoporte{}, err
	}
	importes := map[string]int64{}
	for codigo, valor := range d.Casillas {
		if !catalogo390["importe"][codigo] || (!valor.Presente && valor.Centimos != 0) {
			return DocumentoSoporte{}, fmt.Errorf("importe 390 %s no representable", codigo)
		}
		if valor.Presente {
			importes[codigo] = int64(valor.Centimos)
		}
	}
	porcentajes := map[string]int64{}
	for codigo, valor := range d.Porcentajes {
		if !catalogo390["porcentaje"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("porcentaje 390 %s no representable", codigo)
		}
		porcentajes[codigo] = int64(valor)
	}
	for codigo, valor := range d.PorcentajesCalculados {
		if !catalogo390["porcentaje"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("porcentaje calculado 390 %s no representable", codigo)
		}
		porcentajes[codigo] = int64(valor)
	}
	porcentajes["195"] = int64(d.PorcentajeProrrataImpresion) * 1000
	marcas := map[string]bool{}
	for codigo, valor := range d.Marcas {
		if !catalogo390["marca"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("marca 390 %s no representable", codigo)
		}
		marcas[codigo] = valor
	}
	marcas["2"], marcas["111"] = marcas["2"] || d.Complementaria, marcas["111"] || d.SinActividad
	marcas["3"], marcas["193"], marcas["194"] = marcas["3"] || d.CriterioCaja, marcas["193"] || d.ProrrataGeneral, marcas["194"] || d.ProrrataEspecial
	for codigo := range d.Textos {
		if !catalogo390["texto"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("texto 390 %s no representable", codigo)
		}
	}
	var facturas []soporteiva.Factura
	for _, f := range d.Facturas.Emitidas {
		facturas = append(facturas, soporteiva.Factura{Tipo: "E", Serie: f.Serie, Inicio: int64(f.Inicio), Fin: int64(f.Fin)})
	}
	for _, f := range d.Facturas.Recibidas {
		facturas = append(facturas, soporteiva.Factura{Tipo: "R", Serie: f.Serie, Inicio: int64(f.Inicio), Fin: int64(f.Fin)})
	}
	prorratas := make([]soporteiva.Prorrata, len(d.Prorratas))
	for i, p := range d.Prorratas {
		prorratas[i] = soporteiva.Prorrata{CNAE: p.CNAE, Actividad: p.Actividad, Tipo: p.Tipo, Total: int64(p.Total), ConDerecho: int64(p.ConDerecho), Porcentaje: int64(p.Porcentaje)}
	}
	return soporteiva.DesdeDatos(soporteiva.Datos{
		Modelo: "390", Ejercicio: d.Ejercicio, Periodo: d.Periodo, Idioma: idioma,
		NIF: d.Declarante.NIF, Nombre: d.Declarante.Nombre, CodigoPostal: d.Declarante.CodigoPostal,
		Telefono: d.Declarante.Telefono, Correo: d.Declarante.Correo,
		Actividad: soporteiva.Actividad{Tipo: d.Actividad.Tipo, Epigrafe: d.Actividad.Epigrafe, Descripcion: d.Actividad.Descripcion},
		Importes:  importes, Porcentajes: porcentajes, Marcas: marcas, Textos: d.Textos, CuentaIBAN: d.Pago.IBAN,
		FraccionDesde: desde, FraccionHasta: hasta, Facturas: facturas, Prorratas: prorratas,
	})
}

// DeclaracionDesdeSoporte proyecta una declaración singular y rechaza partidas no representables.
func DeclaracionDesdeSoporte(doc DocumentoSoporte) (Declaracion, error) {
	if err := validarModeloSoporte390(doc); err != nil {
		return Declaracion{}, err
	}
	p, err := doc.Partidas()
	if err != nil {
		return Declaracion{}, err
	}
	d := Declaracion{Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{}, Marcas: map[string]bool{}, Textos: map[string]string{}}
	encabezados := 0
	for _, r := range doc.Registros {
		t := func(nombre string) string { c, _ := r.Campo(nombre); return c.Texto }
		n := func(nombre string) int64 { c, _ := r.Campo(nombre); return c.Numero }
		switch r.Tipo {
		case "R01":
			encabezados++
			if t("MODELO") != "390" {
				return Declaracion{}, fmt.Errorf("BFADAT corresponde al modelo %q", t("MODELO"))
			}
			d.Ejercicio = int(n("EJERCICIO"))
			periodo, err := soporteiva.Periodo("390", t("PERIODO"))
			if err != nil {
				return Declaracion{}, err
			}
			d.Periodo = periodo
			d.Fraccionamiento.Desde, err = soporteiva.DecodificarFecha(t("FRAC_DESDE"))
			if err != nil {
				return Declaracion{}, err
			}
			d.Fraccionamiento.Hasta, err = soporteiva.DecodificarFecha(t("FRAC_HASTA"))
			if err != nil {
				return Declaracion{}, err
			}
		case "R05":
			d.Declarante = Declarante{NIF: t("NIF"), Nombre: t("NOMBRE"), Telefono: t("TELEFONO"), Correo: t("EMAIL"), CodigoPostal: t("CP")}
		case "R06":
			d.Actividad = Actividad{Tipo: t("TIPO_ACT"), Epigrafe: t("ACT_EPI"), Descripcion: t("ACT_DES")}
		case "F01":
			rango := RangoFacturas{Serie: t("SERIE"), Inicio: int32(n("INICIO")), Fin: int32(n("FIN"))}
			switch t("TIPO_FAC") {
			case "E":
				d.Facturas.Emitidas = append(d.Facturas.Emitidas, rango)
			case "R":
				d.Facturas.Recibidas = append(d.Facturas.Recibidas, rango)
			default:
				return Declaracion{}, fmt.Errorf("tipo F01 no reconocido")
			}
		case "T01":
			d.Prorratas = append(d.Prorratas, Prorrata{CNAE: t("CNAE"), Actividad: t("OBS"), Tipo: t("TIPO"), Total: Centimos(n("TOT_OPER")), ConDerecho: Centimos(n("DER_DED")), Porcentaje: int(n("PORC"))})
		case "RA3":
			partes := []struct {
				campo string
				ancho int
			}{{"CODIBAN_1", 2}, {"CODIBAN_2", 4}, {"CODIBAN_3", 4}, {"CODIBAN_4", 4}, {"CODIBAN_5", 4}, {"CODIBAN_6", 4}}
			var iban strings.Builder
			iban.WriteString(t("IBAN_PAIS"))
			for _, parte := range partes {
				campo, _ := r.Campo(parte.campo)
				if campo.Blanco {
					return Declaracion{}, fmt.Errorf("RA3 tiene cuenta incompleta")
				}
				iban.WriteString(fmt.Sprintf("%0*d", parte.ancho, campo.Numero))
			}
			d.Pago.IBAN = iban.String()
		}
	}
	if encabezados != 1 {
		return Declaracion{}, fmt.Errorf("BFADAT requiere una declaración 390 para esta proyección; encontradas %d", encabezados)
	}
	for codigo, valor := range p.Importes {
		if !catalogo390["importe"][codigo] {
			return Declaracion{}, fmt.Errorf("importe %s no representable en Declaracion390", codigo)
		}
		d.Casillas[codigo] = Importe{Centimos: Centimos(valor), Presente: true}
	}
	for codigo, valor := range p.Porcentajes {
		if !catalogo390["porcentaje"][codigo] {
			return Declaracion{}, fmt.Errorf("porcentaje %s no representable en Declaracion390", codigo)
		}
		d.Porcentajes[codigo] = Milesimas(valor)
	}
	for codigo, valor := range p.Marcas {
		if !catalogo390["marca"][codigo] {
			return Declaracion{}, fmt.Errorf("marca %s no representable en Declaracion390", codigo)
		}
		d.Marcas[codigo] = valor
	}
	for codigo, valor := range p.Textos {
		if catalogo390["marca"][codigo] && (valor == "S" || valor == "N") {
			d.Marcas[codigo] = valor == "S"
		} else if catalogo390["texto"][codigo] {
			d.Textos[codigo] = valor
		} else {
			return Declaracion{}, fmt.Errorf("texto %s no representable en Declaracion390", codigo)
		}
	}
	if len(p.Enteros)+len(p.Decimales)+len(p.Fechas)+len(p.Epigrafes) != 0 {
		return Declaracion{}, fmt.Errorf("BFADAT contiene partidas cuyo tipo requiere el documento íntegro")
	}
	d.Complementaria = d.Marcas["2"]
	d.SinActividad = d.Marcas["111"]
	d.ProrrataGeneral = d.Marcas["193"]
	d.ProrrataEspecial = d.Marcas["194"]
	if valor, ok := d.Porcentajes["195"]; ok {
		d.PorcentajeProrrataImpresion = int(valor / 1000)
	}
	completarHechosDocumento(&d)
	return d, nil
}
