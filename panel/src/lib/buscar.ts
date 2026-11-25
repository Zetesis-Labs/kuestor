import { toCents } from "./importes.ts"
import { anotacion, lroeKey } from "./lroe.ts"
import type { Pagina } from "./rutas.ts"
import { fold } from "./text.ts"
import type { LroeRecord, TaxDocument } from "./types.ts"

export type ClaseResultado = "lroe" | "documento"

export type Resultado = {
  clase: ClaseResultado
  id: string
  ejercicio: number
  fecha: string
  titulo: string
  detalle: string
  importeCentimos: number | null
  destino: { pagina: Pagina; seccion: string; elemento: string }
  lroe?: LroeRecord
  documento?: TaxDocument
}

export type Fuentes = {
  lroe: { ejercicio: number; registros: LroeRecord[] }[]
  documentos: { ejercicio: number | null; registros: TaxDocument[] }[]
}

export const CLASES: Record<ClaseResultado, string> = {
  lroe: "LROE",
  documento: "Documento",
}

export function importeConsultado(consulta: string): number | null {
  const limpio = consulta.trim().replace(/€/g, "").trim()
  if (!/^-?[\d.,]+$/.test(limpio) || !/\d/.test(limpio)) return null
  const normal = /,\d{1,2}$/.test(limpio)
    ? limpio.replace(/\./g, "").replace(",", ".")
    : /\.\d{1,2}$/.test(limpio)
      ? limpio.replace(/,/g, "")
      : limpio.replace(/[.,]/g, "")
  const valor = Number(normal)
  return Number.isFinite(valor) ? Math.round(valor * 100) : null
}

function coincideTexto(aguja: string, campos: (string | null | undefined)[]) {
  return campos.some((c) => c && fold(c).includes(aguja))
}

function coincideImporte(importe: number | null, candidatos: number[]) {
  return importe !== null && candidatos.some((c) => Math.abs(c) === Math.abs(importe))
}

export function buscar(fuentes: Fuentes, consulta: string, maximo = 40): Resultado[] {
  const aguja = fold(consulta.trim())
  if (aguja.length < 2) return []
  const importe = importeConsultado(consulta)
  const resultados: Resultado[] = []

  for (const { ejercicio, registros } of fuentes.lroe) {
    for (const r of registros) {
      const a = anotacion(r)
      const textos = [a.numero, a.contraparte, a.nif, a.concepto, r.serie, r.numero]
      const importes = [a.totalCentimos, a.baseCentimos, a.gastoIrpfCentimos]
      if (!coincideTexto(aguja, textos) && !coincideImporte(importe, importes)) continue
      resultados.push({
        clase: "lroe",
        id: r.id,
        ejercicio,
        fecha: r.fecha,
        titulo: `${a.numero !== "—" ? a.numero + " · " : ""}${a.contraparte ?? ""}`,
        detalle: a.subcapitulo === "2.2" ? "Gasto sin factura" : r.tipo === "ingreso" ? "Ingreso" : r.tipo === "bien" ? "Bien de inversión" : "Gasto",
        importeCentimos: a.subcapitulo === "2.2" ? a.gastoIrpfCentimos : a.totalCentimos,
        destino: { pagina: "libro", seccion: "lroe", elemento: lroeKey(r) },
        lroe: r,
      })
    }
  }

  for (const { ejercicio, registros } of fuentes.documentos) {
    for (const d of registros) {
      const textos = [d.modelo_catalogado, d.periodo_catalogado, d.registro_segun_catalogo, d.observaciones, d.fuente, d.clase_documental]
      const resultado = d.importes_segun_catalogo?.resultado_eur ?? null
      const importes = resultado ? [toCents(resultado)] : []
      if (!coincideTexto(aguja, textos) && !coincideImporte(importe, importes)) continue
      const año = ejercicio ?? d.ejercicio_catalogado ?? 0
      resultados.push({
        clase: "documento",
        id: d.id,
        ejercicio: año,
        fecha: `${año}`,
        titulo: `${d.modelo_catalogado ?? "Documento"} ${d.periodo_catalogado ?? ""} ${año || ""}`.trim(),
        detalle: [d.clase_documental, d.registro_segun_catalogo, d.observaciones].filter(Boolean).join(" · "),
        importeCentimos: resultado ? toCents(resultado) : null,
        destino: { pagina: "declaraciones", seccion: "documentos", elemento: d.id },
        documento: d,
      })
    }
  }

  return resultados
    .sort((a, b) => b.fecha.localeCompare(a.fecha) || a.clase.localeCompare(b.clase))
    .slice(0, maximo)
}
