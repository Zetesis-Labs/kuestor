import { formatEuros } from "./importes.ts"
import { spanishAmount } from "./lroe.ts"
import { fold } from "./text.ts"
import type { LroeRecord } from "./types.ts"

export type ColumnasBien = {
  id: string
  referencia: string | null
  descripcion: string | null
  tipoBien: string | null
  tipoOperacion: string | null
  fechaOperacion: string
  baseCentimos: number | null
  cuotaIvaCentimos: number | null
  porcentajeAmortizacion: string | null
  cuotaAmortizacionCentimos: number | null
  estado: string
}

export type TotalesBienes = {
  n: number
  base: string
  amortizacion: string
}

const BASE = [/^importe\b/, /^base imponible\b/, /^base\b/, /valor de adquisicion/]
const IVA = [/^cuota iva\b/, /^cuota impuesto\b/, /^cuota soportada\b/]
const PORCENTAJE = [/^%\s*amortizacion/, /porcentaje.*amortizacion/]
const CUOTA_AMORTIZACION = [
  /^cuota (de )?amortizacion/,
  /^amortizacion\b/,
  /^importe amortizacion/,
]

function buscar(campos: Record<string, string>, patrones: RegExp[]) {
  const entradas = Object.entries(campos).map(
    ([clave, valor]) => [fold(clave), valor] as const
  )
  for (const patron of patrones) {
    const hallada = entradas.find(
      ([clave, valor]) => patron.test(clave) && valor.trim() !== ""
    )
    if (hallada) return hallada[1].trim()
  }
  return null
}

function centimos(valor: string | null) {
  const importe = spanishAmount(valor ?? undefined)
  return importe === null ? null : Math.round(Number(importe) * 100)
}

function dia(fecha: string) {
  const [d, m, y] = fecha.split("/")
  return y && m && d ? `${y}-${m.padStart(2, "0")}-${d.padStart(2, "0")}` : null
}

function fechaDe(registro: LroeRecord) {
  const origen = registro.campos_origen["Fecha operación"]
  return (origen ? dia(origen) : null) ?? registro.fecha
}

export function bienesDe(registros: LroeRecord[]) {
  return registros
    .filter((registro) => registro.tipo === "bien")
    .toSorted((a, b) => fechaDe(a).localeCompare(fechaDe(b)))
}

export function columnasBien(registro: LroeRecord): ColumnasBien {
  const campos = registro.campos_origen
  const texto = (clave: string) => campos[clave]?.trim() || null
  return {
    id: registro.id,
    referencia: texto("Referencia bien"),
    descripcion: texto("Descripción"),
    tipoBien: texto("Tipo bien"),
    tipoOperacion: texto("Tipo operación"),
    fechaOperacion: fechaDe(registro),
    baseCentimos: centimos(buscar(campos, BASE)),
    cuotaIvaCentimos: centimos(buscar(campos, IVA)),
    porcentajeAmortizacion: buscar(campos, PORCENTAJE),
    cuotaAmortizacionCentimos: centimos(buscar(campos, CUOTA_AMORTIZACION)),
    estado: registro.estado_lroe,
  }
}

export function totalesBienes(bienes: ColumnasBien[]): TotalesBienes {
  const suma = (valores: (number | null)[]) =>
    valores.reduce<number>((total, valor) => total + (valor ?? 0), 0)
  return {
    n: bienes.length,
    base: formatEuros(suma(bienes.map((bien) => bien.baseCentimos))),
    amortizacion: formatEuros(
      suma(bienes.map((bien) => bien.cuotaAmortizacionCentimos))
    ),
  }
}
