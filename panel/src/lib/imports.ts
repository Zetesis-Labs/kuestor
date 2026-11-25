export type FieldChange = { campo: string; antes: string; despues: string }

export type RecordChanges = {
  nuevos: string[]
  desaparecidos: string[]
  modificados: { clave: string; cambios: FieldChange[] }[]
}

export type ExportFile = {
  ruta: string
  tipo: string
  fecha_exportacion: string
  sha256: string
  bytes: number
  filas?: number
  ejercicios?: string[]
}

// ImportReport es el informe de una importación; los anteriores al 23/10/2026 traen además los cambios en Holded y las
// discrepancias con el LROE, que ya no se leen.
export type ImportReport = {
  version: number
  fecha: string
  anterior: string | null
  criterio: string
  archivos: ExportFile[]
  registros: { lroe: RecordChanges } | null
}

export const FILE_TYPE_LABELS: Record<string, string> = {
  holded_compras: "Holded · compras",
  holded_ingresos: "Holded · ingresos",
  holded_cuadro: "Holded · cuadro de cuentas",
  lroe_gastos: "LROE · gastos",
  lroe_ingresos: "LROE · ingresos",
  lroe_bienes: "LROE · bienes",
}

export type RecordLabel = {
  tipo: string
  numero: string
  contraparte: string | null
  fecha: string
  repeticion: number | null
}

const LROE_KINDS: Record<string, string> = {
  gasto: "Gasto",
  ingreso: "Ingreso",
  bien: "Bien",
}

function splitKey(clave: string) {
  const match = /^(.*?)(?:#(\d+))?$/.exec(clave)
  const base = match?.[1] ?? clave
  const repeticion = match?.[2] ? Number(match[2]) : null
  return { parts: base.split("|"), repeticion }
}

// recordLabel lee la clave de una anotación del LROE: tipo, emisor, destinatario, serie, número, referencia del bien y
// fecha, con la contraparte según el tipo.
export function recordLabel(clave: string): RecordLabel {
  const { parts, repeticion } = splitKey(clave)
  const [tipo, emisor, destinatario, serie, numero, referencia, fecha] = parts
  const contraparte = tipo === "ingreso" ? destinatario : emisor
  return {
    tipo: LROE_KINDS[tipo] ?? tipo,
    numero: tipo === "bien" ? referencia : `${serie ?? ""}${numero ?? ""}`,
    contraparte: contraparte || null,
    fecha,
    repeticion,
  }
}

export function hasChanges(changes: RecordChanges | undefined) {
  return (
    !!changes &&
    changes.nuevos.length +
      changes.desaparecidos.length +
      changes.modificados.length >
      0
  )
}
