import { SIN_SESION, postForm, postJson } from "./api.ts"

export type ClaveDeclaracion = {
  nif: string
  modelo: string
  ejercicio: number
  periodo: string
}

export type DocumentoDeclaracion = {
  ruta: string
  sha256: string
  clase: string
  observado?: {
    fecha_presentacion: string
    bloqueos: string[]
    nif: string
    modelo: string
    ejercicio: number
    periodo: string
    registro: string
    cifras: Record<string, string>
  }
}

export type Instantanea = {
  cifras: Record<string, string>
  fuentes: DocumentoDeclaracion[]
  calculo_original: unknown
  advertencias: string[]
  incompleta: boolean
}

export type VersionPreparacion = {
  id: string
  sha256: string
  clave: ClaveDeclaracion
  momento: string
  actor: string
  instantanea: Instantanea
  corrige_version_id?: string
  requiere_resolucion: boolean
}

export type DocumentoExpediente = {
  id: string
  version_id: string
  nombre: string
  url: string
  documento: DocumentoDeclaracion
}

export type HechoDeclaracion = {
  id: string
  tipo: string
  version_id: string
  momento: string
  actor: string
  documento?: DocumentoDeclaracion
  declaracion?: DocumentoDeclaracion
  justificante?: DocumentoDeclaracion
  pago?: PagoDeclaracion
  resolucion?: ResolucionDeclaracion
  contraste?: ContrasteDeclaracion
}

export type PagoDeclaracion = {
  estado: "pendiente" | "pagado" | "no_procede"
  importe?: string
  fecha?: string
  referencia?: string
}

export type ResolucionDeclaracion = {
  resultado: "aceptada" | "rechazada"
  documento: DocumentoDeclaracion
}

export type ContrasteDeclaracion = {
  verificado: boolean
  pendientes: string[]
}

export type EstadoDeclaracion = {
  estado: "preparado" | "en_preparacion" | "verificado" | "presentado_pendiente"
  pago: PagoDeclaracion
  contraste?: ContrasteDeclaracion
  actual_difiere: boolean
  efectiva: boolean
  documento_preparado?: DocumentoDeclaracion
  presentacion?: HechoDeclaracion
  ultimo_intento?: HechoDeclaracion
  resolucion?: ResolucionDeclaracion
}

export type VersionExpediente = {
  version: VersionPreparacion
  estado: EstadoDeclaracion
  hechos: HechoDeclaracion[]
  documentos: DocumentoExpediente[]
}

export type DetalleDeclaracion = {
  clave: ClaveDeclaracion
  actual: Instantanea | null
  huella_actual: string
  problema_actual?: string
  versiones: VersionExpediente[]
  vigente_id?: string
}

export type IdentidadExpediente = Pick<
  ClaveDeclaracion,
  "modelo" | "ejercicio" | "periodo"
>

export async function cargarDetalleDeclaracion(clave: IdentidadExpediente) {
  const parametros = new URLSearchParams({
    modelo: clave.modelo,
    ejercicio: String(clave.ejercicio),
    periodo: clave.periodo,
  })
  const respuesta = await fetch(`/archivo/expedientes/detalle?${parametros}`)
  if (respuesta.status === 401) window.dispatchEvent(new Event(SIN_SESION))
  if (!respuesta.ok)
    throw new Error(
      (await respuesta.text()).trim() || `HTTP ${respuesta.status}`
    )
  return (await respuesta.json()) as DetalleDeclaracion
}

export function prepararDeclaracion(
  clave: IdentidadExpediente,
  huellaActual: string,
  corrigeVersionID = "",
  requiereResolucion = false
) {
  return postJson<DetalleDeclaracion>("expedientes/preparar", {
    ...clave,
    huella_actual: huellaActual,
    ...(corrigeVersionID ? { corrige_version_id: corrigeVersionID } : {}),
    ...(requiereResolucion ? { requiere_resolucion: true } : {}),
  })
}

export function aportarDocumento(
  clave: IdentidadExpediente,
  versionID: string,
  clase: "preparado" | "declaracion" | "justificante" | "pago" | "resolucion",
  fichero: File
) {
  const formulario = new FormData()
  formulario.set("modelo", clave.modelo)
  formulario.set("ejercicio", String(clave.ejercicio))
  formulario.set("periodo", clave.periodo)
  formulario.set("version_id", versionID)
  formulario.set("clase", clase)
  formulario.set("fichero", fichero)
  return postForm<DetalleDeclaracion>("expedientes/documento", formulario)
}
