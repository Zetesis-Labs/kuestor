import { useState, type ReactNode } from "react"

import { useArchive } from "@/components/archive"
import { DocumentosArchivadosPeriodo } from "@/components/documentos-periodo"
import { ExpedienteDeclaracion } from "@/components/expediente-declaracion"
import { ExpedienteFicha } from "@/components/expediente-ficha"
import { HistorialImpuesto } from "@/components/historial-impuesto"
import { Modelo349View } from "@/components/modelo349-view"
import { CalculoPeriodoIVA } from "@/components/vat-view"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { etiquetaEstado, type Expediente } from "@/lib/expedientes"
import type { IdentidadExpediente } from "@/lib/declaraciones"
import { tituloFichaImpuesto } from "@/lib/ficha-impuesto"
import { formatDate } from "@/lib/text"

type Apartado = "resumen" | "calculo" | "presentado" | "historial"

const APARTADOS: { clave: Apartado; etiqueta: string }[] = [
  { clave: "resumen", etiqueta: "Resumen" },
  { clave: "calculo", etiqueta: "Cálculo" },
  { clave: "presentado", etiqueta: "Lo presentado" },
  { clave: "historial", etiqueta: "Historial" },
]

export function FichaImpuestoPeriodo({
  clave,
  expediente,
  revision = 0,
  decision,
  onCambio,
}: {
  clave: IdentidadExpediente
  expediente?: Expediente
  revision?: number
  decision?: ReactNode
  onCambio?: () => void
}) {
  const { index } = useArchive()
  const year = index.ejercicios.find(
    (item) => item.ejercicio === clave.ejercicio
  )
  const modeloConPreparacion = ["303", "390", "349"].includes(clave.modelo)
  const [apartado, setApartado] = useState<Apartado>("resumen")
  const [visitados, setVisitados] = useState<Set<Apartado>>(
    () => new Set(["resumen"])
  )

  const cambiar = (valor: string) => {
    const siguiente = valor as Apartado
    setApartado(siguiente)
    setVisitados((actual) => new Set(actual).add(siguiente))
  }

  return (
    <section
      className="min-w-0 space-y-4 rounded-xl border bg-card p-4 sm:p-6"
      aria-label="Ficha del impuesto y período"
    >
      <div className="space-y-2">
        <p className="text-xs font-medium tracking-widest text-muted-foreground uppercase">
          Ficha del impuesto y período
        </p>
        <h2 className="text-xl font-semibold tracking-tight sm:text-2xl">
          {tituloFichaImpuesto(clave)}
        </h2>
        {expediente ? (
          <div className="flex flex-wrap items-center gap-2 text-sm">
            <Badge variant="outline">{etiquetaEstado(expediente.estado)}</Badge>
            <span className="text-muted-foreground">
              Plazo hasta el {formatDate(expediente.plazo_fin)}
            </span>
            <span>{expediente.siguiente}</span>
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">
            Este período no figura en la agenda. La preparación y sus hechos
            conservados pueden consultarse aquí.
          </p>
        )}
      </div>
      <Tabs value={apartado} onValueChange={cambiar}>
        <TabsList
          aria-label="Apartados del impuesto"
          className="grid h-auto w-full grid-cols-2 gap-1 group-data-horizontal/tabs:h-auto sm:grid-cols-4"
        >
          {APARTADOS.map((item) => (
            <TabsTrigger
              key={item.clave}
              value={item.clave}
              className="h-auto min-h-8 whitespace-normal"
            >
              {item.etiqueta}
            </TabsTrigger>
          ))}
        </TabsList>
        {visitados.has("resumen") && (
          <TabsContent
            value="resumen"
            forceMount
            hidden={apartado !== "resumen"}
            aria-hidden={apartado !== "resumen"}
          >
            {expediente ? (
              clave.modelo === "349" ? (
                <div className="space-y-3 rounded-lg border p-4 text-sm">
                  <p>
                    El 349 es informativo. Su total de operaciones se consulta
                    en Cálculo; no es un resultado a ingresar ni a devolver.
                  </p>
                  <p>
                    Estado: <strong>{etiquetaEstado(expediente.estado)}</strong>
                    {expediente.siguiente && ` · ${expediente.siguiente}`}
                  </p>
                  <p className="text-muted-foreground">
                    Presentación:{" "}
                    {expediente.registro || "sin registro documentado"}
                  </p>
                  {decision}
                </div>
              ) : (
                <ExpedienteFicha
                  e={expediente}
                  decision={decision}
                  onCambio={onCambio}
                  mostrarPreparacion={false}
                  onCalculo={() => cambiar("calculo")}
                />
              )
            ) : (
              <p className="rounded-lg border p-4 text-sm text-muted-foreground">
                No consta una situación de agenda para este período. Consulta
                Cálculo y Lo presentado para ver los datos disponibles.
              </p>
            )}
          </TabsContent>
        )}
        {visitados.has("calculo") && (
          <TabsContent
            value="calculo"
            forceMount
            hidden={apartado !== "calculo"}
            aria-hidden={apartado !== "calculo"}
          >
            {clave.modelo === "349" ? (
              year ? (
                <Modelo349View year={year} modoFicha />
              ) : (
                <p className="text-sm text-muted-foreground">
                  El ejercicio no figura en este archivo.
                </p>
              )
            ) : modeloConPreparacion ? (
              <CalculoPeriodoIVA clave={clave} />
            ) : (
              <p className="rounded-lg border p-4 text-sm text-muted-foreground">
                El cálculo de este modelo no está disponible en esta ficha.
              </p>
            )}
          </TabsContent>
        )}
        {visitados.has("presentado") && (
          <TabsContent
            value="presentado"
            forceMount
            hidden={apartado !== "presentado"}
            aria-hidden={apartado !== "presentado"}
          >
            <p className="mb-3 text-sm text-muted-foreground">
              Las cifras y documentos de cada versión preparada quedan
              conservados. El cálculo actual se consulta por separado.
            </p>
            {expediente &&
              (expediente.declaracion ||
                expediente.justificante ||
                expediente.registro) && (
                <div className="mb-4 space-y-2">
                  <h3 className="font-medium">
                    Documentos y cifras del expediente
                  </h3>
                  <p className="text-xs text-muted-foreground">
                    Estos datos proceden del archivo del expediente. No se
                    atribuyen a una versión preparada.
                  </p>
                  <ExpedienteFicha
                    e={expediente}
                    decision={null}
                    mostrarPreparacion={false}
                    soloDocumentos
                  />
                </div>
              )}
            <DocumentosArchivadosPeriodo
              clave={clave}
              excluirIds={
                expediente
                  ? [expediente.declaracion, expediente.justificante]
                  : []
              }
            />
            {modeloConPreparacion ? (
              <ExpedienteDeclaracion
                clave={clave}
                onCambio={onCambio}
                plegarCalculo
              />
            ) : (
              <p className="text-sm text-muted-foreground">
                La preparación por versiones no está disponible para este
                modelo.
              </p>
            )}
          </TabsContent>
        )}
        {visitados.has("historial") && (
          <TabsContent
            value="historial"
            forceMount
            hidden={apartado !== "historial"}
            aria-hidden={apartado !== "historial"}
          >
            {modeloConPreparacion ? (
              <HistorialImpuesto clave={clave} revision={revision} />
            ) : (
              <p className="text-sm text-muted-foreground">
                El historial de preparación por versiones no está disponible
                para este modelo.
              </p>
            )}
          </TabsContent>
        )}
      </Tabs>
    </section>
  )
}
