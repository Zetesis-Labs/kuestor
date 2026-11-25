package modelo303

import (
	"fmt"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/soporteiva"
)

type DocumentoSoporte = soporteiva.Documento
type RegistroSoporte = soporteiva.Registro
type CampoSoporte = soporteiva.Campo

// LeerSoporte lee un BFADAT 303 preservando todos los registros y campos.
func LeerSoporte(data []byte) (DocumentoSoporte, error) {
	d, err := soporteiva.Leer(data)
	if err != nil {
		return DocumentoSoporte{}, err
	}
	if err := validarModeloSoporte303(d); err != nil {
		return DocumentoSoporte{}, err
	}
	return d, nil
}

// GenerarSoporte serializa un documento BFADAT 303 con el esquema fijado.
func GenerarSoporte(d DocumentoSoporte) ([]byte, error) {
	if err := validarModeloSoporte303(d); err != nil {
		return nil, err
	}
	return soporteiva.Generar(d)
}

func validarModeloSoporte303(d DocumentoSoporte) error {
	return soporteiva.ValidarDeclaracion(d, "303")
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
		if codigo != codigoImporteCanonico(codigo) || !catalogo303["importe"][codigoCatalogo(codigo)] || (!valor.Presente && valor.Centimos != 0) {
			return DocumentoSoporte{}, fmt.Errorf("importe 303 %s no representable", codigo)
		}
		if valor.Presente {
			importes[codigo] = int64(valor.Centimos)
		}
	}
	porcentajes := map[string]int64{}
	for codigo, valor := range d.Porcentajes {
		if !catalogo303["porcentaje"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("porcentaje 303 %s no representable", codigo)
		}
		porcentajes[codigo] = int64(valor)
	}
	porcentajes["103"] = int64(d.PorcentajeProrrataImpresion) * 1000
	marcas := map[string]bool{}
	for codigo, valor := range d.Marcas {
		if !catalogo303["marca"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("marca 303 %s no representable", codigo)
		}
		marcas[codigo] = valor
	}
	marcas["1"], marcas["37"] = marcas["1"] || d.Complementaria, marcas["37"] || d.SinActividad
	for codigo := range d.Textos {
		if !catalogo303["texto"][codigo] {
			return DocumentoSoporte{}, fmt.Errorf("texto 303 %s no representable", codigo)
		}
	}
	return soporteiva.DesdeDatos(soporteiva.Datos{
		Modelo: "303", Ejercicio: d.Ejercicio, Periodo: d.Periodo, Idioma: idioma,
		NIF: d.Declarante.NIF, Nombre: d.Declarante.Nombre, CodigoPostal: d.Declarante.CodigoPostal,
		Telefono: d.Declarante.Telefono, Correo: d.Declarante.Correo,
		Actividad: soporteiva.Actividad{Tipo: d.Actividad.Tipo, Epigrafe: d.Actividad.Epigrafe, Descripcion: d.Actividad.Descripcion},
		Importes:  importes, Porcentajes: porcentajes, Marcas: marcas, Textos: d.Textos, CuentaIBAN: d.Pago.IBAN,
		FraccionDesde: desde, FraccionHasta: hasta,
	})
}

// DeclaracionDesdeSoporte proyecta una declaración singular y rechaza partidas no representables.
func DeclaracionDesdeSoporte(doc DocumentoSoporte) (Declaracion, error) {
	if err := validarModeloSoporte303(doc); err != nil {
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
			if t("MODELO") != "303" {
				return Declaracion{}, fmt.Errorf("BFADAT corresponde al modelo %q", t("MODELO"))
			}
			d.Ejercicio = int(n("EJERCICIO"))
			periodo, err := soporteiva.Periodo("303", t("PERIODO"))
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
		case "F01", "T01":
			return Declaracion{}, fmt.Errorf("registro %s no representable en Declaracion303; conserve DocumentoSoporte", r.Tipo)
		}
	}
	cuenta, _, err := doc.RegistroCuenta()
	if err != nil {
		return Declaracion{}, err
	}
	d.Pago.IBAN = cuenta
	if encabezados != 1 {
		return Declaracion{}, fmt.Errorf("BFADAT requiere una declaración 303 para esta proyección; encontradas %d", encabezados)
	}
	for codigo, valor := range p.Importes {
		if !catalogo303["importe"][codigoCatalogo(codigo)] {
			return Declaracion{}, fmt.Errorf("importe %s no representable en Declaracion303", codigo)
		}
		d.Casillas[codigoImporteCanonico(codigo)] = Importe{Centimos: Centimos(valor), Presente: true}
	}
	for codigo, valor := range p.Porcentajes {
		if !catalogo303["porcentaje"][codigo] {
			return Declaracion{}, fmt.Errorf("porcentaje %s no representable en Declaracion303", codigo)
		}
		d.Porcentajes[codigo] = Milesimas(valor)
	}
	for codigo, valor := range p.Marcas {
		if !catalogo303["marca"][codigo] {
			return Declaracion{}, fmt.Errorf("marca %s no representable en Declaracion303", codigo)
		}
		d.Marcas[codigo] = valor
	}
	for codigo, valor := range p.Textos {
		if catalogo303["marca"][codigo] && (valor == "S" || valor == "N") {
			d.Marcas[codigo] = valor == "S"
		} else if catalogo303["texto"][codigo] {
			d.Textos[codigo] = valor
		} else {
			return Declaracion{}, fmt.Errorf("texto %s no representable en Declaracion303", codigo)
		}
	}
	if len(p.Enteros)+len(p.Decimales)+len(p.Fechas)+len(p.Epigrafes) != 0 {
		return Declaracion{}, fmt.Errorf("BFADAT contiene partidas cuyo tipo requiere el documento íntegro")
	}
	d.Complementaria = d.Marcas["1"]
	d.SinActividad = d.Marcas["37"]
	if valor, ok := d.Porcentajes["103"]; ok {
		d.PorcentajeProrrataImpresion = int(valor / 1000)
	}
	completarHechosDocumento(&d)
	return d, nil
}
