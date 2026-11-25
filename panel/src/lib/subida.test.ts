import { describe, expect, it } from "vitest"

import {
  CARPETAS,
  componerDestino,
  cuerpoSubida,
  destinoValido,
  formatearBytes,
  nombreSeguro,
} from "./subida"

describe("CARPETAS", () => {
  it("son todas destinos válidos", () => {
    for (const carpeta of CARPETAS) {
      expect(destinoValido(carpeta.destino)).toBe(true)
    }
  })
})

describe("destinoValido", () => {
  it("acepta carpetas de la instancia", () => {
    expect(destinoValido("originales/bizkaia/")).toBe(true)
    expect(destinoValido("datos/x.json")).toBe(true)
  })

  it("rechaza carpetas ajenas y vacío", () => {
    expect(destinoValido("")).toBe(false)
    expect(destinoValido("etc/passwd")).toBe(false)
    expect(destinoValido("/originales/x.pdf")).toBe(false)
    expect(destinoValido("originales")).toBe(false)
  })

  it("rechaza subir de nivel", () => {
    expect(destinoValido("originales/../secreto")).toBe(false)
    expect(destinoValido("originales/..")).toBe(false)
  })
})

describe("nombreSeguro", () => {
  it("quita barras y caracteres de control", () => {
    expect(nombreSeguro("a/b\\c\u0000d\n.pdf")).toBe("abcd.pdf")
  })

  it("conserva nombres normales", () => {
    expect(nombreSeguro("Factura 2025-01.pdf")).toBe("Factura 2025-01.pdf")
  })
})

describe("componerDestino", () => {
  it("devuelve la carpeta sin extra", () => {
    expect(componerDestino("originales/bizkaia/", "")).toBe(
      "originales/bizkaia/"
    )
  })

  it("añade subcarpeta o nombre", () => {
    expect(componerDestino("originales/bizkaia/", "2025/")).toBe(
      "originales/bizkaia/2025/"
    )
    expect(componerDestino("originales/bizkaia/", "x.pdf")).toBe(
      "originales/bizkaia/x.pdf"
    )
  })

  it("no deja pasar ..", () => {
    expect(destinoValido(componerDestino("datos/", "../x"))).toBe(false)
  })
})

describe("cuerpoSubida", () => {
  it("lleva destino y fichero", () => {
    const fichero = new File(["hola"], "x.pdf")
    const cuerpo = cuerpoSubida("originales/bizkaia/", fichero)
    expect(cuerpo.get("destino")).toBe("originales/bizkaia/")
    expect((cuerpo.get("fichero") as File).name).toBe("x.pdf")
  })
})

describe("formatearBytes", () => {
  it("escala unidades", () => {
    expect(formatearBytes(12)).toBe("12 B")
    expect(formatearBytes(2048)).toBe("2.0 KB")
    expect(formatearBytes(3 * 1024 * 1024)).toBe("3.0 MB")
  })
})
