import { ArrowRight, Search } from "lucide-react"
import { useEffect, useMemo, useState } from "react"

import { useArchive } from "@/components/archive"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { loadRecords } from "@/lib/api"
import { buscar, CLASES, type Fuentes, type Resultado } from "@/lib/buscar"
import { formatEuros } from "@/lib/importes"
import { lroeViewer } from "@/lib/lroe"
import { formatDate } from "@/lib/text"
import type { LroeRecord, TaxDocument } from "@/lib/types"
import { declarationViewer } from "@/lib/vat"

export function Buscador() {
  const [abierto, setAbierto] = useState(false)
  useEffect(() => {
    const alTeclear = (evento: KeyboardEvent) => {
      if ((evento.metaKey || evento.ctrlKey) && evento.key.toLowerCase() === "k") {
        evento.preventDefault()
        setAbierto((v) => !v)
      }
    }
    window.addEventListener("keydown", alTeclear)
    return () => window.removeEventListener("keydown", alTeclear)
  }, [])
  return (
    <>
      <Button
        variant="outline"
        size="sm"
        className="justify-start text-muted-foreground"
        onClick={() => setAbierto(true)}
      >
        <Search />
        Buscar
        <kbd className="ml-auto rounded border px-1 font-mono text-[10px]">⌘K</kbd>
      </Button>
      <Dialog open={abierto} onOpenChange={setAbierto}>
        <DialogContent>
          <DialogTitle className="sr-only">Buscar en el archivo</DialogTitle>
          <DialogDescription className="sr-only">
            Número de factura, contraparte, concepto, registro o importe
          </DialogDescription>
          {abierto && <Cuerpo cerrar={() => setAbierto(false)} />}
        </DialogContent>
      </Dialog>
    </>
  )
}

function Cuerpo({ cerrar }: { cerrar: () => void }) {
  const { index, dataSources, open, ir } = useArchive()
  const [consulta, setConsulta] = useState("")
  const { data, error } = useLoad(
    () =>
      Promise.all([
        Promise.all(
          index.ejercicios.map(async (e) => ({
            ejercicio: e.ejercicio,
            registros: await loadRecords<LroeRecord>(e.archivos.lroe),
          }))
        ),
        Promise.all([
          ...index.ejercicios.map(async (e) => ({
            ejercicio: e.ejercicio as number | null,
            registros: await loadRecords<TaxDocument>(e.archivos.documentos),
          })),
          loadRecords<TaxDocument>(index.documentos_sin_ejercicio).then(
            (registros) => ({ ejercicio: null as number | null, registros })
          ),
        ]),
      ]),
    "buscador"
  )
  const fuentes: Fuentes | null = useMemo(
    () =>
      data
        ? { lroe: data[0], documentos: data[1] }
        : null,
    [data]
  )
  const resultados = useMemo(
    () => (fuentes ? buscar(fuentes, consulta) : []),
    [fuentes, consulta]
  )

  const abrir = (r: Resultado) => {
    if (r.lroe) {
      cerrar()
      open(lroeViewer(r.lroe, dataSources, r.ejercicio))
    }
    else if (r.documento) open(declarationViewer(r.documento, dataSources, r.titulo))
    else irA(r)
  }
  const irA = (r: Resultado) => {
    ir({ ejercicio: r.ejercicio, ...r.destino })
    cerrar()
  }

  return (
    <div className="flex min-h-0 flex-col">
      <div className="relative border-b p-3">
        <Search className="pointer-events-none absolute top-1/2 left-6 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          autoFocus
          value={consulta}
          onChange={(e) => setConsulta(e.target.value)}
          placeholder="Número de factura, contraparte, concepto, registro o importe"
          className="border-0 pl-9 shadow-none focus-visible:ring-0"
          aria-label="Buscar"
        />
      </div>
      <div className="min-h-0 overflow-y-auto">
        {error ? (
          <p className="p-4 text-sm text-destructive">{error}</p>
        ) : !fuentes ? (
          <div className="flex flex-col gap-2 p-4">
            <Skeleton className="h-6 w-full" />
            <Skeleton className="h-6 w-full" />
          </div>
        ) : consulta.trim().length < 2 ? (
          <p className="p-4 text-sm text-muted-foreground">
            Busca en el LROE y en las declaraciones de todos los ejercicios. Un importe vale tal cual: 1.694,00 o 1694.
          </p>
        ) : resultados.length === 0 ? (
          <p className="p-4 text-sm text-muted-foreground">Nada coincide.</p>
        ) : (
          <ul className="divide-y">
            {resultados.map((r) => (
              <li key={`${r.clase}-${r.id}`} className="flex items-center gap-2 px-3 py-2 hover:bg-muted/40">
                <button type="button" className="flex min-w-0 flex-1 items-center gap-3 text-left" onClick={() => abrir(r)}>
                  <Badge variant="outline" className="w-20 justify-center font-normal">
                    {CLASES[r.clase]}
                  </Badge>
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-sm font-medium">{r.titulo}</span>
                    <span className="truncate text-xs text-muted-foreground">
                      {r.clase === "documento" ? r.ejercicio : formatDate(r.fecha)} · {r.detalle}
                    </span>
                  </span>
                  {r.importeCentimos !== null && (
                    <span className="font-mono text-sm tabular-nums">
                      {formatEuros(r.importeCentimos)}
                    </span>
                  )}
                </button>
                <Button variant="ghost" size="xs" title="Ir al lugar" onClick={() => irA(r)}>
                  <ArrowRight />
                </Button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
