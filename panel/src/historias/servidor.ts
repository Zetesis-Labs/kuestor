import { ficheroDeRespuesta } from "./nombres"

const capturadas = import.meta.glob<string>("./instancia/**/*", {
  query: "?raw",
  import: "default",
  eager: true,
})

const TIPOS: Record<string, string> = {
  json: "application/json",
  csv: "text/csv; charset=utf-8",
  xml: "application/xml",
  txt: "text/plain; charset=utf-8",
}

export type Simulacion = {
  sinSesion?: boolean
  proveedor?: string
}

let simulacion: Simulacion = {}

export function simular(nueva: Simulacion) {
  simulacion = nueva
}

function texto(estado: number, cuerpo: string) {
  return new Response(cuerpo, {
    status: estado,
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  })
}

function json(cuerpo: unknown) {
  return new Response(JSON.stringify(cuerpo), {
    status: 200,
    headers: { "Content-Type": "application/json" },
  })
}

function atender(url: URL, metodo: string) {
  if (url.pathname === "/acceso/sesion" && simulacion.sinSesion)
    return texto(401, "Sin sesión")
  if (url.pathname === "/acceso/oidc")
    return simulacion.proveedor
      ? json({ nombre: simulacion.proveedor })
      : texto(404, "Sin proveedor de identidad")
  if (metodo !== "GET")
    return texto(
      403,
      "Esto es una demostración con datos inventados: aquí no se guarda ni se envía nada."
    )
  const fichero = ficheroDeRespuesta(url.pathname, url.search.slice(1))
  const cuerpo = capturadas[`./instancia/${fichero}`]
  if (cuerpo === undefined)
    return texto(404, "No está en la instancia de demostración")
  const extension = fichero.split(".").pop() ?? ""
  return new Response(cuerpo, {
    status: 200,
    headers: { "Content-Type": TIPOS[extension] ?? "text/plain" },
  })
}

const PROPIAS = ["/archivo/", "/acceso/", "/ficheros/"]

export function instalarServidor() {
  const original = window.fetch.bind(window)
  window.fetch = async (entrada, opciones) => {
    const peticion = new Request(entrada, opciones)
    const url = new URL(peticion.url)
    const propia =
      url.origin === window.location.origin &&
      PROPIAS.some((prefijo) => url.pathname.startsWith(prefijo))
    if (!propia) return original(entrada, opciones)
    return atender(url, peticion.method.toUpperCase())
  }
}
