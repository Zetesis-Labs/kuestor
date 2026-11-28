import { mkdirSync, rmSync, writeFileSync } from "node:fs"
import { dirname, join } from "node:path"

import { expect, test } from "@playwright/test"

import { ficheroDeRespuesta } from "../src/historias/nombres"
import { PANTALLAS, type PantallaDelPanel } from "../src/historias/pantallas"

const DESTINO = join(import.meta.dirname, "../src/historias/instancia")
const PANEL = { "X-Archivo-Panel": "1" }
const CORREO = "ane@demo.test"
const CONTRASENA = "demostracion"
const BINARIOS = /\.(pdf|png|jpe?g)$/i

test("captura la instancia de demostración", async ({ page }) => {
  const capturas = process.env.KUESTOR_DEMO_CAPTURAS
  const entrada = await page.request.post("/acceso/entrar", {
    headers: PANEL,
    data: { correo: CORREO, contrasena: CONTRASENA },
  })
  expect(entrada.status(), await entrada.text()).toBe(200)

  const respuestas = new Map<string, string>()
  const documentos = new Map<string, Buffer>()
  const pendientes: Promise<void>[] = []
  page.on("response", (respuesta) => {
    const peticion = respuesta.request()
    const url = new URL(respuesta.url())
    const propia =
      url.pathname.startsWith("/archivo/") ||
      url.pathname.startsWith("/acceso/") ||
      url.pathname === "/copia"
    if (!propia || peticion.method() !== "GET" || respuesta.status() !== 200)
      return
    const fichero = ficheroDeRespuesta(url.pathname, url.search.slice(1))
    if (BINARIOS.test(fichero)) return
    pendientes.push(
      respuesta.text().then(
        (texto) => {
          respuestas.set(fichero, texto)
        },
        () => undefined
      )
    )
  })

  page.on("request", (peticion) => {
    const url = new URL(peticion.url())
    const fichero = ficheroDeRespuesta(url.pathname, "")
    if (!url.pathname.startsWith("/archivo/") || !BINARIOS.test(fichero)) return
    if (peticion.method() !== "GET" || documentos.has(fichero)) return
    pendientes.push(
      page.request.get(url.pathname).then(async (respuesta) => {
        if (respuesta.status() === 200)
          documentos.set(fichero, await respuesta.body())
      })
    )
  })

  if (capturas) mkdirSync(capturas, { recursive: true })
  const fallos: string[] = []
  const reposar = async () => {
    await page.waitForLoadState("networkidle")
    await page.waitForTimeout(300)
    await page.waitForLoadState("networkidle")
  }
  const pantallas: [string, PantallaDelPanel][] = Object.entries(PANTALLAS)
  for (const [nombre, pantalla] of pantallas) {
    await page.goto("about:blank")
    await page.goto(`/${pantalla.ruta}`)
    await expect(page.locator("#root"), nombre).not.toBeEmpty()
    await reposar()
    try {
      for (const paso of pantalla.pasos ?? []) {
        if ("escribir" in paso) {
          await page
            .getByLabel(paso.etiqueta, { exact: true })
            .or(page.getByPlaceholder(paso.etiqueta, { exact: true }))
            .first()
            .fill(paso.escribir, { timeout: 10_000 })
        } else if ("elegir" in paso) {
          await page
            .getByLabel(paso.etiqueta, { exact: true })
            .first()
            .selectOption({ label: paso.elegir }, { timeout: 10_000 })
        } else {
          const exacto = !paso.parcial
          const controles =
            "texto" in paso
              ? page.getByText(paso.texto, { exact: exacto })
              : page.getByRole(paso.rol, { name: paso.nombre, exact: exacto })
          await controles.nth(paso.n ?? 0).click({ timeout: 10_000 })
        }
        await reposar()
      }
      await expect(page.locator('[data-slot="skeleton"]')).toHaveCount(0)
    } catch (error) {
      fallos.push(`${nombre}: ${String(error).split("\n")[0]}`)
    }
    if (capturas)
      await page.screenshot({
        path: join(capturas, `${nombre}.png`),
        fullPage: true,
      })
  }
  await Promise.all(pendientes)

  rmSync(DESTINO, { recursive: true, force: true })
  for (const [fichero, texto] of [...respuestas].sort()) {
    const camino = join(DESTINO, fichero)
    mkdirSync(dirname(camino), { recursive: true })
    const cuerpo = fichero.endsWith(".json")
      ? JSON.stringify(JSON.parse(texto), null, 2) + "\n"
      : texto
    writeFileSync(camino, cuerpo)
  }
  for (const [fichero, cuerpo] of documentos) {
    const camino = join(DESTINO, fichero)
    mkdirSync(dirname(camino), { recursive: true })
    writeFileSync(camino, cuerpo)
  }
  expect(respuestas.size).toBeGreaterThan(10)
  expect(fallos).toEqual([])
})
