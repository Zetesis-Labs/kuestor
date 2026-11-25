import { ArrowRight } from "lucide-react"

import { useArchive } from "@/components/archive"
import { Euros } from "@/components/status"
import { Termino } from "@/components/termino"
import { TONO_BADGE, TONO_PUNTO, TONO_TEXTO } from "@/components/tonos"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { fetchJson } from "@/lib/api"
import { etiquetaEstado, type Expedientes } from "@/lib/expedientes"
import { toCents } from "@/lib/importes"
import {
  componerHoy,
  textoDias,
  titularHoy,
  type Accion,
  type Hoy,
  type Paso,
} from "@/lib/hoy"
import {
  codigoDeclaracion,
  nombreCorto,
  nombreDeclaracion,
} from "@/lib/nombres"
import type { WorkQueue } from "@/lib/queue"
import { formatDate } from "@/lib/text"

export function HoyView() {
  const { year } = useArchive()
  const { data, error } = useLoad(
    () =>
      Promise.all([
        fetchJson<Expedientes>("expedientes"),
        fetchJson<WorkQueue>("cola"),
      ]),
    "hoy"
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>No se ha podido componer el día</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-48 w-full" />
  const hoy = componerHoy(data[0], data[1], year.ejercicio)
  const titular = titularHoy(hoy)
  return (
    <div className="flex flex-col gap-4">
      <p
        className={`text-2xl font-semibold tracking-tight ${TONO_TEXTO[titular.tono]}`}
      >
        {titular.texto}
      </p>
      <Cabecera hoy={hoy} />
      <Linea hoy={hoy} />
    </div>
  )
}

function sentido(resultado: string | null) {
  if (resultado === null) return null
  const c = toCents(resultado)
  if (c < 0) return "a compensar"
  if (c > 0) return "a ingresar"
  return "sin cuota"
}

function Cabecera({ hoy }: { hoy: Hoy }) {
  const { ir } = useArchive()
  const p = hoy.proximo
  return (
    <Card>
      <CardContent className="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <div className="flex flex-col gap-2">
          <span className="text-xs text-muted-foreground uppercase">
            Hoy, {formatDate(hoy.hoy)}
          </span>
          {p ? (
            <>
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xl font-semibold tracking-tight">
                  {nombreDeclaracion(p)}
                </span>
                <Badge variant="outline" className={TONO_BADGE[p.tono]}>
                  {etiquetaEstado(p.estado)}
                </Badge>
              </div>
              <span className="text-xs text-muted-foreground">
                Próxima declaración · modelo {codigoDeclaracion(p)}
              </span>
              <span className={`text-sm font-medium ${TONO_TEXTO[p.tono]}`}>
                Plazo hasta el {formatDate(p.plazo_fin)}, {textoDias(p.dias)}
              </span>
              <div className="mt-1 flex items-baseline gap-2">
                <span className="font-mono text-3xl tabular-nums">
                  <Euros value={p.resultado_libro} />
                </span>
                <span className="text-sm text-muted-foreground">
                  {p.resultado_libro === null ? (
                    "sin resultado según el libro"
                  ) : (
                    <>
                      {sentido(p.resultado_libro)},{" "}
                      <Termino clave="segun_el_libro">según el libro</Termino>
                    </>
                  )}
                </span>
              </div>
              {p.resultado_declarado !== null && (
                <span className="text-sm text-muted-foreground">
                  Declarado:{" "}
                  <span className="font-mono tabular-nums">
                    <Euros value={p.resultado_declarado} />
                  </span>
                </span>
              )}
              <div className="mt-2 flex flex-wrap gap-2">
                {(p.modelo === "303" || p.modelo === "390") && (
                  <Button
                    size="sm"
                    onClick={() =>
                      ir({
                        ejercicio: p.ejercicio,
                        pagina: "declaraciones",
                        seccion: "iva",
                        elemento: p.clave,
                      })
                    }
                  >
                    Ver el cálculo <ArrowRight />
                  </Button>
                )}
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    ir({
                      ejercicio: p.ejercicio,
                      pagina: "declaraciones",
                      seccion: "expedientes",
                      elemento: p.clave,
                    })
                  }
                >
                  Expediente <ArrowRight />
                </Button>
              </div>
            </>
          ) : (
            <span className="text-2xl font-semibold tracking-tight">
              Ninguna declaración abierta
            </span>
          )}
        </div>
        <ul className="flex flex-col divide-y">
          {hoy.acciones.map((accion) => (
            <li key={accion.clave}>
              <AccionFila accion={accion} />
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  )
}

function AccionFila({ accion }: { accion: Accion }) {
  const { ir } = useArchive()
  const ejercicio = accion.elemento
    ? Number(accion.elemento.split("|")[1])
    : undefined
  return (
    <button
      type="button"
      className="flex w-full items-start gap-3 py-2.5 text-left hover:bg-muted/40"
      onClick={() =>
        ir({
          ejercicio: Number.isFinite(ejercicio) ? ejercicio : undefined,
          pagina: accion.pagina,
          seccion: accion.seccion,
          elemento: accion.elemento,
        })
      }
    >
      <span
        className={`mt-1.5 size-2.5 shrink-0 rounded-full ${TONO_PUNTO[accion.tono]}`}
        aria-hidden
      />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="text-sm font-medium">{accion.titulo}</span>
        <span className="truncate text-xs text-muted-foreground">
          {accion.detalle}
        </span>
      </span>
      <ArrowRight className="mt-1 size-4 shrink-0 text-muted-foreground" />
    </button>
  )
}

function Linea({ hoy }: { hoy: Hoy }) {
  const { year } = useArchive()
  if (hoy.linea.length === 0) return null
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-sm font-medium text-muted-foreground">
        Ejercicio {year.ejercicio}, paso a paso
      </h2>
      <ol className="grid gap-2 sm:grid-cols-2 lg:grid-cols-5">
        {hoy.linea.map((paso, i) => (
          <li key={paso.clave} className="flex min-w-0">
            <PasoCaja paso={paso} ultimo={i === hoy.linea.length - 1} />
          </li>
        ))}
      </ol>
    </section>
  )
}

function PasoCaja({ paso, ultimo }: { paso: Paso; ultimo: boolean }) {
  const { ir } = useArchive()
  return (
    <button
      type="button"
      className="relative flex w-full flex-col gap-1 rounded-lg border bg-card p-3 text-left hover:bg-muted/40"
      onClick={() =>
        ir({
          ejercicio: paso.ejercicio,
          pagina: "declaraciones",
          seccion: "expedientes",
          elemento: paso.clave,
        })
      }
    >
      <span className="flex items-center gap-2">
        <span
          className={`size-2.5 rounded-full ${TONO_PUNTO[paso.tono]}`}
          aria-hidden
        />
        <span
          className="font-medium"
          title={`Modelo ${codigoDeclaracion(paso)}`}
        >
          {nombreCorto(paso)}
        </span>
        {!ultimo && (
          <span className="ml-auto hidden h-px flex-1 bg-border lg:block" />
        )}
      </span>
      <span className={`text-xs ${TONO_TEXTO[paso.tono]}`}>
        {etiquetaEstado(paso.estado)}
      </span>
      <span className="text-xs text-muted-foreground">
        hasta el {formatDate(paso.plazo_fin)}
      </span>
      <span className="font-mono text-sm tabular-nums">
        <Euros value={paso.resultado_declarado ?? paso.resultado_libro} />
        {paso.resultado_declarado === null && paso.resultado_libro !== null && (
          <span className="ml-1 font-sans text-xs text-muted-foreground">
            según el libro
          </span>
        )}
      </span>
    </button>
  )
}
