import { expect, test, type Page } from "@playwright/test"

const inicial = {
  huella: "version-1",
  identidad: { nif: "12345678Z", nombre: "Ana Prueba", territorio: "Bizkaia" },
  perfil: [
    {
      clave: "roi",
      valores: { estado_roi: "desconocido" },
      desde: "",
      hasta: "",
      fuente: "",
      comprobado_el: "",
      nota: "",
    },
  ],
  campos: [
    {
      clave: "roi",
      etiqueta: "ROI",
      campos: [
        {
          clave: "estado_roi",
          etiqueta: "Estado ROI",
          opciones: ["desconocido", "inscrito"],
        },
      ],
    },
  ],
  obligaciones: [],
  calendarios: [],
  avisos: [],
  historial: [],
  modelos: [
    {
      modelo: "349",
      nombre: "Operaciones intracomunitarias",
      periodicidades: ["mensual", "bimestre_truncado"],
    },
  ],
}

async function preparar(
  page: Page,
  rol: string,
  guardar: (cuerpo: Record<string, unknown>) => {
    status: number
    json?: unknown
    body?: string
  }
) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "u", correo: "prueba@example.test", nombre: "Ana" },
        obligado_activo: "o",
        obligados: [{ id: "o", nif: "12345678Z", nombre: "Ana Prueba", rol }],
      },
    })
  )
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json")
      return ruta.fulfill({
        json: {
          importaciones: { informe: "" },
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
          estado_vigente: "estado.json",
          perfil: "perfil.json",
        },
      })
    if (path.endsWith("/fuentes.json"))
      return ruta.fulfill({ json: { fuentes: {} } })
    if (path === "/archivo/configuracion-fiscal") {
      if (ruta.request().method() === "POST") {
        const resultado = guardar(ruta.request().postDataJSON())
        return ruta.fulfill(resultado)
      }
      return ruta.fulfill({ json: inicial })
    }
    return ruta.fulfill({ status: 404, body: "No disponible en la prueba" })
  })
}

test("el titular guarda un tramo 349 y conserva la fuente del perfil", async ({
  page,
}) => {
  let enviado: Record<string, unknown> | null = null
  await preparar(page, "titular", (cuerpo) => {
    enviado = cuerpo
    return {
      status: 200,
      json: {
        ...inicial,
        ...cuerpo,
        huella: "version-2",
        historial: [
          {
            id: "h1",
            momento: "2026-10-25",
            actor: "Ana",
            motivo: "Alta censal",
          },
        ],
      },
    }
  })
  await page.goto("/#/2026/configuracion/perfil")
  await expect(
    page.getByRole("button", { name: "Guardar configuración" })
  ).toBeDisabled()
  await page
    .getByRole("combobox", { name: "Estado ROI" })
    .selectOption("inscrito")
  await page.getByLabel(/^Desde/).fill("2026-01-01")
  await page.getByLabel(/^Fuente/).fill("Alta censal")
  await page.getByLabel("Comprobado el").fill("2026-10-25")
  await page.getByRole("tab", { name: "Obligaciones" }).click()
  await page.getByRole("button", { name: "Añadir tramo" }).click()
  await page
    .getByRole("combobox", { name: "Modelo de obligación 1" })
    .selectOption("349")
  await page
    .getByRole("combobox", { name: "Periodicidad de obligación 1" })
    .selectOption("bimestre_truncado")
  await page.getByLabel("Primer período").fill("2026-02")
  await page.getByLabel("Último período").fill("2026-02")
  await page.getByLabel(/^Fuente/).fill("Alta censal")
  await page.getByLabel("Motivo del cambio").fill("Alta censal")
  await page.getByRole("button", { name: "Guardar configuración" }).click()
  await expect(
    page.getByText("Configuración guardada.", { exact: false })
  ).toBeVisible()
  expect(enviado).toMatchObject({
    huella: "version-1",
    motivo: "Alta censal",
    obligaciones: [
      {
        modelo: "349",
        periodicidad: "bimestre_truncado",
        primer_periodo: "2026-02",
        ultimo_periodo: "2026-02",
      },
    ],
  })
  expect(Object.keys(enviado ?? {}).sort()).toEqual([
    "calendarios",
    "huella",
    "motivo",
    "obligaciones",
    "perfil",
  ])
  await expect(
    page.getByRole("button", { name: "Guardar configuración" })
  ).toBeDisabled()
})

test("un conflicto 409 conserva el borrador y un lector no puede editar", async ({
  page,
}) => {
  await preparar(page, "titular", () => ({
    status: 409,
    body: "Versión anterior",
  }))
  await page.goto("/#/2026/configuracion/perfil")
  await page
    .getByRole("combobox", { name: "Estado ROI" })
    .selectOption("inscrito")
  await page.getByLabel(/^Desde/).fill("2026-01-01")
  await page.getByLabel(/^Fuente/).fill("Alta censal")
  await page.getByLabel("Comprobado el").fill("2026-10-25")
  await page.getByLabel("Motivo del cambio").fill("Alta censal")
  await page.getByRole("button", { name: "Guardar configuración" }).click()
  await expect(page.getByRole("alert")).toContainText("Tu borrador sigue aquí")
  await expect(page.getByRole("combobox", { name: "Estado ROI" })).toHaveValue(
    "inscrito"
  )

  await page.unrouteAll()
  await preparar(page, "lector", () => {
    throw new Error("El lector no debe guardar")
  })
  await page.reload()
  await expect(
    page.getByRole("combobox", { name: "Estado ROI" })
  ).toBeDisabled()
  await expect(
    page.getByRole("button", { name: "Guardar configuración" })
  ).toHaveCount(0)
})

test("el calendario acepta fechas en líneas y un plazo especial con fuente", async ({
  page,
}) => {
  let enviado: Record<string, unknown> | null = null
  await preparar(page, "titular", (cuerpo) => {
    enviado = cuerpo
    return { status: 200, json: { ...inicial, ...cuerpo, huella: "version-2" } }
  })
  await page.goto("/#/2026/configuracion/perfil")
  await page.getByRole("tab", { name: "Calendarios" }).click()
  await page.getByRole("button", { name: "Añadir año de vencimiento" }).click()
  await page.getByLabel("Ejercicio de vencimiento").fill("2027")
  await page
    .getByLabel("Fuente del calendario")
    .fill("Calendario foral publicado")
  await page
    .getByLabel("Días inhábiles · una fecha por línea")
    .fill("2027-01-01\n2027-01-06")
  await page.getByLabel("Confirmado por el titular").check()
  await page.getByRole("button", { name: "Añadir plazo especial" }).click()
  await page.getByLabel(/^Modelo/).fill("349")
  await page.getByLabel("Ejercicio declarado").fill("2026")
  await page.getByLabel(/^Período/).fill("12")
  await page.getByLabel("Inicio del plazo").fill("2027-01-01")
  await page.getByLabel("Fin del plazo").fill("2027-01-30")
  await page.getByLabel("Fuente del plazo").fill("Resolución publicada")
  await page.getByLabel("Confirmado por el titular").last().check()
  await page.getByLabel("Motivo del cambio").fill("Calendario de 2027")
  await page.getByRole("button", { name: "Guardar configuración" }).click()
  await expect(
    page.getByText("Configuración guardada.", { exact: false })
  ).toBeVisible()
  expect(enviado).toMatchObject({
    calendarios: [
      {
        ejercicio: 2027,
        dias_inhabiles: ["2027-01-01", "2027-01-06"],
        confirmado: true,
        plazos_especiales: [
          {
            modelo: "349",
            ejercicio_declaracion: 2026,
            periodo: "12",
            plazo_inicio: "2027-01-01",
            plazo_fin: "2027-01-30",
            fuente: "Resolución publicada",
            confirmado: true,
          },
        ],
      },
    ],
  })
})

test("la ficha 349 abre el código 02 como bimestre truncado desde calendario", async ({
  page,
}) => {
  await preparar(page, "titular", () => {
    throw new Error("No se guarda configuración")
  })
  const consultas: string[] = []
  let bimestreGuardado = true
  await page.route("**/archivo/modelos/349?*", (ruta) => {
    const url = new URL(ruta.request().url())
    const codigo = url.searchParams.get("periodo") ?? ""
    consultas.push(codigo)
    return ruta.fulfill({
      json: {
        borrador: {
          periodo: {
            ejercicio: 2026,
            codigo,
            bimestre_truncado: bimestreGuardado && codigo === "02",
          },
          candidatos: [],
          posibles: [],
          operaciones: [],
          total_centimos: 0,
          bloqueado: true,
          avisos: [],
        },
        clasificaciones: {},
        declarante: {
          nif: "12345678Z",
          nombre: "Ana Prueba",
          telefono: "",
          contacto: "",
        },
        huella_libro: "libro",
        huella_revision: "revision",
        clasificaciones_desfasadas: [],
        revision_roi: { estado: "desconocido", comprobado_el: "", fuente: "" },
        perfil_roi: { estado: "desconocido", comprobado_el: "", fuente: "" },
        verificaciones_vies: {},
      },
    })
  })
  await page.goto("/#/2026/declaraciones/349/349%7C2026%7C02")
  await expect(
    page.getByRole("combobox", { name: "Período del 349" })
  ).toHaveValue("02")
  await expect(page.getByLabel(/Declaración del bimestre/)).toBeChecked()
  await expect(
    page.getByRole("button", { name: "Guardar y recalcular" })
  ).toBeDisabled()
  expect(consultas).toEqual(["02"])

  await page.evaluate(() => {
    window.location.hash = "#/2026/declaraciones/349/349%7C2026%7C05"
  })
  await expect(
    page.getByRole("combobox", { name: "Período del 349" })
  ).toHaveValue("05")
  await expect.poll(() => consultas).toEqual(["02", "05"])

  bimestreGuardado = false
  await page.goto("/#/2026/declaraciones/349/349%7C2026%7C02")
  await expect(page.getByLabel(/Declaración del bimestre/)).not.toBeChecked()
  await expect(
    page.getByRole("button", { name: "Guardar y recalcular" })
  ).toBeDisabled()
  expect(consultas).toEqual(["02", "05", "02"])
})
