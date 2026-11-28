import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Inicio",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const Inicio: Historia = {
  name: "Inicio",
  args: PANTALLAS.inicio,
}

export const InicioDetalleDeTrimestre: Historia = {
  name: "Detalle de un trimestre",
  args: PANTALLAS.inicioDetalleDeTrimestre,
}

export const InicioIvaEnCifras: Historia = {
  name: "El IVA en cifras",
  args: PANTALLAS.inicioIvaEnCifras,
}

export const InicioCalendario: Historia = {
  name: "Calendario de vencimientos",
  args: PANTALLAS.inicioCalendario,
}

export const InicioAntecedentes: Historia = {
  name: "Última actualización y antecedentes",
  args: PANTALLAS.inicioAntecedentes,
}

export const EjercicioCerrado: Historia = {
  name: "Un ejercicio cerrado",
  args: PANTALLAS.ejercicioCerrado,
}

export const Buscador: Historia = {
  name: "Buscador",
  args: PANTALLAS.buscador,
}

export const BuscadorConResultados: Historia = {
  name: "Buscador con resultados",
  args: PANTALLAS.buscadorConResultados,
}

export const BuscadorSinResultados: Historia = {
  name: "Buscador sin resultados",
  args: PANTALLAS.buscadorSinResultados,
}
