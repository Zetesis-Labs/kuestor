export type Pairing =
  | "numero"
  | "numero_compartido"
  | "numero_aproximado"
  | "numero_en_el_texto"
  | "copia_identica"
  | "identidad_factura_recibida"
  | "expediente_alta_factura_recibida"
  | "justificante_gasto_sin_factura"

export type OriginalDocument = {
  fuente: string
  emparejamiento: Pairing
  copia_de?: string
}

export type Origin = {
  fuente: string
  fila: number
}

export type LroeRecord = {
  id: string
  tipo: "gasto" | "ingreso" | "bien"
  fecha: string
  fecha_iva?: string
  serie: string | null
  numero: string | null
  estado_lroe: string
  origen: Origin
  campos_origen: Record<string, string>
  documentos_originales?: OriginalDocument[]
}

export type TaxDocument = {
  id: string
  fuente: string
  ejercicio_catalogado: number | null
  modelo_catalogado?: string
  periodo_catalogado?: string | null
  clase_documental: string
  estado_segun_catalogo?: string
  registro_segun_catalogo?: string | null
  importes_segun_catalogo?: Record<string, string | null>
  campos_catalogo?: Record<string, string>
  observaciones?: string
  evidencia_asistencia: string[]
  casillas?: Record<string, string | { pagina: number | null; valor: string }[]>
  extraccion_casillas?: string
  valores_sin_casilla?: number
  validacion?: {
    modelo: string
    cumple: boolean
    reglas: {
      regla: string
      declarado: string | null
      calculado: string
      cumple: boolean
    }[]
  } | null
}

export type Source = {
  ruta: string
  tipo?: string
  sha256?: string
  detalle?: string
}

export type Sources = Record<string, Source>

export type YearSummary = {
  ejercicio: number
  lroe: Partial<Record<"gasto" | "ingreso" | "bien", number>>
  documentos_catalogados: number
  archivos: {
    lroe: string
    documentos: string
    iva: string
  }
}

export type Dataset = { ruta: string; grupo: string }

export type ImportIndex = {
  inventario: string
  ultima: string
  anterior: string | null
  informe: string
  informes: string[]
}

export type DataIndex = {
  corte_exportaciones: string
  importaciones: ImportIndex
  perfil: string
  estado_vigente: string
  fuentes: string
  ejercicios: YearSummary[]
  documentos_sin_ejercicio: string
  documentos_nas: string
  envios_lroe: string
  conjuntos: Dataset[]
  limites: string[]
}

export type TaxState = {
  actualizado_el?: string
  iva?: {
    ultimo_periodo_verificado?: string
    estado?: string
    resultado?: string
    importe_eur?: string
    fecha_presentacion?: string
  }
  irpf?: {
    ultimo_ejercicio_liquidado_documentado?: number
    estado?: string
    resultado?: string
    importe_eur?: string
  }
  pendientes_para_futuras_declaraciones?: {
    id: string
    prioridad?: string
    estado?: string
    accion?: string
  }[]
}

export type ViewerFile = { label: string; ruta: string }

export type ViewerRequest = {
  title: string
  description?: string
  data?: unknown
  files: ViewerFile[]
  review?: { objeto: "anotacion"; clave: string }
  ficha?: { record: LroeRecord; ejercicio: number }
}
