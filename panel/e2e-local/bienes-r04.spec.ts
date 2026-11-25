import { expect, test } from "@playwright/test"

const clave = "3.1|PORTATIL1"
const carpeta = "originales/lroe/envios/bien-modificado"

test("prepara una modificación 3.1 revisada y un alta 3.2 enlazada sin enviar, respetando lectura y revisión", async ({ page }) => {
  let rol = "colaborador"
  let huella = "huella-vieja"
  let intentos = 0
  let envios = 0
  const pedidos: Record<string, unknown>[] = []
  await page.route("**/acceso/sesion", (ruta) => ruta.fulfill({ json: {
    usuario: { id: "usuario", correo: "ana@example.test", nombre: "Ana" }, obligado_activo: "obligado",
    obligados: [{ id: "obligado", nif: "12345678Z", nombre: "Ana Prueba", rol }],
  } }))
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json") await ruta.fulfill({ json: {
      corte_exportaciones: "2026-10-25", importaciones: { ultima: "2026-10-25", informe: "informe.json" },
      ejercicios: [{ ejercicio: 2026, lroe: {}, documentos_catalogados: 0, archivos: { lroe: "lroe.json", documentos: "documentos.json", iva: "iva.json" } }],
      envios_lroe: "envios.json", conjuntos: [], limites: [],
    } })
    else if (path.endsWith("fuentes.json")) await ruta.fulfill({ json: { fuentes: {} } })
    else if (path === "/archivo/lroe.json") await ruta.fulfill({ json: { registros: [] } })
    else if (path === "/archivo/lroe/bienes/2026") await ruta.fulfill({ json: {
      ejercicio: "2026", consulta: "originales/lroe/servicio/2026-10-25T090000",
      operaciones: { "3.1": ["A00", "M00", "AN0"], "3.2": ["A00", "M00", "AN0"], "3.3": ["A00", "M00", "AN0"], "3.4": ["A00", "M00", "AN0"] },
      campos: {
        "3.1": [
          { nombre: "ReferenciaBien", etiqueta: "Referencia del bien", tipo: "texto", obligatorio: true, editable: false },
          { nombre: "FechaOperacion", etiqueta: "Fecha de operación", tipo: "fecha", obligatorio: true },
          { nombre: "DatosBien/Otro/DescripcionAdicional", etiqueta: "Otro bien: descripción", tipo: "texto", obligatorio: false },
          { nombre: "ValorAmortizableInicial", etiqueta: "Valor amortizable inicial", tipo: "importe", obligatorio: false, editable: true },
        ],
        "3.2": [
          { nombre: "ReferenciaBien", etiqueta: "Referencia de la mejora", tipo: "texto", obligatorio: true },
          { nombre: "ReferenciaBienOriginal", etiqueta: "Bien original", tipo: "opcion", obligatorio: true, opciones: { PORTATIL1: "PORTATIL1 · Portátil" } },
          { nombre: "FechaOperacion", etiqueta: "Fecha de operación", tipo: "fecha", obligatorio: true },
        ],
        "3.3": [], "3.4": [],
      },
      anotaciones: [{ subcapitulo: "3.1", clave, referencia: "PORTATIL1", estado: "Correcto", huella,
        campos: { ReferenciaBien: "PORTATIL1", FechaOperacion: "2026-02-02", "DatosBien/Otro/DescripcionAdicional": "Portátil", ValorAmortizableInicial: "" },
        facturas: [{ clave: "2.1|B00000002|2026|F-7|2026-02-02", titulo: "Factura F-7", ejercicio: "2026" }],
      }],
    } })
    else if (path === "/archivo/lroe/ajustes/2026") await ruta.fulfill({ json: {
      ejercicio: "2026", consulta: "2026-10-25T090000", fichero: "asistencia/lroe-gastos-2026.json",
      facturas: [{ clave: "2.1|B00000002|2026|F-7|2026-02-02", huella: "huella-factura", estado_lroe: "Correcto", factura: { emisor: "MATERIAL PRUEBA SL", id: "B00000002", serie: "2026", numero: "F-7", expedicion: "2026-02-02", recepcion: "2026-02-03", tipo: "F1", descripcion: "Portátil", total: "1210.00" }, lineas: [], ajuste: null, estado: "sin_ajuste", cambios: [], avisos: [] }],
      ajustables: [], completables: [], opciones: {},
    } })
    else if (path === "/archivo/lroe/preparar") {
      const pedido = ruta.request().postDataJSON() as Record<string, unknown>
      pedidos.push(pedido)
      intentos++
      if (pedido.operacion === "M00" && intentos === 1) {
        huella = "huella-nueva"
        await ruta.fulfill({ status: 409, body: "El bien cambió; revisa la consulta" })
      } else if (pedido.operacion === "M00" && intentos === 2) {
        await ruta.fulfill({ status: 500, body: "El expediente quedó guardado, pero falló el resumen" })
      } else await ruta.fulfill({ json: {
        semillas: [{ carpeta: "originales/lroe/envios/semilla-1" }, { carpeta: "originales/lroe/envios/semilla-2" }],
        expediente: { carpeta: pedido.operacion === "M00" ? carpeta : "originales/lroe/envios/mejora-alta" },
      } })
    }
    else if (path === "/archivo/lroe/enviar") { envios++; await ruta.fulfill({ status: 500, body: "No hay envío automático" }) }
    else if (path === "/archivo/lroe/pendientes") await ruta.fulfill({ json: { esperadas: 0, pendientes: [] } })
    else if (path === "/archivo/envios.json") await ruta.fulfill({ json: { envios: [{ carpeta, nombre: "Bien modificado", momento: "2026-10-25T11:00:00+02:00", operacion: "M00", ejercicio: "2026", estado: "preparado", registros: 1, subcapitulo: "3.1", cambios: 1, solo_pruebas: false, pruebas: null, real: null, verificacion_pruebas: null, verificacion_real: null, bloqueo_real: "Ensaya antes en pruebas" }] } })
    else if (path === "/archivo/lroe/envio/bien-modificado") await ruta.fulfill({ json: { motivo: "Descripción contrastada", registros: [{ clave, titulo: "Portátil", estado: "", codigo: "", descripcion: "" }], pruebas: null, real: null, reintentables: [] } })
    else await ruta.fulfill({ status: 404, body: "Dato no utilizado" })
  })

  await page.goto("/#/2026/libro/bienes")
  await expect(page.getByText("Última consulta:")).toBeVisible()
  await page.getByRole("row").filter({ hasText: "PORTATIL1" }).click()
  await expect(page.getByText("Referencia PORTATIL1 · Correcto")).toBeVisible()
  await expect(page.getByText("Factura F-7")).toBeVisible()
  await expect(page.getByText("No hay cambios que preparar")).toBeVisible()
  await page.getByLabel("Otro bien: descripción").fill("Portátil de trabajo")
  await page.getByLabel("Motivo de la actuación").fill("Descripción contrastada")
  await page.getByRole("button", { name: "Revisar actuación" }).click()
  await expect(page.getByText("Portátil → Portátil de trabajo")).toBeVisible()
  expect(intentos).toBe(0)
  await page.getByRole("button", { name: "Preparar expediente" }).click()
  await expect(page.getByRole("alert")).toContainText("El bien cambió")
  await expect(page.getByLabel("Otro bien: descripción")).toHaveValue("Portátil de trabajo")
  await expect(page.getByLabel("Motivo de la actuación")).toHaveValue("Descripción contrastada")
  await page.getByRole("button", { name: "Revisar actuación" }).click()
  await page.getByRole("button", { name: "Preparar expediente" }).click()
  await expect(page.getByRole("alert")).toContainText("Reintenta con el mismo nombre")
  await page.getByRole("button", { name: "Preparar expediente" }).click()
  await expect(page.getByRole("button", { name: "Ver semilla 2" })).toBeVisible()
  expect(pedidos[0]).toMatchObject({ tipo: "bien", ejercicio: "2026", subcapitulo: "3.1", operacion: "M00", clave, huella: "huella-vieja", campos: { "DatosBien/Otro/DescripcionAdicional": "Portátil de trabajo" }, nota: "Descripción contrastada" })
  expect(pedidos[1]).toMatchObject({ huella: "huella-nueva", campos: { "DatosBien/Otro/DescripcionAdicional": "Portátil de trabajo" } })
  expect(pedidos[2]).toMatchObject({ huella: "huella-nueva", nombre: pedidos[1].nombre })
  expect(envios).toBe(0)
  await page.keyboard.press("Escape")
  await page.getByRole("button", { name: "Subcapítulo 3.2" }).click()
  await page.getByRole("button", { name: "Preparar alta del 3.2" }).click()
  await page.getByLabel("Referencia de la mejora").fill("MEJORA1")
  await page.getByLabel("Bien original").selectOption("PORTATIL1")
  await page.getByLabel("Fecha de operación").fill("2026-08-08")
  await page.getByLabel("Motivo de la actuación").fill("Mejora documentada")
  await page.getByRole("button", { name: "Revisar actuación" }).click()
  await expect(page.getByText("Bien original: PORTATIL1")).toBeVisible()
  await page.getByRole("button", { name: "Preparar expediente" }).click()
  await expect(page.getByRole("button", { name: "Ver actuación" })).toBeVisible()
  expect(pedidos[3]).toMatchObject({ tipo: "bien", subcapitulo: "3.2", operacion: "A00", campos: { ReferenciaBien: "MEJORA1", ReferenciaBienOriginal: "PORTATIL1", FechaOperacion: "2026-08-08" }, nota: "Mejora documentada" })
  expect(pedidos[3]).not.toHaveProperty("clave")
  expect(envios).toBe(0)

  await page.reload()
  await page.getByRole("row").filter({ hasText: "PORTATIL1" }).click()
  await page.getByRole("button", { name: "Factura F-7" }).click()
  await expect(page.getByRole("dialog").getByText("MATERIAL PRUEBA SL · F-7")).toBeVisible()

  rol = "lectura"
  await page.goto("/#/2026/libro/bienes")
  await page.reload()
  await expect(page.getByRole("button", { name: "Preparar alta del 3.1" })).toHaveCount(0)
  await page.getByRole("row").filter({ hasText: "PORTATIL1" }).click()
  await expect(page.getByRole("button", { name: "Revisar actuación" })).toHaveCount(0)
})
