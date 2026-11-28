import { expect, test, type Page } from "@playwright/test"

const avisos = ["74", "75", "76", "80", "81", "82"].map((casilla) => ({
  objeto: "aviso",
  clave: `2026|3T|303|casilla_difiere|${casilla}`,
  gravedad: "media",
  ejercicio: 2026,
  periodo: "3T",
  modelo: "303",
  casilla,
  titulo: "303 2026 · 3T",
  detalle: ["80", "81", "82"].includes(casilla)
    ? `Casilla ${casilla}: sin importe en el PDF para comparar.`
    : `Casilla ${casilla}: declarado 20,00 €, según el libro 10,00 €.`,
  fecha: "",
  estado: "casilla_difiere",
  impacto: ["80", "81", "82"].includes(casilla) ? "sin_determinar" : "desglose",
  grupo_comparacion: "gastos",
  desde: "2026-10-25",
  huella: `huella-${casilla}`,
  tratamiento: null,
  desfasado: false,
}))

async function preparar(page: Page) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "u", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "o",
        obligados: [
          { id: "o", nif: "12345678Z", nombre: "Ana Prueba", rol: "titular" },
        ],
      },
    })
  )
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json")
      return ruta.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
          ejercicios: [{ ejercicio: 2026, lroe: {}, archivos: {} }],
          conjuntos: [],
          limites: [],
          estado_vigente: "estado.json",
          perfil: "perfil.json",
        },
      })
    if (path.endsWith("/fuentes.json"))
      return ruta.fulfill({ json: { fuentes: {} } })
    if (path === "/archivo/cola")
      return ruta.fulfill({
        json: {
          criterio: "Cada tratamiento conserva su propia huella.",
          resumen: {
            sin_tratar: 6,
            corregir: 0,
            pendiente: 0,
            aceptada: 0,
            desfasadas: 0,
          },
          elementos: avisos,
          resueltas: [],
        },
      })
    if (path === "/archivo/tratar") {
      const body = ruta.request().postDataJSON()
      const item = avisos.find((aviso) => aviso.clave === body.clave)
      if (!item) return ruta.fulfill({ status: 404 })
      return ruta.fulfill({
        json: {
          ...item,
          tratamiento: {
            objeto: "aviso",
            clave: body.clave,
            estado: body.estado,
            nota: body.nota,
            huella: item.huella,
            actualizado_el: "2026-10-25",
            historial: [
              { estado: body.estado, nota: body.nota, fecha: "2026-10-25" },
            ],
          },
        },
      })
    }
    return ruta.fulfill({ status: 404, body: "Fuera de fixture" })
  })
}

test("las diferencias del mismo 303 se resumen y cada casilla conserva su tratamiento", async ({
  page,
}) => {
  await preparar(page)
  await page.goto("/#/2026/discrepancias/cola")
  await page
    .getByRole("button", {
      name: "Ver todo: filtros, lo ya revisado y acciones en bloque",
    })
    .click()
  const asunto = page.locator("details").filter({
    has: page.getByText(
      "Revisar gastos del 303 · 3T 2026 · Desglose de compras y gastos"
    ),
  })
  await expect(asunto).toHaveCount(1)
  await expect(asunto.locator("summary")).toContainText(
    "3 comprobaciones de casillas"
  )
  await expect(asunto.locator("summary")).toContainText(
    "Comparten familia del modelo; cada casilla conserva su motivo y tratamiento."
  )
  const incompletas = page.locator("details").filter({
    has: page.getByText(
      "Revisar gastos del 303 · 3T 2026 · Faltan importes para comparar"
    ),
  })
  await expect(incompletas).toHaveCount(1)
  await expect(incompletas.locator("summary")).toContainText(
    "3 comprobaciones sin importe"
  )
  await expect(page.getByText("Prioritaria", { exact: true })).toHaveCount(0)
  await expect(
    page.locator("details summary").getByText("Revisar", { exact: true })
  ).toHaveCount(2)
  await expect(page.getByText("2 asuntos").first()).toBeVisible()
  await expect(page.getByText(/6 comprobaciones de casillas/)).toBeVisible()
  await expect(page.getByText("Casilla 74: declarado")).toBeHidden()
  await asunto.locator("summary").click()
  await expect(page.getByText("Casilla 74: declarado")).toBeVisible()
  await expect(page.getByText("Casilla 82: sin importe")).toBeHidden()
  const fila = asunto
    .locator("table tbody tr")
    .filter({ hasText: "Casilla 74: declarado" })
  await fila.getByRole("button", { name: "Aceptada" }).click()
  await page.getByPlaceholder("Nota (opcional)").fill("Revisada con documento")
  await page.getByRole("button", { name: "Guardar" }).click()
  await expect(asunto.locator("summary")).toContainText("2 por revisar")
  await page.getByRole("radio", { name: "Todas (6)" }).click()
  await expect(fila).toContainText("Revisada con documento")
  await incompletas.locator("summary").click()
  await expect(page.getByText("Casilla 82: sin importe")).toBeVisible()
  await expect(
    page.getByText("Marcar una revisión no iguala los importes.")
  ).toBeVisible()
})

test("un enlace a una casilla abre su asunto directamente", async ({
  page,
}) => {
  await preparar(page)
  await page.goto(
    `/#/2026/discrepancias/cola/${encodeURIComponent("aviso|2026|3T|303|casilla_difiere|82")}`
  )
  await expect(page.getByText("Casilla 82: sin importe")).toBeVisible()
})

test("al abrir, Revisiones enseña solo lo pendiente en palabras normales y recuerda la vista completa", async ({
  page,
}) => {
  await preparar(page)
  await page.goto("/#/2026/discrepancias/cola")
  await expect(page.getByText("6 cosas por revisar")).toBeVisible()
  await expect(
    page.getByText("IVA del tercer trimestre de 2026").first()
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Lo doy por bueno" }).first()
  ).toBeVisible()
  await expect(page.getByText("Todos los años")).toHaveCount(0)
  await page
    .getByRole("button", {
      name: "Ver todo: filtros, lo ya revisado y acciones en bloque",
    })
    .click()
  await expect(page.getByText("Todos los años").first()).toBeVisible()
  await page.reload()
  await expect(page.getByText("Todos los años").first()).toBeVisible()
  await page.getByRole("button", { name: "Volver a lo pendiente" }).click()
  await expect(page.getByText("6 cosas por revisar")).toBeVisible()
})
