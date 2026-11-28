import type { Anotacion } from "./lroe.ts"

export type MesSinFactura = {
  mes: string
  totalCentimos: number
  porConcepto: Record<string, number>
  n: number
}

export type EjercicioSinFactura = {
  ejercicio: number
  n: number
  totalCentimos: number
  mesesConAnotacion: number
}

export type SerieSinFactura = {
  conceptos: string[]
  meses: MesSinFactura[]
  ejercicios: EjercicioSinFactura[]
}

export function codigoConcepto(concepto: string | null) {
  if (!concepto) return "Sin concepto"
  const [codigo] = concepto.split(" - ")
  return codigo.trim() || concepto
}

export function nombreConcepto(concepto: string | null) {
  if (!concepto) return "Sin concepto"
  const partes = concepto.split(" - ")
  return (partes[1] ?? partes[0]).trim()
}

function rangoMeses(desde: string, hasta: string) {
  const meses: string[] = []
  let [a, m] = desde.split("-").map(Number)
  const [a2, m2] = hasta.split("-").map(Number)
  while (a < a2 || (a === a2 && m <= m2)) {
    meses.push(`${a}-${String(m).padStart(2, "0")}`)
    m += 1
    if (m > 12) {
      m = 1
      a += 1
    }
  }
  return meses
}

export function sinFacturaPorMes(anotaciones: Anotacion[]): SerieSinFactura {
  const propias = anotaciones
    .filter((a) => a.subcapitulo === "2.2" && a.correcta)
    .sort((a, b) => a.fecha.localeCompare(b.fecha))
  if (propias.length === 0) return { conceptos: [], meses: [], ejercicios: [] }
  const conceptos = [
    ...new Set(propias.map((a) => codigoConcepto(a.concepto))),
  ].sort()
  const porMes = new Map<string, MesSinFactura>()
  for (const mes of rangoMeses(
    propias[0].fecha.slice(0, 7),
    propias[propias.length - 1].fecha.slice(0, 7)
  )) {
    porMes.set(mes, {
      mes,
      totalCentimos: 0,
      porConcepto: Object.fromEntries(conceptos.map((c) => [c, 0])),
      n: 0,
    })
  }
  for (const a of propias) {
    const fila = porMes.get(a.fecha.slice(0, 7))
    if (!fila) continue
    fila.n += 1
    fila.totalCentimos += a.gastoIrpfCentimos
    fila.porConcepto[codigoConcepto(a.concepto)] += a.gastoIrpfCentimos
  }
  const meses = [...porMes.values()]
  const porEjercicio = new Map<number, EjercicioSinFactura>()
  for (const fila of meses) {
    const ejercicio = Number(fila.mes.slice(0, 4))
    const e = porEjercicio.get(ejercicio) ?? {
      ejercicio,
      n: 0,
      totalCentimos: 0,
      mesesConAnotacion: 0,
    }
    e.n += fila.n
    e.totalCentimos += fila.totalCentimos
    if (fila.n > 0) e.mesesConAnotacion += 1
    porEjercicio.set(ejercicio, e)
  }
  return { conceptos, meses, ejercicios: [...porEjercicio.values()] }
}

export const CARPETA_JUSTIFICANTES = "originales/gastos-sin-factura"

const CONCEPTOS_CON_BIEN = ["621", "622", "680", "681", "682"]

export type BorradorGastoPuntual = {
  ejercicio: string
  fecha: string
  epigrafe: string
  concepto: string
  importe: string
  descripcion: string
}

export type PedidoGastoPuntual = {
  tipo: "sin_factura"
  ejercicio: string
  descripcion: string
  gasto: {
    fecha_operacion: string
    epigrafe: string
    concepto: string
    importe: string
  }
}

export function extensionJustificante(nombre: string) {
  const extension = nombre.slice(nombre.lastIndexOf(".")).toLowerCase()
  return [".pdf", ".png", ".jpg", ".jpeg"].includes(extension)
    ? extension
    : null
}

export function destinoJustificante(fecha: string, nombre: string, id: string) {
  return `${CARPETA_JUSTIFICANTES}/${fecha}-${id}${extensionJustificante(nombre) ?? ""}`
}

function decimal(texto: string) {
  const valor = texto.trim()
  if (!/^(?:0|[1-9]\d*)(?:[.,]\d{1,2})?$/.test(valor)) return null
  const [entero, centimos = ""] = valor.replace(",", ".").split(".")
  const resultado = `${entero}.${centimos.padEnd(2, "0")}`
  return resultado === "0.00" ? null : resultado
}

// revisarGastoPuntual comprueba lo que el servidor rechazaría y forma el pedido de «lroe/preparar» sin los
// justificantes, que se añaden después de subirlos.
export function revisarGastoPuntual(
  borrador: BorradorGastoPuntual,
  ficheros: string[]
): { errores: string[]; pedido?: PedidoGastoPuntual } {
  const errores: string[] = []
  if (
    !/^\d{4}-\d{2}-\d{2}$/.test(borrador.fecha) ||
    borrador.fecha.slice(0, 4) !== borrador.ejercicio
  )
    errores.push(`La fecha tiene que ser del ejercicio ${borrador.ejercicio}.`)
  if (!/^\d{1,7}$/.test(borrador.epigrafe.trim()))
    errores.push("El epígrafe son solo cifras.")
  const concepto = borrador.concepto.trim()
  if (!concepto) errores.push("Elige el concepto del gasto.")
  else if (CONCEPTOS_CON_BIEN.includes(concepto))
    errores.push(
      `El concepto ${concepto} necesita la referencia de un bien, que un gasto sin factura no lleva.`
    )
  const importe = decimal(borrador.importe)
  if (!importe)
    errores.push(
      "Escribe el importe con hasta dos decimales; no puede ser cero."
    )
  const descripcion = borrador.descripcion.trim()
  if (!descripcion || [...descripcion].length > 250)
    errores.push(
      "Describe qué compraste, a quién y cómo lo pagaste (hasta 250 caracteres)."
    )
  if (ficheros.length === 0)
    errores.push(
      "Adjunta al menos un justificante: el resguardo de la compra o el cargo del pago."
    )
  else if (ficheros.length > 10)
    errores.push("Como mucho diez justificantes por gasto.")
  else if (ficheros.some((nombre) => !extensionJustificante(nombre)))
    errores.push("Los justificantes son PDF, PNG o JPEG.")
  if (errores.length > 0 || !importe) return { errores }
  return {
    errores,
    pedido: {
      tipo: "sin_factura",
      ejercicio: borrador.ejercicio,
      descripcion,
      gasto: {
        fecha_operacion: borrador.fecha,
        epigrafe: borrador.epigrafe.trim(),
        concepto,
        importe,
      },
    },
  }
}
