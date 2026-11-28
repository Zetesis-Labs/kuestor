import { describe, expect, it } from "vitest"

import {
  documentRows,
  documentViewer,
  filterDocuments,
  modelLabel,
} from "./documents.ts"
import type { TaxDocument } from "./types.ts"

const dataSources = {
  "src-303": { ruta: "originales/bizkaia/12345678Z_0002120485.pdf" },
  "src-036": { ruta: "originales/bizkaia/12345678Z_JUSTIFICANTE_5350448.pdf" },
  "src-liq": { ruta: "originales/bizkaia/2600000001.pdf" },
  "src-casillas": {
    ruta: "extracciones/bizkaia/casillas/12345678Z_0002120485.json",
  },
}
const assistanceSources = {
  liquidacion_2025: {
    ruta: "originales/bizkaia/2600000001.pdf",
    tipo: "documento_original",
    detalle: "Liquidación provisional 25-UA4083961-18, fechada 16/06/2026.",
  },
}

const documents: [number | null, TaxDocument[]][] = [
  [
    2026,
    [
      {
        id: "src-303",
        fuente: "src-303",
        ejercicio_catalogado: 2026,
        modelo_catalogado: "303",
        periodo_catalogado: "1T",
        clase_documental: "declaracion",
        estado_segun_catalogo: "historico descargado",
        importes_segun_catalogo: { resultado_eur: "58.32" },
        evidencia_asistencia: [],
        casillas: { "36": "-58.32", "38": "58.32" },
        extraccion_casillas: "src-casillas",
        validacion: { modelo: "303", cumple: true, reglas: [] },
      },
    ],
  ],
  [
    2023,
    [
      {
        id: "src-036",
        fuente: "src-036",
        ejercicio_catalogado: 2023,
        modelo_catalogado: "036",
        clase_documental: "justificante",
        evidencia_asistencia: [],
      },
    ],
  ],
  [
    2025,
    [
      {
        id: "src-liq",
        fuente: "src-liq",
        ejercicio_catalogado: 2025,
        clase_documental: "documento_original",
        evidencia_asistencia: ["liquidacion_2025"],
      },
    ],
  ],
]

describe("modelLabel", () => {
  it("nombra los modelos conocidos y deja el código en los demás", () => {
    expect(modelLabel("303")).toBe("303 · IVA trimestral")
    expect(modelLabel("036")).toBe("036 · Declaración censal")
    expect(modelLabel("IRPF")).toBe("IRPF · Renta")
    expect(modelLabel("opcionBatuz")).toBe("opcionBatuz")
    expect(modelLabel(undefined)).toBe("Sin modelo")
  })
})

describe("documentRows", () => {
  const rows = documentRows(documents, dataSources, assistanceSources)

  it("aplana los documentos de todos los ejercicios con su PDF", () => {
    expect(rows.map((r) => r.id)).toEqual(["src-303", "src-liq", "src-036"])
    expect(rows[0]).toMatchObject({
      year: 2026,
      model: "303",
      period: "1T",
      kind: "declaracion",
      result: "58.32",
      url: "/archivo/originales/bizkaia/12345678Z_0002120485.pdf",
      boxes: 2,
      valid: true,
      boxesPath: "extracciones/bizkaia/casillas/12345678Z_0002120485.json",
    })
    expect(rows[2]).toMatchObject({ boxes: 0, valid: null, boxesPath: null })
  })

  it("describe los documentos sin modelo con el detalle de su evidencia", () => {
    expect(rows[1].description).toBe(
      "Liquidación provisional 25-UA4083961-18, fechada 16/06/2026."
    )
  })
})

describe("filterDocuments", () => {
  const rows = documentRows(documents, dataSources, assistanceSources)

  it("filtra por ejercicio, modelo y texto", () => {
    expect(
      filterDocuments(rows, { year: "2023", model: "todos", query: "" }).map(
        (r) => r.id
      )
    ).toEqual(["src-036"])
    expect(
      filterDocuments(rows, { year: "todos", model: "303", query: "" }).map(
        (r) => r.id
      )
    ).toEqual(["src-303"])
    expect(
      filterDocuments(rows, {
        year: "todos",
        model: "todos",
        query: "liquidacion",
      }).map((r) => r.id)
    ).toEqual(["src-liq"])
  })
})

describe("documentViewer", () => {
  it("abre la validación, las casillas, el PDF y todos los valores extraídos", () => {
    const [row] = documentRows(documents, dataSources, assistanceSources)
    const viewer = documentViewer(row, assistanceSources)
    expect(viewer.title).toBe("303 · IVA trimestral · 1T · 2026")
    expect(Object.keys(viewer.data as object).slice(0, 2)).toEqual([
      "validacion",
      "casillas",
    ])
    expect(viewer.files).toEqual([
      {
        label: "Documento",
        ruta: "originales/bizkaia/12345678Z_0002120485.pdf",
      },
      {
        label: "Todos los valores extraídos",
        ruta: "extracciones/bizkaia/casillas/12345678Z_0002120485.json",
      },
    ])
  })

  it("añade el detalle de la evidencia de asistencia", () => {
    const row = documentRows(documents, dataSources, assistanceSources)[1]
    const data = documentViewer(row, assistanceSources).data as {
      evidencia: { clave: string; detalle: string }[]
    }
    expect(data.evidencia[0]).toMatchObject({ clave: "liquidacion_2025" })
  })
})
