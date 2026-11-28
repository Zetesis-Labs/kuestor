// datosCambiados dice si el resumen de «Importar ahora» trae datos nuevos que hay que volver a leer: una importación
// nueva o los mismos datos regenerados con el criterio actual.
export function datosCambiados(resumen: string[]) {
  return resumen.some(
    (linea) =>
      linea.startsWith("Importación del") ||
      linea.startsWith("Datos regenerados")
  )
}
