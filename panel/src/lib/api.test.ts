import { afterEach, describe, expect, it, vi } from "vitest"

import {
  ApiError,
  esSinConsultaLroe,
  fetchJson,
  fileUrl,
  prepararCopia,
} from "./api.ts"

describe("fileUrl", () => {
  it("codifica cada segmento de la ruta bajo /archivo/", () => {
    expect(fileUrl("facturas-compra/ Pantalla.pdf")).toBe(
      "/archivo/facturas-compra/%20Pantalla.pdf"
    )
    expect(fileUrl("facturas-compra/010203/1/25/000111 Gasolinera.pdf")).toBe(
      "/archivo/facturas-compra/010203/1/25/000111%20Gasolinera.pdf"
    )
  })
})

function responde(respuesta: Response) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => respuesta)
  )
}

async function falloDe(path: string) {
  try {
    await fetchJson(path)
  } catch (fallo) {
    return fallo
  }
  throw new Error("se esperaba un fallo")
}

describe("fetchJson", () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("lleva el texto y el motivo del servidor en vez del código HTTP", async () => {
    responde(
      new Response(
        "Todavía no hay ninguna consulta del LROE de este obligado",
        {
          status: 409,
          headers: {
            "Content-Type": "text/plain; charset=utf-8",
            "X-Kuestor-Motivo": "sin-consulta-lroe",
          },
        }
      )
    )
    const fallo = await falloDe("lroe/bienes/2026")
    expect(fallo).toBeInstanceOf(ApiError)
    expect((fallo as ApiError).status).toBe(409)
    expect((fallo as ApiError).message).toBe(
      "Todavía no hay ninguna consulta del LROE de este obligado"
    )
    expect(esSinConsultaLroe(fallo)).toBe(true)
  })

  it("sin explicación del servidor dice qué no se pudo cargar sin decir HTTP", async () => {
    responde(new Response("", { status: 502 }))
    const fallo = await falloDe("lroe/bienes/2026")
    expect((fallo as ApiError).message).toBe(
      "No se pudo cargar lroe/bienes/2026 (error 502)"
    )
    expect(esSinConsultaLroe(fallo)).toBe(false)
  })

  it("no enseña la página HTML de un intermediario", async () => {
    responde(
      new Response("<html><body>Bad gateway</body></html>", {
        status: 502,
        headers: { "Content-Type": "text/html" },
      })
    )
    const fallo = await falloDe("lroe/bienes/2026")
    expect((fallo as ApiError).message).toBe(
      "No se pudo cargar lroe/bienes/2026 (error 502)"
    )
  })

  it("solo el motivo del servidor marca la falta de consulta", () => {
    expect(esSinConsultaLroe(new ApiError(409, "otra cosa"))).toBe(false)
    expect(esSinConsultaLroe(new Error("sin-consulta-lroe"))).toBe(false)
    expect(esSinConsultaLroe(new ApiError(409, "x", "sin-consulta-lroe"))).toBe(
      true
    )
  })
})

describe("prepararCopia", () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("manda la contraseña desde el panel y devuelve la dirección de la descarga", async () => {
    const pedir = vi.fn(
      async () =>
        new Response(JSON.stringify({ descarga: "/copia/bajar/vale" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        })
    )
    vi.stubGlobal("fetch", pedir)
    await expect(prepararCopia("una frase larga")).resolves.toBe(
      "/copia/bajar/vale"
    )
    const [ruta, opciones] = pedir.mock.calls[0] as unknown as [
      string,
      RequestInit,
    ]
    expect(ruta).toBe("/copia/preparar")
    expect(opciones.headers).toMatchObject({ "X-Archivo-Panel": "1" })
    expect(JSON.parse(String(opciones.body))).toEqual({
      contrasena: "una frase larga",
    })
  })

  it("lleva el motivo del servidor si no deja copiar", async () => {
    responde(
      new Response("Solo la descarga quien es titular de todos.", {
        status: 403,
        headers: { "Content-Type": "text/plain; charset=utf-8" },
      })
    )
    await expect(prepararCopia("una frase larga")).rejects.toMatchObject({
      status: 403,
      message: "Solo la descarga quien es titular de todos.",
    })
  })
})
