import { spanishAmount } from "./lroe.ts"
import type { LroeRecord } from "./types.ts"

export const MONTH_LABELS = [
  "ene",
  "feb",
  "mar",
  "abr",
  "may",
  "jun",
  "jul",
  "ago",
  "sep",
  "oct",
  "nov",
  "dic",
]

type SalesCents = {
  n: number
  base: number
  cuota: number
  retencion: number
  total: number
}
type PurchaseCents = {
  n: number
  base: number
  soportada: number
  deducible: number
  total: number
}

export type Sales = { [K in keyof SalesCents]: K extends "n" ? number : string }
export type Purchases = {
  [K in keyof PurchaseCents]: K extends "n" ? number : string
}

export type MonthRow = {
  mes: string
  label: string
  ingresos: Sales
  gastos: Purchases
  bienes: number
  anulados: number
}

const SALES_BASE = /^D\.Fact\.: Sujeta no exenta\.Base imponible \d+$/
const SALES_VAT = /^D\.Fact\.: Sujeta no exenta\.Cuota impuesto \d+$/
const PURCHASE_BASE = /^Base imponible \d+$/
const SUPPORTED = /^Cuota IVA soportada \d+$/
const DEDUCTIBLE = /^Cuota IVA deducible \d+$/

function cents(value: string | undefined) {
  const amount = spanishAmount(value)
  return amount === null ? 0 : Math.round(Number(amount) * 100)
}

function sumCents(fields: Record<string, string>, pattern: RegExp) {
  return Object.entries(fields)
    .filter(([key]) => pattern.test(key))
    .reduce((total, [, value]) => total + cents(value), 0)
}

const euros = (value: number) => (value / 100).toFixed(2)

function emptySales(): SalesCents {
  return { n: 0, base: 0, cuota: 0, retencion: 0, total: 0 }
}

function emptyPurchases(): PurchaseCents {
  return { n: 0, base: 0, soportada: 0, deducible: 0, total: 0 }
}

type Accumulator = {
  ingresos: SalesCents
  gastos: PurchaseCents
  bienes: number
  anulados: number
}

function vatDate(record: LroeRecord) {
  return record.fecha_iva ?? record.fecha
}

function rectified(fields: Record<string, string>, key: string) {
  const substitution =
    Boolean(fields["Código rectificativa"]) &&
    (fields["Tipo rectificativa"] ?? "").trim().startsWith("S")
  return substitution ? cents(fields[key]) : 0
}

function accumulate(months: Accumulator[], record: LroeRecord) {
  const index = Number(vatDate(record).slice(5, 7)) - 1
  const month = months[index]
  if (!month) return
  if (record.estado_lroe !== "Correcto") {
    month.anulados += 1
    return
  }
  const fields = record.campos_origen
  if (record.tipo === "ingreso") {
    month.ingresos.n += 1
    month.ingresos.base +=
      sumCents(fields, SALES_BASE) - rectified(fields, "Base rectificada")
    month.ingresos.cuota +=
      sumCents(fields, SALES_VAT) - rectified(fields, "Cuota rectificada")
    month.ingresos.retencion += cents(fields["Retención soportada"])
    month.ingresos.total += cents(fields["Importe total"])
  } else if (record.tipo === "gasto") {
    month.gastos.n += 1
    month.gastos.base += sumCents(fields, PURCHASE_BASE)
    month.gastos.soportada += sumCents(fields, SUPPORTED)
    month.gastos.deducible += sumCents(fields, DEDUCTIBLE)
    month.gastos.total += cents(fields["Importe total"])
  } else {
    month.bienes += 1
  }
}

function present(
  accumulator: Accumulator,
  mes: string,
  label: string
): MonthRow {
  const { ingresos, gastos } = accumulator
  return {
    mes,
    label,
    ingresos: {
      n: ingresos.n,
      base: euros(ingresos.base),
      cuota: euros(ingresos.cuota),
      retencion: euros(ingresos.retencion),
      total: euros(ingresos.total),
    },
    gastos: {
      n: gastos.n,
      base: euros(gastos.base),
      soportada: euros(gastos.soportada),
      deducible: euros(gastos.deducible),
      total: euros(gastos.total),
    },
    bienes: accumulator.bienes,
    anulados: accumulator.anulados,
  }
}

function fold(
  records: LroeRecord[],
  year: number,
  buckets: number,
  bucketOf: (month: number) => number
) {
  const groups: Accumulator[] = Array.from({ length: buckets }, () => ({
    ingresos: emptySales(),
    gastos: emptyPurchases(),
    bienes: 0,
    anulados: 0,
  }))
  const months: Accumulator[] = Array.from(
    { length: 12 },
    (_, index) => groups[bucketOf(index)]
  )
  for (const record of records) {
    if (vatDate(record).startsWith(String(year))) accumulate(months, record)
  }
  return groups
}

export function monthlyLedger(records: LroeRecord[], year: number): MonthRow[] {
  return fold(records, year, 12, (month) => month).map((group, index) =>
    present(
      group,
      `${year}-${String(index + 1).padStart(2, "0")}`,
      MONTH_LABELS[index]
    )
  )
}

export function quarterTotals(months: MonthRow[], quarter: number): MonthRow {
  return sumRows(
    months.filter(
      (month) =>
        Math.floor((Number(month.mes.slice(5, 7)) - 1) / 3) + 1 === quarter
    ),
    `${quarter}T`
  )
}

export function yearTotals(months: MonthRow[]): MonthRow {
  return sumRows(months, "Año")
}

function sumRows(inQuarter: MonthRow[], label: string): MonthRow {
  const total: Accumulator = {
    ingresos: emptySales(),
    gastos: emptyPurchases(),
    bienes: 0,
    anulados: 0,
  }
  for (const month of inQuarter) {
    total.ingresos.n += month.ingresos.n
    total.ingresos.base += Math.round(Number(month.ingresos.base) * 100)
    total.ingresos.cuota += Math.round(Number(month.ingresos.cuota) * 100)
    total.ingresos.retencion += Math.round(
      Number(month.ingresos.retencion) * 100
    )
    total.ingresos.total += Math.round(Number(month.ingresos.total) * 100)
    total.gastos.n += month.gastos.n
    total.gastos.base += Math.round(Number(month.gastos.base) * 100)
    total.gastos.soportada += Math.round(Number(month.gastos.soportada) * 100)
    total.gastos.deducible += Math.round(Number(month.gastos.deducible) * 100)
    total.gastos.total += Math.round(Number(month.gastos.total) * 100)
    total.bienes += month.bienes
    total.anulados += month.anulados
  }
  return present(total, label, label)
}

export type ChartPoint = {
  mes: string
  ingresos: number
  gastos: number
  iva: number
}

export function chartSeries(months: MonthRow[]): ChartPoint[] {
  return months.map((month) => ({
    mes: month.label,
    ingresos: Number(month.ingresos.base),
    gastos: Number(month.gastos.base),
    iva:
      Math.round(
        (Number(month.ingresos.cuota) - Number(month.gastos.deducible)) * 100
      ) / 100,
  }))
}
