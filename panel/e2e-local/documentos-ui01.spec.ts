import { expect, test, type Page } from "@playwright/test"

const documentos = [
  {
    id: "doc-303",
    fuente: "fuente-303",
    ejercicio_catalogado: 2026,
    modelo_catalogado: "303",
    periodo_catalogado: "3T",
    clase_documental: "justificante",
    registro_segun_catalogo: "REG-303",
    evidencia_asistencia: [],
  },
  {
    id: "doc-390",
    fuente: "fuente-390",
    ejercicio_catalogado: 2026,
    modelo_catalogado: "390",
    periodo_catalogado: "ANUAL",
    clase_documental: "justificante",
    registro_segun_catalogo: "REG-390",
    evidencia_asistencia: [],
  },
]

async function montar(page: Page) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: {
          id: "usuario-prueba",
          correo: "ana@example.test",
          nombre: "Ana",
        },
        obligado_activo: "obligado-prueba",
        obligados: [
          {
            id: "obligado-prueba",
            nif: "12345678Z",
            nombre: "Ana Prueba",
            rol: "titular",
          },
        ],
      },
    })
  )
  await page.route("**/archivo/**", (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json")
      return ruta.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              documentos_catalogados: 2,
              archivos: {
                lroe: "lroe.json",
                documentos: "documentos.json",
                iva: "iva.json",
              },
            },
          ],
          conjuntos: [],
          limites: [],
          estado_vigente: "estado.json",
          perfil: "perfil.json",
          documentos_sin_ejercicio: "sin-ejercicio.json",
          documentos_nas: "nas.json",
        },
      })
    if (path === "/archivo/datos/fuentes.json")
      return ruta.fulfill({
        json: {
          fuentes: {
            "fuente-303": { ruta: "originales/303.pdf" },
            "fuente-390": { ruta: "originales/390.pdf" },
          },
        },
      })
    if (path === "/archivo/asistencia/fuentes.json")
      return ruta.fulfill({ json: { fuentes: {} } })
    if (path === "/archivo/documentos.json")
      return ruta.fulfill({ json: { registros: documentos } })
    if (path === "/archivo/sin-ejercicio.json" || path === "/archivo/lroe.json")
      return ruta.fulfill({ json: { registros: [] } })
    return ruta.fulfill({
      status: 404,
      body: "Fuera de la fixture de documentos",
    })
  })
}

test("un enlace muestra un documento excluido por filtros sin borrarlos", async ({
  page,
}) => {
  await montar(page)
  await page.goto("/#/2026/archivo/declaraciones")

  const modelo = page
    .getByRole("main")
    .getByRole("combobox", { name: "Modelo de los documentos" })
  await modelo.click()
  await page.getByRole("option", { name: "303 · IVA trimestral" }).click()
  await expect(
    page.getByRole("row", { name: /303 · IVA trimestral/ })
  ).toBeVisible()
  await expect(
    page.getByRole("row", { name: /390 · IVA, resumen anual/ })
  ).toHaveCount(0)

  await page.getByRole("button", { name: "Buscar" }).click()
  await page
    .getByRole("dialog")
    .getByRole("textbox", { name: "Buscar" })
    .fill("390")
  await page.getByRole("button", { name: "Ir al lugar" }).click()

  await expect(page).toHaveURL(/#\/2026\/archivo\/declaraciones\/doc-390$/)
  await expect(
    page.getByRole("row", { name: /390 · IVA, resumen anual/ })
  ).toBeVisible()
  await expect(page.getByRole("alert")).toContainText("fuera de los filtros")
  await expect(modelo).toContainText("303 · IVA trimestral")
})
