import { toCents } from "./importes.ts"

export type EstadoExpediente =
  | "en_curso"
  | "preparado"
  | "en_preparacion"
  | "vencido"
  | "presentado"
  | "presentado_difiere"
  | "presentado_pendiente"
  | "verificado"
  | "cerrado"

export type TonoExpediente = "rojo" | "ambar" | "verde" | "gris"

export type Expediente = {
  modelo: string
  nombre: string
  ejercicio: number
  periodo: string
  plazo_inicio: string
  plazo_fin: string
  dias: number
  estado: EstadoExpediente
  declaracion: string
  justificante: string
  registro: string
  resultado_declarado: string | null
  resultado_libro: string | null
  diferencias: number
  diferencias_desglose?: number
  comparaciones_sin_dato?: number
  avisos_altos: number
  avisos_medios: number
  avisos_aceptados: number
  avisos_pendientes: number
  siguiente: string
  estado_derivado: EstadoExpediente
  decision: DecisionExpediente
  nota_decision: string
  decidido_el: string
  fecha_presentacion?: string
  fuera_de_plazo?: boolean
  version_id?: string
  version_vigente_id?: string
  pago?: {
    estado: string
    importe?: string
    fecha?: string
    referencia?: string
  }
  actual_difiere?: boolean
  correccion_pendiente?: boolean
  presentado?: boolean
  cierre_desfasado?: boolean
}

export type DecisionExpediente = "cerrado" | "abierto" | ""

export function claveDeclaracion(elemento: string | null) {
  const partes = elemento?.split("|")
  if (!partes || partes.length !== 3) return null
  const [modelo, anio, periodo] = partes
  if (!/^20\d{2}$/.test(anio)) return null
  const valido =
    (modelo === "303" && /^[1-3]T$/.test(periodo)) ||
    (modelo === "390" && periodo === "ANUAL") ||
    (modelo === "349" && /^([1-4]T|0[1-9]|1[0-2])$/.test(periodo))
  return valido ? { modelo, ejercicio: Number(anio), periodo } : null
}

export type Expedientes = {
  criterio: string
  criterio_decisiones: string
  hoy: string
  avisos: string[]
  expedientes: Expediente[]
}

export const ESTADOS: EstadoExpediente[] = [
  "vencido",
  "presentado_difiere",
  "en_preparacion",
  "preparado",
  "presentado",
  "presentado_pendiente",
  "en_curso",
  "verificado",
  "cerrado",
]

const ETIQUETAS: Record<EstadoExpediente, string> = {
  en_curso: "En curso",
  preparado: "Preparado",
  en_preparacion: "En preparación",
  vencido: "Vencido",
  presentado: "Presentado",
  presentado_difiere: "Presentado con diferencias",
  presentado_pendiente: "Presentado con comprobaciones pendientes",
  verificado: "Verificado",
  cerrado: "Cerrado por el titular",
}

const TONOS: Record<EstadoExpediente, TonoExpediente> = {
  en_curso: "gris",
  preparado: "ambar",
  en_preparacion: "ambar",
  vencido: "rojo",
  presentado: "ambar",
  presentado_difiere: "rojo",
  presentado_pendiente: "ambar",
  verificado: "verde",
  cerrado: "gris",
}

export function etiquetaEstado(estado: EstadoExpediente) {
  return ETIQUETAS[estado]
}

export function tonoEstado(estado: EstadoExpediente) {
  return TONOS[estado]
}

export function puedeCerrar(
  e: Pick<Expediente, "decision" | "cierre_desfasado">
) {
  return e.decision !== "cerrado" || e.cierre_desfasado === true
}

export function cerrables(lista: Expediente[]) {
  return lista.filter(puedeCerrar)
}

export function puedeReabrir(e: Pick<Expediente, "decision">) {
  return e.decision === "cerrado"
}

function mismoExpediente(
  a: Pick<Expediente, "modelo" | "ejercicio" | "periodo">,
  b: Pick<Expediente, "modelo" | "ejercicio" | "periodo">
) {
  return (
    a.modelo === b.modelo &&
    a.ejercicio === b.ejercicio &&
    a.periodo === b.periodo
  )
}

export function sustituirExpediente(
  lista: Expediente[],
  actualizado: Expediente
) {
  return lista.map((e) => (mismoExpediente(e, actualizado) ? actualizado : e))
}

export type GrupoEjercicio = { ejercicio: number; expedientes: Expediente[] }

export function agruparPorEjercicio(
  expedientes: Expediente[]
): GrupoEjercicio[] {
  const porEjercicio = new Map<number, Expediente[]>()
  for (const e of expedientes) {
    const grupo = porEjercicio.get(e.ejercicio) ?? []
    grupo.push(e)
    porEjercicio.set(e.ejercicio, grupo)
  }
  return [...porEjercicio.entries()]
    .sort(([a], [b]) => b - a)
    .map(([ejercicio, lista]) => ({
      ejercicio,
      expedientes: [...lista].sort(
        (a, b) =>
          a.plazo_fin.localeCompare(b.plazo_fin) ||
          a.modelo.localeCompare(b.modelo)
      ),
    }))
}

export function resumen(expedientes: Expediente[]) {
  const cuenta = {} as Record<EstadoExpediente, number>
  for (const estado of ESTADOS) cuenta[estado] = 0
  for (const e of expedientes) cuenta[e.estado] += 1
  return cuenta
}

export function diferenciaResultado(
  e: Pick<Expediente, "resultado_declarado" | "resultado_libro">
) {
  if (e.resultado_declarado === null || e.resultado_libro === null) return null
  const cents = toCents(e.resultado_declarado) - toCents(e.resultado_libro)
  const abs = Math.abs(cents)
  const texto = `${Math.floor(abs / 100)}.${String(abs % 100).padStart(2, "0")}`
  return cents < 0 ? `-${texto}` : texto
}

function plural(n: number) {
  return n === 1 ? "1 día" : `${n} días`
}

export function textoQuedan(dias: number) {
  if (dias > 0) return `${dias === 1 ? "queda" : "quedan"} ${plural(dias)}`
  if (dias === 0) return "vence hoy"
  return `hace ${plural(-dias)}`
}

// casillasPorRevisar separa las casillas distintas de las diferencias de desglose y de las comparaciones pendientes, que
// no piden decisión.
export function casillasPorRevisar(
  e: Pick<
    Expediente,
    "diferencias" | "diferencias_desglose" | "comparaciones_sin_dato"
  >
) {
  const desglose = e.diferencias_desglose ?? 0
  const sinDato = e.comparaciones_sin_dato ?? 0
  return {
    distintas: Math.max(0, e.diferencias - desglose - sinDato),
    desglose,
    sinDato,
  }
}

// resumenSiguiente es la primera frase de lo que falta en un expediente, para leerla de un vistazo; el texto entero
// sigue en la ficha.
const LLANO: [RegExp, string][] = [
  [
    /^Falta contrastar la declaración y el justificante con una versión aceptada$/,
    "Falta comprobarla con su justificante",
  ],
  [
    /^Libro y declaración difieren en (\d+) (casillas?)$/,
    "No coincide con tu libro en $1 $2",
  ],
  [
    /^Presentada con justificante \(registro [^)]*\)$/,
    "Presentada con justificante",
  ],
  [/^Falta el justificante de presentación$/, "Falta el justificante"],
]

export function resumenSiguiente(siguiente: string) {
  const primera = (siguiente.split(/;\s|\.\s/)[0]?.trim() ?? "").replace(
    /[.;]$/,
    ""
  )
  for (const [patron, llano] of LLANO) {
    if (patron.test(primera)) return primera.replace(patron, llano)
  }
  return primera
}
