export type Periodo349 = {
  ejercicio: number
  codigo: string
  trimestral_acreditado?: boolean
  bimestre_truncado?: boolean
  declaracion_no_presentada?: boolean
}

export type Clasificacion349 = {
  clave_operacion: string
  pais: string
  nif_iva: string
  periodo_devengo: Periodo349
  fuente_devengo: string
  rectificacion_id?: string
  periodo_rectificado?: Periodo349
}

export type Candidato349 = {
  rectificativa?: boolean
  tipo?: "gasto" | "ingreso"
  registro_id: string
  fecha: string
  numero: string
  nombre: string
  pais: string
  nif_iva: string
  base: string
}

export type Posible349 = Candidato349 & { motivo: string }

export type RevisionROI349 = {
  estado: "desconocido" | "no_inscrito" | "solicitado" | "inscrito" | "baja"
  comprobado_el: string
  fuente: string
}

export type ResultadoVIES349 = {
  pais: string
  nif_iva: string
  estado: "valido" | "no_valido" | "no_disponible"
  consultado_el: string
  fecha_respuesta: string
  referencia?: string
  motivo?: string
}

export type Revision349 = {
  datos_modelo?: DatosModelo349
  paquete_disponible?: boolean
  pdf_disponible?: boolean
  incidencias_modelo?: { codigo: string; campo: string; mensaje: string }[]
  declaracion?: {
    Operaciones: OperacionPaquete349[] | null
    Rectificaciones: unknown[] | null
    Totales: {
      NumeroOperaciones: number
      NumeroRectificaciones: number
      BaseOperaciones: number
      BaseRectificaciones: number
    }
  }
  borrador: {
    periodo: Periodo349
    candidatos: Candidato349[]
    posibles: Posible349[]
    operaciones: {
      clave_operacion: string
      pais: string
      nif_iva: string
      nombre: string
      base_centimos: number
      registros: string[]
    }[]
    total_centimos: number
    avisos: {
      codigo: string
      registro_id?: string
      mensaje: string
      bloquea: boolean
    }[]
    bloqueado: boolean
  }
  clasificaciones: Record<string, Clasificacion349>
  declarante: {
    nif: string
    nombre: string
    telefono: string
    contacto: string
  }
  huella_libro: string
  huella_revision: string
  clasificaciones_desfasadas: string[]
  revision_roi: RevisionROI349
  perfil_roi?: RevisionROI349
  verificaciones_vies: Record<string, ResultadoVIES349>
}

export const MESES349 = [
  "Enero",
  "Febrero",
  "Marzo",
  "Abril",
  "Mayo",
  "Junio",
  "Julio",
  "Agosto",
  "Septiembre",
  "Octubre",
  "Noviembre",
  "Diciembre",
].map((nombre, i) => ({ codigo: String(i + 1).padStart(2, "0"), nombre }))

export function clasificacionInicial349(
  fila: Candidato349,
  ejercicio: number
): Clasificacion349 {
  return {
    clave_operacion: "",
    pais: fila.pais,
    nif_iva: fila.nif_iva,
    periodo_devengo: { ejercicio, codigo: "" },
    fuente_devengo: "",
  }
}

export type OperadorModelo349 = {
  pais: string
  nif_iva: string
  nombre: string
}
export type DatosOperacion349 = {
  clave_operacion: string
  operador: OperadorModelo349
  base_centimos: number
  sustituto?: OperadorModelo349
}
export type DatosModelo349 = {
  sustitutiva: boolean
  referencia_anterior: string
  motivo: string
  operaciones: { id: string; datos: DatosOperacion349; fuente: string }[]
  rectificaciones: {
    id: string
    periodo: Periodo349
    original: DatosOperacion349
    rectificada: DatosOperacion349
    por_importe: boolean
    por_otros_datos: boolean
    fuente: string
  }[]
}
export type OperacionPaquete349 = {
  Operador: { Pais: string; NIF: string; Nombre: string }
  Clave: string
  Base: number
  Sustituto?: { Pais: string; NIF: string; Nombre: string }
}
export const CLAVES349 = [
  ["A", "Compra de bienes"],
  ["I", "Compra de servicios"],
  ["H", "Entrega tras importación exenta mediante representante"],
  ["M", "Entrega tras importación exenta"],
  ["E", "Entrega de bienes"],
  ["S", "Prestación de servicios"],
  ["T", "Operación triangular"],
  ["R", "Envío de bienes en consigna"],
  ["D", "Devolución de bienes en consigna"],
  ["C", "Cambio de destinatario en consigna"],
] as const

export function datosModeloIniciales349(): DatosModelo349 {
  return {
    sustitutiva: false,
    referencia_anterior: "",
    motivo: "",
    operaciones: [],
    rectificaciones: [],
  }
}
