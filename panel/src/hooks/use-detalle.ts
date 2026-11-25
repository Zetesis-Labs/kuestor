import { useState } from "react"

import { guardarDetalle, leerDetalle } from "@/lib/detalle"

// useDetalle guarda en el navegador si el visitante abre o cierra un bloque de detalle, para que siga como lo dejó.
export function useDetalle(clave: string, porDefecto = false) {
  const [abierto, setAbierto] = useState(() => leerDetalle(clave, porDefecto))
  const cambiar = (valor: boolean) => {
    setAbierto(valor)
    guardarDetalle(clave, valor)
  }
  return [abierto, cambiar] as const
}
