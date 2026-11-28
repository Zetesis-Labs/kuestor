import { useEffect, useRef } from "react"
import { FileText, Search } from "lucide-react"

import { useArchive, useFiltroVista } from "@/components/archive"
import { MostrarMas } from "@/components/mostrar-mas"
import { usePagina } from "@/hooks/use-pagina"
import { Termino } from "@/components/termino"
import { CLASE_ENFOCADO, useEnfoque } from "@/hooks/use-enfoque"
import { Euros } from "@/components/status"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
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
  anotacion,
  claveEsperada,
  faltaPdf,
  lroeKey,
  lroeViewer,
} from "@/lib/lroe"
import { formatEuros } from "@/lib/importes"
import { formatDate, matches } from "@/lib/text"
import type { LroeRecord, YearSummary } from "@/lib/types"

const KIND_LABELS = { gasto: "Gasto", ingreso: "Ingreso", bien: "Bien" }

export function LroeView({ year }: { year: YearSummary }) {
  const { dataSources, open, close, navigate, viewer, location } = useArchive()
  const abiertaPorRuta = useRef<string | null>(null)
  const { data, error } = useLoad(
    () => loadRecords<LroeRecord>(year.archivos.lroe),
    year.archivos.lroe
  )
  useEffect(() => {
    const record = data?.find((item) => lroeKey(item) === location.elemento)
    if (record) {
      const clave = lroeKey(record)
      abiertaPorRuta.current = clave
      if (viewer?.review?.clave !== clave)
        open(lroeViewer(record, dataSources, year.ejercicio))
    } else if (
      abiertaPorRuta.current &&
      viewer?.review?.clave === abiertaPorRuta.current
    ) {
      abiertaPorRuta.current = null
      close()
    }
  }, [
    data,
    dataSources,
    location.elemento,
    viewer,
    open,
    close,
    year.ejercicio,
  ])
  const [query, setQuery] = useFiltroVista(
    `lroe:${year.ejercicio}:busqueda`,
    ""
  )
  const pagina = usePagina(
    (data ?? [])
      .map((record) => ({ record, a: anotacion(record) }))
      .filter((row) =>
        matches(query, [
          row.a.numero,
          row.a.contraparte,
          row.a.concepto,
          row.record.estado_lroe,
        ])
      )
      .toSorted((a, b) => b.record.fecha.localeCompare(a.record.fecha))
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />

  const elemento = location.elemento
  const esElemento = (r: LroeRecord) =>
    elemento !== null &&
    (lroeKey(r) === elemento || claveEsperada(r) === elemento)
  const existe = elemento !== null && data.some(esElemento)
  const rows = elemento
    ? pagina.visibles.some((r) => esElemento(r.record))
      ? pagina.visibles
      : [
          ...pagina.visibles,
          ...data
            .filter(esElemento)
            .map((record) => ({ record, a: anotacion(record) })),
        ]
    : pagina.visibles

  return (
    <div className="flex flex-col gap-4">
      {elemento !== null && !existe && (
        <Alert>
          <AlertDescription>
            La <Termino clave="anotacion_esperada">anotación esperada</Termino>{" "}
            <span className="font-mono text-xs">{elemento}</span> no consta en
            el LROE de {year.ejercicio}: falta o está anulada.
          </AlertDescription>
        </Alert>
      )}
      <div className="relative w-full max-w-sm">
        <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          value={query}
          onChange={(event) => {
            setQuery(event.target.value)
            pagina.reiniciar()
          }}
          placeholder="Número, contraparte, concepto o estado"
          className="pl-8"
        />
      </div>
      <Card className="py-0">
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Fecha</TableHead>
                <TableHead>Tipo</TableHead>
                <TableHead>Número</TableHead>
                <TableHead>Contraparte / bien</TableHead>
                <TableHead className="text-right">Base</TableHead>
                <TableHead className="text-right">Cuota IVA</TableHead>
                <TableHead className="text-right">Total</TableHead>
                <TableHead>Factura</TableHead>
                <TableHead className="pr-4">Estado</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map(({ record, a }) => (
                <FilaLroe key={record.id} enfocada={esElemento(record)}>
                  <TableCell className="pl-4 font-mono tabular-nums">
                    {formatDate(record.fecha)}
                  </TableCell>
                  <TableCell>
                    {a.subcapitulo === "2.2"
                      ? "Sin factura"
                      : KIND_LABELS[record.tipo]}
                  </TableCell>
                  <TableCell className="font-mono">
                    <Button
                      variant="link"
                      className="h-auto justify-start p-0 text-left font-mono"
                      onClick={() => navigate("libro", "lroe", lroeKey(record))}
                      aria-label={`Abrir ficha de ${a.numero || a.contraparte || "anotación"}`}
                    >
                      {a.numero || "Ver ficha"}
                    </Button>
                  </TableCell>
                  <TableCell
                    className="max-w-64 truncate"
                    title={a.contraparte ?? ""}
                  >
                    {a.contraparte ?? "—"}
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    {a.subcapitulo === "2.2" ? (
                      <span className="text-muted-foreground">—</span>
                    ) : (
                      <Euros value={(a.baseCentimos / 100).toFixed(2)} />
                    )}
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    {a.subcapitulo === "2.2" ? (
                      <span className="text-muted-foreground">—</span>
                    ) : (
                      <Euros value={(a.cuotaCentimos / 100).toFixed(2)} />
                    )}
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    {a.subcapitulo === "2.2" ? (
                      formatEuros(a.gastoIrpfCentimos)
                    ) : (
                      <Euros value={(a.totalCentimos / 100).toFixed(2)} />
                    )}
                  </TableCell>
                  <TableCell>
                    <Factura record={record} subcapitulo={a.subcapitulo} />
                  </TableCell>
                  <TableCell className="pr-4">
                    <Badge
                      variant={
                        record.estado_lroe === "Correcto" ? "exito" : "outline"
                      }
                    >
                      {record.estado_lroe}
                    </Badge>
                  </TableCell>
                </FilaLroe>
              ))}
            </TableBody>
          </Table>
          <MostrarMas
            restantes={pagina.restantes}
            mostrados={pagina.visibles.length}
            onClick={pagina.mostrarMas}
          />
        </CardContent>
      </Card>
    </div>
  )
}

function Factura({
  record,
  subcapitulo,
}: {
  record: LroeRecord
  subcapitulo: string
}) {
  if (record.tipo === "bien") return null
  if (record.documentos_originales?.length)
    return (
      <FileText
        className="size-4 text-muted-foreground"
        aria-label={subcapitulo === "2.2" ? "Con justificante" : "Con PDF"}
      />
    )
  if (subcapitulo === "2.2") return null
  if (!faltaPdf(record)) return null
  return <span className="text-xs text-destructive">Sin PDF</span>
}

function FilaLroe({
  enfocada,
  children,
}: {
  enfocada: boolean
  children: React.ReactNode
}) {
  const enfoque = useEnfoque(enfocada)
  return (
    <TableRow
      ref={enfoque}
      className={enfocada ? `bg-muted/40 ${CLASE_ENFOCADO}` : ""}
    >
      {children}
    </TableRow>
  )
}
