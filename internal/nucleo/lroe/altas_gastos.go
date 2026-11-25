package lroe

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"time"
	"unicode/utf8"
)

// FacturaRecibida es una factura recibida que todavía no está en el LROE y se da de alta en el 2.1 a partir del
// documento. El emisor es un NIF o, si es extranjero, otro documento con su tipo y país. Cada línea lleva los campos de
// DetalleRentaIVA por su nombre en el esquema.
type FacturaRecibida struct {
	EmisorNIF       string              `json:"emisor_nif,omitempty"`
	EmisorPais      string              `json:"emisor_pais,omitempty"`
	EmisorTipoID    string              `json:"emisor_tipo_id,omitempty"`
	EmisorID        string              `json:"emisor_id,omitempty"`
	EmisorNombre    string              `json:"emisor_nombre"`
	Serie           string              `json:"serie,omitempty"`
	Numero          string              `json:"numero"`
	FechaExpedicion string              `json:"fecha_expedicion"`
	FechaOperacion  string              `json:"fecha_operacion,omitempty"`
	FechaRecepcion  string              `json:"fecha_recepcion"`
	TipoFactura     string              `json:"tipo_factura"`
	Rectificativa   *Rectificativa      `json:"rectificativa,omitempty"`
	Descripcion     string              `json:"descripcion"`
	Clave           string              `json:"clave"`
	ImporteTotal    string              `json:"importe_total"`
	Lineas          []map[string]string `json:"lineas"`
	Nota            string              `json:"nota,omitempty"`
}

// Rectificativa marca una factura recibida rectificativa: su código (R1 a R5), su tipo («I», por diferencias, o «S», por
// sustitución, con lo que sustituye) y las facturas que rectifica.
type Rectificativa struct {
	Codigo           string               `json:"codigo"`
	Tipo             string               `json:"tipo"`
	BaseRectificada  string               `json:"base_rectificada,omitempty"`
	CuotaRectificada string               `json:"cuota_rectificada,omitempty"`
	Rectificadas     []FacturaRectificada `json:"rectificadas"`
}

// FacturaRectificada identifica una factura que otra rectifica.
type FacturaRectificada struct {
	Serie  string `json:"serie,omitempty"`
	Numero string `json:"numero"`
	Fecha  string `json:"fecha"`
}

var (
	nifEspanol    = regexp.MustCompile(`^[0-9A-Z]{9}$`)
	camposDeAlta  = []string{"Epigrafe", "BienAfectoIRPFYOIVA", "Concepto", "ReferenciaBien", "InversionSujetoPasivo", "OperacionEnRecargoDeEquivalenciaORegimenSimplificado", "BaseImponible", "TipoImpositivo", "CuotaIVASoportada", "CuotaIVADeducible", "ImporteGastoIRPF"}
	obligatorios  = []string{"Epigrafe", "InversionSujetoPasivo", "BaseImponible"}
	tiposConPais  = []string{"03", "04", "05", "06"}
	cuatroAnyos   = 4 * 365 * 24 * time.Hour
	formatoDeAlta = map[string]func(string) bool{
		"BaseImponible":         importe.MatchString,
		"InversionSujetoPasivo": func(v string) bool { return v == "S" || v == "N" },
	}
)

func elemento(nombre, valor string) *nodo {
	if valor == "" {
		return nil
	}
	return &nodo{nombre: nombre, valor: valor, bruto: valor}
}

func grupo(nombre string, hijos ...*nodo) *nodo {
	n := &nodo{nombre: nombre}
	for _, h := range hijos {
		if h != nil {
			n.hijos = append(n.hijos, h)
		}
	}
	return n
}

func (f FacturaRecibida) datos() *nodo {
	emisor := grupo("EmisorFacturaRecibida", elemento("NIF", f.EmisorNIF), elemento("ApellidosNombreRazonSocial", f.EmisorNombre))
	if f.EmisorNIF == "" {
		emisor = grupo("EmisorFacturaRecibida", grupo("IDOtro", elemento("CodigoPais", f.EmisorPais), elemento("IDType", f.EmisorTipoID), elemento("ID", f.EmisorID)),
			elemento("ApellidosNombreRazonSocial", f.EmisorNombre))
	}
	renta := grupo("RentaIVA")
	for _, linea := range f.Lineas {
		detalle := grupo("DetalleRentaIVA")
		for _, campo := range ordenDetalle {
			if n := elemento(campo, linea[campo]); n != nil {
				detalle.hijos = append(detalle.hijos, n)
			}
		}
		renta.hijos = append(renta.hijos, detalle)
	}
	var rectificativa, rectificadas *nodo
	if r := f.Rectificativa; r != nil {
		var importes *nodo
		if r.BaseRectificada != "" || r.CuotaRectificada != "" {
			importes = grupo("ImporteRectificacionSustitutiva", elemento("BaseRectificada", r.BaseRectificada),
				elemento("CuotaRectificada", r.CuotaRectificada))
		}
		rectificativa = grupo("FacturaRectificativa", elemento("Codigo", r.Codigo), elemento("Tipo", r.Tipo), importes)
		rectificadas = grupo("FacturasRectificadasSustituidas")
		for _, factura := range r.Rectificadas {
			rectificadas.hijos = append(rectificadas.hijos, grupo("IDFacturaRectificadaSustituida", elemento("SerieFactura", factura.Serie),
				elemento("NumFactura", factura.Numero), elemento("FechaExpedicionFactura", serviceDay(factura.Fecha))))
		}
	}
	return grupo("Gasto", emisor,
		grupo("CabeceraFactura", elemento("SerieFactura", f.Serie), elemento("NumFactura", f.Numero), elemento("FechaExpedicionFactura", serviceDay(f.FechaExpedicion)),
			elemento("FechaOperacion", diaOpcional(f.FechaOperacion)), elemento("FechaRecepcion", serviceDay(f.FechaRecepcion)),
			elemento("TipoFactura", f.TipoFactura), rectificativa, rectificadas),
		grupo("DatosFactura", elemento("DescripcionOperacion", f.Descripcion), grupo("Claves", grupo("IDClave", elemento("ClaveRegimenIvaOpTrascendencia", f.Clave))),
			elemento("ImporteTotalFactura", f.ImporteTotal)),
		renta)
}

func longitud(campo, valor string, minimo, maximo int) error {
	if n := utf8.RuneCountInString(valor); n < minimo || n > maximo {
		return fmt.Errorf("%s %q: de %d a %d caracteres", campo, valor, minimo, maximo)
	}
	return nil
}

// Validar comprueba lo que Batuz rechazaría de una factura nueva: el emisor, las fechas respecto del ejercicio, los
// valores de las listas, que el total sea la suma de bases y cuotas y las reglas de cada línea.
func (f FacturaRecibida) Validar(ejercicio string) error {
	switch {
	case (f.EmisorNIF == "") == (f.EmisorID == ""):
		return fmt.Errorf("el emisor lleva un NIF o un documento extranjero, uno de los dos")
	case f.EmisorNIF != "" && !nifEspanol.MatchString(f.EmisorNIF):
		return fmt.Errorf("B4_2000011: el NIF %q no tiene formato válido", f.EmisorNIF)
	case f.EmisorID != "" && !enumerado("TipoDocumentoIdentificativoEnum", f.EmisorTipoID):
		return fmt.Errorf("tipo de documento del emisor %q no está en TipoDocumentoIdentificativoEnum", f.EmisorTipoID)
	case f.EmisorID != "" && slices.Contains(tiposConPais, f.EmisorTipoID) && f.EmisorPais == "":
		return fmt.Errorf("B4_2000012: con el documento de tipo %s el país es obligatorio", f.EmisorTipoID)
	case f.EmisorPais != "" && !enumerado("CountryEnum", f.EmisorPais):
		return fmt.Errorf("país %q no está en CountryEnum", f.EmisorPais)
	}
	for _, check := range []error{longitud("EmisorID", f.EmisorID, 0, 20), longitud("EmisorNombre", f.EmisorNombre, 1, 120),
		longitud("Serie", f.Serie, 0, 20), longitud("Numero", f.Numero, 1, 20), longitud("Descripcion", f.Descripcion, 1, 250)} {
		if check != nil {
			return check
		}
	}
	expedicion, errE := time.Parse(time.DateOnly, f.FechaExpedicion)
	recepcion, errR := time.Parse(time.DateOnly, f.FechaRecepcion)
	switch {
	case errE != nil || errR != nil:
		return fmt.Errorf("fechas %q y %q: aaaa-mm-dd", f.FechaExpedicion, f.FechaRecepcion)
	case f.FechaRecepcion[:4] != ejercicio:
		return fmt.Errorf("B4_2000108: la recepción %s no es del ejercicio %s", f.FechaRecepcion, ejercicio)
	case recepcion.Before(expedicion):
		return fmt.Errorf("B4_2000109: la recepción %s es anterior a la expedición %s", f.FechaRecepcion, f.FechaExpedicion)
	case recepcion.Sub(expedicion) > cuatroAnyos:
		return fmt.Errorf("B4_2000103: la expedición %s es de más de 4 años antes de la recepción", f.FechaExpedicion)
	case f.FechaOperacion != "" && !fechaValida(f.FechaOperacion):
		return fmt.Errorf("fecha de operación %q: aaaa-mm-dd", f.FechaOperacion)
	case f.FechaOperacion != "" && recepcion.Sub(fecha(f.FechaOperacion)) > cuatroAnyos:
		return fmt.Errorf("B4_2000106: la operación %s es de más de 4 años antes de la recepción", f.FechaOperacion)
	case !enumerado("ClaveTipoFacturaGastosEnum", f.TipoFactura):
		return fmt.Errorf("TipoFactura %q no está en ClaveTipoFacturaGastosEnum", f.TipoFactura)
	case !enumerado("OperacionTrascendenciaTributariaGastoEnum", f.Clave):
		return fmt.Errorf("Clave %q no está en OperacionTrascendenciaTributariaGastoEnum", f.Clave)
	case !importe.MatchString(f.ImporteTotal):
		return fmt.Errorf("ImporteTotal %q no es un importe con punto y dos decimales", f.ImporteTotal)
	case f.Rectificativa == nil && centimos(f.ImporteTotal) < 0:
		return fmt.Errorf("el total %s es negativo: un abono es una rectificativa y lleva la factura que rectifica", f.ImporteTotal)
	case len(f.Lineas) == 0 || len(f.Lineas) > 100:
		return fmt.Errorf("%d líneas: de 1 a 100", len(f.Lineas))
	}
	if r := f.Rectificativa; r != nil {
		switch {
		case f.Serie == "":
			return fmt.Errorf("B4_2000016: una factura rectificativa lleva serie")
		case !enumerado("ClaveCodigoFacturaRectificativaEnum", r.Codigo):
			return fmt.Errorf("código de rectificativa %q no está en ClaveCodigoFacturaRectificativaEnum", r.Codigo)
		case r.Tipo != "I" && r.Tipo != "S":
			return fmt.Errorf("tipo de rectificativa %q: I (por diferencias) o S (por sustitución)", r.Tipo)
		case len(r.Rectificadas) == 0 || len(r.Rectificadas) > 100:
			return fmt.Errorf("%d facturas rectificadas: de 1 a 100", len(r.Rectificadas))
		}
		for i, rectificada := range r.Rectificadas {
			if err := longitud("Numero de la rectificada", rectificada.Numero, 1, 20); err != nil {
				return fmt.Errorf("rectificada %d: %w", i+1, err)
			}
			if !fechaValida(rectificada.Fecha) {
				return fmt.Errorf("rectificada %d: fecha %q, aaaa-mm-dd", i+1, rectificada.Fecha)
			}
		}
	}
	var suma int64
	for i, linea := range f.Lineas {
		for _, campo := range slices.Sorted(maps.Keys(linea)) {
			valor := linea[campo]
			if !slices.Contains(camposDeAlta, campo) {
				return fmt.Errorf("línea %d: %s no es un campo de línea admitido", i+1, campo)
			}
			if check, ok := formatoDeAlta[campo]; ok && !check(valor) {
				return fmt.Errorf("línea %d: %s %q no es válido", i+1, campo, valor)
			} else if !ok {
				if err := formato(campo, valor); err != nil {
					return fmt.Errorf("línea %d: %w", i+1, err)
				}
			}
		}
		for _, campo := range obligatorios {
			if linea[campo] == "" {
				return fmt.Errorf("línea %d: falta %s", i+1, campo)
			}
		}
		suma += centimos(linea["BaseImponible"]) + centimos(linea["CuotaIVASoportada"])
	}
	datos := f.datos()
	for i, linea := range datos.camino("RentaIVA").todos("DetalleRentaIVA") {
		if err := reglas(datos, linea); err != nil {
			return fmt.Errorf("línea %d: %w", i+1, err)
		}
	}
	if suma != centimos(f.ImporteTotal) {
		return fmt.Errorf("el total %s no es la suma de bases y cuotas de sus líneas", f.ImporteTotal)
	}
	return nil
}

func diaOpcional(iso string) string {
	if iso == "" {
		return ""
	}
	return serviceDay(iso)
}

func fecha(iso string) time.Time {
	day, _ := time.Parse(time.DateOnly, iso)
	return day
}

func fechaValida(iso string) bool {
	_, err := time.Parse(time.DateOnly, iso)
	return err == nil
}

func enumerado(enumeracion, valor string) bool {
	_, ok := descripciones()[enumeracion][valor]
	return valor != "" && ok
}

// EscribirAltaGastos es la petición de alta (A00) en el 2.1 de facturas recibidas que el LROE no tiene. Como en un
// alta todo es nuevo, cada factura lleva como cambios todos sus campos, para enseñar exactamente lo que se envía.
func EscribirAltaGastos(o Obligado, ejercicio string, facturas []FacturaRecibida) ([]byte, []GastoEscrito, error) {
	if len(facturas) == 0 || len(facturas) > 10000 {
		return nil, nil, fmt.Errorf("%d facturas: una petición lleva de 1 a 10.000", len(facturas))
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<lrpfgcfamp:LROEPF140GastosConFacturaAltaModifPeticion xmlns:lrpfgcfamp="%s%s">`, esquemas, EsquemaAltaGastosConFactura)
	header(&b, o, Gastos, Alta, ejercicio)
	b.WriteString("<Gastos>")
	vistas := map[string]bool{}
	var escritos []GastoEscrito
	for i, f := range facturas {
		if err := f.Validar(ejercicio); err != nil {
			return nil, nil, fmt.Errorf("factura %d (%s): %w", i+1, f.Numero, err)
		}
		datos := f.datos()
		clave := claveDeDatos(datos)
		if vistas[clave] {
			return nil, nil, fmt.Errorf("factura %d: %s repetida", i+1, clave)
		}
		vistas[clave] = true
		escritos = append(escritos, GastoEscrito{Clave: clave, Titulo: f.EmisorNombre + " · " + f.Numero, Cambios: diferencias(&nodo{nombre: "Gasto"}, datos)})
		escribirNodo(&b, datos)
	}
	b.WriteString("</Gastos></lrpfgcfamp:LROEPF140GastosConFacturaAltaModifPeticion>")
	return b.Bytes(), escritos, nil
}
