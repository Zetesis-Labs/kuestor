import { expect, test, type Page } from "@playwright/test"

const figura = { declarado: null, lroe: "0.00", cuadra_con_lroe: null }

function trimestre(
  periodo: string,
  resultadoLibro: string,
  resultadoDeclarado: string | null,
  diferencias: Array<Record<string, unknown>>,
  incompleta = false
) {
  return {
    trimestre: periodo,
    estado: resultadoDeclarado === null ? "sin_303" : "difiere",
    declaracion: resultadoDeclarado === null ? null : `declaracion-${periodo}`,
    liquidacion: "303",
    otras_versiones: [],
    resultado_303: resultadoDeclarado,
    importes: {
      base_devengada: figura,
      cuota_devengada: figura,
      iva_deducible: figura,
    },
    fin_trimestre: "2026-09-30",
    casillas_declaradas: {
      "36": resultadoDeclarado ?? "",
      ...Object.fromEntries(
        diferencias
          .filter((item) => item.declarado !== null)
          .map((item) => [item.casilla, item.declarado])
      ),
    },
    simulacion_303: {
      modelo: "303",
      incompleta,
      casillas: [
        ...diferencias.map((item) => ({
          casilla: item.casilla,
          concepto: item.concepto,
          importe: item.simulado,
        })),
        { casilla: "36", concepto: "Resultado", importe: resultadoLibro },
      ],
      gastos_por_tipo: [],
      diferencias,
      avisos: incompleta
        ? [
            {
              codigo: "casilla_sin_recomponer",
              gravedad: "alta",
              impacto: "sin_determinar",
              texto: "Faltan importes de las casillas 74 a 76 y 80 a 82.",
            },
          ]
        : [],
    },
  }
}

async function montar(page: Page) {
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "prueba", correo: "prueba@example.test", nombre: "Ana" },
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
        },
      })
    if (url.pathname.endsWith("fuentes.json"))
      return ruta.fulfill({ json: { fuentes: {} } })
    if (url.pathname === "/archivo/iva/borrador")
      return ruta.fulfill({
        json: {
          estado: "sin_solicitud",
          modelo: "303",
          ejercicio: "2026",
          periodo: "1T",
          comparaciones: [],
        },
      })
    if (url.pathname === "/archivo/iva.json")
      return ruta.fulfill({
        json: {
          criterio: "Cálculo de prueba desde el libro",
          trimestres: [
            trimestre("1T", "99.00", "99.00", [
              {
                casilla: "98",
                concepto: "Base",
                simulado: "100.00",
                declarado: "99.00",
                diferencia: "1.00",
                clase: "difiere",
              },
              {
                casilla: "99",
                concepto: "Cuota",
                simulado: "21.00",
                declarado: "20.00",
                diferencia: "1.00",
                clase: "arrastre",
              },
            ]),
            trimestre("2T", "-5.00", null, []),
            trimestre(
              "3T",
              "99.00",
              "99.00",
              [
                {
                  casilla: "74",
                  concepto: "Pendiente",
                  simulado: "10.00",
                  declarado: null,
                  diferencia: null,
                  clase: "sin_dato",
                },
              ],
              true
            ),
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
              casillas: [],
              gastos_por_tipo: [],
              diferencias: [],
              avisos: [],
            },
          },
        },
      })
    if (
      url.pathname === "/archivo/documentos.json" ||
      url.pathname === "/archivo/lroe.json"
    )
      return ruta.fulfill({ json: { registros: [] } })
    return ruta.fulfill({ status: 404, body: "Fuera de esta prueba" })
  })
  await page.goto("/#/2026/declaraciones/iva")
}

test("IVA dice primero si coincide y deja la comparación técnica en el detalle", async ({
  page,
}) => {
  await montar(page)
  const tarjeta = (trimestre: string) =>
    page
      .getByText(`IVA del ${trimestre} trimestre de 2026`, { exact: true })
      .locator("xpath=ancestor::*[@data-slot='card'][1]")
  const primero = tarjeta("primer")
  await expect(primero).toContainText("Coincide con lo presentado.")
  await expect(primero).not.toContainText("2 casillas distintas")
  await expect(primero.getByRole("table")).toBeHidden()
  await primero.getByText(/Detalle: casillas, avisos y registros/).click()
  await expect(primero.getByRole("table")).toBeVisible()
  await expect(primero).toContainText("Resultado igual; 2 casillas distintas")
  await expect(primero.getByRole("row", { name: /98 Base/ })).toContainText(
    "1,00"
  )

  const segundo = tarjeta("segundo")
  await expect(segundo).toContainText("Todavía no hay declaración presentada.")
  await expect(segundo).toContainText(/[-−]5,00/)
  await expect(segundo.locator("dd.font-mono span").first()).not.toHaveClass(
    /text-destructive/
  )

  const tercero = tarjeta("tercer")
  await expect(tercero).toContainText(
    "Falta un dato para comprobarlo del todo."
  )
  await expect(tercero).toContainText(
    "Faltan importes de las casillas 74 a 76 y 80 a 82"
  )
  await tercero.getByText(/Detalle: casillas, avisos y registros/).click()
  await expect(tercero).toContainText(
    "Cálculo incompleto; comparación pendiente; 1 sin datos comparables"
  )
  await expect(
    tercero.getByRole("row", { name: /74 Pendiente/ })
  ).toContainText("Sin dato comparable")
})
