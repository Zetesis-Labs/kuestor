import { useRef, useState } from "react"
import { RefreshCw, Upload } from "lucide-react"

import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { postJson, SIN_SESION } from "@/lib/api"
import { datosCambiados } from "@/lib/importar"
import {
  CARPETAS,
  componerDestino,
  cuerpoSubida,
  destinoValido,
  formatearBytes,
  type RespuestaSubida,
} from "@/lib/subida"

async function subir(destino: string, fichero: File) {
  const respuesta = await fetch("/ficheros/subir", {
    method: "POST",
    headers: { "X-Archivo-Panel": "1" },
    credentials: "same-origin",
    body: cuerpoSubida(destino, fichero),
  })
  if (respuesta.status === 401) window.dispatchEvent(new Event(SIN_SESION))
  if (!respuesta.ok) {
    throw new Error(
      (await respuesta.text()).trim() || `HTTP ${respuesta.status}`
    )
  }
  return (await respuesta.json()) as RespuestaSubida
}

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function ImportarAhora({ refresh }: { refresh: () => void }) {
  const [importando, setImportando] = useState(false)
  const [lineas, setLineas] = useState<string[]>([])
  const [fallo, setFallo] = useState<string | null>(null)

  const importar = async () => {
    setImportando(true)
    setFallo(null)
    setLineas([])
    try {
      const resultado = await postJson<{ resumen: string[] }>("importar", {})
      setLineas(resultado.resumen)
      if (datosCambiados(resultado.resumen)) {
        refresh()
      }
    } catch (error) {
      setFallo(mensaje(error))
    } finally {
      setImportando(false)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <Button
        variant="outline"
        size="sm"
        className="w-fit"
        disabled={importando}
        onClick={() => void importar()}
      >
        <RefreshCw className={importando ? "animate-spin" : undefined} />
        {importando ? "Importando…" : "Importar ahora"}
      </Button>
      {fallo && <span className="text-sm text-destructive">{fallo}</span>}
      {lineas.map((linea) => (
        <span key={linea} className="text-sm">
          {linea}
        </span>
      ))}
    </div>
  )
}

export function SubidaView({ refresh }: { refresh: () => void }) {
  const [carpeta, setCarpeta] = useState(CARPETAS[0].destino)
  const [extra, setExtra] = useState("")
  const [fichero, setFichero] = useState<File | null>(null)
  const [subiendo, setSubiendo] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<RespuestaSubida | null>(null)
  const selector = useRef<HTMLInputElement>(null)

  const destino = componerDestino(carpeta, extra)
  const valido = destinoValido(destino)

  const enviar = async () => {
    if (!fichero || !valido) return
    setSubiendo(true)
    setFallo(null)
    setHecho(null)
    try {
      setHecho(await subir(destino, fichero))
      setFichero(null)
      if (selector.current) selector.current.value = ""
    } catch (error) {
      setFallo(mensaje(error))
    } finally {
      setSubiendo(false)
    }
  }

  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <div className="flex flex-wrap items-end gap-3">
          <label className="flex flex-col gap-1.5 text-sm">
            Carpeta
            <Select value={carpeta} onValueChange={setCarpeta}>
              <SelectTrigger className="w-72">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {CARPETAS.map((opcion) => (
                  <SelectItem key={opcion.destino} value={opcion.destino}>
                    {opcion.etiqueta}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>
          <label className="flex flex-col gap-1.5 text-sm">
            Subcarpeta o nombre (opcional)
            <Input
              value={extra}
              onChange={(event) => setExtra(event.target.value)}
              placeholder="2025/ o nombre.pdf"
              className="w-64"
            />
          </label>
          <label className="flex flex-col gap-1.5 text-sm">
            Fichero
            <Input
              ref={selector}
              type="file"
              className="w-72"
              onChange={(event) => setFichero(event.target.files?.[0] ?? null)}
            />
          </label>
          <Button
            disabled={!fichero || !valido || subiendo}
            onClick={() => void enviar()}
          >
            <Upload />
            {subiendo ? "Subiendo…" : "Subir"}
          </Button>
        </div>
        <p className="text-sm text-muted-foreground">
          Destino: <span className="font-mono">{destino}</span>
          {destino.endsWith("/") && " (con el nombre del fichero)"}
        </p>
        {fallo && (
          <Alert variant="destructive">
            <AlertDescription>{fallo}</AlertDescription>
          </Alert>
        )}
        {hecho && (
          <Alert>
            <AlertDescription className="flex flex-col gap-2">
              <span>
                Subido a <span className="font-mono">{hecho.ruta}</span> (
                {formatearBytes(hecho.bytes)}).
              </span>
              <span>
                Aparecerá en el archivo tras la siguiente importación.
              </span>
              <ImportarAhora refresh={refresh} />
            </AlertDescription>
          </Alert>
        )}
      </CardContent>
    </Card>
  )
}
