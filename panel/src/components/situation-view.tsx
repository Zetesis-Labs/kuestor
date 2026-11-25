import { useArchive } from "@/components/archive"
import { JsonView } from "@/components/json-view"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useLoad } from "@/hooks/use-json"
import { getJson } from "@/lib/api"

function JsonCard({ ruta, title }: { ruta: string; title: string }) {
  const { data, error } = useLoad(() => getJson<unknown>(ruta), ruta)
  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        <p className="font-mono text-xs text-muted-foreground">{ruta}</p>
      </CardHeader>
      <CardContent>
        {error ? (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        ) : data === null ? (
          <Skeleton className="h-40 w-full" />
        ) : (
          <JsonView value={data} />
        )}
      </CardContent>
    </Card>
  )
}

export function SituationView() {
  const { index, location, navigate } = useArchive()
  const periods = index.conjuntos.filter((set) =>
    set.ruta.startsWith("asistencia/periodos/")
  )
  const history = index.conjuntos.filter((set) =>
    set.ruta.startsWith("asistencia/historial/")
  )
  const sections = [
    { id: "estado", label: "Estado acreditado", rutas: [index.estado_vigente] },
    {
      id: "periodos",
      label: "Períodos registrados",
      rutas: periods.map((p) => p.ruta),
    },
    {
      id: "confirmaciones",
      label: "Confirmaciones registradas",
      rutas: history.map((h) => h.ruta),
    },
  ]
  const current = sections.some((section) => section.id === location.elemento)
    ? (location.elemento ?? "estado")
    : "estado"

  return (
    <div className="flex max-w-5xl flex-col gap-4">
      <p className="text-sm text-muted-foreground">
        Estado, períodos y confirmaciones conservados. Cada fuente muestra lo
        que consta y sus límites. El perfil fiscal actual está en Configuración
        › Perfil.
      </p>
      <Tabs
        value={current}
        onValueChange={(value) =>
          navigate("configuracion", "antecedentes", value)
        }
      >
        <TabsList className="flex-wrap justify-start gap-1 group-data-horizontal/tabs:h-auto">
          {sections.map((section) => (
            <TabsTrigger
              key={section.id}
              value={section.id}
              className="h-auto min-h-8 px-3 py-1.5 whitespace-normal"
            >
              {section.label}
            </TabsTrigger>
          ))}
        </TabsList>
        {sections.map((section) => (
          <TabsContent
            key={section.id}
            value={section.id}
            className="flex flex-col gap-4 pt-2"
          >
            {section.rutas.length === 0 && (
              <p className="text-sm text-muted-foreground">
                No constan documentos en esta sección.
              </p>
            )}
            {section.rutas.map((ruta) => (
              <JsonCard key={ruta} ruta={ruta} title={section.label} />
            ))}
          </TabsContent>
        ))}
      </Tabs>
    </div>
  )
}
