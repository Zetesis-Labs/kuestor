import { useEffect, useState } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { fetchJson, postJson } from "@/lib/api"
import {
  TREATMENT_HELP,
  TREATMENT_LABELS,
  type QueueItem,
  type QueueObject,
  type TreatmentState,
  type WorkQueue,
} from "@/lib/queue"
import { formatDate } from "@/lib/text"

const STATES: TreatmentState[] = ["aceptada", "pendiente", "corregir"]

// ReviewBox marca un elemento que no tiene por qué estar en la cola, como una anotación del LROE; al marcarlo entra.
export function ReviewBox({
  objeto,
  clave,
}: {
  objeto: QueueObject
  clave: string
}) {
  const [item, setItem] = useState<QueueItem | null>(null)
  const [editing, setEditing] = useState<TreatmentState | null>(null)
  const [note, setNote] = useState("")
  const [saving, setSaving] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    fetchJson<WorkQueue>("cola")
      .then((queue) => {
        const found =
          queue.elementos.find(
            (element) => element.objeto === objeto && element.clave === clave
          ) ?? null
        setItem(found)
        setNote(found?.tratamiento?.nota ?? "")
      })
      .catch((error: unknown) =>
        setFailure(error instanceof Error ? error.message : String(error))
      )
  }, [objeto, clave])

  const save = async () => {
    if (!editing) return
    setSaving(true)
    setFailure(null)
    try {
      const updated = await postJson<QueueItem>("tratar", {
        objeto,
        clave,
        estado: editing,
        nota: note,
      })
      setItem(updated)
      setEditing(null)
    } catch (error) {
      setFailure(error instanceof Error ? error.message : String(error))
    } finally {
      setSaving(false)
    }
  }

  const treatment = item?.tratamiento
  return (
    <div className="flex flex-col gap-2 border-b px-4 py-3 text-sm">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-medium">Revisión</span>
        <span className="text-muted-foreground">
          {treatment
            ? `${TREATMENT_LABELS[treatment.estado]} desde el ${formatDate(treatment.actualizado_el)}${item?.desfasado ? "; la anotación ha cambiado desde entonces" : ""}`
            : "Sin marcar"}
        </span>
        <div className="ml-auto flex gap-1">
          {STATES.map((candidate) => (
            <Button
              key={candidate}
              size="sm"
              variant={
                editing === candidate
                  ? "default"
                  : treatment?.estado === candidate
                    ? "secondary"
                    : "outline"
              }
              title={TREATMENT_HELP[candidate]}
              onClick={() =>
                setEditing((current) =>
                  current === candidate ? null : candidate
                )
              }
            >
              {TREATMENT_LABELS[candidate]}
            </Button>
          ))}
        </div>
      </div>
      {treatment?.nota && !editing && (
        <span className="text-muted-foreground">{treatment.nota}</span>
      )}
      {editing && (
        <form
          className="flex flex-wrap items-center gap-2"
          onSubmit={(event) => {
            event.preventDefault()
            void save()
          }}
        >
          <Input
            value={note}
            onChange={(event) => setNote(event.target.value)}
            placeholder="Nota (opcional)"
            className="max-w-xl flex-1"
            maxLength={2000}
          />
          <Button type="submit" size="sm" disabled={saving}>
            {saving ? "Guardando…" : `Marcar como ${TREATMENT_LABELS[editing]}`}
          </Button>
        </form>
      )}
      {failure && <span className="text-destructive">{failure}</span>}
    </div>
  )
}
