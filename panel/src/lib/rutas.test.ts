import { describe, expect, it } from "vitest"

import { escribirRuta, leerRuta, RUTA_POR_DEFECTO, type Ruta } from "./rutas"

describe("leerRuta", () => {
  it("devuelve la ruta por defecto con hash vacío", () => {
    expect(leerRuta("")).toEqual(RUTA_POR_DEFECTO)
    expect(leerRuta("#")).toEqual(RUTA_POR_DEFECTO)
    expect(leerRuta("#/")).toEqual(RUTA_POR_DEFECTO)
  })

  it("lee ejercicio, página y sección", () => {
    expect(leerRuta("#/2025/libro/lroe")).toEqual({
      ejercicio: 2025,
      pagina: "libro",
      seccion: "lroe",
      elemento: null,
    })
  })

  it("admite segmentos opcionales", () => {
    expect(leerRuta("#/2024/declaraciones")).toEqual({
      ejercicio: 2024,
      pagina: "declaraciones",
      seccion: null,
      elemento: null,
    })
    expect(leerRuta("#/2024")).toEqual({
      ejercicio: 2024,
      pagina: "inicio",
      seccion: null,
      elemento: null,
    })
  })

  it("trata el guion como ejercicio sin fijar", () => {
    expect(leerRuta("#/-/archivo/nas")).toEqual({
      ejercicio: null,
      pagina: "archivo",
      seccion: "nas",
      elemento: null,
    })
  })

  it("cae en la ruta por defecto ante valores inválidos", () => {
    expect(leerRuta("#/basura")).toEqual(RUTA_POR_DEFECTO)
    expect(leerRuta("#/20x5/libro")).toEqual(RUTA_POR_DEFECTO)
    expect(leerRuta("#/%E0%A4%A/libro")).toEqual(RUTA_POR_DEFECTO)
  })

  it("conserva el ejercicio si la página no existe", () => {
    expect(leerRuta("#/2025/nada/x")).toEqual({
      ejercicio: 2025,
      pagina: "inicio",
      seccion: null,
      elemento: null,
    })
  })

  it("lee el elemento solo detrás de una sección", () => {
    expect(leerRuta("#/2026/libro/lroe/src-abc-1")).toEqual({
      ejercicio: 2026,
      pagina: "libro",
      seccion: "lroe",
      elemento: "src-abc-1",
    })
    expect(leerRuta("#/2026/libro/lroe/").elemento).toBeNull()
    expect(leerRuta("#/2026/libro//src-abc-1")).toEqual({
      ejercicio: 2026,
      pagina: "libro",
      seccion: null,
      elemento: null,
    })
  })

  it("decodifica la sección y descarta la vacía", () => {
    expect(leerRuta("#/2025/libro/cuadro%20de%20cuentas").seccion).toBe(
      "cuadro de cuentas"
    )
    expect(leerRuta("#/2025/libro/").seccion).toBeNull()
    expect(leerRuta("#/2025/libro/%E0%A4%A").seccion).toBeNull()
  })
})

describe("escribirRuta", () => {
  it("escribe el formato completo", () => {
    expect(
      escribirRuta({
        ejercicio: 2025,
        pagina: "libro",
        seccion: "lroe",
        elemento: null,
      })
    ).toBe("#/2025/libro/lroe")
  })

  it("omite la sección vacía", () => {
    expect(
      escribirRuta({
        ejercicio: 2025,
        pagina: "inicio",
        seccion: null,
        elemento: null,
      })
    ).toBe("#/2025/inicio")
  })

  it("codifica los caracteres no seguros", () => {
    expect(
      escribirRuta({
        ejercicio: 2025,
        pagina: "libro",
        seccion: "a/b ñ?#",
        elemento: null,
      })
    ).toBe("#/2025/libro/a%2Fb%20%C3%B1%3F%23")
  })

  it("escribe el elemento detrás de la sección y nunca sin ella", () => {
    expect(
      escribirRuta({
        ejercicio: 2026,
        pagina: "libro",
        seccion: "lroe",
        elemento: "a b",
      })
    ).toBe("#/2026/libro/lroe/a%20b")
    expect(
      escribirRuta({
        ejercicio: 2026,
        pagina: "libro",
        seccion: null,
        elemento: "a",
      })
    ).toBe("#/2026/libro")
  })

  it("escribe la ruta por defecto como raíz", () => {
    expect(escribirRuta(RUTA_POR_DEFECTO)).toBe("#/")
  })

  it("usa el guion sin ejercicio", () => {
    expect(
      escribirRuta({
        ejercicio: null,
        pagina: "archivo",
        seccion: null,
        elemento: null,
      })
    ).toBe("#/-/archivo")
  })

  it("ida y vuelta", () => {
    const rutas: Ruta[] = [
      RUTA_POR_DEFECTO,
      {
        ejercicio: 2023,
        pagina: "discrepancias",
        seccion: "cola",
        elemento: null,
      },
      {
        ejercicio: null,
        pagina: "libro",
        seccion: "con espacio/barra",
        elemento: null,
      },
      { ejercicio: 2025, pagina: "inicio", seccion: null, elemento: null },
      {
        ejercicio: 2026,
        pagina: "libro",
        seccion: "lroe",
        elemento: "src-abc-1",
      },
    ]
    for (const ruta of rutas) {
      expect(leerRuta(escribirRuta(ruta))).toEqual(ruta)
    }
  })
})

describe("enlaces anteriores de configuración y documentos", () => {
  it("lleva al perfil directo conservando el ejercicio", () => {
    expect(leerRuta("#/2025/declaraciones/situacion/perfil")).toEqual({
      ejercicio: 2025,
      pagina: "configuracion",
      seccion: "perfil",
      elemento: null,
    })
  })
  it("conserva el documento enfocado al mover su sección", () => {
    const destino = {
      ejercicio: 2026,
      pagina: "archivo",
      seccion: "declaraciones",
      elemento: "pdf-123",
    } as const
    expect(leerRuta("#/2026/declaraciones/documentos/pdf-123")).toEqual(destino)
    expect(
      escribirRuta({
        ...destino,
        pagina: "declaraciones",
        seccion: "documentos",
      })
    ).toBe("#/2026/archivo/declaraciones/pdf-123")
  })
  it("conserva el apartado histórico y admite configuración directa", () => {
    expect(leerRuta("#/2026/declaraciones/situacion/confirmaciones")).toEqual({
      ejercicio: 2026,
      pagina: "configuracion",
      seccion: "antecedentes",
      elemento: "confirmaciones",
    })
    expect(leerRuta("#/2026/configuracion/conexiones")).toEqual({
      ejercicio: 2026,
      pagina: "configuracion",
      seccion: "conexiones",
      elemento: null,
    })
  })
})
