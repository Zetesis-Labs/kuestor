import { ExternalLink } from "lucide-react"

import { JsonView } from "@/components/json-view"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { fileUrl, getJson, getText } from "@/lib/api"

const EMBEDDED = new Set(["pdf", "png", "jpg", "jpeg"])
const TEXT = new Set(["md", "txt", "csv", "tsv"])

function extension(ruta: string) {
  return ruta.split(".").pop()?.toLowerCase() ?? ""
}

function Loaded<T>({
  load,
  ruta,
  render,
}: {
  load: () => Promise<T>
  ruta: string
  render: (data: T) => React.ReactNode
}) {
  const { data, error } = useLoad(load, ruta)
  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (data === null) return <Skeleton className="h-64 w-full" />
  return render(data)
}

export function FileView({ ruta }: { ruta: string }) {
  const type = extension(ruta)
  if (EMBEDDED.has(type)) {
    return (
      <iframe
        key={ruta}
        src={fileUrl(ruta)}
        title={ruta}
        className="h-full min-h-[70vh] w-full rounded-md border bg-muted"
      />
    )
  }
  if (type === "json") {
    return (
      <Loaded
        ruta={ruta}
        load={() => getJson<unknown>(ruta)}
        render={(data) => <JsonView value={data} />}
      />
    )
  }
  if (TEXT.has(type)) {
    return (
      <Loaded
        ruta={ruta}
        load={() => getText(ruta)}
        render={(text) => (
          <pre className="overflow-x-auto rounded-md border bg-muted/40 p-4 font-mono text-xs leading-relaxed whitespace-pre-wrap">
            {text}
          </pre>
        )}
      />
    )
  }
  return (
    <Button variant="outline" asChild>
      <a href={fileUrl(ruta)} target="_blank" rel="noreferrer">
        <ExternalLink />
        Abrir {ruta.split("/").pop()}
      </a>
    </Button>
  )
}
