import type {
  LroeRecord,
  OriginalDocument,
  Sources,
  ViewerRequest,
} from "./types.ts"

const BASE = /^(D\.Fact\.: Sujeta no exenta\.)?Base imponible \d+$/
const VAT =
  /^(Cuota IVA soportada|D\.Fact\.: Sujeta no exenta\.Cuota impuesto) \d+$/

export function spanishAmount(value: string | undefined) {
  if (!value) return null
  const normalized = value
    .replace("€", "")
    .replaceAll(".", "")
    .replace(",", ".")
    .trim()
  return /^-?\d+(\.\d+)?$/.test(normalized) ? normalized : null
}

function sum(fields: Record<string, string>, pattern: RegExp) {
  const values = Object.entries(fields)
    .filter(([key]) => pattern.test(key))
    .map(([, value]) => spanishAmount(value))
    .filter((value): value is string => value !== null)
  if (!values.length) return null
  const cents = values.reduce(
    (total, value) => total + Math.round(Number(value) * 100),
    0
  )
  return (cents / 100).toFixed(2)
}

export function lroeSummary(record: LroeRecord) {
  const fields = record.campos_origen
  return {
    number:
      [record.serie, record.numero].filter(Boolean).join(" ") ||
      fields["Referencia bien"] ||
      "—",
    counterpart:
      fields["Apellidos y Nombre o Razón Social Emisor"] ??
      fields["Apellidos y Nombre o Razón Social Destinatario"] ??
      fields["Descripción"] ??
      null,
    base: sum(fields, BASE),
    vat: sum(fields, VAT),
    total: spanishAmount(fields["Importe total"]),
  }
}

// lroeKey identifica una anotación igual que tratamientos.ClaveAnotacion en Go.
export function lroeKey(record: LroeRecord) {
  const field = (key: string) => (record.campos_origen[key] ?? "").trim()
  return [
    record.tipo,
    field("ID Emisor"),
    field("ID Destinatario"),
    field("Serie factura"),
    field("Número factura"),
    field("Referencia bien"),
    record.fecha,
  ].join("|")
}

export function claveAjusteFactura(record: LroeRecord): string | null {
  if (record.tipo !== "gasto" || !record.numero?.trim() || !record.fecha) {
    return null
  }
  const campo = (clave: string) => (record.campos_origen[clave] ?? "").trim()
  const emisor = campo("ID Emisor")
  if (!emisor) return null
  return [
    "2.1",
    emisor,
    campo("Serie factura"),
    campo("Número factura") || record.numero.trim(),
    record.fecha,
  ].join("|")
}

export type EstadoEnvioFactura = {
  estado: string
  real: string | null
  solo_pruebas?: boolean
  conciliacion?: { resultado: "coincide" | "difiere" }
}

export type ResultadoEnvioFactura = {
  real?: {
    registros?: {
      id: string
      estado: string
      codigo: string
      descripcion: string
    }[]
    verificacion?: { discrepancias: { clave: string }[] }
  } | null
}

export function estadoEnvioFactura(
  envio: EstadoEnvioFactura,
  detalle: ResultadoEnvioFactura,
  clave: string
): string {
  if (envio.estado === "retirado")
    return "Expediente retirado; consulta los hechos anteriores en su historial"
  if (envio.estado === "sin_respuesta")
    return "Envío real sin respuesta; resultado incierto hasta consultar el LROE"
  if (envio.solo_pruebas)
    return "Expediente solo de pruebas; no se envía al LROE real"
  if (
    detalle.real?.verificacion?.discrepancias.some(
      (item) => item.clave === clave
    )
  )
    return "Enviado; la comprobación detectó diferencias"
  if (
    envio.estado === "confirmado_por_consulta" &&
    envio.conciliacion?.resultado === "coincide"
  )
    return "Confirmado por consulta; sin acuse recuperado"
  const registrado = detalle.real?.registros?.find((item) => item.id === clave)
  if (registrado) {
    const comprobado = detalle.real?.verificacion !== undefined
    if (registrado.estado === "AceptadoConErrores")
      return comprobado
        ? `Aceptado con errores y comprobado: ${registrado.codigo} ${registrado.descripcion}`
        : `Aceptado con errores: ${registrado.codigo} ${registrado.descripcion}`
    if (registrado.estado === "Correcto")
      return comprobado
        ? "Enviado y comprobado"
        : "Resultado del envío real: Correcto; falta comprobar el libro"
    return `Resultado real: ${registrado.estado} ${registrado.codigo} ${registrado.descripcion}`.trim()
  }
  if (envio.real) return "Enviado; revisar el resultado de esta factura"
  return "Preparado; aún no enviado al LROE real"
}

// facturasEnlazadas da para el visor un PDF por contenido distinto, la factura primero. Las copias
// idénticas (la del lote, la bajada de Holded, la del NAS) se devuelven aparte en copias.
export function facturasEnlazadas(
  record: { documentos_originales?: OriginalDocument[] },
  sources: Sources
) {
  const documentos = record.documentos_originales ?? []
  const enlazados = new Set(documentos.map((document) => document.fuente))
  const vistos = new Set<string>()
  const files: { label: string; ruta: string }[] = []
  const copias: string[] = []
  const justificantes: string[] = []
  for (const document of documentos) {
    const source = sources[document.fuente]
    if (!source) continue
    const contenido = source.sha256 ?? document.fuente
    const esCopia =
      vistos.has(contenido) ||
      (document.emparejamiento === "copia_identica" &&
        document.copia_de !== undefined &&
        enlazados.has(document.copia_de))
    if (esCopia) {
      copias.push(source.ruta)
      continue
    }
    vistos.add(contenido)
    if (document.emparejamiento === "justificante_gasto_sin_factura") {
      justificantes.push(source.ruta)
      continue
    }
    files.push({
      label: files.length === 0 ? "Factura" : "Otro PDF",
      ruta: source.ruta,
    })
  }
  for (const [i, ruta] of justificantes.entries())
    files.push({ label: `Justificante ${i + 1}`, ruta })
  return { files, copias }
}

function textoCopias(copias: string[]) {
  if (copias.length === 0) return ""
  if (copias.length === 1) return ` · copia idéntica en ${copias[0]}`
  return ` · ${copias.length} copias idénticas: ${copias.join(", ")}`
}

export function lroeViewer(
  record: LroeRecord,
  sources: Sources,
  ejercicio?: number
): ViewerRequest {
  const { number, counterpart } = lroeSummary(record)
  const ruta = sources[record.origen.fuente]?.ruta ?? ""
  const pdfs = facturasEnlazadas(record, sources)
  return {
    title: `${counterpart ?? "LROE"} · ${number}`,
    description: `${ruta}, fila ${record.origen.fila}${textoCopias(pdfs.copias)}`,
    data: { estado: record.estado_lroe, ...record.campos_origen },
    files: [...pdfs.files, { label: "Exportación LROE", ruta }],
    review: { objeto: "anotacion", clave: lroeKey(record) },
    ...(ejercicio === undefined ? {} : { ficha: { record, ejercicio } }),
  }
}

export type Esperada = { regla: string; mes: string; estado: string }

export type Expediente = {
  estado: string
  pruebas: string | null
  ensayo_valido?: string | null
  subcapitulo?: string
  requiere_verificacion?: boolean
  solo_pruebas?: boolean
  verificacion_pruebas?: number | null
}

export function ejerciciosDeFaltas(faltas: Pick<Esperada, "mes">[]) {
  const years = faltas.map((falta) => falta.mes.slice(0, 4))
  return [...new Set(years)].filter((year) => /^\d{4}$/.test(year)).sort()
}

function slug(text: string) {
  return text
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
}

export function nombrePropuesto(
  faltas: Pick<Esperada, "regla" | "mes">[],
  hoy: Date
) {
  const first = faltas[0]
  const year = ejerciciosDeFaltas(faltas)[0] ?? String(hoy.getFullYear())
  const rule = first ? slug(first.regla) : ""
  return [rule || "expediente", year].join("-")
}

// bloqueoReal dice por qué un expediente no puede ir todavía al LROE real, o null si puede.
export function bloqueoReal(expediente: Expediente): string | null {
  if (expediente.solo_pruebas)
    return "Es la semilla del ensayo: solo va al entorno de pruebas."
  if (expediente.estado === "retirado") return "Retirado: no se envía."
  if (expediente.estado !== "preparado") return "Ya se envió al LROE real."
  if (expediente.ensayo_valido) return null
  if (!(expediente.pruebas ?? "").trim().startsWith("Correcto"))
    return "Antes hay que probarlo en pruebas y que responda Correcto."
  if (
    (expediente.requiere_verificacion ?? expediente.subcapitulo === "2.1") &&
    expediente.verificacion_pruebas !== 0
  ) {
    const nombre = expediente.subcapitulo === "2.1" ? "factura" : "anotación"
    const cantidad = expediente.verificacion_pruebas ?? 0
    return expediente.verificacion_pruebas
      ? `La verificación en pruebas encontró ${cantidad} ${nombre}${cantidad === 1 ? "" : expediente.subcapitulo === "2.1" ? "s" : "es"} que no ${cantidad === 1 ? "quedó" : "quedaron"} como se ${cantidad === 1 ? "envió" : "enviaron"}.`
      : `Falta verificar en pruebas que cada ${nombre} quedó como se envió.`
  }
  return null
}

export function puedeEnviarReal(expediente: Expediente) {
  return bloqueoReal(expediente) === null
}

export type Subcapitulo = "1.1" | "2.1" | "2.2" | "3"

export type Anotacion = {
  id: string
  tipo: LroeRecord["tipo"]
  fecha: string
  subcapitulo: Subcapitulo
  numero: string
  contraparte: string | null
  nif: string | null
  concepto: string | null
  correcta: boolean
  baseCentimos: number
  cuotaCentimos: number
  deducibleCentimos: number
  retencionCentimos: number
  gastoIrpfCentimos: number
  totalCentimos: number
}

const DEDUCIBLE = /^Cuota IVA deducible \d+$/
const GASTO_IRPF = /^Importe gasto IRPF \d+$/
const CONCEPTO = /^Concepto \d+$/

export function centimos(value: string | undefined) {
  const amount = spanishAmount(value)
  return amount === null ? 0 : Math.round(Number(amount) * 100)
}

function sumaCentimos(fields: Record<string, string>, pattern: RegExp) {
  return Object.entries(fields)
    .filter(([key]) => pattern.test(key))
    .reduce((total, [, value]) => total + centimos(value), 0)
}

export function subcapituloDe(record: LroeRecord): Subcapitulo {
  if (record.tipo === "ingreso") return "1.1"
  if (record.tipo === "bien") return "3"
  const declarado = record.campos_origen["Subcapítulo"] ?? ""
  if (declarado.startsWith("2.2")) return "2.2"
  if (declarado.startsWith("2.1")) return "2.1"
  return record.campos_origen["Número factura"] === undefined &&
    Object.keys(record.campos_origen).some((key) => CONCEPTO.test(key))
    ? "2.2"
    : "2.1"
}

export function anotacion(record: LroeRecord): Anotacion {
  const fields = record.campos_origen
  const { number, counterpart } = lroeSummary(record)
  const subcapitulo = subcapituloDe(record)
  const conceptos = Object.entries(fields)
    .filter(([key]) => CONCEPTO.test(key))
    .map(([, value]) => value.trim())
    .filter(Boolean)
  return {
    id: record.id,
    tipo: record.tipo,
    fecha: record.fecha,
    subcapitulo,
    numero: number,
    contraparte: subcapitulo === "2.2" ? (conceptos[0] ?? null) : counterpart,
    nif:
      (record.tipo === "ingreso"
        ? fields["ID Destinatario"]
        : fields["ID Emisor"]
      )?.trim() || null,
    concepto: conceptos[0] ?? null,
    correcta: record.estado_lroe === "Correcto",
    baseCentimos: sumaCentimos(fields, BASE),
    cuotaCentimos: sumaCentimos(fields, VAT),
    deducibleCentimos: sumaCentimos(fields, DEDUCIBLE),
    retencionCentimos: centimos(fields["Retención soportada"]),
    gastoIrpfCentimos: sumaCentimos(fields, GASTO_IRPF),
    totalCentimos: centimos(fields["Importe total"]),
  }
}

// claveEsperada identifica un gasto sin factura como la anotación esperada de una regla recurrente: subcapítulo,
// fecha, epígrafe, código del concepto y línea.
export function claveEsperada(record: LroeRecord): string | null {
  if (subcapituloDe(record) !== "2.2") return null
  const f = record.campos_origen
  const concepto = (f["Concepto 1"] ?? "").split(" - ")[0].trim()
  return [
    "2.2",
    record.fecha,
    (f["Actividad 1"] ?? "").trim(),
    concepto,
    (f["Línea 1"] ?? "").trim(),
  ].join("|")
}

// faltaPdf dice si una factura emitida o recibida en vigor no tiene PDF enlazado, como tratamientos.sinPDF en Go.
export function faltaPdf(record: LroeRecord) {
  return (
    record.tipo !== "bien" &&
    !!record.numero?.trim() &&
    record.estado_lroe !== "Anulado" &&
    !record.documentos_originales?.length
  )
}
