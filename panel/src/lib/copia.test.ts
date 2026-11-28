import { describe, expect, it } from "vitest"

import { problemaDeContrasena } from "./copia.ts"

describe("problemaDeContrasena", () => {
  it("exige el mínimo en caracteres, no en bytes", () => {
    expect(problemaDeContrasena("corta", "corta", 10)).toBe(
      "La contraseña necesita al menos 10 caracteres."
    )
    expect(problemaDeContrasena("ñandú€€€€€", "ñandú€€€€€", 10)).toBeNull()
  })

  it("pide que las dos coincidan", () => {
    expect(problemaDeContrasena("una frase larga", "una frase larg", 10)).toBe(
      "Las dos contraseñas no coinciden."
    )
    expect(
      problemaDeContrasena("una frase larga", "una frase larga", 10)
    ).toBeNull()
  })
})
