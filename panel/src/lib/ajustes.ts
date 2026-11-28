import { toCents } from "./importes.ts"

export type Cambio = { campo: string; antes: string; despues: string }

export type AjusteLinea = { linea: number; campos: Record<string, string> }

export type Ajuste = {
  clave: string
  invertir_signo?: boolean
  fecha_recepcion?: string
  fecha_operacion?: string
  correccion?: boolean
  importe_total?: string
  lineas?: AjusteLinea[]
  nota?: string
}

export type Factura = {
  emisor: string
  id: string
  pais?: string
  serie: string
  numero: string
  expedicion: string
  recepcion: string
  operacion?: string
  tipo: string
  descripcion: string
  total: string
}

export type EstadoAjuste =
  "sin_ajuste" | "pendiente" | "aplicado" | "no_vale" | "sin_factura"

export type FacturaAjustable = {
  clave: string
  huella?: string
  estado_lroe?: string
  factura: Factura
  lineas: Record<string, string>[]
  ajuste: Ajuste | null
  estado: EstadoAjuste
  cambios: Cambio[]
  motivo?: string
  avisos: string[]
}

export type Revision = {
  ejercicio: string
  consulta: string
  fichero: string
  facturas: FacturaAjustable[]
  ajustables: string[]
  completables: string[]
  opciones: Record<string, Record<string, string>>
}

export const ETIQUETA_CAMPO: Record<string, string> = {
  BaseImponible: "Base imponible",
  Epigrafe: "Epígrafe",
  BienAfectoIRPFYOIVA: "Bien afecto o de inversión",
  Concepto: "Concepto del IRPF",
  ReferenciaBien: "Referencia del bien",
  OperacionEnRecargoDeEquivalenciaORegimenSimplificado:
    "Recargo de equivalencia o régimen simplificado",
  CuotaIVADeducible: "IVA deducible",
  ImporteGastoIRPF: "Gasto en el IRPF",
  TipoImpositivo: "Tipo de IVA",
  CuotaIVASoportada: "IVA soportado",
  FechaRecepcion: "Fecha de recepción",
  FechaOperacion: "Fecha de operación",
}

export const ETIQUETA_ESTADO: Record<EstadoAjuste, string> = {
  sin_ajuste: "Sin ajuste",
  pendiente: "Pendiente",
  aplicado: "Aplicado",
  no_vale: "No vale",
  sin_factura: "Sin factura",
}

const DECIMALES = new Set([
  "CuotaIVADeducible",
  "ImporteGastoIRPF",
  "CuotaIVASoportada",
  "TipoImpositivo",
  "BaseImponible",
  "CuotaRecargoEquivalencia",
  "ImporteTotalFactura",
])

// normalizar deja un valor como lo pide el LROE: los importes y el tipo con punto y dos decimales, aunque se
// escriban con coma o con separador de miles; lo que no es un número se deja para que el servidor diga qué falla.
export function normalizar(campo: string, valor: string) {
  const texto = valor.trim()
  if (!DECIMALES.has(campo) || texto === "") return texto
  const numero = texto.includes(",")
    ? texto.replaceAll(".", "").replace(",", ".")
    : texto
  const partes = /^(-?)(\d+)(?:\.(\d{1,2}))?$/.exec(numero)
  if (!partes) return texto
  return `${partes[1]}${partes[2]}.${(partes[3] ?? "").padEnd(2, "0")}`
}

function editables(
  revision: Pick<Revision, "ajustables" | "completables">,
  linea: Record<string, string>
) {
  return [
    ...revision.ajustables,
    ...revision.completables.filter((campo) => !(campo in linea)),
  ]
}

function ajusteDeLinea(factura: FacturaAjustable, indice: number) {
  return (
    factura.ajuste?.lineas?.find((linea) => linea.linea === indice + 1)
      ?.campos ?? {}
  )
}

// valoresIniciales es el formulario de cada línea: lo anotado con el ajuste encima, solo en los campos que se
// pueden ajustar o, si faltan, completar.
export function valoresIniciales(
  factura: FacturaAjustable,
  revision: Pick<Revision, "ajustables" | "completables">
) {
  return factura.lineas.map((linea, indice) => {
    const ajuste = ajusteDeLinea(factura, indice)
    return Object.fromEntries(
      editables(revision, linea).map((campo) => [
        campo,
        campo in ajuste ? ajuste[campo] : (linea[campo] ?? ""),
      ])
    )
  })
}

// pedidoDeAjuste convierte el formulario en lo que se guarda: cada línea con todos sus campos editables, para que el
// servidor decida qué cambia de lo anotado.
export function pedidoDeAjuste(
  formulario: Record<string, string>[]
): AjusteLinea[] {
  return formulario.map((campos, indice) => ({
    linea: indice + 1,
    campos: Object.fromEntries(
      Object.entries(campos).map(([campo, valor]) => [
        campo,
        normalizar(campo, valor),
      ])
    ),
  }))
}

export type FechasAjuste = { recepcion: string; operacion: string }

export function fechasIniciales(factura: FacturaAjustable): FechasAjuste {
  return {
    recepcion: factura.ajuste?.fecha_recepcion ?? factura.factura.recepcion,
    operacion:
      factura.ajuste?.fecha_operacion ?? factura.factura.operacion ?? "",
  }
}

function periodoDeFechas(fechas: FechasAjuste) {
  const fecha =
    fechas.operacion > fechas.recepcion ? fechas.operacion : fechas.recepcion
  if (!fechaValida(fecha)) return "—"
  return `${Math.ceil(Number(fecha.slice(5, 7)) / 3)}T ${fecha.slice(0, 4)}`
}

function fechaValida(fecha: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(fecha)) return false
  const valor = new Date(`${fecha}T00:00:00Z`)
  return (
    !Number.isNaN(valor.getTime()) && valor.toISOString().slice(0, 10) === fecha
  )
}

export function revisarFechas(
  factura: FacturaAjustable,
  fechas: FechasAjuste,
  ejercicio: string
) {
  const originales = {
    recepcion: factura.factura.recepcion,
    operacion: factura.factura.operacion ?? "",
  }
  const cambia =
    fechas.recepcion !== originales.recepcion ||
    fechas.operacion !== originales.operacion
  let error: string | null = null
  if (cambia) {
    if (
      !fechaValida(fechas.recepcion) ||
      (fechas.operacion !== "" && !fechaValida(fechas.operacion))
    ) {
      error = "Indica fechas válidas; la fecha de recepción es obligatoria."
    } else if (fechas.recepcion < factura.factura.expedicion) {
      error =
        "La recepción de la factura no puede ser anterior a su expedición."
    } else if (fechas.recepcion.slice(0, 4) !== ejercicio) {
      error = "Este ajuste no permite trasladar la factura a otro ejercicio."
    }
  }
  return {
    antes: periodoDeFechas(originales),
    despues: periodoDeFechas(fechas),
    cambia,
    error,
  }
}

export function pedidoCompletoDeAjuste(
  factura: FacturaAjustable,
  formulario: Record<string, string>[],
  fechas: FechasAjuste,
  nota: string,
  ejercicio: string,
  importes?: { correccion: boolean; importeTotal: string }
): Ajuste {
  const revision = revisarFechas(factura, fechas, ejercicio)
  if (revision.error) throw new Error(revision.error)
  if (revision.cambia && !nota.trim())
    throw new Error("Indica el motivo y la fuente de las fechas corregidas.")
  const lineas = formulario.map((campos, indice) => {
    if (importes?.correccion) return campos
    const resultado = { ...campos }
    for (const campo of [
      "BaseImponible",
      "TipoImpositivo",
      "CuotaIVASoportada",
    ]) {
      if (campo in factura.lineas[indice]) delete resultado[campo]
    }
    return resultado
  })
  const total = importes?.correccion
    ? normalizar("ImporteTotalFactura", importes.importeTotal)
    : ""
  if (importes?.correccion) {
    if (!nota.trim())
      throw new Error("Indica el motivo de la corrección de importes.")
    if (!/^-?\d{1,12}\.\d{2}$/.test(total))
      throw new Error("Indica un total decimal válido.")
    let suma = 0
    for (let indice = 0; indice < factura.lineas.length; indice++) {
      const linea = { ...factura.lineas[indice], ...lineas[indice] }
      for (const campo of [
        "BaseImponible",
        "CuotaIVASoportada",
        "CuotaRecargoEquivalencia",
      ]) {
        const valor = normalizar(campo, linea[campo] ?? "")
        if (valor && !/^-?\d{1,12}\.\d{2}$/.test(valor))
          throw new Error(
            `${ETIQUETA_CAMPO[campo] ?? campo}: importe decimal inválido.`
          )
        suma += toCents(valor || null)
      }
      const tipo = normalizar("TipoImpositivo", linea.TipoImpositivo ?? "")
      if (tipo && !/^\d{1,3}\.\d{2}$/.test(tipo))
        throw new Error("Tipo de IVA inválido.")
    }
    if (Math.abs(toCents(total) - suma) > 100)
      throw new Error(
        "El total no cuadra con las bases, cuotas soportadas y recargo de las líneas."
      )
  }
  return {
    ...factura.ajuste,
    clave: factura.clave,
    lineas: pedidoDeAjuste(lineas),
    ...(importes
      ? { correccion: importes.correccion, importe_total: total }
      : {}),
    nota: nota.trim(),
    fecha_recepcion:
      factura.ajuste?.fecha_recepcion !== undefined ||
      fechas.recepcion !== factura.factura.recepcion
        ? fechas.recepcion
        : undefined,
    fecha_operacion:
      factura.ajuste?.fecha_operacion !== undefined ||
      fechas.operacion !== (factura.factura.operacion ?? "")
        ? fechas.operacion
        : undefined,
  }
}

function lineasResultantes(factura: FacturaAjustable) {
  return factura.lineas.map((linea, indice) => {
    const resultado = { ...linea, ...ajusteDeLinea(factura, indice) }
    return Object.fromEntries(
      Object.entries(resultado).filter(([, valor]) => valor !== "")
    )
  })
}

function distintos(valores: string[]) {
  return [...new Set(valores.filter(Boolean))].join(", ")
}

// columnas resume cómo queda la factura con su ajuste: conceptos y bienes de sus líneas y la suma en céntimos del
// gasto en el IRPF y del IVA deducible.
export function columnas(factura: FacturaAjustable) {
  const lineas = lineasResultantes(factura)
  return {
    concepto: distintos(lineas.map((linea) => linea.Concepto ?? "")),
    irpf: lineas.reduce(
      (total, linea) => total + toCents(linea.ImporteGastoIRPF ?? null),
      0
    ),
    bien: distintos(
      lineas.map((linea) =>
        linea.BienAfectoIRPFYOIVA && linea.BienAfectoIRPFYOIVA !== "N"
          ? `${linea.BienAfectoIRPFYOIVA} ${linea.ReferenciaBien ?? ""}`.trim()
          : ""
      )
    ),
    deducible: lineas.reduce(
      (total, linea) => total + toCents(linea.CuotaIVADeducible ?? null),
      0
    ),
    epigrafe: distintos(lineas.map((linea) => linea.Epigrafe ?? "")),
  }
}

export function resumenAjustes(facturas: FacturaAjustable[]) {
  return {
    pendientes: facturas.filter((f) => f.estado === "pendiente").length,
    aplicados: facturas.filter((f) => f.estado === "aplicado").length,
    noValen: facturas.filter(
      (f) => f.estado === "no_vale" || f.estado === "sin_factura"
    ).length,
    avisos: facturas.filter((f) => f.avisos.length > 0).length,
  }
}

export type FiltroAjustes = "todas" | "pendientes" | "avisos"

export function filtrarAjustes(
  facturas: FacturaAjustable[],
  filtro: FiltroAjustes
) {
  if (filtro === "pendientes")
    return facturas.filter(
      (f) =>
        f.estado === "pendiente" ||
        f.estado === "no_vale" ||
        f.estado === "sin_factura"
    )
  if (filtro === "avisos") return facturas.filter((f) => f.avisos.length > 0)
  return facturas
}

export function nombreDeAjustes(ejercicio: string, hoy: Date) {
  const mes = String(hoy.getMonth() + 1).padStart(2, "0")
  const dia = String(hoy.getDate()).padStart(2, "0")
  return `ajustes-${ejercicio}-${mes}${dia}`
}

export function textoOpcion(valor: string, opciones?: Record<string, string>) {
  if (!valor) return "—"
  const descripcion = opciones?.[valor]
  return descripcion ? `${valor} · ${descripcion}` : valor
}

// momentoDeConsulta lee la fecha y la hora de la carpeta de una consulta guardada del LROE.
export function momentoDeConsulta(ruta: string) {
  const partes = /(\d{4})-(\d{2})-(\d{2})T(\d{2})(\d{2})\d{2}$/.exec(ruta)
  if (!partes) return ruta
  return `${partes[3]}/${partes[2]}/${partes[1]} ${partes[4]}:${partes[5]}`
}
