import { expect, test, type Page } from "@playwright/test"

const configuracion = {
  huella: "fixture-ui01",
  identidad: { nif: "12345678Z", nombre: "Ana Prueba", territorio: "Bizkaia" },
  perfil: ["actividad", "iva", "irpf", "roi"].map((clave) => ({
    clave,
    valores: clave === "roi" ? { estado_roi: "desconocido" } : {},
    desde: "",
    hasta: "",
    fuente: "",
    comprobado_el: "",
    nota: "",
  })),
  campos: ["actividad", "iva", "irpf", "roi"].map((clave) => ({
    clave,
    etiqueta: clave.toUpperCase(),
    campos:
      clave === "roi"
        ? [
            {
              clave: "estado_roi",
              etiqueta: "Situación ROI",
              opciones: ["desconocido", "inscrito"],
            },
          ]
        : [],
  })),
  obligaciones: [],
  calendarios: [],
  avisos: [],
  historial: [],
  modelos: [
    {
      modelo: "349",
      nombre: "Operaciones intracomunitarias",
      periodicidades: ["mensual"],
    },
  ],
}

async function montar(page: Page) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: {
          id: "usuario-prueba",
          correo: "ana@example.test",
          nombre: "Ana",
        },
        obligado_activo: "obligado-prueba",
        obligados: [
          {
            id: "obligado-prueba",
            nif: "12345678Z",
            nombre: "Ana Prueba",
            rol: "titular",
          },
        ],
      },
    })
  )
  await page.route("**/archivo/**", (ruta) => {
    const url = new URL(ruta.request().url())
    if (url.pathname === "/archivo/datos/indice.json")
      return ruta.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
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
          estado_vigente: "estado.json",
          perfil: "perfil.json",
        },
      })
    if (url.pathname.endsWith("/fuentes.json"))
      return ruta.fulfill({ json: { fuentes: {} } })
    if (url.pathname === "/archivo/configuracion-fiscal")
      return ruta.fulfill({ json: configuracion })
    if (url.pathname === "/archivo/lroe/certificado")
      return ruta.fulfill({ json: { certificado: null } })
    if (url.pathname === "/archivo/modelos/349")
      return ruta.fulfill({
        json: {
          borrador: {
            periodo: {
              ejercicio: 2026,
              codigo: url.searchParams.get("periodo") ?? "01",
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
          huella_libro: "libro-prueba",
          huella_revision: "revision-prueba",
          clasificaciones_desfasadas: [],
          revision_roi: {
            estado: "desconocido",
            comprobado_el: "",
            fuente: "",
          },
          verificaciones_vies: {},
        },
      })
    if (url.pathname === "/archivo/expedientes")
      return ruta.fulfill({
        json: {
          criterio: "",
          criterio_decisiones: "",
          avisos: [],
          expedientes: [],
        },
      })
    if (url.pathname === "/archivo/lroe.json")
      return ruta.fulfill({
        json: {
          registros: [
            {
              id: "taller",
              tipo: "gasto",
              fecha: "2026-09-15",
              serie: "F",
              numero: "12",
              estado_lroe: "Correcto",
              origen: { fuente: "lroe-prueba", fila: 1 },
              campos_origen: {
                "Apellidos y Nombre o Razón Social Emisor": "TALLER PRUEBA",
                "Número factura": "12",
                "Base imponible 1": "100,00 €",
              },
            },
            {
              id: "papeleria",
              tipo: "gasto",
              fecha: "2026-09-10",
              serie: "F",
              numero: "13",
              estado_lroe: "Correcto",
              origen: { fuente: "lroe-prueba", fila: 2 },
              campos_origen: {
                "Apellidos y Nombre o Razón Social Emisor": "PAPELERÍA EJEMPLO",
                "Número factura": "13",
                "Base imponible 1": "50,00 €",
              },
            },
          ],
        },
      })
    return ruta.fulfill({
      status: 404,
      body: "Fuera de esta fixture de navegación",
    })
  })
}

test("el menú principal lleva directamente a configuración fiscal", async ({
  page,
}) => {
  await montar(page)
  await page.goto("/#/2026/inicio")
  const menu = page.getByRole("navigation")
  for (const nombre of [
    "Inicio",
    "Facturas y gastos",
    "Impuestos",
    "Revisiones",
    "Documentos",
    "Configuración",
  ])
    await expect(menu.getByText(nombre, { exact: true })).toBeVisible()
  for (const [nombre, pagina] of [
    ["Facturas y gastos", "libro"],
    ["Impuestos", "declaraciones"],
    ["Revisiones", "discrepancias"],
    ["Documentos", "archivo"],
  ]) {
    await menu.getByText(nombre, { exact: true }).click()
    await expect(page).toHaveURL(new RegExp(`#\\/2026\\/${pagina}$`))
    await expect(
      page.getByRole("main").getByRole("heading", { level: 1 })
    ).toContainText(nombre)
  }
  await menu.getByText("Configuración", { exact: true }).click()
  await expect(page).toHaveURL(/#\/2026\/configuracion$/)
  await expect(
    page.getByRole("main").getByText("Ana Prueba · 12345678Z")
  ).toBeVisible()
  await expect(
    page
      .getByRole("main")
      .getByRole("button", { name: "Guardar configuración" })
  ).toBeVisible()
})

test("los enlaces anteriores conservan ejercicio y elemento al abrir la ruta nueva", async ({
  page,
}) => {
  await montar(page)
  for (const [anterior, canonica] of [
    ["/#/2026/declaraciones/situacion/perfil", "/#/2026/configuracion/perfil"],
    [
      "/#/2026/declaraciones/situacion/estado%7C3T",
      "/#/2026/configuracion/antecedentes/estado%7C3T",
    ],
    [
      "/#/2026/declaraciones/documentos/documento%7C123",
      "/#/2026/archivo/declaraciones/documento%7C123",
    ],
  ]) {
    await page.goto(anterior)
    await expect(page).toHaveURL(canonica)
  }
})

test("en móvil el contenido aparece con el menú cerrado y el teclado abre configuración", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await montar(page)
  await page.goto("/#/2026/inicio")
  const titulo = page.getByRole("main").getByRole("heading", { level: 1 })
  await expect(titulo).toBeVisible()
  const posicion = await titulo.boundingBox()
  expect(posicion?.y).toBeLessThan(350)
  const menu = page.getByRole("navigation", { name: "Navegación principal" })
  const abrir = page.getByRole("button", { name: "Menú" })
  await expect(menu).toBeHidden()
  await abrir.focus()
  await page.keyboard.press("Enter")
  await expect(abrir).toHaveAttribute("aria-expanded", "true")
  await expect(menu).toBeVisible()
  await page.keyboard.press("Escape")
  await expect(menu).toBeHidden()
  await abrir.focus()
  await page.keyboard.press("Enter")
  const destino = menu.getByRole("button", { name: "Configuración" })
  await destino.focus()
  await page.keyboard.press("Enter")
  await expect(page).toHaveURL(/#\/2026\/configuracion$/)
  await expect(menu).toBeHidden()
  await expect(
    page.getByRole("main").getByRole("heading", { level: 1 })
  ).toBeVisible()
})

test("Volver restaura el ejercicio y el filtro del libro LROE", async ({
  page,
}) => {
  await montar(page)
  await page.goto("/#/2026/libro/lroe")
  const buscar = page.getByPlaceholder("Número, contraparte, concepto o estado")
  await buscar.fill("TALLER")
  await expect(page.getByText("TALLER PRUEBA")).toBeVisible()
  await expect(page.getByText("PAPELERÍA EJEMPLO")).toHaveCount(0)
  await page
    .getByRole("navigation", { name: "Navegación principal" })
    .getByText("Impuestos", { exact: true })
    .click()
  await expect(page).toHaveURL(/#\/2026\/declaraciones$/)
  await page.goBack()
  await expect(page).toHaveURL(/#\/2026\/libro\/lroe$/)
  await expect(buscar).toHaveValue("TALLER")
  await expect(page.getByText("TALLER PRUEBA")).toBeVisible()
  await expect(page.getByText("PAPELERÍA EJEMPLO")).toHaveCount(0)
})

test("Volver entre secciones recupera el período 349 y su elemento", async ({
  page,
}) => {
  await montar(page)
  await page.goto("/#/2026/declaraciones/349/349%7C2026%7C02")
  await expect(
    page.getByRole("combobox", { name: "Período del 349" })
  ).toHaveValue("02")
  await page.getByRole("tab", { name: "Expedientes" }).click()
  await expect(page).toHaveURL(/#\/2026\/declaraciones\/expedientes$/)
  await page.goBack()
  await expect(page).toHaveURL(/#\/2026\/declaraciones\/349\/349%7C2026%7C02$/)
  await expect(
    page.getByRole("combobox", { name: "Período del 349" })
  ).toHaveValue("02")
})

test("una instancia sin ejercicios permite incorporar el primer libro", async ({ page }) => {
  await montar(page)
  await page.route("**/archivo/datos/indice.json", (ruta) =>
    ruta.fulfill({ json: { ejercicios: [], conjuntos: [], limites: [] } })
  )
  await page.route("**/archivo/lroe/contrasena", (ruta) =>
    ruta.fulfill({ json: { guardada: false } })
  )
  await page.goto("/")
  await expect(page.getByRole("heading", { name: "Primer ejercicio" })).toBeVisible()
  await expect(page.getByRole("button", { name: "Subir", exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Guardar certificado" })).toBeVisible()
})
