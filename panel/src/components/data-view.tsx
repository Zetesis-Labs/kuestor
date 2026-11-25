import { useState } from "react"
import { Search } from "lucide-react"

import { useArchive } from "@/components/archive"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { matches } from "@/lib/text"

export function DataView() {
  const { index, dataSources, assistanceSources, open, openPath } = useArchive()
  const [query, setQuery] = useState("")
  const datasets = [
    ...index.ejercicios.flatMap((year) =>
      Object.values(year.archivos).map((ruta) => ({ ruta, grupo: "datos" }))
    ),
    { ruta: index.documentos_sin_ejercicio, grupo: "datos" },
    ...index.conjuntos,
  ].filter((set) => matches(query, [set.ruta, set.grupo]))
  const sources = [
    ...Object.entries(assistanceSources).map(([id, source]) => ({
      id,
      registro: "asistencia",
      ...source,
    })),
    ...Object.entries(dataSources).map(([id, source]) => ({
      id,
      registro: "datos",
      ...source,
    })),
  ].filter((source) =>
    matches(query, [source.id, source.ruta, source.tipo, source.detalle])
  )

  return (
    <div className="flex flex-col gap-4">
      <div className="relative w-full max-w-sm">
        <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Ruta, tipo o descripción"
          className="pl-8"
        />
      </div>
      <Tabs defaultValue="conjuntos">
        <TabsList>
          <TabsTrigger value="conjuntos">
            Conjuntos JSON ({datasets.length})
          </TabsTrigger>
          <TabsTrigger value="fuentes">
            Fuentes registradas ({sources.length})
          </TabsTrigger>
        </TabsList>
        <TabsContent value="conjuntos" className="pt-2">
          <Card className="py-0">
            <CardContent className="px-0">
              <Table>
                <TableBody>
                  {datasets.map((set) => (
                    <TableRow
                      key={set.ruta}
                      className="cursor-pointer"
                      onClick={() =>
                        open({
                          title: set.ruta.split("/").pop() ?? set.ruta,
                          description: set.ruta,
                          files: [{ label: "Contenido", ruta: set.ruta }],
                        })
                      }
                    >
                      <TableCell className="w-28 pl-4">
                        <Badge variant="outline">{set.grupo}</Badge>
                      </TableCell>
                      <TableCell className="pr-4 font-mono text-xs">
                        {set.ruta}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>
        <TabsContent value="fuentes" className="pt-2">
          <Card className="py-0">
            <CardContent className="px-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="pl-4">Fuente</TableHead>
                    <TableHead>Tipo</TableHead>
                    <TableHead className="pr-4">Ruta y detalle</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {sources.map((source) => (
                    <TableRow
                      key={`${source.registro}-${source.id}`}
                      className="cursor-pointer"
                      onClick={() => openPath(source.ruta, source.id)}
                    >
                      <TableCell className="pl-4 font-mono text-xs">
                        {source.id}
                      </TableCell>
                      <TableCell>
                        <Badge variant="outline">{source.tipo}</Badge>
                      </TableCell>
                      <TableCell className="pr-4 whitespace-normal">
                        <div className="font-mono text-xs break-all">
                          {source.ruta}
                        </div>
                        {source.detalle && (
                          <div className="text-xs text-muted-foreground">
                            {source.detalle}
                          </div>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  )
}
