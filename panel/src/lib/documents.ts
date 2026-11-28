import { fileUrl } from "./api.ts"
import { matches } from "./text.ts"
import type { Sources, TaxDocument, ViewerRequest } from "./types.ts"

const MODELS: Record<string, string> = {
  "036": "Declaración censal",
  "130": "Pago fraccionado IRPF",
  "140": "Libro registro, resumen anual",
  "303": "IVA trimestral",
  "390": "IVA, resumen anual",
  "621": "Compraventa de vehículo usado",
  IRPF: "Renta",
  liquidacion: "Liquidación provisional de la renta",
  rectificacion: "Solicitud de rectificación",
}

export const CLASS_LABELS: Record<string, string> = {
  declaracion: "Declaración",
  justificante: "Justificante",
  justificante_presentacion: "Justificante",
  borrador: "Borrador",
  borrador_sin_presentar: "Borrador",
  administrativo: "Administrativo",
  documento_original: "Documento",
}

export type DocumentRow = {
  id: string
  year: number | null
  model: string | null
  period: string | null
  kind: string
  status: string | null
  registry: string | null
  result: string | null
  description: string | null
  ruta: string
  url: string
  boxes: number
  valid: boolean | null
  boxesPath: string | null
  record: TaxDocument
}

export function modelLabel(code: string | null | undefined) {
  if (!code) return "Sin modelo"
  return MODELS[code] ? `${code} · ${MODELS[code]}` : code
}

export function documentRows(
  groups: [number | null, TaxDocument[]][],
  dataSources: Sources,
  assistanceSources: Sources
): DocumentRow[] {
  const rows = groups.flatMap(([year, documents]) =>
    documents.map((document) => {
      const ruta = dataSources[document.fuente]?.ruta ?? ""
      const evidence = document.evidencia_asistencia
        .map((key) => assistanceSources[key]?.detalle)
        .filter(Boolean)
        .join(" ")
      return {
        id: document.id,
        year: year ?? document.ejercicio_catalogado,
        model: document.modelo_catalogado ?? null,
        period: document.periodo_catalogado ?? null,
        kind: document.clase_documental,
        status: document.estado_segun_catalogo ?? null,
        registry: document.registro_segun_catalogo ?? null,
        result: document.importes_segun_catalogo?.resultado_eur ?? null,
        description:
          [document.observaciones, evidence].filter(Boolean).join(" ") || null,
        ruta,
        url: fileUrl(ruta),
        boxes: Object.keys(document.casillas ?? {}).length,
        valid: document.validacion ? document.validacion.cumple : null,
        boxesPath: document.extraccion_casillas
          ? (dataSources[document.extraccion_casillas]?.ruta ?? null)
          : null,
        record: document,
      }
    })
  )
  return rows.toSorted(
    (a, b) =>
      (b.year ?? 0) - (a.year ?? 0) ||
      (a.model ?? "~").localeCompare(b.model ?? "~") ||
      (a.period ?? "").localeCompare(b.period ?? "")
  )
}

export function filterDocuments(
  rows: DocumentRow[],
  filter: { year: string; model: string; query: string }
) {
  return rows.filter(
    (row) =>
      (filter.year === "todos" || String(row.year) === filter.year) &&
      (filter.model === "todos" || row.model === filter.model) &&
      matches(filter.query, [
        row.model,
        row.period,
        row.description,
        row.status,
        row.ruta,
        row.registry,
      ])
  )
}

export function documentViewer(
  row: DocumentRow,
  assistanceSources: Sources
): ViewerRequest {
  return {
    title: `${modelLabel(row.model)}${row.period ? ` · ${row.period}` : ""} · ${row.year ?? "sin ejercicio"}`,
    description: row.ruta,
    data: {
      validacion: row.record.validacion,
      casillas: row.record.casillas,
      ...row.record,
      evidencia: row.record.evidencia_asistencia.map((key) => ({
        clave: key,
        ...assistanceSources[key],
      })),
    },
    files: [
      { label: "Documento", ruta: row.ruta },
      ...(row.boxesPath
        ? [{ label: "Todos los valores extraídos", ruta: row.boxesPath }]
        : []),
    ],
  }
}
