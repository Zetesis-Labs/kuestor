export const PAGINAS = [
  "inicio",
  "libro",
  "discrepancias",
  "declaraciones",
  "archivo",
  "configuracion",
] as const

export type Pagina = (typeof PAGINAS)[number]

export type Ruta = {
  ejercicio: number | null
  pagina: Pagina
  seccion: string | null
  elemento: string | null
}

export const RUTA_POR_DEFECTO: Ruta = {
  ejercicio: null,
  pagina: "inicio",
  seccion: null,
  elemento: null,
}

const SIN_EJERCICIO = "-"

function decodificar(segmento: string): string | null {
  try {
    return decodeURIComponent(segmento)
  } catch {
    return null
  }
}

function segmentoOpcional(crudo: string | undefined): string | null {
  if (crudo === undefined) return null
  const texto = decodificar(crudo)
  return texto && texto.length > 0 ? texto : null
}

export function normalizarRuta(ruta: Ruta): Ruta {
  if (ruta.pagina !== "declaraciones") return ruta
  if (ruta.seccion === "documentos") {
    return { ...ruta, pagina: "archivo", seccion: "declaraciones" }
  }
  if (ruta.seccion === "situacion") {
    return {
      ...ruta,
      pagina: "configuracion",
      seccion: ruta.elemento === "perfil" ? "perfil" : "antecedentes",
      elemento: ruta.elemento === "perfil" ? null : ruta.elemento,
    }
  }
  return ruta
}

export function leerRuta(hash: string): Ruta {
  const limpio = hash.replace(/^#\/?/, "")
  if (limpio === "") return { ...RUTA_POR_DEFECTO }
  const segmentos = limpio.split("/")
  const [crudoEjercicio, crudoPagina, crudaSeccion, crudoElemento] = segmentos

  const textoEjercicio = decodificar(crudoEjercicio ?? "")
  if (textoEjercicio === null) return { ...RUTA_POR_DEFECTO }
  let ejercicio: number | null = null
  if (/^\d{4}$/.test(textoEjercicio)) ejercicio = Number(textoEjercicio)
  else if (textoEjercicio !== SIN_EJERCICIO) return { ...RUTA_POR_DEFECTO }

  const textoPagina = decodificar(crudoPagina ?? "")
  const pagina = PAGINAS.find((item) => item === textoPagina)
  if (!pagina) return { ...RUTA_POR_DEFECTO, ejercicio }

  const seccion = segmentoOpcional(crudaSeccion)
  const elemento = seccion === null ? null : segmentoOpcional(crudoElemento)
  return normalizarRuta({ ejercicio, pagina, seccion, elemento })
}

export function escribirRuta(destino: Ruta): string {
  const ruta = normalizarRuta(destino)
  const ejercicio =
    ruta.ejercicio === null ? SIN_EJERCICIO : String(ruta.ejercicio)
  if (
    ruta.ejercicio === null &&
    ruta.pagina === "inicio" &&
    ruta.seccion === null
  ) {
    return "#/"
  }
  const segmentos = [ejercicio, ruta.pagina]
  if (ruta.seccion) {
    segmentos.push(encodeURIComponent(ruta.seccion))
    if (ruta.elemento) segmentos.push(encodeURIComponent(ruta.elemento))
  }
  return `#/${segmentos.join("/")}`
}
