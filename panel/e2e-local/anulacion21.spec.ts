import { expect, test } from "@playwright/test"

const clave = "2.1|B00000002|2026|F-7|2026-05-05"
const semilla = "originales/lroe/envios/2026-10-25T100000-semilla"
const anulacion = "originales/lroe/envios/2026-10-25T100001-anulacion"

test("prepara la anulación sin enviar, conserva el motivo tras un conflicto y muestra sus expedientes", async ({
  page,
}) => {
  let rol = "colaborador"
  let huella = "origen-viejo"
  let preparaciones = 0
  let envios = 0
  const pedidos: Record<string, string>[] = []
  const motivo = "Anotación duplicada comprobada con la factura"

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
    } else if (path === "/archivo/lroe/ajustes/2026") {
      await ruta.fulfill({
        json: {
          ejercicio: "2026",
          consulta: "2026-10-25T100000",
          fichero: "asistencia/lroe-gastos-2026.json",
          facturas: [
            {
              clave,
              huella,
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
          ajustables: [],
          completables: [],
          opciones: {},
        },
      })
    } else if (path === "/archivo/lroe/preparar") {
      const pedido = ruta.request().postDataJSON() as Record<string, string>
      pedidos.push(pedido)
      preparaciones++
      expect(pedido).toMatchObject({
        tipo: "anulacion_2_1",
        ejercicio: "2026",
        clave,
        nota: motivo,
        huella,
      })
      expect(pedido.nombre).toMatch(/^anulacion-2-1-2026-/)
      if (preparaciones === 1) {
        huella = "origen-nuevo"
        await ruta.fulfill({
          status: 409,
          body: "La anotación cambió; revisa la última consulta",
        })
      } else {
        await ruta.fulfill({
          json: {
            semilla: { carpeta: semilla },
            anulacion: { carpeta: anulacion },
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
            preparaciones < 2
              ? []
              : [
                  {
                    carpeta: semilla,
                    nombre: "Semilla",
                    momento: "2026-10-25T10:00:00+02:00",
                    operacion: "A00",
                    ejercicio: "2026",
                    estado: "preparado",
                    registros: 1,
                    subcapitulo: "2.1",
                    cambios: 0,
                    solo_pruebas: true,
                    pruebas: null,
                    real: null,
                    verificacion_pruebas: null,
                    verificacion_real: null,
                  },
                  {
                    carpeta: anulacion,
                    nombre: "Anulación",
                    momento: "2026-10-25T10:00:01+02:00",
                    operacion: "AN0",
                    ejercicio: "2026",
                    estado: "preparado",
                    registros: 1,
                    subcapitulo: "2.1",
                    cambios: 0,
                    solo_pruebas: false,
                    pruebas: null,
                    real: null,
                    verificacion_pruebas: null,
                    verificacion_real: null,
                  },
                ],
        },
      })
    } else if (path === "/archivo/lroe/envio/2026-10-25T100001-anulacion") {
      await ruta.fulfill({
        json: {
          motivo,
          registros: [
            {
              clave,
              titulo: "Material de oficina · F-7",
              estado: "",
              codigo: "",
              descripcion: "",
            },
          ],
          pruebas: null,
          real: null,
        },
      })
    } else if (path === "/archivo/lroe/envio/2026-10-25T100000-semilla") {
      await ruta.fulfill({ json: { registros: [], pruebas: null, real: null } })
    } else {
      await ruta.fulfill({ status: 404, body: "Dato no utilizado" })
    }
  })

  await page.goto("/#/2026/libro/ajustes")
  await page.getByRole("row").filter({ hasText: "F-7" }).click()
  await expect(
    page.getByRole("button", { name: "Preparar anulación" })
  ).toBeDisabled()
  await page.getByLabel("Motivo de la anulación").fill(motivo)
  await page.getByRole("button", { name: "Preparar anulación" }).click()
  await expect(page.getByRole("alert")).toContainText("La anotación cambió")
  await expect(page.getByLabel("Motivo de la anulación")).toHaveValue(motivo)
  await page.getByRole("button", { name: "Preparar anulación" }).click()
  await expect(page.getByRole("button", { name: "Ver semilla de pruebas" })).toBeVisible()
  await expect(page.getByRole("button", { name: "Ver anulación" })).toBeVisible()
  await expect(page.getByText(anulacion)).toHaveCount(0)
  expect(preparaciones).toBe(2)
  expect(pedidos[0].huella).toBe("origen-viejo")
  expect(pedidos[1].huella).toBe("origen-nuevo")
  expect(envios).toBe(0)
  await page.getByRole("button", { name: "Ver anulación" }).click()
  await expect(
    page.getByRole("row").filter({ hasText: "Semilla" })
  ).toBeVisible()
  await expect(
    page.getByRole("row").filter({ hasText: "Anulación" }).first()
  ).toBeVisible()
  await expect(
    page.getByText(`Motivo: ${motivo}`)
  ).toBeVisible()

  rol = "lectura"
  await page.goto("/#/2026/libro/ajustes")
  await page.reload()
  await page.getByRole("row").filter({ hasText: "F-7" }).click()
  await expect(
    page.getByRole("button", { name: "Preparar anulación" })
  ).toHaveCount(0)
  expect(envios).toBe(0)
})
