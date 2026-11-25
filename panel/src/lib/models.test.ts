import { describe, expect, it } from "vitest"

import {
  boxRows,
  countBySeverity,
  declaredValue,
  resultOf,
  significant,
  yearWarnings,
} from "./models.ts"
import type { Simulation, VatYear } from "./vat.ts"

const simulation: Simulation = {
  modelo: "303",
  casillas: [
    {
      casilla: "07",
      concepto: "Base 21 %",
      importe: "100.00",
      registros: ["v1"],
    },
    {
      casilla: "24",
      concepto: "Deducible",
      importe: "0.00",
      registros: ["c1"],
    },
    { casilla: "36", concepto: "Resultado", importe: "21.00" },
  ],
  gastos_por_tipo: [],
  diferencias: [
    {
      casilla: "24",
      concepto: "Deducible",
      simulado: "0.00",
      declarado: "5.00",
      diferencia: "5.00",
      clase: "difiere",
    },
    {
      casilla: "36",
      concepto: "Resultado",
      simulado: "21.00",
      declarado: "16.00",
      diferencia: "-5.00",
      clase: "arrastre",
    },
  ],
  avisos: [
    { codigo: "casilla_difiere", gravedad: "alta", texto: "24", casilla: "24" },
    { codigo: "casilla_arrastre", gravedad: "media", texto: "36" },
    { codigo: "anulados", gravedad: "baja", texto: "1 anulado" },
  ],
}

const declared = {
  "07": "100.00",
  "24": "5.00",
  "36": "16.00",
  "74": "23.81",
  "99": [
    { pagina: null, valor: "5.00" },
    { pagina: 2, valor: "6.00" },
  ],
}

describe("boxRows", () => {
  it("pone el libro y lo declarado casilla a casilla y añade las solo declaradas al final", () => {
    const rows = boxRows(simulation, declared)
    expect(rows.map((row) => row.casilla)).toEqual([
      "07",
      "24",
      "36",
      "74",
      "99",
    ])
    expect(rows[0]).toMatchObject({
      libro: "100.00",
      declarado: "100.00",
      diferencia: null,
      clase: null,
      registros: ["v1"],
    })
    expect(rows[1]).toMatchObject({
      libro: "0.00",
      declarado: "5.00",
      diferencia: "5.00",
      clase: "difiere",
    })
    expect(rows[3]).toMatchObject({
      libro: null,
      declarado: "23.81",
      soloDeclarada: true,
    })
    expect(rows[4].declarado).toBe("5.00")
  })

  it("sin declaración muestra solo el libro", () => {
    const rows = boxRows(simulation, undefined)
    expect(rows).toHaveLength(3)
    expect(rows[1].declarado).toBeNull()
  })
})

describe("declaredValue", () => {
  it("toma el primer valor cuando el PDF repite la casilla", () => {
    expect(declaredValue(declared, "99")).toBe("5.00")
    expect(declaredValue(declared, "36")).toBe("16.00")
    expect(declaredValue(declared, "40")).toBeNull()
  })
})

describe("avisos del ejercicio", () => {
  const vat = {
    trimestres: [
      { trimestre: "1T", simulacion_303: simulation },
      {
        trimestre: "2T",
        simulacion_303: { ...simulation, avisos: [] },
      },
    ],
    anual: {
      simulacion_390: {
        ...simulation,
        modelo: "390",
        avisos: [
          { codigo: "sin_declaracion", gravedad: "alta", texto: "Sin 390" },
        ],
      },
    },
  } as unknown as VatYear

  it("los aplana con su período y los cuenta por gravedad", () => {
    const warnings = yearWarnings(vat)
    expect(warnings.map((item) => `${item.periodo}:${item.codigo}`)).toEqual([
      "1T:casilla_difiere",
      "1T:casilla_arrastre",
      "1T:anulados",
      "390:sin_declaracion",
    ])
    expect(countBySeverity(warnings)).toEqual({ alta: 2, media: 1, baja: 1 })
    expect(significant(warnings)).toHaveLength(3)
  })

  it("el resultado recompuesto es la casilla 36 del 303 y la 110 del 390", () => {
    expect(resultOf(simulation)).toBe("21.00")
    expect(
      resultOf({
        ...simulation,
        modelo: "390",
        casillas: [{ casilla: "110", concepto: "", importe: "-3.00" }],
      })
    ).toBe("-3.00")
  })
})

describe("unidad de una casilla", () => {
  it("una casilla de porcentaje conserva su unidad en la fila", () => {
    const rows = boxRows(
      {
        modelo: "390",
        casillas: [
          {
            casilla: "88",
            concepto: "Porcentaje de tributación en Bizkaia",
            importe: "100.00",
            unidad: "porcentaje",
          },
          { casilla: "110", concepto: "Resultado", importe: "10.00" },
        ],
        gastos_por_tipo: [],
        diferencias: [],
        avisos: [],
      },
      undefined
    )
    expect(rows.map((row) => row.unidad)).toEqual(["porcentaje", undefined])
  })
})

it("una casilla propuesta no muestra diferencia numérica aunque el resumen anterior la tuviera", () => {
  const filas = boxRows(
    { ...simulation, casillas_propuestas: ["36"] },
    { "36": "16.00" }
  )
  const resultado = filas.find((f) => f.casilla === "36")
  expect(resultado?.declarado).toBe("16.00")
  expect(resultado?.libro).toBe("21.00")
  expect(resultado?.clase).toBe("sin_dato")
  expect(resultado?.diferencia).toBeNull()
})
