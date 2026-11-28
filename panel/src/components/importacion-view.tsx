import { FileText } from "lucide-react"

import { useArchive } from "@/components/archive"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useLoad } from "@/hooks/use-json"
import { getJson } from "@/lib/api"
import {
  FILE_TYPE_LABELS,
  hasChanges,
  recordLabel,
  type ImportReport,
  type RecordChanges,
} from "@/lib/imports"
import { formatDate } from "@/lib/text"

export function ImportacionView() {
  const { index } = useArchive()
  const path = index.importaciones.informe
  const { data: report, error } = useLoad(
    () => getJson<ImportReport>(path),
    path
  )

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>No se ha podido leer la importación</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!report) return <Skeleton className="h-96 w-full" />

  return (
    <div className="flex flex-col gap-4">
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <Summary title="Importación">
          <p className="font-mono text-2xl font-semibold tabular-nums">
            {formatDate(report.fecha)}
          </p>
          <p className="text-sm text-muted-foreground">
            {report.anterior
              ? `Anterior: ${formatDate(report.anterior)}`
              : "Primera importación registrada"}
          </p>
        </Summary>
        <ChangesSummary title="LROE" changes={report.registros?.lroe} />
      </div>

      <Tabs defaultValue="cambios">
        <TabsList className="flex-wrap">
          <TabsTrigger value="cambios">Cambios en el LROE</TabsTrigger>
          <TabsTrigger value="archivos">Exportaciones</TabsTrigger>
        </TabsList>

        <TabsContent value="cambios" className="flex flex-col gap-4 pt-4">
          {report.registros ? (
            <ChangesTable changes={report.registros.lroe} />
          ) : (
            <p className="text-sm text-muted-foreground">
              Primera importación: no hay una anterior con la que comparar las
              anotaciones.
            </p>
          )}
        </TabsContent>

        <TabsContent value="archivos" className="pt-4">
          <ExportsTable report={report} />
        </TabsContent>
      </Tabs>
    </div>
  )
}

function Summary({
  title,
  children,
}: {
  title: string
  children: React.ReactNode
}) {
  return (
    <Card className="gap-2 py-4">
      <CardHeader className="px-4">
        <CardTitle className="text-sm font-medium text-muted-foreground">
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent className="px-4">{children}</CardContent>
    </Card>
  )
}

function ChangesSummary({
  title,
  changes,
}: {
  title: string
  changes: RecordChanges | undefined
}) {
  return (
    <Summary title={`${title} respecto a la anterior`}>
      {changes ? (
        <>
          <p className="font-mono text-2xl font-semibold tabular-nums">
            {changes.nuevos.length +
              changes.modificados.length +
              changes.desaparecidos.length}
          </p>
          <p className="text-sm text-muted-foreground">
            {changes.nuevos.length} nuevos · {changes.modificados.length}{" "}
            modificados · {changes.desaparecidos.length} desaparecidos
          </p>
        </>
      ) : (
        <p className="text-sm text-muted-foreground">Sin anterior</p>
      )}
    </Summary>
  )
}

function ChangesTable({ changes }: { changes: RecordChanges }) {
  const rows = [
    ...changes.nuevos.map((clave) => ({ clave, kind: "Nuevo", cambios: [] })),
    ...changes.modificados.map((item) => ({ ...item, kind: "Modificado" })),
    ...changes.desaparecidos.map((clave) => ({
      clave,
      kind: "Desaparecido",
      cambios: [],
    })),
  ]
  return (
    <Card className="gap-0 py-0">
      <CardHeader className="px-4 py-3">
        <CardTitle className="text-sm font-medium">
          Anotaciones del LROE
          {!hasChanges(changes) && (
            <span className="ml-2 font-normal text-muted-foreground">
              sin cambios respecto a la importación anterior
            </span>
          )}
        </CardTitle>
      </CardHeader>
      {hasChanges(changes) && (
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Cambio</TableHead>
                <TableHead>Tipo</TableHead>
                <TableHead>Fecha</TableHead>
                <TableHead>Número</TableHead>
                <TableHead>Contraparte</TableHead>
                <TableHead className="pr-4">Campos</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((row) => {
                const label = recordLabel(row.clave)
                return (
                  <TableRow key={`${row.kind}|${row.clave}`}>
                    <TableCell className="pl-4">
                      <Badge
                        variant={
                          row.kind === "Modificado" ? "outline" : "secondary"
                        }
                      >
                        {row.kind}
                      </Badge>
                    </TableCell>
                    <TableCell>{label.tipo}</TableCell>
                    <TableCell className="font-mono tabular-nums">
                      {formatDate(label.fecha)}
                    </TableCell>
                    <TableCell className="font-mono">
                      {label.numero || "—"}
                      {label.repeticion && (
                        <span className="text-muted-foreground">
                          {" "}
                          #{label.repeticion}
                        </span>
                      )}
                    </TableCell>
                    <TableCell className="max-w-56 truncate">
                      {label.contraparte ?? "—"}
                    </TableCell>
                    <TableCell className="pr-4">
                      <div className="flex flex-wrap gap-1">
                        {row.cambios.map((change) => (
                          <Badge key={change.campo} variant="outline">
                            {change.campo}: {change.antes || "∅"} →{" "}
                            {change.despues || "∅"}
                          </Badge>
                        ))}
                      </div>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </CardContent>
      )}
    </Card>
  )
}

function ExportsTable({ report }: { report: ImportReport }) {
  const { openPath } = useArchive()
  return (
    <Card className="py-0">
      <CardContent className="px-0">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="pl-4">Exportación</TableHead>
              <TableHead>Archivo</TableHead>
              <TableHead>Exportado el</TableHead>
              <TableHead className="text-right">Filas</TableHead>
              <TableHead className="pr-4">Ejercicios</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {report.archivos.map((file) => {
              const name = file.ruta.split("/").pop() ?? file.ruta
              const viewable = /\.(csv|tsv)$/i.test(file.ruta)
              return (
                <TableRow key={file.ruta}>
                  <TableCell className="pl-4">
                    {FILE_TYPE_LABELS[file.tipo] ?? file.tipo}
                  </TableCell>
                  <TableCell className="max-w-md truncate">
                    {viewable ? (
                      <Button
                        variant="link"
                        size="sm"
                        className="h-auto px-0"
                        onClick={() => openPath(file.ruta)}
                      >
                        <FileText />
                        {name}
                      </Button>
                    ) : (
                      name
                    )}
                  </TableCell>
                  <TableCell className="font-mono tabular-nums">
                    {formatDate(file.fecha_exportacion)}
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    {file.filas ?? "—"}
                  </TableCell>
                  <TableCell className="pr-4 font-mono">
                    {file.ejercicios?.join(", ") ?? "—"}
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
