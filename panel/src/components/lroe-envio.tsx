import { useEffect, useState } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { postJson } from "@/lib/api"
import { ejerciciosDeFaltas, nombrePropuesto, type Esperada } from "@/lib/lroe"

const NATIVE_SELECT =
  "h-8 rounded-lg border border-input bg-transparent px-2 text-xs outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

function message(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

type Prepared = { carpeta: string; registros: unknown[] }

export function PrepareForm({
  pendientes,
  onDone,
}: {
  pendientes: Esperada[]
  onDone: () => void
}) {
  const [operation, setOperation] = useState("A00")
  const faltas = pendientes.filter((item) =>
    operation === "A00" ? item.estado === "falta" : item.estado !== "falta"
  )
  const years = ejerciciosDeFaltas(faltas)
  const [name, setName] = useState<string | null>(null)
  const [year, setYear] = useState("")
  const [running, setRunning] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  const [done, setDone] = useState<string | null>(null)

  const proposed = nombrePropuesto(faltas, new Date())
  const chosenYear = years.includes(year) ? year : (years[0] ?? "")

  const prepare = async () => {
    setRunning(true)
    setFailure(null)
    setDone(null)
    try {
      const result = await postJson<Prepared>("lroe/preparar", {
        nombre: name ?? proposed,
        operacion: operation,
        ...(years.length > 1 ? { ejercicio: chosenYear } : {}),
      })
      setDone(
        `Expediente preparado en ${result.carpeta} con ${result.registros.length} anotaciones.`
      )
      setName(null)
      onDone()
    } catch (error) {
      setFailure(message(error))
    } finally {
      setRunning(false)
    }
  }

  return (
    <form
      className="flex flex-col gap-1.5"
      onSubmit={(event) => {
        event.preventDefault()
        void prepare()
      }}
    >
      <span>Preparar expediente</span>
      <select
        aria-label="Operación"
        className={NATIVE_SELECT}
        value={operation}
        onChange={(event) => {
          setOperation(event.target.value)
          setName(null)
        }}
      >
        <option value="A00">Alta de las que faltan</option>
        <option value="M00">Modificación de anuladas o con otro importe</option>
      </select>
      {years.length > 1 && (
        <select
          aria-label="Ejercicio"
          className={NATIVE_SELECT}
          value={chosenYear}
          onChange={(event) => setYear(event.target.value)}
        >
          {years.map((item) => (
            <option key={item} value={item}>
              Ejercicio {item}
            </option>
          ))}
        </select>
      )}
      <Input
        aria-label="Nombre del expediente"
        className="text-xs md:text-xs"
        value={name ?? proposed}
        onChange={(event) => setName(event.target.value)}
      />
      <Button
        type="submit"
        variant="outline"
        size="sm"
        className="justify-start"
        disabled={running || faltas.length === 0 || !(name ?? proposed)}
      >
        {running ? "Preparando…" : "Preparar"}
      </Button>
      {faltas.length === 0 && (
        <span className="text-muted-foreground">
          No hay anotaciones para esta operación.
        </span>
      )}
      {done && <span className="leading-snug">{done}</span>}
      {failure && <span className="text-destructive">{failure}</span>}
    </form>
  )
}

type Sent = {
  estado: string
  resumen: string
  verificacion?: string
  sincronizacion?: string
  importacion?: string
}

export type SendTarget = {
  carpeta: string
  nombre: string
  registros: number
  operacion: string
  ejercicio: string
  real: boolean
}

export function SendDialog({
  target,
  onClose,
  onSent,
}: {
  target: SendTarget
  onClose: () => void
  onSent: (result: Sent) => void
}) {
  const [password, setPassword] = useState("")
  const [running, setRunning] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  const [result, setResult] = useState<Sent | null>(null)
  const [seconds, setSeconds] = useState(0)

  useEffect(() => {
    if (!running) return
    const started = Date.now()
    const timer = setInterval(
      () => setSeconds(Math.floor((Date.now() - started) / 1000)),
      1000
    )
    return () => clearInterval(timer)
  }, [running])

  const send = async () => {
    setSeconds(0)
    setRunning(true)
    setFailure(null)
    try {
      const reply = await postJson<Sent>("lroe/enviar", {
        carpeta: target.carpeta,
        pruebas: !target.real,
        contrasena: password,
      })
      setResult(reply)
      onSent(reply)
    } catch (error) {
      setFailure(message(error))
    } finally {
      setPassword("")
      setRunning(false)
    }
  }

  const title = target.real ? "Enviar al LROE real" : "Probar en pruebas"
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
      role="presentation"
    >
      <form
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className="flex max-h-[85vh] w-full max-w-md flex-col gap-3 rounded-xl border bg-background p-4 text-sm shadow-lg"
        onSubmit={(event) => {
          event.preventDefault()
          if (!result) void send()
        }}
      >
        <h2 className="text-base font-medium">{title}</h2>
        <p className="leading-snug">
          {target.real
            ? `Vas a escribir en el LROE real de Hacienda: ${target.registros} anotaciones, operación ${target.operacion}, ejercicio ${target.ejercicio}. Esta acción no se deshace.`
            : "Entorno de pruebas de Batuz; no escribe en el LROE real."}
        </p>
        <span className="text-muted-foreground">{target.nombre}</span>
        {!result && (
          <Input
            type="password"
            autoComplete="off"
            placeholder="Contraseña del certificado"
            aria-label="Contraseña del certificado"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
          />
        )}
        {running && (
          <span className="text-muted-foreground" role="status">
            Esperando la respuesta de Batuz… {seconds} s (como mucho 2 minutos)
          </span>
        )}
        {failure && <span className="text-destructive">{failure}</span>}
        {result && (
          <div className="flex min-h-0 flex-col gap-1 overflow-y-auto leading-snug">
            <span className="whitespace-pre-line">
              {result.resumen.replaceAll("; ", "\n")}
            </span>
            {result.verificacion && (
              <span
                className={`whitespace-pre-line ${result.verificacion.startsWith("verificado") ? "text-muted-foreground" : "text-destructive"}`}
              >
                {result.verificacion}
              </span>
            )}
            {result.sincronizacion && (
              <span className="text-muted-foreground">
                {result.sincronizacion}
              </span>
            )}
            {result.importacion && (
              <span className="text-muted-foreground">
                {result.importacion}
              </span>
            )}
          </div>
        )}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={onClose}>
            {result ? "Cerrar" : "Cancelar"}
          </Button>
          {!result && (
            <Button
              type="submit"
              variant={target.real ? "destructive" : "default"}
              disabled={running || !password}
            >
              {running ? "Enviando…" : title}
            </Button>
          )}
        </div>
      </form>
    </div>
  )
}
