export type Paso =
  | {
      rol: "tab" | "button" | "link" | "combobox" | "option" | "checkbox"
      nombre: string
      parcial?: boolean
      n?: number
    }
  | { texto: string; parcial?: boolean; n?: number }
  | { escribir: string; etiqueta: string }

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

const EMITIDA = "ingreso||F00000003|F2026|009||2026-06-28"
const RECIBIDA = "gasto|B00000014|||INF-2026-0311||2026-04-09"
const SIN_FACTURA = "gasto||||||2026-09-30"
const BIEN = "bien|||||PORTATIL-2026|2026-04-09"
const AUSENTE = "gasto|B00000099|||NO-CONSTA||2026-01-01"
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
  fichaDeGastoSinFactura: pantalla(anotacion(SIN_FACTURA)),
  fichaDeBien: pantalla(anotacion(BIEN)),
  resumenPorMes: pantalla(libro("trimestres")),
  clientesYProveedores: pantalla(libro("resumen")),
  anadirFacturas: pantalla(libro("recibidas")),
  envios: pantalla(libro("envios")),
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
  expedienteCerrado: pantalla(expediente(IVA_3T)),
  expedienteReabrir: pantalla(expediente(IVA_3T), boton("Reabrir")),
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
  expedienteEnCurso: pantalla(expediente(IVA_ANUAL)),
  expedienteEnCursoCerrar: pantalla(expediente(IVA_ANUAL), boton("Cerrar")),
  expedienteDelResumenAnual: pantalla(
    conElemento("#/2025/declaraciones/expedientes", "390|2025|ANUAL")
  ),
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
  antecedentes: pantalla("#/2026/configuracion/antecedentes"),
  antecedentesPeriodos: pantalla("#/2026/configuracion/antecedentes/periodos"),
  antecedentesConfirmaciones: pantalla(
    "#/2026/configuracion/antecedentes/confirmaciones"
  ),
} satisfies Record<string, PantallaDelPanel>
