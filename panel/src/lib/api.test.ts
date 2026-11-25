import { describe, expect, it } from "vitest"

import { fileUrl } from "./api.ts"

describe("fileUrl", () => {
  it("codifica cada segmento de la ruta bajo /archivo/", () => {
    expect(fileUrl("facturas-compra/ Pantalla.pdf")).toBe(
      "/archivo/facturas-compra/%20Pantalla.pdf"
    )
    expect(fileUrl("facturas-compra/010203/1/25/000111 Gasolinera.pdf")).toBe(
      "/archivo/facturas-compra/010203/1/25/000111%20Gasolinera.pdf"
    )
  })
})
