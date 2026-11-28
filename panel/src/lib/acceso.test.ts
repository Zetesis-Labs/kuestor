import { describe, expect, it } from "vitest"

import {
  avisoDeEntrada,
  etiquetaObligado,
  etiquetaUsuario,
  necesitaSelector,
  obligadoActivo,
  type Sesion,
} from "./acceso.ts"

const sesion = (cambios: Partial<Sesion> = {}): Sesion => ({
  usuario: { id: "u1", correo: "ana@example.com", nombre: "Ana" },
  obligados: [
    { id: "o1", nif: "B111", nombre: "Uno SL", rol: "titular" },
    { id: "o2", nif: "B222", nombre: "Dos SL", rol: "lector" },
  ],
  obligado_activo: "o2",
  ...cambios,
})

describe("obligadoActivo", () => {
  it("devuelve el obligado marcado como activo", () => {
    expect(obligadoActivo(sesion())?.nif).toBe("B222")
  })

  it("devuelve null si el activo no está en la lista", () => {
    expect(obligadoActivo(sesion({ obligado_activo: "x" }))).toBeNull()
    expect(obligadoActivo(sesion({ obligados: [] }))).toBeNull()
  })
})

describe("etiquetaUsuario", () => {
  it("prefiere el nombre", () => {
    expect(etiquetaUsuario(sesion())).toBe("Ana")
  })

  it("usa el correo si el nombre está vacío", () => {
    const vacia = sesion({
      usuario: { id: "u1", correo: "ana@example.com", nombre: "  " },
    })
    expect(etiquetaUsuario(vacia)).toBe("ana@example.com")
  })
})

describe("necesitaSelector", () => {
  it("solo con más de un obligado", () => {
    expect(necesitaSelector(sesion())).toBe(true)
    expect(
      necesitaSelector(sesion({ obligados: [sesion().obligados[0]] }))
    ).toBe(false)
    expect(necesitaSelector(sesion({ obligados: [] }))).toBe(false)
  })
})

describe("etiquetaObligado", () => {
  it("junta nombre y NIF", () => {
    expect(etiquetaObligado(sesion().obligados[0])).toBe("Uno SL (B111)")
  })
})

describe("avisoDeEntrada", () => {
  it("sin código no hay aviso", () => {
    expect(avisoDeEntrada("")).toBeNull()
    expect(avisoDeEntrada("?otra=1")).toBeNull()
  })

  it("explica cada vuelta fallida del proveedor", () => {
    expect(avisoDeEntrada("?entrada=sin-cuenta")).toMatch(/den de alta/)
    expect(avisoDeEntrada("?entrada=proveedor")).toMatch(/no responde/)
    expect(avisoDeEntrada("?entrada=fallo")).toMatch(/Vuelve a intentarlo/)
  })

  it("un código desconocido se trata como fallo", () => {
    expect(avisoDeEntrada("?entrada=raro")).toBe(
      avisoDeEntrada("?entrada=fallo")
    )
  })
})
