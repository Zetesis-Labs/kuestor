import { expect, it } from "vitest"

import { tituloFichaImpuesto } from "./ficha-impuesto.ts"

it("nombra el período del modelo sin atribuir un 303 al anual ni un 349 a la liquidación de IVA", () => {
  expect(
    tituloFichaImpuesto({ modelo: "303", ejercicio: 2026, periodo: "3T" })
  ).toBe("IVA · julio–septiembre 2026 (Modelo 303)")
  expect(
    tituloFichaImpuesto({ modelo: "390", ejercicio: 2026, periodo: "ANUAL" })
  ).toBe("IVA anual 2026 (Modelo 390)")
  expect(
    tituloFichaImpuesto({ modelo: "349", ejercicio: 2026, periodo: "02" })
  ).toBe("Operaciones intracomunitarias · febrero 2026 (Modelo 349)")
})
