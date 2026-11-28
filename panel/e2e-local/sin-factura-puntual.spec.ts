import { expect, test } from "@playwright/test"

test("un gasto sin factura se prepara con sus justificantes subidos", async ({
  page,
}) => {
  const subidas: string[] = []
  let preparado: Record<string, unknown> | null = null

  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "usuario", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "obligado",
        obligados: [
          { id: "obligado", nif: "12345678Z", nombre: "Ana Prueba", rol: "titular" },
        ],
      },
    })
  )

  await page.route("**/ficheros/subir", async (ruta) => {
    const cuerpo = ruta.request().postData() ?? ""
    const destino = /name="destino"\r\n\r\n([^\r]+)/.exec(cuerpo)?.[1] ?? ""
    expect(destino).toMatch(
      /^originales\/gastos-sin-factura\/2026-10-05-[0-9a-f-]+\.(pdf|png)$/
    )
    subidas.push(destino)
    await ruta.fulfill({
      json: { ruta: destino, sha256: String(subidas.length).repeat(64), bytes: 10, clase: "original" },
    })
  })

  await page.route("**/archivo/**", async (ruta) => {
    const url = new URL(ruta.request().url())
    if (url.pathname === "/archivo/datos/indice.json") {
      await ruta.fulfill({
        json: {
          corte_exportaciones: "2026-10-24",
          importaciones: { ultima: "2026-10-24", informe: "informe.json" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              documentos_catalogados: 0,
              archivos: { lroe: "lroe.json", documentos: "documentos.json", iva: "iva.json" },
            },
          ],
          envios_lroe: "envios.json",
          conjuntos: [],
          limites: [],
        },
      })
    } else if (url.pathname.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else if (url.pathname === "/archivo/lroe/certificado") {
      await ruta.fulfill({ json: { certificado: null } })
    } else if (url.pathname === "/archivo/lroe/gastos-sin-factura/2026") {
      await ruta.fulfill({
        json: {
          ejercicio: "2026",
          consulta: "originales/lroe/servicio/2026-11-12T131103",
          gastos: [
            {
              clave: "2.2|2026-01-31|276300|64201|1",
              huella: "h",
              estado: "Correcto",
              gasto: { fecha_operacion: "2026-01-31", epigrafe: "276300", concepto: "64201", linea: 1, importe: "431.50" },
            },
          ],
        },
      })
    } else if (url.pathname === "/archivo/lroe/recibidas") {
      await ruta.fulfill({
        json: {
          facturas: [],
          opciones: {
            Concepto: {
              "602": "Compras de otros aprovisionamientos",
              "629": "Otros servicios",
            },
          },
        },
      })
    } else if (url.pathname === "/archivo/lroe/preparar") {
      preparado = ruta.request().postDataJSON() as Record<string, unknown>
      await ruta.fulfill({
        json: {
          carpeta: "originales/lroe/envios/2026-11-17T120000-sin-factura-20261005-602-1",
          ejercicio: "2026",
          operacion: "A00",
          subcapitulo: "2.2",
          registros: [{ clave: "2.2|2026-10-05|276300|602|1", titulo: "Cintas LTO" }],
        },
      })
    } else {
      await ruta.fulfill({ status: 404, body: "Dato no utilizado por esta prueba" })
    }
  })

  await page.goto("/#/2026/libro/sin-factura")
  await page.getByRole("button", { name: "Añadir gasto sin factura" }).click()
  await expect(page.getByLabel("Epígrafe")).toHaveValue("276300")

  await page.getByRole("button", { name: "Preparar el alta" }).click()
  await expect(
    page.getByText("Adjunta al menos un justificante", { exact: false })
  ).toBeVisible()
  expect(preparado).toBeNull()

  await page.getByLabel("Fecha de la compra o del pago").fill("2026-10-05")
  await page.getByLabel("Concepto").selectOption("602")
  await page.getByLabel("Importe del gasto").fill("45,5")
  await page
    .getByLabel("Descripción")
    .fill("Cintas LTO-6 compradas a un particular en Wallapop, pagadas con PayPal")
  await page.getByLabel("Justificantes").setInputFiles([
    { name: "wallapop.pdf", mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.4\npedido\n") },
    { name: "paypal.png", mimeType: "image/png", buffer: Buffer.from("\x89PNG\r\n\x1a\npago", "binary") },
  ])
  await page.getByRole("button", { name: "Preparar el alta" }).click()

  await expect(page.getByText("Alta preparada en", { exact: false })).toBeVisible()
  expect(subidas).toHaveLength(2)
  expect(preparado).toEqual({
    tipo: "sin_factura",
    ejercicio: "2026",
    descripcion: "Cintas LTO-6 compradas a un particular en Wallapop, pagadas con PayPal",
    gasto: { fecha_operacion: "2026-10-05", epigrafe: "276300", concepto: "602", importe: "45.50" },
    justificantes: [
      { ruta: subidas[0], sha256: "1".repeat(64) },
      { ruta: subidas[1], sha256: "2".repeat(64) },
    ],
  })
  await expect(page.getByRole("button", { name: "Ir a Envíos a Hacienda" })).toBeVisible()
})
