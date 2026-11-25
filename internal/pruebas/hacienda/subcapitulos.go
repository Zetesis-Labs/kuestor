package hacienda

import (
	"errors"
	"strings"
)

type subcapitulo struct {
	codigo, capitulo    string
	coleccion, elemento string
	datos               string
	consulta            string
	esquemaConsulta     string
	escritura           string
	global              bool
	deAlta, deAnulacion func(registro *nodo) (string, *nodo, error)
}

const esquemas = "https://www.batuz.eus/fitxategiak/batuz/LROE/esquemas/"

var tabla = map[string]*subcapitulo{
	"1.1": {codigo: "1.1", capitulo: "1", coleccion: "Ingresos", elemento: "Ingreso",
		consulta: "LROEPF140IngresosConFacturaConSGConsultaRespuesta", esquemaConsulta: "LROE_PF_140_1_1_Ingresos_ConfacturaConSG_ConsultaRespuesta_V1_0_1.xsd"},
	"1.2": {codigo: "1.2", capitulo: "1", coleccion: "Ingresos", elemento: "Ingreso", datos: "DatosIngreso",
		consulta: "LROEPF140IngresosConFacturaSinSGConsultaRespuesta", esquemaConsulta: "LROE_PF_140_1_2_Ingresos_ConfacturaSinSG_ConsultaRespuesta_V1_0_1.xsd"},
	"2.1": {codigo: "2.1", capitulo: "2", coleccion: "Gastos", elemento: "Gasto", datos: "DatosGasto",
		consulta: "LROEPF140GastosConFacturaConsultaRespuesta", esquemaConsulta: "LROE_PF_140_2_1_Gastos_Confactura_ConsultaRespuesta_V1_0_0.xsd",
		escritura: "LROEPF140GastosConFactura", deAlta: identidad21(false), deAnulacion: identidad21(true)},
	"2.2": {codigo: "2.2", capitulo: "2", coleccion: "Gastos", elemento: "Gasto", datos: "DatosGasto",
		consulta: "LROEPF140GastosSinFacturaConsultaRespuesta", esquemaConsulta: "LROE_PF_140_2_2_Gastos_Sinfactura_ConsultaRespuesta_V1_0_0.xsd",
		escritura: "LROEPF140GastosSinFactura", deAlta: identidad22(false), deAnulacion: identidad22(true)},
	"3.1": bien("3.1", "BienesAlta", "BienAlta", "DatosBienAlta", "LROEPF140BienesAltaConsultaRespuesta", "LROE_PF_140_3_1_Bienes_Alta_ConsultaRespuesta_V1_0_0.xsd"),
	"3.2": bien("3.2", "BienesMejora", "BienMejora", "DatosBienMejora", "LROEPF140BienesMejoraConsultaRespuesta", "LROE_PF_140_3_2_Bienes_Mejora_ConsultaRespuesta_V1_0_0.xsd"),
	"3.3": bien("3.3", "BienesBaja", "BienBaja", "DatosBienBaja", "LROEPF140BienesBajaConsultaRespuesta", "LROE_PF_140_3_3_Bienes_Baja_ConsultaRespuesta_V1_0_0.xsd"),
	"3.4": bien("3.4", "BienesRegularizacionAnual", "BienRegularizacionAnual", "DatosBienRegularizacionAnual", "LROEPF140BienesRegularizacionConsultaRespuesta", "LROE_PF_140_3_4_Bienes_Regularizacion_ConsultaRespuesta_V1_0_0.xsd"),
}

func bien(codigo, coleccion, elemento, datos, consulta, esquema string) *subcapitulo {
	return &subcapitulo{codigo: codigo, capitulo: "3", coleccion: coleccion, elemento: elemento, datos: datos, consulta: consulta, esquemaConsulta: esquema,
		escritura: "LROEPF140Bienes", global: codigo == "3.1", deAlta: identidadBien(false), deAnulacion: identidadBien(true)}
}

func (s *subcapitulo) escribible() bool { return s.deAlta != nil }

func (s *subcapitulo) raizAcuse(anulacion bool) string {
	if s.capitulo == "3" {
		if anulacion {
			return "LROEPF140BienesAnulacionRespuesta"
		}
		return "LROEPF140BienesAltaModifRespuesta"
	}
	if anulacion {
		return s.escritura + "AnulacionRespuesta"
	}
	return s.escritura + "AltaModifRespuesta"
}

func identidad21(anulacion bool) func(*nodo) (string, *nodo, error) {
	return func(registro *nodo) (string, *nodo, error) {
		cabecera, emisor := registro.hijo("CabeceraFactura"), registro.hijo("EmisorFacturaRecibida")
		if anulacion {
			cabecera = registro.hijo("IDGasto")
			emisor = cabecera.hijo("EmisorFacturaRecibida")
		}
		numero, fecha := cabecera.valor("NumFactura"), cabecera.valor("FechaExpedicionFactura")
		identificador := emisor.valor("NIF")
		if identificador == "" {
			identificador = emisor.valor("IDOtro/ID")
		}
		if numero == "" || fecha == "" || identificador == "" {
			return "", nil, errors.New("factura sin identidad: emisor, número y fecha de expedición")
		}
		quien := rama("EmisorFacturaRecibida", emisor.hijo("NIF"), emisor.hijo("IDOtro"))
		id := rama("IDGasto", hojaOpcional("SerieFactura", cabecera.valor("SerieFactura")), hoja("NumFactura", numero), hoja("FechaExpedicionFactura", fecha), quien)
		return strings.Join([]string{identificador, cabecera.valor("SerieFactura"), numero, fecha}, "|"), id, nil
	}
}

func identidad22(anulacion bool) func(*nodo) (string, *nodo, error) {
	return func(registro *nodo) (string, *nodo, error) {
		fuente, fecha := registro.hijo("Renta"), registro.valor("FechaOperacion")
		if anulacion {
			fuente = registro.hijo("IDGasto")
			fecha = fuente.valor("FechaOperacion")
		}
		epigrafe, concepto, linea := fuente.valor("Epigrafe"), fuente.valor("Concepto"), fuente.valor("Linea")
		if fecha == "" || epigrafe == "" || concepto == "" || linea == "" {
			return "", nil, errors.New("gasto sin identidad: fecha, epígrafe, concepto y línea")
		}
		id := rama("IDGasto", hoja("FechaOperacion", fecha), hoja("Epigrafe", epigrafe), hoja("Concepto", concepto), hoja("Linea", linea))
		return strings.Join([]string{fecha, epigrafe, concepto, linea}, "|"), id, nil
	}
}

func identidadBien(anulacion bool) func(*nodo) (string, *nodo, error) {
	return func(registro *nodo) (string, *nodo, error) {
		referencia := registro.valor("ReferenciaBien")
		if anulacion {
			referencia = registro.valor("IDBien/ReferenciaBien")
		}
		if referencia == "" {
			return "", nil, errors.New("bien sin referencia")
		}
		return referencia, rama("IDBien", hoja("ReferenciaBien", referencia)), nil
	}
}
