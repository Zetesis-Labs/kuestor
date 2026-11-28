import { expect, test, type Page } from "@playwright/test"

const clave = {
  nif: "12345678Z",
  modelo: "303",
  ejercicio: 2026,
  periodo: "3T",
}
const instantanea = (valor: string) => ({
  cifras: { "36": valor },
  fuentes: [],
  calculo_original: {},
  advertencias: [],
  incompleta: false,
})
const versiones = ["90.00", "95.00"].map((valor, indice) => ({
  version: {
    id: `v${indice + 1}`,
    sha256: "a".repeat(64),
    clave,
    momento: `2026-10-${String(20 + indice).padStart(2, "0")}T09:00:00Z`,
    actor: "Ana",
    instantanea: instantanea(valor),
    requiere_resolucion: false,
    ...(indice ? { corrige_version_id: "v1" } : {}),
  },
  estado: {
    estado: indice === 0 ? "verificado" : "preparado",
    pago: { estado: "pendiente" },
    actual_difiere: indice === 0,
    efectiva: indice === 0,
  },
  hechos:
    indice === 0
      ? [
          {
            id: `h${indice + 1}`,
            tipo: "presentacion",
            version_id: `v${indice + 1}`,
            momento: `2026-10-${String(20 + indice).padStart(2, "0")}T10:00:00Z`,
            actor: "Ana",
            contraste: { verificado: true, pendientes: [] },
          },
        ]
      : [],
  documentos: [],
}))

function expedienteArchivado(modelo: string, periodo: string) {
  return {
    modelo,
    nombre: modelo === "110" ? "Retenciones" : "IVA trimestral",
    ejercicio: 2026,
    periodo,
    plazo_inicio: "2026-10-01",
    plazo_fin: "2026-10-25",
    dias: 0,
    estado: "presentado",
    declaracion: "declaracion-legada",
    justificante: "justificante-legado",
    registro: "REG-1",
    resultado_declarado: "95.00",
    resultado_libro: "100.00",
    diferencias: 0,
    avisos_altos: 0,
    avisos_medios: 0,
    avisos_aceptados: 0,
    avisos_pendientes: 0,
    siguiente: "Consultar justificante",
    estado_derivado: "presentado",
    decision: "",
    nota_decision: "",
    decidido_el: "",
  }
}

const documentosArchivados = [
  {
    id: "declaracion-legada",
    fuente: "pdf",
    ejercicio_catalogado: 2026,
    clase_documental: "declaracion",
    evidencia_asistencia: [],
  },
  {
    id: "justificante-legado",
    fuente: "pdf",
    ejercicio_catalogado: 2026,
    clase_documental: "justificante",
    evidencia_asistencia: [],
  },
  {
    id: "declaracion-anterior",
    fuente: "pdf-anterior",
    ejercicio_catalogado: 2026,
    modelo_catalogado: "303",
    periodo_catalogado: "3T",
    clase_documental: "declaracion",
    evidencia_asistencia: [],
  },
  {
    id: "borrador-periodo",
    fuente: "pdf-borrador",
    ejercicio_catalogado: 2026,
    modelo_catalogado: "303",
    periodo_catalogado: "3T",
    clase_documental: "borrador",
    evidencia_asistencia: [],
  },
  {
    id: "declaracion-otro-periodo",
    fuente: "pdf-otro",
    ejercicio_catalogado: 2026,
    modelo_catalogado: "303",
    periodo_catalogado: "2T",
    clase_documental: "declaracion",
    evidencia_asistencia: [],
  },
]

async function montar(page: Page) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "u", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "o",
        obligados: [
          { id: "o", nif: clave.nif, nombre: "Ana Prueba", rol: "titular" },
        ],
      },
    })
  )
  await page.route("**/archivo/**", (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json")
      return ruta.fulfill({
        json: {
          importaciones: { ultima: "2026-10-25" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              archivos: {
                iva: "datos/iva.json",
                documentos: "datos/documentos.json",
                lroe: "datos/lroe.json",
              },
            },
          ],
          conjuntos: [],
        },
      })
    if (path.endsWith("/fuentes.json"))
      return ruta.fulfill({ json: { fuentes: {} } })
    if (path === "/archivo/expedientes")
      return ruta.fulfill({
        json: {
          criterio: "",
          criterio_decisiones: "",
          hoy: "2026-10-25",
          avisos: [],
          expedientes: [
            {
              modelo: "303",
              nombre: "IVA trimestral",
              ejercicio: 2026,
              periodo: "3T",
              plazo_inicio: "2026-10-01",
              plazo_fin: "2026-10-25",
              dias: 0,
              estado: "presentado_difiere",
              declaracion: "",
              justificante: "",
              registro: "R-303",
              resultado_declarado: "95.00",
              resultado_libro: "100.00",
              diferencias: 1,
              avisos_altos: 0,
              avisos_medios: 1,
              avisos_aceptados: 0,
              avisos_pendientes: 1,
              siguiente: "Revisar la casilla 36",
              estado_derivado: "presentado_difiere",
              decision: "",
              nota_decision: "",
              decidido_el: "",
            },
          ],
        },
      })
    if (path === "/archivo/expedientes/detalle")
      return ruta.fulfill({
        json: {
          clave,
          actual: instantanea("100.00"),
          huella_actual: "z".repeat(64),
          versiones,
          vigente_id: "v1",
        },
      })
    if (path === "/archivo/datos/iva.json")
      return ruta.fulfill({
        json: {
          criterio: "Cálculo sintético del LROE",
          trimestres: [
            {
              trimestre: "3T",
              estado: "difiere",
              declaracion: null,
              liquidacion: "303",
              otras_versiones: [],
              resultado_303: "95.00",
              importes: {
                base_devengada: {
                  declarado: null,
                  lroe: "0.00",
                  cuadra_con_lroe: null,
                },
                cuota_devengada: {
                  declarado: null,
                  lroe: "0.00",
                  cuadra_con_lroe: null,
                },
                iva_deducible: {
                  declarado: null,
                  lroe: "0.00",
                  cuadra_con_lroe: null,
                },
              },
              fin_trimestre: "2026-09-30",
              casillas_declaradas: { "36": "95.00" },
              simulacion_303: {
                modelo: "303",
                casillas: [
                  {
                    casilla: "36",
                    concepto: "Resultado",
                    importe: "100.00",
                    registros: [],
                  },
                ],
                gastos_por_tipo: [],
                diferencias: [
                  {
                    casilla: "36",
                    concepto: "Resultado",
                    simulado: "100.00",
                    declarado: "95.00",
                    diferencia: "-5.00",
                    clase: "difiere",
                  },
                ],
                avisos: [],
              },
            },
          ],
          anual: {
            declaracion_390: null,
            resultado_390: null,
            ingresado_en_303_casilla_99: {
              declarado_390: null,
              suma_303_a_ingresar: "0.00",
            },
            simulacion_390: {
              modelo: "390",
              casillas: [
                {
                  casilla: "110",
                  concepto: "Resultado anual",
                  importe: "777.77",
                  registros: [],
                },
              ],
              gastos_por_tipo: [],
              diferencias: [],
              avisos: [],
            },
          },
        },
      })
    if (
      path === "/archivo/datos/documentos.json" ||
      path === "/archivo/datos/lroe.json"
    )
      return ruta.fulfill({ json: { registros: [] } })
    return ruta.fulfill({ status: 404, body: `Sin fixture para ${path}` })
  })
}

test("la ficha 303 conserva cálculo actual, versión elegida e historial al cambiar apartado", async ({
  page,
}) => {
  await montar(page)
  await page.goto("/#/2026/declaraciones/expedientes/303%7C2026%7C3T")
  await expect(
    page.getByRole("heading", {
      name: "IVA · julio–septiembre 2026 (Modelo 303)",
    })
  ).toBeVisible()
  const apartados = page.getByRole("tablist", {
    name: "Apartados del impuesto",
  })
  for (const nombre of ["Resumen", "Cálculo", "Lo presentado", "Historial"])
    await expect(apartados.getByRole("tab", { name: nombre })).toBeVisible()
  await apartados.getByRole("tab", { name: "Cálculo" }).click()
  await expect(page.getByRole("tabpanel", { name: "Cálculo" })).toContainText(
    "100,00"
  )
  if (process.env.UI04_CAPTURAS) {
    await page.setViewportSize({ width: 1440, height: 1000 })
    await page.screenshot({
      path: "test-results/ui04-303-escritorio.png",
      fullPage: true,
    })
  }
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(apartados.getByRole("tab", { name: "Cálculo" })).toBeVisible()
  await page.evaluate(() => document.fonts.ready.then(() => undefined))
  const limites = await apartados.evaluate((barra) => {
    const panel = barra.parentElement?.querySelector(
      '[role="tabpanel"][data-state="active"]'
    )
    if (!panel) throw new Error("El cálculo no está visible en móvil")
    return {
      inferior: barra.getBoundingClientRect().bottom,
      superior: panel.getBoundingClientRect().top,
    }
  })
  expect(limites.inferior).toBeLessThanOrEqual(limites.superior)
  if (process.env.UI04_CAPTURAS) {
    await page.screenshot({
      path: "test-results/ui04-303-movil.png",
      fullPage: true,
    })
  }
  await page.setViewportSize({ width: 1440, height: 1000 })
  await apartados.getByRole("tab", { name: "Lo presentado" }).click()
  const presentado = page.getByRole("tabpanel", { name: "Lo presentado" })
  await expect(presentado).toContainText("90,00")
  await presentado.getByRole("button", { name: /Corrección histórica/ }).click()
  await expect(presentado).toContainText("95,00")
  await presentado.getByLabel("Fichero", { exact: true }).setInputFiles({
    name: "borrador.pdf",
    mimeType: "application/pdf",
    buffer: Buffer.from("%PDF-1.4 prueba"),
  })
  await apartados.getByRole("tab", { name: "Historial" }).click()
  await expect(page.getByRole("tabpanel", { name: "Historial" })).toContainText(
    "presentacion"
  )
  await apartados.getByRole("tab", { name: "Lo presentado" }).click()
  await expect(presentado.getByLabel("Fichero", { exact: true })).toHaveValue(
    /borrador\.pdf/
  )
  await expect(presentado).toContainText("95,00")
})

test("la ficha 390 anual muestra su cálculo sin desplegar trimestres", async ({
  page,
}) => {
  await montar(page)
  await page.goto("/#/2026/declaraciones/expedientes/390%7C2026%7CANUAL")
  await expect(
    page.getByRole("heading", { name: "IVA anual 2026 (Modelo 390)" })
  ).toBeVisible()
  await page.getByRole("tab", { name: "Cálculo" }).click()
  const calculo = page.getByRole("tabpanel", { name: "Cálculo" })
  await expect(calculo).toContainText("777,77 €")
  await expect(calculo).not.toContainText("3T")
  if (process.env.UI04_CAPTURAS) {
    await page.setViewportSize({ width: 1440, height: 1000 })
    await page.screenshot({
      path: "test-results/ui04-390-escritorio.png",
      fullPage: true,
    })
    await page.setViewportSize({ width: 390, height: 844 })
    await expect(page.getByRole("tab", { name: "Cálculo" })).toBeVisible()
    await page.screenshot({
      path: "test-results/ui04-390-movil.png",
      fullPage: true,
    })
  }
})

test("lo presentado muestra documentos legados sin atribuirles versión", async ({
  page,
}) => {
  await montar(page)
  await page.route("**/archivo/expedientes", (ruta) =>
    ruta.fulfill({
      json: {
        criterio: "",
        criterio_decisiones: "",
        avisos: [],
        expedientes: [expedienteArchivado("303", "3T")],
      },
    })
  )
  await page.route(/\/archivo\/expedientes\/detalle\?/, (ruta) =>
    ruta.fulfill({
      json: {
        clave,
        actual: instantanea("100.00"),
        huella_actual: "z".repeat(64),
        versiones: [],
      },
    })
  )
  await page.route("**/archivo/datos/documentos.json", (ruta) =>
    ruta.fulfill({ json: { registros: documentosArchivados } })
  )
  await page.goto("/#/2026/declaraciones/expedientes/303%7C2026%7C3T")
  await page.getByRole("tab", { name: "Lo presentado" }).click()
  const presentado = page.getByRole("tabpanel", { name: "Lo presentado" })
  await expect(
    presentado.getByRole("button", { name: "Ver la declaración" })
  ).toBeVisible()
  await expect(
    presentado.getByRole("button", { name: "Ver el justificante" })
  ).toBeVisible()
  await expect(presentado).toContainText(
    "No se atribuyen a una versión preparada"
  )
  await expect(presentado).toContainText("Aún no hay ninguna versión preparada")
  const archivo = presentado.getByRole("region", {
    name: "Documentos archivados de este período",
  })
  await expect(archivo).toContainText("declaracion-anterior")
  await expect(archivo).toContainText("borrador-periodo")
  await expect(archivo).not.toContainText("declaracion-otro-periodo")
  await expect(
    archivo.getByRole("button", { name: "Ver datos del documento" })
  ).toHaveCount(2)
})

test("un modelo sin cálculo integrado conserva su expediente y no consulta IVA", async ({
  page,
}) => {
  await montar(page)
  let llamadasIncompatibles = 0
  await page.route("**/archivo/expedientes", (ruta) =>
    ruta.fulfill({
      json: {
        criterio: "",
        criterio_decisiones: "",
        avisos: [],
        expedientes: [expedienteArchivado("110", "3T")],
      },
    })
  )
  await page.route("**/archivo/datos/documentos.json", (ruta) =>
    ruta.fulfill({ json: { registros: documentosArchivados } })
  )
  await page.route("**/archivo/datos/iva.json", async (ruta) => {
    llamadasIncompatibles++
    await ruta.fallback()
  })
  await page.route(/\/archivo\/expedientes\/detalle\?/, async (ruta) => {
    llamadasIncompatibles++
    await ruta.fallback()
  })
  await page.goto("/#/2026/declaraciones/expedientes/110%7C2026%7C3T")
  await expect(
    page.getByRole("heading", { name: "110 · julio–septiembre 2026" })
  ).toBeVisible()
  await page.getByRole("tab", { name: "Cálculo" }).click()
  await expect(page.getByRole("tabpanel", { name: "Cálculo" })).toContainText(
    "no está disponible"
  )
  await page.getByRole("tab", { name: "Lo presentado" }).click()
  await expect(
    page.getByRole("button", { name: "Ver la declaración" })
  ).toBeVisible()
  await page.getByRole("tab", { name: "Historial" }).click()
  await expect(page.getByRole("tabpanel", { name: "Historial" })).toContainText(
    "no está disponible"
  )
  expect(llamadasIncompatibles).toBe(0)
})
