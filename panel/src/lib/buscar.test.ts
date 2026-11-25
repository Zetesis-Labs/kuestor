import { describe, expect, it } from "vitest"

import { buscar, importeConsultado, type Fuentes } from "./buscar.ts"
import type { LroeRecord, TaxDocument } from "./types.ts"

const lroe = (id: string, fecha: string, campos: Record<string, string>, tipo: LroeRecord["tipo"] = "gasto"): LroeRecord => ({
  id,
  tipo,
  fecha,
  serie: campos["Serie factura"] ?? null,
  numero: campos["Número factura"] ?? null,
  estado_lroe: "Correcto",
  origen: { fuente: "src", fila: 1 },
  campos_origen: campos,
})

const documento: TaxDocument = {
  id: "doc-303",
  fuente: "src-d",
  ejercicio_catalogado: 2025,
  modelo_catalogado: "303",
  periodo_catalogado: "2T",
  clase_documental: "declaracion",
  registro_segun_catalogo: "G88202500000001E",
  importes_segun_catalogo: { resultado_eur: "612.90" },
  evidencia_asistencia: [],
}

const fuentes: Fuentes = {
  lroe: [
    {
      ejercicio: 2025,
      registros: [
        lroe("l1", "2025-01-12", {
          "ID Emisor": "12345678Z",
          "Apellidos y Nombre o Razón Social Emisor": "MARISQUERIA",
          "Serie factura": "2025",
          "Número factura": "55",
          "Importe total": "112,20 €",
          "Base imponible 1": "102,00 €",
        }),
        lroe("l2", "2025-01-31", {
          "Concepto 1": "64201 - Seguridad social",
          "Importe gasto IRPF 1": "93,47 €",
          Subcapítulo: "2.2 - Gastos sin factura",
        }),
      ],
    },
  ],
  documentos: [{ ejercicio: 2025, registros: [documento] }],
}

describe("importeConsultado", () => {
  it("entiende importes españoles e ingleses", () => {
    expect(importeConsultado("1.694,00")).toBe(169400)
    expect(importeConsultado("1694")).toBe(169400)
    expect(importeConsultado("112,20 €")).toBe(11220)
    expect(importeConsultado("112.20")).toBe(11220)
    expect(importeConsultado("-72,15")).toBe(-7215)
    expect(importeConsultado("marisqueria")).toBeNull()
    expect(importeConsultado("F25")).toBeNull()
  })
})

describe("buscar", () => {
  it("encuentra por contraparte en el LROE y lleva a su anotación", () => {
    const r = buscar(fuentes, "marisqueria")
    expect(r.map((x) => `${x.clase}:${x.id}`)).toEqual(["lroe:l1"])
    expect(r[0].destino).toEqual({
      pagina: "libro",
      seccion: "lroe",
      elemento: "gasto|12345678Z||2025|55||2025-01-12",
    })
  })

  it("encuentra por importe con cualquier formato y por concepto del 2.2", () => {
    expect(buscar(fuentes, "112,20").map((x) => x.id)).toEqual(["l1"])
    expect(buscar(fuentes, "93.47").map((x) => x.id)).toEqual(["l2"])
    expect(buscar(fuentes, "seguridad social")[0]).toMatchObject({ id: "l2", detalle: "Gasto sin factura", importeCentimos: 9347 })
  })

  it("encuentra documentos por registro o modelo", () => {
    expect(buscar(fuentes, "G88202500000001E")[0]).toMatchObject({ clase: "documento", titulo: "303 2T 2025" })
    expect(buscar(fuentes, "612,90")[0].clase).toBe("documento")
  })

  it("exige al menos dos caracteres y respeta el máximo", () => {
    expect(buscar(fuentes, "s")).toEqual([])
    expect(buscar(fuentes, "2025")).toHaveLength(2)
    expect(buscar(fuentes, "2025", 1)).toHaveLength(1)
  })
})
