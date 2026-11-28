import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  ReferenceLine,
  XAxis,
  YAxis,
} from "recharts"

import { useArchive } from "@/components/archive"
import { Euros } from "@/components/status"
import { Alert, AlertDescription } from "@/components/ui/alert"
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
import { getJson } from "@/lib/api"
import { formatEuros } from "@/lib/importes"
import {
  resumenIva,
  serieCuotas,
  serieResultados,
  type PuntoResultado,
  type ResumenIva,
} from "@/lib/iva-serie"
import type { VatYear } from "@/lib/vat"

const SERIES = ["var(--serie-1)", "var(--serie-2)", "var(--serie-3)", "var(--serie-4)"]

const CUOTAS: ChartConfig = {
  devengada: { label: "Cuota devengada", color: "var(--serie-4)" },
  deducible: { label: "IVA deducible", color: "var(--serie-1)" },
}

const euros = (value: number) => formatEuros(Math.round(value * 100))

export function IvaGrafico() {
  const { index, year } = useArchive()
  const { data, error } = useLoad(
    () =>
      Promise.all(
        index.ejercicios.map(async (e) => ({
          ejercicio: e.ejercicio,
          vat: await getJson<VatYear>(e.archivos.iva),
        }))
      ),
    "iva-todos"
  )
  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-72 w-full" />
  const resumenes = data.map((d) => resumenIva(d.ejercicio, d.vat))
  const actual =
    resumenes.find((r) => r.ejercicio === year.ejercicio) ?? resumenes.at(-1)
  if (!actual) return null
  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold">El IVA en cifras</h2>
      <div className="grid gap-4 xl:grid-cols-2">
        <Resultados resumenes={resumenes} actual={actual.ejercicio} />
        <Cuotas resumen={actual} />
      </div>
      <TablaEjercicios resumenes={resumenes} actual={actual.ejercicio} />
    </section>
  )
}

function Resultados({
  resumenes,
  actual,
}: {
  resumenes: ResumenIva[]
  actual: number
}) {
  const ultimos = resumenes.slice(-SERIES.length)
  const serie = serieResultados(ultimos)
  const config: ChartConfig = Object.fromEntries(
    ultimos.map((r, i) => [
      String(r.ejercicio),
      { label: String(r.ejercicio), color: SERIES[i + SERIES.length - ultimos.length] },
    ])
  )
  const filas = serie.map((p) => ({ periodo: p.periodo, ...p.valores }))
  return (
    <Card>
      <CardHeader>
        <CardTitle>Resultado del 303 por trimestre</CardTitle>
        <CardDescription>
          Un color por ejercicio, del más claro al más oscuro. Lo declarado
          cuando existe; si no, lo que sale del libro. El borde rojo marca un
          trimestre cuya declaración difiere del libro.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <ChartContainer config={config} className="h-64 w-full">
          <BarChart data={filas} margin={{ left: 8, right: 8 }} barGap={2}>
            <CartesianGrid vertical={false} />
            <XAxis dataKey="periodo" tickLine={false} axisLine={false} />
            <YAxis
              tickLine={false}
              axisLine={false}
              width={72}
              tickFormatter={euros}
            />
            <ReferenceLine y={0} stroke="var(--border)" />
            <ChartTooltip
              cursor={{ fill: "var(--muted)" }}
              content={<TooltipResultados serie={serie} />}
            />
            <ChartLegend content={<ChartLegendContent />} />
            {ultimos.map((r) => {
              const clave = String(r.ejercicio)
              return (
                <Bar
                  key={clave}
                  dataKey={clave}
                  fill={`var(--color-${clave})`}
                  radius={3}
                  maxBarSize={28}
                  opacity={clave === String(actual) ? 1 : 0.85}
                >
                  {serie.map((p) => (
                    <Cell
                      key={p.periodo}
                      stroke={p.difiere[clave] ? "var(--destructive)" : "none"}
                      strokeWidth={p.difiere[clave] ? 2 : 0}
                    />
                  ))}
                </Bar>
              )
            })}
          </BarChart>
        </ChartContainer>
      </CardContent>
    </Card>
  )
}

function TooltipResultados({
  active,
  payload,
  label,
  serie,
}: {
  active?: boolean
  payload?: { dataKey?: string | number; value?: unknown; color?: string }[]
  label?: unknown
  serie: PuntoResultado[]
}) {
  if (!active || !payload?.length) return null
  const punto = serie.find((p) => p.periodo === label)
  return (
    <div className="rounded-lg border bg-background p-2 text-xs shadow-sm">
      <p className="mb-1 font-medium">{String(label)}</p>
      {payload.map((item) => {
        const clave = String(item.dataKey)
        const origen = punto?.origen[clave]
        return (
          <p key={clave} className="flex items-center gap-2">
            <span
              className="size-2 rounded-sm"
              style={{ background: item.color }}
            />
            <span className="text-muted-foreground">{clave}</span>
            <span className="ml-auto font-mono tabular-nums">
              {typeof item.value === "number" ? euros(item.value) : "—"}
            </span>
            <span className="text-muted-foreground">
              {origen === "libro" ? "según el libro" : origen === "declarado" ? "declarado" : ""}
              {punto?.difiere[clave] ? " · difiere" : ""}
            </span>
          </p>
        )
      })}
    </div>
  )
}

function Cuotas({ resumen }: { resumen: ResumenIva }) {
  const filas = serieCuotas(resumen)
  return (
    <Card>
      <CardHeader>
        <CardTitle>Cuota devengada frente a IVA deducible, {resumen.ejercicio}</CardTitle>
        <CardDescription>
          Según el LROE. La diferencia entre ambas es el resultado de cada
          trimestre; el 4T se liquida en el 390.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <ChartContainer config={CUOTAS} className="h-64 w-full">
          <BarChart data={filas} margin={{ left: 8, right: 8 }} barGap={2}>
            <CartesianGrid vertical={false} />
            <XAxis dataKey="periodo" tickLine={false} axisLine={false} />
            <YAxis
              tickLine={false}
              axisLine={false}
              width={72}
              tickFormatter={euros}
            />
            <ChartTooltip
              cursor={{ fill: "var(--muted)" }}
              content={({ active, payload, label }) => {
                if (!active || !payload?.length) return null
                const fila = filas.find((f) => f.periodo === label)
                return (
                  <div className="rounded-lg border bg-background p-2 text-xs shadow-sm">
                    <p className="mb-1 font-medium">{String(label)}</p>
                    {payload.map((item) => (
                      <p key={String(item.dataKey)} className="flex gap-3">
                        <span className="text-muted-foreground">
                          {CUOTAS[String(item.dataKey)]?.label}
                        </span>
                        <span className="ml-auto font-mono tabular-nums">
                          {typeof item.value === "number" ? euros(item.value) : "—"}
                        </span>
                      </p>
                    ))}
                    {fila?.resultado !== null && fila?.resultado !== undefined && (
                      <p className="mt-1 flex gap-3 border-t pt-1">
                        <span className="text-muted-foreground">Resultado según el libro</span>
                        <span className="ml-auto font-mono tabular-nums">{euros(fila.resultado)}</span>
                      </p>
                    )}
                  </div>
                )
              }}
            />
            <ChartLegend content={<ChartLegendContent />} />
            <Bar dataKey="devengada" fill="var(--color-devengada)" radius={3} maxBarSize={36} />
            <Bar dataKey="deducible" fill="var(--color-deducible)" radius={3} maxBarSize={36} />
          </BarChart>
        </ChartContainer>
      </CardContent>
    </Card>
  )
}

function TablaEjercicios({
  resumenes,
  actual,
}: {
  resumenes: ResumenIva[]
  actual: number
}) {
  return (
    <Card className="py-0">
      <CardContent className="px-0">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="pl-4">Ejercicio</TableHead>
              <TableHead className="text-right">Cuota devengada</TableHead>
              <TableHead className="text-right">IVA deducible</TableHead>
              <TableHead className="text-right">Resultado según el libro</TableHead>
              <TableHead className="text-right">Declarado</TableHead>
              <TableHead className="pr-4">Trimestres que difieren</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {resumenes.map((r) => {
              const difieren = r.trimestres.filter((t) => t.difiere)
              return (
                <TableRow
                  key={r.ejercicio}
                  className={r.ejercicio === actual ? "bg-muted/30" : undefined}
                >
                  <TableCell className="pl-4 font-medium">{r.ejercicio}</TableCell>
                  <Celda c={r.devengadaCentimos} />
                  <Celda c={r.deducibleCentimos} />
                  <Celda c={r.libroCentimos} />
                  <Celda c={r.declaradoCentimos} />
                  <TableCell className={`pr-4 ${difieren.length ? "text-destructive" : "text-muted-foreground"}`}>
                    {difieren.length ? difieren.map((t) => t.periodo).join(", ") : "Ninguno"}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  )
}

function Celda({ c }: { c: number | null }) {
  return (
    <TableCell className="text-right font-mono tabular-nums">
      <Euros value={c === null ? null : (c / 100).toFixed(2)} />
    </TableCell>
  )
}
