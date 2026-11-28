import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Documentos",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const DeclaracionesYJustificantes: Historia = {
  name: "Declaraciones y justificantes",
  args: PANTALLAS.declaracionesYJustificantes,
}

export const ArchivoDeDocumentos: Historia = {
  name: "Archivo de documentos",
  args: PANTALLAS.archivoDeDocumentos,
}

export const DatosYFuentes: Historia = {
  name: "Datos y fuentes",
  args: PANTALLAS.datosYFuentes,
}

export const DatosFuentesRegistradas: Historia = {
  name: "Datos y fuentes: fuentes registradas",
  args: PANTALLAS.datosFuentesRegistradas,
}

export const AnadirDocumento: Historia = {
  name: "Añadir documento",
  args: PANTALLAS.anadirDocumento,
}
