import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts"

import { useArchive } from "@/components/archive"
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
import { loadRecords } from "@/lib/api"
import {
  contrapartes,
  porcentaje,
  type Contraparte,
  type RankingContrapartes,
} from "@/lib/contrapartes"
import { formatEuros } from "@/lib/importes"
import { anotacion } from "@/lib/lroe"
import { MONTH_LABELS } from "@/lib/ledger"
import {
  nombreConcepto,
  sinFacturaPorMes,
  type SerieSinFactura,
} from "@/lib/sin-factura"
import type { LroeRecord, YearSummary } from "@/lib/types"

const SIN_FACTURA: ChartConfig = {
  total: { label: "Gasto sin factura", color: "var(--serie-3)" },
}

const euros = (value: number) => formatEuros(Math.round(value * 100))

export function ResumenLibro({ year }: { year: YearSummary }) {
  const { index } = useArchive()
  const { data, error } = useLoad(
    () =>
      Promise.all([
        loadRecords<LroeRecord>(year.archivos.lroe),
        Promise.all(
          index.ejercicios.map((e) => loadRecords<LroeRecord>(e.archivos.lroe))
        ),
      ]),
    `resumen-libro|${year.ejercicio}`
  )
  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />
  const [delEjercicio, todos] = data
  const anotaciones = delEjercicio.map(anotacion)
  const clientes = contrapartes(anotaciones, "ingreso")
  const proveedores = contrapartes(anotaciones, "gasto")
  const sinFactura = sinFacturaPorMes(todos.flat().map(anotacion))
  const conceptos = [
    ...new Set(
      anotaciones.filter((a) => a.subcapitulo === "2.2").map((a) => a.concepto)
    ),
  ]

  return (
    <div className="flex flex-col gap-4">
      <div className="grid gap-4 xl:grid-cols-2">
        <Ranking
          titulo={`Clientes de ${year.ejercicio}`}
          descripcion="Base imponible facturada según el LROE (1.1), agrupada por NIF; el nombre es el que más se repite en sus anotaciones."
          ranking={clientes}
        />
        <Ranking
          titulo={`Proveedores de ${year.ejercicio}`}
          descripcion="Base imponible de las facturas recibidas según el LROE (2.1), agrupada por NIF. Los gastos sin factura van aparte."
          ranking={proveedores}
        />
      </div>
      <SinFactura serie={sinFactura} conceptos={conceptos} />
    </div>
  )
}

function Ranking({
  titulo,
  descripcion,
  ranking,
}: {
  titulo: string
  descripcion: string
  ranking: RankingContrapartes
}) {
  const filas = ranking.otros
    ? [...ranking.lista, ranking.otros]
    : ranking.lista
  const maximo = Math.max(...filas.map((f) => f.baseCentimos), 1)
  return (
    <Card>
      <CardHeader>
        <CardTitle>{titulo}</CardTitle>
        <CardDescription>{descripcion}</CardDescription>
      </CardHeader>
      <CardContent className="px-0">
        {filas.length === 0 ? (
          <p className="px-4 text-sm text-muted-foreground">
            Sin registros en el ejercicio.
          </p>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Contraparte</TableHead>
                <TableHead className="w-36">Peso</TableHead>
                <TableHead className="text-right">Base</TableHead>
                <TableHead className="text-right">Cuota</TableHead>
                <TableHead className="pr-4 text-right">Fact.</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filas.map((f) => (
                <FilaRanking
                  key={f.clave}
                  f={f}
                  maximo={maximo}
                  total={ranking.totalCentimos}
                />
              ))}
            </TableBody>
          </Table>
        )}
      </CardContent>
    </Card>
  )
}

function FilaRanking({
  f,
  maximo,
  total,
}: {
  f: Contraparte
  maximo: number
  total: number
}) {
  const ancho = Math.max(2, Math.round((f.baseCentimos / maximo) * 100))
  const otros = f.clave === "otros"
  return (
    <TableRow className={otros ? "text-muted-foreground" : undefined}>
      <TableCell className="max-w-48 pl-4">
        <span className="block truncate font-medium" title={f.nombre}>
          {f.nombre}
        </span>
        {f.nif && (
          <span className="block font-mono text-xs text-muted-foreground">
            {f.nif}
          </span>
        )}
      </TableCell>
      <TableCell>
        <span className="flex items-center gap-2">
          <span className="h-2 flex-1 rounded-sm bg-muted">
            <span
              className={`block h-2 rounded-sm ${otros ? "bg-muted-foreground/40" : "bg-foreground/70"}`}
              style={{ width: `${ancho}%` }}
            />
          </span>
          <span className="w-11 text-right font-mono text-xs text-muted-foreground tabular-nums">
            {porcentaje(f.baseCentimos, total)}%
          </span>
        </span>
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        {formatEuros(f.baseCentimos)}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        {formatEuros(f.cuotaCentimos)}
      </TableCell>
      <TableCell className="pr-4 text-right font-mono tabular-nums">
        {f.n}
      </TableCell>
    </TableRow>
  )
}

function etiquetaMes(mes: string) {
  const [a, m] = mes.split("-")
  return `${MONTH_LABELS[Number(m) - 1]} ${a.slice(2)}`
}

function SinFactura({
  serie,
  conceptos,
}: {
  serie: SerieSinFactura
  conceptos: (string | null)[]
}) {
  if (serie.meses.length === 0) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Gastos sin factura (2.2)</CardTitle>
          <CardDescription>
            No hay anotaciones del subcapítulo 2.2 en el LROE.
          </CardDescription>
        </CardHeader>
      </Card>
    )
  }
  const filas = serie.meses.map((m) => ({
    mes: etiquetaMes(m.mes),
    total: m.totalCentimos / 100,
    n: m.n,
  }))
  return (
    <Card>
      <CardHeader>
        <CardTitle>Gastos sin factura (2.2), mes a mes</CardTitle>
        <CardDescription>
          Todos los ejercicios del LROE. Un mes a cero es un mes sin anotación.
          {conceptos.length > 0 && (
            <>
              {" "}
              Conceptos este ejercicio:{" "}
              {conceptos.map((c) => nombreConcepto(c)).join(", ")}.
            </>
          )}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <ChartContainer config={SIN_FACTURA} className="h-56 w-full">
          <BarChart data={filas} margin={{ left: 8, right: 8 }}>
            <CartesianGrid vertical={false} />
            <XAxis
              dataKey="mes"
              tickLine={false}
              axisLine={false}
              interval={2}
            />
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
                const fila = filas.find((f) => f.mes === label)
                return (
                  <div className="rounded-lg border bg-background p-2 text-xs shadow-sm">
                    <p className="font-medium">{String(label)}</p>
                    <p className="font-mono tabular-nums">
                      {euros(Number(payload[0].value ?? 0))}
                    </p>
                    <p className="text-muted-foreground">
                      {fila?.n === 1
                        ? "1 anotación"
                        : `${fila?.n ?? 0} anotaciones`}
                    </p>
                  </div>
                )
              }}
            />
            <Bar
              dataKey="total"
              fill="var(--color-total)"
              radius={3}
              maxBarSize={24}
            />
          </BarChart>
        </ChartContainer>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Ejercicio</TableHead>
              <TableHead className="text-right">Anotaciones</TableHead>
              <TableHead className="text-right">Meses con anotación</TableHead>
              <TableHead className="text-right">Total</TableHead>
              <TableHead className="text-right">
                Media por mes anotado
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {serie.ejercicios.map((e) => (
              <TableRow key={e.ejercicio}>
                <TableCell className="font-medium">{e.ejercicio}</TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  {e.n}
                </TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  {e.mesesConAnotacion} de 12
                </TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  {formatEuros(e.totalCentimos)}
                </TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  {e.mesesConAnotacion
                    ? formatEuros(
                        Math.round(e.totalCentimos / e.mesesConAnotacion)
                      )
                    : "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  )
}
