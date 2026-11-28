import { toCents } from "./importes.ts"
import { resultOf } from "./models.ts"
import type { VatQuarter, VatYear } from "./vat.ts"

export type TrimestreIva = {
  periodo: string
  liquidacion: string | null
  devengadaCentimos: number
  deducibleCentimos: number
  libroCentimos: number | null
  declaradoCentimos: number | null
  difiere: boolean
}

export type ResumenIva = {
  ejercicio: number
  trimestres: TrimestreIva[]
  devengadaCentimos: number
  deducibleCentimos: number
  libroCentimos: number
  declaradoCentimos: number | null
}

const centimosONulo = (value: string | null | undefined) =>
  value === null || value === undefined ? null : toCents(value)

const REDONDEO_CENTIMOS = 2

function trimestre(q: VatQuarter, anual: VatYear["anual"]): TrimestreIva {
  const libro = centimosONulo(resultOf(q.simulacion_303))
  const declarado = centimosONulo(q.resultado_303 ?? q.resultado_390 ?? null)
  const enEl390 = q.resultado_303 === null && q.resultado_390 != null
  const comparado = enEl390
    ? (centimosONulo(resultOf(anual.simulacion_390)) ?? libro)
    : libro
  return {
    periodo: q.trimestre,
    liquidacion: q.liquidacion,
    devengadaCentimos: toCents(q.importes.cuota_devengada.lroe),
    deducibleCentimos: toCents(q.importes.iva_deducible.lroe),
    libroCentimos: libro,
    declaradoCentimos: declarado,
    difiere:
      declarado !== null &&
      comparado !== null &&
      Math.abs(declarado - comparado) > REDONDEO_CENTIMOS,
  }
}

export function resumenIva(ejercicio: number, vat: VatYear): ResumenIva {
  const trimestres = vat.trimestres.map((q) => trimestre(q, vat.anual))
  const declarados = trimestres.filter((t) => t.declaradoCentimos !== null)
  return {
    ejercicio,
    trimestres,
    devengadaCentimos: trimestres.reduce((s, t) => s + t.devengadaCentimos, 0),
    deducibleCentimos: trimestres.reduce((s, t) => s + t.deducibleCentimos, 0),
    libroCentimos: trimestres.reduce((s, t) => s + (t.libroCentimos ?? 0), 0),
    declaradoCentimos:
      declarados.length === 0
        ? null
        : declarados.reduce((s, t) => s + (t.declaradoCentimos ?? 0), 0),
  }
}

export type PuntoResultado = {
  periodo: string
  valores: Record<string, number | null>
  origen: Record<string, "declarado" | "libro" | null>
  difiere: Record<string, boolean>
}

export const PERIODOS = ["1T", "2T", "3T", "4T"]

export function serieResultados(resumenes: ResumenIva[]): PuntoResultado[] {
  return PERIODOS.map((periodo) => {
    const punto: PuntoResultado = {
      periodo,
      valores: {},
      origen: {},
      difiere: {},
    }
    for (const r of resumenes) {
      const t = r.trimestres.find((x) => x.periodo === periodo)
      const clave = String(r.ejercicio)
      const c = t ? (t.declaradoCentimos ?? t.libroCentimos) : null
      punto.valores[clave] = c === null ? null : c / 100
      punto.origen[clave] = !t
        ? null
        : t.declaradoCentimos !== null
          ? "declarado"
          : t.libroCentimos !== null
            ? "libro"
            : null
      punto.difiere[clave] = t?.difiere ?? false
    }
    return punto
  })
}

export type PuntoCuotas = {
  periodo: string
  devengada: number
  deducible: number
  resultado: number | null
  difiere: boolean
}

export function serieCuotas(resumen: ResumenIva): PuntoCuotas[] {
  return resumen.trimestres.map((t) => ({
    periodo: t.periodo,
    devengada: t.devengadaCentimos / 100,
    deducible: t.deducibleCentimos / 100,
    resultado: t.libroCentimos === null ? null : t.libroCentimos / 100,
    difiere: t.difiere,
  }))
}
