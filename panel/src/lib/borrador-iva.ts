export type ModeloBorradorIVA = "303" | "390"
export type PeriodoBorradorIVA = "1T" | "2T" | "3T" | "AN"

export type ComparacionBorradorIVA = {
  casilla: string
  campo: string
  oficial: string | null
  simulado: string | null
  diferencia: string | null
  unidad?: "euros" | "porcentaje"
  estado:
    | "coincide"
    | "difiere"
    | "sin_dato_oficial"
    | "sin_calculo"
    | "comparacion_pendiente"
    | "importe_invalido"
}

export type BorradorOficialIVA = {
  estado:
    | "sin_solicitud"
    | "solicitando"
    | "pendiente"
    | "recogido"
    | "error"
    | "sin_respuesta"
  modelo: ModeloBorradorIVA
  ejercicio: string
  periodo: PeriodoBorradorIVA
  id_solicitud?: string
  solicitado_en?: string
  disponible_desde?: string
  recogido_en?: string
  corte_lroe?: string
  calculo_incompleto?: boolean
  resuelto?: boolean
  fuente?: string
  comparaciones: ComparacionBorradorIVA[]
  error_codigo?: string
  mensaje?: string
}
