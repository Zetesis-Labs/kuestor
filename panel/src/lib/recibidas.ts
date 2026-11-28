export type Rectificativa = {
  codigo: string
  tipo: string
  base_rectificada?: string
  cuota_rectificada?: string
  rectificadas: { serie: string; numero: string; fecha: string }[]
}

export type FacturaRecibida = {
  emisor_nif?: string
  emisor_pais?: string
  emisor_tipo_id?: string
  emisor_id?: string
  emisor_nombre: string
  serie: string
  numero: string
  fecha_expedicion: string
  fecha_operacion: string
  fecha_recepcion: string
  tipo_factura: string
  rectificativa?: Rectificativa
  descripcion: string
  clave: string
  importe_total: string
  lineas: Record<string, string>[]
  nota?: string
}

export type FacturaEntrada = {
  ruta: string
  sha256: string
  revision: string
  ejercicio: string
  factura: FacturaRecibida | null
  expediente: string
  estado: string
  clave: string
}

const CAMPOS_DECIMALES = new Set([
  "BaseImponible",
  "TipoImpositivo",
  "CuotaIVASoportada",
  "CuotaIVADeducible",
  "ImporteGastoIRPF",
])

export function normalizarImporte(valor: string) {
  const texto = valor.trim()
  if (!texto) return ""
  if (
    texto.includes(",") &&
    !/^-?(?:\d+|\d{1,3}(?:\.\d{3})+)(?:,\d{1,2})?$/.test(texto)
  )
    return texto
  const numero = texto.includes(",")
    ? texto.replaceAll(".", "").replace(",", ".")
    : texto
  const partes = /^(-?)(\d+)(?:\.(\d{1,2}))?$/.exec(numero)
  if (!partes) return texto
  return `${partes[1]}${partes[2]}.${(partes[3] ?? "").padEnd(2, "0")}`
}

export function facturaVacia(): FacturaRecibida {
  return {
    emisor_nif: "",
    emisor_pais: "",
    emisor_tipo_id: "",
    emisor_id: "",
    emisor_nombre: "",
    serie: "",
    numero: "",
    fecha_expedicion: "",
    fecha_operacion: "",
    fecha_recepcion: "",
    tipo_factura: "",
    descripcion: "",
    clave: "",
    importe_total: "",
    lineas: [lineaVacia()],
  }
}

export function lineaVacia(): Record<string, string> {
  return {
    Epigrafe: "",
    BienAfectoIRPFYOIVA: "",
    Concepto: "",
    ReferenciaBien: "",
    InversionSujetoPasivo: "",
    OperacionEnRecargoDeEquivalenciaORegimenSimplificado: "",
    BaseImponible: "",
    TipoImpositivo: "",
    CuotaIVASoportada: "",
    CuotaIVADeducible: "",
    ImporteGastoIRPF: "",
  }
}

export function facturaDesdeEntrada(
  entrada: FacturaRecibida | null
): FacturaRecibida {
  const vacia = facturaVacia()
  if (!entrada) return vacia
  const texto = (valor: unknown) => (typeof valor === "string" ? valor : "")
  const lineas =
    Array.isArray(entrada.lineas) && entrada.lineas.length > 0
      ? entrada.lineas.map((linea) => ({ ...lineaVacia(), ...(linea ?? {}) }))
      : [lineaVacia()]
  const rectificativa = entrada.rectificativa
    ? {
        ...entrada.rectificativa,
        codigo: texto(entrada.rectificativa.codigo),
        tipo: texto(entrada.rectificativa.tipo),
        base_rectificada: texto(entrada.rectificativa.base_rectificada),
        cuota_rectificada: texto(entrada.rectificativa.cuota_rectificada),
        rectificadas:
          Array.isArray(entrada.rectificativa.rectificadas) &&
          entrada.rectificativa.rectificadas.length > 0
            ? entrada.rectificativa.rectificadas.map((original) => ({
                serie: texto(original?.serie),
                numero: texto(original?.numero),
                fecha: texto(original?.fecha),
              }))
            : [{ serie: "", numero: "", fecha: "" }],
      }
    : undefined
  return {
    ...vacia,
    ...entrada,
    emisor_nif: texto(entrada.emisor_nif),
    emisor_pais: texto(entrada.emisor_pais),
    emisor_tipo_id: texto(entrada.emisor_tipo_id),
    emisor_id: texto(entrada.emisor_id),
    emisor_nombre: texto(entrada.emisor_nombre),
    serie: texto(entrada.serie),
    numero: texto(entrada.numero),
    fecha_expedicion: texto(entrada.fecha_expedicion),
    fecha_operacion: texto(entrada.fecha_operacion),
    fecha_recepcion: texto(entrada.fecha_recepcion),
    tipo_factura: texto(entrada.tipo_factura),
    descripcion: texto(entrada.descripcion),
    clave: texto(entrada.clave),
    importe_total: texto(entrada.importe_total),
    nota: texto(entrada.nota),
    rectificativa,
    lineas,
  }
}

export function facturaParaGuardar(factura: FacturaRecibida): FacturaRecibida {
  return {
    ...factura,
    importe_total: normalizarImporte(factura.importe_total),
    rectificativa: factura.rectificativa && {
      ...factura.rectificativa,
      base_rectificada: normalizarImporte(
        factura.rectificativa.base_rectificada ?? ""
      ),
      cuota_rectificada: normalizarImporte(
        factura.rectificativa.cuota_rectificada ?? ""
      ),
    },
    lineas: factura.lineas.map((linea) =>
      Object.fromEntries(
        Object.entries(linea)
          .map(([campo, valor]) => [
            campo,
            CAMPOS_DECIMALES.has(campo)
              ? normalizarImporte(valor)
              : valor.trim(),
          ])
          .filter(([, valor]) => valor !== "")
      )
    ),
  }
}

function centimos(valor: string | undefined): number | null {
  if (!valor) return null
  const normalizado = normalizarImporte(valor)
  const partes = /^(-?)(\d+)\.(\d{2})$/.exec(normalizado)
  if (!partes) return null
  const cantidad = Number(partes[2]) * 100 + Number(partes[3])
  return partes[1] ? -cantidad : cantidad
}

function sumar(lineas: Record<string, string>[], campo: string): number | null {
  const valores = lineas.map((linea) => centimos(linea[campo]))
  return valores.every((valor) => valor !== null)
    ? (valores as number[]).reduce((total, valor) => total + valor, 0)
    : null
}

export function resumenRecibida(factura: FacturaRecibida) {
  const base = sumar(factura.lineas, "BaseImponible")
  const soportado = sumar(factura.lineas, "CuotaIVASoportada")
  const total = centimos(factura.importe_total)
  return {
    base,
    soportado,
    deducible: sumar(factura.lineas, "CuotaIVADeducible"),
    irpf: sumar(factura.lineas, "ImporteGastoIRPF"),
    total,
    cuadra:
      base !== null &&
      soportado !== null &&
      total !== null &&
      base + soportado === total,
  }
}
