import { useState } from "react"

import { useAcceso } from "@/components/sesion"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { useLoad } from "@/hooks/use-json"
import { obligadoActivo } from "@/lib/acceso"
import { borrarInterpretacion, leerInterpretacion } from "@/lib/api"

export function esOriginal(ruta: string) {
  if (
    ruta.startsWith("originales/lroe/servicio/") ||
    ruta.startsWith("originales/lroe/envios/")
  )
    return false
  return ruta.startsWith("originales/") || ruta.startsWith("facturas-")
}

export function InterpretacionDocumento({ ruta }: { ruta: string }) {
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const [vez, setVez] = useState(0)
  const [borrando, setBorrando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const { data, error } = useLoad(
    () => leerInterpretacion(ruta),
    `interpretacion:${ruta}:${vez}`
  )

  if (error)
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  if (!data) return null

  const borrar = async () => {
    setBorrando(true)
    setFallo(null)
    try {
      await borrarInterpretacion(ruta)
      setVez((n) => n + 1)
    } catch (reason) {
      setFallo((reason as Error).message)
    } finally {
      setBorrando(false)
    }
  }

  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle>Lo que un agente entendió de este documento</CardTitle>
        <CardDescription>
          Lo escribió {data.autor.agente} por {data.autor.correo} el{" "}
          {new Date(data.escrita_el).toLocaleString("es-ES", {
            dateStyle: "long",
            timeStyle: "short",
          })}
          . No es una fuente ni acredita nada: compruébalo con el documento.
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <p className="text-sm whitespace-pre-wrap">{data.texto}</p>
        {rol && rol !== "lectura" && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="self-start"
            disabled={borrando}
            onClick={borrar}
          >
            Borrar la interpretación
          </Button>
        )}
        {fallo && <p className="text-sm text-destructive">{fallo}</p>}
      </CardContent>
    </Card>
  )
}
