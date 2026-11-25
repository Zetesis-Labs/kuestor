import { readFileSync } from "node:fs"
import { expect, test, type Locator, type Page } from "@playwright/test"
import type { FacturaEntrada } from "../src/lib/recibidas"
import type { LroeRecord } from "../src/lib/types"
import type { VatYear } from "../src/lib/vat"
import { toCents } from "../src/lib/importes"

type Contexto = {
  correo: string
  contrasena: string
  ejercicio: string
  factura_ejercicio: string
  numero: string
  serie: string
  lector: string
  semilla: string
  cuota_fecha: string
  cuota_clave: string
}

async function claveCertificado(campo: Locator) {
  await expect(campo).toBeVisible()
  const fichero = process.env.KUESTOR_TEST_LROE_CONTRASENA_FICHERO
  if (!fichero)
    throw new Error("Falta el fichero de clave del certificado de pruebas")
  try {
    const clave = readFileSync(fichero, "utf8").replace(/[\r\n]+$/, "")
    await campo.fill(clave)
  } catch {
    throw new Error("No se pudo introducir la clave del certificado de pruebas")
  }
}

async function entrar(page: Page, contexto: Contexto) {
  await page.goto("/")
  await page.getByRole("textbox", { name: "Correo" }).fill(contexto.correo)
  await page.getByLabel("Contraseña", { exact: true }).fill(contexto.contrasena)
  await page.getByRole("button", { name: "Entrar" }).click()
  await expect(
    page
      .getByRole("navigation")
      .getByRole("button", { name: "Libro", exact: true })
  ).toBeVisible()
}

async function libro(page: Page, seccion: string) {
  await page
    .getByRole("navigation")
    .getByRole("button", { name: "Libro", exact: true })
    .click()
  await page.getByRole("tab", { name: seccion, exact: true }).click()
}

async function sincronizar(page: Page) {
  await claveCertificado(page.getByLabel("Contraseña del certificado"))
  const recibida = page.waitForResponse(
    (respuesta) =>
      new URL(respuesta.url()).pathname === "/archivo/lroe/sincronizar" &&
      respuesta.request().method() === "POST"
  )
  await page.getByRole("button", { name: "Sincronizar LROE" }).click()
  const respuesta = await recibida
  expect(respuesta.status(), await respuesta.text()).toBe(200)
  const resultado = (await respuesta.json()) as { resumen: string[] }
  expect(resultado.resumen).toEqual(
    expect.arrayContaining([expect.stringMatching(/^Importación del/)])
  )
}

async function comprobarAjuste(page: Page, numero: string, estado: string) {
  await page.getByRole("tab", { name: "Ajustes del 2.1" }).click()
  const factura = page.getByRole("row").filter({ hasText: numero })
  await expect(
    factura.getByRole("cell", { name: "629", exact: true })
  ).toBeVisible()
  await expect(
    factura.getByRole("cell", { name: "1.000,00 €", exact: true })
  ).toBeVisible()
  await expect(
    factura.getByRole("cell", { name: "210,00 €", exact: true })
  ).toBeVisible()
  await expect(
    factura.getByRole("cell", { name: "1.210,00 €", exact: true })
  ).toBeVisible()
  await expect(
    factura.getByRole("cell", { name: estado, exact: true })
  ).toBeVisible()
}

test("el titular corrige fechas de una factura 2.1 en el sandbox oficial y conserva el resultado", async ({
  page,
  request,
}) => {
  const respuesta = await request.get("/__sandbox/contexto")
  expect(respuesta.ok()).toBeTruthy()
  const contexto = (await respuesta.json()) as Contexto
  await entrar(page, contexto)
  await page.goto(`/#/${contexto.factura_ejercicio}/libro/lroe`)

  const leerLibro = async () => {
    const respuesta = await page
      .context()
      .request.get(
        `/archivo/datos/ejercicios/${contexto.factura_ejercicio}/lroe.json`
      )
    expect(respuesta.ok()).toBeTruthy()
    return (await respuesta.json()) as { registros: LroeRecord[] }
  }
  const leerIva = async () => {
    const respuesta = await page
      .context()
      .request.get(
        `/archivo/datos/ejercicios/${contexto.factura_ejercicio}/iva.json`
      )
    expect(respuesta.ok()).toBeTruthy()
    return (await respuesta.json()) as VatYear
  }
  const original = (await leerLibro()).registros.find(
    (r) => r.numero === contexto.numero && r.serie === contexto.serie
  )
  expect(original).toBeDefined()
  expect(original?.fecha_iva).toBe(`${contexto.factura_ejercicio}-04-15`)
  const ivaAnterior = await leerIva()

  await libro(page, "LROE")
  const anotacion = page.getByRole("row").filter({ hasText: contexto.numero })
  await expect(anotacion).toContainText("1.000,00")
  await expect(anotacion).toContainText("210,00")
  await expect(anotacion).toContainText("1.210,00")

  await page.getByRole("tab", { name: "Ajustes del 2.1" }).click()
  await page.getByRole("row").filter({ hasText: contexto.numero }).click()
  await expect(
    page.getByRole("heading", { name: new RegExp(contexto.numero) })
  ).toBeVisible()
  await page.getByLabel("Concepto del IRPF").selectOption("629")
  const fechaCorregida = `${contexto.factura_ejercicio}-01-15`
  await page
    .getByLabel("Fecha de recepción", { exact: true })
    .fill(fechaCorregida)
  await page
    .getByLabel("Fecha de operación", { exact: true })
    .fill(fechaCorregida)
  await expect(
    page.getByText(
      `Período del IVA: 2T ${contexto.factura_ejercicio} → 1T ${contexto.factura_ejercicio}`
    )
  ).toBeVisible()
  await page
    .getByLabel("Motivo del ajuste", { exact: true })
    .fill(
      "Caso sintético: recepción y operación acreditadas el 15 de enero; abril era la fecha de registro."
    )
  await page.getByRole("button", { name: "Guardar ajuste" }).click()
  await page.getByRole("button", { name: "Close" }).first().click()
  await page.reload()
  await page.getByRole("row").filter({ hasText: contexto.numero }).click()
  await expect(
    page.getByLabel("Fecha de recepción", { exact: true })
  ).toHaveValue(fechaCorregida)
  await expect(
    page.getByLabel("Fecha de operación", { exact: true })
  ).toHaveValue(fechaCorregida)
  await page.getByRole("button", { name: "Close" }).first().click()
  await expect(
    page.getByRole("row").filter({ hasText: contexto.numero })
  ).toContainText("Pendiente")

  const nombre = `ajuste-${contexto.numero.toLowerCase()}`
  await page
    .getByRole("textbox", { name: "Nombre del expediente" })
    .fill(nombre)
  await page
    .getByRole("button", { name: /Preparar expediente con 1 ajuste/ })
    .click()
  await expect(page.getByText(/Preparadas la semilla/)).toBeVisible()
  await page.getByRole("button", { name: "Ir a Envíos al LROE" }).click()

  const modificacion = page
    .getByRole("row")
    .filter({ has: page.getByText(nombre, { exact: true }) })
  await expect(modificacion).toContainText("2.1")
  await modificacion.getByRole("button", { name: "Probar en pruebas" }).click()
  const dialogo = page.getByRole("dialog", { name: "Probar en pruebas" })
  await claveCertificado(dialogo.getByLabel("Contraseña del certificado"))
  await dialogo.getByRole("button", { name: "Probar en pruebas" }).click()
  await expect(dialogo.getByText(/Correcto/).first()).toBeVisible()
  await expect(dialogo.getByText(/verificado/i)).toBeVisible()
  await dialogo.getByRole("button", { name: "Cerrar" }).click()
  await expect(modificacion).toContainText("Correcto")

  await sincronizar(page)
  await comprobarAjuste(page, contexto.numero, "Aplicado")
  const registros = (await leerLibro()).registros.filter(
    (r) => r.numero === contexto.numero && r.serie === contexto.serie
  )
  expect(registros).toHaveLength(1)
  const corregida = registros[0]
  expect(corregida.estado_lroe).toBe("Correcto")
  expect(corregida.fecha).toBe(original?.fecha)
  expect(corregida.fecha_iva ?? corregida.fecha).toBe(fechaCorregida)
  expect(corregida.campos_origen).toEqual({
    ...original?.campos_origen,
    "Fecha operación": `15/01/${contexto.factura_ejercicio}`,
    "Fecha recepción": `15/01/${contexto.factura_ejercicio}`,
    "Concepto 1": expect.stringMatching(/^629 - /),
  })
  const ivaCorregido = await leerIva()
  expect(ivaCorregido.anual.lroe).toEqual(ivaAnterior.anual.lroe)
  for (const [periodo, diferencia] of [
    ["1T", 21000],
    ["2T", -21000],
  ] as const) {
    const antes = ivaAnterior.trimestres.find((t) => t.trimestre === periodo)
    const despues = ivaCorregido.trimestres.find((t) => t.trimestre === periodo)
    expect(antes).toBeDefined()
    expect(despues).toBeDefined()
    expect(
      toCents(despues!.importes.iva_deducible.lroe) -
        toCents(antes!.importes.iva_deducible.lroe)
    ).toBe(diferencia)
    const incluidos =
      despues!.simulacion_303.casillas.find((c) => c.casilla === "24")
        ?.registros ?? []
    expect(incluidos.includes(corregida.id)).toBe(periodo === "1T")
  }

  expect((await request.post("/__sandbox/reiniciar")).ok()).toBeTruthy()
  await page.reload()
  await libro(page, "Envíos al LROE")
  const persistido = page
    .getByRole("row")
    .filter({ has: page.getByText(nombre, { exact: true }) })
  await expect(persistido).toContainText("Correcto")
  await persistido.click()
  await expect(page.getByText(contexto.numero).last()).toBeVisible()
  await comprobarAjuste(page, contexto.numero, "Aplicado")
  const persistida = (await leerLibro()).registros.find(
    (r) => r.numero === contexto.numero
  )
  expect(persistida?.fecha_iva ?? persistida?.fecha).toBe(fechaCorregida)
})

test("el titular ensaya una cuota 2.2 libre y la consulta en el libro del sandbox", async ({
  page,
  request,
}) => {
  const respuesta = await request.get("/__sandbox/contexto")
  expect(respuesta.ok()).toBeTruthy()
  const contexto = (await respuesta.json()) as Contexto
  await entrar(page, contexto)
  await libro(page, "Envíos al LROE")
  await expect(
    page.getByRole("button", {
      name: /1 de 1 anotaciones esperadas sin cuadrar/,
    })
  ).toBeVisible()

  const nombre = `cuota-${contexto.cuota_fecha}`
  await page
    .getByRole("textbox", { name: "Nombre del expediente" })
    .fill(nombre)
  await page.getByRole("button", { name: "Preparar", exact: true }).click()
  await expect(page.getByText(/Expediente preparado en/)).toBeVisible()
  const expediente = page
    .getByRole("row")
    .filter({ has: page.getByText(nombre, { exact: true }) })
  await expect(expediente).toContainText("2.2")
  await expediente.getByRole("button", { name: "Probar en pruebas" }).click()
  const dialogo = page.getByRole("dialog", { name: "Probar en pruebas" })
  await claveCertificado(dialogo.getByLabel("Contraseña del certificado"))
  await dialogo.getByRole("button", { name: "Probar en pruebas" }).click()
  await expect(dialogo.getByText(/Correcto/).first()).toBeVisible()
  await dialogo.getByRole("button", { name: "Cerrar" }).click()
  await expect(expediente).toContainText("Correcto")

  await sincronizar(page)
  await page.getByRole("tab", { name: "LROE", exact: true }).click()
  const [anio, mes, dia] = contexto.cuota_fecha.split("-")
  const fechaVisible = `${dia}/${mes}/${anio}`
  const cuota = page
    .getByRole("row")
    .filter({
      has: page.getByRole("cell", { name: fechaVisible, exact: true }),
    })
    .filter({ hasText: "64201" })
  await expect(cuota).toContainText("371,51 €")
  await expect(
    cuota.getByRole("cell", { name: "Correcto", exact: true })
  ).toBeVisible()

  const libroRespuesta = await page
    .context()
    .request.get(`/archivo/datos/ejercicios/${anio}/lroe.json`)
  expect(libroRespuesta.ok()).toBeTruthy()
  const libroFiscal = (await libroRespuesta.json()) as {
    registros: {
      fecha: string
      estado_lroe: string
      campos_origen: Record<string, string>
    }[]
  }
  const registro = libroFiscal.registros.find(
    (fila) =>
      fila.fecha === contexto.cuota_fecha &&
      fila.campos_origen["Actividad 1"] === "164500" &&
      fila.campos_origen["Concepto 1"]?.startsWith("64201 - ") &&
      fila.campos_origen["Línea 1"] === "1"
  )
  expect(registro).toBeDefined()
  expect(registro?.campos_origen["Importe gasto IRPF 1"]).toBe("371,51 €")
  expect(registro?.estado_lroe).toBe("Correcto")
  expect(contexto.cuota_clave).toBe(
    `2.2|${contexto.cuota_fecha}|164500|64201|1`
  )
})

test("un lector no puede ensayar un expediente desde el panel", async ({
  page,
  request,
}) => {
  const respuesta = await request.get("/__sandbox/contexto")
  expect(respuesta.ok()).toBeTruthy()
  const contexto = (await respuesta.json()) as Contexto
  await entrar(page, { ...contexto, correo: contexto.lector })
  await libro(page, "Envíos al LROE")

  const expediente = page
    .getByRole("row")
    .filter({ has: page.getByText(contexto.semilla, { exact: true }) })
  await expect(expediente).toContainText("2.1")
  await expediente.getByRole("button", { name: "Probar en pruebas" }).click()
  const dialogo = page.getByRole("dialog", { name: "Probar en pruebas" })
  await dialogo.getByLabel("Contraseña del certificado").fill("clave-invalida")
  await dialogo.getByRole("button", { name: "Probar en pruebas" }).click()
  await expect(
    dialogo.getByText("El rol de lectura no puede modificar el archivo")
  ).toBeVisible()
})

function pdfRecibida(numero: string, serie: string, fecha: string) {
  const lineas = [
    "FACTURA DE PRUEBA - KA-01716 adaptado",
    "LAPIZARROS SL - A48766695",
    `${serie} / ${numero} / ${fecha}`,
    "Material de oficina",
    "Base: 1000.00 EUR / IVA 21%: 210.00 EUR / Total: 1210.00 EUR",
  ]
  const texto = `BT /F1 11 Tf 40 780 Td ${lineas.map((linea, i) => `${i ? "0 -22 Td " : ""}(${linea}) Tj`).join(" ")} ET`
  const objetos = [
    "<< /Type /Catalog /Pages 2 0 R >>",
    "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
    "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
    "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
    `<< /Length ${Buffer.byteLength(texto)} >>\nstream\n${texto}\nendstream`,
  ]
  let pdf = "%PDF-1.4\n"
  const offsets = [0]
  for (const [i, objeto] of objetos.entries()) {
    offsets.push(Buffer.byteLength(pdf))
    pdf += `${i + 1} 0 obj\n${objeto}\nendobj\n`
  }
  const xref = Buffer.byteLength(pdf)
  pdf += `xref\n0 6\n0000000000 65535 f \n${offsets
    .slice(1)
    .map((offset) => `${String(offset).padStart(10, "0")} 00000 n \n`)
    .join("")}trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`
  return Buffer.from(pdf)
}

test("el titular incorpora un PDF recibido, retoma su revisión y verifica el alta en el sandbox oficial", async ({
  page,
  request,
}) => {
  page.setDefaultTimeout(15_000)
  const respuesta = await request.get("/__sandbox/contexto")
  expect(respuesta.ok()).toBeTruthy()
  const contexto = (await respuesta.json()) as Contexto
  const numero = contexto.numero.replace("OFICINA", "ENTRADA")
  const fecha = new Date().toISOString().slice(0, 10)
  const pdf = pdfRecibida(numero, contexto.serie, fecha)
  await entrar(page, contexto)
  await libro(page, "Facturas recibidas")
  await page
    .getByLabel("PDF de factura recibida", { exact: true })
    .setInputFiles({
      name: "material.pdf",
      mimeType: "application/pdf",
      buffer: pdf,
    })
  await page.getByRole("button", { name: "Subir PDF", exact: true }).click()
  await expect(page.getByText(/PDF conservado como original/)).toBeVisible()
  await page
    .getByLabel("Proveedor o emisor", { exact: true })
    .fill("LAPIZARROS SL")
  await page.getByLabel("Número", { exact: true }).fill(numero)
  await page
    .getByRole("button", { name: "Guardar borrador", exact: true })
    .click()
  await expect(page.getByText(/Borrador guardado/)).toBeVisible()
  await page.reload()
  await page.getByRole("button").filter({ hasText: numero }).click()
  await expect(
    page.getByLabel("Proveedor o emisor", { exact: true })
  ).toHaveValue("LAPIZARROS SL")
  await page.getByLabel("NIF español", { exact: true }).fill("A48766695")
  await page.getByLabel("Serie", { exact: true }).fill(contexto.serie)
  await page.getByLabel("Fecha de expedición", { exact: true }).fill(fecha)
  await page.getByLabel("Fecha de recepción", { exact: true }).fill(fecha)
  await page.getByLabel("Tipo de factura", { exact: true }).selectOption("F1")
  await page
    .getByLabel("Clave de régimen de IVA", { exact: true })
    .selectOption("01")
  await page
    .getByLabel("Importe total de la factura (€)", { exact: true })
    .fill("1.210,00")
  await page
    .getByLabel("Descripción de la operación", { exact: true })
    .fill("Material de oficina, caso KA-01716 adaptado")
  await page.getByLabel("Epígrafe de actividad", { exact: true }).fill("164500")
  await page
    .getByLabel("Bien afecto o de inversión", { exact: true })
    .selectOption("N")
  await page
    .getByLabel("Concepto del IRPF", { exact: true })
    .selectOption("602")
  await page
    .getByLabel("Inversión del sujeto pasivo", { exact: true })
    .selectOption("N")
  await page.getByLabel("Base imponible (€)", { exact: true }).fill("1.000,00")
  await page.getByLabel("Tipo de IVA (%)", { exact: true }).fill("21")
  await page.getByLabel("IVA soportado (€)", { exact: true }).fill("210,00")
  await page.getByLabel("IVA deducible (€)", { exact: true }).fill("210,00")
  await page
    .getByLabel("Gasto en el IRPF (€)", { exact: true })
    .fill("1.000,00")
  await expect(
    page.getByRole("button", { name: "Preparar alta en el LROE", exact: true })
  ).toBeDisabled()
  await page
    .getByRole("button", { name: "Guardar borrador", exact: true })
    .click()
  await expect(page.getByText(/Borrador guardado/)).toBeVisible()
  await page
    .getByLabel(
      "He revisado el PDF, los datos y el tratamiento fiscal de esta factura.",
      { exact: true }
    )
    .check()
  const preparadaRespuesta = page.waitForResponse(
    (r) =>
      new URL(r.url()).pathname === "/archivo/lroe/recibidas" &&
      r.request().method() === "POST"
  )
  await page
    .getByRole("button", { name: "Preparar alta en el LROE", exact: true })
    .click()
  const preparadaHTTP = await preparadaRespuesta
  expect(preparadaHTTP.status(), await preparadaHTTP.text()).toBe(200)
  const preparada = (await preparadaHTTP.json()) as FacturaEntrada
  const nombre = `recibida-${preparada.sha256.slice(0, 12)}`
  await page
    .getByRole("button", { name: "Ver expediente de envío", exact: true })
    .click()
  const expediente = page
    .getByRole("row")
    .filter({ has: page.getByText(nombre, { exact: true }) })
  await expect(expediente).toContainText("2.1")
  await expediente.click()
  await expect(
    page.getByRole("link", {
      name: "Abrir PDF de la factura recibida",
      exact: true,
    })
  ).toHaveAttribute("href", `/archivo/${preparada.ruta}`)
  await expediente
    .getByRole("button", { name: "Probar en pruebas", exact: true })
    .click()
  const dialogo = page.getByRole("dialog", { name: "Probar en pruebas" })
  await claveCertificado(dialogo.getByLabel("Contraseña del certificado"))
  await dialogo
    .getByRole("button", { name: "Probar en pruebas", exact: true })
    .click()
  await expect(dialogo.getByText(/Correcto/).first()).toBeVisible()
  await expect(dialogo.getByText(/verificado/i)).toBeVisible()
  await dialogo.getByRole("button", { name: "Cerrar", exact: true }).click()
  await sincronizar(page)
  expect((await request.post("/__sandbox/reiniciar")).ok()).toBeTruthy()
  await page.reload()
  await libro(page, "Facturas recibidas")
  await page.getByRole("button").filter({ hasText: numero }).click()
  await expect(
    page.getByLabel("IVA deducible (€)", { exact: true })
  ).toHaveValue("210.00")
  const descargado = await page
    .context()
    .request.get(`/archivo/${preparada.ruta}`)
  expect(descargado.ok()).toBeTruthy()
  expect(await descargado.body()).toEqual(pdf)
  const libroHTTP = await page
    .context()
    .request.get(`/archivo/datos/ejercicios/${contexto.ejercicio}/lroe.json`)
  expect(libroHTTP.ok()).toBeTruthy()
  const datos = (await libroHTTP.json()) as {
    registros: {
      campos_origen: Record<string, string>
      documentos_originales: { fuente: string }[]
    }[]
  }
  const registros = datos.registros.filter(
    (r) => r.campos_origen["Número factura"] === numero
  )
  expect(registros).toHaveLength(1)
  expect(registros[0].campos_origen["Base imponible 1"]).toBe("1.000,00 €")
  const fuentesHTTP = await page
    .context()
    .request.get("/archivo/datos/fuentes.json")
  expect(fuentesHTTP.ok()).toBeTruthy()
  const fuentes = (await fuentesHTTP.json()) as {
    fuentes: Record<string, { ruta: string }>
  }
  expect(
    registros[0].documentos_originales.some(
      (enlace) => fuentes.fuentes[enlace.fuente]?.ruta === preparada.ruta
    )
  ).toBeTruthy()
})
