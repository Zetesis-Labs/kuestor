import { describe, expect, it } from "vitest"

import { fraseComparacion, resumirComparacion } from "./comparacion.ts"
import type { Simulation } from "./vat.ts"

const simulacion = (
  resultado: string | null,
  diferencias: Simulation["diferencias"] = [],
  incompleta = false
): Simulation => ({
  modelo: "303",
  incompleta,
  casillas:
    resultado === null
      ? []
      : [{ casilla: "36", concepto: "Resultado", importe: resultado }],
  gastos_por_tipo: [],
  diferencias,
  avisos: [],
})

describe("resumirComparacion", () => {
  it("distingue un resultado igual de dos casillas distintas", () => {
    const resultado = resumirComparacion({
      simulation: simulacion("100.00", [
        {
          casilla: "10",
          concepto: "Base",
          simulado: "30.00",
          declarado: "20.00",
          diferencia: "10.00",
          clase: "difiere",
        },
        {
          casilla: "20",
          concepto: "Cuota",
          simulado: "21.00",
          declarado: "20.00",
          diferencia: "1.00",
          clase: "arrastre",
        },
      ]),
      declaredResult: "100.00",
      hayDeclaracion: true,
    })
    expect(resultado).toEqual({
      estadoResultado: "igual",
      casillasDistintas: 2,
      casillasSinDatos: 0,
      casillasDesglose: 0,
      texto: "Resultado igual; 2 casillas distintas",
      tono: "aviso",
    })
  })

  it("marca un resultado distinto aunque no haya casillas comparadas", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("100.00"),
        declaredResult: "95.00",
        hayDeclaracion: true,
      })
    ).toMatchObject({
      estadoResultado: "distinto",
      casillasDistintas: 0,
      tono: "error",
    })
  })

  it("no afirma igualdad si falta presentación o resultado calculado", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("100.00"),
        declaredResult: "100.00",
        hayDeclaracion: false,
      })
    ).toMatchObject({
      estadoResultado: "sin_datos",
      texto: "Sin declaración disponible para comparar",
    })
    expect(
      resumirComparacion({
        simulation: simulacion(null),
        declaredResult: "100.00",
        hayDeclaracion: true,
      }).estadoResultado
    ).toBe("sin_datos")
  })

  it("no interpreta un resultado ilegible como cero", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("0.00"),
        declaredResult: "sin extraer",
        hayDeclaracion: true,
      })
    ).toMatchObject({ estadoResultado: "sin_datos", tono: "aviso" })
  })

  it("distingue una presentación sin resultado legible de la ausencia de presentación", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("100.00"),
        declaredResult: null,
        hayDeclaracion: true,
      }).texto
    ).toBe(
      "La declaración está disponible, pero falta su resultado para comparar"
    )
  })

  it("prioriza un cálculo incompleto frente a un resultado numéricamente igual", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("100.00", [], true),
        declaredResult: "100.00",
        hayDeclaracion: true,
      })
    ).toMatchObject({ estadoResultado: "incompleto", tono: "aviso" })
  })

  it("un importe sin extraer no convierte un cálculo completo en incompleto", () => {
    const simulation = simulacion("100.00", [
      {
        casilla: "74",
        concepto: "Desglose",
        simulado: "10.00",
        declarado: null,
        diferencia: null,
        clase: "sin_dato",
      },
    ])
    simulation.avisos = [
      {
        codigo: "casilla_sin_recomponer",
        gravedad: "alta",
        impacto: "sin_determinar",
        texto: "Falta comprobar si afecta a la liquidación",
      },
    ]
    expect(
      resumirComparacion({
        simulation,
        declaredResult: "100.00",
        hayDeclaracion: true,
      })
    ).toMatchObject({
      estadoResultado: "igual",
      casillasSinDatos: 1,
      casillasDesglose: 0,
      texto: "Resultado igual; 1 sin datos comparables",
      tono: "aviso",
    })
  })

  it("respeta los dos céntimos de redondeo y excluye sus casillas del recuento", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("100.02", [
          {
            casilla: "10",
            concepto: "Base",
            simulado: "100.02",
            declarado: "100.00",
            diferencia: "0.02",
            clase: "redondeo",
          },
        ]),
        declaredResult: "100.00",
        hayDeclaracion: true,
      })
    ).toEqual({
      estadoResultado: "igual",
      casillasDistintas: 0,
      casillasSinDatos: 0,
      casillasDesglose: 0,
      texto: "Resultado igual",
      tono: "normal",
    })
  })

  it("separa casillas sin dato de diferencias confirmadas", () => {
    expect(
      resumirComparacion({
        simulation: simulacion("99.00", [
          {
            casilla: "74",
            concepto: "Pendiente",
            simulado: "",
            declarado: "10.00",
            diferencia: null,
            clase: "sin_dato",
          },
          {
            casilla: "75",
            concepto: "Pendiente",
            simulado: "",
            declarado: "20.00",
            diferencia: null,
            clase: "sin_dato",
          },
          {
            casilla: "10",
            concepto: "Base",
            simulado: "20.00",
            declarado: "19.00",
            diferencia: "1.00",
            clase: "difiere",
          },
        ]),
        declaredResult: "99.00",
        hayDeclaracion: true,
      })
    ).toEqual({
      estadoResultado: "igual",
      casillasDistintas: 1,
      casillasSinDatos: 2,
      casillasDesglose: 0,
      texto: "Resultado igual; 1 casilla distinta; 2 sin datos comparables",
      tono: "aviso",
    })
  })

  it("no cuenta una diferencia de desglose como casilla distinta", () => {
    const resultado = resumirComparacion({
      simulation: simulacion("100.00", [
        {
          casilla: "74",
          concepto: "Gastos al 21 %: base imponible",
          simulado: "560.00",
          declarado: "650.00",
          diferencia: "90.00",
          clase: "desglose",
        },
        {
          casilla: "75",
          concepto: "Gastos al 21 %: cuota soportada",
          simulado: "117.60",
          declarado: "136.50",
          diferencia: "18.90",
          clase: "desglose",
        },
      ]),
      declaredResult: "100.00",
      hayDeclaracion: true,
    })
    expect(resultado).toEqual({
      estadoResultado: "igual",
      casillasDistintas: 0,
      casillasSinDatos: 0,
      casillasDesglose: 2,
      texto: "Resultado igual; 2 diferencias de desglose",
      tono: "aviso",
    })
  })
})

describe("fraseComparacion", () => {
  it("dice en llano si coincide con lo presentado", () => {
    expect(
      fraseComparacion({ estadoResultado: "igual" }, "10.00", "10.00", true)
    ).toEqual({
      texto: "Coincide con lo presentado.",
      tono: "verde",
    })
    const distinto = fraseComparacion(
      { estadoResultado: "distinto" },
      "742.50",
      "750.76",
      true
    )
    expect(distinto.tono).toBe("rojo")
    expect(distinto.texto).toMatch(
      /^No coincide con lo presentado: la diferencia es de 8,26\s€\.$/
    )
    expect(
      fraseComparacion({ estadoResultado: "incompleto" }, null, "1.00", true)
        .tono
    ).toBe("ambar")
    expect(
      fraseComparacion({ estadoResultado: "sin_datos" }, null, "1.00", false)
    ).toEqual({
      texto: "Todavía no hay declaración presentada.",
      tono: "gris",
    })
  })
})

describe("fraseComparacion de lo ya decidido", () => {
  it("no pinta en rojo una diferencia que diste por buena o cerraste", () => {
    expect(
      fraseComparacion(
        { estadoResultado: "distinto" },
        "742.50",
        "750.76",
        true,
        "aceptado"
      )
    ).toMatchObject({
      tono: "gris",
    })
    expect(
      fraseComparacion(
        { estadoResultado: "distinto" },
        "742.50",
        "750.76",
        true,
        "cerrado"
      ).texto
    ).toMatch(/cerraste el expediente\.$/)
    expect(
      fraseComparacion(
        { estadoResultado: "igual" },
        "1.00",
        "1.00",
        true,
        "cerrado"
      )
    ).toEqual({
      texto: "Coincide con lo presentado.",
      tono: "verde",
    })
  })
})

it("no afirma igualdad ni diferencia de un resultado anual con pagos desconocidos", () => {
  for (const declarado of ["100.00", "200.00"]) {
    const simulation: Simulation = {
      ...simulacion("100.00"),
      modelo: "390",
      casillas: [{ casilla: "110", concepto: "Resultado", importe: "100.00" }],
      casillas_propuestas: ["99", "110"],
    }
    const resumen = resumirComparacion({
      simulation,
      declaredResult: declarado,
      hayDeclaracion: true,
    })
    expect(resumen.estadoResultado).toBe("sin_datos")
    expect(resumen.texto).toContain("pagos")
    expect(resumen.tono).not.toBe("error")
    expect(
      fraseComparacion(resumen, declarado, "100.00", true).texto
    ).toContain("pagos")
  }
})
