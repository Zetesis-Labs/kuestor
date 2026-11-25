import { claveDeElemento, treatmentOf, type QueueItem } from "./queue.ts"
import type { Severity } from "./vat.ts"

export type AsuntoDeCola = {
  clave: string
  elementos: QueueItem[]
  gravedad: Severity
  abiertos: number
  impacto: QueueItem["impacto"]
  grupoComparacion: QueueItem["grupo_comparacion"]
}

const rango: Record<Severity, number> = { alta: 3, media: 2, baja: 1 }

export function agruparPorAsunto(elementos: QueueItem[]): AsuntoDeCola[] {
  const asuntos = new Map<string, AsuntoDeCola>()
  for (const elemento of elementos) {
    const grupoComparacion = elemento.grupo_comparacion?.trim()
    const clave =
      elemento.objeto === "aviso" && grupoComparacion
        ? `aviso|${elemento.modelo}|${elemento.ejercicio}|${elemento.periodo}|${elemento.estado}|${elemento.impacto ?? "sin_clasificar"}|${grupoComparacion}`
        : `elemento|${claveDeElemento(elemento)}`
    let asunto = asuntos.get(clave)
    if (!asunto) {
      asunto = {
        clave,
        elementos: [],
        gravedad: elemento.gravedad,
        abiertos: 0,
        impacto: elemento.impacto,
        grupoComparacion,
      }
      asuntos.set(clave, asunto)
    }
    asunto.elementos.push(elemento)
    if (rango[elemento.gravedad] > rango[asunto.gravedad])
      asunto.gravedad = elemento.gravedad
    if (treatmentOf(elemento) !== "aceptada") asunto.abiertos++
  }
  return [...asuntos.values()]
}
