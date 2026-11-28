import { describe, expect, it } from "vitest"

import type { QueueItem } from "./queue.ts"
import {
  accionPrincipal,
  comoQuedo,
  pendientesEnOrden,
  queOcurre,
  tituloLlano,
} from "./revision-sencilla.ts"

const item = (parcial: Partial<QueueItem>): QueueItem => ({
  objeto: "aviso",
  clave: "k",
  gravedad: "media",
  ejercicio: 2025,
  periodo: "1T",
  modelo: "303",
  titulo: "303 2025 · 1T",
  detalle:
    "Casilla 36 (Resultado de la liquidación): declarado 0,00 €, según el libro -41,17 €.",
  fecha: "",
  estado: "casilla_difiere",
  desde: "",
  huella: "h",
  tratamiento: null,
  desfasado: false,
  ...parcial,
})

describe("revisión sencilla", () => {
  it("deja solo lo abierto, lo grave y lo reciente primero", () => {
    const lista = pendientesEnOrden([
      item({ clave: "vieja", ejercicio: 2023, gravedad: "alta" }),
      item({ clave: "media", ejercicio: 2026 }),
      item({
        clave: "aceptada",
        gravedad: "alta",
        tratamiento: {
          objeto: "aviso",
          clave: "aceptada",
          estado: "aceptada",
          nota: "",
          huella: "h",
          actualizado_el: "2026-10-21",
          historial: [],
        },
      }),
      item({ clave: "nueva", ejercicio: 2025, gravedad: "alta" }),
    ])
    expect(lista.map((x) => x.clave)).toEqual(["nueva", "vieja", "media"])
  })

  it("nombra la declaración en llano y dice qué pide", () => {
    const justificante = item({
      objeto: "presentacion",
      estado: "sin_justificante",
      modelo: "390",
      periodo: "ANUAL",
      detalle: "Presentada, pero…",
    })
    expect(tituloLlano(justificante)).toBe("Resumen anual del IVA de 2025")
    expect(queOcurre(justificante)).toContain("Falta el justificante")
    expect(accionPrincipal(justificante)).toEqual({
      tipo: "subir",
      etiqueta: "Subir el justificante",
    })
    const diferencia = item({ periodo: "390", modelo: "390" })
    expect(tituloLlano(diferencia)).toBe("Resumen anual del IVA de 2025")
    expect(queOcurre(diferencia)).toMatch(
      /^Lo presentado no coincide con tu libro\. Casilla 36/
    )
    expect(accionPrincipal(diferencia).etiqueta).toBe("Ver la diferencia")
    expect(
      tituloLlano(item({ objeto: "justificante", titulo: "Gasto A1 · Tienda" }))
    ).toBe("Gasto A1 · Tienda")
  })

  it("recuerda lo que decidiste y avisa si ha cambiado", () => {
    const tratamiento = {
      objeto: "aviso" as const,
      clave: "k",
      estado: "pendiente" as const,
      nota: "",
      huella: "h",
      actualizado_el: "2026-10-21",
      historial: [],
    }
    expect(comoQuedo(item({}))).toBeNull()
    expect(comoQuedo(item({ tratamiento }))).toBe(
      "El 21/10/2026 lo dejaste para luego."
    )
    expect(comoQuedo(item({ tratamiento, desfasado: true }))).toContain(
      "vuelve a decidir"
    )
  })
})
