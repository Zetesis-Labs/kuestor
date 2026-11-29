export const TIPOS_DE_EXPORTACION = [
  "Ingresos y facturas emitidas",
  "Gastos y facturas recibidas",
  "Bienes",
] as const

export type TipoDeExportacion = (typeof TIPOS_DE_EXPORTACION)[number]

export type Exportacion = { tipo: TipoDeExportacion; fecha: string }

const NOMBRE_DE_LA_SEDE =
  /^(\d{4}) (\d{2}) (\d{2}) (Bienes|Gastos y facturas recibidas|Ingresos y facturas emitidas).*\.csv$/

const EJEMPLO = "2026 10 12 Gastos y facturas recibidas.csv"

function fechaReal(anio: string, mes: string, dia: string) {
  const fecha = new Date(Date.UTC(Number(anio), Number(mes) - 1, Number(dia)))
  return (
    fecha.getUTCFullYear() === Number(anio) &&
    fecha.getUTCMonth() === Number(mes) - 1 &&
    fecha.getUTCDate() === Number(dia)
  )
}

export function reconocerExportacion(nombre: string): Exportacion | null {
  const partes = NOMBRE_DE_LA_SEDE.exec(nombre)
  if (!partes) return null
  const [, anio, mes, dia, tipo] = partes
  if (!fechaReal(anio, mes, dia)) return null
  return { tipo: tipo as TipoDeExportacion, fecha: `${anio}-${mes}-${dia}` }
}

export function problemaDeExportaciones(nombres: string[]) {
  if (nombres.length === 0)
    return "Elige las exportaciones del LROE que has descargado de la sede."
  const vistos = new Set<string>()
  for (const nombre of nombres) {
    if (vistos.has(nombre)) return `Has elegido dos veces «${nombre}».`
    vistos.add(nombre)
    if (!reconocerExportacion(nombre))
      return `«${nombre}» no conserva el nombre que le da la sede, como «${EJEMPLO}», y la importación no lo reconocería. Súbelo tal como se descarga.`
  }
  return null
}

export type Conexion = {
  subeCertificado: boolean
  fichero: boolean
  contrasena: string
  guardada: boolean
}

export function problemaDeConexion(conexion: Conexion) {
  if (conexion.subeCertificado && !conexion.fichero)
    return "Elige el certificado (.p12 o .pfx)."
  const pideContrasena = conexion.subeCertificado || !conexion.guardada
  if (pideContrasena && !conexion.contrasena)
    return "Escribe la contraseña del certificado."
  return null
}

export const EJERCICIOS_ANTERIORES = 10

export const ANTERIORES_POR_DEFECTO = 4

export function ejerciciosQueTraer(actual: number) {
  return Array.from(
    { length: EJERCICIOS_ANTERIORES + 1 },
    (_, indice) => actual - indice
  )
}

export function desdePorDefecto(actual: number) {
  return actual - ANTERIORES_POR_DEFECTO
}
