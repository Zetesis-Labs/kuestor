import { useEffect, useState } from "react"
import { Bot } from "lucide-react"

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { olvidarAutorizacion, type SolicitudDeAgente } from "@/lib/agentes"
import { decidirSobreAgente, solicitudDeAgente } from "@/lib/api"

export function AutorizarAgente({
  consulta,
  correo,
  alTerminar,
}: {
  consulta: string
  correo: string
  alTerminar: () => void
}) {
  const [solicitud, setSolicitud] = useState<SolicitudDeAgente | null>(null)
  const [fallo, setFallo] = useState<string | null>(null)
  const [decidiendo, setDecidiendo] = useState(false)

  useEffect(() => {
    let vigente = true
    solicitudDeAgente(consulta)
      .then((respuesta) => vigente && setSolicitud(respuesta))
      .catch(
        (error: unknown) =>
          vigente &&
          setFallo(error instanceof Error ? error.message : String(error))
      )
    return () => {
      vigente = false
    }
  }, [consulta])

  const decidir = async (permitir: boolean) => {
    setDecidiendo(true)
    setFallo(null)
    try {
      const destino = await decidirSobreAgente(consulta, permitir)
      olvidarAutorizacion()
      window.location.assign(destino)
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
      setDecidiendo(false)
    }
  }

  return (
    <div className="flex min-h-svh items-center justify-center p-6">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-xl">
            <Bot aria-hidden className="size-5" />
            {solicitud
              ? `«${solicitud.cliente}» quiere actuar como tú en Kuestor`
              : "Un agente quiere actuar como tú en Kuestor"}
          </CardTitle>
          <CardDescription>Has entrado como {correo}.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-3 text-sm">
          {!solicitud && !fallo && <Skeleton className="h-24 w-full" />}
          {solicitud && !solicitud.valida && (
            <Alert variant="destructive">
              <AlertTitle>La petición de este agente no es válida</AlertTitle>
              <AlertDescription>
                Vuelve al programa: recibirá el motivo. Si se repite, quita el
                conector y vuelve a añadirlo.
              </AlertDescription>
            </Alert>
          )}
          {solicitud?.valida && (
            <>
              <p>
                Verá y hará lo mismo que tú en el panel, con tu rol en cada
                obligado. No podrá enviar nada al LROE real, ni subir el
                certificado ni tocar su contraseña.
              </p>
              <p>
                Al decidir volverás a{" "}
                <span className="font-mono">{solicitud.vuelve_a}</span>. Si no
                es el programa que acabas de conectar, no lo permitas.
              </p>
              <p className="text-muted-foreground">
                Puedes retirarle el acceso cuando quieras en Conexiones ›
                Agentes.
              </p>
            </>
          )}
          {fallo && (
            <Alert variant="destructive">
              <AlertTitle>No se ha podido completar la autorización</AlertTitle>
              <AlertDescription>{fallo}</AlertDescription>
            </Alert>
          )}
        </CardContent>
        <CardFooter className="flex justify-end gap-2">
          {fallo && !solicitud ? (
            <Button variant="outline" onClick={alTerminar}>
              Ir al panel
            </Button>
          ) : solicitud && !solicitud.valida ? (
            <Button disabled={decidiendo} onClick={() => void decidir(false)}>
              Volver al programa
            </Button>
          ) : (
            <>
              <Button
                variant="outline"
                disabled={!solicitud || decidiendo}
                onClick={() => void decidir(false)}
              >
                No permitir
              </Button>
              <Button
                disabled={!solicitud || decidiendo}
                onClick={() => void decidir(true)}
              >
                {decidiendo ? "Volviendo…" : "Permitir"}
              </Button>
            </>
          )}
        </CardFooter>
      </Card>
    </div>
  )
}
