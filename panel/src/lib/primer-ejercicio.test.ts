import { describe, expect, it } from "vitest"

import {
  desdePorDefecto,
  ejerciciosQueTraer,
  problemaDeConexion,
  problemaDeExportaciones,
  reconocerExportacion,
} from "./primer-ejercicio.ts"

describe("reconocerExportacion", () => {
  it("reconoce las tres exportaciones con el nombre que les da la sede", () => {
    expect(
      reconocerExportacion("2026 10 12 Gastos y facturas recibidas.csv")
    ).toEqual({ tipo: "Gastos y facturas recibidas", fecha: "2026-10-12" })
    expect(
      reconocerExportacion("2026 10 12 Ingresos y facturas emitidas (1).csv")
    ).toEqual({ tipo: "Ingresos y facturas emitidas", fecha: "2026-10-12" })
    expect(reconocerExportacion("2025 01 31 Bienes.csv")).toEqual({
      tipo: "Bienes",
      fecha: "2025-01-31",
    })
  })

  it("no reconoce un nombre cambiado, otra extensión ni una fecha imposible", () => {
    expect(reconocerExportacion("gastos 2026.csv")).toBeNull()
    expect(
      reconocerExportacion("2026 10 12 Gastos y facturas recibidas.xlsx")
    ).toBeNull()
    expect(reconocerExportacion("2026 02 30 Bienes.csv")).toBeNull()
    expect(reconocerExportacion("2026 13 01 Bienes.csv")).toBeNull()
  })
})

describe("problemaDeExportaciones", () => {
  it("pide al menos una", () => {
    expect(problemaDeExportaciones([])).toBe(
      "Elige las exportaciones del LROE que has descargado de la sede."
    )
  })

  it("explica qué nombre falta en un fichero que la importación no reconocería", () => {
    expect(
      problemaDeExportaciones(["2026 10 12 Bienes.csv", "libro de gastos.csv"])
    ).toBe(
      "«libro de gastos.csv» no conserva el nombre que le da la sede, como «2026 10 12 Gastos y facturas recibidas.csv», y la importación no lo reconocería. Súbelo tal como se descarga."
    )
  })

  it("no admite el mismo fichero dos veces", () => {
    expect(
      problemaDeExportaciones([
        "2026 10 12 Bienes.csv",
        "2026 10 12 Bienes.csv",
      ])
    ).toBe("Has elegido dos veces «2026 10 12 Bienes.csv».")
  })

  it("da por buenas las exportaciones reconocidas", () => {
    expect(
      problemaDeExportaciones([
        "2026 10 12 Bienes.csv",
        "2026 10 12 Gastos y facturas recibidas.csv",
      ])
    ).toBeNull()
  })
})

describe("problemaDeConexion", () => {
  it("pide el certificado y su contraseña cuando todavía no hay ninguno", () => {
    expect(
      problemaDeConexion({
        subeCertificado: true,
        fichero: false,
        contrasena: "x",
        guardada: false,
      })
    ).toBe("Elige el certificado (.p12 o .pfx).")
    expect(
      problemaDeConexion({
        subeCertificado: true,
        fichero: true,
        contrasena: "",
        guardada: false,
      })
    ).toBe("Escribe la contraseña del certificado.")
    expect(
      problemaDeConexion({
        subeCertificado: true,
        fichero: true,
        contrasena: "x",
        guardada: true,
      })
    ).toBeNull()
  })

  it("con un certificado ya guardado solo pide la contraseña si no está guardada", () => {
    expect(
      problemaDeConexion({
        subeCertificado: false,
        fichero: false,
        contrasena: "",
        guardada: false,
      })
    ).toBe("Escribe la contraseña del certificado.")
    expect(
      problemaDeConexion({
        subeCertificado: false,
        fichero: false,
        contrasena: "",
        guardada: true,
      })
    ).toBeNull()
  })
})

describe("ejerciciosQueTraer", () => {
  it("ofrece del actual hacia atrás los diez que admite el servidor", () => {
    const anios = ejerciciosQueTraer(2026)
    expect(anios[0]).toBe(2026)
    expect(anios.at(-1)).toBe(2016)
    expect(anios).toHaveLength(11)
  })

  it("propone por defecto los cuatro anteriores", () => {
    expect(desdePorDefecto(2026)).toBe(2022)
  })
})
