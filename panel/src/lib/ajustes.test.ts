import { describe, expect, it } from "vitest"

import {
  columnas,
  fechasIniciales,
  filtrarAjustes,
  momentoDeConsulta,
  nombreDeAjustes,
  normalizar,
  pedidoDeAjuste,
  pedidoCompletoDeAjuste,
  revisarFechas,
  resumenAjustes,
  textoOpcion,
  valoresIniciales,
  type FacturaAjustable,
  type Revision,
} from "./ajustes.ts"

const revision: Pick<Revision, "ajustables" | "completables"> = {
  ajustables: [
    "Epigrafe",
    "BienAfectoIRPFYOIVA",
    "Concepto",
    "ReferenciaBien",
    "OperacionEnRecargoDeEquivalenciaORegimenSimplificado",
    "CuotaIVADeducible",
    "ImporteGastoIRPF",
  ],
  completables: ["TipoImpositivo", "CuotaIVASoportada"],
}

function factura(overrides: Partial<FacturaAjustable>): FacturaAjustable {
  return {
    clave: "2.1|B00000001|2024|F-1|2024-05-27",
    factura: {
      emisor: "PROVEEDOR UNO SL",
      id: "B00000001",
      serie: "2024",
      numero: "F-1",
      expedicion: "2024-05-27",
      recepcion: "2024-05-27",
      tipo: "F1",
      descripcion: "Entregas de bienes",
      total: "131.04",
    },
    lineas: [
      {
        Epigrafe: "197330",
        InversionSujetoPasivo: "N",
        BaseImponible: "108.30",
      },
    ],
    ajuste: null,
    estado: "sin_ajuste",
    cambios: [],
    avisos: ["línea 1 sin concepto del IRPF"],
    ...overrides,
  }
}

const conAjuste = factura({
  estado: "pendiente",
  avisos: [],
  ajuste: {
    clave: "2.1|B00000001|2024|F-1|2024-05-27",
    lineas: [
      { linea: 1, campos: { Concepto: "602", ImporteGastoIRPF: "108.30" } },
    ],
  },
})

describe("formulario de un ajuste", () => {
  it("corrige explícitamente base, tipo, cuota soportada y total sin mezclarlos con un ajuste ordinario", () => {
    const original = factura({
      factura: { ...factura({}).factura, total: "1210.00" },
      lineas: [
        {
          BaseImponible: "1000.00",
          TipoImpositivo: "21.00",
          CuotaIVASoportada: "210.00",
          CuotaIVADeducible: "210.00",
        },
      ],
    })
    const formulario = [
      {
        BaseImponible: "800",
        TipoImpositivo: "21",
        CuotaIVASoportada: "168",
        CuotaIVADeducible: "168",
      },
    ]
    const pedido = pedidoCompletoDeAjuste(
      original,
      formulario,
      fechasIniciales(original),
      "Factura cotejada",
      "2024",
      { correccion: true, importeTotal: "968" }
    )
    expect(pedido).toMatchObject({
      correccion: true,
      importe_total: "968.00",
      lineas: [
        {
          campos: {
            BaseImponible: "800.00",
            TipoImpositivo: "21.00",
            CuotaIVASoportada: "168.00",
          },
        },
      ],
    })
    expect(() =>
      pedidoCompletoDeAjuste(
        original,
        formulario,
        fechasIniciales(original),
        "",
        "2024",
        { correccion: true, importeTotal: "968" }
      )
    ).toThrow(/motivo/)
    expect(() =>
      pedidoCompletoDeAjuste(
        original,
        formulario,
        fechasIniciales(original),
        "Factura cotejada",
        "2024",
        { correccion: true, importeTotal: "970" }
      )
    ).toThrow(/total/)
    const ordinario = pedidoCompletoDeAjuste(
      original,
      formulario,
      fechasIniciales(original),
      "Sin corrección",
      "2024",
      { correccion: false, importeTotal: "" }
    )
    expect(ordinario).toMatchObject({ correccion: false, importe_total: "" })
    expect(ordinario.lineas?.[0].campos).not.toHaveProperty("BaseImponible")
    expect(ordinario.lineas?.[0].campos).not.toHaveProperty("TipoImpositivo")
    expect(ordinario.lineas?.[0].campos).not.toHaveProperty("CuotaIVASoportada")
  })
  it("rechaza fechas inexistentes, recepción anterior a expedición y cambio de ejercicio", () => {
    const original = factura({})
    for (const recepcion of ["2024-02-30", "2024-05-26", "2025-01-01", ""]) {
      expect(() =>
        pedidoCompletoDeAjuste(
          original,
          [],
          {
            recepcion,
            operacion: "",
          },
          "Documento comprobado",
          "2024"
        )
      ).toThrow()
    }
    expect(() =>
      pedidoCompletoDeAjuste(
        original,
        [],
        {
          recepcion: "2024-05-28",
          operacion: "2024-02-30",
        },
        "Documento comprobado",
        "2024"
      )
    ).toThrow()
    expect(() =>
      pedidoCompletoDeAjuste(
        original,
        [],
        {
          recepcion: "2024-05-28",
          operacion: "",
        },
        "   ",
        "2024"
      )
    ).toThrow(/motivo/)
  })

  it("conserva las fechas al no editarlas y distingue retirar operación de conservarla", () => {
    const original = factura({
      factura: { ...factura({}).factura, operacion: "2024-07-01" },
      ajuste: {
        clave: "clave",
        fecha_operacion: "",
        invertir_signo: true,
      },
    })
    expect(fechasIniciales(original).operacion).toBe("")
    const retirando = pedidoCompletoDeAjuste(
      original,
      [],
      fechasIniciales(original),
      "La operación coincide con expedición",
      "2024"
    )
    expect(JSON.parse(JSON.stringify(retirando))).toMatchObject({
      fecha_operacion: "",
      invertir_signo: true,
    })
    const sinCambio = pedidoCompletoDeAjuste(
      original,
      [],
      {
        recepcion: "2024-05-27",
        operacion: "2024-07-01",
      },
      "",
      "2024"
    )
    expect(JSON.parse(JSON.stringify(sinCambio))).toHaveProperty(
      "fecha_operacion",
      "2024-07-01"
    )
    expect(JSON.parse(JSON.stringify(sinCambio))).not.toHaveProperty(
      "fecha_recepcion"
    )
    expect(
      revisarFechas(
        original,
        { recepcion: "2024-05-27", operacion: "2024-07-01" },
        "2024"
      ).despues
    ).toBe("3T 2024")
  })

  it("restaura explícitamente las fechas originales al deshacer una propuesta pendiente", () => {
    const original = factura({
      ajuste: {
        ...conAjuste.ajuste!,
        fecha_recepcion: "2024-07-01",
        fecha_operacion: "2024-06-30",
      },
    })
    const pedido = JSON.parse(
      JSON.stringify(
        pedidoCompletoDeAjuste(
          original,
          valoresIniciales(original, revision),
          { recepcion: "2024-05-27", operacion: "" },
          "Se conserva la fecha original",
          "2024"
        )
      )
    )
    expect(pedido).toMatchObject({
      fecha_recepcion: "2024-05-27",
      fecha_operacion: "",
      lineas: [
        { linea: 1, campos: { Concepto: "602", ImporteGastoIRPF: "108.30" } },
      ],
    })
    const sinAjuste = factura({})
    expect(
      JSON.parse(
        JSON.stringify(
          pedidoCompletoDeAjuste(
            sinAjuste,
            [],
            fechasIniciales(sinAjuste),
            "",
            "2024"
          )
        )
      )
    ).not.toHaveProperty("fecha_recepcion")
  })

  it("cambia el trimestre de las fechas sin perder los ajustes de las líneas", () => {
    const original = factura({
      factura: {
        ...factura({}).factura,
        recepcion: "2024-07-08",
        operacion: "2024-07-08",
      },
      ajuste: conAjuste.ajuste,
    })
    const fechas = { recepcion: "2024-05-28", operacion: "2024-05-27" }
    expect(fechasIniciales(original)).toEqual({
      recepcion: "2024-07-08",
      operacion: "2024-07-08",
    })
    expect(revisarFechas(original, fechas, "2024")).toMatchObject({
      antes: "3T 2024",
      despues: "2T 2024",
      cambia: true,
      error: null,
    })
    const pedido = pedidoCompletoDeAjuste(
      original,
      valoresIniciales(original, revision),
      fechas,
      "Factura y recepción comprobadas",
      "2024"
    )
    expect(pedido).toMatchObject({
      clave: original.clave,
      fecha_recepcion: "2024-05-28",
      fecha_operacion: "2024-05-27",
      nota: "Factura y recepción comprobadas",
      lineas: [
        { linea: 1, campos: { Concepto: "602", ImporteGastoIRPF: "108.30" } },
      ],
    })
    expect(original.factura.recepcion).toBe("2024-07-08")
    expect(original.lineas[0].BaseImponible).toBe("108.30")
  })

  it("parte de lo anotado con el ajuste encima y solo completa lo que falta", () => {
    const [linea] = valoresIniciales(conAjuste, revision)
    expect(linea.Epigrafe).toBe("197330")
    expect(linea.Concepto).toBe("602")
    expect(linea.ImporteGastoIRPF).toBe("108.30")
    expect(linea.ReferenciaBien).toBe("")
    expect(linea.TipoImpositivo).toBe("")
    expect(linea).not.toHaveProperty("BaseImponible")
    const conTipo = factura({
      lineas: [{ BaseImponible: "10.00", TipoImpositivo: "21.00" }],
    })
    expect(valoresIniciales(conTipo, revision)[0]).not.toHaveProperty(
      "TipoImpositivo"
    )
  })

  it("pide cada línea con sus importes con punto y dos decimales", () => {
    const pedido = pedidoDeAjuste([
      {
        Concepto: " 602 ",
        ImporteGastoIRPF: "108,3",
        TipoImpositivo: "21",
        CuotaIVADeducible: "",
      },
    ])
    expect(pedido).toEqual([
      {
        linea: 1,
        campos: {
          Concepto: "602",
          ImporteGastoIRPF: "108.30",
          TipoImpositivo: "21.00",
          CuotaIVADeducible: "",
        },
      },
    ])
    expect(normalizar("CuotaIVADeducible", "-1,1")).toBe("-1.10")
    expect(normalizar("CuotaIVADeducible", "1.234,56")).toBe("1234.56")
    expect(normalizar("ImporteGastoIRPF", "abc")).toBe("abc")
    expect(normalizar("Epigrafe", " 276300 ")).toBe("276300")
  })
})

describe("tabla de ajustes", () => {
  it("cuenta pendientes, aplicados y avisos y filtra por ellos", () => {
    const aplicada = factura({ estado: "aplicado", avisos: [] })
    const facturas = [factura({}), conAjuste, aplicada]
    expect(resumenAjustes(facturas)).toEqual({
      pendientes: 1,
      aplicados: 1,
      noValen: 0,
      avisos: 1,
    })
    expect(filtrarAjustes(facturas, "pendientes")).toEqual([conAjuste])
    expect(filtrarAjustes(facturas, "avisos")).toHaveLength(1)
    expect(filtrarAjustes(facturas, "todas")).toHaveLength(3)
  })

  it("enseña cómo queda cada factura con su ajuste", () => {
    const dos = factura({
      lineas: [
        {
          Concepto: "602",
          ImporteGastoIRPF: "10.00",
          CuotaIVADeducible: "2.10",
        },
        {
          BienAfectoIRPFYOIVA: "R",
          ReferenciaBien: "MAC",
          CuotaIVADeducible: "1.00",
        },
      ],
    })
    expect(columnas(dos)).toEqual({
      concepto: "602",
      irpf: 1000,
      bien: "R MAC",
      deducible: 310,
      epigrafe: "",
    })
    expect(columnas(conAjuste).concepto).toBe("602")
    expect(columnas(conAjuste).irpf).toBe(10830)
  })

  it("nombra el expediente por el ejercicio y el día", () => {
    expect(nombreDeAjustes("2026", new Date(2026, 9, 23))).toBe(
      "ajustes-2026-1023"
    )
  })

  it("escribe un valor con su descripción oficial", () => {
    const opciones = { "602": "Compras de otros aprovisionamientos" }
    expect(textoOpcion("602", opciones)).toBe(
      "602 · Compras de otros aprovisionamientos"
    )
    expect(textoOpcion("", opciones)).toBe("—")
    expect(textoOpcion("999", opciones)).toBe("999")
  })
})

describe("consulta de la que salen los ajustes", () => {
  it("se lee con su fecha y su hora", () => {
    expect(
      momentoDeConsulta("originales/lroe/servicio/2026-10-22T232744")
    ).toBe("22/10/2026 23:27")
    expect(momentoDeConsulta("otra")).toBe("otra")
  })
})
