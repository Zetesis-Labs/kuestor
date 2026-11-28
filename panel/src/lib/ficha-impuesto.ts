import type { IdentidadExpediente } from "./declaraciones.ts"

const MESES = [
  "enero",
  "febrero",
  "marzo",
  "abril",
  "mayo",
  "junio",
  "julio",
  "agosto",
  "septiembre",
  "octubre",
  "noviembre",
  "diciembre",
]

export function tituloFichaImpuesto(clave: IdentidadExpediente) {
  const trimestre = /^([1-4])T$/.exec(clave.periodo)
  const mes = /^(0[1-9]|1[0-2])$/.exec(clave.periodo)
  const periodo = trimestre
    ? `${MESES[(Number(trimestre[1]) - 1) * 3]}–${MESES[Number(trimestre[1]) * 3 - 1]} ${clave.ejercicio}`
    : mes
      ? `${MESES[Number(mes[1]) - 1]} ${clave.ejercicio}`
      : clave.periodo === "ANUAL"
        ? String(clave.ejercicio)
        : `${clave.periodo} ${clave.ejercicio}`
  if (clave.modelo === "390") return `IVA anual ${clave.ejercicio} (Modelo 390)`
  if (clave.modelo === "303") return `IVA · ${periodo} (Modelo 303)`
  if (clave.modelo === "349")
    return `Operaciones intracomunitarias · ${periodo} (Modelo 349)`
  return `${clave.modelo} · ${periodo}`
}
