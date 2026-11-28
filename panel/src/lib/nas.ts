import { matches } from "./text.ts"
import type { Sources, TaxDocument, ViewerRequest } from "./types.ts"

export type NasRecord = {
  id: string
  fuente: string
  ruta: string
  categoria: string
  ejercicio_en_ruta: number | null
  tipo_archivo: string | null
  copia_de: string[]
  texto: string | null
  valores: string | null
  numero_valores?: number
  modelo?: string | null
  casillas?: TaxDocument["casillas"]
  validacion?: TaxDocument["validacion"]
}

export type NasCatalog = {
  criterio: string
  clasificacion: string
  resumen: Record<string, number>
  registros: NasRecord[]
  excluidos: { ruta: string; sha256: string; categoria: string }[]
}

const CATEGORIES: Record<string, string> = {
  hacienda: "Hacienda",
  facturas: "Facturas",
  alta_y_ayudas: "Alta y ayudas",
  seguridad_social_y_laboral: "Seguridad Social y laboral",
  vivienda: "Vivienda",
  vivienda_prestamo: "Préstamo de la vivienda",
  vehiculo: "Vehículo",
  seguros: "Seguros",
  clientes: "Clientes",
  reclamaciones: "Reclamaciones",
  identidad: "Identidad",
  bancario: "Bancario",
  terceros: "Datos de terceros",
  finanzas_sin_revisar: "Finanzas sin revisar",
}

export function categoryLabel(category: string) {
  return CATEGORIES[category] ?? category
}

export function filterNas(
  records: NasRecord[],
  filter: { category: string; query: string }
) {
  return records.filter(
    (record) =>
      (filter.category === "todas" || record.categoria === filter.category) &&
      matches(filter.query, [record.ruta])
  )
}

export function nasFiles(record: NasRecord, sources: Sources) {
  return [
    { label: "Documento", ruta: record.ruta },
    ...(record.valores && sources[record.valores]
      ? [{ label: "Valores extraídos", ruta: sources[record.valores].ruta }]
      : []),
    ...(record.texto && sources[record.texto]
      ? [{ label: "Texto extraído", ruta: sources[record.texto].ruta }]
      : []),
  ]
}

export function nasViewer(record: NasRecord, sources: Sources): ViewerRequest {
  return {
    title: record.ruta.split("/").pop() ?? record.ruta,
    description: record.ruta,
    data: {
      validacion: record.validacion,
      casillas: record.casillas,
      ...record,
      categoria: categoryLabel(record.categoria),
    },
    files: nasFiles(record, sources),
  }
}
