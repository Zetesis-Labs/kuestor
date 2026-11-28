import { useState } from "react"
import { AlertTriangle, Info, OctagonAlert } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { lroeSummary } from "@/lib/lroe"
import { CODE_LABELS, SEVERITY_LABELS } from "@/lib/models"
import { formatDate } from "@/lib/text"
import type { LroeRecord } from "@/lib/types"
import type { Severity, Warning } from "@/lib/vat"

const REGISTROS_VISIBLES = 4

const ICONS = { alta: OctagonAlert, media: AlertTriangle, baja: Info }
const TONES: Record<Severity, string> = {
  alta: "text-destructive",
  media: "text-amber-600 dark:text-amber-400",
  baja: "text-muted-foreground",
}

export function SeverityBadge({ severity }: { severity: Severity }) {
  return (
    <Badge variant={severity === "alta" ? "destructive" : "outline"}>
      {SEVERITY_LABELS[severity]}
    </Badge>
  )
}

export function WarningList({
  warnings,
  prefix,
  onBox,
  records,
  onRecord,
}: {
  warnings: (Warning & { periodo?: string })[]
  prefix?: (warning: Warning & { periodo?: string }) => string | null
  onBox?: (warning: Warning) => void
  records?: Map<string, LroeRecord>
  onRecord?: (record: LroeRecord) => void
}) {
  const [showAll, setShowAll] = useState(false)
  const minor = warnings.filter((item) => item.gravedad === "baja")
  const shown = showAll
    ? warnings
    : warnings.filter((item) => item.gravedad !== "baja")
  if (!warnings.length) {
    return (
      <p className="text-sm text-muted-foreground">
        No hay avisos registrados en este cálculo.
      </p>
    )
  }
  return (
    <div className="flex flex-col gap-1.5">
      <ul className="flex flex-col gap-1.5 text-sm">
        {shown.map((warning, index) => {
          const Icon = ICONS[warning.gravedad]
          const label = prefix?.(warning)
          return (
            <li key={`${warning.codigo}-${warning.casilla ?? ""}-${index}`}>
              <button
                type="button"
                className={`flex w-full items-start gap-2 text-left ${onBox && warning.casilla ? "cursor-pointer hover:underline" : "cursor-default"}`}
                onClick={() => onBox && warning.casilla && onBox(warning)}
              >
                <Icon
                  className={`mt-0.5 size-4 shrink-0 ${TONES[warning.gravedad]}`}
                />
                <span>
                  {label && (
                    <span className="mr-1.5 font-mono text-xs text-muted-foreground">
                      {label}
                    </span>
                  )}
                  <span className="mr-1.5 text-xs font-medium text-muted-foreground">
                    {CODE_LABELS[warning.codigo] ?? warning.codigo}
                  </span>
                  {warning.texto}
                </span>
              </button>
              {warning.fuente && (
                <p className="ml-6 text-xs text-muted-foreground">
                  Fuente:{" "}
                  {/^https?:\/\//.test(warning.fuente) ? (
                    <a
                      href={warning.fuente}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="underline underline-offset-2"
                    >
                      Documento oficial
                    </a>
                  ) : (
                    warning.fuente
                  )}
                </p>
              )}
              {records &&
                onRecord &&
                warning.registros &&
                warning.registros.length > 0 && (
                  <Registros
                    ids={warning.registros}
                    records={records}
                    onRecord={onRecord}
                  />
                )}
            </li>
          )
        })}
      </ul>
      {minor.length > 0 && (
        <Button
          variant="link"
          size="sm"
          className="h-auto w-fit px-0 text-xs"
          onClick={() => setShowAll((value) => !value)}
        >
          {showAll
            ? "Ocultar los avisos de gravedad baja"
            : `${minor.length} avisos de gravedad baja`}
        </Button>
      )}
    </div>
  )
}

function Registros({
  ids,
  records,
  onRecord,
}: {
  ids: string[]
  records: Map<string, LroeRecord>
  onRecord: (record: LroeRecord) => void
}) {
  const [todos, setTodos] = useState(false)
  const encontrados = ids
    .map((id) => records.get(id))
    .filter((record): record is LroeRecord => record !== undefined)
  const visibles = todos
    ? encontrados
    : encontrados.slice(0, REGISTROS_VISIBLES)
  if (encontrados.length === 0) return null
  return (
    <div className="mt-1 ml-6 flex flex-wrap items-center gap-1">
      <span className="text-xs text-muted-foreground">
        {encontrados.length === 1
          ? "Registro:"
          : `${encontrados.length} registros:`}
      </span>
      {visibles.map((record) => {
        const s = lroeSummary(record)
        return (
          <Badge
            key={record.id}
            variant="outline"
            className="cursor-pointer font-normal hover:bg-muted"
            onClick={() => onRecord(record)}
            title={`${s.counterpart ?? ""} · ${s.total ?? ""} €`}
          >
            <span className="font-mono">{formatDate(record.fecha)}</span>
            <span className="font-mono">{s.number}</span>
            <span className="max-w-32 truncate">{s.counterpart ?? ""}</span>
          </Badge>
        )
      })}
      {encontrados.length > REGISTROS_VISIBLES && (
        <Button
          variant="link"
          size="sm"
          className="h-auto px-0 text-xs"
          onClick={() => setTodos((v) => !v)}
        >
          {todos ? "menos" : `y ${encontrados.length - REGISTROS_VISIBLES} más`}
        </Button>
      )}
    </div>
  )
}
