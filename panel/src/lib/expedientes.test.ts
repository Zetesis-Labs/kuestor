import { describe, expect, it } from "vitest"

import {
  agruparPorEjercicio,
  casillasPorRevisar,
  resumenSiguiente,
  cerrables,
  diferenciaResultado,
  etiquetaEstado,
  puedeCerrar,
  puedeReabrir,
  resumen,
  sustituirExpediente,
  textoQuedan,
  tonoEstado,
  type EstadoExpediente,
  type Expediente,
} from "./expedientes.ts"

const e = (parcial: Partial<Expediente>): Expediente => ({
  modelo: "303",
  nombre: "IVA trimestral",
  ejercicio: 2026,
  periodo: "3T",
  plazo_inicio: "2026-10-01",
  plazo_fin: "2026-10-25",
  dias: 3,
  estado: "verificado",
  declaracion: "",
  justificante: "",
  registro: "",
  resultado_declarado: null,
  resultado_libro: null,
  diferencias: 0,
  avisos_altos: 0,
  avisos_medios: 0,
  avisos_aceptados: 0,
  avisos_pendientes: 0,
  siguiente: "",
  estado_derivado: "verificado",
  decision: "",
  nota_decision: "",
  decidido_el: "",
  ...parcial,
})

describe("etiquetaEstado y tonoEstado", () => {
  it("traducen cada estado", () => {
    const esperado: Record<EstadoExpediente, [string, string]> = {
      en_curso: ["En curso", "gris"],
      preparado: ["Preparado", "ambar"],
      en_preparacion: ["En preparación", "ambar"],
      vencido: ["Vencido", "rojo"],
      presentado: ["Presentado", "ambar"],
      presentado_difiere: ["Presentado con diferencias", "rojo"],
      presentado_pendiente: [
        "Presentado con comprobaciones pendientes",
        "ambar",
      ],
      verificado: ["Verificado", "verde"],
      cerrado: ["Cerrado por el titular", "gris"],
    }
    for (const [estado, [etiqueta, tono]] of Object.entries(esperado)) {
      expect(etiquetaEstado(estado as EstadoExpediente)).toBe(etiqueta)
      expect(tonoEstado(estado as EstadoExpediente)).toBe(tono)
    }
  })
})

describe("agruparPorEjercicio", () => {
  it("ordena ejercicios de más reciente a más antiguo y los plazos dentro", () => {
    const grupos = agruparPorEjercicio([
      e({ ejercicio: 2025, plazo_fin: "2025-04-20", periodo: "1T" }),
      e({ ejercicio: 2026, plazo_fin: "2026-10-25", periodo: "3T" }),
      e({ ejercicio: 2026, plazo_fin: "2026-04-20", periodo: "1T" }),
    ])
    expect(grupos.map((g) => g.ejercicio)).toEqual([2026, 2025])
    expect(grupos[0].expedientes.map((x) => x.periodo)).toEqual(["1T", "3T"])
  })

  it("devuelve vacío sin expedientes", () => {
    expect(agruparPorEjercicio([])).toEqual([])
  })
})

describe("resumen", () => {
  it("cuenta por estado, con ceros", () => {
    const r = resumen([
      e({ estado: "vencido" }),
      e({ estado: "vencido" }),
      e({ estado: "verificado" }),
    ])
    expect(r.vencido).toBe(2)
    expect(r.verificado).toBe(1)
    expect(r.preparado).toBe(0)
  })
})

describe("diferenciaResultado", () => {
  it("resta declarado menos libro", () => {
    expect(
      diferenciaResultado({
        resultado_declarado: "-58.32",
        resultado_libro: "-58.32",
      })
    ).toBe("0.00")
    expect(
      diferenciaResultado({
        resultado_declarado: "100.00",
        resultado_libro: "120.50",
      })
    ).toBe("-20.50")
    expect(
      diferenciaResultado({
        resultado_declarado: "-10.00",
        resultado_libro: "-12.05",
      })
    ).toBe("2.05")
  })

  it("es nula si falta alguno", () => {
    expect(
      diferenciaResultado({
        resultado_declarado: null,
        resultado_libro: "1.00",
      })
    ).toBeNull()
    expect(
      diferenciaResultado({
        resultado_declarado: "1.00",
        resultado_libro: null,
      })
    ).toBeNull()
  })
})

describe("textoQuedan", () => {
  it("expresa días restantes y pasados", () => {
    expect(textoQuedan(3)).toBe("quedan 3 días")
    expect(textoQuedan(1)).toBe("queda 1 día")
    expect(textoQuedan(0)).toBe("vence hoy")
    expect(textoQuedan(-1)).toBe("hace 1 día")
    expect(textoQuedan(-12)).toBe("hace 12 días")
  })
})

describe("puedeCerrar y puedeReabrir", () => {
  it("cerrar solo si no está cerrado y reabrir solo si lo está", () => {
    for (const decision of ["", "abierto"] as const) {
      expect(puedeCerrar(e({ decision }))).toBe(true)
      expect(puedeReabrir(e({ decision }))).toBe(false)
    }
    expect(puedeCerrar(e({ decision: "cerrado" }))).toBe(false)
    expect(puedeReabrir(e({ decision: "cerrado" }))).toBe(true)
  })
})

describe("sustituirExpediente", () => {
  it("sustituye solo el de mismo modelo, ejercicio y periodo", () => {
    const lista = [
      e({ modelo: "303", ejercicio: 2024, periodo: "2T" }),
      e({ modelo: "303", ejercicio: 2024, periodo: "3T" }),
      e({ modelo: "130", ejercicio: 2024, periodo: "2T" }),
      e({ modelo: "303", ejercicio: 2025, periodo: "2T" }),
    ]
    const nuevo = e({
      modelo: "303",
      ejercicio: 2024,
      periodo: "2T",
      estado: "cerrado",
      decision: "cerrado",
    })
    const resultado = sustituirExpediente(lista, nuevo)
    expect(resultado[0]).toBe(nuevo)
    expect(resultado.slice(1)).toEqual(lista.slice(1))
    expect(resultado).toHaveLength(4)
  })

  it("no cambia nada si no está en la lista", () => {
    const lista = [e({ periodo: "1T" })]
    expect(sustituirExpediente(lista, e({ periodo: "4T" }))).toEqual(lista)
  })
})

describe("cierres", () => {
  it("deja confirmar un cierre desfasado", () => {
    expect(
      puedeCerrar(e({ decision: "cerrado", cierre_desfasado: true }))
    ).toBe(true)
    expect(puedeCerrar(e({ decision: "cerrado" }))).toBe(false)
  })

  it("propone en bloque los mismos expedientes que se pueden cerrar individualmente", () => {
    const lista = [
      e({ periodo: "1T", presentado: false, estado: "preparado" }),
      e({
        periodo: "2T",
        presentado: true,
        estado: "cerrado",
        decision: "cerrado",
      }),
      e({ periodo: "3T", presentado: false, estado: "en_preparacion" }),
      e({
        periodo: "4T",
        presentado: true,
        estado: "presentado",
        decision: "cerrado",
        cierre_desfasado: true,
      }),
    ]
    expect(cerrables(lista).map((x) => x.periodo)).toEqual(["1T", "3T", "4T"])
  })

  it("nombra el estado de una presentación con comprobaciones pendientes", () => {
    expect(etiquetaEstado("presentado_pendiente")).toBe(
      "Presentado con comprobaciones pendientes"
    )
  })
})

describe("casillasPorRevisar", () => {
  it("no cuenta el desglose ni las comparaciones pendientes como casillas distintas", () => {
    expect(
      casillasPorRevisar(
        e({
          diferencias: 9,
          diferencias_desglose: 6,
          comparaciones_sin_dato: 2,
        })
      )
    ).toEqual({ distintas: 1, desglose: 6, sinDato: 2 })
    expect(casillasPorRevisar(e({ diferencias: 3 }))).toEqual({
      distintas: 3,
      desglose: 0,
      sinDato: 0,
    })
  })
})

describe("resumenSiguiente", () => {
  it("se queda con la primera frase de lo que falta", () => {
    expect(
      resumenSiguiente(
        "Falta el justificante de presentación; 6 casillas sin importe extraído, comparación pendiente"
      )
    ).toBe("Falta el justificante")
    expect(
      resumenSiguiente(
        "Cerrado el 25/10/2026 con un resultado según el libro de 40,00 €; ahora es 45,00 €. Confirma el cierre o reábrelo."
      )
    ).toBe("Cerrado el 25/10/2026 con un resultado según el libro de 40,00 €")
    expect(resumenSiguiente("El periodo sigue abierto")).toBe(
      "El periodo sigue abierto"
    )
    expect(resumenSiguiente("")).toBe("")
    expect(
      resumenSiguiente(
        "Falta contrastar la declaración y el justificante con una versión aceptada; el registro del catálogo G1 no acredita por sí solo la presentación"
      )
    ).toBe("Falta comprobarla con su justificante")
    expect(
      resumenSiguiente(
        "Libro y declaración difieren en 8 casillas; revisar o aceptar en la cola"
      )
    ).toBe("No coincide con tu libro en 8 casillas")
    expect(
      resumenSiguiente(
        "Presentada con justificante (registro G8820); la renta no se recompone desde el libro"
      )
    ).toBe("Presentada con justificante")
  })
})
