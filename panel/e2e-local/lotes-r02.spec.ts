import { expect, test } from "@playwright/test"

const claveA = "2.2|2026-05-31|164500|64201|1"
const claveB = "2.2|2026-06-30|164500|64202|1"
const carpeta = "originales/lroe/envios/lote-modificacion"

test("un lote modifica solo los gastos 2.2 seleccionados y permite revisar únicamente el rechazo", async ({
  page,
}) => {
  let rol = "colaborador"
  let preparaciones = 0
  let huellaB = "huella-b"
  let envios = 0
  const pedidos: Record<string, unknown>[] = []
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "usuario", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "obligado",
        obligados: [
          { id: "obligado", nif: "12345678Z", nombre: "Ana Prueba", rol },
        ],
      },
    })
  )
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json")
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
    else if (path.endsWith("fuentes.json"))
      await ruta.fulfill({ json: { fuentes: {} } })
    else if (path === "/archivo/lroe/gastos-sin-factura/2026")
      await ruta.fulfill({
        json: {
          ejercicio: "2026",
          consulta: "2026-10-25T110000",
          gastos: [
            {
              clave: claveA,
              huella: "huella-a",
              estado: "Correcto",
              gasto: {
                fecha_operacion: "2026-05-31",
                epigrafe: "164500",
                concepto: "64201",
                linea: 1,
                importe: "100.00",
              },
            },
            {
              clave: claveB,
              huella: huellaB,
              estado: "Correcto",
              gasto: {
                fecha_operacion: "2026-06-30",
                epigrafe: "164500",
                concepto: "64202",
                linea: 1,
                importe: "200.00",
              },
            },
          ],
        },
      })
    else if (path === "/archivo/lroe/preparar") {
      preparaciones++
      const pedido = ruta.request().postDataJSON() as Record<string, unknown>
      pedidos.push(pedido)
      if (preparaciones === 1) {
        huellaB = "huella-b-nueva"
        await ruta.fulfill({
          status: 409,
          body: "El origen cambió; revisa el lote",
        })
      } else
        await ruta.fulfill({
          json: {
            semilla: { carpeta: "originales/lroe/envios/lote-semilla" },
            expediente: { carpeta },
          },
        })
    } else if (path === "/archivo/lroe/enviar") {
      envios++
      await ruta.fulfill({ status: 500, body: "No envío automático" })
    } else if (path === "/archivo/lroe/pendientes")
      await ruta.fulfill({ json: { esperadas: 0, pendientes: [] } })
    else if (path === "/archivo/envios.json")
      await ruta.fulfill({
        json: {
          envios:
            preparaciones > 1
              ? [
                  {
                    carpeta,
                    nombre: "Lote",
                    momento: "2026-10-25T11:00:00+02:00",
                    operacion: "M00",
                    ejercicio: "2026",
                    estado: "parcial",
                    registros: 2,
                    subcapitulo: "2.2",
                    cambios: 2,
                    solo_pruebas: false,
                    pruebas: "correcto",
                    real: "parcial",
                    verificacion_pruebas: 0,
                    verificacion_real: null,
                    bloqueo_real: "Ya enviado",
                  },
                ]
              : [],
        },
      })
    else if (path === "/archivo/lroe/envio/lote-modificacion")
      await ruta.fulfill({
        json: {
          motivo: "Comprobación de importes",
          reintentables: [claveB],
          registros: [
            {
              clave: claveA,
              titulo: "Gasto mayo",
              estado: "Correcto",
              codigo: "",
              descripcion: "",
            },
            {
              clave: claveB,
              titulo: "Gasto junio",
              estado: "Incorrecto",
              codigo: "E01",
              descripcion: "Rechazado",
            },
          ],
          pruebas: {
            tipo: "Parcial",
            registros: [
              { id: claveA, estado: "Correcto", codigo: "", descripcion: "" },
              {
                id: claveB,
                estado: "Incorrecto",
                codigo: "P01",
                descripcion: "Rechazo en sandbox",
              },
            ],
          },
          real: null,
        },
      })
    else await ruta.fulfill({ status: 404, body: "Dato no utilizado" })
  })

  await page.goto("/#/2026/libro/sin-factura")
  await page.getByRole("checkbox", { name: /Seleccionar 31\/05\/2026/ }).check()
  await page.getByRole("checkbox", { name: /Seleccionar 30\/06\/2026/ }).check()
  await page.getByLabel(/Nuevo gasto IRPF de 31\/05\/2026/).fill("101,50")
  await page.getByLabel(/Nuevo gasto IRPF de 30\/06\/2026/).fill("201,50")
  await page.getByLabel("Motivo del lote").fill("Comprobación de importes")
  await page.getByRole("button", { name: "Revisar lote (2)" }).click()
  await expect(page.getByText("Revisión antes de preparar")).toBeVisible()
  expect(preparaciones).toBe(0)
  await page.getByRole("button", { name: "Preparar lote" }).click()
  await expect(page.getByRole("alert")).toContainText("El origen cambió")
  await expect(page.getByLabel("Motivo del lote")).toHaveValue(
    "Comprobación de importes"
  )
  await expect(page.getByLabel(/Nuevo gasto IRPF de 30\/06\/2026/)).toHaveValue(
    "201,50"
  )
  await page.getByRole("button", { name: "Revisar lote (2)" }).click()
  await page.getByRole("button", { name: "Preparar lote" }).click()
  await expect(
    page.getByRole("button", { name: "Ver expediente del lote" })
  ).toBeVisible()
  expect(pedidos[0]).toMatchObject({
    tipo: "lote",
    operacion_lote: "modificacion_2_2",
    ejercicio: "2026",
    nota: "Comprobación de importes",
    seleccion: [
      { clave: claveA, huella: "huella-a", importe: "101.50" },
      { clave: claveB, huella: "huella-b", importe: "201.50" },
    ],
  })
  expect(pedidos[1]).toMatchObject({
    seleccion: [
      { clave: claveA, huella: "huella-a", importe: "101.50" },
      { clave: claveB, huella: "huella-b-nueva", importe: "201.50" },
    ],
  })
  expect(envios).toBe(0)
  await page.getByRole("button", { name: "Ver expediente del lote" }).click()
  await expect(
    page
      .getByRole("region", { name: "Resultados del ensayo en pruebas" })
      .getByText("Incorrecto P01 Rechazo en sandbox")
  ).toBeVisible()
  await expect(page.getByText("Incorrecto E01 Rechazado")).toBeVisible()
  await page.getByRole("button", { name: "Revisar rechazados (1)" }).click()
  await expect(
    page.getByRole("checkbox", { name: /Seleccionar 30\/06\/2026/ })
  ).toBeChecked()
  await expect(
    page.getByRole("checkbox", { name: /Seleccionar 31\/05\/2026/ })
  ).not.toBeChecked()
  expect(envios).toBe(0)

  rol = "lectura"
  await page.reload()
  await expect(page.getByRole("button", { name: /Revisar lote/ })).toHaveCount(
    0
  )
})
