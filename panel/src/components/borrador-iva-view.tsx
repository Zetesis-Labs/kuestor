import { useEffect, useState } from "react"

import { useFiltroVista } from "@/components/archive"
import { useAcceso } from "@/components/sesion"
import { Euros } from "@/components/status"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { SIN_SESION, postJson } from "@/lib/api"
import { obligadoActivo } from "@/lib/acceso"
import type {
  BorradorOficialIVA,
  ModeloBorradorIVA,
  PeriodoBorradorIVA,
} from "@/lib/borrador-iva"
import { formatDate } from "@/lib/text"

const OPCIONES: {
  modelo: ModeloBorradorIVA
  periodo: PeriodoBorradorIVA
  nombre: string
}[] = [
  { modelo: "303", periodo: "1T", nombre: "303 · 1T" },
  { modelo: "303", periodo: "2T", nombre: "303 · 2T" },
  { modelo: "303", periodo: "3T", nombre: "303 · 3T" },
  { modelo: "390", periodo: "AN", nombre: "390 · anual" },
]

const ETIQUETAS: Record<BorradorOficialIVA["estado"], string> = {
  sin_solicitud: "Sin solicitud",
  solicitando: "Solicitud iniciada",
  pendiente: "Pendiente de recogida",
  recogido: "Recogido",
  error: "Error del servicio",
  sin_respuesta: "Sin respuesta de la solicitud",
}

const ESTADOS_CASILLA: Record<
  BorradorOficialIVA["comparaciones"][number]["estado"],
  string
> = {
  coincide: "Coincide",
  difiere: "Difiere",
  sin_dato_oficial: "Sin dato oficial",
  sin_calculo: "Sin cálculo propio",
  comparacion_pendiente: "Pagos por comprobar",
  importe_invalido: "Importe no legible",
}

function errorTexto(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function fechaHora(valor: string | undefined) {
  if (!valor) return "—"
  const fecha = formatDate(valor)
  const hora = valor.includes("T") ? valor.slice(11, 19) : ""
  const zona = valor.endsWith("Z")
    ? " UTC"
    : (valor.match(/[+-]\d{2}:\d{2}$/)?.[0] ?? "")
  return hora ? `${fecha} ${hora}${zona}` : fecha
}

function valorCasilla(
  valor: string | null,
  porcentaje: boolean,
  diferencia = false,
  invalido = false
) {
  if (invalido) return valor ?? <span className="text-muted-foreground">—</span>
  if (!porcentaje) return <Euros value={valor} />
  if (valor === null) return <span className="text-muted-foreground">—</span>
  return `${valor.replace(".", ",")} ${diferencia ? "pp" : "%"}`
}

async function consultar(
  ejercicio: number,
  modelo: ModeloBorradorIVA,
  periodo: PeriodoBorradorIVA
) {
  const query = new URLSearchParams({
    modelo,
    ejercicio: String(ejercicio),
    periodo,
  })
  const respuesta = await fetch(`/archivo/iva/borrador?${query}`)
  if (respuesta.status === 401) window.dispatchEvent(new Event(SIN_SESION))
  if (!respuesta.ok)
    throw new Error((await respuesta.text()) || `HTTP ${respuesta.status}`)
  return (await respuesta.json()) as BorradorOficialIVA
}

export function BorradorIVAView({
  ejercicio,
  plegable = false,
}: {
  ejercicio: number
  plegable?: boolean
}) {
  const { sesion } = useAcceso()
  const titular = obligadoActivo(sesion)?.rol === "titular"
  const [indiceGuardado, setIndice] = useFiltroVista(
    `borrador-iva:${ejercicio}:periodo`,
    "0"
  )
  const indice = Number(indiceGuardado)
  const [revision, setRevision] = useState<BorradorOficialIVA | null>(null)
  const [contrasena, setContrasena] = useState("")
  const [cargando, setCargando] = useState(true)
  const [versionConsulta, setVersionConsulta] = useState(0)
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState("")
  const [idRecuperado, setIdRecuperado] = useState("")
  const [nota, setNota] = useState("")
  const [sinSolicitudComprobada, setSinSolicitudComprobada] = useState(false)
  const opcion = OPCIONES[indice]

  useEffect(() => {
    let activo = true
    consultar(ejercicio, opcion.modelo, opcion.periodo)
      .then((resultado) => {
        if (activo) setRevision(resultado)
      })
      .catch((causa: unknown) => {
        if (activo) setError(errorTexto(causa))
      })
      .finally(() => {
        if (activo) setCargando(false)
      })
    return () => {
      activo = false
    }
  }, [ejercicio, opcion.modelo, opcion.periodo, versionConsulta])

  const ejecutar = async (operacion: "solicitar" | "recoger") => {
    setOcupado(true)
    setError("")
    try {
      const resultado = await postJson<BorradorOficialIVA>(
        `iva/borrador/${operacion}`,
        {
          modelo: opcion.modelo,
          ejercicio: String(ejercicio),
          periodo: opcion.periodo,
          contrasena,
          ...(operacion === "recoger"
            ? { id_solicitud: revision?.id_solicitud }
            : {}),
        }
      )
      setRevision(resultado)
    } catch (causa) {
      setError(errorTexto(causa))
      try {
        setRevision(await consultar(ejercicio, opcion.modelo, opcion.periodo))
      } catch (causaConsulta) {
        setError(
          `${errorTexto(causa)}. No se pudo recuperar el estado: ${errorTexto(causaConsulta)}`
        )
      }
    } finally {
      setContrasena("")
      setOcupado(false)
    }
  }

  const resolver = async () => {
    setOcupado(true)
    setError("")
    try {
      const resultado = await postJson<BorradorOficialIVA>(
        "iva/borrador/resolver",
        {
          modelo: opcion.modelo,
          ejercicio: String(ejercicio),
          periodo: opcion.periodo,
          id_solicitud: idRecuperado.trim(),
          nota: nota.trim(),
          comprobado_sin_solicitud:
            !idRecuperado.trim() && sinSolicitudComprobada,
        }
      )
      setRevision(resultado)
      setIdRecuperado("")
      setNota("")
      setSinSolicitudComprobada(false)
    } catch (causa) {
      setError(errorTexto(causa))
    } finally {
      setOcupado(false)
    }
  }

  const puedeSolicitar =
    revision?.estado === "sin_solicitud" ||
    revision?.estado === "error" ||
    revision?.estado === "recogido"
  const puedeRecoger =
    Boolean(revision?.id_solicitud) &&
    (revision?.estado === "pendiente" || revision?.estado === "sin_respuesta")

  const contenido = (
    <Card aria-label="Borrador oficial de IVA">
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <CardTitle>Borrador oficial de IVA</CardTitle>
            <p className="mt-1 text-sm text-muted-foreground">
              Solicitud y recogida manual en Bizkaia. El borrador no acredita
              una presentación.
            </p>
          </div>
          <label className="flex items-center gap-2 text-sm">
            Período
            <select
              aria-label="Período del borrador oficial de IVA"
              className="h-9 rounded-lg border border-input bg-transparent px-2 text-sm"
              value={indice}
              disabled={ocupado}
              onChange={(event) => {
                setIndice(event.target.value)
                setRevision(null)
                setContrasena("")
                setCargando(true)
                setError("")
              }}
            >
              {OPCIONES.map((item, index) => (
                <option key={`${item.modelo}-${item.periodo}`} value={index}>
                  {item.nombre} · {ejercicio}
                </option>
              ))}
            </select>
          </label>
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        {cargando ? (
          <p className="text-sm text-muted-foreground">
            Consultando estado local…
          </p>
        ) : revision ? (
          <>
            <div className="flex flex-wrap items-center gap-3 text-sm">
              <Badge variant="outline">{ETIQUETAS[revision.estado]}</Badge>
              {revision.id_solicitud && (
                <span>Solicitud {revision.id_solicitud}</span>
              )}
              {revision.error_codigo && (
                <span>Código {revision.error_codigo}</span>
              )}
              {revision.mensaje && <span>{revision.mensaje}</span>}
            </div>
            <dl className="grid gap-x-6 gap-y-1 text-sm sm:grid-cols-[max-content_1fr]">
              {revision.solicitado_en && (
                <>
                  <dt className="text-muted-foreground">Solicitado</dt>
                  <dd>{fechaHora(revision.solicitado_en)}</dd>
                </>
              )}
              {revision.disponible_desde && (
                <>
                  <dt className="text-muted-foreground">
                    Disponible a partir de
                  </dt>
                  <dd>
                    {fechaHora(revision.disponible_desde)} (hora indicada por
                    Bizkaia)
                  </dd>
                </>
              )}
              {revision.recogido_en && (
                <>
                  <dt className="text-muted-foreground">Recogido</dt>
                  <dd>{fechaHora(revision.recogido_en)}</dd>
                </>
              )}
              {revision.corte_lroe && (
                <>
                  <dt className="text-muted-foreground">
                    Corte del LROE oficial
                  </dt>
                  <dd>{fechaHora(revision.corte_lroe)}</dd>
                </>
              )}
              {revision.fuente && (
                <>
                  <dt className="text-muted-foreground">Procedencia</dt>
                  <dd>
                    <a
                      className="underline underline-offset-2"
                      href={revision.fuente}
                    >
                      Respuesta oficial conservada
                    </a>
                  </dd>
                </>
              )}
            </dl>
            {titular && (puedeSolicitar || puedeRecoger) && (
              <form
                className="flex flex-wrap items-end gap-2 border-t pt-4"
                onSubmit={(event) => {
                  event.preventDefault()
                  void ejecutar(puedeSolicitar ? "solicitar" : "recoger")
                }}
              >
                <label className="space-y-1 text-sm">
                  <span>Contraseña del certificado</span>
                  <Input
                    type="password"
                    autoComplete="off"
                    value={contrasena}
                    onChange={(event) => setContrasena(event.target.value)}
                    className="w-60"
                  />
                </label>
                <Button type="submit" disabled={ocupado || !contrasena}>
                  {ocupado
                    ? "Consultando Bizkaia…"
                    : puedeSolicitar
                      ? "Solicitar borrador a Bizkaia"
                      : "Recoger borrador de Bizkaia"}
                </Button>
              </form>
            )}
            {titular &&
              puedeSolicitar &&
              revision.estado !== "sin_solicitud" && (
                <p className="text-xs text-muted-foreground">
                  Una nueva solicitud solo se admite otro día y dentro del plazo
                  oficial. La respuesta anterior permanece conservada.
                </p>
              )}
            {revision.estado === "sin_respuesta" && (
              <p className="text-sm text-muted-foreground">
                La solicitud pudo llegar a Bizkaia. Revisa su estado antes de
                iniciar otra; Kuestor no la repetirá automáticamente.
              </p>
            )}
            {titular &&
              revision.estado === "sin_respuesta" &&
              !revision.id_solicitud && (
                <form
                  className="space-y-3 border-t pt-4"
                  onSubmit={(event) => {
                    event.preventDefault()
                    void resolver()
                  }}
                >
                  <h3 className="font-medium">
                    Resolver solicitud sin respuesta
                  </h3>
                  <p className="text-sm text-muted-foreground">
                    Comprueba en Bizkaia si la solicitud quedó registrada.
                    Indica su identificador si lo recuperas; si no existe, deja
                    constancia de esa comprobación. Esta acción no consulta ni
                    solicita otro borrador.
                  </p>
                  <label className="block space-y-1 text-sm">
                    <span>Identificador recuperado en Bizkaia (opcional)</span>
                    <Input
                      inputMode="numeric"
                      value={idRecuperado}
                      onChange={(event) => setIdRecuperado(event.target.value)}
                      className="max-w-xs"
                    />
                  </label>
                  {!idRecuperado.trim() && (
                    <label className="flex items-start gap-2 text-sm">
                      <input
                        type="checkbox"
                        checked={sinSolicitudComprobada}
                        onChange={(event) =>
                          setSinSolicitudComprobada(event.target.checked)
                        }
                        className="mt-1"
                      />
                      <span>
                        He comprobado en Bizkaia que no existe una solicitud
                        registrada.
                      </span>
                    </label>
                  )}
                  <label className="block space-y-1 text-sm">
                    <span>Nota de la comprobación</span>
                    <Input
                      value={nota}
                      onChange={(event) => setNota(event.target.value)}
                      placeholder="Referencia, fecha y resultado de la comprobación"
                    />
                  </label>
                  <Button
                    type="submit"
                    variant="outline"
                    disabled={
                      ocupado ||
                      !nota.trim() ||
                      (!idRecuperado.trim() && !sinSolicitudComprobada)
                    }
                  >
                    {ocupado ? "Guardando comprobación…" : "Guardar resolución"}
                  </Button>
                </form>
              )}
            {revision.estado === "recogido" && (
              <div className="space-y-2 border-t pt-4">
                <h3 className="font-medium">
                  Comparación con el cálculo de Kuestor al solicitar, casilla a
                  casilla
                </h3>
                <p className="text-xs text-muted-foreground">
                  La diferencia es el importe oficial menos el calculado por
                  Kuestor. El corte del LROE puede ser anterior al libro actual.
                </p>
                {revision.calculo_incompleto && (
                  <p className="rounded-lg border p-3 text-sm">
                    El cálculo de Kuestor guardado al solicitar era incompleto.
                    Revisa los supuestos fuera de alcance antes de interpretar
                    las diferencias.
                  </p>
                )}
                <div className="overflow-x-auto rounded-lg border">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Casilla</TableHead>
                        <TableHead>Campo oficial</TableHead>
                        <TableHead className="text-right">
                          Kuestor al solicitar
                        </TableHead>
                        <TableHead className="text-right">Bizkaia</TableHead>
                        <TableHead className="text-right">Diferencia</TableHead>
                        <TableHead>Estado</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {revision.comparaciones.map((fila) => {
                        const porcentaje =
                          fila.unidad === "porcentaje" ||
                          fila.campo.toLowerCase().includes("porcentaje")
                        return (
                          <TableRow key={`${fila.casilla}-${fila.campo}`}>
                            <TableCell className="font-mono">
                              {fila.casilla}
                            </TableCell>
                            <TableCell className="text-xs text-muted-foreground">
                              {fila.campo}
                            </TableCell>
                            <TableCell className="text-right font-mono">
                              {valorCasilla(
                                fila.simulado,
                                porcentaje,
                                false,
                                fila.estado === "importe_invalido"
                              )}
                            </TableCell>
                            <TableCell className="text-right font-mono">
                              {valorCasilla(
                                fila.oficial,
                                porcentaje,
                                false,
                                fila.estado === "importe_invalido"
                              )}
                            </TableCell>
                            <TableCell
                              className={`text-right font-mono ${fila.estado === "difiere" ? "text-destructive" : ""}`}
                            >
                              {valorCasilla(fila.diferencia, porcentaje, true)}
                            </TableCell>
                            <TableCell>
                              {ESTADOS_CASILLA[fila.estado]}
                            </TableCell>
                          </TableRow>
                        )
                      })}
                    </TableBody>
                  </Table>
                </div>
                {revision.comparaciones.length === 0 && (
                  <p className="text-sm text-muted-foreground">
                    No hay casillas comparables en esta respuesta.
                  </p>
                )}
              </div>
            )}
          </>
        ) : (
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setError("")
              setCargando(true)
              setVersionConsulta((version) => version + 1)
            }}
          >
            Reintentar lectura del estado local
          </Button>
        )}
      </CardContent>
    </Card>
  )
  if (!plegable) return contenido
  return (
    <details className="rounded-lg border bg-card px-4 py-3">
      <summary className="cursor-pointer text-sm font-medium">
        Borrador oficial de IVA · {opcion.nombre} · {ejercicio} ·{" "}
        {ocupado
          ? "Operación en curso"
          : error
            ? `Error: ${error}`
            : revision
              ? ETIQUETAS[revision.estado]
              : cargando
                ? "Consultando estado local"
                : "Sin estado disponible"}
        {revision?.calculo_incompleto && " · Cálculo guardado incompleto"}
      </summary>
      <div className="pt-3">{contenido}</div>
    </details>
  )
}
