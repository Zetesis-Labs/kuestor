import type {
  DeclaredBoxes,
  Severity,
  Simulation,
  VatYear,
  Warning,
} from "./vat.ts"

export type BoxRow = {
  casilla: string
  concepto: string
  libro: string | null
  declarado: string | null
  diferencia: string | null
  clase: Simulation["diferencias"][number]["clase"] | null
  registros: string[]
  soloDeclarada: boolean
  unidad?: "porcentaje"
}

export type PeriodWarning = Warning & { periodo: string; modelo: string }

export const SEVERITY_LABELS: Record<Severity, string> = {
  alta: "Prioritaria",
  media: "Revisar",
  baja: "Información",
}

export const CODE_LABELS: Record<string, string> = {
  casilla_difiere: "Casilla distinta",
  comparacion_pendiente: "Comparación pendiente",
  comparacion_propuesta_pendiente: "Pagos por comprobar",
  devoluciones_no_leidas: "Devoluciones no leídas",
  diferencia_desglose: "Diferencia de desglose",
  casilla_arrastre: "Arrastre",
  redondeo: "Redondeo",
  deducible_por_debajo_de_soportada: "Deducible por debajo de lo soportado",
  sin_declaracion: "Sin declaración",
  solo_borrador: "Solo borrador",
  en_curso: "En curso",
  rectificativas: "Rectificativas",
  anulados: "Anulados",
  compensacion_arrastrada: "Compensación arrastrada",
  bienes_de_inversion: "Bienes de inversión",
  bien_sin_factura: "Bien sin factura",
  bien_sin_referencia: "Bien sin referencia",
  marca_bien_de_inversion: "Marca de bien de inversión",
  operacion_no_recompuesta: "Operación que no se recompone",
  casilla_sin_recomponer: "Casilla sin recomponer",
  rectificativa_mal_anotada: "Rectificativa mal anotada",
  imputado_por_recepcion: "Imputado por recepción",
  tipo_sin_casilla_verificada: "Tipo sin casilla verificada",
}

export const CLASS_LABELS = {
  difiere: "Difiere",
  arrastre: "Arrastre",
  redondeo: "Redondeo",
  sin_dato: "Sin datos comparables",
  desglose: "Desglose",
}

export function declaredValue(
  declared: DeclaredBoxes | undefined,
  casilla: string
) {
  const value = declared?.[casilla]
  if (value === undefined) return null
  if (Array.isArray(value)) return value[0]?.valor ?? null
  return value
}

const byNumber = (a: string, b: string) => Number(a) - Number(b)

export function boxRows(
  simulation: Simulation,
  declared: DeclaredBoxes | undefined
): BoxRow[] {
  const differences = new Map(
    simulation.diferencias.map((item) => [item.casilla, item])
  )
  const simulated = new Set(simulation.casillas.map((item) => item.casilla))
  const rows: BoxRow[] = simulation.casillas.map((box) => {
    const difference = differences.get(box.casilla)
    return {
      casilla: box.casilla,
      concepto: box.concepto,
      libro: box.importe,
      declarado: declared ? declaredValue(declared, box.casilla) : null,
      diferencia: simulation.casillas_propuestas?.includes(box.casilla)
        ? null
        : (difference?.diferencia ?? null),
      clase: simulation.casillas_propuestas?.includes(box.casilla)
        ? "sin_dato"
        : (difference?.clase ?? null),
      registros: box.registros ?? [],
      soloDeclarada: false,
      unidad: box.unidad,
    }
  })
  const extra = Object.keys(declared ?? {})
    .filter((casilla) => !simulated.has(casilla) && /^\d+$/.test(casilla))
    .toSorted(byNumber)
  for (const casilla of extra) {
    rows.push({
      casilla,
      concepto: "Solo en la declaración",
      libro: null,
      declarado: declaredValue(declared, casilla),
      diferencia: null,
      clase: null,
      registros: [],
      soloDeclarada: true,
    })
  }
  return rows
}

export function resultOf(simulation: Simulation) {
  const code = simulation.modelo === "390" ? "110" : "36"
  return (
    simulation.casillas.find((item) => item.casilla === code)?.importe ?? null
  )
}

export function yearWarnings(vat: VatYear): PeriodWarning[] {
  const warnings: PeriodWarning[] = []
  for (const quarter of vat.trimestres) {
    for (const warning of quarter.simulacion_303.avisos) {
      warnings.push({ ...warning, periodo: quarter.trimestre, modelo: "303" })
    }
  }
  for (const warning of vat.anual.simulacion_390.avisos) {
    warnings.push({ ...warning, periodo: "390", modelo: "390" })
  }
  return warnings
}

export function significant<T extends Warning>(warnings: T[]) {
  return warnings.filter((item) => item.gravedad !== "baja")
}

export function countBySeverity(warnings: Warning[]) {
  const counts: Record<Severity, number> = { alta: 0, media: 0, baja: 0 }
  for (const warning of warnings) counts[warning.gravedad] += 1
  return counts
}
