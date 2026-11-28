import { Fragment } from "react"
import { ArrowRight } from "lucide-react"
import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts"

import { useArchive } from "@/components/archive"
import { Euros } from "@/components/status"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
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
import { formatEuros } from "@/lib/importes"
import {
  chartSeries,
  monthlyLedger,
  quarterTotals,
  yearTotals,
  type MonthRow,
} from "@/lib/ledger"
import { resultOf } from "@/lib/models"
import {
  periodoDeRevision,
  sinResumenPorPeriodo,
  type WorkQueue,
} from "@/lib/queue"
import { ServidorAnterior } from "@/components/home-view"
import type { LroeRecord, YearSummary } from "@/lib/types"
import type { VatYear } from "@/lib/vat"

const CHART: ChartConfig = {
  ingresos: { label: "Base de ingresos", color: "var(--chart-1)" },
  gastos: { label: "Base de gastos", color: "var(--chart-2)" },
}

export function LedgerView({ year }: { year: YearSummary }) {
  const { navigate } = useArchive()
  const { data, error } = useLoad(
    () =>
      Promise.all([
        loadRecords<LroeRecord>(year.archivos.lroe),
        getJson<VatYear>(year.archivos.iva),
        fetchJson<WorkQueue>("cola"),
      ]),
    year.archivos.lroe
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />
  const [lroe, vat, queue] = data
  const months = monthlyLedger(lroe, year.ejercicio)
  const series = chartSeries(months)
  const annual = yearTotals(months)
  const totals = [1, 2, 3, 4].map((quarter) => quarterTotals(months, quarter))

  return (
    <div className="flex flex-col gap-4">
      {sinResumenPorPeriodo(queue) && <ServidorAnterior />}
      <Card>
        <CardHeader>
          <CardTitle>Mes a mes, según el LROE</CardTitle>
          <CardDescription>
            Bases imponibles de ingresos y gastos por mes de expedición, solo
            filas «Correcto».
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ChartContainer config={CHART} className="h-56 w-full">
            <BarChart data={series} margin={{ left: 8, right: 8 }}>
              <CartesianGrid vertical={false} />
              <XAxis dataKey="mes" tickLine={false} axisLine={false} />
              <YAxis
                tickLine={false}
                axisLine={false}
                width={64}
                tickFormatter={(value: number) => formatEuros(value * 100)}
              />
              <ChartTooltip
                content={
                  <ChartTooltipContent
                    formatter={(value, name) => (
                      <span className="flex w-full justify-between gap-4">
                        <span className="text-muted-foreground">
                          {CHART[name as keyof typeof CHART]?.label}
                        </span>
                        <span className="font-mono tabular-nums">
                          {formatEuros(Number(value) * 100)}
                        </span>
                      </span>
                    )}
                  />
                }
              />
              <ChartLegend content={<ChartLegendContent />} />
              <Bar dataKey="ingresos" fill="var(--color-ingresos)" radius={3} />
              <Bar dataKey="gastos" fill="var(--color-gastos)" radius={3} />
            </BarChart>
          </ChartContainer>
        </CardContent>
      </Card>

      <Card className="py-0">
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Mes</TableHead>
                <TableHead className="text-right">Ingresos</TableHead>
                <TableHead className="text-right">Base</TableHead>
                <TableHead className="text-right">IVA repercutido</TableHead>
                <TableHead className="text-right">Retención</TableHead>
                <TableHead className="text-right">Gastos</TableHead>
                <TableHead className="text-right">Base</TableHead>
                <TableHead className="text-right">IVA soportado</TableHead>
                <TableHead className="pr-4 text-right">IVA deducible</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {[1, 2, 3, 4].map((quarter) => {
                const vatQuarter = vat.trimestres[quarter - 1]
                const simulation = vatQuarter.simulacion_303
                const revision = periodoDeRevision(
                  queue.periodos,
                  "303",
                  year.ejercicio,
                  vatQuarter.trimestre
                )
                return (
                  <Fragment key={quarter}>
                    {months
                      .filter(
                        (month) =>
                          Math.floor((Number(month.mes.slice(5, 7)) - 1) / 3) +
                            1 ===
                          quarter
                      )
                      .map((month) => (
                        <MonthLine key={month.mes} month={month} />
                      ))}
                    <MonthLine month={totals[quarter - 1]} total />
                    <TableRow className="bg-muted/40 hover:bg-muted/40">
                      <TableCell colSpan={9} className="px-4 py-3">
                        <div className="flex flex-col gap-2">
                          <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
                            <span>
                              <span className="font-medium">
                                303 del {vatQuarter.trimestre}
                              </span>
                              <span className="text-muted-foreground">
                                {" "}
                                · según el libro{" "}
                              </span>
                              <span className="font-mono tabular-nums">
                                <Euros value={resultOf(simulation)} />
                              </span>
                              <span className="text-muted-foreground">
                                {" "}
                                · declarado{" "}
                              </span>
                              <span className="font-mono tabular-nums">
                                <Euros
                                  value={
                                    vatQuarter.resultado_303 ??
                                    vatQuarter.resultado_390 ??
                                    null
                                  }
                                />
                              </span>
                            </span>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => navigate("declaraciones", "iva")}
                            >
                              Casilla a casilla <ArrowRight />
                            </Button>
                          </div>
                          {revision && revision.pendientes > 0 && (
                            <p className="flex flex-wrap items-center gap-2 text-sm">
                              <span>
                                {revision.pendientes === 1
                                  ? "1 comprobación pendiente"
                                  : `${revision.pendientes} comprobaciones pendientes`}
                                {revision.primero && (
                                  <span className="text-muted-foreground">
                                    {" "}
                                    · {revision.primero}
                                  </span>
                                )}
                              </span>
                              <Button
                                variant="link"
                                size="sm"
                                className="h-auto px-0"
                                onClick={() =>
                                  navigate("discrepancias", "cola")
                                }
                              >
                                Ver en Revisiones
                              </Button>
                            </p>
                          )}
                          {revision?.cerrado && (
                            <p className="text-xs text-muted-foreground">
                              Expediente cerrado por el titular.
                            </p>
                          )}
                        </div>
                      </TableCell>
                    </TableRow>
                  </Fragment>
                )
              })}
              <MonthLine month={annual} total />
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}

function MonthLine({ month, total }: { month: MonthRow; total?: boolean }) {
  const tone = total ? "font-medium" : ""
  const cell = (value: string) => (
    <TableCell className={`text-right font-mono tabular-nums ${tone}`}>
      <Euros value={value} />
    </TableCell>
  )
  return (
    <TableRow className={total ? "bg-muted/20" : undefined}>
      <TableCell className={`pl-4 capitalize ${tone}`}>
        {month.label}
        {month.bienes > 0 && (
          <span className="ml-1.5 text-xs text-muted-foreground">
            {month.bienes} {month.bienes === 1 ? "bien" : "bienes"}
          </span>
        )}
        {month.anulados > 0 && (
          <span className="ml-1.5 text-xs text-muted-foreground">
            {month.anulados} {month.anulados === 1 ? "anulado" : "anulados"}
          </span>
        )}
      </TableCell>
      <TableCell className={`text-right font-mono tabular-nums ${tone}`}>
        {month.ingresos.n || "—"}
      </TableCell>
      {cell(month.ingresos.base)}
      {cell(month.ingresos.cuota)}
      {cell(month.ingresos.retencion)}
      <TableCell className={`text-right font-mono tabular-nums ${tone}`}>
        {month.gastos.n || "—"}
      </TableCell>
      {cell(month.gastos.base)}
      {cell(month.gastos.soportada)}
      <TableCell
        className={`pr-4 text-right font-mono tabular-nums ${tone} ${month.gastos.deducible !== month.gastos.soportada ? "text-destructive" : ""}`}
      >
        <Euros value={month.gastos.deducible} />
      </TableCell>
    </TableRow>
  )
}
