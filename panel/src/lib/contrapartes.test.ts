import { describe, expect, it } from "vitest"

import { contrapartes, porcentaje } from "./contrapartes.ts"
import type { Anotacion } from "./lroe.ts"

const a = (parcial: Partial<Anotacion>): Anotacion => ({
  id: "x",
  tipo: "gasto",
  fecha: "2025-03-01",
  subcapitulo: "2.1",
  numero: "1",
  contraparte: "PROVEEDOR UNO",
  nif: "B11111111",
  concepto: null,
  correcta: true,
  baseCentimos: 10000,
  cuotaCentimos: 2100,
  deducibleCentimos: 2100,
  retencionCentimos: 0,
  gastoIrpfCentimos: 0,
  totalCentimos: 12100,
  ...parcial,
})

describe("contrapartes", () => {
  it("agrupa por NIF, toma el nombre que más se repite en el LROE y ordena por base", () => {
    const r = contrapartes(
      [
        a({ id: "1" }),
        a({ id: "2", contraparte: "Proveedor uno sl", baseCentimos: 5000, totalCentimos: 6050 }),
        a({ id: "6", baseCentimos: 0, totalCentimos: 0 }),
        a({ id: "3", nif: "B22222222", contraparte: "DOS", baseCentimos: 30000 }),
        a({ id: "4", nif: null, contraparte: "Sin NIF", baseCentimos: 100 }),
        a({ id: "5", nif: null, contraparte: "sin nif", baseCentimos: 100 }),
      ],
      "gasto"
    )
    expect(r.lista.map((c) => [c.nombre, c.n, c.baseCentimos])).toEqual([
      ["DOS", 1, 30000],
      ["PROVEEDOR UNO", 3, 15000],
      ["Sin NIF", 2, 200],
    ])
    expect(r.lista[1].totalCentimos).toBe(18150)
    expect(r.totalCentimos).toBe(45200)
    expect(r.otros).toBeNull()
  })

  it("descarta anuladas, el otro tipo y los gastos sin factura", () => {
    const r = contrapartes(
      [
        a({ id: "1", correcta: false }),
        a({ id: "2", tipo: "ingreso", nif: "F1", contraparte: "Cliente" }),
        a({ id: "3", subcapitulo: "2.2", nif: null, contraparte: "64201 - RETA" }),
      ],
      "gasto"
    )
    expect(r.lista).toEqual([])
    expect(contrapartes([a({ id: "2", tipo: "ingreso", nif: "F1", contraparte: "Cliente" })], "ingreso").lista[0].nombre).toBe("Cliente")
  })

  it("pliega la cola en «Otros» a partir del máximo", () => {
    const r = contrapartes(
      [1, 2, 3, 4].map((i) =>
        a({ id: String(i), nif: `B${i}`, contraparte: `P${i}`, baseCentimos: i * 100 })
      ),
      "gasto",
      2
    )
    expect(r.lista.map((c) => c.nombre)).toEqual(["P4", "P3"])
    expect(r.otros).toMatchObject({ nombre: "Otros (2)", n: 2, baseCentimos: 300 })
  })

  it("calcula porcentajes con un decimal", () => {
    expect(porcentaje(1, 3)).toBe(33.3)
    expect(porcentaje(1, 0)).toBe(0)
  })
})
