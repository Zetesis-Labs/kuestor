import { expect, test } from "@playwright/test"

test("corrige importes de la factura 2.1 solo tras activar la corrección y revisar el total", async ({
  page,
}) => {
  const clave = "2.1|B00000002|2026|F-7|2026-05-05"
  let guardados = 0
  let envios = 0
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "usuario", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "obligado",
        obligados: [
          {
            id: "obligado",
            nif: "12345678Z",
            nombre: "Ana Prueba",
            rol: "colaborador",
          },
        ],
      },
    })
  )
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json") {
      await ruta.fulfill({
        json: {
          corte_exportaciones: "2026-10-25",
          importaciones: { ultima: "2026-10-25", informe: "informe.json" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              documentos_catalogados: 0,
              archivos: {
                lroe: "lroe.json",
                documentos: "documentos.json",
                iva: "iva.json",
              },
            },
          ],
          envios_lroe: "envios.json",
          conjuntos: [],
          limites: [],
        },
      })
    } else if (path.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else if (
      path === "/archivo/lroe/ajustes/2026" &&
      ruta.request().method() === "GET"
    ) {
      await ruta.fulfill({
        json: {
          ejercicio: "2026",
          consulta: "originales/lroe/servicio/2026-10-25T120000",
          fichero: "asistencia/lroe-gastos-2026.json",
          facturas: [
            {
              clave,
              huella: "origen-1",
              estado_lroe: "Correcto",
              factura: {
                emisor: "MATERIAL PRUEBA SL",
                id: "B00000002",
                serie: "2026",
                numero: "F-7",
                expedicion: "2026-05-05",
                recepcion: "2026-05-06",
                tipo: "F1",
                descripcion: "Material de oficina",
                total: "1210.00",
              },
              lineas: [
                {
                  BaseImponible: "1000.00",
                  TipoImpositivo: "21.00",
                  CuotaIVASoportada: "210.00",
                  CuotaIVADeducible: "210.00",
                  ImporteGastoIRPF: "1000.00",
                  Concepto: "629",
                },
              ],
              ajuste: null,
              estado: "sin_ajuste",
              cambios: [],
              avisos: [],
            },
          ],
          ajustables: ["Concepto", "CuotaIVADeducible", "ImporteGastoIRPF"],
          completables: ["TipoImpositivo", "CuotaIVASoportada"],
          opciones: {},
        },
      })
    } else if (
      path === "/archivo/lroe/ajustes/2026" &&
      ruta.request().method() === "POST"
    ) {
      const pedido = ruta.request().postDataJSON() as {
        correccion: boolean
        importe_total: string
        nota: string
        lineas: { campos: Record<string, string> }[]
      }
      expect(pedido).toMatchObject({
        correccion: true,
        importe_total: "968.00",
        nota: "Factura cotejada con el original",
      })
      expect(pedido.lineas[0].campos).toMatchObject({
        BaseImponible: "800.00",
        TipoImpositivo: "21.00",
        CuotaIVASoportada: "168.00",
      })
      guardados++
      await ruta.fulfill({ json: { estado: "pendiente" } })
    } else if (path === "/archivo/lroe/enviar") {
      envios++
      await ruta.fulfill({ status: 500, body: "El ajuste no envía" })
    } else {
      await ruta.fulfill({ status: 404, body: "Dato no utilizado" })
    }
  })

  await page.goto("/#/2026/libro/ajustes")
  await page.getByRole("row").filter({ hasText: "F-7" }).click()
  await expect(page.getByLabel("Importe total corregido")).toHaveCount(0)
  await page.getByLabel("Corregir importes ya anotados en el 2.1").check()
  await page.getByLabel("Base imponible").fill("800")
  await page.getByLabel("Tipo de IVA").fill("21")
  await page.getByLabel("IVA soportado").fill("168")
  await page.getByLabel("Importe total corregido").fill("970")
  await page
    .getByLabel("Motivo del ajuste")
    .fill("Factura cotejada con el original")
  await expect(page.getByText("El total no cuadra")).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Guardar ajuste" })
  ).toBeDisabled()
  await page.getByLabel("Importe total corregido").fill("968")
  await page.getByRole("button", { name: "Guardar ajuste" }).click()
  await expect.poll(() => guardados).toBe(1)
  expect(envios).toBe(0)
})
