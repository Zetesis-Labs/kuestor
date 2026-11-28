import { useState } from "react"

export const TAMANO_PAGINA = 100

export function usePagina<T>(elementos: T[], tamano = TAMANO_PAGINA) {
  const [limite, setLimite] = useState(tamano)
  const visibles = elementos.slice(0, limite)
  const restantes = Math.max(0, elementos.length - limite)
  return {
    visibles,
    restantes,
    mostrarMas: () => setLimite((actual) => actual + tamano),
    reiniciar: () => setLimite(tamano),
  }
}
