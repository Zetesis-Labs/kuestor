import { useArchive } from "@/components/archive"
import { BienesActuacionesView } from "@/components/bienes-actuaciones-view"
import { Euros } from "@/components/status"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Card, CardContent } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useLoad } from "@/hooks/use-json"
import { loadRecords } from "@/lib/api"
import { bienesDe, columnasBien, totalesBienes } from "@/lib/bienes"
import { lroeViewer } from "@/lib/lroe"
import { formatDate } from "@/lib/text"
import type { LroeRecord, YearSummary } from "@/lib/types"

const centimosAEuros = (centimos: number | null) =>
  centimos === null ? null : (centimos / 100).toFixed(2)

export function BienesView({ year }: { year: YearSummary }) {
  return (
    <div className="flex flex-col gap-8">
      <BienesActuacionesView year={year} />
      <ResumenBienes year={year} />
    </div>
  )
}

function ResumenBienes({ year }: { year: YearSummary }) {
  const { dataSources, open } = useArchive()
  const { data, error } = useLoad(
    () => loadRecords<LroeRecord>(year.archivos.lroe),
    year.archivos.lroe
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-64 w-full" />

  const registros = bienesDe(data)
  const filas = registros.map((registro) => ({
    registro,
    bien: columnasBien(registro),
  }))
  const totales = totalesBienes(filas.map((fila) => fila.bien))

  return (
    <section className="flex flex-col gap-4">
      <h2 className="font-medium">Resumen derivado del archivo</h2>
      <Alert>
        <AlertDescription>
          Los bienes de inversión salen de la consulta al LROE (subcapítulos 3.1
          y 3.2), que no informa importes ni amortización: por eso esas columnas
          van vacías. Un bien se imputa al ejercicio de su fecha de operación
          aunque el servicio lo repita en los ejercicios siguientes. Para el IVA
          solo es bien de inversión el que cuesta 3.005,06 € o más (base de la
          línea de su factura en el 2.1); el 303 avisa de esos y de los bienes
          cuya factura no está en el 2.1 del trimestre.
        </AlertDescription>
      </Alert>
      {filas.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Sin bienes de inversión en el LROE de {year.ejercicio}
        </p>
      ) : (
        <Card className="py-0">
          <CardContent className="px-0">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="pl-4">Fecha de operación</TableHead>
                  <TableHead>Descripción</TableHead>
                  <TableHead className="text-right">Importe</TableHead>
                  <TableHead className="text-right">Cuota IVA</TableHead>
                  <TableHead className="text-right">% amortización</TableHead>
                  <TableHead className="text-right">
                    Cuota de amortización
                  </TableHead>
                  <TableHead className="pr-4">Estado</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {filas.map(({ registro, bien }) => (
                  <TableRow
                    key={bien.id}
                    className="cursor-pointer"
                    onClick={() => open(lroeViewer(registro, dataSources, year.ejercicio))}
                  >
                    <TableCell className="pl-4 font-mono tabular-nums">
                      {formatDate(bien.fechaOperacion)}
                    </TableCell>
                    <TableCell>
                      <button
                        type="button"
                        className="rounded text-left underline-offset-4 hover:underline focus-visible:outline-2"
                        onClick={(event) => {
                          event.stopPropagation()
                          open(lroeViewer(registro, dataSources, year.ejercicio))
                        }}
                      >
                        {bien.descripcion ?? "Ver ficha del bien"}
                      </button>
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      <Euros value={centimosAEuros(bien.baseCentimos)} />
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      <Euros value={centimosAEuros(bien.cuotaIvaCentimos)} />
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {bien.porcentajeAmortizacion ?? "—"}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      <Euros
                        value={centimosAEuros(bien.cuotaAmortizacionCentimos)}
                      />
                    </TableCell>
                    <TableCell className="pr-4">{bien.estado}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
              <TableFooter>
                <TableRow>
                  <TableCell className="pl-4" colSpan={2}>
                    Total ({totales.n})
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    {totales.base}
                  </TableCell>
                  <TableCell />
                  <TableCell />
                  <TableCell className="text-right font-mono tabular-nums">
                    {totales.amortizacion}
                  </TableCell>
                  <TableCell />
                </TableRow>
              </TableFooter>
            </Table>
          </CardContent>
        </Card>
      )}
    </section>
  )
}
