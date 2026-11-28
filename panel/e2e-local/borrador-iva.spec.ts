import { expect, test, type Page } from "@playwright/test"
import type { BorradorOficialIVA } from "../src/lib/borrador-iva"

const SIN_SOLICITUD: BorradorOficialIVA = {
  estado: "sin_solicitud",
  modelo: "303",
  ejercicio: "2026",
  periodo: "1T",
  comparaciones: [],
}

async function preparar(
  page: Page,
  rol: string,
  responder: (ruta: import("@playwright/test").Route) => Promise<void>
) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: {
          id: "usuario",
          correo: "prueba@example.test",
          nombre: "Prueba",
        },
        obligado_activo: "obligado",
        obligados: [
          { id: "obligado", nif: "12345678Z", nombre: "Ejemplo", rol },
        ],
      },
    })
  )
  await page.route("**/archivo/**", async (ruta) => {
    const url = new URL(ruta.request().url())
    if (url.pathname.startsWith("/archivo/iva/borrador")) {
      await responder(ruta)
    } else if (url.pathname === "/archivo/datos/indice.json") {
      await ruta.fulfill({
        json: {
          corte_exportaciones: "2026-10-25",
          importaciones: { informe: "informe.json" },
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
          conjuntos: [],
          limites: [],
        },
      })
    } else if (url.pathname.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else if (url.pathname === "/archivo/iva.json") {
      await ruta.fulfill({
        json: {
          criterio: "Alcance del régimen general",
          trimestres: [],
          anual: {
            declaracion_390: null,
            resultado_390: null,
            ingresado_en_303_casilla_99: {
              declarado_390: null,
              suma_303_a_ingresar: "0.00",
            },
            simulacion_390: {
              modelo: "390",
              casillas: [],
              gastos_por_tipo: [],
              diferencias: [],
              avisos: [],
            },
          },
        },
      })
    } else if (
      url.pathname === "/archivo/documentos.json" ||
      url.pathname === "/archivo/lroe.json"
    ) {
      await ruta.fulfill({ json: { registros: [] } })
    } else if (url.pathname === "/archivo/lroe/certificado") {
      await ruta.fulfill({ json: { certificado: null } })
    } else {
      await ruta.fulfill({ status: 404, body: "No usado en esta prueba" })
    }
  })
  await page.goto("/#/2026/declaraciones/iva")
  await page
    .locator("summary")
    .filter({ hasText: "Borrador oficial de IVA" })
    .click()
}

test("el titular solicita y recoge manualmente un borrador y ve la comparación conservada", async ({
  page,
}) => {
  let estado: BorradorOficialIVA = SIN_SOLICITUD
  let solicitudes = 0
  let recogidas = 0
  await preparar(page, "titular", async (ruta) => {
    const url = new URL(ruta.request().url())
    if (ruta.request().method() === "GET") {
      expect(url.searchParams.get("modelo")).toBe("303")
      expect(url.searchParams.get("periodo")).toBe("1T")
      await ruta.fulfill({ json: estado })
    } else if (url.pathname.endsWith("/solicitar")) {
      solicitudes += 1
      expect(ruta.request().postDataJSON()).toEqual({
        modelo: "303",
        ejercicio: "2026",
        periodo: "1T",
        contrasena: "clave de prueba",
      })
      estado = {
        ...SIN_SOLICITUD,
        estado: "pendiente",
        id_solicitud: "312",
        solicitado_en: "2026-04-01T09:00:00",
        disponible_desde: "2026-04-01T09:20:35",
      }
      await ruta.fulfill({ json: estado })
    } else {
      recogidas += 1
      expect(ruta.request().postDataJSON()).toEqual({
        modelo: "303",
        ejercicio: "2026",
        periodo: "1T",
        contrasena: "otra clave",
        id_solicitud: "312",
      })
      estado = {
        ...estado,
        estado: "recogido",
        recogido_en: "2026-04-01T09:24:00",
        corte_lroe: "2026-04-01T08:40:00",
        fuente: "/archivo/iva/borrador/original?id=hecho-1",
        calculo_incompleto: true,
        comparaciones: [
          {
            casilla: "07",
            campo: "liquidacion.ivaDevengado.regimenGeneral.base2100",
            oficial: "100.01",
            simulado: "100.00",
            diferencia: "0.01",
            estado: "difiere",
          },
          {
            casilla: "09",
            campo: "liquidacion.otro",
            oficial: null,
            simulado: "21.00",
            diferencia: null,
            estado: "sin_dato_oficial",
          },
          {
            casilla: "32",
            campo: "liquidacion.porcentajeBizkaia",
            oficial: "100.00",
            simulado: "99.00",
            diferencia: "1.00",
            unidad: "porcentaje",
            estado: "difiere",
          },
          {
            casilla: "46",
            campo: "liquidacion.ivaDevengado.modificacionArt80Base",
            oficial: "10.00",
            simulado: "no numérico",
            diferencia: null,
            estado: "importe_invalido",
          },
        ],
      }
      await ruta.fulfill({ json: estado })
    }
  })
  const card = page.getByLabel("Borrador oficial de IVA", { exact: true })
  await expect(card).toContainText("Sin solicitud")
  await card.getByLabel("Contraseña del certificado").fill("clave de prueba")
  await card
    .getByRole("button", { name: "Solicitar borrador a Bizkaia" })
    .click()
  await expect(card).toContainText("Pendiente de recogida")
  await expect(card).toContainText("Disponible a partir de")
  await expect(card.getByLabel("Contraseña del certificado")).toHaveValue("")
  await card.getByLabel("Contraseña del certificado").fill("otra clave")
  await card
    .getByRole("button", { name: "Recoger borrador de Bizkaia" })
    .click()
  await expect(card).toContainText(
    "cálculo de Kuestor guardado al solicitar era incompleto"
  )
  await expect(card).toContainText("Sin dato oficial")
  const porcentaje = card.getByRole("row", {
    name: /32 liquidacion\.porcentajeBizkaia/,
  })
  await expect(porcentaje).toContainText("100,00 %")
  await expect(porcentaje).toContainText("1,00 pp")
  await expect(porcentaje).not.toContainText("€")
  await expect(card).toContainText("no numérico")
  await expect(card).not.toContainText("NaN")
  await expect(
    card.getByRole("link", { name: "Respuesta oficial conservada" })
  ).toHaveAttribute("href", "/archivo/iva/borrador/original?id=hecho-1")
  expect(solicitudes).toBe(1)
  expect(recogidas).toBe(1)
})

test("una solicitud sin respuesta se resuelve con comprobación documentada y sin repetir el envío", async ({
  page,
}) => {
  const estados: Record<string, BorradorOficialIVA> = {
    "1T": {
      ...SIN_SOLICITUD,
      estado: "sin_respuesta",
      solicitado_en: "2026-04-01T09:00:00Z",
      mensaje: "No se recibió respuesta confirmada",
    },
    "2T": {
      ...SIN_SOLICITUD,
      periodo: "2T",
      estado: "sin_respuesta",
      solicitado_en: "2026-07-01T09:00:00Z",
      mensaje: "No se recibió respuesta confirmada",
    },
  }
  let solicitudes = 0
  let resoluciones = 0
  await preparar(page, "titular", async (ruta) => {
    const url = new URL(ruta.request().url())
    if (ruta.request().method() === "GET") {
      await ruta.fulfill({
        json: estados[url.searchParams.get("periodo") ?? "1T"],
      })
    } else if (url.pathname.endsWith("/resolver")) {
      resoluciones += 1
      const cuerpo = ruta.request().postDataJSON()
      expect(cuerpo.contrasena).toBeUndefined()
      expect(cuerpo.nota).toBeTruthy()
      if (cuerpo.periodo === "1T") {
        expect(cuerpo).toMatchObject({
          id_solicitud: "312",
          comprobado_sin_solicitud: false,
        })
        estados["1T"] = {
          ...estados["1T"],
          estado: "pendiente",
          id_solicitud: "312",
          resuelto: true,
        }
        await ruta.fulfill({ json: estados["1T"] })
      } else {
        expect(cuerpo).toMatchObject({
          id_solicitud: "",
          comprobado_sin_solicitud: true,
        })
        estados["2T"] = {
          ...estados["2T"],
          estado: "error",
          resuelto: true,
          mensaje: "Comprobado sin solicitud registrada",
        }
        await ruta.fulfill({ json: estados["2T"] })
      }
    } else {
      solicitudes += 1
      await ruta.fulfill({ status: 409, body: "Solicitud duplicada" })
    }
  })
  const card = page.getByLabel("Borrador oficial de IVA", { exact: true })
  await expect(card).toContainText("Sin respuesta de la solicitud")
  await expect(
    card.getByRole("button", { name: "Solicitar borrador a Bizkaia" })
  ).toHaveCount(0)
  const guardar = card.getByRole("button", { name: "Guardar resolución" })
  await expect(guardar).toBeDisabled()
  await card
    .getByLabel("Identificador recuperado en Bizkaia (opcional)")
    .fill("312")
  await card
    .getByLabel("Nota de la comprobación")
    .fill("Consulta de sede del 2 de abril")
  await guardar.click()
  await expect(card).toContainText("Pendiente de recogida")
  await expect(
    card.getByRole("button", { name: "Recoger borrador de Bizkaia" })
  ).toBeVisible()

  await card.getByLabel("Período del borrador oficial de IVA").selectOption("1")
  await expect(card).toContainText("Sin respuesta de la solicitud")
  await card
    .getByRole("checkbox", {
      name: "He comprobado en Bizkaia que no existe una solicitud registrada.",
    })
    .check()
  await card
    .getByLabel("Nota de la comprobación")
    .fill("Consulta de sede del 2 de julio")
  await card.getByRole("button", { name: "Guardar resolución" }).click()
  await expect(card).toContainText("Comprobado sin solicitud registrada")
  await expect(
    card.getByRole("button", { name: "Solicitar borrador a Bizkaia" })
  ).toBeVisible()
  expect(resoluciones).toBe(2)
  expect(solicitudes).toBe(0)
})

test("el lector consulta el borrador sin acciones con certificado", async ({
  page,
}) => {
  await preparar(page, "lectura", async (ruta) => {
    expect(ruta.request().method()).toBe("GET")
    await ruta.fulfill({ json: SIN_SOLICITUD })
  })
  const card = page.getByLabel("Borrador oficial de IVA", { exact: true })
  await expect(card).toContainText("Sin solicitud")
  await expect(card.getByLabel("Contraseña del certificado")).toHaveCount(0)
  await expect(
    card.getByRole("button", { name: "Solicitar borrador a Bizkaia" })
  ).toHaveCount(0)
})

test("un error de Bizkaia borra la contraseña del formulario", async ({
  page,
}) => {
  await preparar(page, "titular", async (ruta) => {
    if (ruta.request().method() === "POST") {
      await ruta.fulfill({
        status: 502,
        body: "B3_00005: mantenimiento temporal",
      })
    } else {
      await ruta.fulfill({ json: SIN_SOLICITUD })
    }
  })
  const card = page.getByLabel("Borrador oficial de IVA", { exact: true })
  const contrasena = card.getByLabel("Contraseña del certificado")
  await contrasena.fill("clave temporal")
  await card
    .getByRole("button", { name: "Solicitar borrador a Bizkaia" })
    .click()
  await expect(card).toContainText("B3_00005")
  await expect(contrasena).toHaveValue("")
})

test("el borrador de IVA recuerda el período al salir y volver al mismo ejercicio", async ({
  page,
}) => {
  const consultas: string[] = []
  await preparar(page, "titular", async (ruta) => {
    const url = new URL(ruta.request().url())
    const periodo = url.searchParams.get("periodo") ?? "1T"
    consultas.push(periodo)
    await ruta.fulfill({ json: { ...SIN_SOLICITUD, periodo } })
  })
  const selector = page.getByRole("combobox", {
    name: "Período del borrador oficial de IVA",
  })
  await expect(selector).toHaveValue("0")
  await selector.selectOption("1")
  await expect(selector).toHaveValue("1")
  await expect.poll(() => consultas.at(-1)).toBe("2T")
  await page
    .getByRole("navigation", { name: "Navegación principal" })
    .getByRole("button", { name: "Facturas y gastos" })
    .click()
  await expect(page).toHaveURL(/#\/2026\/libro$/)
  await page.goBack()
  await expect(page).toHaveURL(/#\/2026\/declaraciones\/iva$/)
  await page
    .locator("summary")
    .filter({ hasText: "Borrador oficial de IVA" })
    .click()
  await expect(selector).toHaveValue("1")
  expect(consultas.at(-1)).toBe("2T")
})
