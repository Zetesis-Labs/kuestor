import { resumirComparacion, type ResumenComparacion } from "./comparacion.ts"
import type { TonoExpediente } from "./expedientes.ts"
import { formatEuros, toCents } from "./importes.ts"
import { faltaPdf } from "./lroe.ts"
import type { LroeRecord, TaxState } from "./types.ts"
import { resultOf } from "./models.ts"
import { periodoDeRevision, type PeriodoRevision } from "./queue.ts"
import { vatCells, type VatQuarter, type VatYear } from "./vat.ts"

export type QuarterState = VatQuarter["estado"] | "en_curso"

export type QuarterFigure = {
  key: string
  label: string
  declared: string | null
  lroe: string
  differs: boolean
}

export type QuarterSummary = {
  trimestre: string
  numero: number
  estado: QuarterState
  liquidacion: string | null
  resultado: string | null
  desde_390: boolean
  cifras: QuarterFigure[]
  resultado_libro: string | null
  comparacion: ResumenComparacion
  incompleto: boolean
  prioritarios: number
  avisos: {
    alta: number
    media: number
    aceptados: number
    primero: string | null
  }
  lroe: { gastos: number; ingresos: number }
  sin_pdf: number
  aceptada: boolean
  cerrado: boolean
}

export const QUARTER_LABELS: Record<QuarterState, string> = {
  cuadra: "Cuadra con LROE",
  comparacion_pendiente: "Comparación pendiente",
  difiere: "Difiere de LROE",
  sin_303: "Sin declaración",
  solo_borrador: "Solo borrador",
  en_curso: "En curso",
}

export function quarterOf(isoDate: string) {
  return Math.floor((Number(isoDate.slice(5, 7)) - 1) / 3) + 1
}

export function quarterEnd(year: number, quarter: number) {
  const month = quarter * 3
  const lastDay = new Date(Date.UTC(year, month, 0)).getUTCDate()
  return `${year}-${String(month).padStart(2, "0")}-${lastDay}`
}

export function quarterSummaries(input: {
  year: number
  corte: string
  vat: VatYear
  lroe: LroeRecord[]
  revision?: PeriodoRevision[]
}): QuarterSummary[] {
  const anual = periodoDeRevision(input.revision, "390", input.year, "ANUAL")
  const anualRevisado =
    anual !== undefined &&
    anual.pendientes === 0 &&
    (anual.aceptados > 0 || anual.cerrado)
  return input.vat.trimestres.map((quarter) => {
    const numero = Number(quarter.trimestre[0])
    const inQuarter = (date: string) =>
      date.startsWith(String(input.year)) && quarterOf(date) === numero
    const open =
      quarter.estado === "sin_303" &&
      quarterEnd(input.year, numero) >= input.corte
    const lroe = input.lroe.filter((record) => inQuarter(record.fecha))
    const revision = periodoDeRevision(
      input.revision,
      "303",
      input.year,
      quarter.trimestre
    )
    const pendientes = revision?.pendientes ?? 0
    const fromAnnual =
      quarter.resultado_303 === null && quarter.resultado_390 != null
    const calculo = fromAnnual
      ? input.vat.anual.simulacion_390
      : quarter.simulacion_303
    return {
      trimestre: quarter.trimestre,
      numero,
      estado: open ? "en_curso" : quarter.estado,
      liquidacion: quarter.liquidacion,
      resultado: quarter.resultado_303 ?? quarter.resultado_390 ?? null,
      desde_390:
        quarter.resultado_303 === null && quarter.resultado_390 != null,
      resultado_libro: resultOf(calculo),
      comparacion: resumirComparacion({
        simulation: calculo,
        declaredResult: fromAnnual
          ? input.vat.anual.resultado_390
          : quarter.resultado_303,
        hayDeclaracion: fromAnnual
          ? input.vat.anual.declaracion_390 !== null
          : quarter.declaracion !== null && quarter.estado !== "solo_borrador",
      }),
      incompleto: Boolean(calculo.incompleta),
      prioritarios: calculo.avisos.filter((aviso) => aviso.gravedad === "alta")
        .length,
      avisos: {
        alta: revision?.altas ?? 0,
        media: revision?.medias ?? 0,
        aceptados: (revision?.aceptados ?? 0) + (revision?.cubiertos ?? 0),
        primero: revision?.primero || null,
      },
      cifras: vatCells(quarter)
        .filter((cell) => cell.key !== "base_devengada")
        .map((cell) => ({
          key: cell.key,
          label: cell.label,
          declared: cell.declared,
          lroe: cell.lroe,
          differs: cell.differs,
        })),
      lroe: {
        gastos: lroe.filter((record) => record.tipo === "gasto").length,
        ingresos: lroe.filter((record) => record.tipo === "ingreso").length,
      },
      sin_pdf: lroe.filter(faltaPdf).length,
      aceptada:
        quarter.estado === "difiere" &&
        !open &&
        pendientes === 0 &&
        ((revision?.aceptados ?? 0) > 0 ||
          revision?.cerrado === true ||
          (fromAnnual && anualRevisado)),
      cerrado: revision?.cerrado === true,
    }
  })
}

export type Highlight = {
  title: string
  value: string
  detail: string | null
}

const WORDS: Record<string, string> = {
  presentado_verificado: "Presentado y verificado",
  liquidacion_provisional: "Liquidación provisional",
  a_compensar: "a compensar",
  a_ingresar: "a ingresar",
  a_devolver: "a devolver",
  pendiente: "pendiente",
}

export function plain(value: string | undefined | null) {
  if (!value) return null
  return WORDS[value] ?? value.replaceAll("_", " ")
}

export function situationHighlights(state: TaxState | null): Highlight[] {
  if (!state) return []
  const highlights: Highlight[] = []
  if (state.iva) {
    highlights.push({
      title: `IVA ${state.iva.ultimo_periodo_verificado ?? ""}`.trim(),
      value: plain(state.iva.estado) ?? "—",
      detail:
        state.iva.importe_eur && state.iva.resultado
          ? `${state.iva.importe_eur} € ${plain(state.iva.resultado)}`
          : null,
    })
  }
  if (state.irpf) {
    highlights.push({
      title:
        `IRPF ${state.irpf.ultimo_ejercicio_liquidado_documentado ?? ""}`.trim(),
      value: plain(state.irpf.estado) ?? "—",
      detail:
        state.irpf.importe_eur && state.irpf.resultado
          ? `${state.irpf.importe_eur} € ${plain(state.irpf.resultado)}`
          : null,
    })
  }
  const pending = (state.pendientes_para_futuras_declaraciones ?? []).filter(
    (item) => item.estado !== "resuelto"
  )
  highlights.push({
    title: "Pendientes",
    value: String(pending.length),
    detail: pending.length
      ? pending
          .map((item) => item.id.replaceAll("_", " "))
          .slice(0, 3)
          .join(" · ")
      : "Nada pendiente anotado",
  })
  return highlights
}

export type FraseTrimestre = { texto: string; tono: TonoExpediente }

// fraseTrimestre dice en una frase cómo está un trimestre para quien no conoce las casillas: si está presentado, si
// coincide con el libro y si ya lo diste por bueno.
export function fraseTrimestre(
  q: Pick<
    QuarterSummary,
    | "estado"
    | "comparacion"
    | "resultado"
    | "resultado_libro"
    | "aceptada"
    | "cerrado"
    | "desde_390"
  >
): FraseTrimestre {
  const libro = q.resultado_libro === null ? null : toCents(q.resultado_libro)
  if (q.estado === "en_curso") {
    if (libro === null) return { texto: "En curso.", tono: "gris" }
    if (libro === 0)
      return { texto: "En curso. Según tu libro, sin cuota.", tono: "gris" }
    return {
      texto: `En curso. Según tu libro saldrían ${formatEuros(Math.abs(libro))} ${libro > 0 ? "a ingresar" : "a compensar"}.`,
      tono: "gris",
    }
  }
  if (q.estado === "sin_303")
    return { texto: "No hay declaración en el archivo.", tono: "ambar" }
  if (q.estado === "solo_borrador")
    return {
      texto: "Solo hay un borrador; falta la declaración presentada.",
      tono: "ambar",
    }
  if (q.estado === "comparacion_pendiente")
    return {
      texto:
        "Resumen anual presentado. Resultado provisional: falta comprobar los pagos y devoluciones.",
      tono: q.cerrado ? "gris" : "ambar",
    }
  const presentado = q.desde_390 ? "Resumen anual presentado" : "Presentado"
  switch (q.comparacion.estadoResultado) {
    case "igual":
      return { texto: `${presentado}. Coincide con tu libro.`, tono: "verde" }
    case "distinto": {
      const diferencia =
        q.resultado === null || libro === null
          ? ""
          : ` en ${formatEuros(Math.abs(toCents(q.resultado) - libro))}`
      if (q.cerrado)
        return {
          texto: `${presentado}. No coincide con tu libro${diferencia}; cerraste el expediente.`,
          tono: "gris",
        }
      if (q.aceptada)
        return {
          texto: `${presentado}. No coincide con tu libro${diferencia}; lo diste por bueno.`,
          tono: "gris",
        }
      return {
        texto: `${presentado}. No coincide con tu libro${diferencia}: revísalo.`,
        tono: "rojo",
      }
    }
    case "incompleto":
      return {
        texto: `${presentado}. Falta un dato para comprobarlo del todo.`,
        tono: q.cerrado ? "gris" : "ambar",
      }
  }
  return {
    texto: `${presentado}, pero falta su resultado para comparar.`,
    tono: "ambar",
  }
}
