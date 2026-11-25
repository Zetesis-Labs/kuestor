import { Fragment, useState } from "react"
import { ChevronDown, ChevronRight, ExternalLink } from "lucide-react"

import { useArchive } from "@/components/archive"
import { BorradorIVAView } from "@/components/borrador-iva-view"
import { Termino } from "@/components/termino"
import { CLASE_ENFOCADO, useEnfoque } from "@/hooks/use-enfoque"
import { Euros } from "@/components/status"
import { Detalle } from "@/components/detalle"
import { TONO_PUNTO, TONO_TEXTO } from "@/components/tonos"
import { WarningList } from "@/components/warnings"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useLoad } from "@/hooks/use-json"
import { fetchJson, getJson, loadRecords } from "@/lib/api"
import { fraseComparacion, resumirComparacion } from "@/lib/comparacion"
import { codigoDeclaracion, nombreDeclaracion } from "@/lib/nombres"
import { periodoDeRevision, type WorkQueue } from "@/lib/queue"
import { lroeSummary, lroeViewer } from "@/lib/lroe"
import {
  CLASS_LABELS,
  boxRows,
  countBySeverity,
  resultOf,
  type BoxRow,
} from "@/lib/models"
import { formatDate } from "@/lib/text"
import type { IdentidadExpediente } from "@/lib/declaraciones"
import type { LroeRecord, TaxDocument, YearSummary } from "@/lib/types"
import {
  declarationViewer,
  type DeclaredBoxes,
  type Simulation,
  type VatYear,
} from "@/lib/vat"

export function CalculoPeriodoIVA({ clave }: { clave: IdentidadExpediente }) {
  const { index } = useArchive()
  const year = index.ejercicios.find(
    (item) => item.ejercicio === clave.ejercicio
  )
  if (!year)
    return (
      <Alert>
        <AlertDescription>
          El ejercicio {clave.ejercicio} no figura en este archivo.
        </AlertDescription>
      </Alert>
    )
  return (
    <VatView
      year={year}
      periodoUnico={{ modelo: clave.modelo, periodo: clave.periodo }}
    />
  )
}

export function VatView({
  year,
  periodoUnico,
}: {
  year: YearSummary
  periodoUnico?: Pick<IdentidadExpediente, "modelo" | "periodo">
}) {
  const { dataSources, open, location, ir } = useArchive()
  const { data, error } = useLoad(
    () =>
      Promise.all([
        getJson<VatYear>(year.archivos.iva),
        loadRecords<TaxDocument>(year.archivos.documentos),
        loadRecords<LroeRecord>(year.archivos.lroe),
        fetchJson<WorkQueue>("cola").catch(() => null),
      ]),
    year.archivos.iva
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />
  const [vat, documents, lroe, cola] = data
  const revisado = (modelo: string, periodo: string) => {
    const estado = periodoDeRevision(
      cola?.periodos,
      modelo,
      year.ejercicio,
      periodo
    )
    if (!estado || estado.pendientes > 0) return null
    if (estado.cerrado) return "cerrado" as const
    return estado.aceptados > 0 ? ("aceptado" as const) : null
  }
  const byId = indexById(documents)
  const records = indexById(lroe)

  const openDeclaration = (id: string | null, title: string) => {
    const document = id ? byId.get(id) : null
    if (document) open(declarationViewer(document, dataSources, title))
  }
  const openRecord = (record: LroeRecord) =>
    open(lroeViewer(record, dataSources, year.ejercicio))

  const annual = vat.anual
  const paid = annual.ingresado_en_303_casilla_99

  return (
    <div className="flex flex-col gap-4">
      {vat.trimestres
        .filter(
          (quarter) =>
            !periodoUnico ||
            (periodoUnico.modelo === "303" &&
              quarter.trimestre === periodoUnico.periodo)
        )
        .map((quarter) => (
          <ModelCard
            key={quarter.trimestre}
            enfocado={
              location.elemento === `303|${year.ejercicio}|${quarter.trimestre}`
            }
            title={nombreDeclaracion({
              modelo: "303",
              periodo: quarter.trimestre,
              ejercicio: year.ejercicio,
            })}
            codigo={codigoDeclaracion({
              modelo: "303",
              periodo: quarter.trimestre,
            })}
            revisado={
              quarter.resultado_303 === null && quarter.resultado_390 != null
                ? revisado("390", "ANUAL")
                : revisado("303", quarter.trimestre)
            }
            description={
              quarter.liquidacion && quarter.liquidacion !== "303"
                ? `Se liquida en el ${quarter.liquidacion}; abajo, el 303 recompuesto desde el libro.`
                : quarter.declaracion
                  ? `${quarter.otras_versiones.length ? `${quarter.otras_versiones.length} ${quarter.otras_versiones.length === 1 ? "versión" : "versiones"} más. ` : ""}Trimestre cerrado el ${formatDate(quarter.fin_trimestre)}.`
                  : `Trimestre hasta el ${formatDate(quarter.fin_trimestre)}.`
            }
            simulation={quarter.simulacion_303}
            declared={quarter.casillas_declaradas}
            hayDeclaracion={
              quarter.resultado_303 === null && quarter.resultado_390 != null
                ? annual.declaracion_390 !== null
                : quarter.declaracion !== null
            }
            declaredResult={
              quarter.resultado_303 ?? quarter.resultado_390 ?? null
            }
            {...(quarter.resultado_303 === null && quarter.resultado_390 != null
              ? {
                  bookResult: resultOf(annual.simulacion_390),
                  bookIncomplete: annual.simulacion_390.incompleta,
                  bookLabel: "Resultado del 390 según el libro",
                  declaredLabel: "Resultado declarado en el 390",
                }
              : {})}
            records={records}
            onOpenRecord={openRecord}
            onOpenFicha={
              periodoUnico
                ? undefined
                : () =>
                    ir({
                      ejercicio: year.ejercicio,
                      pagina: "declaraciones",
                      seccion: "expedientes",
                      elemento: `303|${year.ejercicio}|${quarter.trimestre}`,
                    })
            }
            onOpenDeclaration={
              quarter.declaracion && quarter.liquidacion === "303"
                ? () =>
                    openDeclaration(
                      quarter.declaracion,
                      `${year.ejercicio} ${quarter.trimestre} · 303`
                    )
                : quarter.resultado_390 != null && annual.declaracion_390
                  ? () =>
                      openDeclaration(
                        annual.declaracion_390,
                        `390 · ${year.ejercicio}`
                      )
                  : null
            }
          />
        ))}
      {(!periodoUnico || periodoUnico.modelo === "390") && (
        <ModelCard
          enfocado={location.elemento === `390|${year.ejercicio}|ANUAL`}
          title={nombreDeclaracion({
            modelo: "390",
            periodo: "ANUAL",
            ejercicio: year.ejercicio,
          })}
          codigo="390"
          revisado={revisado("390", "ANUAL")}
          description={
            annual.declaracion_390
              ? `Ingresado en los 303 según el 390: ${paid.declarado_390 ?? "—"} €; suma de los 303 presentados: ${paid.suma_303_a_ingresar} €.`
              : "No hay 390 de este ejercicio en el archivo; abajo, el 390 recompuesto desde el libro."
          }
          simulation={annual.simulacion_390}
          declared={annual.casillas_declaradas}
          hayDeclaracion={annual.declaracion_390 !== null}
          declaredResult={annual.resultado_390}
          records={records}
          onOpenRecord={openRecord}
          onOpenFicha={
            periodoUnico
              ? undefined
              : () =>
                  ir({
                    ejercicio: year.ejercicio,
                    pagina: "declaraciones",
                    seccion: "expedientes",
                    elemento: `390|${year.ejercicio}|ANUAL`,
                  })
          }
          onOpenDeclaration={
            annual.declaracion_390
              ? () =>
                  openDeclaration(
                    annual.declaracion_390,
                    `390 · ${year.ejercicio}`
                  )
              : null
          }
        />
      )}
      {periodoUnico?.modelo === "303" &&
        !vat.trimestres.some(
          (quarter) => quarter.trimestre === periodoUnico.periodo
        ) && (
          <Alert>
            <AlertDescription>
              No hay cálculo de IVA para este período.
            </AlertDescription>
          </Alert>
        )}
      {!periodoUnico && (
        <BorradorIVAView
          key={year.ejercicio}
          ejercicio={year.ejercicio}
          plegable
        />
      )}
      <Detalle clave="iva-criterio" titulo="Cómo se calcula">
        <p className="text-xs text-muted-foreground">{vat.criterio}</p>
      </Detalle>
    </div>
  )
}

function ModelCard({
  enfocado = false,
  title,
  codigo,
  revisado,
  description,
  simulation,
  declared,
  hayDeclaracion,
  declaredResult,
  declaredLabel = "Resultado declarado",
  bookResult,
  bookIncomplete,
  bookLabel,
  records,
  onOpenRecord,
  onOpenDeclaration,
  onOpenFicha,
}: {
  enfocado?: boolean
  title: string
  codigo: string
  revisado: "aceptado" | "cerrado" | null
  description: string
  simulation: Simulation
  declared: DeclaredBoxes | undefined
  hayDeclaracion: boolean
  declaredResult: string | null
  declaredLabel?: string
  bookResult?: string | null
  bookIncomplete?: boolean
  bookLabel?: string
  records: Map<string, LroeRecord>
  onOpenRecord: (record: LroeRecord) => void
  onOpenDeclaration: (() => void) | null
  onOpenFicha?: () => void
}) {
  const [openBox, setOpenBox] = useState<string | null>(null)
  const rows = boxRows(simulation, declared)
  const counts = countBySeverity(simulation.avisos)
  const totalAvisos = counts.alta + counts.media + counts.baja
  const avisosAltos = simulation.avisos.filter(
    (aviso) => aviso.gravedad === "alta"
  )
  const result = bookResult === undefined ? resultOf(simulation) : bookResult
  const resultIncomplete =
    bookResult === undefined ? simulation.incompleta : bookIncomplete
  const resumen = resumirComparacion({
    simulation,
    declaredResult,
    bookResult,
    bookIncomplete,
    hayDeclaracion,
  })
  const incomplete =
    resumen.estadoResultado === "incompleto" ||
    simulation.incompleta ||
    bookIncomplete
  const enfoque = useEnfoque(enfocado)
  const frase = fraseComparacion(
    resumen,
    declaredResult,
    result,
    hayDeclaracion,
    revisado
  )

  return (
    <Card ref={enfoque} className={enfocado ? CLASE_ENFOCADO : undefined}>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-baseline gap-2">
            <CardTitle>{title}</CardTitle>
            <span className="font-mono text-xs text-muted-foreground">
              {codigo}
            </span>
          </div>
          <div className="flex items-center gap-2 text-sm">
            {onOpenDeclaration && (
              <Button variant="outline" size="sm" onClick={onOpenDeclaration}>
                Ver la declaración <ExternalLink />
              </Button>
            )}
            {onOpenFicha && (
              <Button variant="outline" size="sm" onClick={onOpenFicha}>
                Ficha del período <ChevronRight />
              </Button>
            )}
          </div>
        </div>
        <p
          className={`flex items-start gap-2 text-sm font-medium ${TONO_TEXTO[frase.tono]}`}
        >
          <span
            className={`mt-1.5 size-2 shrink-0 rounded-full ${TONO_PUNTO[frase.tono]}`}
          />
          {frase.texto}
        </p>
        <dl className="grid gap-3 border-y py-3 sm:grid-cols-2">
          <div>
            <dt className="text-xs text-muted-foreground">
              {resultIncomplete
                ? "Resultado parcial según el libro"
                : (bookLabel ?? (
                    <>
                      Resultado{" "}
                      <Termino clave="segun_el_libro">según el libro</Termino>
                    </>
                  ))}
            </dt>
            <dd className="font-mono text-2xl tabular-nums">
              <Euros value={result} />
            </dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">
              <Termino clave="saldo_declarado">{declaredLabel}</Termino>
            </dt>
            <dd className="font-mono text-2xl tabular-nums">
              <Euros value={declaredResult} />
            </dd>
          </div>
        </dl>
        {avisosAltos.length > 0 && !revisado && (
          <WarningList warnings={avisosAltos} />
        )}
      </CardHeader>
      <CardContent>
        <Detalle
          clave="iva-comparacion"
          titulo={`Detalle: casillas, avisos y registros (${rows.length})`}
        >
          <div className="flex flex-col gap-4">
            <p
              className={`text-sm font-medium ${resumen.tono === "error" ? "text-destructive" : resumen.tono === "aviso" ? "text-amber-700 dark:text-amber-400" : ""}`}
            >
              {resumen.texto}
            </p>
            <CardDescription>{description}</CardDescription>
            {incomplete && (
              <p className="text-sm text-amber-700 dark:text-amber-400">
                Cálculo incompleto: hay operaciones fuera del alcance de este
                cálculo. Las cifras afectadas muestran solo lo que Kuestor puede
                recomponer; revisa los avisos antes de preparar el modelo.
              </p>
            )}
            <Badge variant="outline" className="w-fit">
              {hayDeclaracion
                ? `Declaración disponible · ${totalAvisos} ${totalAvisos === 1 ? "aviso" : "avisos"}`
                : "Sin declaración disponible"}
            </Badge>
            {simulation.avisos.length > 0 && (
              <WarningList
                warnings={simulation.avisos}
                records={records}
                onRecord={onOpenRecord}
                onBox={(warning) =>
                  setOpenBox((current) =>
                    current === warning.casilla
                      ? null
                      : (warning.casilla ?? null)
                  )
                }
              />
            )}
            <div className="overflow-hidden rounded-lg border">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-16 pl-3">Casilla</TableHead>
                    <TableHead>Concepto</TableHead>
                    <TableHead className="text-right">Según el libro</TableHead>
                    <TableHead className="text-right">Declarado</TableHead>
                    <TableHead className="pr-3 text-right">
                      Diferencia
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {rows.map((row) => (
                    <Fragment key={row.casilla}>
                      <BoxLine
                        row={row}
                        open={openBox === row.casilla}
                        onToggle={() =>
                          setOpenBox((current) =>
                            current === row.casilla ? null : row.casilla
                          )
                        }
                      />
                      {openBox === row.casilla && row.registros.length > 0 && (
                        <TableRow className="bg-muted/40 hover:bg-muted/40">
                          <TableCell colSpan={5} className="p-0">
                            <RecordList
                              ids={row.registros}
                              records={records}
                              onOpen={onOpenRecord}
                            />
                          </TableCell>
                        </TableRow>
                      )}
                    </Fragment>
                  ))}
                </TableBody>
              </Table>
            </div>
          </div>
        </Detalle>
      </CardContent>
    </Card>
  )
}

function BoxLine({
  row,
  open,
  onToggle,
}: {
  row: BoxRow
  open: boolean
  onToggle: () => void
}) {
  const expandable = row.registros.length > 0
  const tone =
    row.clase === "difiere"
      ? "bg-destructive/10 text-destructive"
      : row.clase === "arrastre"
        ? "bg-amber-50 text-amber-800 dark:bg-amber-950/20 dark:text-amber-400"
        : row.clase === "sin_dato" || row.clase === "desglose"
          ? "text-amber-700 dark:text-amber-400"
          : ""
  const Chevron = open ? ChevronDown : ChevronRight
  return (
    <TableRow
      className={`${expandable ? "cursor-pointer" : ""} ${row.soloDeclarada ? "text-muted-foreground" : ""}`}
      onClick={expandable ? onToggle : undefined}
    >
      <TableCell className="pl-3 font-mono">
        <span className="flex items-center gap-1">
          {expandable ? (
            <Chevron className="size-3.5 text-muted-foreground" />
          ) : (
            <span className="size-3.5" />
          )}
          {row.casilla}
        </span>
      </TableCell>
      <TableCell>
        {row.concepto}
        {expandable && (
          <span className="ml-1.5 text-xs text-muted-foreground">
            {row.registros.length} registros
          </span>
        )}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        <Euros value={row.libro} unidad={row.unidad} />
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        <Euros value={row.declarado} unidad={row.unidad} />
      </TableCell>
      <TableCell className={`pr-3 text-right font-mono tabular-nums ${tone}`}>
        {row.clase === "sin_dato" ? (
          <span>Sin dato comparable</span>
        ) : row.diferencia ? (
          <span className="flex items-center justify-end gap-1.5">
            <Euros value={row.diferencia} unidad={row.unidad} />
            {row.clase && (
              <Badge
                variant={row.clase === "difiere" ? "destructive" : "outline"}
                className="font-sans"
              >
                {CLASS_LABELS[row.clase]}
              </Badge>
            )}
          </span>
        ) : (
          <span className="text-muted-foreground">—</span>
        )}
      </TableCell>
    </TableRow>
  )
}

function RecordList({
  ids,
  records,
  onOpen,
}: {
  ids: string[]
  records: Map<string, LroeRecord>
  onOpen: (record: LroeRecord) => void
}) {
  const found = ids
    .map((id) => records.get(id))
    .filter((record): record is LroeRecord => record !== undefined)
    .toSorted((a, b) => a.fecha.localeCompare(b.fecha))
  return (
    <Table>
      <TableBody>
        {found.map((record) => {
          const summary = lroeSummary(record)
          return (
            <TableRow
              key={record.id}
              className="cursor-pointer text-xs"
              onClick={(event) => {
                event.stopPropagation()
                onOpen(record)
              }}
            >
              <TableCell className="w-24 pl-8 font-mono tabular-nums">
                {formatDate(record.fecha)}
              </TableCell>
              <TableCell className="w-28 font-mono">{summary.number}</TableCell>
              <TableCell className="max-w-72 truncate">
                {summary.counterpart ?? "—"}
              </TableCell>
              <TableCell className="text-right font-mono tabular-nums">
                <Euros value={summary.base} />
              </TableCell>
              <TableCell className="text-right font-mono tabular-nums">
                <Euros value={summary.vat} />
              </TableCell>
              <TableCell className="pr-3 text-right font-mono tabular-nums">
                <Euros value={summary.total} />
              </TableCell>
            </TableRow>
          )
        })}
      </TableBody>
    </Table>
  )
}

function indexById<T extends { id: string }>(records: T[]) {
  return new Map(records.map((record) => [record.id, record]))
}
