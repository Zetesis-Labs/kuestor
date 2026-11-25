import type { Meta, StoryObj } from "@storybook/react-vite"

import { HISTORIA_DE_PANTALLA, Pantalla } from "./pantalla"
import { PANTALLAS } from "./pantallas"

const meta = {
  title: "Pantallas/Facturas y gastos",
  ...HISTORIA_DE_PANTALLA,
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const Anotaciones: Historia = {
  name: "Anotaciones del libro",
  args: PANTALLAS.anotaciones,
}

export const AnotacionesFiltradas: Historia = {
  name: "Anotaciones filtradas",
  args: PANTALLAS.anotacionesFiltradas,
}

export const AnotacionQueNoConsta: Historia = {
  name: "Anotación que no consta",
  args: PANTALLAS.anotacionQueNoConsta,
}

export const FichaDeFacturaEmitida: Historia = {
  name: "Ficha de una factura emitida",
  args: PANTALLAS.fichaDeFacturaEmitida,
}

export const FichaDatosDeOrigen: Historia = {
  name: "Ficha: datos de origen",
  args: PANTALLAS.fichaDatosDeOrigen,
}

export const FichaExportacion: Historia = {
  name: "Ficha: exportación del LROE",
  args: PANTALLAS.fichaExportacion,
}

export const FichaRevision: Historia = {
  name: "Ficha: revisión",
  args: PANTALLAS.fichaRevision,
}

export const FichaRevisionConNota: Historia = {
  name: "Ficha: marcar como pendiente",
  args: PANTALLAS.fichaRevisionConNota,
}

export const FichaDeFacturaRecibida: Historia = {
  name: "Ficha de una factura recibida",
  args: PANTALLAS.fichaDeFacturaRecibida,
}

export const FichaDeGastoSinFactura: Historia = {
  name: "Ficha de un gasto sin factura",
  args: PANTALLAS.fichaDeGastoSinFactura,
}

export const FichaDeBien: Historia = {
  name: "Ficha de un bien",
  args: PANTALLAS.fichaDeBien,
}

export const ResumenPorMes: Historia = {
  name: "Resumen por mes",
  args: PANTALLAS.resumenPorMes,
}

export const ClientesYProveedores: Historia = {
  name: "Clientes y proveedores",
  args: PANTALLAS.clientesYProveedores,
}

export const AnadirFacturas: Historia = {
  name: "Añadir facturas",
  args: PANTALLAS.anadirFacturas,
}

export const Envios: Historia = {
  name: "Envíos a Hacienda",
  args: PANTALLAS.envios,
}

export const LibroDeUnEjercicioCerrado: Historia = {
  name: "Resumen por mes de un ejercicio cerrado",
  args: PANTALLAS.libroDeUnEjercicioCerrado,
}
