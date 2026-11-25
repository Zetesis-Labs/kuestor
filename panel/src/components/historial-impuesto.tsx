import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import {
  cargarDetalleDeclaracion,
  type IdentidadExpediente,
} from "@/lib/declaraciones"
import { formatDate } from "@/lib/text"

export function HistorialImpuesto({
  clave,
  revision = 0,
}: {
  clave: IdentidadExpediente
  revision?: number
}) {
  const { data, error } = useLoad(
    () => cargarDetalleDeclaracion(clave),
    `historial|${clave.modelo}|${clave.ejercicio}|${clave.periodo}|${revision}`
  )
  if (error)
    return (
      <Alert variant="destructive">
        <AlertDescription>
          No se pudo consultar el historial: {error}
        </AlertDescription>
      </Alert>
    )
  if (!data) return <Skeleton className="h-36 w-full" />
  if (data.versiones.length === 0)
    return (
      <p className="text-sm text-muted-foreground">
        No hay versiones ni hechos de preparación registrados para este período.
      </p>
    )
  return (
    <div className="space-y-3">
      <p className="text-sm text-muted-foreground">
        Cada versión conserva las cifras y fuentes de su preparación. Los hechos
        posteriores constan por separado.
      </p>
      {[...data.versiones].reverse().map((item) => (
        <section
          key={item.version.id}
          className="rounded-lg border bg-card p-4"
          aria-label={`Versión ${item.version.id}`}
        >
          <div className="flex flex-wrap items-start justify-between gap-2">
            <div>
              <h3 className="font-semibold">
                {item.version.corrige_version_id
                  ? "Corrección histórica"
                  : "Versión preparada"}{" "}
                · {formatDate(item.version.momento.slice(0, 10))}
              </h3>
              <p className="text-xs text-muted-foreground">
                {item.version.actor} · huella {item.version.sha256.slice(0, 12)}
                …
              </p>
            </div>
            <Badge variant="outline">
              {item.estado.estado.replaceAll("_", " ")}
            </Badge>
          </div>
          <dl className="mt-3 grid gap-x-3 gap-y-1 text-sm sm:grid-cols-[max-content_auto]">
            {Object.entries(item.version.instantanea.cifras).map(
              ([casilla, valor]) => (
                <div key={casilla} className="contents">
                  <dt className="text-muted-foreground">{casilla}</dt>
                  <dd className="font-mono tabular-nums">{valor}</dd>
                </div>
              )
            )}
          </dl>
          <p className="mt-2 text-xs text-muted-foreground">
            {item.version.instantanea.fuentes.length} fuentes conservadas en
            esta versión.
          </p>
          {item.hechos.length > 0 ? (
            <ol className="mt-3 space-y-2 border-t pt-3">
              {item.hechos.map((hecho) => (
                <li key={hecho.id} className="border-l-2 pl-3 text-sm">
                  <span className="font-medium">
                    {hecho.tipo.replaceAll("_", " ")}
                  </span>{" "}
                  · {formatDate(hecho.momento.slice(0, 10))} · {hecho.actor}
                  {hecho.contraste && (
                    <span className="block text-xs text-muted-foreground">
                      {hecho.contraste.verificado
                        ? "Contraste completo"
                        : `${hecho.contraste.pendientes.length} comprobaciones pendientes`}
                    </span>
                  )}
                </li>
              ))}
            </ol>
          ) : (
            <p className="mt-3 text-xs text-muted-foreground">
              No hay hechos posteriores registrados para esta versión.
            </p>
          )}
        </section>
      ))}
    </div>
  )
}
