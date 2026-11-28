import { describe, expect, it } from "vitest"

import type { Expediente, Expedientes } from "./expedientes.ts"
import { componerHoy, etiquetaPaso, textoDias, titularHoy } from "./hoy.ts"
import type { QueueItem, WorkQueue } from "./queue.ts"

const e = (parcial: Partial<Expediente>): Expediente => ({
  modelo: "303",
  nombre: "IVA trimestral",
  ejercicio: 2026,
  periodo: "3T",
  plazo_inicio: "2026-10-01",
  plazo_fin: "2026-10-25",
  dias: 3,
  estado: "verificado",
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
  estado_derivado: "verificado",
  decision: "",
  nota_decision: "",
  decidido_el: "",
  ...parcial,
})

const expedientes = (lista: Expediente[]): Expedientes => ({
  criterio: "",
  criterio_decisiones: "",
  hoy: "2026-10-22",
  avisos: [],
  expedientes: lista,
})

const item = (parcial: Partial<QueueItem>): QueueItem => ({
  objeto: "justificante",
  clave: "d1",
  gravedad: "media",
  ejercicio: 2026,
  periodo: "",
  modelo: "",
  titulo: "Gasto sin PDF",
  detalle: "",
  fecha: "2026-11-03",
  estado: "sin_pdf",
  desde: "",
  huella: "",
  tratamiento: null,
  desfasado: false,
  ...parcial,
})

const cola = (elementos: QueueItem[]): WorkQueue => ({
  criterio: "",
  resumen: {
    sin_tratar: elementos.filter((x) => !x.tratamiento).length,
    corregir: 1,
    pendiente: 0,
    aceptada: 2,
    desfasadas: 0,
    cubiertos_por_cierre: 0,
  },
  elementos,
  resueltas: [],
  periodos: [],
})

describe("componerHoy", () => {
  it("elige como próximo el expediente abierto con el plazo más cercano", () => {
    const hoy = componerHoy(
      expedientes([
        e({
          periodo: "4T",
          plazo_fin: "2027-01-25",
          dias: 95,
          estado: "en_curso",
        }),
        e({
          periodo: "3T",
          plazo_fin: "2026-10-25",
          dias: 3,
          estado: "en_preparacion",
          resultado_libro: "-72.15",
          siguiente: "Revisar 2 avisos y presentar",
          avisos_medios: 2,
          avisos_pendientes: 2,
        }),
        e({ periodo: "2T", plazo_fin: "2026-07-25", dias: -89 }),
      ]),
      null,
      2026
    )
    expect(hoy.proximo?.etiqueta).toBe("303 3T")
    expect(hoy.proximo?.resultado_libro).toBe("-72.15")
    expect(hoy.vencidos).toEqual([])
    expect(hoy.acciones.map((a) => a.clave)).toEqual(["proximo"])
    expect(hoy.acciones[0]).toMatchObject({
      tono: "ambar",
      titulo: "IVA del tercer trimestre de 2026: Revisar 2 avisos y presentar",
      pagina: "declaraciones",
      seccion: "iva",
      elemento: "303|2026|3T",
    })
    expect(hoy.acciones[0].detalle).toContain("quedan 3 días")
    expect(hoy.acciones[0].detalle).toContain("2 avisos del libro")
  })

  it("pone lo vencido y lo presentado con diferencias en rojo, antes y después del próximo", () => {
    const hoy = componerHoy(
      expedientes([
        e({
          ejercicio: 2025,
          periodo: "ANUAL",
          modelo: "390",
          plazo_fin: "2026-01-30",
          dias: -265,
          estado: "vencido",
        }),
        e({ periodo: "3T", estado: "en_curso" }),
        e({
          ejercicio: 2024,
          periodo: "2T",
          plazo_fin: "2024-07-25",
          dias: -800,
          estado: "presentado_difiere",
        }),
      ]),
      null,
      2026
    )
    expect(hoy.vencidos.map((v) => v.etiqueta)).toEqual(["390 anual"])
    expect(hoy.acciones.map((a) => `${a.clave}:${a.tono}`)).toEqual([
      "vencidos:rojo",
      "proximo:gris",
      "difieren:rojo",
    ])
    expect(hoy.acciones[0].elemento).toBe("390|2025|ANUAL")
    expect(hoy.acciones[2].detalle).toBe("IVA del segundo trimestre de 2024")
  })

  it("separa la cola del periodo próximo del resto de la cola", () => {
    const hoy = componerHoy(
      expedientes([
        e({
          periodo: "4T",
          plazo_fin: "2027-01-25",
          dias: 95,
          estado: "en_curso",
        }),
      ]),
      cola([
        item({ clave: "a", fecha: "2026-11-03", titulo: "Noviembre" }),
        item({
          clave: "b",
          objeto: "aviso",
          periodo: "4T",
          fecha: "",
          titulo: "Aviso 4T",
        }),
        item({ clave: "c", fecha: "2026-03-01", titulo: "Marzo" }),
        item({
          clave: "d",
          fecha: "2026-12-01",
          tratamiento: {
            objeto: "justificante",
            clave: "d",
            estado: "aceptada",
            nota: "",
            huella: "",
            actualizado_el: "",
            historial: [],
          },
        }),
      ]),
      2026
    )
    const claves = hoy.acciones.map((a) => a.clave)
    expect(claves).toEqual(["proximo", "cola-periodo", "cola"])
    expect(hoy.acciones[1]).toMatchObject({
      titulo: "2 cosas por revisar en el IVA del cuarto trimestre de 2026",
      elemento: "justificante|a",
      seccion: "cola",
    })
    expect(hoy.acciones[2].titulo).toBe("1 cosa más por revisar")
  })

  it("cuenta los avisos del expediente que siguen por tratar, no los aceptados ni los arrastres", () => {
    const hoy = componerHoy(
      expedientes([
        e({
          estado: "en_preparacion",
          avisos_altos: 2,
          avisos_medios: 5,
          avisos_pendientes: 1,
        }),
      ]),
      null,
      2026
    )
    expect(hoy.acciones[0].detalle).toContain("1 aviso del libro por tratar")
  })

  it("lleva los avisos del 390 a la cola del anual", () => {
    const hoy = componerHoy(
      expedientes([
        e({
          modelo: "390",
          periodo: "ANUAL",
          plazo_fin: "2027-02-01",
          estado: "en_curso",
        }),
      ]),
      cola([
        item({
          clave: "x",
          objeto: "aviso",
          periodo: "390",
          modelo: "390",
          fecha: "",
        }),
      ]),
      2026
    )
    expect(hoy.acciones.map((a) => a.clave)).toEqual([
      "proximo",
      "cola-periodo",
    ])
  })

  it("enseña aparte lo tratado que ha cambiado desde entonces", () => {
    const tratado = {
      objeto: "aviso" as const,
      clave: "y",
      estado: "aceptada" as const,
      nota: "",
      huella: "h",
      actualizado_el: "2026-10-21",
      historial: [],
    }
    const queue = cola([
      item({
        clave: "y",
        objeto: "aviso",
        tratamiento: tratado,
        desfasado: true,
      }),
    ])
    queue.resumen.desfasadas = 1
    const hoy = componerHoy(expedientes([e({})]), queue, 2026)
    expect(hoy.acciones[0]).toMatchObject({
      clave: "desfasadas",
      titulo:
        "1 decisión tuya necesita confirmarse: algo cambió desde que la tomaste",
    })
  })

  it("dice que no hay nada pendiente cuando todo está verificado y la cola tratada", () => {
    const hoy = componerHoy(expedientes([e({})]), cola([]), 2026)
    expect(hoy.proximo).toBeNull()
    expect(hoy.acciones).toHaveLength(1)
    expect(hoy.acciones[0]).toMatchObject({ clave: "al-dia", tono: "verde" })
  })

  it("compone la línea del ejercicio ordenada por plazo y solo con ese ejercicio", () => {
    const hoy = componerHoy(
      expedientes([
        e({
          periodo: "ANUAL",
          modelo: "390",
          plazo_fin: "2027-01-30",
          dias: 100,
          estado: "en_curso",
        }),
        e({ periodo: "1T", plazo_fin: "2026-04-25", dias: -180 }),
        e({
          ejercicio: 2025,
          periodo: "4T",
          plazo_fin: "2026-01-25",
          dias: -270,
        }),
        e({
          periodo: "4T",
          plazo_fin: "2027-01-25",
          dias: 95,
          estado: "en_curso",
        }),
      ]),
      null,
      2026
    )
    expect(hoy.linea.map((p) => p.etiqueta)).toEqual([
      "303 1T",
      "303 4T",
      "390 anual",
    ])
    expect(hoy.linea[0].tono).toBe("verde")
    expect(hoy.hoy).toBe("2026-10-22")
  })
})

describe("textos", () => {
  it("describe los días que quedan o que pasaron", () => {
    expect(textoDias(3)).toBe("quedan 3 días")
    expect(textoDias(1)).toBe("queda 1 día")
    expect(textoDias(0)).toBe("vence hoy")
    expect(textoDias(-1)).toBe("venció ayer")
    expect(textoDias(-9)).toBe("venció hace 9 días")
  })

  it("etiqueta el anual sin periodo", () => {
    expect(etiquetaPaso({ modelo: "390", periodo: "ANUAL" })).toBe("390 anual")
    expect(etiquetaPaso({ modelo: "303", periodo: "2T" })).toBe("303 2T")
  })
})

describe("titularHoy", () => {
  const accion = (
    clave: string,
    tono: "rojo" | "ambar" | "verde" | "gris"
  ) => ({
    clave,
    tono,
    titulo: "",
    detalle: "",
    pagina: "declaraciones" as const,
    seccion: "expedientes",
  })
  it("cuenta lo que queda abierto y lo vencido, no las líneas de la lista", () => {
    expect(
      titularHoy({
        acciones: [accion("al-dia", "verde")],
        vencidos: [],
        pendientes: 0,
      })
    ).toEqual({ texto: "Todo en orden", tono: "verde" })
    expect(
      titularHoy({
        acciones: [accion("proximo", "gris")],
        vencidos: [],
        pendientes: 0,
      })
    ).toEqual({ texto: "Nada urgente", tono: "gris" })
    expect(
      titularHoy({
        acciones: [
          accion("proximo", "gris"),
          accion("cola", "ambar"),
          accion("difieren", "rojo"),
        ],
        vencidos: [],
        pendientes: 6,
      })
    ).toEqual({ texto: "Tienes 6 cosas que mirar", tono: "rojo" })
    expect(
      titularHoy({
        acciones: [accion("cola", "ambar")],
        vencidos: [],
        pendientes: 1,
      })
    ).toEqual({ texto: "Tienes 1 cosa que mirar", tono: "ambar" })
  })
})
