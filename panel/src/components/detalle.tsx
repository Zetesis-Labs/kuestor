import type { ReactNode } from "react"

import { useDetalle } from "@/hooks/use-detalle"

// Detalle es la segunda capa de una pantalla: plegada al abrirla y recordada si el visitante la despliega.
export function Detalle({
  clave,
  titulo,
  children,
  className = "",
}: {
  clave: string
  titulo: ReactNode
  children: ReactNode
  className?: string
}) {
  const [abierto, cambiar] = useDetalle(clave)
  return (
    <details
      open={abierto}
      onToggle={(evento) => {
        if (evento.currentTarget.open !== abierto)
          cambiar(evento.currentTarget.open)
      }}
      className={`rounded-md border px-3 py-2 ${className}`}
    >
      <summary className="cursor-pointer text-sm font-medium">{titulo}</summary>
      {abierto && <div className="mt-3">{children}</div>}
    </details>
  )
}
