import { ficheroDeRespuesta } from "./nombres"

const capturadas = import.meta.glob<string>(
  "./instancia/**/*.{json,csv,xml,txt}",
  { query: "?raw", import: "default", eager: true }
)

const documentos = import.meta.glob<string>(
  "./instancia/**/*.{pdf,png,jpg,jpeg}",
  { query: "?url", import: "default", eager: true }
)

const TIPOS: Record<string, string> = {
  json: "application/json",
  csv: "text/csv; charset=utf-8",
  xml: "application/xml",
  txt: "text/plain; charset=utf-8",
}

export type Simulacion = {
  sinSesion?: boolean
  proveedor?: string
  rol?: "titular" | "colaborador" | "lectura"
  otroObligado?: boolean
  fallan?: string[]
  sinConsultaLroe?: boolean
  sinEjercicios?: boolean
  sinCertificado?: boolean
}

const REVISIONES_DEL_LIBRO = [
  "/archivo/lroe/ajustes/",
  "/archivo/lroe/gastos-sin-factura/",
  "/archivo/lroe/bienes/",
]

type SesionCapturada = {
  obligados: { id: string; nif: string; nombre: string; rol: string }[]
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

function sesion(cuerpo: string) {
  const capturada = JSON.parse(cuerpo) as SesionCapturada
  const obligados = capturada.obligados.map((obligado) => ({
    ...obligado,
    rol: simulacion.rol ?? obligado.rol,
  }))
  if (simulacion.otroObligado)
    obligados.push({
      id: "00000000-0000-7000-8000-000000000002",
      nif: "00000001R",
      nombre: "Jon Ejemplo Demo",
      rol: "lectura",
    })
  return { ...capturada, obligados }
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
  if (
    simulacion.sinConsultaLroe &&
    REVISIONES_DEL_LIBRO.some((ruta) => url.pathname.startsWith(ruta))
  )
    return new Response(
      "Todavía no hay ninguna consulta del LROE de este obligado: sincroniza el libro para ver aquí sus anotaciones",
      {
        status: 409,
        headers: {
          "Content-Type": "text/plain; charset=utf-8",
          "X-Kuestor-Motivo": "sin-consulta-lroe",
        },
      }
    )
  if (simulacion.fallan?.some((ruta) => url.pathname.startsWith(ruta)))
    return texto(500, "Fallo simulado del servidor")
  if (simulacion.sinEjercicios && url.pathname === "/archivo/datos/indice.json")
    return json({ ejercicios: [], conjuntos: [], limites: [] })
  if (simulacion.sinCertificado && url.pathname === "/archivo/lroe/certificado")
    return json({ certificado: null })
  if (simulacion.sinCertificado && url.pathname === "/archivo/lroe/contrasena")
    return json({ guardada: false })
  const fichero = ficheroDeRespuesta(url.pathname, url.search.slice(1))
  const cuerpo = capturadas[`./instancia/${fichero}`]
  if (cuerpo === undefined)
    return texto(404, "No está en la instancia de demostración")
  if (url.pathname === "/acceso/sesion") return json(sesion(cuerpo))
  const extension = fichero.split(".").pop() ?? ""
  return new Response(cuerpo, {
    status: 200,
    headers: { "Content-Type": TIPOS[extension] ?? "text/plain" },
  })
}

const PROPIAS = ["/archivo/", "/acceso/", "/ficheros/", "/copia"]

const SIN_DOCUMENTO =
  "<p style='font:14px system-ui;padding:16px;color:#666'>Este documento no está en la instancia de demostración.</p>"

function documentoDe(direccion: string) {
  const url = new URL(direccion, location.origin)
  return documentos[`./instancia/${ficheroDeRespuesta(url.pathname, "")}`]
}

function enlazarDocumentos() {
  const poner = Element.prototype.setAttribute
  Element.prototype.setAttribute = function (nombre: string, valor: string) {
    const propio =
      (nombre === "src" || nombre === "href") &&
      typeof valor === "string" &&
      valor.startsWith("/archivo/") &&
      this.matches("iframe, img, a")
    if (!propio) return poner.call(this, nombre, valor)
    const documento = documentoDe(valor)
    if (documento) return poner.call(this, nombre, documento)
    if (this instanceof HTMLIFrameElement)
      return poner.call(this, "srcdoc", SIN_DOCUMENTO)
  }
}

export function instalarServidor() {
  enlazarDocumentos()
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
