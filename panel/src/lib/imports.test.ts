import { describe, expect, it } from "vitest"

import { hasChanges, recordLabel } from "./imports.ts"

describe("recordLabel", () => {
  it("lee la clave del LROE y la contraparte según el tipo", () => {
    expect(recordLabel("gasto|B123|12345678Z|S|77|ref|2026-02-03#2")).toEqual({
      tipo: "Gasto",
      numero: "S77",
      contraparte: "B123",
      fecha: "2026-02-03",
      repeticion: 2,
    })
    expect(
      recordLabel("ingreso|12345678Z|B999||5||2025-01-01").contraparte
    ).toBe("B999")
    expect(recordLabel("bien|12345678Z|||||2023-09-09").numero).toBe("")
  })
})

describe("hasChanges", () => {
  it("solo hay cambios si alguna lista tiene elementos", () => {
    expect(hasChanges({ nuevos: [], desaparecidos: [], modificados: [] })).toBe(
      false
    )
    expect(
      hasChanges({ nuevos: ["k"], desaparecidos: [], modificados: [] })
    ).toBe(true)
    expect(hasChanges(undefined)).toBe(false)
  })
})
