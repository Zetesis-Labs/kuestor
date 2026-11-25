import type { Meta, StoryObj } from "@storybook/react-vite"

import { Pantalla, prepararPantalla } from "./pantalla"
import { RUTAS } from "./rutas"

const meta = {
  title: "Pantallas",
  component: Pantalla,
  tags: ["!autodocs"],
  parameters: { layout: "fullscreen" },
  beforeEach: ({ args }) => prepararPantalla(args),
} satisfies Meta<typeof Pantalla>

export default meta

type Historia = StoryObj<typeof meta>

export const Entrada: Historia = {
  args: { ruta: "#/", sinSesion: true },
}

export const EntradaConProveedorDeIdentidad: Historia = {
  name: "Entrada con proveedor de identidad",
  args: { ruta: "#/", sinSesion: true, proveedor: "Acceso de ejemplo" },
}

export const Inicio: Historia = { args: { ruta: RUTAS.inicio } }

export const EjercicioCerrado: Historia = {
  name: "Inicio de un ejercicio cerrado",
  args: { ruta: RUTAS.ejercicioCerrado },
}

export const Anotaciones: Historia = {
  name: "Libro · Anotaciones",
  args: { ruta: RUTAS.anotaciones },
}

export const FichaDeFacturaEmitida: Historia = {
  name: "Libro · Ficha de una factura emitida",
  args: { ruta: RUTAS.fichaDeFacturaEmitida },
}

export const FichaDeFacturaRecibida: Historia = {
  name: "Libro · Ficha de una factura recibida",
  args: { ruta: RUTAS.fichaDeFacturaRecibida },
}

export const ResumenPorMes: Historia = {
  name: "Libro · Resumen por mes",
  args: { ruta: RUTAS.resumenPorMes },
}

export const ClientesYProveedores: Historia = {
  name: "Libro · Clientes y proveedores",
  args: { ruta: RUTAS.clientesYProveedores },
}

export const AnadirFacturas: Historia = {
  name: "Libro · Añadir facturas",
  args: { ruta: RUTAS.anadirFacturas },
}

export const Envios: Historia = {
  name: "Libro · Envíos a Hacienda",
  args: { ruta: RUTAS.envios },
}

export const Iva: Historia = {
  name: "Impuestos · IVA (303 y 390)",
  args: { ruta: RUTAS.iva },
}

export const Intracomunitarias: Historia = {
  name: "Impuestos · Intracomunitarias (349)",
  args: { ruta: RUTAS.intracomunitarias },
}

export const Expedientes: Historia = {
  name: "Impuestos · Expedientes",
  args: { ruta: RUTAS.expedientes },
}

export const ExpedienteCerrado: Historia = {
  name: "Impuestos · Expediente cerrado",
  args: { ruta: RUTAS.expedienteCerrado },
}

export const ExpedienteEnCurso: Historia = {
  name: "Impuestos · Expediente en curso",
  args: { ruta: RUTAS.expedienteEnCurso },
}

export const PendientesDeRevisar: Historia = {
  name: "Revisiones · Pendientes de revisar",
  args: { ruta: RUTAS.pendientesDeRevisar },
}

export const CambiosAlActualizar: Historia = {
  name: "Revisiones · Cambios al actualizar",
  args: { ruta: RUTAS.cambiosAlActualizar },
}

export const DeclaracionesYJustificantes: Historia = {
  name: "Documentos · Declaraciones y justificantes",
  args: { ruta: RUTAS.declaracionesYJustificantes },
}

export const ArchivoDeDocumentos: Historia = {
  name: "Documentos · Archivo de documentos",
  args: { ruta: RUTAS.archivoDeDocumentos },
}

export const DatosYFuentes: Historia = {
  name: "Documentos · Datos y fuentes",
  args: { ruta: RUTAS.datosYFuentes },
}

export const AnadirDocumento: Historia = {
  name: "Documentos · Añadir documento",
  args: { ruta: RUTAS.anadirDocumento },
}

export const Perfil: Historia = {
  name: "Configuración · Perfil",
  args: { ruta: RUTAS.perfil },
}

export const Conexiones: Historia = {
  name: "Configuración · Conexiones y actualización",
  args: { ruta: RUTAS.conexiones },
}

export const Antecedentes: Historia = {
  name: "Configuración · Antecedentes fiscales",
  args: { ruta: RUTAS.antecedentes },
}
