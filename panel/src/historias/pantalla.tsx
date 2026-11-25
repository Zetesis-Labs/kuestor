import { App } from "@/App"
import { clearCache } from "@/lib/api"

import { simular, type Simulacion } from "./servidor"

export type PropiedadesDePantalla = Simulacion & { ruta: string }

export function prepararPantalla({
  ruta,
  ...simulacion
}: PropiedadesDePantalla) {
  simular(simulacion)
  clearCache()
  const { pathname, search } = window.location
  window.history.replaceState(null, "", `${pathname}${search}${ruta}`)
}

export function Pantalla({
  ruta,
  sinSesion,
  proveedor,
}: PropiedadesDePantalla) {
  return <App key={`${ruta}|${sinSesion ?? ""}|${proveedor ?? ""}`} />
}
