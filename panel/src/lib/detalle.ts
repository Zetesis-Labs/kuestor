export type Almacen = Pick<Storage, "getItem" | "setItem">

const PREFIJO = "kuestor.detalle."

function almacenLocal(): Almacen | undefined {
  try {
    return globalThis.localStorage
  } catch {
    return undefined
  }
}

// leerDetalle dice si el visitante dejó abierto un bloque de detalle; sin almacenamiento disponible vale lo de por
// defecto.
export function leerDetalle(
  clave: string,
  porDefecto = false,
  almacen: Almacen | undefined = almacenLocal()
) {
  try {
    const valor = almacen?.getItem(PREFIJO + clave)
    return valor === null || valor === undefined ? porDefecto : valor === "1"
  } catch {
    return porDefecto
  }
}

// guardarDetalle recuerda en este navegador si un bloque de detalle queda abierto; si no se puede guardar, no pasa nada.
export function guardarDetalle(
  clave: string,
  abierto: boolean,
  almacen: Almacen | undefined = almacenLocal()
) {
  try {
    almacen?.setItem(PREFIJO + clave, abierto ? "1" : "0")
  } catch {
    return
  }
}
