import type { Anotacion } from "./lroe.ts"
import { fold } from "./text.ts"

export type Contraparte = {
  clave: string
  nombre: string
  nif: string | null
  n: number
  baseCentimos: number
  cuotaCentimos: number
  totalCentimos: number
}

export type RankingContrapartes = {
  lista: Contraparte[]
  otros: Contraparte | null
  totalCentimos: number
}

function titulo(texto: string) {
  return texto.trim().replace(/\s+/g, " ")
}

export function contrapartes(
  anotaciones: Anotacion[],
  tipo: "ingreso" | "gasto",
  maximo = 8
): RankingContrapartes {
  const grupos = new Map<string, Contraparte & { nombres: Map<string, number> }>()
  for (const a of anotaciones) {
    if (a.tipo !== tipo || !a.correcta || a.subcapitulo === "2.2") continue
    const nif = a.nif?.toUpperCase() ?? null
    const nombreBruto = a.contraparte?.trim() || "Sin nombre"
    const clave = nif ?? `nombre:${fold(nombreBruto)}`
    let g = grupos.get(clave)
    if (!g) {
      g = {
        clave,
        nombre: "",
        nif,
        n: 0,
        baseCentimos: 0,
        cuotaCentimos: 0,
        totalCentimos: 0,
        nombres: new Map(),
      }
      grupos.set(clave, g)
    }
    g.n += 1
    g.baseCentimos += a.baseCentimos
    g.cuotaCentimos += a.cuotaCentimos
    g.totalCentimos += a.totalCentimos
    g.nombres.set(nombreBruto, (g.nombres.get(nombreBruto) ?? 0) + 1)
  }
  const todas = [...grupos.values()]
    .map(({ nombres, ...g }) => {
      const frecuente = [...nombres.entries()].sort((a, b) => b[1] - a[1])[0]?.[0]
      return { ...g, nombre: titulo(frecuente || g.clave) }
    })
    .sort((a, b) => b.baseCentimos - a.baseCentimos || a.nombre.localeCompare(b.nombre))
  const totalCentimos = todas.reduce((s, g) => s + g.baseCentimos, 0)
  if (todas.length <= maximo) return { lista: todas, otros: null, totalCentimos }
  const lista = todas.slice(0, maximo)
  const resto = todas.slice(maximo)
  const otros: Contraparte = {
    clave: "otros",
    nombre: `Otros (${resto.length})`,
    nif: null,
    n: resto.reduce((s, g) => s + g.n, 0),
    baseCentimos: resto.reduce((s, g) => s + g.baseCentimos, 0),
    cuotaCentimos: resto.reduce((s, g) => s + g.cuotaCentimos, 0),
    totalCentimos: resto.reduce((s, g) => s + g.totalCentimos, 0),
  }
  return { lista, otros, totalCentimos }
}

export function porcentaje(parte: number, total: number) {
  if (total <= 0) return 0
  return Math.round((parte / total) * 1000) / 10
}
