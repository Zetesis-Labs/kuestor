import { App } from "@/App"
import { clearCache } from "@/lib/api"

import type { PantallaDelPanel } from "./pantallas"
import { darPasos } from "./pasos"
import { simular, type Simulacion } from "./servidor"

export type PropiedadesDePantalla = Simulacion & PantallaDelPanel

function simulacionDe(p: PropiedadesDePantalla): Simulacion {
  return {
    sinSesion: p.sinSesion,
    proveedor: p.proveedor,
    rol: p.rol,
    otroObligado: p.otroObligado,
    fallan: p.fallan,
    sinConsultaLroe: p.sinConsultaLroe,
    sinEjercicios: p.sinEjercicios,
    sinCertificado: p.sinCertificado,
  }
}

export function prepararPantalla(propiedades: PropiedadesDePantalla) {
  simular(simulacionDe(propiedades))
  clearCache()
  window.localStorage.clear()
  delete document.body.dataset.pasos
  const url = new URL(window.location.href)
  url.searchParams.delete("entrada")
  for (const [clave, valor] of new URLSearchParams(propiedades.consulta ?? ""))
    url.searchParams.set(clave, valor)
  window.history.replaceState(
    null,
    "",
    `${url.pathname}${url.search}${propiedades.ruta}`
  )
}

export function Pantalla(propiedades: PropiedadesDePantalla) {
  const clave = JSON.stringify([
    propiedades.ruta,
    propiedades.consulta,
    simulacionDe(propiedades),
  ])
  return <App key={clave} />
}

export const HISTORIA_DE_PANTALLA = {
  component: Pantalla,
  tags: ["!autodocs"],
  parameters: { layout: "fullscreen" },
  beforeEach: ({ args }: { args: PropiedadesDePantalla }) =>
    prepararPantalla(args),
  play: ({ args }: { args: PropiedadesDePantalla }) => darPasos(args.pasos),
}
