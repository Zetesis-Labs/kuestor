import { Search } from "lucide-react"

import { useArchive, useFiltroVista } from "@/components/archive"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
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
import { getJson } from "@/lib/api"
import { categoryLabel, filterNas, nasViewer, type NasCatalog } from "@/lib/nas"

const PREFIX = "originales/smb/"

function split(ruta: string) {
  const relative = ruta.startsWith(PREFIX) ? ruta.slice(PREFIX.length) : ruta
  const index = relative.lastIndexOf("/")
  return { folder: relative.slice(0, index), name: relative.slice(index + 1) }
}

export function NasView() {
  const { index, dataSources, open } = useArchive()
  const { data, error } = useLoad(
    () => getJson<NasCatalog>(index.documentos_nas),
    index.documentos_nas
  )
  const [category, setCategory] = useFiltroVista("archivo:categoria", "todas")
  const [query, setQuery] = useFiltroVista("archivo:busqueda", "")

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />

  const visible = filterNas(data.registros, { category, query })
  const categories = Object.entries(data.resumen).toSorted(
    (a, b) => b[1] - a[1]
  )

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <Select value={category} onValueChange={setCategory}>
          <SelectTrigger className="w-64">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="todas">
              Todas las categorías ({data.registros.length})
            </SelectItem>
            {categories.map(([value, count]) => (
              <SelectItem key={value} value={value}>
                {categoryLabel(value)} ({count})
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="relative w-full max-w-sm">
          <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Nombre o carpeta"
            className="pl-8"
          />
        </div>
      </div>

      <Card className="py-0">
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Categoría</TableHead>
                <TableHead>Año</TableHead>
                <TableHead>Documento</TableHead>
                <TableHead>Copia de</TableHead>
                <TableHead className="pr-4">Datos extraídos</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visible.map((record) => {
                const { folder, name } = split(record.ruta)
                return (
                  <TableRow
                    key={record.id}
                    className="cursor-pointer"
                    onClick={() => open(nasViewer(record, dataSources))}
                  >
                    <TableCell className="pl-4">
                      <Badge variant="outline">
                        {categoryLabel(record.categoria)}
                      </Badge>
                    </TableCell>
                    <TableCell className="font-mono">
                      {record.ejercicio_en_ruta ?? "—"}
                    </TableCell>
                    <TableCell className="max-w-xl whitespace-normal">
                      <div className="font-medium break-all">{name}</div>
                      <div className="text-xs break-all text-muted-foreground">
                        {folder}
                      </div>
                    </TableCell>
                    <TableCell className="max-w-56 text-xs whitespace-normal text-muted-foreground">
                      {record.copia_de
                        .map((id) => dataSources[id]?.ruta.split("/").pop())
                        .join(", ") || "—"}
                    </TableCell>
                    <TableCell className="pr-4">
                      <div className="flex flex-wrap gap-1">
                        {record.validacion && (
                          <Badge
                            variant={
                              record.validacion.cumple
                                ? "secondary"
                                : "destructive"
                            }
                          >
                            {record.modelo}{" "}
                            {record.validacion.cumple ? "cuadra" : "no cuadra"}
                          </Badge>
                        )}
                        {record.numero_valores ? (
                          <Badge variant="outline">
                            {record.numero_valores} valores
                          </Badge>
                        ) : null}
                        {record.texto && <Badge variant="outline">texto</Badge>}
                      </div>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>
            Fuera del archivo consultable ({data.excluidos.length})
          </CardTitle>
          <p className="text-sm text-muted-foreground">
            No se extraen ni se pueden abrir desde el panel. Clasificación en{" "}
            <span className="font-mono">{data.clasificacion}</span>.
          </p>
        </CardHeader>
        <CardContent className="flex flex-col gap-1.5 text-sm">
          {data.excluidos.map((item) => (
            <div key={item.ruta} className="flex flex-wrap items-center gap-2">
              <Badge variant="outline">{categoryLabel(item.categoria)}</Badge>
              <span className="break-all text-muted-foreground">
                {split(item.ruta).name}
              </span>
            </div>
          ))}
        </CardContent>
      </Card>
    </div>
  )
}
