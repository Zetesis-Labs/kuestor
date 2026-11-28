import { expect, test } from "@playwright/test"

test("buscar una factura usa el ejercicio del libro y conserva la pantalla de origen", async ({
  page,
}) => {
  const consultas: string[] = []
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "prueba", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "prueba",
        obligados: [
          {
            id: "prueba",
            nif: "12345678Z",
            nombre: "Ana Prueba",
            rol: "lectura",
          },
        ],
      },
    })
  )
  await page.route("**/archivo/**", (ruta) => {
    const url = new URL(ruta.request().url())
    consultas.push(url.pathname)
    if (url.pathname === "/archivo/datos/indice.json")
      return ruta.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
          ejercicios: [2025, 2026].map((ejercicio) => ({
            ejercicio,
            lroe: {},
            documentos_catalogados: 0,
            archivos: {
              lroe: `lroe-${ejercicio}.json`,
              documentos: `docs-${ejercicio}.json`,
              iva: `iva-${ejercicio}.json`,
            },
          })),
          documentos_sin_ejercicio: "sin-ejercicio.json",
          conjuntos: [],
          limites: [],
        },
      })
    if (url.pathname.endsWith("fuentes.json"))
      return ruta.fulfill({ json: { fuentes: {} } })
    if (url.pathname === "/archivo/lroe-2025.json")
      return ruta.fulfill({
        json: {
          registros: [
            {
              id: "factura-anterior",
              tipo: "gasto",
              fecha: "2024-12-31",
              fecha_iva: "2025-01-03",
              serie: "A",
              numero: "BUSQUEDA-17",
              estado_lroe: "Correcto",
              origen: { fuente: "consulta-2025", fila: 1 },
              campos_origen: {
                Subcapítulo: "2.1",
                "ID Emisor": "B12345674",
                "Serie factura": "A",
                "Número factura": "BUSQUEDA-17",
                "Apellidos y Nombre o Razón Social Emisor":
                  "PROVEEDOR DE EJEMPLO",
                "Base imponible 1": "100,00",
                "Cuota IVA soportada 1": "21,00",
                "Cuota IVA deducible 1": "21,00",
                "Importe total": "121,00",
              },
            },
          ],
        },
      })
    if (url.pathname === "/archivo/lroe/ajustes/2025")
      return ruta.fulfill({
        json: {
          ejercicio: "2025",
          consulta: "consulta-2025",
          fichero: "ajustes-2025.json",
          facturas: [],
          ajustables: [],
          completables: [],
          opciones: {},
        },
      })
    if (
      /\/(lroe-2026|docs-2025|docs-2026|sin-ejercicio)\.json$/.test(
        url.pathname
      )
    ) {
      return ruta.fulfill({ json: { registros: [] } })
    }
    return ruta.fulfill({
      status: 404,
      body: "Fuente no disponible en esta prueba",
    })
  })
  await page.goto("/#/2026/libro/lroe")
  await page
    .getByPlaceholder("Número, contraparte, concepto o estado")
    .fill("Filtro conservado")
  await page
    .getByRole("button", { name: "Buscar", exact: false })
    .first()
    .click()
  await page
    .getByRole("textbox", { name: "Buscar", exact: true })
    .fill("BUSQUEDA-17")
  await page
    .getByRole("button", { name: /BUSQUEDA-17.*PROVEEDOR DE EJEMPLO/ })
    .click()
  await expect(page.getByRole("dialog")).toHaveCount(1)
  await expect(page.getByRole("dialog")).toContainText("BUSQUEDA-17")
  await expect
    .poll(() => consultas.includes("/archivo/lroe/ajustes/2025"))
    .toBe(true)
  expect(consultas.some((ruta) => ruta.endsWith("/ajustes/2024"))).toBe(false)
  await expect(
    page.getByRole("button", { name: "Guardar ajuste", exact: true })
  ).toHaveCount(0)
  await page.keyboard.press("Escape")
  await expect(page.getByRole("dialog")).toHaveCount(0)
  await expect(page).toHaveURL(/#\/2026\/libro\/lroe$/)
  await expect(
    page.getByPlaceholder("Número, contraparte, concepto o estado")
  ).toHaveValue("Filtro conservado")
})
