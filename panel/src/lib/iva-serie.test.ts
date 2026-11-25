import { describe, expect, it } from "vitest"

import {
  resumenIva,
  serieCuotas,
  serieResultados,
} from "./iva-serie.ts"
import type { VatQuarter, VatYear } from "./vat.ts"

const figura = (lroe: string) => ({
  declarado: null,
  lroe,
  cuadra_con_lroe: null,
})

const trimestre = (
  n: number,
  libro: string,
  declarado: string | null,
  extra: Partial<VatQuarter> = {}
): VatQuarter => ({
  trimestre: `${n}T`,
  estado: declarado === null ? "sin_303" : declarado === libro ? "cuadra" : "difiere",
  declaracion: declarado === null ? null : `doc-${n}`,
  liquidacion: n === 4 ? "390" : "303",
  otras_versiones: [],
  resultado_303: n === 4 ? null : declarado,
  resultado_390: n === 4 ? declarado : null,
  importes: {
    base_devengada: figura("1000.00"),
    cuota_devengada: figura("210.00"),
    iva_deducible: figura("50.00"),
  },
  fin_trimestre: `2025-${String(n * 3).padStart(2, "0")}-30`,
  simulacion_303: {
    modelo: "303",
    casillas: [{ casilla: "36", concepto: "Resultado", importe: libro }],
    gastos_por_tipo: [],
    diferencias: [],
    avisos: [],
  },
  ...extra,
})

const anual = (trimestres: VatQuarter[]): VatYear => ({
  criterio: "",
  trimestres,
  anual: {
    declaracion_390: null,
    cuota_devengada_390: null,
    iva_deducible_390: null,
    resultado_390: null,
    ingresado_en_303_casilla_99: { declarado_390: null, suma_303_a_ingresar: "0.00" },
    suma_303: {},
    lroe: {},
    simulacion_390: { modelo: "390", casillas: [], gastos_por_tipo: [], diferencias: [], avisos: [] },
  },
})

const iva2025 = anual([
  trimestre(1, "160.00", "160.00"),
  trimestre(2, "160.00", "150.00"),
  trimestre(3, "-20.00", null),
  trimestre(4, "160.00", "160.00"),
])

describe("resumenIva", () => {
  it("suma cuotas y resultados en céntimos y marca lo que difiere", () => {
    const r = resumenIva(2025, iva2025)
    expect(r.devengadaCentimos).toBe(84000)
    expect(r.deducibleCentimos).toBe(20000)
    expect(r.libroCentimos).toBe(46000)
    expect(r.declaradoCentimos).toBe(47000)
    expect(r.trimestres.map((t) => t.difiere)).toEqual([false, true, false, false])
    expect(r.trimestres[2]).toMatchObject({
      libroCentimos: -2000,
      declaradoCentimos: null,
    })
    expect(r.trimestres[3].liquidacion).toBe("390")
  })

  it("compara el 4T con el 110 del 390 y no marca un céntimo de redondeo", () => {
    const year = anual([
      trimestre(1, "100.00", "100.01"),
      trimestre(4, "1212.30", "1190.47"),
    ])
    year.anual.simulacion_390.casillas = [
      { casilla: "110", concepto: "Resultado", importe: "1190.48" },
    ]
    const r = resumenIva(2025, year)
    expect(r.trimestres.map((t) => t.difiere)).toEqual([false, false])
    year.anual.simulacion_390.casillas[0].importe = "1050.00"
    expect(resumenIva(2025, year).trimestres[1].difiere).toBe(true)
  })

  it("deja el declarado a nulo cuando no hay ninguna declaración", () => {
    const r = resumenIva(2026, anual([trimestre(1, "10.00", null)]))
    expect(r.declaradoCentimos).toBeNull()
  })
})

describe("serieResultados", () => {
  it("superpone ejercicios por periodo y dice de dónde sale cada valor", () => {
    const serie = serieResultados([
      resumenIva(2025, iva2025),
      resumenIva(2026, anual([trimestre(1, "99.99", null)])),
    ])
    expect(serie.map((p) => p.periodo)).toEqual(["1T", "2T", "3T", "4T"])
    expect(serie[0].valores).toEqual({ "2025": 160, "2026": 99.99 })
    expect(serie[0].origen).toEqual({ "2025": "declarado", "2026": "libro" })
    expect(serie[1].difiere["2025"]).toBe(true)
    expect(serie[2].valores).toEqual({ "2025": -20, "2026": null })
    expect(serie[2].origen["2026"]).toBeNull()
  })
})

describe("serieCuotas", () => {
  it("convierte a euros solo en la frontera", () => {
    expect(serieCuotas(resumenIva(2025, iva2025))[1]).toEqual({
      periodo: "2T",
      devengada: 210,
      deducible: 50,
      resultado: 160,
      difiere: true,
    })
  })
})
