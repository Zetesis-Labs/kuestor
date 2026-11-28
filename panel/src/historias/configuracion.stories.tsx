import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Configuración",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const Perfil: Historia = {
  name: "Perfil",
  args: PANTALLAS.perfil,
}

export const PerfilObligaciones: Historia = {
  name: "Perfil: obligaciones",
  args: PANTALLAS.perfilObligaciones,
}

export const PerfilCalendarios: Historia = {
  name: "Perfil: calendarios",
  args: PANTALLAS.perfilCalendarios,
}

export const Conexiones: Historia = {
  name: "Conexiones y actualización",
  args: PANTALLAS.conexiones,
}

export const ConexionesCambiarCertificado: Historia = {
  name: "Conexiones: cambiar el certificado",
  args: PANTALLAS.conexionesCambiarCertificado,
}

export const Antecedentes: Historia = {
  name: "Antecedentes fiscales",
  args: PANTALLAS.antecedentes,
}

export const AntecedentesPeriodos: Historia = {
  name: "Antecedentes: períodos registrados",
  args: PANTALLAS.antecedentesPeriodos,
}

export const AntecedentesConfirmaciones: Historia = {
  name: "Antecedentes: confirmaciones registradas",
  args: PANTALLAS.antecedentesConfirmaciones,
}
