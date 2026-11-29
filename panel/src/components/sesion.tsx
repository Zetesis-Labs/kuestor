import { createContext, useContext, type ReactNode } from "react"
import { LogOut } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  etiquetaObligado,
  etiquetaUsuario,
  necesitaSelector,
  type Sesion,
} from "@/lib/acceso"

type Acceso = {
  sesion: Sesion
  elegirObligado: (id: string) => void
  salir: () => void
}

const AccesoContext = createContext<Acceso | null>(null)

export function useAcceso() {
  const acceso = useContext(AccesoContext)
  if (!acceso) throw new Error("useAcceso fuera de AccesoProvider")
  return acceso
}

export function AccesoProvider({
  value,
  children,
}: {
  value: Acceso
  children: ReactNode
}) {
  return (
    <AccesoContext.Provider value={value}>{children}</AccesoContext.Provider>
  )
}

export function BarraSesion({ fila = false }: { fila?: boolean }) {
  const acceso = useContext(AccesoContext)
  if (!acceso) return null
  const { sesion, elegirObligado, salir } = acceso

  return (
    <div
      className={
        fila
          ? "flex flex-wrap items-center justify-end gap-3"
          : "flex flex-col gap-2 px-2"
      }
    >
      <span
        className={
          fila
            ? "mr-auto truncate text-sm font-medium"
            : "truncate text-sm font-medium"
        }
      >
        {etiquetaUsuario(sesion)}
      </span>
      {necesitaSelector(sesion) && (
        <Select value={sesion.obligado_activo} onValueChange={elegirObligado}>
          <SelectTrigger
            size="sm"
            className={fila ? "w-64" : "w-full"}
            aria-label="Obligado"
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {sesion.obligados.map((item) => (
              <SelectItem key={item.id} value={item.id}>
                {etiquetaObligado(item)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      )}
      <Button
        variant={fila ? "ghost" : "outline"}
        size="sm"
        className="justify-start"
        onClick={salir}
      >
        <LogOut />
        Salir
      </Button>
    </div>
  )
}
