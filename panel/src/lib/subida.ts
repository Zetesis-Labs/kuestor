export type CarpetaSubida = { etiqueta: string; destino: string }

export const CARPETAS: CarpetaSubida[] = [
  { etiqueta: "Documentos de Hacienda", destino: "originales/bizkaia/" },
  { etiqueta: "CSV del LROE", destino: "originales/lroe/" },
  { etiqueta: "Facturas de compra", destino: "facturas-compra/" },
  { etiqueta: "Facturas de venta", destino: "facturas-venta/" },
  {
    etiqueta: "Asistencia (JSON de decisiones)",
    destino: "asistencia/",
  },
]

const RAICES_VALIDAS = [
  "originales/",
  "facturas-compra/",
  "facturas-venta/",
  "extracciones/",
  "inventarios/",
  "asistencia/",
  "datos/",
  "analisis/",
]

export type RespuestaSubida = {
  ruta: string
  clase: string
  bytes: number
  sha256: string
}

export function destinoValido(destino: string) {
  if (destino.split("/").includes("..")) return false
  return RAICES_VALIDAS.some((raiz) => destino.startsWith(raiz))
}

function esControl(caracter: string) {
  const codigo = caracter.charCodeAt(0)
  return codigo < 32 || codigo === 127
}

export function nombreSeguro(nombre: string) {
  return [...nombre]
    .filter(
      (caracter) =>
        !esControl(caracter) && caracter !== "/" && caracter !== "\\"
    )
    .join("")
    .trim()
}

export function componerDestino(carpeta: string, extra: string) {
  const base = carpeta.endsWith("/") ? carpeta : `${carpeta}/`
  const limpio = extra
    .split("/")
    .map(nombreSeguro)
    .filter((parte) => parte !== "" && parte !== ".")
    .join("/")
  if (limpio === "") return base
  return extra.trim().endsWith("/") ? `${base}${limpio}/` : `${base}${limpio}`
}

export function cuerpoSubida(destino: string, fichero: File) {
  const cuerpo = new FormData()
  cuerpo.append("destino", destino)
  cuerpo.append("fichero", fichero)
  return cuerpo
}

export function formatearBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
