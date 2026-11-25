import { useState } from "react"

import { useArchive } from "@/components/archive"
import { useAcceso } from "@/components/sesion"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { obligadoActivo } from "@/lib/acceso"
import { ApiError, postJson } from "@/lib/api"

export type OperacionLote =
  "ajustes_2_1" | "anulacion_2_1" | "modificacion_2_2" | "anulacion_2_2"
export type CandidatoLote = {
  clave: string
  huella: string
  etiqueta: string
  importe?: string
}
export type OpcionLote = {
  operacion: OperacionLote
  etiqueta: string
  candidatos: CandidatoLote[]
}
type Preparado = {
  semilla: { carpeta: string }
  expediente: { carpeta: string }
}

export function destinoRechazados(operacion: OperacionLote, claves: string[]) {
  return JSON.stringify({ operacion, claves })
}

function origenRechazados(
  elemento: string | null
): { operacion: OperacionLote; claves: string[] } | null {
  if (!elemento) return null
  try {
    const dato: unknown = JSON.parse(elemento)
    if (!dato || typeof dato !== "object") return null
    const { operacion, claves } = dato as {
      operacion?: unknown
      claves?: unknown
    }
    if (
      ![
        "ajustes_2_1",
        "anulacion_2_1",
        "modificacion_2_2",
        "anulacion_2_2",
      ].includes(String(operacion)) ||
      !Array.isArray(claves) ||
      !claves.every((clave) => typeof clave === "string")
    )
      return null
    return { operacion: operacion as OperacionLote, claves }
  } catch {
    return null
  }
}

function normalizarImporte(texto: string) {
  const valor = texto.trim().replace(",", ".")
  if (!/^-?(?:0|[1-9]\d{0,11})(?:\.\d{1,2})?$/.test(valor)) return null
  const [entero, centimos = ""] = valor.split(".")
  return `${entero}.${centimos.padEnd(2, "0")}`
}

function LoteForm({
  ejercicio,
  opciones,
  recargar,
}: {
  ejercicio: string
  opciones: OpcionLote[]
  recargar: () => Promise<boolean>
}) {
  const { navigate, location } = useArchive()
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const escribible = !!rol && rol !== "lectura"
  const origen = origenRechazados(location.elemento)
  const [operacion, setOperacion] = useState<OperacionLote>(
    opciones.find((opcion) => opcion.operacion === origen?.operacion)
      ?.operacion ?? opciones[0].operacion
  )
  const [claves, setClaves] = useState<string[]>(origen?.claves ?? [])
  const [importes, setImportes] = useState<Record<string, string>>({})
  const [nota, setNota] = useState("")
  const [revisando, setRevisando] = useState(false)
  const [preparando, setPreparando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<Preparado | null>(null)
  const [nombre, setNombre] = useState(
    () => `lote-${ejercicio}-${crypto.randomUUID().slice(0, 12)}`
  )

  const opcion =
    opciones.find((item) => item.operacion === operacion) ?? opciones[0]
  const seleccionados = opcion.candidatos.filter((item) =>
    claves.includes(item.clave)
  )
  const ausentes = claves.filter(
    (clave) => !opcion.candidatos.some((item) => item.clave === clave)
  )
  const importesValidos =
    operacion !== "modificacion_2_2" ||
    seleccionados.every((item) => {
      const nuevo = normalizarImporte(
        importes[item.clave] ?? item.importe ?? ""
      )
      return (
        nuevo &&
        nuevo !== "0.00" &&
        nuevo !== "-0.00" &&
        nuevo !== normalizarImporte(item.importe ?? "")
      )
    })
  const valido =
    seleccionados.length > 0 &&
    seleccionados.length === claves.length &&
    !!nota.trim() &&
    importesValidos

  const preparar = async () => {
    if (!valido) return
    setPreparando(true)
    setFallo(null)
    setHecho(null)
    try {
      const seleccion = seleccionados.map((item) => ({
        clave: item.clave,
        huella: item.huella,
        ...(operacion === "modificacion_2_2"
          ? {
              importe: normalizarImporte(
                importes[item.clave] ?? item.importe ?? ""
              ),
            }
          : {}),
      }))
      setHecho(
        await postJson<Preparado>("lroe/preparar", {
          tipo: "lote",
          ejercicio,
          nombre,
          nota: nota.trim(),
          operacion_lote: operacion,
          seleccion,
        })
      )
      setNombre(`lote-${ejercicio}-${crypto.randomUUID().slice(0, 12)}`)
      setRevisando(false)
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
      if (error instanceof ApiError && error.status === 409) {
        setRevisando(false)
        await recargar()
      }
    } finally {
      setPreparando(false)
    }
  }

  return (
    <section className="flex flex-col gap-3 rounded-lg border p-4 text-sm">
      <h3 className="font-medium">Preparar lote de anotaciones</h3>
      <p className="text-muted-foreground">
        Selecciona cada anotación, revisa sus datos y el motivo antes de
        preparar. Se crea una semilla de pruebas y un expediente; no se envía
        nada automáticamente.
      </p>
      {!escribible ? (
        <p>Tu acceso es de lectura; no puedes preparar expedientes.</p>
      ) : (
        <>
          <label className="flex flex-col gap-1">
            Operación
            <select
              className="h-9 rounded-lg border border-input bg-transparent px-2"
              aria-label="Operación del lote"
              value={operacion}
              onChange={(event) => {
                setOperacion(event.target.value as OperacionLote)
                setClaves([])
                setImportes({})
                setRevisando(false)
                setHecho(null)
              }}
            >
              {opciones.map((item) => (
                <option key={item.operacion} value={item.operacion}>
                  {item.etiqueta}
                </option>
              ))}
            </select>
          </label>
          {opcion.candidatos.length === 0 ? (
            <p>No hay anotaciones elegibles en la última consulta.</p>
          ) : (
            <div className="flex max-h-64 flex-col gap-2 overflow-y-auto rounded-lg border p-3">
              {opcion.candidatos.map((item) => (
                <div
                  key={item.clave}
                  className="flex flex-wrap items-center gap-3"
                >
                  <label className="flex flex-1 items-center gap-2">
                    <input
                      type="checkbox"
                      aria-label={`Seleccionar ${item.etiqueta}`}
                      checked={claves.includes(item.clave)}
                      onChange={(event) => {
                        setClaves((actual) =>
                          event.target.checked
                            ? [...actual, item.clave]
                            : actual.filter((clave) => clave !== item.clave)
                        )
                        setRevisando(false)
                        setHecho(null)
                      }}
                    />
                    <span>{item.etiqueta}</span>
                  </label>
                  {operacion === "modificacion_2_2" &&
                    claves.includes(item.clave) && (
                      <label className="flex items-center gap-2">
                        Nuevo gasto IRPF{" "}
                        <Input
                          className="w-32"
                          aria-label={`Nuevo gasto IRPF de ${item.etiqueta}`}
                          inputMode="decimal"
                          value={importes[item.clave] ?? item.importe ?? ""}
                          onChange={(event) => {
                            setImportes((actual) => ({
                              ...actual,
                              [item.clave]: event.target.value,
                            }))
                            setRevisando(false)
                            setHecho(null)
                          }}
                        />
                      </label>
                    )}
                </div>
              ))}
            </div>
          )}
          {ausentes.length > 0 && (
            <div role="alert" className="flex flex-col gap-1 text-destructive">
              <p>
                {ausentes.length} anotaciones seleccionadas ya no están
                vigentes. Quítalas antes de continuar.
              </p>
              {ausentes.map((clave) => (
                <Button
                  key={clave}
                  type="button"
                  variant="outline"
                  className="self-start"
                  onClick={() => {
                    setClaves((actual) =>
                      actual.filter((item) => item !== clave)
                    )
                    setRevisando(false)
                    setHecho(null)
                  }}
                >
                  Quitar selección obsoleta
                </Button>
              ))}
            </div>
          )}
          <label className="flex flex-col gap-1">
            Motivo del lote (obligatorio)
            <Input
              aria-label="Motivo del lote"
              value={nota}
              onChange={(event) => {
                setNota(event.target.value)
                setRevisando(false)
                setHecho(null)
              }}
            />
          </label>
          {operacion === "modificacion_2_2" &&
            seleccionados.length > 0 &&
            !importesValidos && (
              <p role="alert" className="text-destructive">
                Cada importe nuevo debe ser decimal, distinto del actual y
                distinto de cero.
              </p>
            )}
          {!revisando ? (
            <Button
              type="button"
              className="self-start"
              disabled={!valido}
              onClick={() => setRevisando(true)}
            >
              Revisar lote ({seleccionados.length})
            </Button>
          ) : (
            <div className="flex flex-col gap-2 rounded-lg border bg-muted/30 p-3">
              <h4 className="font-medium">Revisión antes de preparar</h4>
              <p>
                {opcion.etiqueta} · {seleccionados.length} anotaciones ·{" "}
                {ejercicio}
              </p>
              <ul className="list-disc pl-5">
                {seleccionados.map((item) => (
                  <li key={item.clave}>
                    {item.etiqueta}
                    {operacion === "modificacion_2_2" &&
                      ` · ${item.importe} → ${normalizarImporte(importes[item.clave] ?? "")}`}
                  </li>
                ))}
              </ul>
              <p>Motivo: {nota.trim()}</p>
              <Button
                type="button"
                className="self-start"
                disabled={preparando || !valido}
                onClick={() => void preparar()}
              >
                {preparando ? "Preparando…" : "Preparar lote"}
              </Button>
            </div>
          )}
          {fallo && (
            <p role="alert" className="text-destructive">
              {fallo}
            </p>
          )}
          {hecho && (
            <div className="flex flex-wrap items-center gap-2">
              <p>Expedientes preparados, sin envío.</p>
              <Button
                type="button"
                variant="outline"
                onClick={() =>
                  navigate("libro", "envios", hecho.semilla.carpeta)
                }
              >
                Ver semilla de pruebas
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={() =>
                  navigate("libro", "envios", hecho.expediente.carpeta)
                }
              >
                Ver expediente del lote
              </Button>
            </div>
          )}
        </>
      )}
    </section>
  )
}

export function LoteLroeView(props: {
  ejercicio: string
  opciones: OpcionLote[]
  recargar: () => Promise<boolean>
}) {
  const { location } = useArchive()
  return <LoteForm key={location.elemento ?? ""} {...props} />
}
