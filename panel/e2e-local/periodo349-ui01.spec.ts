import { expect, test } from "@playwright/test"

test("el 349 conserva el período seleccionado al salir y volver", async ({
  page,
}) => {
  const consultados: string[] = []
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
    if (url.pathname === "/archivo/modelos/349") {
      const codigo = url.searchParams.get("periodo") ?? "01"
      consultados.push(codigo)
      return ruta.fulfill({
        json: {
          borrador: {
            periodo: { ejercicio: 2026, codigo },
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
            contacto: "",
            telefono: "",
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
    }
    return ruta.fulfill({ status: 404, body: "Sin datos en esta prueba" })
  })

  await page.goto("/#/2026/declaraciones/349")
  const selector = page.getByRole("combobox", { name: "Período del 349" })
  await expect(selector).toHaveValue("01")
  await selector.selectOption("02")
  await expect(selector).toHaveValue("02")
  await expect(page).toHaveURL(/#\/2026\/declaraciones\/349\/349%7C2026%7C02$/)
  await page
    .getByRole("navigation", { name: "Navegación principal" })
    .getByRole("button", { name: "Inicio" })
    .click()
  await expect(page).toHaveURL(/#\/2026\/inicio$/)
  await page.goBack()
  await expect(selector).toHaveValue("02")
  expect(consultados).toEqual(["01", "02", "02"])
})
