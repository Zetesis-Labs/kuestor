import { describe, expect, it } from "vitest"

import { bienesDe, columnasBien, totalesBienes } from "./bienes.ts"
import { formatEuros } from "./importes.ts"
import type { LroeRecord } from "./types.ts"

const registro = (
  id: string,
  tipo: LroeRecord["tipo"],
  fecha: string,
  campos: Record<string, string>
): LroeRecord => ({
  id,
  tipo,
  fecha,
  serie: null,
  numero: null,
  estado_lroe: "Correcto",
  origen: { fuente: "src", fila: 2 },
  campos_origen: campos,
})

const silla = registro("a", "bien", "2023-12-04", {
  "Referencia bien": "SILLA-01",
  "Fecha operación": "04/12/2023",
  "Tipo operación": "Alta",
  "Tipo bien": "L - Otros inmovilizados materiales",
  Descripción: "Silla de oficina",
})
const raton = registro("b", "bien", "2023-10-14", {
  "Fecha operación": "14/10/2023",
  Descripción: "Raton inalambrico",
  Importe: "1.234,50",
  "Cuota IVA soportada": "259,25",
  "% amortización": "25",
  "Cuota amortización": "112,20",
})

describe("bienesDe", () => {
  it("deja solo bienes y los ordena por fecha de operación", () => {
    const gasto = registro("g", "gasto", "2023-01-01", {})
    expect(bienesDe([gasto, silla, raton]).map((r) => r.id)).toEqual(["b", "a"])
  })
})

describe("columnasBien", () => {
  it("tolera campos ausentes", () => {
    const columnas = columnasBien(silla)
    expect(columnas.descripcion).toBe("Silla de oficina")
    expect(columnas.fechaOperacion).toBe("2023-12-04")
    expect(columnas.baseCentimos).toBeNull()
    expect(columnas.cuotaIvaCentimos).toBeNull()
    expect(columnas.porcentajeAmortizacion).toBeNull()
    expect(columnas.cuotaAmortizacionCentimos).toBeNull()
    expect(columnas.estado).toBe("Correcto")
  })

  it("extrae importes en céntimos", () => {
    const columnas = columnasBien(raton)
    expect(columnas.baseCentimos).toBe(123450)
    expect(columnas.cuotaIvaCentimos).toBe(25925)
    expect(columnas.porcentajeAmortizacion).toBe("25")
    expect(columnas.cuotaAmortizacionCentimos).toBe(11220)
  })
})

describe("totalesBienes", () => {
  it("suma ignorando los nulos", () => {
    const totales = totalesBienes([silla, raton].map(columnasBien))
    expect(totales.n).toBe(2)
    expect(totales.base).toBe(formatEuros(123450))
    expect(totales.amortizacion).toBe(formatEuros(11220))
  })

  it("sin bienes da cero", () => {
    expect(totalesBienes([]).base).toBe(formatEuros(0))
  })
})
