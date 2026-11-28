import { ChevronDown } from "lucide-react"
import { useState } from "react"

import { useArchive } from "@/components/archive"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { fetchJson } from "@/lib/api"
import {
  agruparVencimientos,
  destino349,
  etiquetaEstado,
  etiquetaPeriodo,
  textoPlazo,
  type Calendario,
  type Vencimiento,
} from "@/lib/calendario"

const PROXIMAS_VISIBLES = 4

const TONO_PLAZO = "border-amber-500/50 text-amber-700 dark:text-amber-400"

export function CalendarioView() {
  const { data, error } = useLoad(
    () => fetchJson<Calendario>("calendario"),
    "calendario"
  )

  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold">Vencimientos</h2>
      <p className="text-xs text-muted-foreground">
        Los plazos y días inhábiles aportados por el titular conservan su
        fuente; Kuestor no comprueba automáticamente su publicación oficial.
      </p>
      {error ? (
        <Alert variant="destructive">
          <AlertTitle>No se ha podido cargar el calendario</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : !data ? (
        <Skeleton className="h-24 w-full" />
      ) : (
        <Vencimientos calendario={data} />
      )}
    </section>
  )
}

function Vencimientos({ calendario }: { calendario: Calendario }) {
  const [verPresentadas, setVerPresentadas] = useState(false)
  const grupos = agruparVencimientos(calendario)
  const proximas = grupos.proximas.slice(0, PROXIMAS_VISIBLES)
  const sinNada =
    grupos.vencidas.length +
      grupos.enPlazo.length +
      proximas.length +
      grupos.presentadas.length ===
    0

  return (
    <div className="flex flex-col gap-3">
      {calendario.avisos.length > 0 && (
        <Alert>
          <AlertDescription>
            {calendario.avisos.map((aviso) => (
              <span key={aviso} className="block">
                {aviso}
              </span>
            ))}
          </AlertDescription>
        </Alert>
      )}
      {sinNada && calendario.avisos.length === 0 && (
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>No hay vencimientos en el calendario.</span>
          <EnlaceConfiguracion />
        </div>
      )}
      {sinNada && calendario.avisos.length > 0 && <EnlaceConfiguracion />}
      {grupos.vencidas.length > 0 && (
        <Alert variant="destructive">
          <AlertTitle>
            {grupos.vencidas.length === 1
              ? "1 vencimiento vencido sin presentar"
              : `${grupos.vencidas.length} vencimientos vencidos sin presentar`}
          </AlertTitle>
          <AlertDescription>
            <ul className="mt-1 flex flex-col gap-1">
              {grupos.vencidas.map((v) => (
                <Fila key={clave(v)} v={v} />
              ))}
            </ul>
          </AlertDescription>
        </Alert>
      )}
      {grupos.enPlazo.length > 0 && (
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {grupos.enPlazo.map((v) => (
            <Card
              key={clave(v)}
              size="sm"
              className="border border-amber-500/50 bg-amber-500/5"
            >
              <CardHeader>
                <div className="flex items-center justify-between gap-2">
                  <CardTitle className="text-base">
                    <TituloVencimiento v={v} />
                  </CardTitle>
                  <Badge variant="outline" className={TONO_PLAZO}>
                    {etiquetaEstado(v.estado)}
                  </Badge>
                </div>
                <p className="text-sm text-muted-foreground">{v.nombre}</p>
                <p className="text-sm font-medium text-amber-700 dark:text-amber-400">
                  {textoPlazo(v)}
                </p>
                {v.plazo_fuente && (
                  <p className="break-all text-xs text-muted-foreground">
                    Fuente del plazo: {v.plazo_fuente}
                  </p>
                )}
                {v.calendario_fuente && (
                  <p className="break-all text-xs text-muted-foreground">
                    Fuente de días inhábiles: {v.calendario_fuente}
                  </p>
                )}
                {v.notas?.map((nota) => (
                  <p key={nota} className="text-xs text-muted-foreground">
                    {nota}
                  </p>
                ))}
              </CardHeader>
            </Card>
          ))}
        </div>
      )}
      {proximas.length > 0 && (
        <Card size="sm">
          <CardContent>
            <p className="mb-2 text-sm font-medium">Próximos</p>
            <ul className="flex flex-col gap-1">
              {proximas.map((v) => (
                <Fila key={clave(v)} v={v} />
              ))}
            </ul>
          </CardContent>
        </Card>
      )}
      {grupos.presentadas.length > 0 && (
        <Collapsible open={verPresentadas} onOpenChange={setVerPresentadas}>
          <CollapsibleTrigger asChild>
            <Button variant="ghost" size="sm">
              Presentadas ({grupos.presentadas.length})
              <ChevronDown
                className={verPresentadas ? "rotate-180" : undefined}
              />
            </Button>
          </CollapsibleTrigger>
          <CollapsibleContent>
            <Card size="sm" className="mt-2">
              <CardContent>
                <ul className="flex flex-col gap-1">
                  {grupos.presentadas.map((v) => (
                    <Fila key={clave(v)} v={v} />
                  ))}
                </ul>
              </CardContent>
            </Card>
          </CollapsibleContent>
        </Collapsible>
      )}
    </div>
  )
}

function EnlaceConfiguracion() {
  const { navigate } = useArchive()
  return (
    <Button
      variant="link"
      size="sm"
      className="h-auto px-0"
      onClick={() => navigate("declaraciones", "situacion", "perfil")}
    >
      Revisar perfil, obligaciones y calendarios
    </Button>
  )
}

function clave(v: Vencimiento) {
  return `${v.modelo}|${v.ejercicio}|${v.periodo}|${v.bimestre_truncado ?? false}`
}

function TituloVencimiento({ v }: { v: Vencimiento }) {
  const { ir } = useArchive()
  const destino = destino349(v)
  const titulo = `${v.modelo} · ${etiquetaPeriodo(v)}`
  return destino ? (
    <button
      type="button"
      className="text-left underline-offset-2 hover:underline focus-visible:underline"
      onClick={() => ir(destino)}
      aria-label={`Abrir ${titulo}`}
    >
      {titulo}
    </button>
  ) : (
    titulo
  )
}

function Fila({ v }: { v: Vencimiento }) {
  const { navigate } = useArchive()
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
      <span className="font-medium">
        <TituloVencimiento v={v} />
      </span>
      <span className="text-muted-foreground">{v.nombre}</span>
      <span className={v.estado === "vencida" ? "font-medium" : ""}>
        {v.estado === "presentada" ? etiquetaEstado(v.estado) : textoPlazo(v)}
      </span>
      {v.estado !== "presentada" && v.estado !== "vencida" && (
        <Badge variant="outline">{etiquetaEstado(v.estado)}</Badge>
      )}
      {v.registro && (
        <span className="font-mono text-xs text-muted-foreground">
          {v.registro}
        </span>
      )}
      {v.plazo_fuente && (
        <span className="break-all text-xs text-muted-foreground">
          Fuente del plazo: {v.plazo_fuente}
        </span>
      )}
      {v.calendario_fuente && (
        <span className="break-all text-xs text-muted-foreground">
          Fuente de días inhábiles: {v.calendario_fuente}
        </span>
      )}
      {v.documento && (
        <button
          type="button"
          className="font-mono text-xs underline underline-offset-2"
          onClick={() => navigate("declaraciones", "documentos")}
        >
          {v.documento}
        </button>
      )}
    </li>
  )
}
