import { describe, expect, it } from "vitest"

import {
  agruparPorPeriodo,
  aplicarTratados,
  codigosDeCola,
  countByTreatment,
  filtrarCola,
  filterQueue,
  sinResumenPorPeriodo,
  targetOf,
  treatmentOf,
  type QueueItem,
} from "./queue.ts"

const item = (overrides: Partial<QueueItem>): QueueItem => ({
  objeto: "justificante",
  clave: "gasto|B1||2025|F1||2025-05-05",
  gravedad: "media",
  ejercicio: 2025,
  periodo: "",
  modelo: "",
  titulo: "Gasto 2025 F1 · ACME",
  detalle: "Sin PDF: no hay justificante en el archivo para esta anotación.",
  fecha: "2025-05-05",
  estado: "sin_pdf",
  desde: "2026-10-18",
  huella: "h",
  tratamiento: null,
  desfasado: false,
  ...overrides,
})

const treated = (estado: "corregir" | "pendiente" | "aceptada") => ({
  objeto: "justificante" as const,
  clave: "k",
  estado,
  nota: "",
  huella: "h",
  actualizado_el: "2026-10-20",
  historial: [],
})

const items = [
  item({ clave: "a" }),
  item({ clave: "b", tratamiento: treated("corregir") }),
  item({ clave: "c", tratamiento: treated("aceptada"), desfasado: true }),
  item({
    clave: "2026|2T|303|casilla_difiere|24",
    objeto: "aviso",
    ejercicio: 2026,
    periodo: "2T",
    modelo: "303",
    casilla: "24",
    titulo: "303 2026 · 2T",
    detalle: "Casilla 24 (IVA deducible)",
    estado: "casilla_difiere",
    gravedad: "media",
    tratamiento: treated("pendiente"),
  }),
  item({ clave: "e", tratamiento: treated("aceptada") }),
  item({
    clave: "facturas-compra/A4 Proveedor.pdf",
    objeto: "factura",
    ejercicio: 2026,
    gravedad: "alta",
    titulo: "Factura A4 Proveedor",
    detalle: "Hay factura en el archivo y no consta en el LROE",
    estado: "sin_anotacion",
  }),
]

describe("cola de trabajo", () => {
  it("el estado de tratamiento por defecto es sin tratar y uno desfasado cuenta aparte", () => {
    expect(treatmentOf(items[0])).toBe("sin_tratar")
    expect(treatmentOf(items[1])).toBe("corregir")
    expect(treatmentOf(items[2])).toBe("desfasada")
    expect(countByTreatment(items)).toEqual({
      sin_tratar: 2,
      corregir: 1,
      pendiente: 1,
      aceptada: 1,
      desfasada: 1,
    })
  })

  it("filtra por tratamiento, objeto, ejercicio y texto", () => {
    const all = {
      treatment: "todos",
      objeto: "todos",
      year: "todos",
      query: "",
    } as const
    expect(filterQueue(items, all)).toHaveLength(6)
    expect(
      filterQueue(items, { ...all, treatment: "sin_tratar" }).map(
        (i) => i.clave
      )
    ).toEqual(["a", "facturas-compra/A4 Proveedor.pdf"])
    expect(filterQueue(items, { ...all, treatment: "abiertas" })).toHaveLength(
      5
    )
    expect(filterQueue(items, { ...all, objeto: "aviso" })).toHaveLength(1)
    expect(filterQueue(items, { ...all, objeto: "factura" })).toHaveLength(1)
    expect(filterQueue(items, { ...all, year: 2026 })).toHaveLength(2)
    expect(filterQueue(items, { ...all, query: "acme" })).toHaveLength(4)
    expect(filterQueue(items, { ...all, query: "deducible" })).toHaveLength(1)
  })

  it("sabe a qué vista lleva cada elemento", () => {
    expect(targetOf(items[0])).toEqual({
      page: "libro",
      section: "lroe",
      year: 2025,
      elemento: "a",
    })
    expect(targetOf(items[3])).toEqual({
      page: "declaraciones",
      section: "iva",
      year: 2026,
      elemento: "303|2026|2T",
    })
    expect(targetOf(items[5])).toBeNull()
    expect(
      targetOf(
        item({
          objeto: "presentacion",
          clave: "303|2025|1T|fuera_de_plazo",
          ejercicio: 2025,
          modelo: "303",
          periodo: "1T",
        })
      )
    ).toEqual({
      page: "declaraciones",
      section: "expedientes",
      year: 2025,
      elemento: "303|2025|1T",
    })
    expect(
      targetOf(
        item({
          objeto: "falta",
          clave: "2.2|2026-01-31|276300|64201|1",
          ejercicio: 2026,
        })
      )
    ).toEqual({
      page: "libro",
      section: "lroe",
      year: 2026,
      elemento: "2.2|2026-01-31|276300|64201|1",
    })
  })

  it("cuenta los códigos de la cola de mayor a menor", () => {
    expect(codigosDeCola(items)).toEqual([
      { codigo: "sin_pdf", recuento: 4 },
      { codigo: "casilla_difiere", recuento: 1 },
      { codigo: "sin_anotacion", recuento: 1 },
    ])
    expect(codigosDeCola([])).toEqual([])
  })

  it("filtra por código, ejercicio y periodo a la vez", () => {
    expect(filtrarCola(items, {})).toHaveLength(6)
    expect(filtrarCola(items, { codigo: "sin_pdf" })).toHaveLength(4)
    expect(
      filtrarCola(items, { codigo: "sin_pdf", ejercicio: 2026 })
    ).toHaveLength(0)
    expect(filtrarCola(items, { ejercicio: 2026 })).toHaveLength(2)
    expect(filtrarCola(items, { periodo: "2T" }).map((i) => i.clave)).toEqual([
      "2026|2T|303|casilla_difiere|24",
    ])
  })

  it("sustituye solo los elementos devueltos, por objeto y clave", () => {
    const tratado = { ...items[0], tratamiento: treated("aceptada") }
    const otroObjeto = { ...items[3], clave: "a" }
    const resultado = aplicarTratados(items, [tratado, otroObjeto])
    expect(resultado).toHaveLength(6)
    expect(resultado[0]).toBe(tratado)
    expect(resultado[1]).toBe(items[1])
    expect(resultado[3]).toBe(items[3])
    expect(aplicarTratados(items, [])).toEqual(items)
  })
})

describe("agruparPorPeriodo", () => {
  it("agrupa por ejercicio y trimestre, del más reciente al más antiguo", () => {
    const grupos = agruparPorPeriodo([
      item({ clave: "a", fecha: "2025-05-05", ejercicio: 2025 }),
      item({ clave: "b", fecha: "2026-11-03", ejercicio: 2026 }),
      item({
        clave: "c",
        objeto: "aviso",
        periodo: "390",
        modelo: "390",
        ejercicio: 2025,
        fecha: "",
      }),
      item({ clave: "d", fecha: "2025-06-30", ejercicio: 2025 }),
      item({
        clave: "e",
        objeto: "aviso",
        periodo: "1T",
        modelo: "303",
        ejercicio: 2025,
        fecha: "",
      }),
    ])
    expect(
      grupos.map((g) => [g.etiqueta, g.elementos.map((e) => e.clave)])
    ).toEqual([
      ["4T 2026", ["b"]],
      ["Anual 2025", ["c"]],
      ["2T 2025", ["a", "d"]],
      ["1T 2025", ["e"]],
    ])
  })
})

describe("sinResumenPorPeriodo", () => {
  it("distingue un servidor sin resumen de uno sin pendientes", () => {
    const base = {
      criterio: "",
      resumen: {
        sin_tratar: 0,
        corregir: 0,
        pendiente: 0,
        aceptada: 0,
        desfasadas: 0,
        cubiertos_por_cierre: 0,
      },
      elementos: [],
      resueltas: [],
    }
    expect(sinResumenPorPeriodo(base)).toBe(true)
    expect(sinResumenPorPeriodo({ ...base, periodos: [] })).toBe(false)
  })
})
