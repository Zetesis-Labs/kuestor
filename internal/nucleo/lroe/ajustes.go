package lroe

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Factura es la cabecera de una factura recibida anotada, para enseñarla: el emisor por su nombre y su NIF o
// documento extranjero, y las fechas en aaaa-mm-dd.
type Factura struct {
	Emisor      string `json:"emisor"`
	ID          string `json:"id"`
	Pais        string `json:"pais,opcional"`
	TipoID      string `json:"tipo_id,opcional"`
	Serie       string `json:"serie"`
	Numero      string `json:"numero"`
	Expedicion  string `json:"expedicion"`
	Operacion   string `json:"operacion"`
	Recepcion   string `json:"recepcion"`
	Tipo        string `json:"tipo"`
	Clave       string `json:"clave"`
	Descripcion string `json:"descripcion"`
	Total       string `json:"total"`
}

func diaISO(fecha string) string {
	if match := day.FindStringSubmatch(fecha); match != nil {
		return match[3] + "-" + match[2] + "-" + match[1]
	}
	return fecha
}

// Factura da la cabecera de la factura tal como está anotada.
func (g GastoRecibido) Factura() Factura {
	d := g.datos
	id := d.texto("EmisorFacturaRecibida/NIF")
	if id == "" {
		id = d.texto("EmisorFacturaRecibida/IDOtro/ID")
	}
	return Factura{Emisor: d.texto("EmisorFacturaRecibida/ApellidosNombreRazonSocial"), ID: id, Pais: d.texto("EmisorFacturaRecibida/IDOtro/CodigoPais"),
		TipoID: d.texto("EmisorFacturaRecibida/IDOtro/IDType"), Clave: d.texto("DatosFactura/Claves/IDClave/ClaveRegimenIvaOpTrascendencia"),
		Serie: d.texto("CabeceraFactura/SerieFactura"), Numero: d.texto("CabeceraFactura/NumFactura"),
		Expedicion: diaISO(d.texto("CabeceraFactura/FechaExpedicionFactura")), Recepcion: diaISO(d.texto("CabeceraFactura/FechaRecepcion")),
		Operacion: diaISO(d.texto("CabeceraFactura/FechaOperacion")),
		Tipo:      d.texto("CabeceraFactura/TipoFactura"), Descripcion: d.texto("DatosFactura/DescripcionOperacion"),
		Total: d.texto("DatosFactura/ImporteTotalFactura")}
}

// Detalles son las líneas de renta e IVA de la factura, cada una con sus campos por su nombre en el esquema.
func (g GastoRecibido) Detalles() []map[string]string {
	var detalles []map[string]string
	for _, linea := range g.datos.camino("RentaIVA").todos("DetalleRentaIVA") {
		campos := map[string]string{}
		for _, campo := range linea.hijos {
			if len(campo.hijos) == 0 {
				campos[campo.nombre] = campo.valor
			}
		}
		detalles = append(detalles, campos)
	}
	return detalles
}

// aplicar es la factura con el ajuste puesto y lo que cambia respecto de lo anotado; falla si el ajuste incumple
// las reglas de negocio o cambia algo que no es ajustable.
func (g GastoRecibido) aplicar(a AjusteGasto) (*nodo, []Cambio, error) {
	datos := copiar(g.datos)
	if err := ajustar(datos, a); err != nil {
		return nil, nil, err
	}
	cambios := diferencias(g.datos, datos)
	for _, c := range cambios {
		if !permitido(c, a) {
			return nil, nil, fmt.Errorf("%s cambiaría de %q a %q y no es un ajuste", c.Campo, c.Antes, c.Despues)
		}
	}
	return datos, cambios, nil
}

// Cambios es lo que el ajuste cambiaría de la factura tal como está anotada: nada si el LROE ya lo recoge. Falla si
// el ajuste no se podría enviar.
func (g GastoRecibido) Cambios(a AjusteGasto) ([]Cambio, error) {
	_, cambios, err := g.aplicar(a)
	return cambios, err
}

// Decidir junta lo que el titular pide para cada línea con el ajuste que ya tenía la factura. Un campo entra en el
// ajuste si cambia lo anotado o si ya estaba en él con ese valor (un ajuste aplicado se conserva); pedir lo que ya
// está anotado lo saca. Los campos del ajuste previo que no se piden se quedan, y con ellos la corrección de importes,
// que no se pide desde aquí. Las fechas opcionales siguen el mismo criterio y pueden ajustarse sin líneas.
// Falla si el resultado no se podría enviar.
func (g GastoRecibido) Decidir(previo AjusteGasto, lineas []AjusteLinea, nota string, fechas ...AjusteFechas) (AjusteGasto, error) {
	return g.DecidirConImportes(previo, lineas, nota, AjusteImportes{}, fechas...)
}

// AjusteImportes distingue los campos no enviados de los que el titular quiere quitar o cambiar.
type AjusteImportes struct {
	Correccion   *bool
	ImporteTotal *string
}

// DecidirConImportes combina los campos de línea, fechas y corrección de importes con la decisión previa.
func (g GastoRecibido) DecidirConImportes(previo AjusteGasto, lineas []AjusteLinea, nota string, importes AjusteImportes, fechas ...AjusteFechas) (AjusteGasto, error) {
	if len(fechas) > 1 {
		return AjusteGasto{}, fmt.Errorf("solo se admite una propuesta de fechas")
	}
	detalles := g.Detalles()
	antes := map[int]map[string]string{}
	for _, l := range previo.Lineas {
		antes[l.Linea] = l.Campos
	}
	pedidas := map[int]map[string]string{}
	for _, l := range lineas {
		switch {
		case l.Linea < 1 || l.Linea > len(detalles):
			return AjusteGasto{}, fmt.Errorf("línea %d: la factura tiene %d", l.Linea, len(detalles))
		case pedidas[l.Linea] != nil:
			return AjusteGasto{}, fmt.Errorf("línea %d pedida dos veces", l.Linea)
		}
		pedidas[l.Linea] = l.Campos
	}
	nuevo := AjusteGasto{Clave: g.Clave, InvertirSigno: previo.InvertirSigno, Correccion: previo.Correccion, ImporteTotal: previo.ImporteTotal,
		FechaRecepcion: previo.FechaRecepcion, FechaOperacion: previo.FechaOperacion, Nota: strings.TrimSpace(nota)}
	if importes.Correccion != nil {
		nuevo.Correccion = *importes.Correccion
	}
	if importes.ImporteTotal != nil {
		valor := *importes.ImporteTotal
		if valor != "" && !nuevo.Correccion {
			return AjusteGasto{}, fmt.Errorf("el importe total solo cambia en una corrección")
		}
		if valor != g.Factura().Total || previo.ImporteTotal == valor {
			nuevo.ImporteTotal = valor
		} else {
			nuevo.ImporteTotal = ""
		}
	}
	if !nuevo.Correccion {
		nuevo.ImporteTotal = ""
	}
	if len(fechas) == 1 {
		f, anotada := fechas[0], g.Factura()
		if f.Recepcion != "" {
			if f.Recepcion != anotada.Recepcion || previo.FechaRecepcion == f.Recepcion {
				nuevo.FechaRecepcion = f.Recepcion
			} else {
				nuevo.FechaRecepcion = ""
			}
		}
		if f.Operacion != nil {
			if *f.Operacion != anotada.Operacion || previo.FechaOperacion != nil && *previo.FechaOperacion == *f.Operacion {
				valor := *f.Operacion
				nuevo.FechaOperacion = &valor
			} else {
				nuevo.FechaOperacion = nil
			}
		}
	}
	for n := 1; n <= len(detalles); n++ {
		campos := maps.Clone(antes[n])
		if campos == nil {
			campos = map[string]string{}
		}
		for _, campo := range slices.Sorted(maps.Keys(pedidas[n])) {
			valor := pedidas[n][campo]
			if !slices.Contains(CamposAjustables, campo) && !slices.Contains(CamposCompletables, campo) && !(nuevo.Correccion && slices.Contains(CamposCorregibles, campo)) {
				return AjusteGasto{}, fmt.Errorf("línea %d: %s no es ajustable", n, campo)
			}
			if previoValor, estaba := antes[n][campo]; valor != detalles[n-1][campo] || (estaba && previoValor == valor) {
				campos[campo] = valor
			} else {
				delete(campos, campo)
			}
		}
		if importes.Correccion != nil && !nuevo.Correccion {
			for _, campo := range CamposCorregibles {
				if _, ok := campos[campo]; ok && (campo == "BaseImponible" || detalles[n-1][campo] != "") {
					delete(campos, campo)
				}
			}
		}
		if len(campos) > 0 {
			nuevo.Lineas = append(nuevo.Lineas, AjusteLinea{Linea: n, Campos: campos})
		}
	}
	if _, err := g.Cambios(nuevo); err != nil {
		return AjusteGasto{}, err
	}
	return nuevo, nil
}

// AjusteFechas propone fechas ISO: recepción vacía y operación nil conservan la decisión previa;
// operación vacía explícita quita esa fecha opcional.
type AjusteFechas struct {
	Recepcion string
	Operacion *string
}

// Opciones son los valores admitidos de un campo de línea con lista cerrada (Concepto, BienAfectoIRPFYOIVA…) con su
// descripción oficial; nil si el campo no tiene lista.
func Opciones(campo string) map[string]string {
	enumeracion, ok := valoresCampos[campo]
	if !ok {
		return nil
	}
	return maps.Clone(descripciones()[enumeracion])
}

// Lista son los códigos de una lista del LROE con su descripción oficial, por el campo de línea que la usa (Concepto,
// BienAfectoIRPFYOIVA…) o por su nombre en el esquema de Batuz, con o sin el sufijo «Enum» (TipoBien,
// ClaveTipoFacturaGastos…); nil si no existe.
func Lista(nombre string) map[string]string {
	if opciones := Opciones(nombre); opciones != nil {
		return opciones
	}
	for _, candidato := range []string{nombre, nombre + "Enum"} {
		if valores, ok := descripciones()[candidato]; ok {
			return maps.Clone(valores)
		}
	}
	return nil
}

// Listas son los nombres de las listas del esquema de Batuz, sin el sufijo «Enum» y en orden.
func Listas() []string {
	var nombres []string
	for nombre := range descripciones() {
		nombres = append(nombres, strings.TrimSuffix(nombre, "Enum"))
	}
	slices.Sort(nombres)
	return nombres
}
