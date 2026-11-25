import { nombreDeclaracion } from "./nombres.ts"
import {
  isOpen,
  treatmentOf,
  type QueueItem,
  type TreatmentState,
} from "./queue.ts"

export const DECISIONES: {
  estado: TreatmentState
  etiqueta: string
  ayuda: string
}[] = [
  {
    estado: "aceptada",
    etiqueta: "Lo doy por bueno",
    ayuda: "No se tocará; queda anotado con tu nota",
  },
  {
    estado: "corregir",
    etiqueta: "Hay que corregirlo",
    ayuda: "Queda marcado para arreglarlo en el libro o en el archivo",
  },
  {
    estado: "pendiente",
    etiqueta: "Lo miro luego",
    ayuda: "Sigue en la lista, marcado como en espera",
  },
]

export const ESTADO_LLANO: Record<TreatmentState, string> = {
  aceptada: "lo diste por bueno",
  corregir: "lo marcaste para corregir",
  pendiente: "lo dejaste para luego",
}

const RANGO = { alta: 0, media: 1, baja: 2 }

// pendientesEnOrden son los elementos que siguen pidiendo algo, lo más grave y lo más reciente primero.
export function pendientesEnOrden(items: QueueItem[]) {
  return items
    .filter(isOpen)
    .toSorted(
      (a, b) =>
        RANGO[a.gravedad] - RANGO[b.gravedad] ||
        b.ejercicio - a.ejercicio ||
        b.fecha.localeCompare(a.fecha)
    )
}

// tituloLlano nombra un elemento de la revisión sin códigos: la declaración por su nombre o, si es una anotación o
// una factura, su título.
export function tituloLlano(item: QueueItem) {
  if (
    (item.objeto === "aviso" || item.objeto === "presentacion") &&
    item.modelo
  ) {
    const periodo = item.periodo === "390" ? "ANUAL" : item.periodo
    return nombreDeclaracion({
      modelo: item.modelo,
      periodo,
      ejercicio: item.ejercicio,
    })
  }
  return item.titulo
}

// queOcurre explica en una frase qué pide el elemento.
export function queOcurre(item: QueueItem) {
  if (item.objeto === "presentacion" && item.estado === "sin_justificante")
    return "Falta el justificante de presentación. Descárgalo de la sede de Hacienda, en Mi carpeta, y súbelo aquí."
  if (item.objeto === "aviso" && item.estado === "casilla_difiere")
    return `Lo presentado no coincide con tu libro. ${item.detalle}`
  return item.detalle
}

export type AccionPrincipal =
  { tipo: "subir"; etiqueta: string } | { tipo: "ver"; etiqueta: string }

// accionPrincipal es lo que el elemento pide hacer, antes que decidir sobre él.
export function accionPrincipal(item: QueueItem): AccionPrincipal {
  if (item.objeto === "presentacion" && item.estado === "sin_justificante")
    return { tipo: "subir", etiqueta: "Subir el justificante" }
  if (item.objeto === "aviso")
    return { tipo: "ver", etiqueta: "Ver la diferencia" }
  if (item.objeto === "factura")
    return { tipo: "ver", etiqueta: "Abrir la factura" }
  if (item.objeto === "presentacion")
    return { tipo: "ver", etiqueta: "Ver la declaración" }
  return { tipo: "ver", etiqueta: "Ver en el libro" }
}

// comoQuedo dice qué decidiste ya sobre un elemento que sigue abierto, o que ha cambiado desde entonces.
export function comoQuedo(item: QueueItem) {
  if (!item.tratamiento) return null
  const estado = ESTADO_LLANO[item.tratamiento.estado]
  return treatmentOf(item) === "desfasada"
    ? `El ${item.tratamiento.actualizado_el.split("-").reverse().join("/")} ${estado}, pero ha cambiado desde entonces: vuelve a decidir.`
    : `El ${item.tratamiento.actualizado_el.split("-").reverse().join("/")} ${estado}.`
}
