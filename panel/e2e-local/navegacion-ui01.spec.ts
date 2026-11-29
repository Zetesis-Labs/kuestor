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

async function sinEjercicios(page: Page) {
  await montar(page)
  await page.route("**/archivo/datos/indice.json", (ruta) =>
    ruta.fulfill({ json: { ejercicios: [], conjuntos: [], limites: [] } })
  )
}

async function elegirFicheros(page: Page, boton: string, nombres: string[]) {
  const [selector] = await Promise.all([
    page.waitForEvent("filechooser"),
    page.getByRole("button", { name: boton }).click(),
  ])
  await selector.setFiles(
    nombres.map((name) => ({
      name,
      mimeType: "application/octet-stream",
      buffer: Buffer.from("contenido de prueba"),
    }))
  )
}

test("una instancia sin ejercicios trae el primer libro con las exportaciones de la sede", async ({
  page,
}) => {
  await sinEjercicios(page)
  await page.route("**/archivo/lroe/contrasena", (ruta) =>
    ruta.fulfill({ json: { guardada: false } })
  )
  const subidas: { destino: string; nombre: string }[] = []
  await page.route("**/ficheros/subir", (ruta) => {
    const cuerpo = ruta.request().postDataBuffer()?.toString("utf8") ?? ""
    const nombre = /filename="([^"]+)"/.exec(cuerpo)?.[1] ?? ""
    const destino = /name="destino"\r\n\r\n([^\r]*)/.exec(cuerpo)?.[1] ?? ""
    subidas.push({ destino, nombre })
    return ruta.fulfill({
      json: {
        ruta: `${destino}${nombre}`,
        clase: "original",
        bytes: 19,
        sha256: "0".repeat(64),
      },
    })
  })
  let importaciones = 0
  await page.route("**/archivo/importar", (ruta) => {
    importaciones += 1
    return ruta.fulfill({ json: { resumen: ["Sin cambios en el libro."] } })
  })
  await page.goto("/")
  await expect(
    page.getByRole("heading", { name: "Primer ejercicio" })
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Conectar y traer el libro" })
  ).toBeVisible()

  await elegirFicheros(page, "Elegir las exportaciones…", [
    "libro de gastos.csv",
  ])
  await expect(
    page.getByText("No conserva el nombre que le da la sede")
  ).toBeVisible()
  await page.getByRole("button", { name: "Subir e importar" }).click()
  await expect(page.getByRole("alert")).toContainText(
    "«libro de gastos.csv» no conserva el nombre que le da la sede"
  )
  expect(subidas).toEqual([])

  await elegirFicheros(page, "Elegir las exportaciones…", [
    "2026 10 12 Gastos y facturas recibidas.csv",
    "2026 10 12 Bienes.csv",
  ])
  await expect(
    page.getByText("Gastos y facturas recibidas, exportada el 12/10/2026")
  ).toBeVisible()
  await page.getByRole("button", { name: "Subir e importar" }).click()
  await expect(page.getByText("Sin cambios en el libro.")).toBeVisible()
  expect(subidas).toEqual([
    {
      destino: "originales/lroe/",
      nombre: "2026 10 12 Gastos y facturas recibidas.csv",
    },
    { destino: "originales/lroe/", nombre: "2026 10 12 Bienes.csv" },
  ])
  expect(importaciones).toBe(1)
})

test("una instancia sin ejercicios trae el primer libro con el certificado", async ({
  page,
}) => {
  await sinEjercicios(page)
  const llamadas: string[] = []
  let guardada = false
  await page.route("**/archivo/lroe/certificado", (ruta) => {
    if (ruta.request().method() === "GET")
      return ruta.fulfill({ json: { certificado: null } })
    llamadas.push("certificado")
    return ruta.fulfill({
      json: {
        certificado: {
          obligado: {
            nif: "12345678Z",
            nombre: "Ana",
            apellido1: "Prueba",
            apellido2: "",
          },
          sujeto: "Prueba Ana - NIF 12345678Z",
          emisor: "Autoridad de prueba",
          caduca: "2029-01-31",
        },
      },
    })
  })
  await page.route("**/archivo/lroe/contrasena", (ruta) => {
    if (ruta.request().method() === "POST") {
      llamadas.push("contrasena")
      guardada = true
    }
    return ruta.fulfill({ json: { guardada } })
  })
  let consulta: unknown = null
  await page.route("**/archivo/lroe/sincronizar", (ruta) => {
    llamadas.push("sincronizar")
    consulta = ruta.request().postDataJSON()
    return ruta.fulfill({
      json: { resumen: ["LROE 2026: sin anotaciones todavía."] },
    })
  })
  await page.goto("/")
  const conectar = page.getByRole("button", {
    name: "Conectar y traer el libro",
  })
  await conectar.click()
  await expect(page.getByRole("alert")).toHaveText(
    "Elige el certificado (.p12 o .pfx)."
  )

  await elegirFicheros(page, "Elegir el certificado…", ["firma.p12"])
  await expect(page.getByText("firma.p12")).toBeVisible()
  await page.getByLabel("Contraseña del certificado").fill("clave de prueba")
  await page
    .getByRole("checkbox", { name: /Guardar la contraseña cifrada/ })
    .check()
  const actual = new Date().getFullYear()
  await expect(
    page.getByRole("combobox", { name: "Traer el libro desde" })
  ).toHaveText(String(actual - 4))
  await page.getByRole("combobox", { name: "Traer el libro desde" }).click()
  await page.getByRole("option", { name: String(actual - 2) }).click()
  await conectar.click()
  await expect(
    page.getByText("LROE 2026: sin anotaciones todavía.")
  ).toBeVisible()
  expect(llamadas).toEqual(["certificado", "contrasena", "sincronizar"])
  expect(consulta).toEqual({ contrasena: "clave de prueba", desde: actual - 2 })
  await expect(page.getByText("Prueba Ana - NIF 12345678Z")).toBeVisible()
  await expect(
    page.getByText("La contraseña está guardada cifrada en Kuestor.")
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Traer el libro" })
  ).toBeVisible()
})

test("volver al certificado guardado no envía la contraseña tecleada para el nuevo", async ({
  page,
}) => {
  await sinEjercicios(page)
  await page.route("**/archivo/lroe/certificado", (ruta) =>
    ruta.fulfill({
      json: {
        certificado: {
          obligado: {
            nif: "12345678Z",
            nombre: "Ana",
            apellido1: "Prueba",
            apellido2: "",
          },
          sujeto: "Prueba Ana - NIF 12345678Z",
          emisor: "Autoridad de prueba",
          caduca: "2029-01-31",
        },
      },
    })
  )
  const guardados: unknown[] = []
  await page.route("**/archivo/lroe/contrasena", (ruta) => {
    if (ruta.request().method() === "POST")
      guardados.push(ruta.request().postDataJSON())
    return ruta.fulfill({ json: { guardada: true } })
  })
  let consulta: unknown = null
  await page.route("**/archivo/lroe/sincronizar", (ruta) => {
    consulta = ruta.request().postDataJSON()
    return ruta.fulfill({
      json: { resumen: ["LROE 2026: sin anotaciones todavía."] },
    })
  })
  await page.goto("/")
  await page.getByRole("button", { name: "Cambiar certificado" }).click()
  await page.getByLabel("Contraseña del certificado").fill("la del nuevo")
  await page
    .getByRole("checkbox", { name: /Guardar la contraseña cifrada/ })
    .check()
  await page
    .getByRole("button", { name: "Seguir con el certificado guardado" })
    .click()
  await page.getByRole("button", { name: "Traer el libro" }).click()
  await expect(
    page.getByText("LROE 2026: sin anotaciones todavía.")
  ).toBeVisible()
  expect(guardados).toEqual([])
  expect(consulta).toEqual({
    contrasena: "",
    desde: new Date().getFullYear() - 4,
  })
})

test("si no se puede comprobar el certificado guardado no ofrece subir otro", async ({
  page,
}) => {
  await sinEjercicios(page)
  let falla = true
  await page.route("**/archivo/lroe/contrasena", (ruta) =>
    falla
      ? ruta.fulfill({ status: 500, body: "base caída" })
      : ruta.fulfill({ json: { guardada: false } })
  )
  await page.goto("/")
  await expect(page.getByRole("alert")).toContainText(
    "No se ha podido comprobar si ya hay un certificado guardado: base caída"
  )
  await expect(
    page.getByRole("button", { name: "Elegir el certificado…" })
  ).toHaveCount(0)
  falla = false
  await page.getByRole("button", { name: "Reintentar" }).click()
  await expect(
    page.getByRole("button", { name: "Elegir el certificado…" })
  ).toBeVisible()
})

test("lo traído sigue a la vista aunque la recarga no traiga ejercicios", async ({
  page,
}) => {
  await sinEjercicios(page)
  await page.route("**/archivo/lroe/contrasena", (ruta) =>
    ruta.fulfill({ json: { guardada: false } })
  )
  let indices = 0
  await page.route("**/archivo/datos/indice.json", (ruta) => {
    indices += 1
    return ruta.fulfill({
      json: { ejercicios: [], conjuntos: [], limites: [] },
    })
  })
  await page.route("**/ficheros/subir", (ruta) =>
    ruta.fulfill({
      json: {
        ruta: "originales/lroe/x.csv",
        clase: "original",
        bytes: 1,
        sha256: "0".repeat(64),
      },
    })
  )
  await page.route("**/archivo/importar", (ruta) =>
    ruta.fulfill({
      json: {
        resumen: ["Importación del 2026-11-29 registrada: 0 anotaciones."],
      },
    })
  )
  await page.goto("/")
  await elegirFicheros(page, "Elegir las exportaciones…", [
    "2026 10 12 Bienes.csv",
  ])
  await page.getByRole("button", { name: "Subir e importar" }).click()
  await expect(
    page.getByText("Importación del 2026-11-29 registrada: 0 anotaciones.")
  ).toBeVisible()
  expect(indices).toBe(2)
  await expect(
    page.getByRole("heading", { name: "Primer ejercicio" })
  ).toBeVisible()
})

test("tras un fallo a mitad, lo ya subido sigue en la lista y no se repite", async ({
  page,
}) => {
  await sinEjercicios(page)
  await page.route("**/archivo/lroe/contrasena", (ruta) =>
    ruta.fulfill({ json: { guardada: false } })
  )
  const subidas: string[] = []
  let fallaBienes = true
  await page.route("**/ficheros/subir", (ruta) => {
    const cuerpo = ruta.request().postDataBuffer()?.toString("utf8") ?? ""
    const nombre = /filename="([^"]+)"/.exec(cuerpo)?.[1] ?? ""
    subidas.push(nombre)
    if (nombre.includes("Bienes") && fallaBienes) {
      fallaBienes = false
      return ruta.fulfill({ status: 500, body: "almacén lleno" })
    }
    return ruta.fulfill({
      json: {
        ruta: `originales/lroe/${nombre}`,
        clase: "original",
        bytes: 1,
        sha256: "0".repeat(64),
      },
    })
  })
  let importaciones = 0
  await page.route("**/archivo/importar", (ruta) => {
    importaciones += 1
    return ruta.fulfill({ json: { resumen: ["Sin cambios en el libro."] } })
  })
  await page.goto("/")
  await elegirFicheros(page, "Elegir las exportaciones…", [
    "2026 10 12 Gastos y facturas recibidas.csv",
    "2026 10 12 Bienes.csv",
  ])
  await page.getByRole("button", { name: "Subir e importar" }).click()
  await expect(page.getByRole("alert")).toContainText(
    "No se pudo subir «2026 10 12 Bienes.csv»: almacén lleno"
  )
  await elegirFicheros(page, "Elegir las exportaciones…", [
    "2026 10 12 Bienes.csv",
  ])
  const lista = page.getByRole("list", { name: "Exportaciones elegidas" })
  await expect(lista).toContainText(
    "2026 10 12 Gastos y facturas recibidas.csv"
  )
  await expect(lista).toContainText("Subida; entra en la importación")
  await page.getByRole("button", { name: "Subir e importar" }).click()
  await expect(page.getByText("Sin cambios en el libro.")).toBeVisible()
  expect(subidas).toEqual([
    "2026 10 12 Gastos y facturas recibidas.csv",
    "2026 10 12 Bienes.csv",
    "2026 10 12 Bienes.csv",
  ])
  expect(importaciones).toBe(1)
})
