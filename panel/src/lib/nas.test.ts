import { describe, expect, it } from "vitest"

import {
  categoryLabel,
  filterNas,
  nasFiles,
  nasViewer,
  type NasRecord,
} from "./nas.ts"

function record(overrides: Partial<NasRecord>): NasRecord {
  return {
    id: "src-1",
    fuente: "src-1",
    ruta: "originales/smb/Zetesis/Hacienda/303 3 trimestre 2023.pdf",
    categoria: "hacienda",
    ejercicio_en_ruta: 2023,
    tipo_archivo: "pdf",
    copia_de: [],
    texto: null,
    valores: null,
    ...overrides,
  }
}

describe("filterNas", () => {
  const records = [
    record({ id: "a" }),
    record({
      id: "b",
      categoria: "vivienda",
      ruta: "originales/smb/Agresión Institucional/Documentos banco-hipoteca/Piso/IBI 2024.pdf",
    }),
  ]

  it("filtra por categoría y busca en la ruta sin tildes", () => {
    expect(
      filterNas(records, { category: "vivienda", query: "" }).map((r) => r.id)
    ).toEqual(["b"])
    expect(
      filterNas(records, { category: "todas", query: "agresion ibi" }).map(
        (r) => r.id
      )
    ).toEqual([])
    expect(
      filterNas(records, { category: "todas", query: "ibi" }).map((r) => r.id)
    ).toEqual(["b"])
  })
})

describe("categoryLabel", () => {
  it("nombra las categorías conocidas y deja las demás tal cual", () => {
    expect(categoryLabel("seguridad_social_y_laboral")).toBe(
      "Seguridad Social y laboral"
    )
    expect(categoryLabel("nueva")).toBe("nueva")
  })
})

describe("nasFiles", () => {
  it("abre el original, su texto y sus valores extraídos", () => {
    const sources = {
      "src-t": {
        ruta: "extracciones/smb/textos/Zetesis/Hacienda/303 3 trimestre 2023.txt",
      },
      "src-v": {
        ruta: "extracciones/smb/valores/Zetesis/Hacienda/303 3 trimestre 2023.json",
      },
    }
    expect(
      nasFiles(record({ texto: "src-t", valores: "src-v" }), sources)
    ).toEqual([
      {
        label: "Documento",
        ruta: "originales/smb/Zetesis/Hacienda/303 3 trimestre 2023.pdf",
      },
      {
        label: "Valores extraídos",
        ruta: "extracciones/smb/valores/Zetesis/Hacienda/303 3 trimestre 2023.json",
      },
      {
        label: "Texto extraído",
        ruta: "extracciones/smb/textos/Zetesis/Hacienda/303 3 trimestre 2023.txt",
      },
    ])
  })
})

describe("nasViewer", () => {
  it("titula con el nombre del archivo y muestra la categoría legible", () => {
    const viewer = nasViewer(record({}), {})
    expect(viewer.title).toBe("303 3 trimestre 2023.pdf")
    expect((viewer.data as { categoria: string }).categoria).toBe("Hacienda")
    expect(viewer.files).toEqual([
      {
        label: "Documento",
        ruta: "originales/smb/Zetesis/Hacienda/303 3 trimestre 2023.pdf",
      },
    ])
  })
})
