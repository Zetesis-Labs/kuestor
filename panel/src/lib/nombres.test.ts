import { describe, expect, it } from "vitest"

import { codigoDeclaracion, nombreCorto, nombreDeclaracion } from "./nombres.ts"

describe("nombres llanos de las declaraciones", () => {
  it("dice qué es cada declaración sin el código del modelo", () => {
    expect(
      nombreDeclaracion({ modelo: "303", periodo: "1T", ejercicio: 2026 })
    ).toBe("IVA del primer trimestre de 2026")
    expect(
      nombreDeclaracion({ modelo: "390", periodo: "ANUAL", ejercicio: 2025 })
    ).toBe("Resumen anual del IVA de 2025")
    expect(
      nombreDeclaracion({ modelo: "IRPF", periodo: "ANUAL", ejercicio: 2025 })
    ).toBe("Renta de 2025")
    expect(
      nombreDeclaracion({ modelo: "349", periodo: "03", ejercicio: 2026 })
    ).toBe("Operaciones con la UE de marzo de 2026")
    expect(
      nombreDeclaracion({ modelo: "349", periodo: "2T", ejercicio: 2026 })
    ).toBe("Operaciones con la UE del segundo trimestre de 2026")
  })

  it("deja el código del modelo para quien lo busque", () => {
    expect(codigoDeclaracion({ modelo: "303", periodo: "1T" })).toBe("303 · 1T")
    expect(codigoDeclaracion({ modelo: "390", periodo: "ANUAL" })).toBe("390")
    expect(codigoDeclaracion({ modelo: "390", periodo: "390" })).toBe("390")
    expect(codigoDeclaracion({ modelo: "IRPF", periodo: "ANUAL" })).toBe(
      "Renta"
    )
  })
})

describe("nombreCorto", () => {
  it("cabe en la línea del ejercicio", () => {
    expect(nombreCorto({ modelo: "303", periodo: "1T" })).toBe("IVA 1T")
    expect(nombreCorto({ modelo: "390", periodo: "ANUAL" })).toBe(
      "Resumen del IVA"
    )
    expect(nombreCorto({ modelo: "IRPF", periodo: "ANUAL" })).toBe("Renta")
  })
})
