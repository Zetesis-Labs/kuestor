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

export const FichaConPdf: Historia = {
  name: "Ficha de una factura con su PDF",
  args: PANTALLAS.fichaConPdf,
}

export const FichaElPdfDeLaFactura: Historia = {
  name: "Ficha: el PDF de la factura",
  args: PANTALLAS.fichaElPdfDeLaFactura,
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

export const AnadirFacturaPreparada: Historia = {
  name: "Añadir facturas: alta preparada",
  args: PANTALLAS.anadirFacturaPreparada,
}

export const AnadirFacturaEnviada: Historia = {
  name: "Añadir facturas: ya enviada",
  args: PANTALLAS.anadirFacturaEnviada,
}

export const AnadirFacturaRetirada: Historia = {
  name: "Añadir facturas: expediente retirado",
  args: PANTALLAS.anadirFacturaRetirada,
}

export const FichaConHistorialDeEnvios: Historia = {
  name: "Ficha: historial de envíos de la factura",
  args: PANTALLAS.fichaConHistorialDeEnvios,
}

export const CorregirFacturas: Historia = {
  name: "Corregir facturas",
  args: PANTALLAS.corregirFacturas,
}

export const CorregirFacturasPendientes: Historia = {
  name: "Corregir facturas: pendientes",
  args: PANTALLAS.corregirFacturasPendientes,
}

export const CorregirUnaFactura: Historia = {
  name: "Corregir una factura",
  args: PANTALLAS.corregirUnaFactura,
}

export const CorregirLoteDeAnulaciones: Historia = {
  name: "Corregir facturas: lote de anulaciones",
  args: PANTALLAS.corregirLoteDeAnulaciones,
}

export const CorregirFacturasSinConsulta: Historia = {
  name: "Corregir facturas: sin consulta del LROE",
  args: {
    ruta: PANTALLAS.corregirFacturas.ruta,
    sinConsultaLroe: true,
    pasos: [{ texto: "Todavía no has consultado el LROE" }],
  },
}

export const GastosSinFactura: Historia = {
  name: "Gastos sin factura",
  args: PANTALLAS.gastosSinFactura,
}

export const GastoSinFacturaAbierto: Historia = {
  name: "Un gasto sin factura",
  args: PANTALLAS.gastoSinFacturaAbierto,
}

export const AnadirGastoSinFactura: Historia = {
  name: "Añadir un gasto sin factura",
  args: PANTALLAS.anadirGastoSinFactura,
}

export const GastosSinFacturaSinConsulta: Historia = {
  name: "Gastos sin factura: sin consulta del LROE",
  args: {
    ruta: PANTALLAS.gastosSinFactura.ruta,
    sinConsultaLroe: true,
    pasos: [{ texto: "Todavía no has consultado el LROE" }],
  },
}

export const BienesSinConsulta: Historia = {
  name: "Bienes: sin consulta del LROE",
  args: {
    ruta: PANTALLAS.bienes.ruta,
    sinConsultaLroe: true,
    pasos: [{ texto: "Todavía no has consultado el LROE" }],
  },
}

export const Bienes: Historia = {
  name: "Bienes",
  args: PANTALLAS.bienes,
}

export const BienesMejoras: Historia = {
  name: "Bienes: mejoras (3.2)",
  args: PANTALLAS.bienesMejoras,
}

export const BienAbierto: Historia = {
  name: "Un bien",
  args: PANTALLAS.bienAbierto,
}

export const PrepararAltaDeBien: Historia = {
  name: "Preparar el alta de un bien",
  args: PANTALLAS.prepararAltaDeBien,
}

export const Envios: Historia = {
  name: "Envíos a Hacienda",
  args: PANTALLAS.envios,
}

export const EnvioVerificado: Historia = {
  name: "Envío verificado en el LROE",
  args: PANTALLAS.envioVerificado,
}

export const EnvioDeAnulacion: Historia = {
  name: "Envío de una anulación",
  args: PANTALLAS.envioDeAnulacion,
}

export const EnvioDeLote: Historia = {
  name: "Envío de un lote",
  args: PANTALLAS.envioDeLote,
}

export const EnvioDeModificacion: Historia = {
  name: "Envío de una modificación",
  args: PANTALLAS.envioDeModificacion,
}

export const EnvioDeGastoSinFactura: Historia = {
  name: "Envío de un gasto sin factura",
  args: PANTALLAS.envioDeGastoSinFactura,
}

export const EnvioRetirado: Historia = {
  name: "Envío retirado",
  args: PANTALLAS.envioRetirado,
}

export const EnvioRechazadoEnPruebas: Historia = {
  name: "Envío rechazado en pruebas",
  args: PANTALLAS.envioRechazadoEnPruebas,
}

export const EnvioPreparado: Historia = {
  name: "Envío preparado",
  args: PANTALLAS.envioPreparado,
}

export const EnvioEnsayado: Historia = {
  name: "Envío ensayado, pendiente del real",
  args: PANTALLAS.envioEnsayado,
}

export const EnvioProbarEnPruebas: Historia = {
  name: "Diálogo: probar en pruebas",
  args: PANTALLAS.envioProbarEnPruebas,
}

export const EnvioAlLroeReal: Historia = {
  name: "Diálogo: enviar al LROE real",
  args: PANTALLAS.envioAlLroeReal,
}

export const LibroDeUnEjercicioCerrado: Historia = {
  name: "Resumen por mes de un ejercicio cerrado",
  args: PANTALLAS.libroDeUnEjercicioCerrado,
}
