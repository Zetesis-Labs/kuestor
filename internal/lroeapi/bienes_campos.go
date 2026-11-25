package lroeapi

// CampoBien describe un campo oficial del capítulo 3 para que el panel presente y revise una actuación.
type CampoBien struct {
	Nombre      string            `json:"nombre"`
	Etiqueta    string            `json:"etiqueta"`
	Tipo        string            `json:"tipo"`
	Obligatorio bool              `json:"obligatorio"`
	Opciones    map[string]string `json:"opciones,omitempty"`
	Editable    *bool             `json:"editable,omitempty"`
}

var noEditable = false

var opcionesSiNo = map[string]string{"S": "Sí", "N": "No"}
var opcionesTituloBien = map[string]string{
	"P": "Propiedad", "A": "Alquiler", "F": "Arrendamiento financiero", "O": "Otros",
}
var opcionesTipoBien = map[string]string{
	"A": "Local", "B": "Otros inmuebles", "C": "Medios de transporte", "D": "Teléfono fijo",
	"E": "Teléfono móvil", "G": "Mobiliario", "H": "Maquinaria", "I": "Equipo informático",
	"J": "Instalaciones", "K": "Inmovilizaciones intangibles", "L": "Otros inmovilizados materiales",
	"M": "Inmovilizaciones materiales en curso", "N": "Solar",
	"O": "Moldes, modelos, troqueles, matrices, útiles y herramientas",
}
var opcionesSubtipoBien = map[string]string{
	"A1": "Local de uso comercial o servicios", "A2": "Local de uso industrial",
	"B1": "Inmueble de uso comercial o servicios", "B2": "Inmueble de uso industrial",
	"H1": "Maquinaria de uso industrial", "H2": "Maquinaria de otros usos",
}
var opcionesSistemaAmortizacion = map[string]string{
	"1": "Tablas: coeficiente máximo", "2": "Libertad de amortización", "3": "Amortización conjunta",
	"4": "Amortización decreciente", "5": "Bienes usados", "6": "Por turnos", "7": "Otros",
}
var opcionesTerritorio = map[string]string{
	"1": "Araba", "2": "Bizkaia", "3": "Gipuzkoa", "4": "Navarra", "5": "Estado",
}
var opcionesVehiculo = map[string]string{"T": "Turismo", "C": "Camión", "O": "Otros"}
var opcionesMotivoBaja = map[string]string{"T": "Transmisión", "O": "Otros"}

// CamposBienes devuelve los campos de hoja admitidos por los escritores 3.x. Las opciones de referencias a un bien
// vigente se completan en la consulta del obligado; aquí no se presupone qué bienes existen.
func CamposBienes() map[string][]CampoBien {
	fijo := func(nombre, etiqueta, tipo string, requerido bool) CampoBien {
		return CampoBien{Nombre: nombre, Etiqueta: etiqueta, Tipo: tipo, Obligatorio: requerido, Editable: &noEditable}
	}
	campo := func(nombre, etiqueta, tipo string, requerido bool) CampoBien {
		return CampoBien{Nombre: nombre, Etiqueta: etiqueta, Tipo: tipo, Obligatorio: requerido}
	}
	opcion := func(nombre, etiqueta string, requerido bool, opciones map[string]string) CampoBien {
		return CampoBien{Nombre: nombre, Etiqueta: etiqueta, Tipo: "opcion", Obligatorio: requerido, Opciones: opciones}
	}
	baseAmortizacion := func() []CampoBien {
		return []CampoBien{
			campo("PorcentajeAfectacion", "Porcentaje de afectación", "porcentaje", false),
			campo("PorcentajeAfectacionIVAeIRPF/PorcentajeAfectacionIVA", "Porcentaje de afectación en IVA", "porcentaje", false),
			campo("PorcentajeAfectacionIVAeIRPF/PorcentajeAfectacionIRPF", "Porcentaje de afectación en IRPF", "porcentaje", false),
			campo("ValorAmortizableInicial", "Valor amortizable inicial", "importe", false),
			opcion("SistemaAmortizacion", "Sistema de amortización", false, opcionesSistemaAmortizacion),
			campo("AmortizacionAcumulada31DiciEjercicioAnt", "Amortización acumulada a 31 de diciembre del ejercicio anterior", "importe", false),
		}
	}
	alta := []CampoBien{
		fijo("ReferenciaBien", "Referencia del bien", "texto", true),
		opcion("MarcaBienInversionEfectosIVA", "Bien de inversión a efectos del IVA", false, opcionesSiNo),
		campo("FechaOperacion", "Fecha de operación", "fecha", true),
		campo("FechaInicioUtilizacion", "Fecha de inicio de utilización", "fecha", false),
		opcion("Titulo", "Título de posesión", true, opcionesTituloBien),
		opcion("TipoBien", "Tipo de bien", true, opcionesTipoBien),
		opcion("SubTipoBien", "Subtipo de bien", false, opcionesSubtipoBien),
		campo("DatosBien/Inmueble/Direccion/CodigoPais", "Inmueble: país", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Siglas", "Inmueble: tipo de vía", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Via", "Inmueble: vía", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Numero", "Inmueble: número", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Letra", "Inmueble: letra", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Piso", "Inmueble: piso", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Mano", "Inmueble: mano", "texto", false),
		campo("DatosBien/Inmueble/Direccion/Municipio", "Inmueble: municipio", "texto", false),
		campo("DatosBien/Inmueble/Direccion/CodigoPostal", "Inmueble: código postal", "texto", false),
		campo("DatosBien/Inmueble/Direccion/CodigoProvincia", "Inmueble: código de provincia", "texto", false),
		opcion("DatosBien/Inmueble/MarcaReferenciaCatastralInexistente", "Inmueble: sin referencia catastral", false, opcionesSiNo),
		campo("DatosBien/Inmueble/ReferenciaCatastral", "Inmueble: referencia catastral", "texto", false),
		campo("DatosBien/Inmueble/ImporteValorSuelo", "Inmueble: valor del suelo", "importe", false),
		campo("DatosBien/Inmueble/ImporteValorConstruccion", "Inmueble: valor de la construcción", "importe", false),
		opcion("DatosBien/Vehiculo/TipoVehiculo", "Vehículo: tipo", false, opcionesVehiculo),
		campo("DatosBien/Vehiculo/Matricula", "Vehículo: matrícula", "texto", false),
		campo("DatosBien/Telefono/NumeroTelefono", "Teléfono: número", "texto", false),
		campo("DatosBien/Otro/DescripcionAdicional", "Otro bien: descripción", "texto", false),
		opcion("TerritorioAltaActividad", "Territorio de alta de la actividad", false, opcionesTerritorio),
		campo("Epigrafe", "Epígrafe de la actividad", "texto", true),
	}
	alta = append(alta, baseAmortizacion()...)
	mejora := []CampoBien{
		fijo("ReferenciaBien", "Referencia de la mejora", "texto", true),
		fijo("ReferenciaBienOriginal", "Referencia del bien original", "opcion", true),
		campo("FechaOperacion", "Fecha de operación", "fecha", true),
		campo("FechaInicioUtilizacion", "Fecha de inicio de utilización", "fecha", false),
		opcion("Titulo", "Título de posesión", true, opcionesTituloBien),
	}
	mejora = append(mejora, baseAmortizacion()...)
	baja := []CampoBien{
		fijo("ReferenciaBien", "Referencia del bien", "opcion", true),
		campo("FechaOperacion", "Fecha de la baja", "fecha", true),
		opcion("Motivo", "Motivo de la baja", true, opcionesMotivoBaja),
		campo("DescripcionMotivoBaja", "Descripción de otro motivo", "texto", false),
		campo("IdentiFacturaJustificante", "Identificador de factura o justificante", "texto", false),
		campo("IDFacturaJustificante/IDJustificante", "Identificador del justificante", "texto", false),
		campo("IDFacturaJustificante/IDFactura/SerieFactura", "Factura justificante: serie", "texto", false),
		campo("IDFacturaJustificante/IDFactura/NumFactura", "Factura justificante: número", "texto", false),
		campo("IDFacturaJustificante/IDFactura/FechaExpedicionFactura", "Factura justificante: fecha de expedición", "fecha", false),
		campo("Renta/Ganancia/GananciaTransmision", "Ganancia de la transmisión", "importe", false),
		campo("Renta/Ganancia/GananciaExentaReinversion", "Ganancia exenta por reinversión", "importe", false),
		campo("Renta/Perdida", "Pérdida de la transmisión", "importe", false),
		campo("IVA/ProrrataAnoInicio", "Prorrata del año de inicio (%)", "texto", false),
		campo("IVA/RegularizacionTransmisionOtros", "Regularización de IVA por transmisión u otros", "importe", false),
	}
	regularizacion := []CampoBien{
		fijo("ReferenciaBien", "Referencia del bien", "opcion", true),
		campo("ProrrataAnoInicio", "Prorrata del año de inicio (%)", "texto", true),
		campo("ProrrataAnualDefinitiva", "Prorrata anual definitiva (%)", "texto", true),
		campo("RegularizacionAnualDeduccion", "Regularización anual de la deducción", "importe", true),
	}
	return map[string][]CampoBien{"3.1": alta, "3.2": mejora, "3.3": baja, "3.4": regularizacion}
}
