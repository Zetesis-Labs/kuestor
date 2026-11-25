import { describe, expect, it } from "vitest"

import {
  chartSeries,
  monthlyLedger,
  quarterTotals,
  yearTotals,
} from "./ledger.ts"
import type { LroeRecord } from "./types.ts"

const record = (
  id: string,
  tipo: LroeRecord["tipo"],
  fecha: string,
  fields: Record<string, string>,
  estado = "Correcto"
): LroeRecord => ({
  id,
  tipo,
  fecha,
  serie: null,
  numero: id,
  estado_lroe: estado,
  origen: { fuente: "src-x", fila: 1 },
  campos_origen: fields,
})

const records = [
  record("v1", "ingreso", "2026-02-10", {
    "Importe total": "1.210,00 €",
    "Retención soportada": "150,00 €",
    "D.Fact.: Sujeta no exenta.Base imponible 1": "1.000,00 €",
    "D.Fact.: Sujeta no exenta.Cuota impuesto 1": "210,00 €",
  }),
  record("v2", "ingreso", "2026-02-20", {
    "Importe total": "-121,00 €",
    "D.Fact.: Sujeta no exenta.Base imponible 1": "-100,00 €",
    "D.Fact.: Sujeta no exenta.Cuota impuesto 1": "-21,00 €",
  }),
  record("c1", "gasto", "2026-03-05", {
    "Importe total": "60,50 €",
    "Base imponible 1": "50,00 €",
    "Cuota IVA soportada 1": "10,50 €",
    "Cuota IVA deducible 1": "0,00 €",
  }),
  record("c2", "gasto", "2026-05-05", {
    "Importe total": "12,10 €",
    "Base imponible 1": "10,00 €",
    "Cuota IVA soportada 1": "2,10 €",
    "Cuota IVA deducible 1": "2,10 €",
  }),
  record(
    "c3",
    "gasto",
    "2026-05-06",
    {
      "Importe total": "99,00 €",
      "Base imponible 1": "99,00 €",
      "Cuota IVA soportada 1": "0,00 €",
      "Cuota IVA deducible 1": "0,00 €",
    },
    "Anulado"
  ),
  record("b1", "bien", "2026-05-07", { "Referencia bien": "Portátil" }),
]

describe("monthlyLedger", () => {
  const months = monthlyLedger(records, 2026)

  it("da los doce meses con sus sumas, solo con filas correctas", () => {
    expect(months).toHaveLength(12)
    expect(months[1]).toMatchObject({
      mes: "2026-02",
      label: "feb",
      ingresos: {
        n: 2,
        base: "900.00",
        cuota: "189.00",
        retencion: "150.00",
        total: "1089.00",
      },
      gastos: { n: 0, base: "0.00", soportada: "0.00", deducible: "0.00" },
    })
    expect(months[2].gastos).toEqual({
      n: 1,
      base: "50.00",
      soportada: "10.50",
      deducible: "0.00",
      total: "60.50",
    })
    expect(months[4].gastos.n).toBe(1)
    expect(months[4].bienes).toBe(1)
    expect(months[4].anulados).toBe(1)
  })

  it("suma el trimestre", () => {
    const first = quarterTotals(months, 1)
    expect(first.ingresos.base).toBe("900.00")
    expect(first.gastos.soportada).toBe("10.50")
    expect(first.ingresos.n + first.gastos.n).toBe(3)
    expect(quarterTotals(months, 2).gastos.deducible).toBe("2.10")
    const year = yearTotals(months)
    expect(year.label).toBe("Año")
    expect(year.gastos.n).toBe(2)
    expect(year.ingresos.base).toBe("900.00")
  })

  it("la serie de la gráfica lleva euros numéricos por mes", () => {
    const series = chartSeries(months)
    expect(series[1]).toEqual({
      mes: "feb",
      ingresos: 900,
      gastos: 0,
      iva: 189,
    })
    expect(series[2]).toEqual({ mes: "mar", ingresos: 0, gastos: 50, iva: 0 })
  })
})

describe("monthlyLedger con la fecha del IVA", () => {
  it("cuenta cada gasto en el mes en que se recibió y resta lo rectificado por sustitución", () => {
    const late = {
      ...record("c9", "gasto", "2026-05-05", {
        "Importe total": "33,60 €",
        "Base imponible 1": "27,77 €",
        "Cuota IVA soportada 1": "5,83 €",
        "Cuota IVA deducible 1": "5,83 €",
      }),
      fecha_iva: "2026-07-06",
    }
    const fromLastYear = {
      ...record("c8", "gasto", "2025-12-28", {
        "Importe total": "12,10 €",
        "Base imponible 1": "10,00 €",
        "Cuota IVA soportada 1": "2,10 €",
        "Cuota IVA deducible 1": "2,10 €",
      }),
      fecha_iva: "2026-01-02",
    }
    const substitution = record("r1", "ingreso", "2026-06-24", {
      "Importe total": "968,00 €",
      "Código rectificativa": "R1 - Factura rectificativa",
      "Tipo rectificativa": "S - Factura rectificativa por sustitución",
      "Base rectificada": "1.000,00 €",
      "Cuota rectificada": "210,00 €",
      "D.Fact.: Sujeta no exenta.Base imponible 1": "800,00 €",
      "D.Fact.: Sujeta no exenta.Cuota impuesto 1": "168,00 €",
    })
    const months = monthlyLedger([late, fromLastYear, substitution], 2026)
    expect(months[4].gastos.n).toBe(0)
    expect(months[6].gastos.deducible).toBe("5.83")
    expect(months[0].gastos.base).toBe("10.00")
    expect(months[5].ingresos).toMatchObject({
      base: "-200.00",
      cuota: "-42.00",
    })
  })
})
