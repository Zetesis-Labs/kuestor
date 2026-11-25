import { expect, test } from "@playwright/test"

test("el titular elige expresamente qué presentaciones confirma en bloque", async ({
  page,
}) => {
  const pedidos: unknown[] = []
  const expediente = (periodo: string, estado: string) => ({
    modelo: "303",
    nombre: "IVA trimestral",
    ejercicio: 2026,
    periodo,
    plazo_inicio: "2026-01-01",
    plazo_fin: "2026-04-20",
    dias: 0,
    estado,
    declaracion: "",
    justificante: "",
    registro: "",
    resultado_declarado: null,
    resultado_libro: null,
    diferencias: 0,
    avisos_altos: 0,
    avisos_medios: 0,
    avisos_aceptados: 0,
    avisos_pendientes: 0,
    siguiente: "",
    estado_derivado: estado,
    decision: "",
    nota_decision: "",
    decidido_el: "",
    presentado: false,
  })
  await page.route("**/acceso/sesion", (route) =>
    route.fulfill({
      json: {
        usuario: { id: "u1", correo: "titular@example.test", nombre: "Titular" },
        obligados: [
          { id: "o1", nif: "12345678Z", nombre: "Prueba", rol: "titular" },
        ],
        obligado_activo: "o1",
      },
    })
  )
  await page.route("**/archivo/**", (route) => {
    const path = new URL(route.request().url()).pathname
    if (path === "/archivo/datos/indice.json")
      return route.fulfill({
        json: {
          ejercicios: [{ ejercicio: 2026, lroe: {}, documentos_catalogados: 0, archivos: {} }],
        },
      })
    if (path === "/archivo/expedientes")
      return route.fulfill({
        json: {
          criterio: "",
          criterio_decisiones: "",
          avisos: [],
          expedientes: [
            expediente("1T", "preparado"),
            expediente("2T", "en_preparacion"),
          ],
        },
      })
    if (path === "/archivo/expedientes/decidir-bloque") {
      pedidos.push(route.request().postDataJSON())
      return route.fulfill({ json: { decididos: 1, omitidos: [] } })
    }
    if (path.endsWith("/fuentes.json"))
      return route.fulfill({ json: { fuentes: {} } })
    return route.fulfill({ status: 404, body: `Sin fixture para ${path}` })
  })

  await page.goto("/#/2026/declaraciones/expedientes")
  await page.getByRole("button", { name: "Cerrar expedientes (2)" }).click()
  const confirmar = page.getByRole("button", {
    name: "Confirmar presentación de 0 expedientes",
  })
  await expect(confirmar).toBeDisabled()
  await expect(page.getByRole("checkbox")).toHaveCount(2)
  for (const casilla of await page.getByRole("checkbox").all())
    await expect(casilla).not.toBeChecked()
  await page.getByRole("checkbox").first().check()
  await expect(
    page.getByRole("button", { name: "Confirmar presentación de 1 expediente" })
  ).toBeDisabled()
  await page.getByRole("textbox", { name: "Nota del cierre" }).fill("Presenté el 1T")
  await page.getByRole("button", { name: "Confirmar presentación de 1 expediente" }).click()
  expect(pedidos).toEqual([
    {
      expedientes: [{ modelo: "303", ejercicio: 2026, periodo: "1T" }],
      estado: "cerrado",
      nota: "Presenté el 1T",
    },
  ])
})
