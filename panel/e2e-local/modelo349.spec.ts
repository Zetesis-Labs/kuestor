import { expect, test } from "@playwright/test"
import type { Revision349 } from "../src/lib/modelo349"

test("el 349 exige revisar el devengo y guardar antes de descargar; un libro cambiado bloquea la descarga", async ({
  page,
}) => {
  const inicial: Revision349 = {
    borrador: {
      periodo: {
        ejercicio: 2026,
        codigo: "01",
        declaracion_no_presentada: false,
      },
      candidatos: [
        {
          registro_id: "compra-ue",
          fecha: "2026-02-02",
          numero: "UE-1",
          nombre: "PROVEEDOR FRANCIA",
          pais: "FR",
          nif_iva: "FR11123456782",
          base: "1000.00",
        },
      ],
      posibles: [
        {
          registro_id: "posible-ie",
          fecha: "2026-02-03",
          numero: "P-2",
          nombre: "MARKETPLACE IE",
          pais: "IE",
          nif_iva: "ESN1234567A",
          base: "121.00",
          motivo:
            "País comunitario con identificador español; revisar la factura",
        },
      ],
      operaciones: [],
      total_centimos: 0,
      bloqueado: true,
      avisos: [
        {
          codigo: "sin_clasificar",
          mensaje: "Confirma la operación y el devengo",
          bloquea: true,
        },
      ],
    },
    clasificaciones: {},
    declarante: {
      nif: "12345678Z",
      nombre: "PRUEBA EJEMPLO ANA",
      telefono: "",
      contacto: "",
    },
    huella_libro: "libro-inicial",
    huella_revision: "revision-inicial",
    clasificaciones_desfasadas: [],
    revision_roi: { estado: "desconocido", comprobado_el: "", fuente: "" },
    perfil_roi: {
      estado: "inscrito",
      comprobado_el: "2026-10-24",
      fuente: "Perfil actual",
    },
    verificaciones_vies: {},
  }
  let guardado = false
  let revision = inicial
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
          corte_exportaciones: "2026-10-24",
          importaciones: { informe: "informe.json" },
          ejercicios: [
            {
              ejercicio: 2026,
              lroe: { gasto: 1 },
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
    } else if (url.pathname === "/archivo/lroe/certificado") {
      await ruta.fulfill({ json: { certificado: null } })
    } else if (url.pathname.endsWith("fuentes.json")) {
      await ruta.fulfill({ json: { fuentes: {} } })
    } else if (url.pathname === "/archivo/modelos/349/exportar") {
      expect(guardado).toBeTruthy()
      expect(ruta.request().postDataJSON().huella_libro).toBe("libro-inicial")
      expect(ruta.request().postDataJSON().huella_revision).toBe(
        "revision-vies-posible"
      )
      await ruta.fulfill({
        status: 409,
        body: "El libro ha cambiado; recarga y revisa el borrador",
      })
    } else if (url.pathname === "/archivo/modelos/349/vies") {
      const enviado = ruta.request().postDataJSON()
      expect(enviado.periodo).toEqual(revision.borrador.periodo)
      expect(enviado.huella_libro).toBe("libro-inicial")
      expect(enviado.destino).toBe("operador")
      if (enviado.nif_iva === "ESN1234567A") {
        expect(enviado.huella_revision).toBe("revision-vies")
        expect(enviado.pais).toBe("IE")
        revision = {
          ...revision,
          huella_revision: "revision-vies-posible",
          verificaciones_vies: {
            ...revision.verificaciones_vies,
            ESN1234567A: {
              pais: "ES",
              nif_iva: "ESN1234567A",
              estado: "valido",
              consultado_el: "2026-10-24T11:00:00Z",
              fecha_respuesta: "2026-10-24T11:00:03Z",
              referencia: "VIES-ES-1",
            },
          },
        }
      } else {
        expect(enviado.huella_revision).toBe("revision-guardada")
        expect(enviado.pais).toBe("FR")
        expect(enviado.nif_iva).toBe("FR11123456782")
        revision = {
          ...revision,
          huella_revision: "revision-vies",
          verificaciones_vies: {
            FR11123456782: {
              pais: "FR",
              nif_iva: "FR11123456782",
              estado: "no_disponible",
              consultado_el: "2026-10-24T10:00:00Z",
              fecha_respuesta: "2026-10-24T10:00:05Z",
              motivo: "Servicio temporalmente no disponible",
            },
          },
        }
      }
      await ruta.fulfill({ json: revision })
    } else if (url.pathname === "/archivo/modelos/349") {
      if (ruta.request().method() === "POST") {
        const enviado = ruta.request().postDataJSON()
        expect(enviado.huella_revision).toBe("revision-inicial")
        expect(enviado.periodo.declaracion_no_presentada).toBe(true)
        expect(enviado.clasificaciones["compra-ue"]).toEqual({
          clave_operacion: "A",
          pais: "FR",
          nif_iva: "FR11123456782",
          periodo_devengo: { ejercicio: 2026, codigo: "01" },
          fuente_devengo: "Factura UE-1; transporte de enero",
        })
        expect(enviado.declarante).toEqual({
          contacto: "ANA PRUEBA",
          telefono: "600000000",
        })
        expect(enviado.revision_roi).toEqual({
          estado: "solicitado",
          comprobado_el: "2026-01-15",
          fuente: "Solicitud censal 036",
        })
        revision = {
          ...inicial,
          huella_revision: "revision-guardada",
          clasificaciones: enviado.clasificaciones,
          declarante: { ...inicial.declarante, ...enviado.declarante },
          revision_roi: enviado.revision_roi,
          borrador: {
            ...inicial.borrador,
            periodo: enviado.periodo,
            bloqueado: false,
            avisos: [],
            total_centimos: 100000,
            operaciones: [
              {
                clave_operacion: "A",
                pais: "FR",
                nif_iva: "FR11123456782",
                nombre: "PROVEEDOR FRANCIA",
                base_centimos: 100000,
                registros: ["compra-ue"],
              },
            ],
          },
        }
        guardado = true
      }
      await ruta.fulfill({ json: revision })
    } else {
      await ruta.fulfill({
        status: 404,
        body: "Dato no utilizado por esta prueba de interfaz",
      })
    }
  })
  await page.goto("/#/2026/declaraciones/349")
  const descargar = page.getByRole("button", { name: "Descargar fichero 349" })
  await expect(descargar).toBeDisabled()
  await expect(page.getByText("MARKETPLACE IE")).toBeVisible()
  await expect(
    page.getByText(
      "País comunitario con identificador español; revisar la factura"
    )
  ).toBeVisible()
  await expect(page.getByLabel("Operación P-2")).toHaveCount(0)
  await expect(page.getByText(/Perfil actual/)).toBeVisible()
  await page
    .getByLabel("Situación ROI en el período")
    .selectOption("solicitado")
  await page.getByLabel("Fecha comprobación ROI").fill("2026-01-15")
  await page
    .getByLabel("Fuente de la situación ROI")
    .fill("Solicitud censal 036")
  await page.getByLabel("Persona de contacto").fill("ANA PRUEBA")
  await page.getByLabel("Teléfono de contacto").fill("600000000")
  await page
    .getByRole("checkbox", { name: /Confirmo que no se ha presentado/ })
    .check()
  await page.getByLabel("Operación UE-1").selectOption("A")
  await page.getByLabel("Mes de devengo UE-1").selectOption("01")
  await page
    .getByLabel("Documento o referencia que acredita el devengo")
    .fill("Factura UE-1; transporte de enero")
  await expect(descargar).toBeDisabled()
  await page.getByRole("button", { name: "Guardar y recalcular" }).click()
  await expect(descargar).toBeEnabled()
  await expect(
    page.getByRole("region", { name: "Resumen del modelo 349" })
  ).toContainText("1.000,00")
  await page
    .getByRole("button", { name: "Consultar VIES del operador UE-1" })
    .click()
  await expect(page.getByText("Servicio no disponible")).toBeVisible()
  await expect(page.getByLabel("Situación ROI en el período")).toHaveValue(
    "solicitado"
  )
  await page
    .getByRole("button", { name: "Consultar VIES del operador P-2" })
    .click()
  await expect(page.getByText("NIF-IVA consultado: ESN1234567A")).toBeVisible()
  await expect(page.getByText("Referencia: VIES-ES-1")).toBeVisible()
  let descargas = 0
  page.on("download", () => descargas++)
  await descargar.click()
  await expect(
    page.getByRole("alert").filter({ hasText: "El libro ha cambiado" })
  ).toBeVisible()
  expect(descargas).toBe(0)
})
