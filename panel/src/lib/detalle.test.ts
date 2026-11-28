import { describe, expect, it } from "vitest"

import { guardarDetalle, leerDetalle, type Almacen } from "./detalle.ts"

function memoria(): Almacen {
  const datos = new Map<string, string>()
  return {
    getItem: (clave) => datos.get(clave) ?? null,
    setItem: (clave, valor) => void datos.set(clave, valor),
  }
}

describe("detalle recordado", () => {
  it("recuerda si un bloque quedó abierto", () => {
    const almacen = memoria()
    expect(leerDetalle("iva", false, almacen)).toBe(false)
    guardarDetalle("iva", true, almacen)
    expect(leerDetalle("iva", false, almacen)).toBe(true)
    guardarDetalle("iva", false, almacen)
    expect(leerDetalle("iva", true, almacen)).toBe(false)
  })

  it("sin almacenamiento o con uno que falla vale lo de por defecto", () => {
    const roto: Almacen = {
      getItem: () => {
        throw new Error("bloqueado")
      },
      setItem: () => {
        throw new Error("bloqueado")
      },
    }
    expect(leerDetalle("iva", true, undefined)).toBe(true)
    expect(leerDetalle("iva", false, roto)).toBe(false)
    expect(() => guardarDetalle("iva", true, roto)).not.toThrow()
  })
})
