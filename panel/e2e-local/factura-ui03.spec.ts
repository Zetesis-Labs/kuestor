import { expect, test, type Page } from "@playwright/test"

const clave = "2.1|B00000001|A|F-17|2026-04-10"

function factura(ajustada: boolean) {
  return {
    clave,
    huella: "consulta-1",
    estado_lroe: "Correcto",
    factura: {
      emisor: "PROVEEDOR PRUEBA",
      id: "B00000001",
      serie: "A",
      numero: "F-17",
      expedicion: "2026-04-10",
      recepcion: "2026-04-13",
      tipo: "F1",
      descripcion: "Material de prueba",
      total: "121.00",
    },
    lineas: [{ BaseImponible: "100.00", TipoImpositivo: "21.00", CuotaIVASoportada: "21.00", CuotaIVADeducible: "21.00", ImporteGastoIRPF: "100.00", Concepto: "629" }],
    ajuste: ajustada ? { clave, nota: "Revisado en PDF", lineas: [{ linea: 1, campos: { CuotaIVADeducible: "10.00", ImporteGastoIRPF: "100.00", Concepto: "629" } }] } : null,
    estado: ajustada ? "pendiente" : "sin_ajuste",
    cambios: ajustada ? [{ campo: "CuotaIVADeducible", antes: "21.00", despues: "10.00" }] : [],
    avisos: [],
  }
}

async function montar(page: Page, rol: "titular" | "lectura" = "titular", consulta: boolean | "fallarTrasGuardar" = true, ajustadaInicial = false) {
  let ajustada = ajustadaInicial
  const guardados: unknown[] = []
  let enviosReales = 0
  let consultasCola = 0
  await page.route("**/acceso/sesion", (ruta) => ruta.fulfill({ json: {
    usuario: { id: "prueba", correo: "ana@example.test", nombre: "Ana" },
    obligado_activo: "prueba",
    obligados: [{ id: "prueba", nif: "12345678Z", nombre: "Ana Prueba", rol }],
  } }))
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json") return ruta.fulfill({ json: {
      importaciones: { ultima: "2026-10-25" },
      ejercicios: [{ ejercicio: 2026, lroe: {}, documentos_catalogados: 0, archivos: { lroe: "lroe.json", documentos: "docs.json", iva: "iva.json" } }],
      envios_lroe: "envios.json",
      conjuntos: [], limites: [],
    } })
    if (path.endsWith("fuentes.json")) return ruta.fulfill({ json: { fuentes: {
      consulta: { ruta: "originales/lroe/2026.csv" },
      pdf: { ruta: "originales/facturas-recibidas/f17.pdf" },
    } } })
    if (path === "/archivo/lroe.json") return ruta.fulfill({ json: { registros: [{
      id: "registro-17", tipo: "gasto", fecha: "2026-04-10", fecha_iva: "2026-04-13", serie: "A", numero: "F-17", estado_lroe: "Correcto",
      origen: { fuente: "consulta", fila: 17 },
      documentos_originales: [{ fuente: "pdf", emparejamiento: "numero" }],
      campos_origen: { Subcapítulo: "2.1", "ID Emisor": "B00000001", "Serie factura": "A", "Número factura": "F-17", "Apellidos y Nombre o Razón Social Emisor": "PROVEEDOR PRUEBA", "Importe total": "121,00", "Base imponible 1": "100,00", "Cuota IVA soportada 1": "21,00" },
    }] } })
    if (path === "/archivo/lroe/ajustes/2026" && ruta.request().method() === "GET") {
      if (!consulta || (consulta === "fallarTrasGuardar" && ajustada)) return ruta.fulfill({ status: 503, body: "Consulta temporalmente no disponible" })
      return ruta.fulfill({ json: { ejercicio: "2026", consulta: "consulta-2026", fichero: "ajustes-2026.json", facturas: [factura(ajustada)], ajustables: ["Concepto", "CuotaIVADeducible", "ImporteGastoIRPF"], completables: [], opciones: {} } })
    }
    if (path === "/archivo/lroe/ajustes/2026" && ruta.request().method() === "POST") {
      guardados.push(ruta.request().postDataJSON())
      ajustada = true
      return ruta.fulfill({ json: { estado: "pendiente" } })
    }
    if (path === "/archivo/envios.json") return ruta.fulfill({ json: { envios: [{ carpeta: "originales/lroe/envios/exp-17", nombre: "modificacion-f17", momento: "2026-10-25T12:00:00", ejercicio: "2026", subcapitulo: "2.1", operacion: "M00", estado: "preparado", real: null, verificacion_real: null }] } })
    if (path === "/archivo/lroe/envio/exp-17") return ruta.fulfill({ json: { registros: [{ clave, estado: "preparado", codigo: "", descripcion: "", cambios: [{ campo: "CuotaIVADeducible", antes: "21.00", despues: "10.00" }] }], pruebas: null, real: null } })
    if (path === "/archivo/cola") { consultasCola++; return ruta.fulfill({ json: { elementos: [] } }) }
    if (path === "/archivo/lroe/enviar") { enviosReales++; return ruta.fulfill({ status: 500, body: "No debe enviar" }) }
    if (path.endsWith("f17.pdf")) return ruta.fulfill({ contentType: "application/pdf", body: "%PDF-1.4\n%%EOF" })
    if (path.endsWith("2026.csv")) return ruta.fulfill({ contentType: "text/csv", body: "fila" })
    if (path === "/archivo/docs.json" || path === "/archivo/iva.json") return ruta.fulfill({ json: { registros: [] } })
    return ruta.fulfill({ status: 404, body: "Dato no utilizado" })
  })
  return { guardados, enviosReales: () => enviosReales, consultasCola: () => consultasCola }
}

test("libro: PDF, tratamiento, ajuste local y expediente conservan el contexto", async ({ page }) => {
  const control = await montar(page)
  await page.goto("/#/2026/libro/lroe")
  await page.getByRole("button", { name: "Abrir ficha de A F-17" }).click()
  await expect(page.getByRole("tab", { name: "Ficha" })).toBeVisible()
  expect(control.consultasCola()).toBe(0)
  await expect(page).toHaveURL(/libro\/lroe\//)
  await expect(page.getByRole("region", { name: "Tratamiento fiscal" })).toContainText("IVA deducible")
  await page.getByRole("button", { name: "Completar tratamiento fiscal" }).click()
  await page.getByLabel("IVA deducible").fill("10")
  await page.getByLabel("Motivo del ajuste").fill("Revisado en PDF")
  await page.getByRole("button", { name: "Ver PDF de la factura" }).click()
  await expect(page.getByRole("tab", { name: "Factura" })).toHaveAttribute("data-state", "active")
  await page.getByRole("tab", { name: "Ficha" }).click()
  await expect(page.getByLabel("IVA deducible")).toHaveValue("10")
  await page.getByRole("tab", { name: "Revisión" }).click()
  await expect(page.getByText("Sin marcar", { exact: true })).toBeVisible()
  expect(control.consultasCola()).toBe(1)
  await page.getByRole("tab", { name: "Ficha" }).click()
  await expect(page.getByLabel("IVA deducible")).toHaveValue("10")
  await page.getByRole("button", { name: "Guardar ajuste" }).click()
  await expect.poll(() => control.guardados.length).toBe(1)
  expect(control.guardados[0]).toMatchObject({ clave, lineas: [{ campos: { CuotaIVADeducible: "10.00" } }] })
  await expect(page.getByText("Ajuste local: pendiente")).toBeVisible()
  await page.getByRole("button", { name: "Consultar historial de la factura" }).click()
  await expect(page.getByText("Preparado; aún no enviado al LROE real")).toBeVisible()
  await page.getByRole("button", { name: "Abrir expediente" }).click()
  await expect(page).toHaveURL(/libro\/envios/)
  await expect(page.getByRole("tab", { name: "Ficha" })).toHaveCount(0)
  expect(control.enviosReales()).toBe(0)
})

test("lectura y consulta fallida conservan PDF y bloquean ajuste incierto", async ({ page }) => {
  await montar(page, "lectura", false)
  await page.goto("/#/2026/libro/lroe")
  await page.getByRole("button", { name: "Abrir ficha de A F-17" }).click()
  await expect(page.getByText(/No se pudo consultar el estado actual de la factura/)).toBeVisible()
  await expect(page.getByRole("button", { name: "Ver PDF de la factura" })).toBeVisible()
  await expect(page.getByRole("button", { name: "Completar tratamiento fiscal" })).toHaveCount(0)
})

test("si falla la consulta tras guardar no deja editar una versión antigua", async ({ page }) => {
  await montar(page, "titular", "fallarTrasGuardar")
  await page.goto("/#/2026/libro/lroe")
  await page.getByRole("button", { name: "Abrir ficha de A F-17" }).click()
  await page.getByRole("button", { name: "Completar tratamiento fiscal" }).click()
  await page.getByLabel("IVA deducible").fill("10")
  await page.getByLabel("Motivo del ajuste").fill("Revisado en PDF")
  await page.getByRole("button", { name: "Guardar ajuste" }).click()
  await expect(page.getByText(/No se pudo consultar el estado actual de la factura/)).toBeVisible()
  await expect(page.getByRole("button", { name: "Guardar ajuste" })).toHaveCount(0)
  await expect(page.getByRole("button", { name: "Ver PDF de la factura" })).toBeVisible()
})

test("un ajuste pendiente abre la preparación con esa factura preseleccionada", async ({ page }) => {
  await montar(page, "titular", true, true)
  await page.goto("/#/2026/libro/lroe")
  await page.getByRole("button", { name: "Abrir ficha de A F-17" }).click()
  await page.getByRole("button", { name: "Preparar modificación de esta factura" }).click()
  await expect(page).toHaveURL(/libro\/ajustes/)
  await expect(page.getByLabel("Operación del lote")).toHaveValue("ajustes_2_1")
  await expect(page.getByRole("checkbox", { name: "Seleccionar PROVEEDOR PRUEBA · F-17" })).toBeChecked()
  await expect(page.getByRole("tab", { name: "Ficha" })).toHaveCount(0)
})

test("la ficha permite leer el tratamiento en escritorio y móvil", async ({ page }) => {
  await montar(page)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto("/#/2026/libro/lroe")
  await page.getByRole("button", { name: "Abrir ficha de A F-17" }).click()
  await expect(page.getByRole("region", { name: "Tratamiento fiscal" })).toBeVisible()
  if (process.env.UI03_CAPTURAS) await page.screenshot({ path: "test-results/ui03-ficha-escritorio.png", fullPage: true, animations: "disabled" })
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(page.getByRole("tab", { name: "Ficha" })).toBeVisible()
  await expect(page.getByRole("region", { name: "Tratamiento fiscal" })).toBeVisible()
  if (process.env.UI03_CAPTURAS) await page.screenshot({ path: "test-results/ui03-ficha-movil.png", fullPage: true, animations: "disabled" })
})
