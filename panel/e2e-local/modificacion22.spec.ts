import { expect, test } from "@playwright/test"

const clave = "2.2|2026-05-31|164500|64201|1"
const semilla = "originales/lroe/envios/2026-10-25T110000-semilla"
const modificacion = "originales/lroe/envios/2026-10-25T110001-modificacion"

test("modifica solo el importe de un gasto 2.2 desde su consulta y conserva el borrador tras conflicto", async ({
  page,
}) => {
  let rol = "colaborador"
  let huella = "origen-viejo"
  let importeOrigen = "371.51"
  let intentos = 0
  let anulaciones = 0
  let envios = 0
  const pedidos: Record<string, string>[] = []
  const motivo = "Importe comprobado en el justificante sintético"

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
    } else if (path === "/archivo/lroe/gastos-sin-factura/2026") {
      await ruta.fulfill({
        json: {
          ejercicio: "2026",
          consulta: "2026-10-25T110000",
          gastos: [
            {
              clave,
              huella,
              estado: "Correcto",
              gasto: {
                fecha_operacion: "2026-05-31",
                epigrafe: "164500",
                concepto: "64201",
                linea: 1,
                importe: importeOrigen,
              },
            },
            {
              clave: "2.2|2026-04-30|164500|64201|1",
              huella: "anulada",
              estado: "Anulado",
              gasto: {
                fecha_operacion: "2026-04-30",
                epigrafe: "164500",
                concepto: "64201",
                linea: 1,
                importe: "300.00",
              },
            },
          ],
        },
      })
    } else if (path === "/archivo/lroe/preparar") {
      const pedido = ruta.request().postDataJSON() as Record<string, string>
      if (pedido.tipo === "anulacion_2_2") {
        expect(pedido).toMatchObject({
          ejercicio: "2026",
          clave,
          huella: "origen-nuevo",
          nota: "Registro duplicado comprobado",
        })
        anulaciones++
        await ruta.fulfill({
          json: {
            semilla: { carpeta: "originales/lroe/envios/semilla-anulacion" },
            anulacion: { carpeta: "originales/lroe/envios/anulacion-2-2" },
          },
        })
        return
      }
      pedidos.push(pedido)
      intentos++
      expect(pedido).toMatchObject({
        tipo: "modificacion_2_2",
        ejercicio: "2026",
        clave,
        importe: "371.52",
        nota: motivo,
      })
      if (intentos === 1) {
        expect(pedido.huella).toBe("origen-viejo")
        huella = "origen-nuevo"
        importeOrigen = "371.50"
        await ruta.fulfill({
          status: 409,
          body: "El registro cambió; revisa la última consulta",
        })
      } else {
        expect(pedido.huella).toBe("origen-nuevo")
        await ruta.fulfill({
          json: {
            semilla: { carpeta: semilla },
            modificacion: { carpeta: modificacion },
          },
        })
      }
    } else if (path === "/archivo/lroe/enviar") {
      envios++
      await ruta.fulfill({ status: 500, body: "La preparación no envía" })
    } else if (path === "/archivo/lroe/pendientes") {
      await ruta.fulfill({ json: { esperadas: 0, pendientes: [] } })
    } else if (path === "/archivo/envios.json") {
      await ruta.fulfill({
        json: {
          envios:
            intentos < 2
              ? []
              : [
                  {
                    carpeta: semilla,
                    nombre: "Semilla",
                    momento: "2026-10-25T11:00:00+02:00",
                    operacion: "A00",
                    ejercicio: "2026",
                    estado: "preparado",
                    registros: 1,
                    subcapitulo: "2.2",
                    cambios: 0,
                    solo_pruebas: true,
                    pruebas: null,
                    real: null,
                    verificacion_pruebas: null,
                    verificacion_real: null,
                  },
                  {
                    carpeta: modificacion,
                    nombre: "Modificación",
                    momento: "2026-10-25T11:00:01+02:00",
                    operacion: "M00",
                    ejercicio: "2026",
                    estado: "preparado",
                    registros: 1,
                    subcapitulo: "2.2",
                    cambios: 1,
                    solo_pruebas: false,
                    pruebas: null,
                    real: null,
                    verificacion_pruebas: null,
                    verificacion_real: null,
                  },
                ],
        },
      })
    } else if (path === "/archivo/lroe/envio/2026-10-25T110001-modificacion") {
      await ruta.fulfill({
        json: {
          motivo,
          registros: [
            {
              clave,
              titulo: "Gasto sin factura · 31/05/2026",
              estado: "",
              codigo: "",
              descripcion: "",
            },
          ],
          pruebas: null,
          real: null,
        },
      })
    } else {
      await ruta.fulfill({ status: 404, body: "Dato no utilizado" })
    }
  })

  await page.goto("/#/2026/libro/sin-factura")
  await expect(
    page.getByRole("tab", { name: "Gastos sin factura" })
  ).toBeVisible()
  await expect(page.getByText("Última consulta")).toBeVisible()
  await page.getByRole("row").filter({ hasText: "30/04/2026" }).click()
  await expect(page.getByText("La anotación no está vigente")).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Preparar modificación" })
  ).toHaveCount(0)
  await page.keyboard.press("Escape")
  await page.getByRole("row").filter({ hasText: "31/05/2026" }).click()
  await expect(page.getByRole("dialog").getByText("164500")).toBeVisible()
  await expect(page.getByRole("dialog").getByText("64201")).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Preparar modificación" })
  ).toBeDisabled()
  await page.getByLabel("Motivo de la modificación").fill(motivo)
  await expect(
    page.getByRole("button", { name: "Preparar modificación" })
  ).toBeDisabled()
  await page.getByLabel("Importe del gasto IRPF").fill("371,523")
  await expect(
    page.getByText("Escribe un importe decimal válido")
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Preparar modificación" })
  ).toBeDisabled()
  for (const cero of ["0", "-0"]) {
    await page.getByLabel("Importe del gasto IRPF").fill(cero)
    await expect(page.getByText("no puede ser cero")).toBeVisible()
    await expect(
      page.getByRole("button", { name: "Preparar modificación" })
    ).toBeDisabled()
  }
  await page.getByLabel("Importe del gasto IRPF").fill("371,52")
  await page.getByRole("button", { name: "Preparar modificación" }).click()
  await expect(page.getByRole("alert")).toContainText("El registro cambió")
  await expect(page.getByLabel("Importe del gasto IRPF")).toHaveValue("371,52")
  await expect(page.getByLabel("Motivo de la modificación")).toHaveValue(motivo)
  await expect(page.getByText("Importe IRPF anotado: 371,50 €")).toBeVisible()
  await page.getByRole("button", { name: "Preparar modificación" }).click()
  await expect(
    page.getByRole("button", { name: "Ver semilla de pruebas" })
  ).toBeVisible()
  expect(pedidos).toHaveLength(2)
  expect(envios).toBe(0)
  await page
    .getByLabel("Motivo de la anulación")
    .fill("Registro duplicado comprobado")
  await page.getByRole("button", { name: "Preparar anulación" }).click()
  await expect(
    page.getByRole("button", { name: "Ver anulación" })
  ).toBeVisible()
  expect(anulaciones).toBe(1)
  await page.getByRole("button", { name: "Ver modificación" }).click()
  await expect(page.getByText(`Motivo: ${motivo}`)).toBeVisible()

  rol = "lectura"
  await page.goto("/#/2026/libro/sin-factura")
  await page.reload()
  await page.getByRole("row").filter({ hasText: "31/05/2026" }).click()
  await expect(
    page.getByRole("button", { name: "Preparar modificación" })
  ).toHaveCount(0)
  expect(envios).toBe(0)
})
