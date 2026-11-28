import { describe, expect, it } from "vitest"

import { humanize, isTable, leaf } from "./json-view.ts"

describe("humanize", () => {
  it("convierte claves en etiquetas legibles", () => {
    expect(humanize("ultimo_periodo_verificado")).toBe(
      "Ultimo periodo verificado"
    )
    expect(humanize("importe_eur")).toBe("Importe")
  })
})

describe("leaf", () => {
  it("formatea importes, fechas, booleanos y vacíos", () => {
    expect(leaf("importe_eur", "3412.60")).toEqual({
      kind: "money",
      text: expect.stringMatching(/3\.412,60/),
    })
    expect(leaf("fecha_presentacion", "2026-10-18")).toEqual({
      kind: "date",
      text: "18/10/2026",
    })
    expect(leaf("activo", true)).toEqual({ kind: "text", text: "Sí" })
    expect(leaf("remanente_eur", null)).toEqual({ kind: "empty", text: "—" })
  })

  it("reconoce rutas del repositorio para poder abrirlas", () => {
    expect(leaf("ruta", "originales/bizkaia/2600000001.pdf")).toEqual({
      kind: "path",
      text: "originales/bizkaia/2600000001.pdf",
    })
  })
})

describe("isTable", () => {
  it("muestra como tabla las listas de objetos planos", () => {
    expect(isTable([{ a: 1, b: "x" }, { a: 2 }])).toBe(true)
    expect(isTable([{ a: { b: 1 } }])).toBe(false)
    expect(isTable(["a", "b"])).toBe(false)
    expect(isTable([])).toBe(false)
  })
})
