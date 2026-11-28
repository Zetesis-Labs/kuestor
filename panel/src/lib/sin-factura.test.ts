import { describe, expect, it } from "vitest"

import type { Anotacion } from "./lroe.ts"
import {
  codigoConcepto,
  destinoJustificante,
  nombreConcepto,
  revisarGastoPuntual,
  sinFacturaPorMes,
} from "./sin-factura.ts"

const reta = (fecha: string, importe: number, extra: Partial<Anotacion> = {}): Anotacion => ({
  id: fecha,
  tipo: "gasto",
  fecha,
  subcapitulo: "2.2",
  numero: "—",
  contraparte: "64201 - Seguridad social a cargo de la empresa: autónomos",
  nif: null,
  concepto: "64201 - Seguridad social a cargo de la empresa: autónomos",
  correcta: true,
  baseCentimos: 0,
  cuotaCentimos: 0,
  deducibleCentimos: 0,
  retencionCentimos: 0,
  gastoIrpfCentimos: importe,
  totalCentimos: 0,
  ...extra,
})

describe("sinFacturaPorMes", () => {
  it("rellena los meses sin anotación y suma por concepto", () => {
    const serie = sinFacturaPorMes([
      reta("2025-11-30", 31475),
      reta("2025-08-31", 31475),
      reta("2025-10-31", 31475),
      reta("2025-10-15", 1000, { id: "tasa", concepto: "62900 - Otros servicios" }),
      reta("2025-09-30", 0, { correcta: false }),
      reta("2025-07-31", 9347, { subcapitulo: "2.1" }),
    ])
    expect(serie.conceptos).toEqual(["62900", "64201"])
    expect(serie.meses.map((m) => [m.mes, m.totalCentimos, m.n])).toEqual([
      ["2025-08", 31475, 1],
      ["2025-09", 0, 0],
      ["2025-10", 32475, 2],
      ["2025-11", 31475, 1],
    ])
    expect(serie.meses[2].porConcepto).toEqual({ "62900": 1000, "64201": 31475 })
    expect(serie.ejercicios).toEqual([
      { ejercicio: 2025, n: 4, totalCentimos: 95425, mesesConAnotacion: 3 },
    ])
  })

  it("cruza años en el rango de meses", () => {
    const serie = sinFacturaPorMes([reta("2025-12-31", 1), reta("2026-02-28", 2)])
    expect(serie.meses.map((m) => m.mes)).toEqual(["2025-12", "2026-01", "2026-02"])
    expect(serie.ejercicios.map((e) => e.ejercicio)).toEqual([2025, 2026])
  })

  it("devuelve vacío sin anotaciones del 2.2", () => {
    expect(sinFacturaPorMes([])).toEqual({ conceptos: [], meses: [], ejercicios: [] })
  })

  it("separa código y nombre del concepto", () => {
    expect(codigoConcepto("64201 - Seguridad social")).toBe("64201")
    expect(nombreConcepto("64201 - Seguridad social")).toBe("Seguridad social")
    expect(codigoConcepto(null)).toBe("Sin concepto")
    expect(nombreConcepto("Suelto")).toBe("Suelto")
  })
})

describe("revisarGastoPuntual", () => {
  const base = {
    ejercicio: "2026",
    fecha: "2026-10-05",
    epigrafe: "276300",
    concepto: "602",
    importe: "45,5",
    descripcion: "  Cintas LTO-6 a un particular por Wallapop  ",
  }

  it("forma el pedido con el importe en decimal con punto", () => {
    expect(revisarGastoPuntual(base, ["wallapop.PDF", "paypal.png"])).toEqual({
      errores: [],
      pedido: {
        tipo: "sin_factura",
        ejercicio: "2026",
        descripcion: "Cintas LTO-6 a un particular por Wallapop",
        gasto: {
          fecha_operacion: "2026-10-05",
          epigrafe: "276300",
          concepto: "602",
          importe: "45.50",
        },
      },
    })
  })

  it("rechaza lo que Batuz o Kuestor no admitirían", () => {
    const { errores, pedido } = revisarGastoPuntual(
      {
        ...base,
        fecha: "2025-12-31",
        epigrafe: "27x",
        concepto: "621",
        importe: "0",
        descripcion: " ",
      },
      ["nota.txt"]
    )
    expect(pedido).toBeUndefined()
    expect(errores).toEqual([
      "La fecha tiene que ser del ejercicio 2026.",
      "El epígrafe son solo cifras.",
      "El concepto 621 necesita la referencia de un bien, que un gasto sin factura no lleva.",
      "Escribe el importe con hasta dos decimales; no puede ser cero.",
      "Describe qué compraste, a quién y cómo lo pagaste (hasta 250 caracteres).",
      "Los justificantes son PDF, PNG o JPEG.",
    ])
  })

  it("exige al menos un justificante y como mucho diez", () => {
    expect(revisarGastoPuntual(base, []).errores).toEqual([
      "Adjunta al menos un justificante: el resguardo de la compra o el cargo del pago.",
    ])
    expect(
      revisarGastoPuntual(
        base,
        Array.from({ length: 11 }, (_, i) => `${i}.pdf`)
      ).errores
    ).toEqual(["Como mucho diez justificantes por gasto."])
  })
})

describe("destinoJustificante", () => {
  it("guarda el justificante con su extensión en la carpeta de gastos sin factura", () => {
    expect(
      destinoJustificante("2026-10-05", "Captura PayPal.JPEG", "abc")
    ).toBe("originales/gastos-sin-factura/2026-10-05-abc.jpeg")
  })
})
