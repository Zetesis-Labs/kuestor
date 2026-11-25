import { formatDate } from "./text.ts"

export type EstadoVencimiento =
  "en_curso" | "pendiente" | "en_plazo" | "vencida" | "presentada"

export type Vencimiento = {
  modelo: string
  nombre: string
  ejercicio: number
  periodo: string
  plazo_inicio: string
  plazo_fin: string
  estado: EstadoVencimiento
  documento: string | null
  registro: string | null
  dias: number
  plazo_provisional?: boolean
  bimestre_truncado?: boolean
  plazo_fuente?: string
  calendario_fuente?: string
  notas?: string[]
}

export type Calendario = {
  criterio: string
  hoy: string
  avisos: string[]
  vencimientos: Vencimiento[]
}

export type VencimientosAgrupados = {
  vencidas: Vencimiento[]
  enPlazo: Vencimiento[]
  proximas: Vencimiento[]
  presentadas: Vencimiento[]
}

const ETIQUETAS: Record<EstadoVencimiento, string> = {
  vencida: "Vencida",
  en_plazo: "En plazo",
  pendiente: "Pendiente de plazo",
  en_curso: "En curso",
  presentada: "Presentada",
}

const porPlazo = (a: Vencimiento, b: Vencimiento) =>
  a.plazo_fin.localeCompare(b.plazo_fin)

export function agruparVencimientos(c: Calendario): VencimientosAgrupados {
  const de = (...estados: EstadoVencimiento[]) =>
    c.vencimientos.filter((v) => estados.includes(v.estado)).sort(porPlazo)
  return {
    vencidas: de("vencida"),
    enPlazo: de("en_plazo"),
    proximas: de("pendiente", "en_curso"),
    presentadas: de("presentada").reverse(),
  }
}

export function etiquetaEstado(estado: EstadoVencimiento) {
  return ETIQUETAS[estado]
}

const MESES = [
  "Enero",
  "Febrero",
  "Marzo",
  "Abril",
  "Mayo",
  "Junio",
  "Julio",
  "Agosto",
  "Septiembre",
  "Octubre",
  "Noviembre",
  "Diciembre",
]
const BIMESTRES: Record<string, string> = {
  "02": "enero–febrero",
  "05": "abril–mayo",
  "08": "julio–agosto",
  "11": "octubre–noviembre",
}

export function etiquetaPeriodo(
  v: Pick<Vencimiento, "periodo" | "ejercicio"> &
    Partial<Pick<Vencimiento, "modelo" | "bimestre_truncado">>
) {
  if (v.modelo === "349" && v.bimestre_truncado && BIMESTRES[v.periodo])
    return `Bimestre ${BIMESTRES[v.periodo]} ${v.ejercicio}`
  if (v.modelo === "349" && /^\d{2}$/.test(v.periodo)) {
    const mes = MESES[Number(v.periodo) - 1]
    if (mes) return `${mes} ${v.ejercicio}`
  }
  return v.periodo === "ANUAL"
    ? `Anual ${v.ejercicio}`
    : `${v.periodo} ${v.ejercicio}`
}

export function destino349(v: Vencimiento) {
  if (v.modelo !== "349") return null
  return {
    ejercicio: v.ejercicio,
    pagina: "declaraciones" as const,
    seccion: "349",
    elemento: `349|${v.ejercicio}|${v.periodo}`,
  }
}

function plural(n: number) {
  return n === 1 ? "1 día" : `${n} días`
}

export function textoPlazo(
  v: Pick<Vencimiento, "plazo_fin" | "dias" | "plazo_provisional">
) {
  const hasta = `${formatDate(v.plazo_fin)}${v.plazo_provisional ? " (provisional)" : ""}`
  if (v.dias > 0) {
    const quedan = v.dias === 1 ? "queda" : "quedan"
    return `hasta el ${hasta}, ${quedan} ${plural(v.dias)}`
  }
  if (v.dias === 0) return `hasta el ${hasta}, vence hoy`
  return `venció hace ${plural(-v.dias)}`
}
