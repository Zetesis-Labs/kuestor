import { describe, expect, it } from "vitest"

import { datosCambiados } from "./importar.ts"

describe("resumen de Importar ahora", () => {
  it("vuelve a leer con una importación nueva o con los datos regenerados", () => {
    expect(
      datosCambiados(["Importación del 2026-10-23: 3 registros nuevos."])
    ).toBe(true)
    expect(
      datosCambiados([
        "Sin exportaciones nuevas: la última importación sigue siendo la del 2026-10-22.",
        "Datos regenerados con el criterio actual: cambian 9 ficheros de datos/.",
      ])
    ).toBe(true)
    expect(
      datosCambiados([
        "Sin exportaciones nuevas: la última importación sigue siendo la del 2026-10-22.",
      ])
    ).toBe(false)
  })
})
