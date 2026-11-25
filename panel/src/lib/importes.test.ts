import { describe, expect, it } from "vitest"

import { formatEuros, toCents } from "./importes.ts"

describe("toCents", () => {
  it("convierte importes decimales sin errores de coma flotante", () => {
    expect(toCents("618.37")).toBe(61837)
    expect(toCents("-49.99")).toBe(-4999)
    expect(toCents("0.10")).toBe(10)
    expect(toCents(null)).toBe(0)
  })
})

describe("formatEuros", () => {
  it("formatea céntimos en euros con convención española", () => {
    expect(formatEuros(61837).replace(/\s/g, " ")).toBe("618,37 €")
    expect(formatEuros(-124999).replace(/\s/g, " ")).toBe("-1.249,99 €")
    expect(formatEuros(550735).replace(/\s/g, " ")).toBe("5.507,35 €")
  })
})
