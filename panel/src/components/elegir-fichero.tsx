import { useRef, type ReactNode } from "react"
import { FileUp } from "lucide-react"

import { Button } from "@/components/ui/button"

// ElegirFichero abre el selector del sistema con un botón propio, para no depender del texto que pone el navegador.
export function ElegirFichero({
  children,
  accept,
  multiple = false,
  disabled = false,
  onElegir,
}: {
  children: ReactNode
  accept: string
  multiple?: boolean
  disabled?: boolean
  onElegir: (ficheros: File[]) => void
}) {
  const entrada = useRef<HTMLInputElement>(null)
  return (
    <>
      <input
        ref={entrada}
        type="file"
        className="sr-only"
        tabIndex={-1}
        aria-hidden
        accept={accept}
        multiple={multiple}
        onChange={(evento) => {
          const elegidos = [...(evento.target.files ?? [])]
          evento.target.value = ""
          if (elegidos.length > 0) onElegir(elegidos)
        }}
      />
      <Button
        type="button"
        variant="outline"
        className="self-start"
        disabled={disabled}
        onClick={() => entrada.current?.click()}
      >
        <FileUp />
        {children}
      </Button>
    </>
  )
}
