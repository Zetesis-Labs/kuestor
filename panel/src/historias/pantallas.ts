export type Paso =
  | {
      rol: "tab" | "button" | "link" | "radio" | "checkbox"
      nombre: string
      parcial?: boolean
      n?: number
    }
  | { texto: string; parcial?: boolean; n?: number }
  | { escribir: string; etiqueta: string }
  | { elegir: string; etiqueta: string }

export type PantallaDelPanel = {
  ruta: string
  consulta?: string
  pasos?: Paso[]
}

function conElemento(ruta: string, elemento: string) {
  return `${ruta}/${encodeURIComponent(elemento)}`
}

function pantalla(ruta: string, ...pasos: Paso[]): PantallaDelPanel {
  return pasos.length ? { ruta, pasos } : { ruta }
}

const pestana = (nombre: string): Paso => ({ rol: "tab", nombre })
const boton = (nombre: string): Paso => ({ rol: "button", nombre })
const botonQueEmpieza = (nombre: string, n = 0): Paso => ({
  rol: "button",
  nombre,
  parcial: true,
  n,
})
const pestanaQueEmpieza = (nombre: string): Paso => ({
  rol: "tab",
  nombre,
  parcial: true,
})
const texto = (contenido: string): Paso => ({ texto: contenido })
const textoQueEmpieza = (contenido: string, n = 0): Paso => ({
  texto: contenido,
  parcial: true,
  n,
})
const escribir = (etiqueta: string, valor: string): Paso => ({
  escribir: valor,
  etiqueta,
})

const elegir = (etiqueta: string, opcion: string): Paso => ({
  elegir: opcion,
  etiqueta,
})

const EMITIDA = "ingreso||F00000003|F2026|009||2026-06-28"
const RECIBIDA = "gasto|B00000014|||INF-2026-0311||2026-04-09"
const SIN_FACTURA = "gasto||||||2026-09-30"
const BIEN = "bien|||||PORTATIL26|2026-04-09"
const CON_PDF = "gasto|B00000015|||P-26-0231||2026-11-04"
const AUSENTE = "gasto|B00000099|||NO-CONSTA||2026-01-01"
const IVA_1T = "303|2026|1T"
const IVA_2T = "303|2026|2T"
const IVA_3T = "303|2026|3T"
const IVA_ANUAL = "390|2026|ANUAL"

const libro = (seccion: string) => `#/2026/libro/${seccion}`
const impuestos = (seccion: string) => `#/2026/declaraciones/${seccion}`
const expediente = (clave: string) =>
  conElemento(impuestos("expedientes"), clave)
const anotacion = (clave: string) => conElemento(libro("lroe"), clave)

export const PANTALLAS = {
  inicio: pantalla("#/2026/inicio"),
  inicioDetalleDeTrimestre: pantalla("#/2026/inicio", texto("Detalle")),
  inicioIvaEnCifras: pantalla(
    "#/2026/inicio",
    texto("El IVA en cifras: gráficos y comparación entre ejercicios")
  ),
  inicioCalendario: pantalla(
    "#/2026/inicio",
    boton("Todos los vencimientos del calendario")
  ),
  inicioAntecedentes: pantalla(
    "#/2026/inicio",
    texto("Última actualización y antecedentes del archivo")
  ),
  ejercicioCerrado: pantalla("#/2025/inicio"),
  buscador: pantalla("#/2026/inicio", botonQueEmpieza("Buscar")),
  buscadorConResultados: pantalla(
    "#/2026/inicio",
    botonQueEmpieza("Buscar"),
    escribir("Buscar", "cooperativa")
  ),
  buscadorSinResultados: pantalla(
    "#/2026/inicio",
    botonQueEmpieza("Buscar"),
    escribir("Buscar", "zzzz")
  ),

  anotaciones: pantalla(libro("lroe")),
  anotacionesFiltradas: pantalla(
    libro("lroe"),
    escribir("Número, contraparte, concepto o estado", "talleres")
  ),
  anotacionQueNoConsta: pantalla(anotacion(AUSENTE)),
  fichaDeFacturaEmitida: pantalla(anotacion(EMITIDA)),
  fichaDatosDeOrigen: pantalla(anotacion(EMITIDA), pestana("Datos de origen")),
  fichaExportacion: pantalla(anotacion(EMITIDA), pestana("Exportación LROE")),
  fichaRevision: pantalla(anotacion(EMITIDA), pestana("Revisión")),
  fichaRevisionConNota: pantalla(
    anotacion(EMITIDA),
    pestana("Revisión"),
    boton("Pendiente")
  ),
  fichaDeFacturaRecibida: pantalla(anotacion(RECIBIDA)),
  fichaConPdf: pantalla(anotacion(CON_PDF)),
  fichaElPdfDeLaFactura: pantalla(anotacion(CON_PDF), pestana("Factura")),
  fichaDeGastoSinFactura: pantalla(anotacion(SIN_FACTURA)),
  fichaDeBien: pantalla(anotacion(BIEN)),
  resumenPorMes: pantalla(libro("trimestres")),
  clientesYProveedores: pantalla(libro("resumen")),
  anadirFacturas: pantalla(libro("recibidas")),
  anadirFacturaPreparada: pantalla(libro("recibidas"), texto("G/26/11")),
  anadirFacturaEnviada: pantalla(libro("recibidas"), texto("P-26-0231")),
  anadirFacturaRetirada: pantalla(libro("recibidas"), texto("T26110418")),
  fichaConHistorialDeEnvios: pantalla(
    anotacion("gasto|B00000016|||PM-2026-01||2026-01-12"),
    boton("Consultar historial de la factura")
  ),
  corregirFacturas: pantalla(libro("ajustes")),
  corregirFacturasPendientes: pantalla(libro("ajustes"), {
    rol: "radio",
    nombre: "Pendientes",
    parcial: true,
  }),
  corregirUnaFactura: pantalla(
    libro("ajustes"),
    textoQueEmpieza("PM-2026-05", 1)
  ),
  corregirLoteDeAnulaciones: pantalla(
    libro("ajustes"),
    elegir("Operación del lote", "Anular anotaciones 2.1")
  ),
  gastosSinFactura: pantalla(libro("sin-factura")),
  gastoSinFacturaAbierto: pantalla(
    libro("sin-factura"),
    textoQueEmpieza("31/10/2026")
  ),
  anadirGastoSinFactura: pantalla(
    libro("sin-factura"),
    boton("Añadir gasto sin factura")
  ),
  bienes: pantalla(libro("bienes")),
  bienesMejoras: pantalla(libro("bienes"), boton("Subcapítulo 3.2")),
  bienAbierto: pantalla(libro("bienes"), texto("MONITOR-26")),
  prepararAltaDeBien: pantalla(
    libro("bienes"),
    botonQueEmpieza("Preparar alta del")
  ),
  envios: pantalla(libro("envios")),
  envioVerificado: pantalla(libro("envios"), texto("bien-monitor")),
  envioDeAnulacion: pantalla(libro("envios"), texto("anulacion-programas")),
  envioDeLote: pantalla(libro("envios"), texto("lote-programas")),
  envioDeModificacion: pantalla(libro("envios"), texto("ajuste-programas")),
  envioDeGastoSinFactura: pantalla(
    libro("envios"),
    textoQueEmpieza("sin-factura-")
  ),
  envioRetirado: pantalla(libro("envios"), textoQueEmpieza("recibida-", 0)),
  envioRechazadoEnPruebas: pantalla(
    libro("envios"),
    textoQueEmpieza("recibida-", 1)
  ),
  envioPreparado: pantalla(libro("envios"), textoQueEmpieza("recibida-", 2)),
  envioEnsayado: pantalla(libro("envios"), textoQueEmpieza("recibida-", 3)),
  envioProbarEnPruebas: pantalla(libro("envios"), {
    rol: "button",
    nombre: "Probar en pruebas",
    n: 4,
  }),
  envioAlLroeReal: pantalla(libro("envios"), {
    rol: "button",
    nombre: "Enviar al LROE real",
    n: 2,
  }),
  libroDeUnEjercicioCerrado: pantalla("#/2025/libro/trimestres"),

  iva: pantalla(impuestos("iva")),
  ivaTrimestreEnfocado: pantalla(conElemento(impuestos("iva"), IVA_3T)),
  ivaCasillaACasilla: pantalla(
    impuestos("iva"),
    textoQueEmpieza("Detalle: casillas, avisos y registros")
  ),
  ivaComoSeCalcula: pantalla(impuestos("iva"), texto("Cómo se calcula")),
  ivaBorradorOficial: pantalla(
    impuestos("iva"),
    textoQueEmpieza("Borrador oficial de IVA")
  ),
  ivaBorradorPendiente: pantalla(
    impuestos("iva"),
    textoQueEmpieza("Borrador oficial de IVA"),
    elegir("Período del borrador oficial de IVA", "303 · 2T · 2026")
  ),
  ivaBorradorRecogido: pantalla(
    impuestos("iva"),
    textoQueEmpieza("Borrador oficial de IVA"),
    elegir("Período del borrador oficial de IVA", "303 · 3T · 2026")
  ),
  ivaDeUnEjercicioCerrado: pantalla("#/2025/declaraciones/iva"),
  intracomunitarias: pantalla(impuestos("349")),
  intracomunitariasConOperaciones: pantalla(
    conElemento(impuestos("349"), "349|2026|10")
  ),
  intracomunitariasModalidad: pantalla(
    conElemento(impuestos("349"), "349|2026|10"),
    textoQueEmpieza("Modalidad de la declaración")
  ),
  intracomunitariasAdicionales: pantalla(
    conElemento(impuestos("349"), "349|2026|10"),
    texto("Operaciones adicionales y rectificaciones")
  ),
  expedientes: pantalla(impuestos("expedientes")),
  expedientesConCifras: pantalla(
    impuestos("expedientes"),
    boton("Ver cifras y detalle")
  ),
  expedientesCriterio: pantalla(
    impuestos("expedientes"),
    texto("Cómo se deduce el estado de cada declaración")
  ),
  expedientesDeUnEjercicioCerrado: pantalla("#/2025/declaraciones/expedientes"),
  expedienteVerificado: pantalla(expediente(IVA_1T)),
  expedienteVerificadoLoPresentado: pantalla(
    expediente(IVA_1T),
    pestana("Lo presentado")
  ),
  expedienteVerificadoHistorial: pantalla(
    expediente(IVA_1T),
    pestana("Historial")
  ),
  expedientePendienteDeContraste: pantalla(
    expediente(IVA_2T),
    pestana("Lo presentado")
  ),
  expedientePreparado: pantalla(expediente(IVA_3T)),
  expedienteCalculo: pantalla(expediente(IVA_3T), pestana("Cálculo")),
  expedienteLoPresentado: pantalla(
    expediente(IVA_3T),
    pestana("Lo presentado")
  ),
  expedienteDatosDeLosFicheros: pantalla(
    expediente(IVA_3T),
    pestana("Lo presentado"),
    textoQueEmpieza("Datos para generar los ficheros del")
  ),
  expedienteHistorial: pantalla(expediente(IVA_3T), pestana("Historial")),
  expedienteCerrar: pantalla(expediente(IVA_3T), boton("Cerrar")),
  expedienteEnCurso: pantalla(expediente(IVA_ANUAL)),
  expedienteCerrado: pantalla(expediente("349|2026|3T")),
  expedienteReabrir: pantalla(expediente("349|2026|3T"), boton("Reabrir")),
  expedienteFueraDeLaAgenda: pantalla(expediente("303|2024|1T")),
  expedienteDeIntracomunitarias: pantalla(expediente("349|2026|10")),

  pendientesDeRevisar: pantalla("#/2026/discrepancias/cola"),
  revisionDecision: pantalla(
    "#/2026/discrepancias/cola",
    botonQueEmpieza("Lo doy por bueno")
  ),
  revisionCompleta: pantalla(
    "#/2026/discrepancias/cola",
    boton("Ver todo: filtros, lo ya revisado y acciones en bloque")
  ),
  cambiosAlActualizar: pantalla("#/2026/discrepancias/importacion"),
  cambiosExportaciones: pantalla(
    "#/2026/discrepancias/importacion",
    pestana("Exportaciones")
  ),

  declaracionesYJustificantes: pantalla("#/2026/archivo/declaraciones"),
  archivoDeDocumentos: pantalla("#/2026/archivo/nas"),
  datosYFuentes: pantalla("#/2026/archivo/datos"),
  datosFuentesRegistradas: pantalla(
    "#/2026/archivo/datos",
    pestanaQueEmpieza("Fuentes registradas")
  ),
  anadirDocumento: pantalla("#/2026/archivo/subir"),

  perfil: pantalla("#/2026/configuracion/perfil"),
  perfilObligaciones: pantalla(
    "#/2026/configuracion/perfil",
    pestana("Obligaciones")
  ),
  perfilCalendarios: pantalla(
    "#/2026/configuracion/perfil",
    pestana("Calendarios")
  ),
  conexiones: pantalla("#/2026/configuracion/conexiones"),
  conexionesCambiarCertificado: pantalla(
    "#/2026/configuracion/conexiones",
    boton("Cambiar certificado")
  ),
  antecedentes: pantalla("#/2026/configuracion/antecedentes"),
  antecedentesPeriodos: pantalla("#/2026/configuracion/antecedentes/periodos"),
  antecedentesConfirmaciones: pantalla(
    "#/2026/configuracion/antecedentes/confirmaciones"
  ),
} satisfies Record<string, PantallaDelPanel>
