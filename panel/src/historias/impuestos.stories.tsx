import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Impuestos",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const Iva: Historia = {
  name: "IVA (303 y 390)",
  args: PANTALLAS.iva,
}

export const IvaTrimestreEnfocado: Historia = {
  name: "IVA: un trimestre enfocado",
  args: PANTALLAS.ivaTrimestreEnfocado,
}

export const IvaCasillaACasilla: Historia = {
  name: "IVA: casilla a casilla",
  args: PANTALLAS.ivaCasillaACasilla,
}

export const IvaComoSeCalcula: Historia = {
  name: "IVA: cómo se calcula",
  args: PANTALLAS.ivaComoSeCalcula,
}

export const IvaBorradorOficial: Historia = {
  name: "IVA: borrador oficial",
  args: PANTALLAS.ivaBorradorOficial,
}

export const IvaBorradorPendiente: Historia = {
  name: "IVA: borrador oficial pendiente de recogida",
  args: PANTALLAS.ivaBorradorPendiente,
}

export const IvaBorradorRecogido: Historia = {
  name: "IVA: borrador oficial recogido y comparado",
  args: PANTALLAS.ivaBorradorRecogido,
}

export const IvaDeUnEjercicioCerrado: Historia = {
  name: "IVA de un ejercicio cerrado",
  args: PANTALLAS.ivaDeUnEjercicioCerrado,
}

export const Intracomunitarias: Historia = {
  name: "Intracomunitarias (349)",
  args: PANTALLAS.intracomunitarias,
}

export const IntracomunitariasConOperaciones: Historia = {
  name: "349 con operaciones",
  args: PANTALLAS.intracomunitariasConOperaciones,
}

export const IntracomunitariasModalidad: Historia = {
  name: "349: modalidad de la declaración",
  args: PANTALLAS.intracomunitariasModalidad,
}

export const IntracomunitariasAdicionales: Historia = {
  name: "349: operaciones adicionales y rectificaciones",
  args: PANTALLAS.intracomunitariasAdicionales,
}

export const Expedientes: Historia = {
  name: "Expedientes",
  args: PANTALLAS.expedientes,
}

export const ExpedientesConCifras: Historia = {
  name: "Expedientes con cifras",
  args: PANTALLAS.expedientesConCifras,
}

export const ExpedientesCriterio: Historia = {
  name: "Expedientes: cómo se deduce el estado",
  args: PANTALLAS.expedientesCriterio,
}

export const ExpedientesDeUnEjercicioCerrado: Historia = {
  name: "Expedientes de un ejercicio cerrado",
  args: PANTALLAS.expedientesDeUnEjercicioCerrado,
}

export const ExpedienteVerificado: Historia = {
  name: "Expediente verificado y pagado",
  args: PANTALLAS.expedienteVerificado,
}

export const ExpedienteVerificadoLoPresentado: Historia = {
  name: "Expediente verificado: lo presentado",
  args: PANTALLAS.expedienteVerificadoLoPresentado,
}

export const ExpedienteVerificadoHistorial: Historia = {
  name: "Expediente verificado: historial",
  args: PANTALLAS.expedienteVerificadoHistorial,
}

export const ExpedientePendienteDeContraste: Historia = {
  name: "Expediente con el contraste pendiente",
  args: PANTALLAS.expedientePendienteDeContraste,
}

export const ExpedientePreparado: Historia = {
  name: "Expediente preparado",
  args: PANTALLAS.expedientePreparado,
}

export const ExpedienteCalculo: Historia = {
  name: "Expediente: cálculo",
  args: PANTALLAS.expedienteCalculo,
}

export const ExpedienteLoPresentado: Historia = {
  name: "Expediente: lo presentado",
  args: PANTALLAS.expedienteLoPresentado,
}

export const ExpedienteDatosDeLosFicheros: Historia = {
  name: "Expediente: datos para generar los ficheros",
  args: PANTALLAS.expedienteDatosDeLosFicheros,
}

export const ExpedienteHistorial: Historia = {
  name: "Expediente: historial",
  args: PANTALLAS.expedienteHistorial,
}

export const ExpedienteCerrar: Historia = {
  name: "Expediente: cerrar",
  args: PANTALLAS.expedienteCerrar,
}

export const ExpedienteEnCurso: Historia = {
  name: "Expediente en curso",
  args: PANTALLAS.expedienteEnCurso,
}

export const ExpedienteCerrado: Historia = {
  name: "Expediente cerrado",
  args: PANTALLAS.expedienteCerrado,
}

export const ExpedienteReabrir: Historia = {
  name: "Expediente: reabrir",
  args: PANTALLAS.expedienteReabrir,
}

export const ExpedienteFueraDeLaAgenda: Historia = {
  name: "Expediente fuera de la agenda",
  args: PANTALLAS.expedienteFueraDeLaAgenda,
}

export const ExpedienteDeIntracomunitarias: Historia = {
  name: "Expediente del 349",
  args: PANTALLAS.expedienteDeIntracomunitarias,
}
