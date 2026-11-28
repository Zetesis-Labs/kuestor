import { expect, test } from "@playwright/test"

test("prepara traslado 2.1 entre ejercicios y mantiene bloqueada el alta real hasta confirmar origen", async ({
  page,
}) => {
  const clave = "2.1|B00000002|2026|F-7|2026-05-05"
  let preparados = 0
  let envios = 0
  const nombres: string[] = []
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
            rol: "titular",
          },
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
            {
              ejercicio: 2027,
              lroe: {},
              documentos_catalogados: 0,
              archivos: {
                lroe: "lroe-2027.json",
                documentos: "documentos-2027.json",
                iva: "iva-2027.json",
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
    else if (path === "/archivo/lroe/ajustes/2026")
      await ruta.fulfill({
        json: {
          ejercicio: "2026",
          consulta: "2026-10-25T100000",
          fichero: "asistencia/lroe-gastos-2026.json",
          facturas: [
            {
              clave,
              huella: "huella-origen",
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
    else if (path === "/archivo/lroe/preparar") {
      preparados++
      const pedido = ruta.request().postDataJSON() as { nombre: string }
      nombres.push(pedido.nombre)
      expect(pedido).toMatchObject({
        tipo: "traslado_2_1",
        ejercicio: "2026",
        clave,
        huella: "huella-origen",
        fecha_recepcion_destino: "2027-01-08",
        nota: "Fecha de recepción comprobada",
      })
      if (preparados === 1) {
        await ruta.fulfill({
          status: 500,
          body: "La preparación quedó guardada, pero no se pudo actualizar el resumen",
        })
        return
      }
      await ruta.fulfill({
        json: {
          semilla: { carpeta: "originales/lroe/envios/semilla" },
          anulacion: { carpeta: "originales/lroe/envios/anulacion-origen" },
          alta: { carpeta: "originales/lroe/envios/alta-destino" },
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
            preparados > 1
              ? [
                  {
                    carpeta: "originales/lroe/envios/anulacion-origen",
                    nombre: "Anulación de origen",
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
                    bloqueo_real:
                      "Ensaya el alta de destino en pruebas antes de anular origen",
                  },
                  {
                    carpeta: "originales/lroe/envios/alta-destino",
                    nombre: "Alta de destino",
                    momento: "2026-10-25T10:00:02+02:00",
                    operacion: "A00",
                    ejercicio: "2027",
                    estado: "preparado",
                    registros: 1,
                    subcapitulo: "2.1",
                    cambios: 0,
                    solo_pruebas: false,
                    pruebas: null,
                    real: null,
                    verificacion_pruebas: null,
                    verificacion_real: null,
                    bloqueo_real:
                      "Confirma la anulación de origen antes del alta",
                  },
                ]
              : [],
        },
      })
    else if (path === "/archivo/lroe/envio/alta-destino")
      await ruta.fulfill({ json: { registros: [], pruebas: null, real: null } })
    else await ruta.fulfill({ status: 404, body: "Dato no utilizado" })
  })

  await page.goto("/#/2026/libro/ajustes")
  await page.getByRole("row").filter({ hasText: "F-7" }).click()
  await page.getByLabel("Nueva fecha de recepción").fill("2026-06-06")
  await expect(
    page.getByRole("button", { name: "Preparar traslado" })
  ).toBeDisabled()
  await page.getByLabel("Nueva fecha de recepción").fill("2027-01-08")
  await expect(page.getByText("Origen: 2026 · Destino: 2027")).toBeVisible()
  await page
    .getByLabel("Motivo del traslado")
    .fill("Fecha de recepción comprobada")
  await page.getByRole("button", { name: "Preparar traslado" }).click()
  await expect(page.getByRole("alert")).toContainText("quedó guardada")
  await expect(page.getByLabel("Nueva fecha de recepción")).toHaveValue(
    "2027-01-08"
  )
  await expect(page.getByLabel("Motivo del traslado")).toHaveValue(
    "Fecha de recepción comprobada"
  )
  await page.getByRole("button", { name: "Preparar traslado" }).click()
  await expect(
    page.getByRole("button", { name: "Ver alta de destino" })
  ).toBeVisible()
  await expect(
    page.getByText(
      /Semilla de pruebas → anulación de origen en pruebas → alta de destino en pruebas → anulación de origen real verificada → alta de destino real/
    )
  ).toBeVisible()
  expect(preparados).toBe(2)
  expect(nombres[0]).toBe(nombres[1])
  expect(envios).toBe(0)
  await page.getByRole("button", { name: "Ver alta de destino" }).click()
  const alta = page
    .getByRole("row")
    .filter({ hasText: "Alta de destino" })
    .first()
  await expect(
    alta.getByRole("button", { name: "Enviar al LROE real" })
  ).toBeDisabled()
  await expect(
    alta.getByRole("button", { name: "Probar en pruebas" })
  ).toBeEnabled()
  const origen = page
    .getByRole("row")
    .filter({ hasText: /^Anulación de origen/ })
  await expect(
    origen.getByRole("button", { name: "Enviar al LROE real" })
  ).toBeDisabled()
  await expect(
    page.getByText("Confirma la anulación de origen antes del alta")
  ).toBeVisible()
})
