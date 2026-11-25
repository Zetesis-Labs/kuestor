import { mkdirSync } from "node:fs"
import { join } from "node:path"

import { expect, test } from "@playwright/test"

type Indice = {
  entries: Record<
    string,
    { id: string; title: string; name: string; type: string }
  >
}

const FALLOS = [
  "No se pudo cargar",
  "No se ha podido",
  "No está en la instancia de demostración",
]

test("todas las historias se pintan sin servidor y sin errores", async ({
  page,
  request,
}) => {
  const capturas = process.env.KUESTOR_HISTORIAS_CAPTURAS
  if (capturas) mkdirSync(capturas, { recursive: true })
  const indice = (await (await request.get("/index.json")).json()) as Indice
  const historias = Object.values(indice.entries).filter(
    (entrada) => entrada.type === "story"
  )
  expect(historias.length).toBeGreaterThan(20)

  const errores: string[] = []
  let actual = ""
  page.on("pageerror", (error) => errores.push(`${actual}: ${error.message}`))
  page.on("requestfailed", (peticion) =>
    errores.push(`${actual}: no se pudo pedir ${peticion.url()}`)
  )

  for (const historia of historias) {
    actual = `${historia.title} › ${historia.name}`
    await page.goto("about:blank")
    await page.goto(`/iframe.html?viewMode=story&id=${historia.id}`)
    const raiz = page.locator("#storybook-root")
    await expect(raiz).not.toBeEmpty()
    if (historia.title.startsWith("Pantallas"))
      await expect(page.locator("body"), actual).toHaveAttribute(
        "data-pasos",
        "dados",
        { timeout: 30_000 }
      )
    await page.waitForLoadState("networkidle")
    await expect
      .soft(raiz.locator('[data-slot="skeleton"]'), actual)
      .toHaveCount(0)
    if (!historia.tags?.includes("fallo"))
      for (const fallo of FALLOS)
        await expect.soft(raiz.getByText(fallo), actual).toHaveCount(0)
    if (capturas)
      await page.screenshot({
        path: join(capturas, `${historia.id}.png`),
        fullPage: true,
      })
  }
  expect(errores).toEqual([])
})
