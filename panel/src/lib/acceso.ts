export type ObligadoDeSesion = {
  id: string
  nif: string
  nombre: string
  rol: string
}

export type Sesion = {
  usuario: { id: string; correo: string; nombre: string }
  obligados: ObligadoDeSesion[]
  obligado_activo: string
}

export function obligadoActivo(sesion: Sesion): ObligadoDeSesion | null {
  return (
    sesion.obligados.find((item) => item.id === sesion.obligado_activo) ?? null
  )
}

export function etiquetaUsuario(sesion: Sesion) {
  return sesion.usuario.nombre.trim() || sesion.usuario.correo
}

export function necesitaSelector(sesion: Sesion) {
  return sesion.obligados.length > 1
}

export function etiquetaObligado(obligado: ObligadoDeSesion) {
  return `${obligado.nombre} (${obligado.nif})`
}

const AVISOS_DE_ENTRADA: Record<string, string> = {
  "sin-cuenta":
    "Esa cuenta no tiene usuario en Kuestor: pide que te den de alta con el mismo correo.",
  proveedor:
    "El proveedor de identidad no responde. Prueba más tarde o entra con tu contraseña.",
  fallo: "No se pudo completar la entrada. Vuelve a intentarlo.",
}

export function avisoDeEntrada(busqueda: string): string | null {
  const codigo = new URLSearchParams(busqueda).get("entrada")
  if (!codigo) return null
  return AVISOS_DE_ENTRADA[codigo] ?? AVISOS_DE_ENTRADA.fallo
}
