import { expect, test } from "@playwright/test"

import type { FacturaEntrada, FacturaRecibida } from "../src/lib/recibidas"

test("la revisión conserva los importes tras un conflicto de otra pestaña", async ({
  page,
}) => {
  const rutaPDF = "originales/facturas-recibidas/prueba.pdf"
  const huella = "a".repeat(64)
  let subida = false
  let guardada: FacturaEntrada | null = null
  let intentos = 0

  await page.route("**/acceso/sesion", (ruta) =>
    ruta.fulfill({
      json: {
        usuario: { id: "usuario", correo: "ana@example.test", nombre: "Ana" },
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

  await page.route("**/ficheros/subir", async (ruta) => {
    expect(ruta.request().method()).toBe("POST")
    const cuerpo = ruta.request().postData() ?? ""
    expect(cuerpo).toContain("originales/facturas-recibidas/")
    expect(cuerpo).toContain("%PDF-1.4")
    subida = true
    await ruta.fulfill({
      json: { ruta: rutaPDF, sha256: huella, bytes: 19, clase: "pdf" },
    })
  })

  await page.route("**/archivo/**", async (ruta) => {
    const url = new URL(ruta.request().url())
    if (url.pathname === "/archivo/datos/indice.json") {
      await ruta.fulfill({
        json: {
          corte_exportaciones: "2026-10-24",
          importaciones: { ultima: "2026-10-24", informe: "informe.json" },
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
    } else if (url.pathname.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else if (url.pathname === "/archivo/lroe/certificado") {
      await ruta.fulfill({ json: { certificado: null } })
    } else if (url.pathname === "/archivo/lroe/recibidas") {
      if (ruta.request().method() === "GET") {
        const nueva: FacturaEntrada = {
          ruta: rutaPDF,
          sha256: huella,
          revision: "",
          ejercicio: "",
          factura: null,
          expediente: "",
          estado: "sin_revisar",
          clave: "",
        }
        await ruta.fulfill({
          json: {
            facturas: subida ? [guardada ?? nueva] : [],
            opciones: {
              Concepto: { "602": "Compras de otros aprovisionamientos" },
              BienAfectoIRPFYOIVA: { N: "No es bien afecto ni de inversión" },
              OperacionEnRecargoDeEquivalenciaORegimenSimplificado: { N: "No" },
            },
          },
        })
      } else {
        const pedido = ruta.request().postDataJSON() as {
          accion: string
          ruta: string
          sha256: string
          revision: string
          ejercicio: string
          factura: FacturaRecibida
        }
        expect(pedido.accion).toBe("guardar")
        expect(pedido.ruta).toBe(rutaPDF)
        expect(pedido.sha256).toBe(huella)
        expect(pedido.ejercicio).toBe("2026")
        intentos++
        if (intentos === 1) {
          expect(pedido.revision).toBe("")
          expect(pedido.factura.emisor_nombre).toBe("TALLER PRUEBA")
          expect(pedido.factura.numero).toBe("A-7")
          expect(pedido.factura.lineas[0]).not.toHaveProperty(
            "CuotaIVADeducible"
          )
          guardada = {
            ruta: rutaPDF,
            sha256: huella,
            revision: "rev-1",
            ejercicio: "2026",
            factura: {
              ...pedido.factura,
              lineas: null,
            } as unknown as FacturaRecibida,
            expediente: "",
            estado: "borrador",
            clave: "",
          }
          await ruta.fulfill({ json: guardada })
        } else {
          expect(pedido.revision).toBe("rev-1")
          expect(pedido.factura.lineas[0]).toMatchObject({
            BaseImponible: "100.00",
            TipoImpositivo: "21.00",
            CuotaIVASoportada: "21.00",
            CuotaIVADeducible: "0.00",
            ImporteGastoIRPF: "121.00",
          })
          await ruta.fulfill({
            status: 409,
            body: "La factura cambió en otra pestaña",
          })
        }
      }
    } else if (url.pathname === `/archivo/${rutaPDF}`) {
      await ruta.fulfill({
        status: 200,
        contentType: "application/pdf",
        body: "%PDF-1.4\n1 0 obj\nendobj\n%%EOF",
      })
    } else {
      await ruta.fulfill({
        status: 404,
        body: "Dato no utilizado por esta prueba",
      })
    }
  })

  await page.goto("/#/2026/libro/recibidas")
  await expect(
    page.getByText("Todavía no hay facturas recibidas.")
  ).toBeVisible()
  await page
    .getByLabel("PDF de factura recibida")
    .setInputFiles({
      name: "factura.pdf",
      mimeType: "application/pdf",
      buffer: Buffer.from("%PDF-1.4\nfactura\n"),
    })
  await page.getByRole("button", { name: "Subir PDF" }).click()
  await expect(
    page.getByText("PDF conservado como original.", { exact: false })
  ).toBeVisible()
  await page.getByLabel("Proveedor o emisor").fill("TALLER PRUEBA")
  await page.getByLabel("Número", { exact: true }).fill("A-7")
  await page.getByRole("button", { name: "Guardar borrador" }).click()
  await expect(
    page.getByText("Borrador guardado.", { exact: false })
  ).toBeVisible()

  await page.reload()
  await page.getByRole("button", { name: /TALLER PRUEBA/ }).click()
  await expect(page.getByLabel("Proveedor o emisor")).toHaveValue(
    "TALLER PRUEBA"
  )
  await expect(page.getByLabel("Número", { exact: true })).toHaveValue("A-7")
  await page.getByLabel("NIF español", { exact: true }).fill("B00000002")
  await page.getByLabel("Tipo de factura", { exact: true }).selectOption("F1")
  await page.getByLabel("Clave de régimen de IVA", { exact: true }).selectOption("01")
  await page.getByLabel("Concepto del IRPF", { exact: true }).selectOption("602")
  await page.getByLabel("Base imponible (€)").fill("100")
  await page.getByLabel("Tipo de IVA (%)").fill("21")
  await page.getByLabel("IVA soportado (€)").fill("21")
  await page.getByLabel("IVA deducible (€)").fill("0")
  await page.getByLabel("Gasto en el IRPF (€)").fill("121")
  await page.getByLabel("Importe total de la factura (€)").fill("121")
  await expect(
    page.getByRole("button", { name: "Preparar alta en el LROE" })
  ).toBeDisabled()
  await page.getByRole("button", { name: "Guardar borrador" }).click()
  await expect(
    page.getByText("La factura cambió en otra pestaña")
  ).toBeVisible()
  await expect(page.getByLabel("IVA deducible (€)")).toHaveValue("0")
  await expect(page.getByLabel("Gasto en el IRPF (€)")).toHaveValue("121")
  await expect(
    page.getByRole("button", { name: "Preparar alta en el LROE" })
  ).toBeDisabled()
  expect(intentos).toBe(2)
})
