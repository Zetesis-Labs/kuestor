import { ArrowRight, ChevronDown } from "lucide-react"
import { useState } from "react"

import { useArchive } from "@/components/archive"
import { CalendarioView } from "@/components/calendario-view"
import { Detalle } from "@/components/detalle"
import { HoyView } from "@/components/hoy-view"
import { IvaGrafico } from "@/components/iva-grafico"
import { Euros } from "@/components/status"
import { TONO_PUNTO, TONO_TEXTO } from "@/components/tonos"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { fetchJson, getJson, loadRecords } from "@/lib/api"
import {
  fraseTrimestre,
  quarterSummaries,
  situationHighlights,
  type QuarterSummary,
} from "@/lib/home"
import { codigoDeclaracion } from "@/lib/nombres"
import type { ImportReport } from "@/lib/imports"
import { sinResumenPorPeriodo, type WorkQueue } from "@/lib/queue"
import { formatDate } from "@/lib/text"
import type { LroeRecord, TaxState } from "@/lib/types"
import type { VatYear } from "@/lib/vat"

export function HomeView() {
  const { index, year, navigate } = useArchive()
  const key = `${year.ejercicio}|${index.importaciones.informe}`
  const { data, error } = useLoad(
    () =>
      Promise.all([
        getJson<VatYear>(year.archivos.iva),
        loadRecords<LroeRecord>(year.archivos.lroe),
        getJson<ImportReport>(index.importaciones.informe),
        getJson<TaxState>(index.estado_vigente),
        fetchJson<WorkQueue>("cola"),
      ]),
    key
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>No se ha podido componer el inicio</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />

  const [vat, lroe, report, state, queue] = data
  const quarters = quarterSummaries({
    year: year.ejercicio,
    corte: index.corte_exportaciones,
    vat,
    lroe,
    revision: queue.periodos,
  })
  const changes = report.registros?.lroe

  return (
    <div className="flex flex-col gap-6">
      {sinResumenPorPeriodo(queue) && <ServidorAnterior />}
      <HoyView />
      <Vencimientos />

      <section className="flex flex-col gap-3">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-lg font-semibold">
            El IVA de {year.ejercicio}, trimestre a trimestre
          </h2>
          <p className="text-sm text-muted-foreground">
            Con tus facturas declaradas a Hacienda hasta el{" "}
            {formatDate(index.corte_exportaciones)}
          </p>
        </div>
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          {quarters.map((quarter) => (
            <QuarterCard key={quarter.trimestre} quarter={quarter} />
          ))}
        </div>
      </section>

      <Detalle
        clave="inicio-cifras"
        titulo="El IVA en cifras: gráficos y comparación entre ejercicios"
      >
        <IvaGrafico />
      </Detalle>
      <Detalle
        clave="inicio-antecedentes"
        titulo="Última actualización y antecedentes del archivo"
      >
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <Card
            size="sm"
            className="cursor-pointer"
            onClick={() => navigate("discrepancias", "importacion")}
          >
            <CardHeader>
              <CardDescription>Última importación</CardDescription>
              <CardTitle className="text-xl tabular-nums">
                {formatDate(report.fecha)}
              </CardTitle>
              <CardDescription>
                {changes
                  ? `LROE: ${changes.nuevos.length} nuevas · ${changes.modificados.length} modificadas · ${changes.desaparecidos.length} desaparecidas`
                  : "Primera importación"}
              </CardDescription>
            </CardHeader>
          </Card>
          {situationHighlights(state).map((highlight) => (
            <Card
              key={highlight.title}
              size="sm"
              className="cursor-pointer"
              onClick={() => navigate("declaraciones", "situacion")}
            >
              <CardHeader>
                <CardDescription>{highlight.title}</CardDescription>
                <CardTitle className="text-xl">{highlight.value}</CardTitle>
                {highlight.detail && (
                  <CardDescription>{highlight.detail}</CardDescription>
                )}
              </CardHeader>
            </Card>
          ))}
        </div>
      </Detalle>
    </div>
  )
}

function Vencimientos() {
  const [abierto, setAbierto] = useState(false)
  return (
    <Collapsible open={abierto} onOpenChange={setAbierto}>
      <CollapsibleTrigger asChild>
        <Button variant="ghost" size="sm" className="-ml-2">
          Todos los vencimientos del calendario
          <ChevronDown className={abierto ? "rotate-180" : undefined} />
        </Button>
      </CollapsibleTrigger>
      <CollapsibleContent className="pt-2">
        <CalendarioView />
      </CollapsibleContent>
    </Collapsible>
  )
}

function QuarterCard({ quarter }: { quarter: QuarterSummary }) {
  const { ir, year } = useArchive()
  const frase = fraseTrimestre(quarter)
  const nombre = quarter.desde_390
    ? "Cuarto trimestre, en el resumen anual"
    : `${["Primer", "Segundo", "Tercer", "Cuarto"][quarter.numero - 1]} trimestre`
  const cifra =
    quarter.estado === "en_curso" || quarter.resultado === null
      ? { valor: quarter.resultado_libro, etiqueta: "según tu libro" }
      : { valor: quarter.resultado, etiqueta: "presentado" }
  return (
    <Card className="gap-4">
      <CardHeader>
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <CardTitle className="text-base">{nombre}</CardTitle>
          <span className="font-mono text-xs text-muted-foreground">
            {codigoDeclaracion({
              modelo: quarter.desde_390 ? "390" : "303",
              periodo: quarter.desde_390 ? "ANUAL" : quarter.trimestre,
            })}
          </span>
        </div>
        <p
          className={`flex items-start gap-2 text-sm font-medium ${TONO_TEXTO[frase.tono]}`}
        >
          <span
            className={`mt-1.5 size-2 shrink-0 rounded-full ${TONO_PUNTO[frase.tono]}`}
          />
          {frase.texto}
        </p>
        <div className="flex items-baseline gap-2">
          <span className="font-mono text-2xl tabular-nums">
            <Euros value={cifra.valor} />
          </span>
          <span className="text-xs text-muted-foreground">
            {cifra.etiqueta}
          </span>
        </div>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 text-sm">
        <Button
          variant="outline"
          size="sm"
          onClick={() =>
            ir({
              pagina: "declaraciones",
              seccion: "iva",
              elemento: quarter.desde_390
                ? `390|${year.ejercicio}|ANUAL`
                : `303|${year.ejercicio}|${quarter.trimestre}`,
            })
          }
        >
          Ver el cálculo <ArrowRight />
        </Button>
        <Detalle clave="inicio-trimestres" titulo="Detalle">
          <div className="flex flex-col gap-2">
            <p
              className={`text-sm ${quarter.comparacion.tono === "error" ? "text-destructive" : quarter.comparacion.tono === "aviso" ? "text-amber-700 dark:text-amber-400" : "text-muted-foreground"}`}
            >
              {quarter.desde_390 && "Comparación anual del 390: "}
              {quarter.comparacion.texto}
            </p>
            {quarter.prioritarios > 0 && (
              <p className="text-sm text-destructive">
                {quarter.prioritarios === 1
                  ? "1 comprobación prioritaria en el cálculo."
                  : `${quarter.prioritarios} comprobaciones prioritarias en el cálculo.`}
              </p>
            )}
            {quarter.aceptada && (
              <p className="text-xs text-muted-foreground">
                {quarter.cerrado
                  ? "Expediente cerrado por el titular. Cerrar no modifica los importes ni elimina sus diferencias."
                  : "Revisión registrada. Aceptar no modifica los importes ni elimina sus diferencias."}
              </p>
            )}
            <p className="text-muted-foreground">
              Según el libro{" "}
              <span className="font-mono">
                <Euros value={quarter.resultado_libro} />
              </span>{" "}
              ·{" "}
              {quarter.desde_390
                ? "declarado en el 390"
                : "declarado en el 303"}{" "}
              <span className="font-mono">
                <Euros value={quarter.resultado} />
              </span>
            </p>
            <dl className="grid grid-cols-[1fr_auto_auto] gap-x-3 gap-y-1">
              <dt />
              <dd className="text-right text-xs text-muted-foreground">
                Declarado
              </dd>
              <dd className="text-right text-xs text-muted-foreground">LROE</dd>
              {quarter.cifras.map((cell) => (
                <QuarterRow
                  key={cell.key}
                  label={cell.label}
                  declared={cell.declared}
                  lroe={cell.lroe}
                  differs={cell.differs}
                />
              ))}
            </dl>
            <p className="text-xs text-muted-foreground">
              {quarter.avisos.alta + quarter.avisos.media} comprobaciones
              pendientes · {quarter.avisos.aceptados} aceptadas o cerradas
            </p>
            <p className="text-xs text-muted-foreground">
              LROE del {quarter.trimestre}: {quarter.lroe.gastos} gastos ·{" "}
              {quarter.lroe.ingresos} ingresos
              {quarter.sin_pdf > 0 && ` · ${quarter.sin_pdf} sin PDF`}
            </p>
          </div>
        </Detalle>
      </CardContent>
    </Card>
  )
}

function QuarterRow({
  label,
  declared,
  lroe,
  differs,
}: {
  label: string
  declared: string | null
  lroe: string
  differs: boolean
}) {
  const tone = differs ? "text-destructive" : ""
  return (
    <>
      <dt className="truncate text-muted-foreground">{label}</dt>
      <dd className={`text-right font-mono tabular-nums ${tone}`}>
        <Euros value={declared} />
      </dd>
      <dd className={`text-right font-mono tabular-nums ${tone}`}>
        <Euros value={lroe} />
      </dd>
    </>
  )
}

export function ServidorAnterior() {
  return (
    <Alert variant="destructive">
      <AlertTitle>El servidor en marcha es de otra versión</AlertTitle>
      <AlertDescription>
        No trae el resumen de la revisión por periodo, así que los pendientes de
        cada trimestre no son fiables. Reinicia el servidor con la versión de
        este panel.
      </AlertDescription>
    </Alert>
  )
}
