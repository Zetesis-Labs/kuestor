import { useState } from "react"
import { ExternalLink } from "lucide-react"

import { useArchive } from "@/components/archive"
import { FacturaFicha } from "@/components/factura-ficha"
import { FileView } from "@/components/file-view"
import { esOriginal, InterpretacionDocumento } from "@/components/interpretacion-documento"
import { JsonView } from "@/components/json-view"
import { ReviewBox } from "@/components/review-box"
import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { fileUrl } from "@/lib/api"
import type { ViewerRequest } from "@/lib/types"

function Contenido({ viewer }: { viewer: ViewerRequest }) {
  const [tab, setTab] = useState(viewer.ficha ? "ficha" : viewer.data !== undefined ? "datos" : "archivo-0")
  const tabs = [
    ...(viewer.ficha ? [{ id: "ficha", label: "Ficha" }] : []),
    ...(viewer.data !== undefined ? [{ id: "datos", label: "Datos de origen" }] : []),
    ...viewer.files.map((file, index) => ({ id: `archivo-${index}`, label: file.label })),
    ...(viewer.ficha && viewer.review ? [{ id: "revision", label: "Revisión" }] : []),
  ]

  return (
    <Tabs value={tab} onValueChange={setTab} className="min-h-0 flex-1">
      <SheetHeader className="border-b">
        <SheetTitle>{viewer.title}</SheetTitle>
        {viewer.ficha ? (
          <SheetDescription>{viewer.ficha.record.tipo === "gasto" ? "Gasto" : viewer.ficha.record.tipo === "ingreso" ? "Ingreso" : "Bien"} · libro de {viewer.ficha.ejercicio}</SheetDescription>
        ) : viewer.description && <SheetDescription className="font-mono break-all">{viewer.description}</SheetDescription>}
        {tabs.length > 1 && (
          <TabsList className="mt-2 w-full flex-wrap justify-start group-data-horizontal/tabs:h-auto">
            {tabs.map((item) => <TabsTrigger key={item.id} value={item.id} className="h-auto min-h-8 flex-none whitespace-normal">{item.label}</TabsTrigger>)}
          </TabsList>
        )}
      </SheetHeader>
      {viewer.review && !viewer.ficha && <ReviewBox objeto={viewer.review.objeto} clave={viewer.review.clave} />}
      {viewer.ficha && (
        <TabsContent forceMount value="ficha" className="min-h-0 overflow-y-auto data-[state=inactive]:hidden">
          <FacturaFicha
            record={viewer.ficha.record}
            ejercicio={viewer.ficha.ejercicio}
            viewer={viewer}
            abrirDocumento={() => setTab(`archivo-${viewer.files.findIndex((file) => file.label === "Factura")}`)}
          />
        </TabsContent>
      )}
      {viewer.data !== undefined && (
        <TabsContent value="datos" className="min-h-0 overflow-y-auto p-4"><JsonView value={viewer.data} /></TabsContent>
      )}
      {viewer.files.map((file, index) => (
        <TabsContent key={file.ruta} value={`archivo-${index}`} className="flex min-h-0 flex-col gap-2 overflow-y-auto p-4">
          <div className="flex items-center gap-2">
            <span className="truncate font-mono text-xs text-muted-foreground">{file.ruta}</span>
            <Button variant="ghost" size="sm" className="ml-auto" asChild>
              <a href={fileUrl(file.ruta)} target="_blank" rel="noreferrer"><ExternalLink /> Abrir</a>
            </Button>
          </div>
          {esOriginal(file.ruta) && <InterpretacionDocumento ruta={file.ruta} />}
          <FileView ruta={file.ruta} />
        </TabsContent>
      ))}
      {viewer.ficha && viewer.review && (
        <TabsContent value="revision" className="min-h-0 overflow-y-auto">
          <ReviewBox objeto={viewer.review.objeto} clave={viewer.review.clave} />
        </TabsContent>
      )}
    </Tabs>
  )
}

export function ViewerSheet() {
  const { viewer, close, location, fijarElemento } = useArchive()
  const cerrar = () => {
    if (location.page === "libro" && location.section === "lroe" && location.elemento === viewer?.review?.clave) fijarElemento(null)
    close()
  }

  return (
    <Sheet open={viewer !== null} onOpenChange={(open) => !open && cerrar()}>
      <SheetContent className="gap-0 data-[side=right]:w-full data-[side=right]:sm:max-w-5xl">
        {viewer && <Contenido key={viewer.ficha ? `${viewer.ficha.ejercicio}|${viewer.ficha.record.id}` : viewer.title + viewer.description} viewer={viewer} />}
      </SheetContent>
    </Sheet>
  )
}
