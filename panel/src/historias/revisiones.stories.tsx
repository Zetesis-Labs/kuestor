import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Revisiones",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const PendientesDeRevisar: Historia = {
  name: "Pendientes de revisar",
  args: PANTALLAS.pendientesDeRevisar,
}

export const RevisionDecision: Historia = {
  name: "Tomar una decisión",
  args: PANTALLAS.revisionDecision,
}

export const RevisionCompleta: Historia = {
  name: "Todo, con filtros y acciones en bloque",
  args: PANTALLAS.revisionCompleta,
}

export const CambiosAlActualizar: Historia = {
  name: "Cambios al actualizar",
  args: PANTALLAS.cambiosAlActualizar,
}

export const CambiosExportaciones: Historia = {
  name: "Cambios al actualizar: exportaciones",
  args: PANTALLAS.cambiosExportaciones,
}
