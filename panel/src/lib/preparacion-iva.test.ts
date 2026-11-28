import { expect, it } from "vitest"
import { importeManualIVA } from "./preparacion-iva.ts"

it("conserva céntimos, negativos y ceros manuales sin coma flotante", () => {
  expect(importeManualIVA(" 0 ")).toBe("0.00")
  expect(importeManualIVA("-27,77")).toBe("-27.77")
  expect(importeManualIVA("9.1")).toBe("9.10")
  expect(importeManualIVA("9999999999999,99")).toBe("9999999999999.99")
})

it("rechaza precisión perdida, notación exponencial y separadores ambiguos", () => {
  for (const valor of ["", "1.001", "1e3", "1.000,00", "0,001", "NaN"])
    expect(() => importeManualIVA(valor)).toThrow()
})
