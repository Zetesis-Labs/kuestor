import { expect, test } from "@playwright/test"

const carpeta = "originales/lroe/envios/2026-10-25T100000-material"
const clave = "2.1|B00000002|2026|F-7|2026-05-05"

type Conciliacion = {
  momento: string
  resultado: "coincide" | "difiere"
  consultas: string[]
  discrepancias: { clave: string; detalle: string }[]
}

test("un envío sin respuesta se consulta sin reenviar y conserva la evidencia y los errores", async ({
  page,
}) => {
  let intentos = 0
  let envios = 0
  let rol = "titular"
  const historial: Conciliacion[] = []
  const ultima = () => historial.at(-1)
  const estado = () =>
    ultima()?.resultado === "coincide"
      ? "confirmado_por_consulta"
      : "sin_respuesta"
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "usuario", correo: "ana@example.test", nombre: "Ana" },
        obligado_activo: "obligado",
        obligados: [
          { id: "obligado", nif: "12345678Z", nombre: "Ana Prueba", rol },
        ],
      },
    })
  )
  await page.route("**/archivo/**", async (ruta) => {
    const path = new URL(ruta.request().url()).pathname
    if (path === "/archivo/datos/indice.json") {
      await ruta.fulfill({
        json: {
          corte_exportaciones: "2026-10-25",
          importaciones: { ultima: "2026-10-25", informe: "informe.json" },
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
          envios_lroe: "envios.json",
          conjuntos: [],
          limites: [],
        },
      })
    } else if (path.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else if (path === "/archivo/lroe/pendientes") {
      await ruta.fulfill({ json: { esperadas: 0, pendientes: [] } })
    } else if (path === "/archivo/envios.json") {
      const conciliacion = ultima()
      await ruta.fulfill({
        json: {
          envios: [
            {
              carpeta,
              nombre: "material",
              momento: "2026-10-25T10:00:00+02:00",
              operacion: "M00",
              ejercicio: "2026",
              estado: estado(),
              registros: 1,
              subcapitulo: "2.1",
              cambios: 1,
              solo_pruebas: false,
              pruebas: "Correcto",
              real: "SinRespuesta",
              verificacion_pruebas: 0,
              verificacion_real: null,
              conciliacion: conciliacion
                ? {
                    ...conciliacion,
                    discrepancias: conciliacion.discrepancias.length,
                  }
                : undefined,
            },
          ],
        },
      })
    } else if (path === "/archivo/lroe/envio/2026-10-25T100000-material") {
      await ruta.fulfill({
        json: {
          registros: [
            {
              clave,
              titulo: "Material de oficina · F-7",
              estado: "",
              codigo: "",
              descripcion: "",
            },
          ],
          pruebas: { tipo: "Correcto" },
          real: { tipo: "SinRespuesta" },
          conciliacion: ultima(),
          conciliaciones: historial,
        },
      })
    } else if (path === "/archivo/lroe/conciliar") {
      expect(ruta.request().postDataJSON()).toEqual({
        carpeta,
        contrasena: "clave-de-prueba",
      })
      intentos++
      if (intentos === 1) {
        await ruta.fulfill({
          status: 502,
          body: "No se pudo consultar el LROE",
        })
      } else {
        const coincide = intentos === 3
        const conciliacion: Conciliacion = {
          momento: `2026-10-25T10:0${intentos}:00+02:00`,
          resultado: coincide ? "coincide" : "difiere",
          consultas: [`consulta-${intentos}-p1.xml`],
          discrepancias: coincide
            ? []
            : [{ clave, detalle: "No consta la anotación en la consulta" }],
        }
        historial.push(conciliacion)
        await ruta.fulfill({
          json: {
            estado: estado(),
            resumen: coincide
              ? "El libro coincide con lo enviado"
              : "El resultado sigue incierto: hay diferencias",
            conciliacion,
          },
        })
      }
    } else if (path === "/archivo/lroe/enviar") {
      envios++
      await ruta.fulfill({ status: 500, body: "Esta prueba no permite envíos" })
    } else {
      await ruta.fulfill({
        status: 404,
        body: "Dato no utilizado por esta prueba",
      })
    }
  })
  await page.goto("/#/2026/libro/envios")
  await expect(
    page.getByRole("button", { name: "Enviar al LROE real" })
  ).toHaveCount(0)
  await page
    .getByRole("button", { name: "Consultar resultado", exact: true })
    .click()
  let dialogo = page.getByRole("dialog", { name: "Consultar resultado" })
  await expect(
    dialogo.getByRole("button", { name: "Consultar resultado", exact: true })
  ).toBeDisabled()
  await dialogo.getByLabel("Contraseña del certificado").fill("clave-de-prueba")
  await dialogo
    .getByRole("button", { name: "Consultar resultado", exact: true })
    .click()
  await expect(dialogo.getByText("No se pudo consultar el LROE")).toBeVisible()
  await expect(dialogo.getByLabel("Contraseña del certificado")).toHaveValue("")
  await expect(page.getByText("Sin respuesta", { exact: true })).toBeVisible()
  await dialogo.getByRole("button", { name: "Cancelar" }).click()

  for (const coincide of [false, true]) {
    await page
      .getByRole("button", { name: "Consultar resultado", exact: true })
      .click()
    dialogo = page.getByRole("dialog", { name: "Consultar resultado" })
    await expect(dialogo.getByLabel("Contraseña del certificado")).toHaveValue(
      ""
    )
    await dialogo
      .getByLabel("Contraseña del certificado")
      .fill("clave-de-prueba")
    await dialogo
      .getByRole("button", { name: "Consultar resultado", exact: true })
      .click()
    await expect(
      dialogo.getByText(
        coincide
          ? "El libro coincide con lo enviado"
          : "El resultado sigue incierto: hay diferencias"
      )
    ).toBeVisible()
    await dialogo.getByRole("button", { name: "Cerrar" }).first().click()
    await expect(
      page.getByRole("button", { name: "Enviar al LROE real" })
    ).toHaveCount(0)
  }
  await expect(
    page.getByText("Confirmado por consulta", { exact: true })
  ).toBeVisible()
  await page.getByRole("row").filter({ hasText: "material" }).first().click()
  await expect(
    page.getByText("Coincide con lo enviado", { exact: true })
  ).toBeVisible()
  await expect(
    page.getByText("No consta la anotación en la consulta")
  ).toBeVisible()
  await expect(
    page.getByRole("link", { name: "Consulta 1", exact: true })
  ).toHaveCount(2)
  await page.reload()
  await expect(
    page.getByText("Confirmado por consulta", { exact: true })
  ).toBeVisible()
  rol = "lectura"
  await page.reload()
  await expect(
    page.getByText("Confirmado por consulta", { exact: true })
  ).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Consultar resultado", exact: true })
  ).toHaveCount(0)
  expect(intentos).toBe(3)
  expect(envios).toBe(0)
})
