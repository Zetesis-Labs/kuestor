import { toCents } from "./importes.ts"
import type { Sources, TaxDocument, ViewerRequest } from "./types.ts"

export type VatFigure = {
  declarado: string | null
  lroe: string
  lroe_cuota_soportada?: string
  cuadra_con_lroe: boolean | null
}

export type Severity = "alta" | "media" | "baja"

export type Warning = {
  codigo: string
  gravedad: Severity
  grupo_comparacion?: string
  impacto?: "desglose" | "sin_determinar" | "liquidacion"
  texto: string
  fuente?: string
  casilla?: string
  registros?: string[]
}

export type Box = {
  casilla: string
  concepto: string
  importe: string
  unidad?: "porcentaje"
  registros?: string[]
}

export type BoxDifference = {
  casilla: string
  concepto: string
  simulado: string
  declarado: string | null
  diferencia: string | null
  clase: "difiere" | "arrastre" | "redondeo" | "sin_dato" | "desglose"
}

export type PurchasesByRate = {
  tipo: string
  base: string
  soportada: string
  deducible: string
  registros: string[]
}

export type Simulation = {
  modelo: "303" | "390"
  incompleta?: boolean
  casillas_propuestas?: string[]
  casillas: Box[]
  gastos_por_tipo: PurchasesByRate[]
  diferencias: BoxDifference[]
  avisos: Warning[]
}

export type BoxConflict = { pagina: number | null; valor: string }

export type DeclaredBoxes = Record<string, string | BoxConflict[]>

export type VatQuarter = {
  trimestre: string
  estado:
    "cuadra" | "difiere" | "sin_303" | "solo_borrador" | "comparacion_pendiente"
  declaracion: string | null
  liquidacion: string | null
  otras_versiones: string[]
  resultado_303: string | null
  resultado_390?: string | null
  importes: Record<
    "base_devengada" | "cuota_devengada" | "iva_deducible",
    VatFigure
  >
  fin_trimestre: string
  casillas_declaradas?: DeclaredBoxes
  simulacion_303: Simulation
}

export type VatYear = {
  criterio: string
  trimestres: VatQuarter[]
  anual: {
    declaracion_390: string | null
    cuota_devengada_390: string | null
    iva_deducible_390: string | null
    resultado_390: string | null
    ingresado_en_303_casilla_99: {
      declarado_390: string | null
      suma_303_a_ingresar: string
    }
    suma_303: Record<string, string>
    lroe: Record<string, string>
    casillas_declaradas?: DeclaredBoxes
    simulacion_390: Simulation
  }
}

const LABELS = {
  base_devengada: "Base devengada",
  cuota_devengada: "Cuota devengada",
  iva_deducible: "IVA deducible",
}

export function vatCells(quarter: VatQuarter) {
  return (Object.keys(LABELS) as (keyof typeof LABELS)[]).map((key) => {
    const figure = quarter.importes[key]
    return {
      key,
      label: LABELS[key],
      declared: figure.declarado,
      lroe: figure.lroe,
      lroeSupported: figure.lroe_cuota_soportada ?? null,
      differs: figure.cuadra_con_lroe === false,
      difference:
        figure.declarado === null
          ? null
          : ((toCents(figure.declarado) - toCents(figure.lroe)) / 100).toFixed(
              2
            ),
    }
  })
}

export function declarationViewer(
  document: TaxDocument,
  sources: Sources,
  title: string
): ViewerRequest {
  const pdf = sources[document.fuente]?.ruta
  const boxes = document.extraccion_casillas
    ? sources[document.extraccion_casillas]?.ruta
    : null
  return {
    title,
    description: pdf,
    data: { validacion: document.validacion, casillas: document.casillas },
    files: [
      ...(pdf ? [{ label: "Documento", ruta: pdf }] : []),
      ...(boxes ? [{ label: "Todos los valores extraídos", ruta: boxes }] : []),
    ],
  }
}
