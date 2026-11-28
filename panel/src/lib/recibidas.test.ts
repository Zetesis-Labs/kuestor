import { describe, expect, it } from "vitest"

import {
  facturaParaGuardar,
  facturaDesdeEntrada,
  normalizarImporte,
  resumenRecibida,
  type FacturaRecibida,
} from "./recibidas.ts"

const factura: FacturaRecibida = {
  emisor_nif: "A00000006",
  emisor_nombre: "FABRICANTE SA",
  serie: "",
  numero: "5200259170",
  fecha_expedicion: "2026-10-01",
  fecha_recepcion: "2026-10-03",
  fecha_operacion: "",
  tipo_factura: "F1",
  descripcion: "Pantalla",
  clave: "01",
  importe_total: "121,00",
  lineas: [
    {
      Epigrafe: "276300",
      BienAfectoIRPFYOIVA: "N",
      Concepto: "602",
      InversionSujetoPasivo: "N",
      BaseImponible: "100",
      TipoImpositivo: "21",
      CuotaIVASoportada: "21",
      CuotaIVADeducible: "0",
      ImporteGastoIRPF: "121",
    },
  ],
}

describe("revisión de factura recibida", () => {
  it("conserva el IVA no deducible y el gasto IRPF que decidió el titular", () => {
    const pedido = facturaParaGuardar(factura)
    expect(pedido.importe_total).toBe("121.00")
    expect(pedido.lineas[0]).toMatchObject({
      BaseImponible: "100.00",
      TipoImpositivo: "21.00",
      CuotaIVASoportada: "21.00",
      CuotaIVADeducible: "0.00",
      ImporteGastoIRPF: "121.00",
    })
    expect(pedido.lineas[0]).not.toHaveProperty("ReferenciaBien")
    expect(resumenRecibida(pedido)).toEqual({
      base: 10000,
      soportado: 2100,
      deducible: 0,
      irpf: 12100,
      total: 12100,
      cuadra: true,
    })
  })

  it("mantiene importes vacíos en un borrador sin inventar deducción", () => {
    const pedido = facturaParaGuardar({
      ...factura,
      lineas: [
        { ...factura.lineas[0], CuotaIVADeducible: "", ImporteGastoIRPF: "" },
      ],
    })
    expect(pedido.lineas[0]).not.toHaveProperty("CuotaIVADeducible")
    expect(pedido.lineas[0]).not.toHaveProperty("ImporteGastoIRPF")
    expect(resumenRecibida(pedido).deducible).toBeNull()
  })

  it("no cambia separadores de miles ambiguos o mal formados", () => {
    expect(normalizarImporte("1.234,56")).toBe("1234.56")
    expect(normalizarImporte("1.2,3")).toBe("1.2,3")
    expect(normalizarImporte("1,2,3")).toBe("1,2,3")
  })

  it("retoma un borrador parcial sin perder sus datos ni romper la primera línea", () => {
    const parcial = facturaDesdeEntrada({
      emisor_nombre: "TALLER SA",
      numero: "7",
      lineas: null,
    } as unknown as FacturaRecibida)
    expect(parcial.emisor_nombre).toBe("TALLER SA")
    expect(parcial.numero).toBe("7")
    expect(parcial.lineas).toHaveLength(1)
    expect(parcial.lineas[0].BaseImponible).toBe("")
    expect(parcial.rectificativa).toBeUndefined()
  })
})
