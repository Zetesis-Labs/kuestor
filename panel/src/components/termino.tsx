import type { ReactNode } from "react"

import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { termino, type ClaveTermino } from "@/lib/glosario"

export function Termino({
  clave,
  children,
  className = "",
}: {
  clave: ClaveTermino
  children?: ReactNode
  className?: string
}) {
  const t = termino(clave)
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span
          className={`cursor-help underline decoration-dotted decoration-muted-foreground/60 underline-offset-4 ${className}`}
        >
          {children ?? t.nombre}
        </span>
      </TooltipTrigger>
      <TooltipContent>
        <span className="block font-medium">{t.nombre}</span>
        <span className="block text-muted-foreground">{t.texto}</span>
      </TooltipContent>
    </Tooltip>
  )
}
