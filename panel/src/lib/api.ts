import type { Sesion } from "./acceso.ts"
import type { AgentesDelPanel, SolicitudDeAgente } from "./agentes.ts"
import { cuerpoSubida, type RespuestaSubida } from "./subida.ts"
import type { DataIndex, Sources } from "./types.ts"

export function fileUrl(path: string) {
  return "/archivo/" + path.split("/").map(encodeURIComponent).join("/")
}

export const SIN_SESION = "kuestor:sin-sesion"

function avisarSinSesion() {
  window.dispatchEvent(new Event(SIN_SESION))
}

const cache = new Map<string, Promise<unknown>>()

const MOTIVO = "X-Kuestor-Motivo"
const SIN_CONSULTA_LROE = "sin-consulta-lroe"

async function falloDe(response: Response, sinExplicacion: string) {
  const tipo = response.headers.get("Content-Type") ?? ""
  const texto = tipo.includes("text/html") ? "" : (await response.text()).trim()
  return new ApiError(
    response.status,
    texto || `${sinExplicacion} (error ${response.status})`,
    response.headers.get(MOTIVO)
  )
}

async function fetchFile(path: string, as: "json" | "text") {
  const response = await fetch(fileUrl(path))
  if (response.status === 401) avisarSinSesion()
  if (!response.ok) throw await falloDe(response, `No se pudo cargar ${path}`)
  return as === "json" ? response.json() : response.text()
}

function cached<T>(path: string, as: "json" | "text") {
  const key = `${as}:${path}`
  if (!cache.has(key)) {
    const request = fetchFile(path, as)
    request.catch(() => cache.delete(key))
    cache.set(key, request)
  }
  return cache.get(key) as Promise<T>
}

export function clearCache() {
  cache.clear()
}

export function getJson<T>(path: string) {
  return cached<T>(path, "json")
}

export function getText(path: string) {
  return cached<string>(path, "text")
}

export function loadIndex() {
  return getJson<DataIndex>("datos/indice.json")
}

export async function loadSources(path: string) {
  return (await getJson<{ fuentes: Sources }>(path)).fuentes
}

export async function loadRecords<T>(path: string) {
  return (await getJson<{ registros: T[] }>(path)).registros
}

export async function fetchJson<T>(path: string) {
  return (await fetchFile(path, "json")) as T
}

const PANEL_HEADER = { "X-Archivo-Panel": "1" }

async function post<T>(path: string, init: RequestInit) {
  const response = await fetch(fileUrl(path), { method: "POST", ...init })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok) throw await falloDe(response, "La operación no se completó")
  return (await response.json()) as T
}

export class ApiError extends Error {
  status: number
  motivo: string | null

  constructor(status: number, message: string, motivo: string | null = null) {
    super(message)
    this.status = status
    this.motivo = motivo
  }
}

export function esSinConsultaLroe(fallo: unknown) {
  return fallo instanceof ApiError && fallo.motivo === SIN_CONSULTA_LROE
}

export function postJson<T>(path: string, body: unknown) {
  return post<T>(path, {
    headers: { "Content-Type": "application/json", ...PANEL_HEADER },
    body: JSON.stringify(body),
  })
}

export function postForm<T>(path: string, form: FormData) {
  return post<T>(path, { headers: PANEL_HEADER, body: form })
}

export async function subirFichero(destino: string, fichero: File) {
  const response = await fetch("/ficheros/subir", {
    method: "POST",
    headers: PANEL_HEADER,
    credentials: "same-origin",
    body: cuerpoSubida(destino, fichero),
  })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok)
    throw await falloDe(response, `No se pudo subir ${fichero.name}`)
  return (await response.json()) as RespuestaSubida
}

export function borrar<T>(path: string) {
  return post<T>(path, { method: "DELETE", headers: PANEL_HEADER })
}

async function acceso(path: string, init: RequestInit) {
  const response = await fetch(`/acceso/${path}`, {
    credentials: "same-origin",
    ...init,
  })
  if (!response.ok) {
    const texto = (await response.text()).trim()
    throw new AccesoError(response.status, texto)
  }
  return response
}

export class AccesoError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export async function cargarSesion() {
  return (await (await acceso("sesion", {})).json()) as Sesion
}

function postAcceso(path: string, body?: unknown) {
  return acceso(path, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...PANEL_HEADER },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export async function proveedorDeIdentidad() {
  const response = await fetch("/acceso/oidc", { credentials: "same-origin" })
  if (!response.ok) return null
  return ((await response.json()) as { nombre: string }).nombre
}

export async function entrar(correo: string, contrasena: string) {
  return (await (
    await postAcceso("entrar", { correo, contrasena })
  ).json()) as Sesion
}

export async function configurarInstanciaLocal(datos: {
  token: string
  nif: string
  nombre: string
  correo: string
  contrasena: string
}) {
  await postAcceso("alta-local", datos)
}

export async function salir() {
  await postAcceso("salir")
}

export async function cambiarObligado(obligadoId: string) {
  return (await (
    await postAcceso("obligado", { obligado_id: obligadoId })
  ).json()) as Sesion
}

export type DisponibilidadCopia = {
  disponible: boolean
  motivo: string
  minimo: number
}

export async function disponibilidadCopia() {
  const response = await fetch("/copia", { credentials: "same-origin" })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok)
    throw await falloDe(
      response,
      "No se pudo saber si la copia está disponible"
    )
  return (await response.json()) as DisponibilidadCopia
}

export async function prepararCopia(contrasena: string) {
  const response = await fetch("/copia/preparar", {
    method: "POST",
    credentials: "same-origin",
    headers: { "Content-Type": "application/json", ...PANEL_HEADER },
    body: JSON.stringify({ contrasena }),
  })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok)
    throw await falloDe(response, "No se pudo preparar la copia")
  return ((await response.json()) as { descarga: string }).descarga
}

async function pedirAgentes<T>(ruta: string, init: RequestInit = {}) {
  const response = await fetch(ruta, {
    credentials: "same-origin",
    ...init,
    headers: { ...PANEL_HEADER, ...init.headers },
  })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok)
    throw await falloDe(response, "No se pudo completar la operación")
  return (await response.json()) as T
}

export function cargarAgentes() {
  return pedirAgentes<AgentesDelPanel>("/acceso/agentes")
}

export function retirarAgente(id: string) {
  return pedirAgentes<AgentesDelPanel>(
    `/acceso/agentes/${encodeURIComponent(id)}`,
    { method: "DELETE" }
  )
}

export function activarAgentesLocales() {
  return pedirAgentes<AgentesDelPanel>("/acceso/agentes/local", {
    method: "POST",
  })
}

export function solicitudDeAgente(consulta: string) {
  return pedirAgentes<SolicitudDeAgente>(`/oauth/solicitud?${consulta}`)
}

export async function decidirSobreAgente(consulta: string, permitir: boolean) {
  const respuesta = await pedirAgentes<{ destino: string }>("/oauth/decidir", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ consulta, permitir }),
  })
  return respuesta.destino
}

export type Interpretacion = {
  ruta: string
  huella: string
  texto: string
  autor: { correo: string; agente: string }
  escrita_el: string
}

function urlInterpretacion(ruta: string) {
  return `${fileUrl("interpretaciones")}?ruta=${encodeURIComponent(ruta)}`
}

export async function leerInterpretacion(ruta: string) {
  const response = await fetch(urlInterpretacion(ruta), {
    credentials: "same-origin",
  })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok)
    throw await falloDe(response, "No se pudo leer la interpretación")
  const cuerpo = (await response.json()) as {
    interpretacion: Interpretacion | null
  }
  return cuerpo.interpretacion
}

export async function borrarInterpretacion(ruta: string) {
  const response = await fetch(urlInterpretacion(ruta), {
    method: "DELETE",
    headers: PANEL_HEADER,
    credentials: "same-origin",
  })
  if (response.status === 401) avisarSinSesion()
  if (!response.ok)
    throw await falloDe(response, "No se pudo borrar la interpretación")
}
