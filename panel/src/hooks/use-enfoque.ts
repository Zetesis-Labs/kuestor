import { useCallback, useEffect, useRef } from "react"

export function useEnfoque(activo: boolean) {
  const nodo = useRef<HTMLElement | null>(null)
  const hecho = useRef(false)
  useEffect(() => {
    if (!activo) {
      hecho.current = false
      return
    }
    if (hecho.current || !nodo.current) return
    hecho.current = true
    nodo.current.scrollIntoView({ block: "center", behavior: "smooth" })
  }, [activo])
  return useCallback((elemento: HTMLElement | null) => {
    nodo.current = elemento
  }, [])
}

export const CLASE_ENFOCADO = "ring-2 ring-foreground/60 ring-offset-2 ring-offset-background"
