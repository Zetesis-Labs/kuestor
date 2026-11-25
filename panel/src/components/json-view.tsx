import { FileText } from "lucide-react"

import { useArchive } from "@/components/archive"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { humanize, isTable, leaf } from "@/lib/json-view"

const SOURCE_LISTS = new Set([
  "fuentes",
  "confirmaciones_fuentes",
  "evidencia_asistencia",
])
const SOURCE_ID = /^src-[0-9a-f]{16}$/

function SourceBadge({ id }: { id: string }) {
  const { resolveSource, openPath } = useArchive()
  const ruta = resolveSource(id)
  if (!ruta) return <Badge variant="outline">{id}</Badge>
  return (
    <Badge variant="secondary" asChild>
      <button
        type="button"
        title={ruta}
        onClick={() => openPath(ruta, id)}
        className="cursor-pointer"
      >
        <FileText />
        {id}
      </button>
    </Badge>
  )
}

function Leaf({ name, value }: { name: string; value: unknown }) {
  const { openPath } = useArchive()
  if (typeof value === "string" && SOURCE_ID.test(value)) {
    return <SourceBadge id={value} />
  }
  const { kind, text } = leaf(name, value)
  if (kind === "empty") return <span className="text-muted-foreground">—</span>
  if (kind === "path") {
    return (
      <button
        type="button"
        onClick={() => openPath(text)}
        className="cursor-pointer text-left font-mono text-xs break-all text-primary underline-offset-4 hover:underline"
      >
        {text}
      </button>
    )
  }
  return (
    <span
      className={
        kind === "money" || kind === "date"
          ? "font-mono tabular-nums"
          : "break-words whitespace-pre-wrap"
      }
    >
      {text}
    </span>
  )
}

export function JsonView({
  value,
  name = "",
}: {
  value: unknown
  name?: string
}) {
  if (Array.isArray(value)) {
    if (value.length === 0) {
      return <span className="text-muted-foreground">—</span>
    }
    if (value.every((item) => item === null || typeof item !== "object")) {
      return (
        <div className="flex flex-wrap gap-1.5">
          {value.map((item, index) =>
            SOURCE_LISTS.has(name) && typeof item === "string" ? (
              <SourceBadge key={index} id={item} />
            ) : (
              <Badge
                key={index}
                variant="outline"
                className="h-auto whitespace-normal"
              >
                <Leaf name={name} value={item} />
              </Badge>
            )
          )}
        </div>
      )
    }
    if (isTable(value)) {
      const columns = [
        ...new Set(value.flatMap((item) => Object.keys(item as object))),
      ]
      return (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                {columns.map((column) => (
                  <TableHead key={column}>{humanize(column)}</TableHead>
                ))}
              </TableRow>
            </TableHeader>
            <TableBody>
              {value.map((item, index) => (
                <TableRow key={index}>
                  {columns.map((column) => (
                    <TableCell
                      key={column}
                      className="max-w-96 align-top whitespace-normal"
                    >
                      <Leaf
                        name={column}
                        value={(item as Record<string, unknown>)[column]}
                      />
                    </TableCell>
                  ))}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )
    }
    return (
      <div className="flex flex-col gap-3">
        {value.map((item, index) => (
          <div key={index} className="rounded-md border p-3">
            <JsonView value={item} name={name} />
          </div>
        ))}
      </div>
    )
  }

  if (value !== null && typeof value === "object") {
    return (
      <dl className="grid grid-cols-1 gap-x-6 gap-y-2.5 text-sm sm:grid-cols-[minmax(9rem,15rem)_1fr]">
        {Object.entries(value).map(([key, item]) => (
          <div key={key} className="contents">
            <dt className="text-muted-foreground">{humanize(key)}</dt>
            <dd className="min-w-0">
              {item !== null &&
              typeof item === "object" &&
              !Array.isArray(item) ? (
                <div className="border-l pl-3">
                  <JsonView value={item} name={key} />
                </div>
              ) : (
                <JsonView value={item} name={key} />
              )}
            </dd>
          </div>
        ))}
      </dl>
    )
  }

  return <Leaf name={name} value={value} />
}
