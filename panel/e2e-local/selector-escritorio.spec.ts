import { expect, test, type Page } from "@playwright/test"

async function abrirSelector(
  page: Page,
  invocar: (comando: string, argumentos: Record<string, unknown>) => unknown,
) {
  await page.exposeFunction("invocarDePrueba", invocar)
  await page.addInitScript(() => {
    Object.defineProperty(window, "__TAURI_INTERNALS__", {
      value: { invoke: (...args: unknown[]) => Reflect.get(window, "invocarDePrueba")(...args) },
    })
  })
  await page.goto("/selector.html")
}

test("espera al estado de la instalación antes de ofrecer el cifrado", async ({ page }) => {
  let informar!: (nueva: boolean) => void
  const primeraInstalacion = new Promise<boolean>((resolve) => { informar = resolve })
  const aperturas: Record<string, unknown>[] = []
  await abrirSelector(page, (comando, argumentos) => {
    if (comando === "primera_instalacion") return primeraInstalacion
    if (comando === "iniciar_local") aperturas.push(argumentos)
  })
  const abrir = page.getByRole("button", { name: "Abrir Kuestor" })
  await expect(abrir).toBeDisabled()
  informar(true)
  await page.getByRole("checkbox", { name: /Cifrar la base de datos/ }).check()
  await abrir.click()
  await expect.poll(() => aperturas).toEqual([{ cifrarBase: true }])
})

test("un fallo al consultar la instalación bloquea la apertura local y permite conectar por HTTPS", async ({ page }) => {
  const aperturas: Record<string, unknown>[] = []
  await abrirSelector(page, (comando, argumentos) => {
    if (comando === "primera_instalacion") throw new Error("carpeta inaccesible")
    if (comando === "abrir_remoto") aperturas.push(argumentos)
  })
  await expect(page.getByRole("alert")).toContainText("carpeta inaccesible")
  const abrir = page.getByRole("button", { name: "Abrir Kuestor" })
  await expect(abrir).toBeDisabled()
  await page.getByRole("radio", { name: /En un servidor/ }).check()
  await page.getByRole("textbox", { name: "Dirección del servidor" }).fill("https://kuestor.example.test")
  await abrir.click()
  await expect.poll(() => aperturas).toEqual([{ direccion: "https://kuestor.example.test" }])
})
