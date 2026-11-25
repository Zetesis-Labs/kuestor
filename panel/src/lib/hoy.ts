import { agruparPorAsunto } from "./asuntos.ts"
import {
  etiquetaEstado,
  resumenSiguiente,
  tonoEstado,
  type EstadoExpediente,
  type Expediente,
  type Expedientes,
  type TonoExpediente,
} from "./expedientes.ts"
import {
  claveDeElemento,
  periodoDeElemento,
  treatmentOf,
  type WorkQueue,
} from "./queue.ts"
import { nombreDeclaracion } from "./nombres.ts"
import type { Pagina } from "./rutas.ts"

export type Paso = {
  clave: string
  modelo: string
  periodo: string
  ejercicio: number
  etiqueta: string
  estado: EstadoExpediente
  tono: TonoExpediente
  plazo_fin: string
  dias: number
  resultado_libro: string | null
  resultado_declarado: string | null
  expediente: Expediente
}

export type Accion = {
  clave: string
  tono: TonoExpediente
  titulo: string
  detalle: string
  pagina: Pagina
  seccion: string
  elemento?: string
}

export type Hoy = {
  hoy: string
  proximo: Paso | null
  vencidos: Paso[]
  acciones: Accion[]
  linea: Paso[]
  pendientes: number
}

const ABIERTOS = new Set<EstadoExpediente>([
  "en_curso",
  "en_preparacion",
  "preparado",
])

export function claveExpediente(
  e: Pick<Expediente, "modelo" | "ejercicio" | "periodo">
) {
  return `${e.modelo}|${e.ejercicio}|${e.periodo}`
}

export function etiquetaPaso(e: Pick<Expediente, "modelo" | "periodo">) {
  return e.periodo === "ANUAL"
    ? `${e.modelo} anual`
    : `${e.modelo} ${e.periodo}`
}

function paso(e: Expediente): Paso {
  return {
    clave: claveExpediente(e),
    modelo: e.modelo,
    periodo: e.periodo,
    ejercicio: e.ejercicio,
    etiqueta: etiquetaPaso(e),
    estado: e.estado,
    tono: tonoEstado(e.estado),
    plazo_fin: e.plazo_fin,
    dias: e.dias,
    resultado_libro: e.resultado_libro,
    resultado_declarado: e.resultado_declarado,
    expediente: e,
  }
}

const porPlazo = (a: Expediente, b: Expediente) =>
  a.plazo_fin.localeCompare(b.plazo_fin) || a.modelo.localeCompare(b.modelo)

function plural(n: number, uno: string, varios: string) {
  return n === 1 ? `1 ${uno}` : `${n} ${varios}`
}

export function textoDias(dias: number) {
  if (dias > 1) return `quedan ${dias} días`
  if (dias === 1) return "queda 1 día"
  if (dias === 0) return "vence hoy"
  return dias === -1 ? "venció ayer" : `venció hace ${-dias} días`
}

export function componerHoy(
  expedientes: Expedientes,
  cola: WorkQueue | null,
  ejercicio: number
): Hoy {
  const lista = [...expedientes.expedientes].sort(porPlazo)
  const vencidos = lista.filter((e) => e.estado === "vencido").map(paso)
  const abiertos = lista.filter((e) => ABIERTOS.has(e.estado))
  const proximo = abiertos[0] ? paso(abiertos[0]) : null
  const conDiferencias = lista.filter((e) => e.estado === "presentado_difiere")
  const acciones: Accion[] = []

  if (vencidos.length > 0) {
    acciones.push({
      clave: "vencidos",
      tono: "rojo",
      titulo: plural(
        vencidos.length,
        "declaración vencida sin presentar",
        "declaraciones vencidas sin presentar"
      ),
      detalle: vencidos
        .map((v) => `${v.etiqueta} ${v.ejercicio}, ${textoDias(v.dias)}`)
        .join(" · "),
      pagina: "declaraciones",
      seccion: "expedientes",
      elemento: vencidos[0].clave,
    })
  }

  if (proximo) {
    const e = proximo.expediente
    const pendientes = e.avisos_pendientes > 0
    acciones.push({
      clave: "proximo",
      tono: proximo.estado === "en_curso" ? "gris" : "ambar",
      titulo: `${nombreDeclaracion(e)}: ${resumenSiguiente(e.siguiente) || etiquetaEstado(e.estado)}`,
      detalle: [
        `plazo hasta el ${fechaCorta(e.plazo_fin)}, ${textoDias(e.dias)}`,
        pendientes
          ? `${plural(e.avisos_pendientes, "aviso", "avisos")} del libro por tratar`
          : null,
      ]
        .filter(Boolean)
        .join(" · "),
      pagina: "declaraciones",
      seccion:
        proximo.modelo === "303" || proximo.modelo === "390"
          ? "iva"
          : "expedientes",
      elemento: proximo.clave,
    })
  }

  if (cola) {
    const sinTratar = cola.elementos.filter(
      (item) => treatmentOf(item) === "sin_tratar"
    )
    const delPeriodo = proximo
      ? sinTratar.filter(
          (item) =>
            item.ejercicio === proximo.ejercicio &&
            periodoDeElemento(item) === proximo.periodo
        )
      : []
    if (delPeriodo.length > 0 && proximo) {
      acciones.push({
        clave: "cola-periodo",
        tono: "ambar",
        titulo: `${plural(agruparPorAsunto(delPeriodo).length, "cosa", "cosas")} por revisar en el ${nombreDeclaracion(proximo)}`,
        detalle: "Ábrelas en Revisiones para ver qué falta y decidir.",
        pagina: "discrepancias",
        seccion: "cola",
        elemento: claveDeElemento(delPeriodo[0]),
      })
    }
    const otros = sinTratar.filter((item) => !delPeriodo.includes(item))
    const resto = agruparPorAsunto(otros).length
    if (resto > 0) {
      acciones.push({
        clave: "cola",
        tono: "ambar",
        titulo: `${plural(resto, proximo && delPeriodo.length > 0 ? "cosa más" : "cosa", proximo && delPeriodo.length > 0 ? "cosas más" : "cosas")} por revisar`,
        detalle: `De ${listaY([...new Set(otros.map((item) => String(item.ejercicio)))].sort())}.`,
        pagina: "discrepancias",
        seccion: "cola",
      })
    }
    if (cola.resumen.desfasadas > 0) {
      const desfasados = cola.elementos.filter((item) => item.desfasado)
      acciones.push({
        clave: "desfasadas",
        tono: "ambar",
        titulo:
          cola.resumen.desfasadas === 1
            ? "1 decisión tuya necesita confirmarse: algo cambió desde que la tomaste"
            : `${cola.resumen.desfasadas} decisiones tuyas necesitan confirmarse: algo cambió desde que las tomaste`,
        detalle: desfasados
          .slice(0, 3)
          .map((item) => item.titulo)
          .join(" · "),
        pagina: "discrepancias",
        seccion: "cola",
        elemento: desfasados[0] ? claveDeElemento(desfasados[0]) : undefined,
      })
    }
  }

  if (conDiferencias.length > 0) {
    acciones.push({
      clave: "difieren",
      tono: "rojo",
      titulo: plural(
        conDiferencias.length,
        "declaración presentada no coincide con tu libro",
        "declaraciones presentadas no coinciden con tu libro"
      ),
      detalle: conDiferencias.map((e) => nombreDeclaracion(e)).join(" · "),
      pagina: "declaraciones",
      seccion: "expedientes",
      elemento: claveExpediente(conDiferencias[0]),
    })
  }

  if (acciones.length === 0) {
    acciones.push({
      clave: "al-dia",
      tono: "verde",
      titulo: "Nada pendiente hoy",
      detalle: "Todo lo vencido está presentado y la cola está tratada.",
      pagina: "declaraciones",
      seccion: "expedientes",
    })
  }

  return {
    hoy: expedientes.hoy,
    proximo,
    vencidos,
    acciones,
    linea: lista.filter((e) => e.ejercicio === ejercicio).map(paso),
    pendientes: cola
      ? cola.elementos.filter((item) => treatmentOf(item) !== "aceptada").length
      : 0,
  }
}

function listaY(partes: string[]) {
  return partes.length > 1
    ? `${partes.slice(0, -1).join(", ")} y ${partes[partes.length - 1]}`
    : (partes[0] ?? "")
}

// titularHoy resume en una frase lo que pide el día: lo que va en grande al abrir el inicio.
export function titularHoy(
  hoy: Pick<Hoy, "acciones" | "vencidos" | "pendientes">
): {
  texto: string
  tono: TonoExpediente
} {
  const total = hoy.vencidos.length + hoy.pendientes
  if (total === 0)
    return hoy.acciones.every((a) => a.clave === "al-dia")
      ? { texto: "Todo en orden", tono: "verde" }
      : { texto: "Nada urgente", tono: "gris" }
  return {
    texto:
      total === 1
        ? "Tienes 1 cosa que mirar"
        : `Tienes ${total} cosas que mirar`,
    tono: hoy.acciones.some((a) => a.tono === "rojo") ? "rojo" : "ambar",
  }
}

function fechaCorta(iso: string) {
  const [a, m, d] = iso.slice(0, 10).split("-")
  return a && m && d ? `${d}/${m}/${a}` : iso
}
