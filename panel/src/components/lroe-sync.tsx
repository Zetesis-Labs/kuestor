import { useEffect, useState } from "react"
import { CloudDownload, KeyRound } from "lucide-react"

import { useArchive } from "@/components/archive"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { borrar, fetchJson, postForm, postJson } from "@/lib/api"
import { formatDate } from "@/lib/text"

type Holder = {
  obligado: {
    nif: string
    nombre: string
    apellido1: string
    apellido2: string
  }
  sujeto: string
  emisor: string
  caduca: string
}

export function LroeSync() {
  const { refresh, navigate } = useArchive()
  const [holder, setHolder] = useState<Holder | null | undefined>(undefined)
  const [replacing, setReplacing] = useState(false)
  const [file, setFile] = useState<File | null>(null)
  const [password, setPassword] = useState("")
  const [guardada, setGuardada] = useState(false)
  const [guardar, setGuardar] = useState(false)
  const [running, setRunning] = useState(false)
  const [lines, setLines] = useState<string[]>([])
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    fetchJson<{ certificado: Holder | null }>("lroe/certificado")
      .then((state) => setHolder(state.certificado))
      .catch((error: unknown) =>
        setFailure(error instanceof Error ? error.message : String(error))
      )
    fetchJson<{ guardada: boolean }>("lroe/contrasena")
      .then((state) => setGuardada(state.guardada))
      .catch((error: unknown) =>
        setFailure(error instanceof Error ? error.message : String(error))
      )
  }, [])

  const attempt = async (action: () => Promise<void>) => {
    setRunning(true)
    setFailure(null)
    setLines([])
    try {
      await action()
    } catch (error) {
      setFailure(error instanceof Error ? error.message : String(error))
    } finally {
      setPassword("")
      setRunning(false)
    }
  }

  const save = () =>
    attempt(async () => {
      if (!file) throw new Error("Elige el archivo .p12")
      const form = new FormData()
      form.append("archivo", file)
      form.append("contrasena", password)
      const state = await postForm<{ certificado: Holder }>(
        "lroe/certificado",
        form
      )
      setHolder(state.certificado)
      setReplacing(false)
      setFile(null)
      setGuardada(false)
    })

  const olvidar = () =>
    attempt(async () => {
      const state = await borrar<{ guardada: boolean }>("lroe/contrasena")
      setGuardada(state.guardada)
    })

  const synchronize = () =>
    attempt(async () => {
      if (guardar && password) {
        const state = await postJson<{ guardada: boolean }>("lroe/contrasena", {
          contrasena: password,
        })
        setGuardada(state.guardada)
        setGuardar(false)
      }
      const result = await postJson<{ resumen: string[] }>("lroe/sincronizar", {
        contrasena: password,
      })
      setLines(result.resumen)
      if (result.resumen.some((line) => line.startsWith("Importación del"))) {
        refresh()
      }
    })

  if (holder === undefined && !failure) return null
  const uploading = !holder || replacing
  const sinTeclear = guardada && !uploading

  return (
    <form
      className="flex flex-col gap-1.5 border-t pt-2"
      onSubmit={(event) => {
        event.preventDefault()
        void (uploading ? save() : synchronize())
      }}
    >
      <span>LROE</span>
      {holder && !replacing && (
        <span className="leading-snug text-foreground">
          {holder.sujeto}
          <span className="block text-muted-foreground">
            Caduca el {formatDate(holder.caduca)}
          </span>
        </span>
      )}
      {uploading && (
        <Input
          type="file"
          accept=".p12,.pfx,application/x-pkcs12"
          aria-label="Certificado .p12"
          className="h-auto py-1 text-xs md:text-xs"
          onChange={(event) => setFile(event.target.files?.[0] ?? null)}
        />
      )}
      {!sinTeclear && (
        <Input
          type="password"
          autoComplete="off"
          placeholder="Contraseña del certificado"
          aria-label="Contraseña del certificado"
          className="text-xs md:text-xs"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
        />
      )}
      {holder && !uploading && !guardada && (
        <label className="flex items-start gap-1.5 leading-snug">
          <input
            type="checkbox"
            className="mt-0.5"
            checked={guardar}
            onChange={(event) => setGuardar(event.target.checked)}
          />
          <span>
            Guardar la contraseña cifrada en Kuestor, para sincronizar sin
            teclearla y para los agentes que entran por MCP
          </span>
        </label>
      )}
      {sinTeclear && (
        <span className="leading-snug text-muted-foreground">
          Contraseña guardada.{" "}
          <button
            type="button"
            className="underline underline-offset-4"
            disabled={running}
            onClick={() => void olvidar()}
          >
            Olvidarla
          </button>
        </span>
      )}
      <Button
        type="submit"
        variant="outline"
        size="sm"
        className="justify-start"
        disabled={
          running || (!password && !sinTeclear) || (uploading && !file)
        }
      >
        {uploading ? (
          <KeyRound />
        ) : (
          <CloudDownload className={running ? "animate-pulse" : undefined} />
        )}
        {uploading
          ? running
            ? "Comprobando…"
            : "Guardar certificado"
          : running
            ? "Consultando el LROE…"
            : "Sincronizar LROE"}
      </Button>
      {holder && (
        <Button
          type="button"
          variant="link"
          size="sm"
          className="h-auto justify-start px-0 text-xs"
          onClick={() => {
            setReplacing(!replacing)
            setFailure(null)
          }}
        >
          {replacing ? "Cancelar" : "Cambiar certificado"}
        </Button>
      )}
      {failure && <span className="text-destructive">{failure}</span>}
      {lines.length > 0 && (
        <div className="flex flex-col gap-1">
          {lines.map((line) => (
            <span key={line} className="leading-snug">
              {line}
            </span>
          ))}
          {lines.some((line) => line.startsWith("Importación del")) && (
            <Button
              type="button"
              variant="link"
              size="sm"
              className="h-auto justify-start px-0 text-xs"
              onClick={() => navigate("discrepancias", "importacion")}
            >
              Ver el informe
            </Button>
          )}
        </div>
      )}
    </form>
  )
}
