export const CLAVE_AUTORIZACION = "kuestor:autorizar"

const PREFIJO_AUTORIZACION = "#autorizar="

export type Agente = {
  id: string
  nombre: string
  creado_el: string
  ultima_vez: string
  caduca_el: string
}

export type AgenteLocal = {
  id?: string
  orden: string
  argumentos: string[]
}

export type AgentesDelPanel = {
  agentes: Agente[]
  modo: "oauth" | "local" | ""
  direccion?: string
  local?: AgenteLocal
}

export type SolicitudDeAgente = {
  cliente: string
  vuelve_a: string
  valida: boolean
}

export function olvidarAutorizacion() {
  sessionStorage.removeItem(CLAVE_AUTORIZACION)
}

export function consultaDeAutorizacion(hash: string): string | null {
  if (!hash.startsWith(PREFIJO_AUTORIZACION)) return null
  try {
    const consulta = decodeURIComponent(hash.slice(PREFIJO_AUTORIZACION.length))
    return new URLSearchParams(consulta).get("client_id") ? consulta : null
  } catch {
    return null
  }
}

export function configuracionClaudeDesktop(local: AgenteLocal) {
  return JSON.stringify(
    {
      mcpServers: { kuestor: { command: local.orden, args: local.argumentos } },
    },
    null,
    2
  )
}

function entreComillas(valor: string) {
  return `"${valor.replace(/(["\\$`])/g, "\\$1")}"`
}

export function ordenClaudeCode(local: AgenteLocal) {
  return ["claude mcp add kuestor --", local.orden, ...local.argumentos]
    .map((parte, indice) => (indice === 0 ? parte : entreComillas(parte)))
    .join(" ")
}

export function agentesAjenos(lista: AgentesDelPanel) {
  return lista.agentes.filter((agente) => agente.id !== lista.local?.id)
}
