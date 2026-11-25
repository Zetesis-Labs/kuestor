import { expect, it } from "vitest"

import { agruparPorAsunto } from "./asuntos.ts"
import type { QueueItem } from "./queue.ts"

const aviso = (
  clave: string,
  overrides: Partial<QueueItem> = {}
): QueueItem => ({
  objeto: "aviso",
  clave,
  gravedad: "alta",
  ejercicio: 2026,
  periodo: "3T",
  modelo: "303",
  casilla: clave,
  titulo: "303 2026 · 3T",
  detalle: `Casilla ${clave}`,
  fecha: "",
  estado: "casilla_difiere",
  desde: "",
  huella: clave,
  tratamiento: null,
  desfasado: false,
  ...overrides,
})

it("reúne solo avisos con familia acreditada y mismos modelo, ejercicio, período, código e impacto", () => {
  const casilla74 = aviso("74", {
    impacto: "desglose",
    grupo_comparacion: "gastos",
  })
  const casilla82 = aviso("82", {
    impacto: "desglose",
    grupo_comparacion: "gastos",
    gravedad: "media",
    tratamiento: {
      objeto: "aviso",
      clave: "82",
      estado: "aceptada",
      nota: "revisada",
      huella: "vieja",
      actualizado_el: "2026-10-24",
      historial: [],
    },
    desfasado: true,
  })
  const otroPeriodo = aviso("75", {
    periodo: "2T",
    grupo_comparacion: "gastos",
  })
  const otroCodigo = aviso("76", {
    estado: "casilla_sin_recomponer",
    grupo_comparacion: "gastos",
  })
  const otroModelo = aviso("77", { modelo: "390", grupo_comparacion: "gastos" })
  const sinImporte = aviso("80", {
    impacto: "sin_determinar",
    grupo_comparacion: "gastos",
  })
  const compras = aviso("81", {
    impacto: "desglose",
    grupo_comparacion: "compras",
  })
  const sinFamilia = aviso("83", { impacto: "desglose" })
  const factura = aviso("factura-1", { objeto: "factura" })

  const asuntos = agruparPorAsunto([
    casilla74,
    otroPeriodo,
    casilla82,
    otroCodigo,
    otroModelo,
    factura,
    sinImporte,
    compras,
    sinFamilia,
  ])

  expect(
    asuntos.map((asunto) => asunto.elementos.map((item) => item.clave))
  ).toEqual([
    ["74", "82"],
    ["75"],
    ["76"],
    ["77"],
    ["factura-1"],
    ["80"],
    ["81"],
    ["83"],
  ])
  expect(asuntos[0].impacto).toBe("desglose")
  expect(asuntos[0].grupoComparacion).toBe("gastos")
  expect(asuntos[0].gravedad).toBe("alta")
  expect(asuntos[0].abiertos).toBe(2)
  expect(asuntos[0].elementos[1]).toBe(casilla82)
})
