import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { dirname, join } from "node:path"

import { expect, test, type APIRequestContext } from "@playwright/test"

import { ficheroDeRespuesta } from "../src/historias/nombres"
import { PANTALLAS, type PantallaDelPanel } from "../src/historias/pantallas"
import { exportaciones } from "./libro"

const DESTINO = join(import.meta.dirname, "../src/historias/instancia")
const PANEL = { "X-Archivo-Panel": "1" }
const SIN_TRATAR = 6

function exigir(variable: string) {
  const valor = process.env[variable]
  if (!valor) throw new Error(`Falta ${variable}`)
  return valor
}

async function preparar(api: APIRequestContext, hoy: Date) {
  const lectura = await api.get("/archivo/configuracion-fiscal")
  expect(lectura.status()).toBe(200)
  const configuracion = await lectura.json()
  const guardado = await api.post("/archivo/configuracion-fiscal", {
    headers: PANEL,
    data: {
      huella: configuracion.huella,
      perfil: configuracion.perfil,
      calendarios: configuracion.calendarios ?? [],
      obligaciones: [
        {
          modelo: "303",
          nombre: "IVA trimestral",
          periodicidad: "trimestral",
          primer_periodo: "2025-1T",
          fuente: "Instancia de demostración",
        },
        {
          modelo: "390",
          nombre: "Resumen anual de IVA",
          periodicidad: "anual",
          primer_periodo: "2025",
          fuente: "Instancia de demostración",
        },
      ],
      motivo: "Alta de la instancia de demostración",
    },
  })
  expect(guardado.status(), await guardado.text()).toBe(200)
  for (const fichero of exportaciones(hoy)) {
    const subida = await api.post("/ficheros/subir", {
      headers: PANEL,
      multipart: {
        destino: `originales/lroe/${fichero.nombre}`,
        fichero: {
          name: fichero.nombre,
          mimeType: "text/csv",
          buffer: Buffer.from(fichero.contenido, "utf8"),
        },
      },
    })
    expect(subida.status(), await subida.text()).toBe(200)
  }
  const importacion = await api.post("/archivo/importar", {
    headers: PANEL,
    data: {},
  })
  expect(importacion.status(), await importacion.text()).toBe(200)

  const expedientes = await (await api.get("/archivo/expedientes")).json()
  const vencidos = expedientes.expedientes.filter(
    (expediente: { estado: string }) => expediente.estado === "vencido"
  )
  const cierre = await api.post("/archivo/expedientes/decidir-bloque", {
    headers: PANEL,
    data: {
      expedientes: vencidos.map(
        (expediente: {
          modelo: string
          ejercicio: number
          periodo: string
        }) => ({
          modelo: expediente.modelo,
          ejercicio: expediente.ejercicio,
          periodo: expediente.periodo,
        })
      ),
      estado: "cerrado",
      nota: "Presentada en plazo en la sede electrónica.",
    },
  })
  expect(cierre.status(), await cierre.text()).toBe(200)

  const cola = await (await api.get("/archivo/cola")).json()
  const sinPdf = cola.elementos
    .filter(
      (elemento: { objeto: string }) => elemento.objeto === "justificante"
    )
    .sort((a: { fecha: string }, b: { fecha: string }) =>
      a.fecha.localeCompare(b.fecha)
    )
  const tratamiento = await api.post("/archivo/tratar-bloque", {
    headers: PANEL,
    data: {
      elementos: sinPdf
        .slice(0, -SIN_TRATAR)
        .map((elemento: { objeto: string; clave: string }) => ({
          objeto: elemento.objeto,
          clave: elemento.clave,
        })),
      estado: "aceptada",
      nota: "Factura en papel, guardada en el archivador.",
    },
  })
  expect(tratamiento.status(), await tratamiento.text()).toBe(200)
}

test("captura la instancia de demostración", async ({ page }) => {
  const correo = exigir("KUESTOR_DEMO_CORREO")
  const contrasena = readFileSync(
    exigir("KUESTOR_DEMO_CONTRASENA_FICHERO"),
    "utf8"
  ).trim()
  const capturas = process.env.KUESTOR_DEMO_CAPTURAS
  const api = page.request

  const entrada = await api.post("/acceso/entrar", {
    headers: PANEL,
    data: { correo, contrasena },
  })
  expect(entrada.status(), await entrada.text()).toBe(200)
  await preparar(api, new Date())

  const respuestas = new Map<string, string>()
  const pendientes: Promise<void>[] = []
  page.on("response", (respuesta) => {
    const peticion = respuesta.request()
    const url = new URL(respuesta.url())
    const propia =
      url.pathname.startsWith("/archivo/") ||
      url.pathname.startsWith("/acceso/")
    if (!propia || peticion.method() !== "GET" || respuesta.status() !== 200)
      return
    pendientes.push(
      respuesta.text().then(
        (texto) => {
          respuestas.set(
            ficheroDeRespuesta(url.pathname, url.search.slice(1)),
            texto
          )
        },
        () => undefined
      )
    )
  })

  if (capturas) mkdirSync(capturas, { recursive: true })
  const fallos: string[] = []
  const reposar = async () => {
    await page.waitForLoadState("networkidle")
    await page.waitForTimeout(300)
    await page.waitForLoadState("networkidle")
  }
  const pantallas: [string, PantallaDelPanel][] = Object.entries(PANTALLAS)
  for (const [nombre, pantalla] of pantallas) {
    await page.goto("about:blank")
    await page.goto(`/${pantalla.ruta}`)
    await expect(page.locator("#root"), nombre).not.toBeEmpty()
    await reposar()
    try {
      for (const paso of pantalla.pasos ?? []) {
        if ("escribir" in paso) {
          await page
            .getByLabel(paso.etiqueta, { exact: true })
            .or(page.getByPlaceholder(paso.etiqueta, { exact: true }))
            .first()
            .fill(paso.escribir, { timeout: 10_000 })
        } else {
          const exacto = !paso.parcial
          const controles =
            "texto" in paso
              ? page.getByText(paso.texto, { exact: exacto })
              : page.getByRole(paso.rol, { name: paso.nombre, exact: exacto })
          await controles.nth(paso.n ?? 0).click({ timeout: 10_000 })
        }
        await reposar()
      }
      await expect(page.locator('[data-slot="skeleton"]')).toHaveCount(0)
    } catch (error) {
      fallos.push(`${nombre}: ${String(error).split("\n")[0]}`)
    }
    if (capturas)
      await page.screenshot({
        path: join(capturas, `${nombre}.png`),
        fullPage: true,
      })
  }
  await Promise.all(pendientes)

  rmSync(DESTINO, { recursive: true, force: true })
  for (const [fichero, texto] of [...respuestas].sort()) {
    const camino = join(DESTINO, fichero)
    mkdirSync(dirname(camino), { recursive: true })
    const cuerpo = fichero.endsWith(".json")
      ? JSON.stringify(JSON.parse(texto), null, 2) + "\n"
      : texto
    writeFileSync(camino, cuerpo)
  }
  expect(respuestas.size).toBeGreaterThan(10)
  expect(fallos).toEqual([])
})
