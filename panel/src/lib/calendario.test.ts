import { describe, expect, it } from "vitest"

import {
  agruparVencimientos,
  destino349,
  etiquetaEstado,
  etiquetaPeriodo,
  textoPlazo,
  type Calendario,
  type Vencimiento,
} from "./calendario.ts"

const base = {
  nombre: "IVA trimestral",
  plazo_inicio: "2026-10-01",
  documento: null,
  registro: null,
}

const v = (parcial: Partial<Vencimiento>): Vencimiento => ({
  modelo: "303",
  ejercicio: 2026,
  periodo: "3T",
  plazo_fin: "2026-10-25",
  estado: "en_plazo",
  dias: 3,
  ...base,
  ...parcial,
})

const calendario: Calendario = {
  criterio: "texto",
  hoy: "2026-10-22",
  avisos: [],
  vencimientos: [
    v({ estado: "presentada", plazo_fin: "2025-06-30", ejercicio: 2024 }),
    v({ estado: "vencida", plazo_fin: "2025-07-25", dias: -454 }),
    v({ estado: "presentada", plazo_fin: "2026-06-30", ejercicio: 2025 }),
    v({ estado: "en_plazo", plazo_fin: "2026-10-25" }),
    v({ estado: "en_curso", plazo_fin: "2027-01-31", periodo: "4T" }),
    v({ estado: "pendiente", plazo_fin: "2026-12-20", modelo: "111" }),
    v({ estado: "en_curso", plazo_fin: "2027-01-31", modelo: "390" }),
  ],
}

describe("agruparVencimientos", () => {
  const grupos = agruparVencimientos(calendario)

  it("separa los estados", () => {
    expect(grupos.vencidas).toHaveLength(1)
    expect(grupos.enPlazo).toHaveLength(1)
    expect(grupos.presentadas).toHaveLength(2)
  })

  it("ordena las próximas por plazo e incluye pendientes y en curso", () => {
    expect(grupos.proximas.map((x) => x.plazo_fin)).toEqual([
      "2026-12-20",
      "2027-01-31",
      "2027-01-31",
    ])
    expect(grupos.proximas[0].estado).toBe("pendiente")
  })

  it("muestra primero la presentada más reciente", () => {
    expect(grupos.presentadas[0].plazo_fin).toBe("2026-06-30")
  })

  it("admite un calendario vacío", () => {
    const vacio = agruparVencimientos({ ...calendario, vencimientos: [] })
    expect(vacio).toEqual({
      vencidas: [],
      enPlazo: [],
      proximas: [],
      presentadas: [],
    })
  })
})

describe("etiquetas", () => {
  it("traduce los estados", () => {
    expect(etiquetaEstado("vencida")).toBe("Vencida")
    expect(etiquetaEstado("en_plazo")).toBe("En plazo")
    expect(etiquetaEstado("pendiente")).toBe("Pendiente de plazo")
    expect(etiquetaEstado("en_curso")).toBe("En curso")
    expect(etiquetaEstado("presentada")).toBe("Presentada")
  })

  it("compone el periodo", () => {
    expect(etiquetaPeriodo(v({}))).toBe("3T 2026")
    expect(etiquetaPeriodo(v({ periodo: "ANUAL" }))).toBe("Anual 2026")
  })

  it("distingue el bimestre truncado del mes con el mismo código 349", () => {
    const bimestre = v({
      modelo: "349",
      periodo: "02",
      bimestre_truncado: true,
    })
    const mensual = v({ modelo: "349", periodo: "02" })
    expect(etiquetaPeriodo(bimestre)).toBe("Bimestre enero–febrero 2026")
    expect(etiquetaPeriodo(mensual)).toBe("Febrero 2026")
    expect(destino349(bimestre)).toEqual({
      ejercicio: 2026,
      pagina: "declaraciones",
      seccion: "349",
      elemento: "349|2026|02",
    })
    expect(destino349(mensual)?.elemento).toBe("349|2026|02")
  })
})

describe("textoPlazo", () => {
  it("cuenta los días que quedan", () => {
    expect(textoPlazo(v({}))).toBe("hasta el 25/10/2026, quedan 3 días")
    expect(textoPlazo(v({ dias: 1 }))).toBe("hasta el 25/10/2026, queda 1 día")
    expect(textoPlazo(v({ dias: 0 }))).toBe("hasta el 25/10/2026, vence hoy")
  })

  it("dice si la fecha es provisional", () => {
    expect(textoPlazo(v({ plazo_provisional: true }))).toBe(
      "hasta el 25/10/2026 (provisional), quedan 3 días"
    )
  })

  it("cuenta los días vencidos", () => {
    expect(textoPlazo(v({ dias: -454 }))).toBe("venció hace 454 días")
    expect(textoPlazo(v({ dias: -1 }))).toBe("venció hace 1 día")
  })
})
