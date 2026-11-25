function conElemento(ruta: string, elemento: string) {
  return `${ruta}/${encodeURIComponent(elemento)}`
}

export const RUTAS = {
  inicio: "#/2026/inicio",
  ejercicioCerrado: "#/2025/inicio",
  anotaciones: "#/2026/libro/lroe",
  fichaDeFacturaEmitida: conElemento(
    "#/2026/libro/lroe",
    "ingreso||F00000003|F2026|009||2026-06-28"
  ),
  fichaDeFacturaRecibida: conElemento(
    "#/2026/libro/lroe",
    "gasto|B00000014|||INF-2026-0311||2026-04-09"
  ),
  resumenPorMes: "#/2026/libro/trimestres",
  clientesYProveedores: "#/2026/libro/resumen",
  anadirFacturas: "#/2026/libro/recibidas",
  envios: "#/2026/libro/envios",
  pendientesDeRevisar: "#/2026/discrepancias/cola",
  cambiosAlActualizar: "#/2026/discrepancias/importacion",
  iva: "#/2026/declaraciones/iva",
  intracomunitarias: "#/2026/declaraciones/349",
  expedientes: "#/2026/declaraciones/expedientes",
  expedienteCerrado: conElemento(
    "#/2026/declaraciones/expedientes",
    "303|2026|3T"
  ),
  expedienteEnCurso: conElemento(
    "#/2026/declaraciones/expedientes",
    "390|2026|ANUAL"
  ),
  declaracionesYJustificantes: "#/2026/archivo/declaraciones",
  archivoDeDocumentos: "#/2026/archivo/nas",
  datosYFuentes: "#/2026/archivo/datos",
  anadirDocumento: "#/2026/archivo/subir",
  perfil: "#/2026/configuracion/perfil",
  conexiones: "#/2026/configuracion/conexiones",
  antecedentes: "#/2026/configuracion/antecedentes",
} as const
