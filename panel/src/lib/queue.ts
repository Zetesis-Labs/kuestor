import type { Page } from "@/components/archive"

import { matches } from "./text.ts"
import type { Severity } from "./vat.ts"

export type TreatmentState = "corregir" | "pendiente" | "aceptada"

// QueueObject es el tipo de elemento de la cola; «discrepancia» solo aparece en tratamientos ya resueltos de cuando
// se comparaba Holded con el LROE.
export type QueueObject =
  | "aviso"
  | "justificante"
  | "numero"
  | "factura"
  | "anotacion"
  | "falta"
  | "presentacion"
  | "discrepancia"

export type Treatment = {
  objeto: QueueObject
  clave: string
  estado: TreatmentState
  nota: string
  huella: string
  actualizado_el: string
  historial: { estado: TreatmentState; nota: string; fecha: string }[]
}

export type QueueItem = {
  objeto: QueueObject
  clave: string
  gravedad: Severity
  grupo_comparacion?: string
  impacto?: "desglose" | "sin_determinar" | "liquidacion"
  ejercicio: number
  periodo: string
  modelo: string
  casilla?: string
  titulo: string
  detalle: string
  fecha: string
  estado: string
  diferencias?: string[]
  indicios?: string[]
  desde: string
  huella: string
  tratamiento: Treatment | null
  desfasado: boolean
}

// PeriodoRevision es lo que el servidor resume de los avisos del cálculo de un expediente: el panel no decide qué
// aviso pide decisión. El periodo del 390 es ANUAL.
export type PeriodoRevision = {
  modelo: string
  ejercicio: number
  periodo: string
  pendientes: number
  altas: number
  medias: number
  aceptados: number
  cubiertos: number
  cerrado: boolean
  primero: string
}

export type WorkQueue = {
  criterio: string
  resumen: {
    sin_tratar: number
    corregir: number
    pendiente: number
    aceptada: number
    desfasadas: number
    cubiertos_por_cierre: number
  }
  elementos: QueueItem[]
  resueltas: Treatment[]
  periodos?: PeriodoRevision[]
}

// sinResumenPorPeriodo dice si el servidor en marcha es anterior al resumen por periodo: el panel no debe tomar su
// ausencia por cero pendientes.
export function sinResumenPorPeriodo(queue: WorkQueue) {
  return !Array.isArray(queue.periodos)
}

export function periodoDeRevision(
  periodos: PeriodoRevision[] | undefined,
  modelo: string,
  ejercicio: number,
  periodo: string
) {
  return periodos?.find(
    (item) =>
      item.modelo === modelo &&
      item.ejercicio === ejercicio &&
      item.periodo === periodo
  )
}

export type TreatmentView = TreatmentState | "sin_tratar" | "desfasada"

export type QueueFilter = {
  treatment: TreatmentView | "abiertas" | "todos"
  objeto: QueueObject | "todos"
  year: number | "todos"
  query: string
}

export const TREATMENT_LABELS: Record<TreatmentView, string> = {
  sin_tratar: "Sin tratar",
  corregir: "Corregir",
  pendiente: "Pendiente",
  aceptada: "Aceptada",
  desfasada: "Desfasada",
}

export const OBJECT_FILTERS: { value: QueueObject; label: string }[] = [
  { value: "aviso", label: "Avisos" },
  { value: "justificante", label: "Sin PDF" },
  { value: "numero", label: "Número repetido" },
  { value: "factura", label: "Factura sin anotar" },
  { value: "anotacion", label: "Anotaciones" },
  { value: "falta", label: "Faltan" },
  { value: "presentacion", label: "Presentaciones" },
]

export const TREATMENT_HELP: Record<TreatmentState, string> = {
  corregir: "Hay que arreglarlo en el LROE o en el archivo",
  pendiente: "Revisar o esperar",
  aceptada: "Se asume y no se tocará",
}

export function treatmentOf(item: QueueItem): TreatmentView {
  if (!item.tratamiento) return "sin_tratar"
  if (item.desfasado) return "desfasada"
  return item.tratamiento.estado
}

export function isOpen(item: QueueItem) {
  const state = treatmentOf(item)
  return state !== "aceptada"
}

export function filterQueue(items: QueueItem[], filter: QueueFilter) {
  return items.filter((item) => {
    const state = treatmentOf(item)
    const byTreatment =
      filter.treatment === "todos" ||
      (filter.treatment === "abiertas"
        ? isOpen(item)
        : state === filter.treatment)
    return (
      byTreatment &&
      (filter.objeto === "todos" || item.objeto === filter.objeto) &&
      (filter.year === "todos" || item.ejercicio === filter.year) &&
      matches(filter.query, [
        item.titulo,
        item.detalle,
        item.clave,
        item.tratamiento?.nota,
      ])
    )
  })
}

export type CodigoDeCola = { codigo: string; recuento: number }

export type FiltroDeCola = {
  codigo?: string
  ejercicio?: number
  periodo?: string
}

export type TratamientoEnBloque = {
  tratados: number
  omitidos: string[]
  elementos: QueueItem[]
}

export function claveDeElemento(item: Pick<QueueItem, "objeto" | "clave">) {
  return `${item.objeto}|${item.clave}`
}

export function codigosDeCola(elementos: QueueItem[]): CodigoDeCola[] {
  const recuentos = new Map<string, number>()
  for (const elemento of elementos) {
    recuentos.set(elemento.estado, (recuentos.get(elemento.estado) ?? 0) + 1)
  }
  return [...recuentos]
    .map(([codigo, recuento]) => ({ codigo, recuento }))
    .sort((a, b) => b.recuento - a.recuento || a.codigo.localeCompare(b.codigo))
}

export function filtrarCola(elementos: QueueItem[], filtro: FiltroDeCola) {
  return elementos.filter(
    (elemento) =>
      (filtro.codigo === undefined || elemento.estado === filtro.codigo) &&
      (filtro.ejercicio === undefined ||
        elemento.ejercicio === filtro.ejercicio) &&
      (filtro.periodo === undefined || elemento.periodo === filtro.periodo)
  )
}

export function aplicarTratados(
  elementos: QueueItem[],
  actualizados: QueueItem[]
) {
  const porClave = new Map(
    actualizados.map((elemento) => [claveDeElemento(elemento), elemento])
  )
  return elementos.map(
    (elemento) => porClave.get(claveDeElemento(elemento)) ?? elemento
  )
}

export function countByTreatment(items: QueueItem[]) {
  const counts: Record<TreatmentView, number> = {
    sin_tratar: 0,
    corregir: 0,
    pendiente: 0,
    aceptada: 0,
    desfasada: 0,
  }
  for (const item of items) counts[treatmentOf(item)] += 1
  return counts
}

export type Destino = {
  page: Page
  section: string
  year: number
  elemento: string
}

// targetOf es dónde se mira un elemento de la cola; una factura sin anotar no tiene sitio en el libro y se abre su PDF.
export function targetOf(item: QueueItem): Destino | null {
  const year = item.ejercicio
  if (item.objeto === "aviso") {
    return {
      page: "declaraciones",
      section: "iva",
      year,
      elemento: `${item.modelo}|${item.ejercicio}|${item.periodo}`,
    }
  }
  if (item.objeto === "presentacion") {
    return {
      page: "declaraciones",
      section: "expedientes",
      year,
      elemento: `${item.modelo}|${item.ejercicio}|${item.periodo}`,
    }
  }
  if (item.objeto === "factura") return null
  return { page: "libro", section: "lroe", year, elemento: item.clave }
}

export type GrupoDeCola = {
  clave: string
  ejercicio: number
  periodo: string
  etiqueta: string
  elementos: QueueItem[]
}

export function periodoDeElemento(
  item: Pick<QueueItem, "periodo" | "fecha" | "modelo">
) {
  if (item.periodo) return item.periodo === "390" ? "ANUAL" : item.periodo
  const mes = Number(item.fecha.slice(5, 7))
  return Number.isFinite(mes) && mes >= 1 && mes <= 12
    ? `${Math.ceil(mes / 3)}T`
    : "sin periodo"
}

const ORDEN_PERIODO: Record<string, number> = {
  "1T": 1,
  "2T": 2,
  "3T": 3,
  "4T": 4,
  ANUAL: 5,
}

export function agruparPorPeriodo(elementos: QueueItem[]): GrupoDeCola[] {
  const grupos = new Map<string, GrupoDeCola>()
  for (const item of elementos) {
    const periodo = periodoDeElemento(item)
    const clave = `${item.ejercicio}|${periodo}`
    let g = grupos.get(clave)
    if (!g) {
      g = {
        clave,
        ejercicio: item.ejercicio,
        periodo,
        etiqueta:
          periodo === "ANUAL"
            ? `Anual ${item.ejercicio}`
            : `${periodo} ${item.ejercicio}`,
        elementos: [],
      }
      grupos.set(clave, g)
    }
    g.elementos.push(item)
  }
  return [...grupos.values()].sort(
    (a, b) =>
      b.ejercicio - a.ejercicio ||
      (ORDEN_PERIODO[b.periodo] ?? 0) - (ORDEN_PERIODO[a.periodo] ?? 0)
  )
}
