import { useState } from "react"
import { ArrowRight, Upload } from "lucide-react"

import { useArchive } from "@/components/archive"
import { TONO_PUNTO } from "@/components/tonos"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { postJson } from "@/lib/api"
import { targetOf, type QueueItem, type TreatmentState } from "@/lib/queue"
import {
  DECISIONES,
  accionPrincipal,
  comoQuedo,
  pendientesEnOrden,
  queOcurre,
  tituloLlano,
} from "@/lib/revision-sencilla"

// RevisionSencilla es lo primero que se ve en Revisiones: solo lo que sigue pidiendo algo, dicho en una frase, con lo
// que hay que hacer y tres decisiones en palabras normales.
export function RevisionSencilla({
  items,
  cubiertos,
  onTreated,
  onCompleta,
}: {
  items: QueueItem[]
  cubiertos: number
  onTreated: (item: QueueItem) => void
  onCompleta: () => void
}) {
  const pendientes = pendientesEnOrden(items)
  const revisadas = items.length - pendientes.length
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <p className="text-2xl font-semibold tracking-tight">
          {pendientes.length === 0
            ? "Nada pendiente de revisar"
            : pendientes.length === 1
              ? "1 cosa por revisar"
              : `${pendientes.length} cosas por revisar`}
        </p>
        <p className="text-sm text-muted-foreground">
          {[
            revisadas > 0
              ? `${revisadas} ya ${revisadas === 1 ? "la diste" : "las diste"} por buenas`
              : null,
            cubiertos > 0
              ? `${cubiertos} ${cubiertos === 1 ? "aviso no aparece" : "avisos no aparecen"} porque cerraste sus declaraciones`
              : null,
          ]
            .filter(Boolean)
            .join(" · ")}
        </p>
      </div>
      {pendientes.length > 0 && (
        <ul className="flex flex-col gap-3">
          {pendientes.map((item) => (
            <li key={`${item.objeto}|${item.clave}`}>
              <Elemento item={item} onTreated={onTreated} />
            </li>
          ))}
        </ul>
      )}
      <Button
        variant="outline"
        size="sm"
        className="w-fit"
        onClick={onCompleta}
      >
        Ver todo: filtros, lo ya revisado y acciones en bloque
      </Button>
    </div>
  )
}

function Elemento({
  item,
  onTreated,
}: {
  item: QueueItem
  onTreated: (item: QueueItem) => void
}) {
  const { ir, openPath, navigate } = useArchive()
  const [decidiendo, setDecidiendo] = useState<TreatmentState | null>(null)
  const [nota, setNota] = useState(item.tratamiento?.nota ?? "")
  const [guardando, setGuardando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const accion = accionPrincipal(item)
  const decision = DECISIONES.find((d) => d.estado === decidiendo)
  const quedo = comoQuedo(item)
  const tono = item.gravedad === "alta" ? "rojo" : "ambar"

  const hacer = () => {
    if (accion.tipo === "subir") {
      navigate("archivo", "subir")
      return
    }
    const destino = targetOf(item)
    if (!destino) {
      openPath(item.clave)
      return
    }
    ir({
      ejercicio: destino.year,
      pagina: destino.page,
      seccion: destino.section,
      elemento: destino.elemento,
    })
  }

  const guardar = async () => {
    if (!decidiendo) return
    setGuardando(true)
    setFallo(null)
    try {
      const actualizado = await postJson<QueueItem>("tratar", {
        objeto: item.objeto,
        clave: item.clave,
        estado: decidiendo,
        nota,
      })
      onTreated(actualizado)
      setDecidiendo(null)
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
    } finally {
      setGuardando(false)
    }
  }

  return (
    <Card className="py-4">
      <CardContent className="flex flex-col gap-3 px-4">
        <div className="flex items-start gap-2">
          <span
            className={`mt-2 size-2 shrink-0 rounded-full ${TONO_PUNTO[tono]}`}
          />
          <div className="flex flex-col gap-1">
            <p className="font-medium">{tituloLlano(item)}</p>
            <p className="text-sm text-muted-foreground">{queOcurre(item)}</p>
            {quedo && <p className="text-xs text-muted-foreground">{quedo}</p>}
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button size="sm" onClick={hacer}>
            {accion.tipo === "subir" ? <Upload /> : null}
            {accion.etiqueta}
            {accion.tipo === "ver" ? <ArrowRight /> : null}
          </Button>
          {DECISIONES.map((d) => (
            <Button
              key={d.estado}
              size="sm"
              variant={decidiendo === d.estado ? "secondary" : "ghost"}
              title={d.ayuda}
              onClick={() =>
                setDecidiendo((actual) =>
                  actual === d.estado ? null : d.estado
                )
              }
            >
              {d.etiqueta}
            </Button>
          ))}
        </div>
        {decision && (
          <form
            className="flex flex-wrap items-center gap-2"
            onSubmit={(evento) => {
              evento.preventDefault()
              void guardar()
            }}
          >
            <span className="text-sm text-muted-foreground">
              {decision.ayuda}.
            </span>
            <Input
              value={nota}
              onChange={(evento) => setNota(evento.target.value)}
              placeholder="Por qué (opcional)"
              aria-label="Nota de la decisión"
              className="max-w-md flex-1"
              maxLength={2000}
              autoFocus
            />
            <Button type="submit" size="sm" disabled={guardando}>
              {guardando ? "Guardando…" : "Guardar"}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => setDecidiendo(null)}
            >
              Cancelar
            </Button>
            {fallo && <span className="text-sm text-destructive">{fallo}</span>}
          </form>
        )}
      </CardContent>
    </Card>
  )
}
