import { describe, expect, it } from "vitest"

import {
  anotacion,
  claveEsperada,
  ejerciciosDeFaltas,
  lroeKey,
  claveAjusteFactura,
  estadoEnvioFactura,
  lroeSummary,
  lroeViewer,
  nombrePropuesto,
  bloqueoReal,
  puedeEnviarReal,
  spanishAmount,
  subcapituloDe,
} from "./lroe.ts"
import type { LroeRecord } from "./types.ts"

function lroe(overrides: Partial<LroeRecord>): LroeRecord {
  return {
    id: "src-l-2",
    tipo: "gasto",
    fecha: "2024-12-21",
    serie: null,
    numero: "T2-101",
    estado_lroe: "Correcto",
    origen: { fuente: "src-l", fila: 2 },
    campos_origen: {},
    ...overrides,
  }
}

describe("spanishAmount", () => {
  it("lee importes en formato español con o sin euro", () => {
    expect(spanishAmount("1.350,75 €")).toBe("1350.75")
    expect(spanishAmount("-49,99 €")).toBe("-49.99")
    expect(spanishAmount("21,00 %")).toBe(null)
    expect(spanishAmount(undefined)).toBe(null)
  })
})

describe("lroeSummary", () => {
  it("suma todas las líneas de base y cuota de un gasto", () => {
    expect(
      lroeSummary(
        lroe({
          campos_origen: {
            "Apellidos y Nombre o Razón Social Emisor": "Sonido Restaurantero",
            "Importe total": "118,40 €",
            "Base imponible 1": "2,70 €",
            "Cuota IVA soportada 1": "0,27 €",
            "Base imponible 2": "2,00 €",
            "Cuota IVA soportada 2": "0,20 €",
          },
        })
      )
    ).toEqual({
      number: "T2-101",
      counterpart: "Sonido Restaurantero",
      base: "4.70",
      vat: "0.47",
      total: "118.40",
    })
  })

  it("lee las casillas de un ingreso y une serie y número", () => {
    expect(
      lroeSummary(
        lroe({
          tipo: "ingreso",
          serie: "F25",
          numero: "0001",
          campos_origen: {
            "Apellidos y Nombre o Razón Social Destinatario": "Cliente SL",
            "D.Fact.: Sujeta no exenta.Base imponible 1": "900,00 €",
            "D.Fact.: Sujeta no exenta.Cuota impuesto 1": "189,00 €",
            "Importe total": "1.089,00 €",
          },
        })
      )
    ).toMatchObject({
      number: "F25 0001",
      counterpart: "Cliente SL",
      base: "900.00",
      vat: "189.00",
    })
  })

  it("identifica un bien por su referencia y descripción", () => {
    expect(
      lroeSummary(
        lroe({
          tipo: "bien",
          numero: null,
          campos_origen: { "Referencia bien": "B1", Descripción: "Portátil" },
        })
      )
    ).toEqual({
      number: "B1",
      counterpart: "Portátil",
      base: null,
      vat: null,
      total: null,
    })
  })
})

describe("lroeViewer", () => {
  it("abre los campos de la fila y la exportación de la que sale", () => {
    const viewer = lroeViewer(
      lroe({
        campos_origen: { "Apellidos y Nombre o Razón Social Emisor": "Sonido" },
      }),
      { "src-l": { ruta: "originales/lroe/gastos.csv" } }
    )
    expect(viewer).toEqual({
      title: "Sonido · T2-101",
      description: "originales/lroe/gastos.csv, fila 2",
      data: {
        estado: "Correcto",
        "Apellidos y Nombre o Razón Social Emisor": "Sonido",
      },
      files: [
        { label: "Exportación LROE", ruta: "originales/lroe/gastos.csv" },
      ],
      review: { objeto: "anotacion", clave: "gasto||||||2024-12-21" },
    })
  })

  it("abre antes la factura enlazada y sus copias", () => {
    const viewer = lroeViewer(
      lroe({
        documentos_originales: [
          { fuente: "src-pdf", emparejamiento: "numero" },
          {
            fuente: "src-copia",
            emparejamiento: "copia_identica",
            copia_de: "src-pdf",
          },
          { fuente: "src-falta", emparejamiento: "numero" },
        ],
      }),
      {
        "src-l": { ruta: "originales/lroe/gastos.csv" },
        "src-pdf": { ruta: "facturas-compra/T2-101 Sonido.pdf" },
        "src-copia": { ruta: "originales/holded/adjuntos/compra/x.pdf" },
      }
    )
    expect(viewer.files).toEqual([
      { label: "Factura", ruta: "facturas-compra/T2-101 Sonido.pdf" },
      { label: "Exportación LROE", ruta: "originales/lroe/gastos.csv" },
    ])
    expect(viewer.description).toContain(
      "copia idéntica en originales/holded/adjuntos/compra/x.pdf"
    )
  })

  it("enseña una sola vez el mismo PDF aunque esté en el lote, en Holded y en el NAS", () => {
    const viewer = lroeViewer(
      lroe({
        documentos_originales: [
          { fuente: "src-lote", emparejamiento: "numero" },
          {
            fuente: "src-holded",
            emparejamiento: "copia_identica",
            copia_de: "src-lote",
          },
          { fuente: "src-nas", emparejamiento: "numero_en_el_texto" },
          { fuente: "src-otro", emparejamiento: "numero_aproximado" },
        ],
      }),
      {
        "src-l": { ruta: "originales/lroe/gastos.csv" },
        "src-lote": { ruta: "facturas-compra/F-23/f.pdf", sha256: "aaa" },
        "src-holded": {
          ruta: "originales/holded/adjuntos/f.pdf",
          sha256: "aaa",
        },
        "src-nas": { ruta: "originales/smb/Zetesis/f.pdf", sha256: "aaa" },
        "src-otro": { ruta: "originales/smb/Zetesis/abono.pdf", sha256: "bbb" },
      }
    )
    expect(viewer.files).toEqual([
      { label: "Factura", ruta: "facturas-compra/F-23/f.pdf" },
      { label: "Otro PDF", ruta: "originales/smb/Zetesis/abono.pdf" },
      { label: "Exportación LROE", ruta: "originales/lroe/gastos.csv" },
    ])
    expect(viewer.description).toContain("2 copias idénticas")
  })

  it("llama justificantes a los documentos de un gasto sin factura", () => {
    const viewer = lroeViewer(
      lroe({
        documentos_originales: [
          {
            fuente: "src-pedido",
            emparejamiento: "justificante_gasto_sin_factura",
          },
          {
            fuente: "src-pago",
            emparejamiento: "justificante_gasto_sin_factura",
          },
        ],
      }),
      {
        "src-l": { ruta: "originales/lroe/servicio/x/140-2026-2.2-p1.xml" },
        "src-pedido": {
          ruta: "originales/gastos-sin-factura/a.pdf",
          sha256: "a",
        },
        "src-pago": {
          ruta: "originales/gastos-sin-factura/b.png",
          sha256: "b",
        },
      }
    )
    expect(viewer.files.slice(0, 2)).toEqual([
      { label: "Justificante 1", ruta: "originales/gastos-sin-factura/a.pdf" },
      { label: "Justificante 2", ruta: "originales/gastos-sin-factura/b.png" },
    ])
  })
})

describe("lroeKey", () => {
  it("usa los mismos campos que la clave de anotación de Go", () => {
    expect(
      lroeKey(
        lroe({
          fecha: "2026-03-14",
          campos_origen: {
            "ID Emisor": "DE111222333",
            "Serie factura": "2026",
            "Número factura": " 2026100001 ",
          },
        })
      )
    ).toBe("gasto|DE111222333||2026|2026100001||2026-03-14")
  })
})

describe("claveAjusteFactura", () => {
  it("identifica la factura 2.1 de la consulta sin confundirla con la clave de anotación", () => {
    expect(
      claveAjusteFactura(
        lroe({
          fecha: "2024-05-27",
          campos_origen: {
            "ID Emisor": " B00000001 ",
            "Serie factura": "2024",
            "Número factura": "F-1",
            "ID Destinatario": "99999999R",
          },
        })
      )
    ).toBe("2.1|B00000001|2024|F-1|2024-05-27")
  })

  it("no ofrece edición 2.1 para ingreso, bien o gasto sin número", () => {
    expect(claveAjusteFactura(lroe({ tipo: "ingreso" }))).toBeNull()
    expect(claveAjusteFactura(lroe({ tipo: "bien" }))).toBeNull()
    expect(claveAjusteFactura(lroe({ numero: null }))).toBeNull()
  })
})

describe("estadoEnvioFactura", () => {
  const detalle = { real: null }
  it("distingue pruebas, retirada y falta de respuesta del envío real", () => {
    expect(
      estadoEnvioFactura(
        { estado: "preparado", real: null, solo_pruebas: true },
        detalle,
        "f"
      )
    ).toContain("solo de pruebas")
    expect(
      estadoEnvioFactura({ estado: "retirado", real: "Correcto" }, detalle, "f")
    ).toContain("retirado")
    expect(
      estadoEnvioFactura(
        { estado: "sin_respuesta", real: "Correcto" },
        detalle,
        "f"
      )
    ).toContain("resultado incierto")
  })

  it("conserva los errores aceptados aunque la comprobación global cuente cero diferencias", () => {
    expect(
      estadoEnvioFactura(
        { estado: "verificado", real: "AceptadoConErrores" },
        {
          real: {
            registros: [
              {
                id: "f",
                estado: "AceptadoConErrores",
                codigo: "B4_2000116",
                descripcion: "Aviso",
              },
            ],
            verificacion: { discrepancias: [] },
          },
        },
        "f"
      )
    ).toContain("Aceptado con errores y comprobado: B4_2000116 Aviso")
  })

  it("muestra la discrepancia de esta factura aunque otras estén correctas", () => {
    expect(
      estadoEnvioFactura(
        { estado: "verificado", real: "Correcto" },
        {
          real: {
            registros: [
              { id: "f", estado: "Correcto", codigo: "", descripcion: "" },
            ],
            verificacion: { discrepancias: [{ clave: "f" }] },
          },
        },
        "f"
      )
    ).toContain("detectó diferencias")
  })

  it("considera comprobada una factura correcta cuando la discrepancia global afecta a otra", () => {
    expect(
      estadoEnvioFactura(
        { estado: "verificado", real: "Correcto" },
        {
          real: {
            registros: [
              { id: "f", estado: "Correcto", codigo: "", descripcion: "" },
            ],
            verificacion: { discrepancias: [{ clave: "otra" }] },
          },
        },
        "f"
      )
    ).toBe("Enviado y comprobado")
  })
})

describe("ejerciciosDeFaltas", () => {
  it("lista los ejercicios distintos y ordenados", () => {
    expect(
      ejerciciosDeFaltas([
        { mes: "2026-10" },
        { mes: "2025-12" },
        { mes: "2026-01" },
      ])
    ).toEqual(["2025", "2026"])
    expect(ejerciciosDeFaltas([])).toEqual([])
  })
})

describe("nombrePropuesto", () => {
  it("une la primera regla y el ejercicio en minúsculas y guiones", () => {
    expect(
      nombrePropuesto(
        [
          { regla: "RETA", mes: "2026-09" },
          { regla: "otra", mes: "2026-10" },
        ],
        new Date("2026-10-22")
      )
    ).toBe("reta-2026")
    expect(
      nombrePropuesto(
        [{ regla: "Cuota Autónomos_1", mes: "2025-03" }],
        new Date("2026-10-22")
      )
    ).toBe("cuota-autonomos-1-2025")
  })

  it("usa el año de hoy si no hay faltas", () => {
    expect(nombrePropuesto([], new Date("2026-10-22"))).toBe("expediente-2026")
  })
})

describe("puedeEnviarReal", () => {
  it("exige preparado y pruebas correctas", () => {
    expect(
      puedeEnviarReal({ estado: "preparado", pruebas: "Correcto · 3" })
    ).toBe(true)
    expect(puedeEnviarReal({ estado: "preparado", pruebas: null })).toBe(false)
    expect(puedeEnviarReal({ estado: "preparado", pruebas: "Rechazado" })).toBe(
      false
    )
    expect(puedeEnviarReal({ estado: "enviado", pruebas: "Correcto" })).toBe(
      false
    )
  })
})

describe("anotacion", () => {
  it("convierte un gasto con factura a céntimos y conserva el NIF", () => {
    const a = anotacion(
      lroe({
        campos_origen: {
          "ID Emisor": "B00000000",
          "Apellidos y Nombre o Razón Social Emisor": "Proveedor",
          "Número factura": "T2-101",
          "Importe total": "121,00 €",
          "Base imponible 1": "100,00 €",
          "Cuota IVA soportada 1": "21,00 €",
          "Cuota IVA deducible 1": "10,50 €",
        },
      })
    )
    expect(a).toMatchObject({
      subcapitulo: "2.1",
      nif: "B00000000",
      contraparte: "Proveedor",
      correcta: true,
      baseCentimos: 10000,
      cuotaCentimos: 2100,
      deducibleCentimos: 1050,
      totalCentimos: 12100,
      gastoIrpfCentimos: 0,
    })
  })

  it("reconoce un gasto sin factura por su subcapítulo y usa el concepto como contraparte", () => {
    const a = anotacion(
      lroe({
        numero: null,
        campos_origen: {
          "Fecha operación": "31/01/2025",
          "Concepto 1":
            "64201 - Seguridad social a cargo de la empresa: autónomos",
          "Línea 1": "1",
          "Importe gasto IRPF 1": "93,47 €",
          Subcapítulo: "2.2 - Gastos sin factura y periodificaciones",
        },
      })
    )
    expect(a.subcapitulo).toBe("2.2")
    expect(a.gastoIrpfCentimos).toBe(9347)
    expect(a.contraparte).toBe(
      "64201 - Seguridad social a cargo de la empresa: autónomos"
    )
    expect(a.nif).toBeNull()
  })

  it("deduce el 2.2 sin la columna Subcapítulo cuando hay concepto y no hay número", () => {
    expect(
      subcapituloDe(
        lroe({
          campos_origen: {
            "Concepto 1": "x",
            "Importe gasto IRPF 1": "1,00 €",
          },
        })
      )
    ).toBe("2.2")
  })

  it("lee ingresos con retención y NIF del destinatario", () => {
    const a = anotacion(
      lroe({
        tipo: "ingreso",
        serie: "F25",
        numero: "0001",
        estado_lroe: "Anulado",
        campos_origen: {
          "ID Destinatario": "F12345678",
          "Apellidos y Nombre o Razón Social Destinatario": "Coop",
          "Retención soportada": "210,00 €",
          "D.Fact.: Sujeta no exenta.Base imponible 1": "1.400,00 €",
          "D.Fact.: Sujeta no exenta.Cuota impuesto 1": "294,00 €",
          "Importe total": "1.694,00 €",
        },
      })
    )
    expect(a).toMatchObject({
      subcapitulo: "1.1",
      nif: "F12345678",
      correcta: false,
      baseCentimos: 140000,
      cuotaCentimos: 29400,
      retencionCentimos: 21000,
      totalCentimos: 169400,
    })
  })
})

describe("claveEsperada", () => {
  it("compone la clave de una anotación del 2.2 como la cola de faltas", () => {
    expect(
      claveEsperada(
        lroe({
          fecha: "2026-01-31",
          numero: null,
          campos_origen: {
            "Actividad 1": "276300",
            "Concepto 1":
              "64201 - Seguridad social a cargo de la empresa: autónomos",
            "Línea 1": "1",
            Subcapítulo: "2.2 - Gastos sin factura y periodificaciones",
          },
        })
      )
    ).toBe("2.2|2026-01-31|276300|64201|1")
    expect(
      claveEsperada(lroe({ campos_origen: { "Número factura": "1" } }))
    ).toBeNull()
  })
})

describe("bloqueoReal", () => {
  it("una semilla nunca va al real y el 2.1 exige verificar en pruebas sin diferencias", () => {
    const base = {
      estado: "preparado",
      pruebas: "Correcto",
      subcapitulo: "2.1",
    }
    expect(bloqueoReal({ ...base, solo_pruebas: true })).toMatch(/semilla/)
    expect(bloqueoReal({ ...base, verificacion_pruebas: null })).toMatch(
      /Falta verificar/
    )
    expect(bloqueoReal({ ...base, verificacion_pruebas: 2 })).toMatch(
      /2 facturas/
    )
    expect(bloqueoReal({ ...base, verificacion_pruebas: 0 })).toBeNull()
    expect(
      bloqueoReal({
        estado: "preparado",
        pruebas: "Correcto",
        subcapitulo: "2.2",
      })
    ).toBeNull()
    expect(
      bloqueoReal({ ...base, pruebas: "Incorrecto", verificacion_pruebas: 0 })
    ).toMatch(/Correcto/)
  })

  it("un ensayo válido anterior autoriza el real aunque el último ensayo diera duplicado", () => {
    const repetido = {
      estado: "preparado",
      pruebas: "Incorrecto",
      subcapitulo: "2.1",
      verificacion_pruebas: 0,
    }
    expect(bloqueoReal(repetido)).toMatch(/Correcto/)
    expect(
      bloqueoReal({ ...repetido, ensayo_valido: "2026-11-12T13:13:30+01:00" })
    ).toBeNull()
    expect(
      bloqueoReal({
        ...repetido,
        ensayo_valido: "2026-11-12T13:13:30+01:00",
        solo_pruebas: true,
      })
    ).toMatch(/semilla/)
  })

  it("usa la necesidad de verificación del expediente 2.2 sin bloquear altas antiguas", () => {
    const base = {
      estado: "preparado",
      pruebas: "Correcto",
      subcapitulo: "2.2",
      requiere_verificacion: true,
    }
    expect(bloqueoReal({ ...base })).toMatch(/Falta verificar/)
    expect(bloqueoReal({ ...base, verificacion_pruebas: 1 })).toMatch(
      /1 anotaci/
    )
    expect(bloqueoReal({ ...base, verificacion_pruebas: 0 })).toBeNull()
    expect(bloqueoReal({ ...base, requiere_verificacion: false })).toBeNull()
    expect(
      bloqueoReal({
        estado: "preparado",
        pruebas: "Correcto",
        subcapitulo: "2.2",
      })
    ).toBeNull()
  })
})
