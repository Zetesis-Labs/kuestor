import { expect, test, type Page } from "@playwright/test"

const sesion = {
  usuario: { id: "usuario-prueba", correo: "ana@example.test", nombre: "Ana" },
  obligado_activo: "obligado-prueba",
  obligados: [
    {
      id: "obligado-prueba",
      nif: "12345678Z",
      nombre: "Ana Prueba",
      rol: "titular",
    },
  ],
}

const consulta =
  "client_id=cliente.firmado&redirect_uri=https%3A%2F%2Fclaude.ai%2Fapi%2Fmcp%2Fauth_callback&response_type=code&state=estado-1"

async function prepararAutorizacion(page: Page) {
  const decisiones: unknown[] = []
  let solicitadas = 0
  await page.route("**/oauth/solicitud?**", (ruta) => {
    solicitadas += 1
    expect(new URL(ruta.request().url()).search).toBe(`?${consulta}`)
    return ruta.fulfill({
      json: { cliente: "Claude", vuelve_a: "claude.ai", valida: true },
    })
  })
  await page.route("**/oauth/decidir", (ruta) => {
    expect(ruta.request().headers()["x-archivo-panel"]).toBe("1")
    decisiones.push(ruta.request().postDataJSON())
    return ruta.fulfill({
      json: { destino: "/vuelta-del-cliente?code=abc&state=estado-1" },
    })
  })
  await page.route("**/vuelta-del-cliente?**", (ruta) =>
    ruta.fulfill({
      contentType: "text/html",
      body: "<p>De vuelta en el cliente</p>",
    })
  )
  return { decisiones, solicitadas: () => solicitadas }
}

test("quien ya ha entrado decide si un agente actúa como él y vuelve al cliente", async ({
  page,
}) => {
  await page.route("**/acceso/sesion", (ruta) => ruta.fulfill({ json: sesion }))
  const { decisiones } = await prepararAutorizacion(page)

  await page.goto("/#autorizar=" + encodeURIComponent(consulta))

  await expect(
    page.getByText("«Claude» quiere actuar como tú en Kuestor")
  ).toBeVisible()
  await expect(
    page.getByText("Has entrado como ana@example.test.")
  ).toBeVisible()
  await expect(page.getByText("claude.ai", { exact: true })).toBeVisible()
  await expect(page).toHaveURL(/\/$/)

  await page.getByRole("button", { name: "Permitir", exact: true }).click()

  await expect(page.getByText("De vuelta en el cliente")).toBeVisible()
  expect(decisiones).toEqual([{ consulta, permitir: true }])
  expect(
    await page.evaluate(() => sessionStorage.getItem("kuestor:autorizar"))
  ).toBeNull()
})

test("sin sesión pide entrar y la petición del agente sobrevive a la entrada", async ({
  page,
}) => {
  let dentro = false
  await page.route("**/acceso/sesion", (ruta) =>
    dentro
      ? ruta.fulfill({ json: sesion })
      : ruta.fulfill({ status: 401, body: "Sin sesión" })
  )
  await page.route("**/acceso/oidc", (ruta) => ruta.fulfill({ status: 404 }))
  await page.route("**/acceso/entrar", (ruta) => {
    dentro = true
    return ruta.fulfill({ json: sesion })
  })
  const { decisiones } = await prepararAutorizacion(page)

  await page.goto("/#autorizar=" + encodeURIComponent(consulta))
  await expect(
    page.getByText(
      "Un agente pide permiso para actuar como tú: entra para decidir."
    )
  ).toBeVisible()
  await page.reload()
  await expect(
    page.getByText(
      "Un agente pide permiso para actuar como tú: entra para decidir."
    )
  ).toBeVisible()

  await page.getByLabel("Correo").fill("ana@example.test")
  await page.getByLabel("Contraseña").fill("contraseña")
  await page.getByRole("button", { name: "Entrar" }).click()

  await expect(
    page.getByText("«Claude» quiere actuar como tú en Kuestor")
  ).toBeVisible()
  await page.getByRole("button", { name: "No permitir" }).click()
  await expect(page.getByText("De vuelta en el cliente")).toBeVisible()
  expect(decisiones).toEqual([{ consulta, permitir: false }])
})

test("si el servidor ya no reconoce al cliente, lo explica y deja ir al panel", async ({
  page,
}) => {
  await page.route("**/acceso/sesion", (ruta) => ruta.fulfill({ json: sesion }))
  await page.route("**/oauth/solicitud?**", (ruta) =>
    ruta.fulfill({
      status: 400,
      contentType: "text/plain",
      body: "Kuestor no puede autorizar a este cliente (cliente desconocido). Quita el conector de tu cliente MCP y vuelve a añadirlo.",
    })
  )
  await page.route("**/archivo/**", (ruta) => ruta.abort())

  await page.goto("/#autorizar=" + encodeURIComponent(consulta))

  await expect(
    page.getByText("No se ha podido completar la autorización")
  ).toBeVisible()
  await expect(
    page.getByText(/Quita el conector de tu cliente MCP/)
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Permitir", exact: true })
  ).toHaveCount(0)
  await page.getByRole("button", { name: "Ir al panel" }).click()
  await expect(page.getByText("«Claude»")).toHaveCount(0)
  expect(
    await page.evaluate(() => sessionStorage.getItem("kuestor:autorizar"))
  ).toBeNull()
})

test("una petición no válida no ofrece permitir y devuelve el motivo al programa", async ({
  page,
}) => {
  await page.route("**/acceso/sesion", (ruta) => ruta.fulfill({ json: sesion }))
  await page.route("**/oauth/solicitud?**", (ruta) =>
    ruta.fulfill({
      json: { cliente: "Claude", vuelve_a: "claude.ai", valida: false },
    })
  )
  const decisiones: unknown[] = []
  await page.route("**/oauth/decidir", (ruta) => {
    decisiones.push(ruta.request().postDataJSON())
    return ruta.fulfill({
      json: { destino: "/vuelta-del-cliente?error=invalid_request" },
    })
  })
  await page.route("**/vuelta-del-cliente?**", (ruta) =>
    ruta.fulfill({
      contentType: "text/html",
      body: "<p>Error en el cliente</p>",
    })
  )

  await page.goto("/#autorizar=" + encodeURIComponent(consulta))

  await expect(
    page.getByText("La petición de este agente no es válida")
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Permitir", exact: true })
  ).toHaveCount(0)
  await page.getByRole("button", { name: "Volver al programa" }).click()
  await expect(page.getByText("Error en el cliente")).toBeVisible()
  expect(decisiones).toEqual([{ consulta, permitir: false }])
})
