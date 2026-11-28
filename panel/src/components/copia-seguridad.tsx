import { useEffect, useState } from "react"
import { Download } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  disponibilidadCopia,
  prepararCopia,
  type DisponibilidadCopia,
} from "@/lib/api"
import { problemaDeContrasena } from "@/lib/copia"

export function CopiaSeguridad() {
  const [estado, setEstado] = useState<DisponibilidadCopia | null>(null)
  const [fallo, setFallo] = useState<string | null>(null)
  const [contrasena, setContrasena] = useState("")
  const [repetida, setRepetida] = useState("")
  const [preparando, setPreparando] = useState(false)
  const [pedida, setPedida] = useState(false)

  useEffect(() => {
    let vigente = true
    disponibilidadCopia()
      .then((respuesta) => {
        if (vigente) setEstado(respuesta)
      })
      .catch((error: unknown) => {
        if (vigente)
          setFallo(error instanceof Error ? error.message : String(error))
      })
    return () => {
      vigente = false
    }
  }, [])

  const descargar = async () => {
    if (!estado) return
    const problema = problemaDeContrasena(contrasena, repetida, estado.minimo)
    if (problema) {
      setFallo(problema)
      return
    }
    setPreparando(true)
    setFallo(null)
    setPedida(false)
    try {
      const descarga = await prepararCopia(contrasena)
      setContrasena("")
      setRepetida("")
      setPedida(true)
      window.location.assign(descarga)
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
    } finally {
      setPreparando(false)
    }
  }

  return (
    <Card className="lg:col-span-2">
      <CardHeader>
        <CardTitle>Copia de seguridad</CardTitle>
        <p className="text-sm text-muted-foreground">
          Toda la instalación en un fichero cifrado con tu contraseña: la base,
          los documentos y el certificado. Se restaura en un servidor o en la
          aplicación de escritorio.
        </p>
      </CardHeader>
      <CardContent className="flex flex-col items-start gap-3 text-sm">
        {estado && !estado.disponible && (
          <p className="text-muted-foreground">{estado.motivo}</p>
        )}
        {estado?.disponible && (
          <form
            className="grid w-full max-w-xl gap-3 sm:grid-cols-2"
            onSubmit={(evento) => {
              evento.preventDefault()
              void descargar()
            }}
          >
            <label className="flex flex-col gap-1">
              Contraseña de la copia
              <Input
                type="password"
                autoComplete="new-password"
                value={contrasena}
                onChange={(evento) => setContrasena(evento.target.value)}
              />
            </label>
            <label className="flex flex-col gap-1">
              Repítela
              <Input
                type="password"
                autoComplete="new-password"
                value={repetida}
                onChange={(evento) => setRepetida(evento.target.value)}
              />
            </label>
            <p className="text-muted-foreground sm:col-span-2">
              Al menos {estado.minimo} caracteres. Guárdala bien: sin ella la
              copia no se puede abrir, y nadie puede recuperarla.
            </p>
            <div className="sm:col-span-2">
              <Button type="submit" variant="outline" disabled={preparando}>
                <Download />
                {preparando ? "Preparando…" : "Descargar copia"}
              </Button>
            </div>
          </form>
        )}
        {fallo && (
          <p role="alert" className="text-destructive">
            {fallo}
          </p>
        )}
        {pedida && (
          <p role="status">
            La descarga empieza en cuanto el servidor termina de cifrar la
            copia; con muchos documentos tarda un rato.
          </p>
        )}
      </CardContent>
    </Card>
  )
}
