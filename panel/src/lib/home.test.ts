import { describe, expect, it } from "vitest"

import type { PeriodoRevision } from "./queue.ts"
import {
  fraseTrimestre,
  quarterEnd,
  quarterOf,
  quarterSummaries,
  situationHighlights,
} from "./home.ts"
import type { LroeRecord } from "./types.ts"
import type { Simulation, VatQuarter, VatYear } from "./vat.ts"

const simulation = (
  result: string,
  avisos: Simulation["avisos"] = []
): Simulation => ({
  modelo: "303",
  casillas: [{ casilla: "36", concepto: "Resultado", importe: result }],
  gastos_por_tipo: [],
  diferencias: [],
  avisos,
})

const figure = (declared: string | null, lroe: string, ok: boolean | null) => ({
  declarado: declared,
  lroe,
  cuadra_con_lroe: ok,
})

const quarter = (
  trimestre: string,
  estado: VatQuarter["estado"],
  overrides: Partial<VatQuarter> = {}
): VatQuarter => ({
  trimestre,
  estado,
  declaracion: null,
  liquidacion: estado === "sin_303" ? null : "303",
  otras_versiones: [],
  resultado_303: estado === "sin_303" ? null : "10.00",
  importes: {
    base_devengada: figure("100.00", "100.00", true),
    cuota_devengada: figure("21.00", "21.00", true),
    iva_deducible: figure("5.00", "5.00", true),
  },
  fin_trimestre: `2026-${String(Number(trimestre[0]) * 3).padStart(2, "0")}-30`,
  simulacion_303: simulation("16.00"),
  ...overrides,
})

const vat: VatYear = {
  criterio: "",
  trimestres: [
    quarter("1T", "cuadra"),
    quarter("2T", "difiere", {
      importes: {
        base_devengada: figure("100.00", "100.00", true),
        cuota_devengada: figure("21.00", "21.00", true),
        iva_deducible: figure("5.00", "9.00", false),
      },
      simulacion_303: simulation("12.00", [
        { codigo: "casilla_difiere", gravedad: "alta", texto: "Casilla 24" },
        { codigo: "casilla_arrastre", gravedad: "media", texto: "Casilla 36" },
        { codigo: "anulados", gravedad: "baja", texto: "1 anulado" },
      ]),
    }),
    quarter("3T", "sin_303"),
    quarter("4T", "sin_303", {
      liquidacion: "390, descontados los 303 del 1T al 3T",
      resultado_390: "33.00",
      estado: "difiere",
    }),
  ],
  anual: {
    declaracion_390: null,
    cuota_devengada_390: null,
    iva_deducible_390: null,
    resultado_390: null,
    ingresado_en_303_casilla_99: {
      declarado_390: null,
      suma_303_a_ingresar: "0",
    },
    suma_303: {},
    lroe: {},
    simulacion_390: { ...simulation("0.00"), modelo: "390" },
  },
}

const lroe = (tipo: LroeRecord["tipo"], fecha: string): LroeRecord => ({
  id: `${tipo}-${fecha}`,
  tipo,
  fecha,
  serie: null,
  numero: "1",
  estado_lroe: "Correcto",
  origen: { fuente: "src", fila: 2 },
  campos_origen: {},
})

describe("quarterOf y quarterEnd", () => {
  it("sitúa una fecha en su trimestre y conoce el último día", () => {
    expect(quarterOf("2026-01-31")).toBe(1)
    expect(quarterOf("2026-06-30")).toBe(2)
    expect(quarterOf("2026-12-01")).toBe(4)
    expect(quarterEnd(2026, 1)).toBe("2026-03-31")
    expect(quarterEnd(2026, 2)).toBe("2026-06-30")
    expect(quarterEnd(2024, 4)).toBe("2024-12-31")
  })
})

describe("quarterSummaries", () => {
  const summaries = quarterSummaries({
    year: 2026,
    corte: "2026-08-15",
    vat,
    lroe: [
      {
        ...lroe("gasto", "2026-01-10"),
        documentos_originales: [
          { fuente: "src-pdf", emparejamiento: "numero" },
        ],
      },
      lroe("gasto", "2026-02-10"),
      { ...lroe("gasto", "2026-02-11"), estado_lroe: "Anulado" },
      lroe("ingreso", "2026-05-01"),
      lroe("bien", "2026-05-02"),
      lroe("gasto", "2025-05-02"),
    ],
  })

  it("cuenta por trimestre las anotaciones del LROE y las facturas en vigor sin PDF", () => {
    expect(summaries[0].lroe).toEqual({ gastos: 3, ingresos: 0 })
    expect(summaries[0].sin_pdf).toBe(1)
    expect(summaries[1].lroe).toEqual({ gastos: 0, ingresos: 1 })
    expect(summaries[1].sin_pdf).toBe(1)
  })

  it("un trimestre sin 303 que aún no ha terminado al corte está en curso", () => {
    expect(summaries[2].estado).toBe("en_curso")
  })

  it("un trimestre sin 303 ya terminado sigue sin declaración", () => {
    const [, , third] = quarterSummaries({
      year: 2026,
      corte: "2026-10-18",
      vat,
      lroe: [],
    })
    expect(third.estado).toBe("sin_303")
  })

  it("el 4T toma el resultado del 390 y lo señala", () => {
    expect(summaries[3].resultado).toBe("33.00")
    expect(summaries[3].desde_390).toBe(true)
    expect(summaries[0].desde_390).toBe(false)
  })

  it("expone cuota devengada e IVA deducible marcando lo que difiere", () => {
    expect(summaries[1].cifras.map((cell) => cell.key)).toEqual([
      "cuota_devengada",
      "iva_deducible",
    ])
    expect(summaries[1].cifras[1]).toMatchObject({
      declared: "5.00",
      lroe: "9.00",
      differs: true,
    })
  })
})

describe("situationHighlights", () => {
  it("resume IVA, IRPF y pendientes con palabras llanas", () => {
    const highlights = situationHighlights({
      iva: {
        ultimo_periodo_verificado: "2026-3T",
        estado: "presentado_verificado",
        resultado: "a_compensar",
        importe_eur: "58.32",
      },
      irpf: {
        ultimo_ejercicio_liquidado_documentado: 2025,
        estado: "liquidacion_provisional",
        resultado: "a_devolver",
        importe_eur: "3412.60",
      },
      pendientes_para_futuras_declaraciones: [
        { id: "servicios_extranjeros", estado: "pendiente" },
        { id: "vivienda", estado: "resuelto" },
      ],
    })
    expect(highlights).toEqual([
      {
        title: "IVA 2026-3T",
        value: "Presentado y verificado",
        detail: "58.32 € a compensar",
      },
      {
        title: "IRPF 2025",
        value: "Liquidación provisional",
        detail: "3412.60 € a devolver",
      },
      { title: "Pendientes", value: "1", detail: "servicios extranjeros" },
    ])
  })
  it("sin estado no hay nada que destacar", () => {
    expect(situationHighlights(null)).toEqual([])
  })
})

const periodo = (
  parcial: Partial<PeriodoRevision> & { periodo: string }
): PeriodoRevision => ({
  modelo: "303",
  ejercicio: 2026,
  pendientes: 0,
  altas: 0,
  medias: 0,
  aceptados: 0,
  cubiertos: 0,
  cerrado: false,
  primero: "",
  ...parcial,
})

describe("resultado según el libro y avisos por trimestre", () => {
  const summaries = quarterSummaries({
    year: 2026,
    corte: "2026-10-18",
    vat,
    lroe: [],
    revision: [
      periodo({
        periodo: "2T",
        pendientes: 1,
        altas: 1,
        primero: "Casilla 24",
      }),
    ],
  })

  it("lleva la casilla 36 recompuesta y cuenta lo que la revisión del servidor deja pendiente", () => {
    expect(summaries[0].resultado_libro).toBe("16.00")
    expect(summaries[0].avisos).toEqual({
      alta: 0,
      media: 0,
      aceptados: 0,
      primero: null,
    })
    expect(summaries[1].resultado_libro).toBe("12.00")
    expect(summaries[1].avisos).toEqual({
      alta: 1,
      media: 0,
      aceptados: 0,
      primero: "Casilla 24",
    })
  })

  it("los avisos aceptados en la cola no cuentan como pendientes", () => {
    const [, second] = quarterSummaries({
      year: 2026,
      corte: "2026-10-18",
      vat,
      lroe: [],
      revision: [periodo({ periodo: "2T", aceptados: 1 })],
    })
    expect(second.avisos).toEqual({
      alta: 0,
      media: 0,
      aceptados: 1,
      primero: null,
    })
    expect(second.aceptada).toBe(true)
  })

  it("un trimestre que difiere con todos sus avisos aceptados queda como aceptado", () => {
    const [, second, , fourth] = quarterSummaries({
      year: 2026,
      corte: "2027-02-01",
      vat,
      lroe: [],
      revision: [
        periodo({ periodo: "2T", aceptados: 1 }),
        periodo({ modelo: "390", periodo: "ANUAL", aceptados: 1 }),
      ],
    })
    expect(second.aceptada).toBe(true)
    expect(fourth.aceptada).toBe(true)
  })
})

describe("resumen comprensible del trimestre", () => {
  it("aceptar una revisión no cambia el resultado ni declara que coincide", () => {
    const entrada = {
      ...vat,
      trimestres: [
        quarter("2T", "difiere", {
          declaracion: "declaracion-prueba",
          resultado_303: "10.00",
          simulacion_303: simulation("12.00", [
            {
              codigo: "casilla_difiere",
              gravedad: "alta",
              texto: "Revisión",
              casilla: "36",
            },
          ]),
        }),
      ],
    }
    const [resumen] = quarterSummaries({
      year: 2026,
      corte: "2026-10-25",
      vat: entrada,
      lroe: [],
      revision: [periodo({ periodo: "2T", aceptados: 1 })],
    })
    expect(resumen.aceptada).toBe(true)
    expect(resumen.comparacion.estadoResultado).toBe("distinto")
    expect(resumen.resultado_libro).toBe("12.00")
  })
})

it("en 4T muestra las mismas cifras anuales que compara con el 390", () => {
  const entrada: VatYear = {
    ...vat,
    trimestres: [
      quarter("4T", "cuadra", {
        resultado_303: null,
        resultado_390: "99.00",
        simulacion_303: simulation("5.00"),
      }),
    ],
    anual: {
      ...vat.anual,
      declaracion_390: "anual-prueba",
      resultado_390: "99.00",
      simulacion_390: {
        ...simulation("99.00"),
        modelo: "390",
        casillas: [
          { casilla: "110", concepto: "Resultado anual", importe: "99.00" },
        ],
      },
    },
  }
  const [resumen] = quarterSummaries({
    year: 2026,
    corte: "2027-02-01",
    vat: entrada,
    lroe: [],
  })
  expect(resumen.comparacion.estadoResultado).toBe("igual")
  expect(resumen.resultado_libro).toBe("99.00")
  expect(resumen.resultado).toBe("99.00")
})

describe("expediente cerrado", () => {
  it("un trimestre con su expediente cerrado cuenta como revisado sin aceptar nada a mano", () => {
    const [, second] = quarterSummaries({
      year: 2026,
      corte: "2026-10-18",
      vat,
      lroe: [],
      revision: [periodo({ periodo: "2T", cubiertos: 1, cerrado: true })],
    })
    expect(second.aceptada).toBe(true)
    expect(second.cerrado).toBe(true)
    expect(second.avisos).toEqual({
      alta: 0,
      media: 0,
      aceptados: 1,
      primero: null,
    })
  })
})

describe("fraseTrimestre", () => {
  const base = {
    estado: "difiere" as const,
    resultado: "742.50",
    resultado_libro: "750.76",
    aceptada: false,
    cerrado: false,
    desde_390: false,
  }
  const comparacion = (
    estadoResultado: "igual" | "distinto" | "sin_datos" | "incompleto"
  ) => ({
    estadoResultado,
    casillasDistintas: 0,
    casillasSinDatos: 0,
    casillasDesglose: 0,
    texto: "",
    tono: "normal" as const,
  })
  it("dice si lo presentado coincide con el libro y en cuánto difiere", () => {
    expect(
      fraseTrimestre({ ...base, comparacion: comparacion("igual") })
    ).toEqual({
      texto: "Presentado. Coincide con tu libro.",
      tono: "verde",
    })
    const distinto = fraseTrimestre({
      ...base,
      comparacion: comparacion("distinto"),
    })
    expect(distinto.tono).toBe("rojo")
    expect(distinto.texto).toContain("No coincide con tu libro en 8,26")
    expect(distinto.texto).toContain("revísalo")
  })
  it("no pinta en rojo lo que ya diste por bueno o cerraste", () => {
    expect(
      fraseTrimestre({
        ...base,
        aceptada: true,
        comparacion: comparacion("distinto"),
      })
    ).toMatchObject({ tono: "gris" })
    const cerrado = fraseTrimestre({
      ...base,
      aceptada: true,
      cerrado: true,
      comparacion: comparacion("distinto"),
    })
    expect(cerrado.tono).toBe("gris")
    expect(cerrado.texto).toContain("cerraste el expediente")
  })
  it("explica un trimestre en curso con lo que saldría según el libro", () => {
    expect(
      fraseTrimestre({
        ...base,
        estado: "en_curso",
        resultado: null,
        resultado_libro: "-72.15",
        comparacion: comparacion("sin_datos"),
      }).texto
    ).toMatch(/^En curso\. Según tu libro saldrían 72,15\s€ a compensar\.$/)
  })
  it("avisa sin alarmar cuando falta un dato para comprobar", () => {
    expect(
      fraseTrimestre({ ...base, comparacion: comparacion("incompleto") })
    ).toEqual({
      texto: "Presentado. Falta un dato para comprobarlo del todo.",
      tono: "ambar",
    })
  })
})

it("el resumen anual con pagos desconocidos queda pendiente sin ocultar cifras", () => {
  const entrada: VatYear = {
    ...vat,
    trimestres: [
      quarter("4T", "comparacion_pendiente", {
        declaracion: "anual",
        resultado_303: null,
        resultado_390: "99.00",
      }),
    ],
    anual: {
      ...vat.anual,
      declaracion_390: "anual",
      resultado_390: "99.00",
      simulacion_390: {
        ...simulation("99.00"),
        modelo: "390",
        casillas: [{ casilla: "110", concepto: "Resultado", importe: "99.00" }],
        casillas_propuestas: ["99", "110"],
      },
    },
  }
  const [resumen] = quarterSummaries({
    year: 2026,
    corte: "2027-02-01",
    vat: entrada,
    lroe: [],
  })
  expect(resumen.estado).toBe("comparacion_pendiente")
  expect(resumen.comparacion.estadoResultado).toBe("sin_datos")
  expect(resumen.resultado).toBe("99.00")
  expect(resumen.resultado_libro).toBe("99.00")
  expect(resumen.aceptada).toBe(false)
})
