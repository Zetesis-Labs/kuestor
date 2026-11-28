import { useMemo } from "react"
import { FileText, Search } from "lucide-react"

import { useArchive, useFiltroVista } from "@/components/archive"
import { CLASE_ENFOCADO, useEnfoque } from "@/hooks/use-enfoque"
import { Euros } from "@/components/status"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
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
  CLASS_LABELS,
  documentRows,
  documentViewer,
  filterDocuments,
  modelLabel,
  type DocumentRow,
} from "@/lib/documents"
import type { TaxDocument } from "@/lib/types"

const PRESENTED = new Set(["justificante", "justificante_presentacion"])

export function DocumentsView() {
  const { index, dataSources, assistanceSources, open, location, navigate } =
    useArchive()
  const { data, error } = useLoad(
    () =>
      Promise.all([
        ...index.ejercicios.map(
          async (year) =>
            [
              year.ejercicio,
              await loadRecords<TaxDocument>(year.archivos.documentos),
            ] as [number | null, TaxDocument[]]
        ),
        loadRecords<TaxDocument>(index.documentos_sin_ejercicio).then(
          (records) => [null, records] as [number | null, TaxDocument[]]
        ),
      ]),
    "documentos"
  )
  const [year, setYear] = useFiltroVista("documentos:ejercicio", "todos")
  const [model, setModel] = useFiltroVista("documentos:modelo", "todos")
  const [query, setQuery] = useFiltroVista("documentos:busqueda", "")

  const rows = useMemo(
    () => (data ? documentRows(data, dataSources, assistanceSources) : []),
    [data, dataSources, assistanceSources]
  )
  const models = [
    ...new Set(rows.map((row) => row.model).filter(Boolean)),
  ] as string[]
  const years = [...new Set(rows.map((row) => String(row.year)))]
  const filtradas = filterDocuments(rows, { year, model, query })
  const enlazada = rows.find((row) => row.id === location.elemento)
  const fueraDeFiltros =
    enlazada !== undefined && !filtradas.some((row) => row.id === enlazada.id)
  const visible = fueraDeFiltros ? [...filtradas, enlazada] : filtradas

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />

  const openDocument = (row: DocumentRow) =>
    open(documentViewer(row, assistanceSources))

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <Select value={year} onValueChange={setYear}>
          <SelectTrigger
            aria-label="Ejercicio de los documentos"
            className="w-44"
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="todos">Todos los ejercicios</SelectItem>
            {years.map((value) => (
              <SelectItem key={value} value={value}>
                {value === "null" ? "Sin ejercicio" : value}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={model} onValueChange={setModel}>
          <SelectTrigger aria-label="Modelo de los documentos" className="w-64">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="todos">Todos los modelos</SelectItem>
            {models.toSorted().map((value) => (
              <SelectItem key={value} value={value}>
                {modelLabel(value)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="relative w-full max-w-sm">
          <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Registro, observación o archivo"
            className="pl-8"
          />
        </div>
      </div>

      {fueraDeFiltros && (
        <Alert>
          <AlertDescription>
            El documento enlazado se muestra fuera de los filtros activos. Los
            filtros siguen aplicados al resto de la lista.
          </AlertDescription>
        </Alert>
      )}

      <Card className="py-0">
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Ejercicio</TableHead>
                <TableHead>Modelo</TableHead>
                <TableHead>Periodo</TableHead>
                <TableHead>Tipo</TableHead>
                <TableHead className="text-right">Resultado</TableHead>
                <TableHead>Casillas</TableHead>
                <TableHead>Observaciones</TableHead>
                <TableHead className="pr-4 text-right">Documento</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visible.map((row) => (
                <FilaDocumento
                  key={row.id}
                  enfocada={location.elemento === row.id}
                  onClick={() => openDocument(row)}
                >
                  <TableCell className="pl-4 font-mono">
                    {row.year ?? "—"}
                  </TableCell>
                  <TableCell className="font-medium whitespace-normal">
                    {modelLabel(row.model)}
                  </TableCell>
                  <TableCell className="font-mono">
                    {row.period ?? "—"}
                  </TableCell>
                  <TableCell>
                    <Badge
                      variant={PRESENTED.has(row.kind) ? "default" : "outline"}
                    >
                      {CLASS_LABELS[row.kind] ?? row.kind}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    <Euros value={row.result} />
                  </TableCell>
                  <TableCell>
                    {row.valid === null ? (
                      <span className="font-mono text-xs text-muted-foreground">
                        {row.boxes || "—"}
                      </span>
                    ) : (
                      <Badge variant={row.valid ? "secondary" : "destructive"}>
                        {row.boxes} · {row.valid ? "cuadran" : "no cuadran"}
                      </Badge>
                    )}
                  </TableCell>
                  <TableCell className="max-w-md text-xs whitespace-normal text-muted-foreground">
                    {row.description ?? row.status}
                  </TableCell>
                  <TableCell className="pr-4 text-right">
                    <FileText className="ml-auto size-4 text-muted-foreground" />
                  </TableCell>
                </FilaDocumento>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
      <p className="text-xs text-muted-foreground">
        Catálogo de documentos descargados de Hacienda. «Justificante» acredita
        una presentación. «Casillas» cuenta las extraídas del PDF y, en el 303 y
        el 390, si cumplen las sumas del propio modelo. Consulta los cálculos y
        expedientes en{" "}
        <Button
          type="button"
          variant="link"
          size="sm"
          className="h-auto p-0 text-xs"
          onClick={() => navigate("declaraciones", "iva")}
        >
          Impuestos
        </Button>
        .
      </p>
    </div>
  )
}

function FilaDocumento({
  enfocada,
  onClick,
  children,
}: {
  enfocada: boolean
  onClick: () => void
  children: React.ReactNode
}) {
  const enfoque = useEnfoque(enfocada)
  return (
    <TableRow
      ref={enfoque}
      className={`cursor-pointer ${enfocada ? `bg-muted/40 ${CLASE_ENFOCADO}` : ""}`}
      onClick={onClick}
    >
      {children}
    </TableRow>
  )
}
