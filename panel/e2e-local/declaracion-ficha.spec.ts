import { expect, test, type Page } from "@playwright/test"

const clave = {
  nif: "12345678Z",
  modelo: "303",
  ejercicio: 2026,
  periodo: "3T",
}
const instantanea = {
  cifras: { "36": "123.45" },
  fuentes: [
    {
      ruta: "originales/ejemplo.pdf",
      sha256: "a".repeat(64),
      clase: "factura",
    },
  ],
  calculo_original: { casillas: [{ casilla: "36", importe: "123.45" }] },
  advertencias: [],
  incompleta: false,
}
const version = {
  id: "b".repeat(64),
  sha256: "b".repeat(64),
  clave,
  momento: "2026-10-25T09:00:00Z",
  actor: "Titular",
  instantanea,
  requiere_resolucion: false,
}
const documento = {
  id: "doc-1",
  version_id: version.id,
  nombre: "resguardo",
  url: "/archivo/expedientes/documento?id=doc-1",
  documento: {
    ruta: "originales/justificante.pdf",
    sha256: "c".repeat(64),
    clase: "justificante",
  },
}

function expediente() {
  return {
    modelo: "303",
    nombre: "IVA trimestral",
    ejercicio: 2026,
    periodo: "3T",
    plazo_inicio: "2026-10-01",
    plazo_fin: "2026-10-25",
    dias: 0,
    estado: "preparado",
    declaracion: "",
    justificante: "",
    registro: "",
    resultado_declarado: null,
    resultado_libro: "123.45",
    diferencias: 0,
    avisos_altos: 0,
    avisos_medios: 0,
    avisos_aceptados: 0,
    avisos_pendientes: 0,
    siguiente: "Preparar declaración",
    estado_derivado: "preparado",
    decision: "",
    nota_decision: "",
    decidido_el: "",
  }
}

async function montar(page: Page, rol: "titular" | "lectura") {
  let preparacionIVA = {
    modelo: "303",
    ejercicio: 2026,
    periodo: "3T",
    huella: "preparacion-1",
    datos: {
      codigo_postal: "48001",
      telefono: "",
      correo: "",
      actividad_tipo: "2",
      actividad_epigrafe: "763",
      actividad_descripcion: "Profesional",
      fecha_alta: "2025-01-01",
      regimen_general_revisado: false,
      fuente: "",
      resultado: "",
      iban: "",
      sin_existencias: false,
      manuales: [] as {
        casilla: string
        importe: string
        referencia: string
        motivo: string
      }[],
    },
    errores: ["Revisa el régimen y su fuente"],
    avisos: [],
    exportable: false,
    motor: "303/2026",
  }
  const preparaciones: Array<Record<string, unknown>> = []
  let detalle = {
    clave,
    actual: instantanea,
    huella_actual: "d".repeat(64),
    versiones: [] as Array<{
      version: typeof version
      estado: Record<string, unknown>
      hechos: unknown[]
      documentos: Array<typeof documento>
    }>,
  }
  const presentaciones: Array<{
    declaracion_id: string
    justificante_id: string
  }> = []

  await page.route("**/acceso/sesion", (route) =>
    route.fulfill({
      json: {
        usuario: {
          id: "u1",
          correo: "titular@example.test",
          nombre: "Titular",
        },
        obligados: [{ id: "o1", nif: clave.nif, nombre: "Prueba", rol }],
        obligado_activo: "o1",
      },
    })
  )
  await page.route("**/archivo/**", async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    if (path === "/archivo/modelos/iva") {
      if (request.method() === "POST") {
        const body = request.postDataJSON() as {
          datos: typeof preparacionIVA.datos
        }
        preparaciones.push(request.postDataJSON() as Record<string, unknown>)
        preparacionIVA = {
          ...preparacionIVA,
          datos: body.datos,
          huella: "preparacion-2",
          errores: [],
          exportable: true,
        }
      }
      return route.fulfill({ json: preparacionIVA })
    }
    if (path === "/archivo/lroe/certificado")
      return route.fulfill({ json: { certificado: null } })
    if (path === "/archivo/datos/indice.json")
      return route.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              documentos_catalogados: 0,
              archivos: {
                documentos: "datos/documentos.json",
                iva: "datos/iva.json",
                lroe: "datos/lroe.json",
              },
            },
          ],
        },
      })
    if (path.endsWith("/fuentes.json"))
      return route.fulfill({ json: { fuentes: {} } })
    if (path === "/archivo/datos/documentos.json")
      return route.fulfill({ json: { registros: [] } })
    if (path === "/archivo/expedientes")
      return route.fulfill({
        json: {
          criterio: "",
          criterio_decisiones: "",
          avisos: [],
          expedientes: [expediente()],
        },
      })
    if (path === "/archivo/expedientes/detalle")
      return route.fulfill({ json: detalle })
    if (path === "/archivo/expedientes/preparar") {
      detalle = {
        ...detalle,
        versiones: [
          {
            version,
            estado: {
              estado: "preparado",
              pago: { estado: "pendiente" },
              actual_difiere: false,
              efectiva: false,
            },
            hechos: [],
            documentos: preparacionIVA.exportable
              ? [
                  {
                    ...documento,
                    id: "zip-preparado",
                    nombre: "modelo-303.303",
                    url: "/archivo/expedientes/documento?id=zip-preparado",
                    documento: {
                      ruta: "originales/modelo-303.303",
                      sha256: "f".repeat(64),
                      clase: "preparado",
                    },
                  },
                  {
                    ...documento,
                    id: "pdf-preparado",
                    nombre: "modelo-303.pdf",
                    url: "/archivo/expedientes/documento?id=pdf-preparado",
                    documento: {
                      ruta: "originales/modelo-303.pdf",
                      sha256: "e".repeat(64),
                      clase: "preparado",
                    },
                  },
                ]
              : [],
          },
        ],
      }
      return route.fulfill({ json: detalle })
    }
    if (
      path === "/archivo/expedientes/documento" &&
      request.method() === "POST"
    ) {
      detalle.versiones[0].documentos = [documento]
      return route.fulfill({ json: detalle })
    }
    if (path === "/archivo/expedientes/presentacion") {
      const body = request.postDataJSON() as {
        declaracion_id: string
        justificante_id: string
      }
      presentaciones.push(body)
      detalle.versiones[0].estado = {
        estado: "presentado_pendiente",
        pago: { estado: "pendiente" },
        actual_difiere: false,
        efectiva: false,
        ultimo_intento: {
          id: "h1",
          tipo: "presentacion",
          version_id: version.id,
          momento: "2026-10-25T10:00:00Z",
          actor: "Titular",
          declaracion: documento.documento,
          justificante: documento.documento,
          contraste: {
            verificado: false,
            pendientes: ["Falta registro en justificante"],
          },
        },
      }
      return route.fulfill({ json: detalle })
    }
    return route.fulfill({ status: 404, body: `Sin fixture para ${path}` })
  })
  await page.goto("/#/2026/declaraciones/expedientes")
  await page.getByRole("button", { name: "Abrir ficha 303 3T 2026" }).click()
  await page.getByRole("tab", { name: "Lo presentado" }).click()
  await page.getByText("Preparar otra versión desde el cálculo actual").click()
  await expect(
    page.getByRole("region", { name: "Preparación y presentación" })
  ).toBeVisible()
  return { presentaciones, preparaciones }
}

test("guarda los datos y un cero manual antes de preparar los ficheros descargables", async ({
  page,
}) => {
  const { preparaciones } = await montar(page, "titular")
  await page
    .getByText("Datos para generar los ficheros del 303", { exact: false })
    .click()
  await page
    .getByLabel(
      "He revisado que corresponde el régimen general para este período."
    )
    .check()
  await page
    .getByLabel("Documento o comprobación que respalda estos datos")
    .fill("Perfil revisado para 3T")
  await expect(page.getByLabel("Si el resultado es negativo")).toHaveValue("")
  await page.getByLabel("Si el resultado es negativo").selectOption("compensar")
  await page.getByText("Ajustes de casillas (opcional)").click()
  await page.getByRole("button", { name: "Añadir ajuste de casilla" }).click()
  await page.getByLabel("Casilla", { exact: true }).fill("34")
  await page.getByLabel("Importe (€)", { exact: true }).fill("0")
  await page.getByLabel("Fuente del ajuste").fill("390 anterior")
  await page.getByLabel("Motivo del ajuste").fill("Saldo revisado")
  await expect(
    page.getByRole("button", { name: "Guardar versión preparada" })
  ).toBeDisabled()
  await page
    .getByRole("button", { name: "Guardar datos de preparación" })
    .click()
  await expect(page.getByRole("status")).toContainText("Datos guardados")
  expect(preparaciones).toHaveLength(1)
  expect(preparaciones[0]).toMatchObject({
    huella: "preparacion-1",
    datos: {
      fecha_alta: "2025-01-01",
      manuales: [
        {
          casilla: "34",
          importe: "0.00",
          referencia: "390 anterior",
          motivo: "Saldo revisado",
        },
      ],
    },
  })
  expect(preparaciones[0]).not.toHaveProperty("nif")
  await page.getByRole("button", { name: "Guardar versión preparada" }).click()
  await expect(
    page.getByRole("link", { name: "modelo-303.303", exact: true })
  ).toHaveAttribute("href", "/archivo/expedientes/documento?id=zip-preparado")
  await expect(
    page.getByRole("link", { name: "modelo-303.pdf", exact: true })
  ).toBeVisible()
  await expect(
    page.getByText("Sin presentación verificada.", { exact: false })
  ).toBeVisible()
})

test("conserva el guardado y permite reintentar una recarga fallida", async ({
  page,
}) => {
  const { preparaciones } = await montar(page, "titular")
  await page
    .getByText("Datos para generar los ficheros del 303", { exact: false })
    .click()
  await page
    .getByLabel("Documento o comprobación que respalda estos datos")
    .fill("Perfil revisado")
  await page.route(
    "**/archivo/expedientes/detalle?*",
    (route) => route.fulfill({ status: 503, body: "Recarga no disponible" }),
    { times: 1 }
  )
  await page
    .getByRole("button", { name: "Guardar datos de preparación" })
    .click()
  await expect(page.getByRole("alert")).toContainText(
    "Los datos están guardados"
  )
  expect(preparaciones).toHaveLength(1)
  await page
    .getByRole("button", { name: "Reintentar actualización del expediente" })
    .click()
  await expect(page.getByRole("alert")).toHaveCount(0)
  await expect(page.getByRole("status")).toContainText("Datos guardados")
  expect(preparaciones).toHaveLength(1)
})

test("el lector consulta los datos de preparación sin editarlos", async ({
  page,
}) => {
  const { preparaciones } = await montar(page, "lectura")
  await page
    .getByText("Datos para generar los ficheros del 303", { exact: false })
    .click()
  await expect(page.getByLabel("Código postal", { exact: true })).toBeDisabled()
  await expect(
    page.getByRole("button", { name: "Guardar datos de preparación" })
  ).toHaveCount(0)
  expect(preparaciones).toHaveLength(0)
})

test("prepara una versión y contrasta el mismo PDF sin presentarlo antes del justificante", async ({
  page,
}) => {
  const { presentaciones } = await montar(page, "titular")
  const ficha = page.getByRole("region", { name: "Preparación y presentación" })
  await expect(
    ficha.getByText("Aún no hay ninguna versión preparada.")
  ).toBeVisible()
  await ficha.getByRole("button", { name: "Guardar versión preparada" }).click()
  await expect(
    page.getByRole("tab", { name: "Lo presentado" })
  ).toHaveAttribute("data-state", "active")
  await expect(ficha.getByText("123,45 €").first()).toBeVisible()
  await expect(
    ficha.getByRole("button", { name: "Comprobar documentos" })
  ).toBeDisabled()
  await ficha.getByLabel("Fichero", { exact: true }).setInputFiles({
    name: "justificante.pdf",
    mimeType: "application/pdf",
    buffer: Buffer.from("%PDF-1.4 prueba"),
  })
  await ficha.getByRole("button", { name: "Conservar PDF" }).click()
  await expect(ficha.getByRole("link", { name: "resguardo" })).toBeVisible()
  await ficha.getByLabel("PDF justificante").selectOption("doc-1")
  await ficha.getByRole("button", { name: "Comprobar documentos" }).click()
  expect(presentaciones).toEqual([
    expect.objectContaining({
      declaracion_id: "doc-1",
      justificante_id: "doc-1",
    }),
  ])
  await expect(ficha.getByText("Falta registro en justificante")).toBeVisible()
  await ficha.getByRole("button", { name: "Comprobar documentos" }).click()
  expect(presentaciones).toHaveLength(2)
})

test("el rol de lectura consulta la ficha sin acciones de escritura", async ({
  page,
}) => {
  await montar(page, "lectura")
  const ficha = page.getByRole("region", { name: "Preparación y presentación" })
  await expect(
    ficha.getByRole("button", { name: "Guardar versión preparada" })
  ).toHaveCount(0)
  await expect(
    ficha.getByRole("button", { name: "Conservar PDF" })
  ).toHaveCount(0)
  await expect(
    ficha.getByRole("button", { name: "Comprobar documentos" })
  ).toHaveCount(0)
})

test("abre el expediente de un 349 mensual sin plazo en la agenda", async ({
  page,
}) => {
  await page.route("**/acceso/sesion", (route) =>
    route.fulfill({
      json: {
        usuario: {
          id: "u1",
          correo: "titular@example.test",
          nombre: "Titular",
        },
        obligados: [
          { id: "o1", nif: clave.nif, nombre: "Prueba", rol: "titular" },
        ],
        obligado_activo: "o1",
      },
    })
  )
  await page.route("**/archivo/**", (route) => {
    const path = new URL(route.request().url()).pathname
    if (path === "/archivo/lroe/certificado")
      return route.fulfill({ json: { certificado: null } })
    if (path === "/archivo/datos/indice.json")
      return route.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              documentos_catalogados: 0,
              archivos: {
                documentos: "datos/documentos.json",
                iva: "datos/iva.json",
                lroe: "datos/lroe.json",
              },
            },
          ],
        },
      })
    if (path.endsWith("/fuentes.json"))
      return route.fulfill({ json: { fuentes: {} } })
    if (path === "/archivo/expedientes")
      return route.fulfill({
        json: {
          criterio: "",
          criterio_decisiones: "",
          avisos: [],
          expedientes: [],
        },
      })
    if (path === "/archivo/expedientes/detalle")
      return route.fulfill({
        json: {
          clave: {
            nif: clave.nif,
            modelo: "349",
            ejercicio: 2026,
            periodo: "01",
          },
          actual: {
            cifras: { operadores: "0", total: "0.00" },
            fuentes: [],
            calculo_original: {},
            advertencias: [],
            incompleta: true,
          },
          huella_actual: "d".repeat(64),
          versiones: [],
        },
      })
    if (path === "/archivo/modelos/349")
      return route.fulfill({
        json: {
          borrador: {
            periodo: { ejercicio: 2026, codigo: "01" },
            candidatos: [],
            posibles: [],
            operaciones: [],
            total_centimos: 0,
            avisos: [],
            bloqueado: true,
          },
          clasificaciones: {},
          declarante: {
            nif: clave.nif,
            nombre: "Prueba",
            telefono: "",
            contacto: "",
          },
          huella_libro: "a",
          huella_revision: "b",
          clasificaciones_desfasadas: [],
          revision_roi: {
            estado: "desconocido",
            comprobado_el: "",
            fuente: "",
          },
          verificaciones_vies: {},
        },
      })
    return route.fulfill({ status: 404, body: `Sin fixture para ${path}` })
  })
  await page.goto("/#/2026/declaraciones/349")
  const abrir = page.getByRole("button", {
    name: "Abrir expediente de este período",
  })
  await expect(abrir).toBeEnabled()
  await page.getByLabel("Persona de contacto").fill("Prueba")
  await expect(abrir).toBeDisabled()
  await expect(
    page.getByText(
      "Guarda los cambios para actualizar el resumen y abrir el expediente."
    )
  ).toBeVisible()
  await page.getByLabel("Persona de contacto").fill("")
  await page.getByRole("button", { name: "Guardar y recalcular" }).click()
  await expect(abrir).toBeEnabled()
  await abrir.click()
  await expect(
    page.getByRole("heading", {
      name: "Operaciones intracomunitarias · enero 2026 (Modelo 349)",
    })
  ).toBeVisible()
  if (process.env.UI04_CAPTURAS) {
    await page.setViewportSize({ width: 1440, height: 1000 })
    await page.screenshot({
      path: "test-results/ui04-349-escritorio.png",
      fullPage: true,
    })
    await page.setViewportSize({ width: 390, height: 844 })
    await expect(page.getByRole("tab", { name: "Resumen" })).toBeVisible()
    await page.screenshot({
      path: "test-results/ui04-349-movil.png",
      fullPage: true,
    })
  }
  await expect(
    page.getByText("Este período no figura en la agenda.", { exact: false })
  ).toBeVisible()
  await page.getByRole("tab", { name: "Lo presentado" }).click()
  await expect(
    page.getByRole("region", { name: "Preparación y presentación" })
  ).toBeVisible()
})
