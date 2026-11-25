import { expect, test } from "@playwright/test"
import type { Clasificacion349 } from "../src/lib/modelo349"

test("conserva operaciones adicionales y rectificaciones y exporta solo la revisión guardada", async ({
  page,
}) => {
  let datosModelo = {
    sustitutiva: false,
    referencia_anterior: "",
    motivo: "",
    operaciones: [],
    rectificaciones: [],
  }
  let clasificaciones: Record<string, Clasificacion349> = {}
  let guardados = 0
  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: {
          id: "usuario",
          correo: "prueba@example.test",
          nombre: "Ana",
        },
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
  await page.route("**/archivo/**", async (ruta) => {
    const url = new URL(ruta.request().url())
    if (url.pathname === "/archivo/datos/indice.json") {
      await ruta.fulfill({
        json: {
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: {},
              documentos_catalogados: 0,
              archivos: {},
            },
          ],
          conjuntos: [],
          limites: [],
        },
      })
    } else if (url.pathname === "/archivo/modelos/349/exportar") {
      expect(guardados).toBe(1)
      expect(ruta.request().postDataJSON().formato).toBe("349")
      expect(ruta.request().postDataJSON().datos_modelo).toEqual(datosModelo)
      await ruta.fulfill({
        body: "FICHERO SINTETICO",
        contentType: "application/octet-stream",
      })
    } else if (url.pathname === "/archivo/modelos/349") {
      if (ruta.request().method() === "POST") {
        datosModelo = ruta.request().postDataJSON().datos_modelo
        clasificaciones = ruta.request().postDataJSON().clasificaciones
        expect(clasificaciones["abono-actual"].periodo_rectificado).toEqual({
          ejercicio: 2026,
          codigo: "01",
          declaracion_no_presentada: true,
        })
        expect(clasificaciones["abono-actual"].rectificacion_id).toBeUndefined()
        expect(
          clasificaciones["rectificativa-positiva"].periodo_rectificado
        ).toEqual({ ejercicio: 2025, codigo: "12" })
        expect(
          clasificaciones["rectificativa-positiva"].rectificacion_id
        ).toEqual(expect.any(String))
        guardados++
        expect(datosModelo.operaciones).toEqual([
          expect.objectContaining({
            datos: {
              clave_operacion: "R",
              operador: {
                pais: "FR",
                nif_iva: "FR11123456782",
                nombre: "DESTINATARIO PRUEBA",
              },
              base_centimos: 123456,
            },
            fuente: "Albarán sintético 1",
          }),
        ])
        expect(datosModelo.rectificaciones).toEqual([
          expect.objectContaining({
            periodo: { ejercicio: 2025, codigo: "12" },
            por_importe: true,
            por_otros_datos: false,
            fuente: "Abono sintético 2",
          }),
        ])
      }
      await ruta.fulfill({
        json: {
          borrador: {
            periodo: {
              ejercicio: 2026,
              codigo: "01",
              declaracion_no_presentada: true,
            },
            candidatos: [
              {
                registro_id: "abono-actual",
                tipo: "gasto",
                fecha: "2026-01-12",
                numero: "AB-1",
                nombre: "PROVEEDOR PRUEBA",
                pais: "FR",
                nif_iva: "FR11123456782",
                base: "-20.00",
              },
              {
                registro_id: "compra-actual",
                tipo: "gasto",
                fecha: "2026-01-10",
                numero: "F-3",
                nombre: "PROVEEDOR PRUEBA",
                pais: "FR",
                nif_iva: "FR11123456782",
                base: "100.00",
              },
              {
                registro_id: "rectificativa-positiva",
                tipo: "gasto",
                rectificativa: true,
                fecha: "2026-01-12",
                numero: "RC-2",
                nombre: "PROVEEDOR PRUEBA",
                pais: "FR",
                nif_iva: "FR11123456782",
                base: "20.00",
              },
            ],
            posibles: [],
            operaciones: [],
            total_centimos: 0,
            avisos: [],
            bloqueado: false,
          },
          clasificaciones,
          declarante: {
            nif: "12345678Z",
            nombre: "PRUEBA EJEMPLO ANA",
            telefono: "600000000",
            contacto: "ANA PRUEBA",
          },
          huella_libro: "libro",
          huella_revision: `revision-${guardados}`,
          clasificaciones_desfasadas: [],
          revision_roi: {
            estado: "desconocido",
            comprobado_el: "",
            fuente: "",
          },
          verificaciones_vies: {},
          datos_modelo: datosModelo,
          paquete_disponible: true,
          pdf_disponible: false,
          incidencias_modelo: [],
          declaracion: {
            Operaciones: guardados
              ? [
                  {
                    Clave: "R",
                    Operador: {
                      Pais: "FR",
                      NIF: "11123456782",
                      Nombre: "DESTINATARIO PRUEBA",
                    },
                    Base: 123456,
                  },
                ]
              : [],
            Rectificaciones: [],
            Totales: {
              NumeroOperaciones: guardados,
              NumeroRectificaciones: guardados,
              BaseOperaciones: guardados ? 123456 : 0,
              BaseRectificaciones: 0,
            },
          },
        },
      })
    } else if (url.pathname.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else {
      await ruta.fulfill({ status: 404, body: "No utilizado" })
    }
  })
  await page.goto("/#/2026/declaraciones/349")
  await expect(
    page.getByRole("button", { name: "Añadir operación adicional" })
  ).not.toBeVisible()
  await page
    .getByText("Operaciones adicionales y rectificaciones", { exact: true })
    .click()
  await page.getByRole("button", { name: "Añadir operación adicional" }).click()
  const operacion = page.getByRole("group", { name: "Operación adicional 1" })
  await operacion.getByLabel("Clave de operación").selectOption("R")
  await operacion.getByLabel("País", { exact: true }).fill("FR")
  await operacion.getByLabel("NIF-IVA", { exact: true }).fill("FR11123456782")
  await operacion.getByLabel("Nombre del operador").fill("DESTINATARIO PRUEBA")
  await operacion.getByLabel("Base declarable (€)").fill("")
  await operacion.getByLabel("Base declarable (€)").pressSequentially("1234,56")
  await operacion.getByLabel("Documento o fuente").fill("Albarán sintético 1")
  await page.getByRole("button", { name: "Añadir rectificación" }).click()
  const rectificacion = page.getByRole("group", { name: "Rectificación 1" })
  await rectificacion.getByLabel("Ejercicio original").fill("2025")
  await rectificacion.getByLabel("Período original").selectOption("12")
  await rectificacion.getByLabel("Documento o fuente").fill("Abono sintético 2")
  const original = rectificacion.getByRole("group", {
    name: "Datos declarados originalmente",
  })
  await original.getByLabel("Clave de operación").selectOption("A")
  await original.getByLabel("País", { exact: true }).fill("FR")
  await original.getByLabel("NIF-IVA", { exact: true }).fill("FR11123456782")
  await original.getByLabel("Nombre del operador").fill("PROVEEDOR PRUEBA")
  await original.getByLabel("Base declarable (€)").fill("80")
  await rectificacion
    .getByRole("group", { name: "Datos correctos" })
    .getByLabel("Base declarable (€)")
    .fill("100")
  await rectificacion.getByLabel("Qué se corrige").selectOption("datos")
  await expect(
    rectificacion.getByText("Se conserva la base original: 80,00 €")
  ).toBeVisible()
  await rectificacion.getByLabel("Qué se corrige").selectOption("ambos")
  await expect(
    rectificacion
      .getByRole("group", { name: "Datos correctos" })
      .getByLabel("Base declarable (€)")
  ).toHaveValue("80,00")
  await rectificacion
    .getByRole("group", { name: "Datos correctos" })
    .getByLabel("Base declarable (€)")
    .fill("100")
  await rectificacion.getByLabel("Qué se corrige").selectOption("importe")
  await expect(
    rectificacion
      .getByRole("group", { name: "Datos correctos" })
      .getByLabel("Base declarable (€)")
  ).toHaveValue("100")
  await expect(
    page.getByRole("button", { name: "Descargar .349", exact: true })
  ).toBeDisabled()
  for (const numero of ["AB-1", "F-3", "RC-2"]) {
    await page
      .getByLabel(`Operación ${numero}`, { exact: true })
      .selectOption("A")
    await page.getByLabel(`Mes de devengo ${numero}`).selectOption("01")
  }
  for (let i = 0; i < 3; i++) {
    await page
      .getByLabel("Documento o referencia que acredita el devengo")
      .nth(i)
      .fill("Factura y transporte sintéticos revisados")
  }
  await page
    .getByLabel("Operación rectificada AB-1")
    .selectOption("mismo-periodo")
  const selectorAnterior = page.getByLabel("Operación rectificada RC-2")
  await selectorAnterior.selectOption({
    label: "Rectificación 1 · 12 2025 · PROVEEDOR PRUEBA",
  })
  await page.getByRole("button", { name: "Guardar y recalcular" }).click()
  await expect(
    page.getByRole("button", { name: "Descargar .349", exact: true })
  ).toBeEnabled()
  await expect(
    page.getByRole("button", { name: "Descargar borrador PDF" })
  ).toBeDisabled()
  await page.reload()
  await expect(page.getByLabel("Operación rectificada AB-1")).toHaveValue(
    "mismo-periodo"
  )
  await expect(page.getByLabel("Operación rectificada RC-2")).not.toHaveValue(
    ""
  )
  await page
    .getByText("Operaciones adicionales y rectificaciones", { exact: true })
    .click()
  await expect(
    page
      .getByRole("group", { name: "Operación adicional 1" })
      .getByLabel("Base declarable (€)")
  ).toHaveValue("1234,56")
  const descarga = page.waitForEvent("download")
  await page
    .getByRole("button", { name: "Descargar .349", exact: true })
    .click()
  expect((await descarga).suggestedFilename()).toBe("349-2026-01.349")
  await expect(page.getByRole("status")).toContainText("sin presentar")
})
