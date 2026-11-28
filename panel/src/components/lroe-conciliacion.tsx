import { useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { postJson } from "@/lib/api"

export type Conciliacion = {
  momento: string
  resultado: "coincide" | "difiere"
  consultas: string[]
  discrepancias: { clave: string; detalle: string }[]
}

type Resultado = { estado: string; resumen: string; conciliacion: Conciliacion }

export function DialogoConciliacion({
  expediente,
  onClose,
  onConsultado,
}: {
  expediente: { carpeta: string; nombre: string }
  onClose: () => void
  onConsultado: () => void
}) {
  const [contrasena, setContrasena] = useState("")
  const [consultando, setConsultando] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [resultado, setResultado] = useState<Resultado | null>(null)

  const consultar = async () => {
    if (!contrasena || consultando) return
    setConsultando(true)
    setError(null)
    const clave = contrasena
    setContrasena("")
    try {
      const respuesta = await postJson<Resultado>("lroe/conciliar", {
        carpeta: expediente.carpeta,
        contrasena: clave,
      })
      setResultado(respuesta)
      onConsultado()
    } catch (fallo) {
      setError(fallo instanceof Error ? fallo.message : String(fallo))
    } finally {
      setConsultando(false)
    }
  }

  const cerrar = () => {
    if (consultando) return
    setContrasena("")
    onClose()
  }

  return (
    <Dialog
      open
      onOpenChange={(abierto) => {
        if (!abierto) cerrar()
      }}
    >
      <DialogContent className="max-w-lg p-4">
        <form
          className="flex min-h-0 flex-col gap-3 overflow-y-auto text-sm"
          onSubmit={(evento) => {
            evento.preventDefault()
            if (!resultado) void consultar()
          }}
        >
          <DialogTitle>Consultar resultado</DialogTitle>
          <DialogDescription>
            Se consultará el LROE para comparar sus anotaciones con lo enviado.
            Esta acción no vuelve a presentar el expediente.
          </DialogDescription>
          <p className="font-medium">{expediente.nombre}</p>
          <p className="text-muted-foreground">
            La consulta acredita el estado actual del libro; no recupera el
            acuse perdido ni demuestra qué envío produjo ese estado.
          </p>
          {!resultado && (
            <Input
              type="password"
              aria-label="Contraseña del certificado"
              placeholder="Contraseña del certificado"
              autoComplete="off"
              value={contrasena}
              disabled={consultando}
              onChange={(evento) => setContrasena(evento.target.value)}
            />
          )}
          {consultando && <p role="status">Consultando el LROE…</p>}
          {error && (
            <p role="alert" className="whitespace-pre-line text-destructive">
              {error}
            </p>
          )}
          {resultado && (
            <div className="flex flex-col gap-2" role="status">
              <p className="whitespace-pre-line">{resultado.resumen}</p>
              {resultado.conciliacion.discrepancias.length > 0 && (
                <ul className="list-disc pl-4">
                  {resultado.conciliacion.discrepancias.map(
                    (diferencia, indice) => (
                      <li key={`${diferencia.clave}-${indice}`}>
                        <span className="font-mono text-xs">
                          {diferencia.clave}
                        </span>
                        : {diferencia.detalle}
                      </li>
                    )
                  )}
                </ul>
              )}
              <p className="text-muted-foreground">
                El reenvío de este expediente permanece bloqueado.
              </p>
            </div>
          )}
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={consultando}
              onClick={cerrar}
            >
              {resultado ? "Cerrar" : "Cancelar"}
            </Button>
            {!resultado && (
              <Button type="submit" disabled={consultando || !contrasena}>
                {consultando ? "Consultando…" : "Consultar resultado"}
              </Button>
            )}
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}
