import { describe, expect, it } from "vitest"

import { declarationViewer, vatCells, type VatQuarter } from "./vat.ts"

const quarter: VatQuarter = {
  trimestre: "3T",
  estado: "difiere",
  declaracion: "src-303",
  liquidacion: "303",
  otras_versiones: ["src-borrador"],
  resultado_303: "-66.40",
  fin_trimestre: "2026-09-30",
  simulacion_303: {
    modelo: "303",
    casillas: [],
    gastos_por_tipo: [],
    diferencias: [],
    avisos: [],
  },
  importes: {
    base_devengada: {
      declarado: "0.00",
      lroe: "0.00",
      cuadra_con_lroe: true,
    },
    cuota_devengada: {
      declarado: "0.00",
      lroe: "0.00",
      cuadra_con_lroe: true,
    },
    iva_deducible: {
      declarado: "66.40",
      lroe: "90.12",
      lroe_cuota_soportada: "90.12",
      cuadra_con_lroe: false,
    },
  },
}

describe("vatCells", () => {
  it("pone lo declarado frente al LROE y marca lo que no cuadra", () => {
    const cells = vatCells(quarter)
    expect(cells.map((cell) => cell.label)).toEqual([
      "Base devengada",
      "Cuota devengada",
      "IVA deducible",
    ])
    expect(cells[2]).toEqual({
      key: "iva_deducible",
      label: "IVA deducible",
      declared: "66.40",
      lroe: "90.12",
      lroeSupported: "90.12",
      differs: true,
      difference: "-23.72",
    })
    expect(cells[0]).toMatchObject({ differs: false, difference: "0.00" })
  })

  it("no marca diferencia cuando no hay declaración", () => {
    const cells = vatCells({
      ...quarter,
      importes: {
        ...quarter.importes,
        base_devengada: {
          declarado: null,
          lroe: "174.30",
          cuadra_con_lroe: null,
        },
      },
    })
    expect(cells[0]).toMatchObject({ differs: false, difference: null })
  })
})

describe("declarationViewer", () => {
  it("abre la validación, las casillas, el PDF y los valores extraídos", () => {
    const viewer = declarationViewer(
      {
        id: "src-303",
        fuente: "src-303",
        ejercicio_catalogado: 2026,
        clase_documental: "justificante",
        evidencia_asistencia: [],
        casillas: { "36": "-66.40" },
        extraccion_casillas: "src-c",
        validacion: { modelo: "303", cumple: true, reglas: [] },
      },
      {
        "src-303": { ruta: "originales/bizkaia/j.pdf" },
        "src-c": { ruta: "extracciones/bizkaia/casillas/j.json" },
      },
      "2026 3T · 303"
    )
    expect(viewer).toEqual({
      title: "2026 3T · 303",
      description: "originales/bizkaia/j.pdf",
      data: {
        validacion: { modelo: "303", cumple: true, reglas: [] },
        casillas: { "36": "-66.40" },
      },
      files: [
        { label: "Documento", ruta: "originales/bizkaia/j.pdf" },
        {
          label: "Todos los valores extraídos",
          ruta: "extracciones/bizkaia/casillas/j.json",
        },
      ],
    })
  })
})
