import { useArchive } from "@/components/archive"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { loadRecords } from "@/lib/api"
import type { IdentidadExpediente } from "@/lib/declaraciones"
import { CLASS_LABELS } from "@/lib/documents"
import type { TaxDocument } from "@/lib/types"
import { declarationViewer } from "@/lib/vat"

export function DocumentosArchivadosPeriodo({
  clave,
  excluirIds,
}: {
  clave: IdentidadExpediente
  excluirIds: string[]
}) {
  const { index, dataSources, open } = useArchive()
  const ruta = index.ejercicios.find(
    (item) => item.ejercicio === clave.ejercicio
  )?.archivos.documentos
  const { data, error } = useLoad(
    ruta ? () => loadRecords<TaxDocument>(ruta) : null,
    ruta ?? ""
  )
  if (!ruta) return null
  if (error)
    return (
      <Alert variant="destructive">
        <AlertDescription>
          No se pudieron consultar los documentos archivados del período:{" "}
          {error}
        </AlertDescription>
      </Alert>
    )
  if (!data) return <Skeleton className="h-16 w-full" />

  const archivados = data.filter(
    (documento) =>
      documento.modelo_catalogado === clave.modelo &&
      documento.ejercicio_catalogado === clave.ejercicio &&
      documento.periodo_catalogado === clave.periodo &&
      !excluirIds.includes(documento.id)
  )
  if (archivados.length === 0) return null

  return (
    <section
      className="space-y-2"
      aria-label="Documentos archivados de este período"
    >
      <h3 className="font-medium">Documentos archivados de este período</h3>
      <p className="text-xs text-muted-foreground">
        Su presencia en el archivo no acredita por sí sola la presentación. La
        clase y el estado proceden del catálogo del documento.
      </p>
      <ul className="space-y-2">
        {archivados.map((documento) => {
          const clase =
            CLASS_LABELS[documento.clase_documental] ??
            documento.clase_documental
          const rutaOriginal = dataSources[documento.fuente]?.ruta
          return (
            <li
              key={documento.id}
              className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
            >
              <div className="min-w-0">
                <p className="font-medium">{clase}</p>
                <p className="text-xs break-all text-muted-foreground">
                  {documento.id}
                  {documento.estado_segun_catalogo &&
                    ` · ${documento.estado_segun_catalogo}`}
                </p>
              </div>
              <Button
                variant="outline"
                size="sm"
                onClick={() =>
                  open(
                    declarationViewer(
                      documento,
                      dataSources,
                      `${clase} · ${clave.modelo} ${clave.periodo} ${clave.ejercicio}`
                    )
                  )
                }
              >
                {rutaOriginal ? "Ver documento" : "Ver datos del documento"}
              </Button>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
