import { Fragment, useState } from "react"
import { ArrowRight, ChevronDown, Search } from "lucide-react"

import { useArchive } from "@/components/archive"
import { Detalle } from "@/components/detalle"
import { RevisionSencilla } from "@/components/revision-sencilla"
import { SeverityBadge } from "@/components/warnings"
import { Termino } from "@/components/termino"
import { useDetalle } from "@/hooks/use-detalle"
import { CLASE_ENFOCADO, useEnfoque } from "@/hooks/use-enfoque"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useLoad } from "@/hooks/use-json"
import { fetchJson, postJson } from "@/lib/api"
import { agruparPorAsunto } from "@/lib/asuntos"
import { CODE_LABELS } from "@/lib/models"
import {
  agruparPorPeriodo,
  OBJECT_FILTERS,
  TREATMENT_HELP,
  TREATMENT_LABELS,
  claveDeElemento,
  codigosDeCola,
  countByTreatment,
  filterQueue,
  filtrarCola,
  isOpen,
  targetOf,
  treatmentOf,
  type QueueFilter,
  type TratamientoEnBloque,
  type QueueItem,
  type TreatmentState,
  type TreatmentView,
  type WorkQueue,
} from "@/lib/queue"
import { formatDate } from "@/lib/text"

const TREATMENT_VARIANTS: Record<
  TreatmentView,
  "default" | "secondary" | "destructive" | "outline"
> = {
  sin_tratar: "outline",
  corregir: "default",
  pendiente: "outline",
  aceptada: "secondary",
  desfasada: "outline",
}

const STATES: TreatmentState[] = ["corregir", "pendiente", "aceptada"]

export function QueueView() {
  const { index, location } = useArchive()
  const { data, error } = useLoad(
    () => fetchJson<WorkQueue>("cola"),
    `cola|${index.importaciones.ultima}`
  )
  const [overrides, setOverrides] = useState<Map<string, QueueItem>>(
    () => new Map()
  )
  const [filter, setFilterState] = useState<QueueFilter>({
    treatment: location.elemento ? "todos" : "abiertas",
    objeto: "todos",
    year: "todos",
    query: "",
  })
  const [code, setCode] = useState("todos")
  const [selected, setSelected] = useState<Set<string>>(() => new Set())
  const [blockState, setBlockState] = useState<TreatmentState>("aceptada")
  const [blockNote, setBlockNote] = useState("")
  const [blockSaving, setBlockSaving] = useState(false)
  const [blockFailure, setBlockFailure] = useState<string | null>(null)
  const [blockResult, setBlockResult] = useState<TratamientoEnBloque | null>(
    null
  )
  const [plegados, setPlegados] = useState<Set<string>>(() => new Set())
  const [asuntosAbiertos, setAsuntosAbiertos] = useState<Set<string>>(
    () => new Set()
  )
  const [completa, setCompleta] = useDetalle("revisiones-completa")

  const clearSelection = () => {
    setSelected(new Set())
    setBlockFailure(null)
    setBlockResult(null)
  }
  const setFilter = (update: (current: QueueFilter) => QueueFilter) => {
    setFilterState(update)
    clearSelection()
  }
  const changeCode = (value: string) => {
    setCode(value)
    clearSelection()
  }

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>No se ha podido componer la cola</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }
  if (!data) return <Skeleton className="h-96 w-full" />

  const items = data.elementos.map(
    (item) => overrides.get(claveDeElemento(item)) ?? item
  )
  const onTreated = (item: QueueItem) =>
    setOverrides((current) => new Map(current).set(claveDeElemento(item), item))

  if (!completa && !location.elemento) {
    return (
      <RevisionSencilla
        items={items}
        cubiertos={data.resumen.cubiertos_por_cierre ?? 0}
        onTreated={onTreated}
        onCompleta={() => setCompleta(true)}
      />
    )
  }
  const counts = countByTreatment(items)
  const codes = codigosDeCola(items)
  const byFilter = filterQueue(items, filter)
  const visible =
    code === "todos" ? byFilter : filtrarCola(byFilter, { codigo: code })
  const asuntosVisibles = agruparPorAsunto(visible)
  const casillasVisibles = visible.filter(
    (item) => item.objeto === "aviso" && item.casilla
  ).length
  const filtrosEstado: {
    valor: QueueFilter["treatment"]
    etiqueta: string
    cuenta: number
  }[] = [
    {
      valor: "abiertas",
      etiqueta: "Abiertas",
      cuenta: items.filter(isOpen).length,
    },
    { valor: "todos", etiqueta: "Todas", cuenta: items.length },
    ...(
      [
        "sin_tratar",
        "corregir",
        "pendiente",
        "desfasada",
        "aceptada",
      ] as TreatmentView[]
    ).map((state) => ({
      valor: state,
      etiqueta: TREATMENT_LABELS[state],
      cuenta: counts[state],
    })),
  ]
  const visibleSelected = visible.filter((item) =>
    selected.has(claveDeElemento(item))
  )
  const allSelected =
    visible.length > 0 && visibleSelected.length === visible.length
  const grupos = agruparPorPeriodo(visible)
  const plegar = (clave: string) =>
    setPlegados((actual) => {
      const siguiente = new Set(actual)
      if (!siguiente.delete(clave)) siguiente.add(clave)
      return siguiente
    })
  const toggleGrupo = (elementos: QueueItem[]) =>
    setSelected((current) => {
      const next = new Set(current)
      const claves = elementos.map(claveDeElemento)
      const todos = claves.every((c) => next.has(c))
      for (const c of claves) {
        if (todos) next.delete(c)
        else next.add(c)
      }
      return next
    })
  const years = [...new Set(items.map((item) => item.ejercicio))].sort(
    (a, b) => b - a
  )

  const toggle = (item: QueueItem) =>
    setSelected((current) => {
      const next = new Set(current)
      const key = claveDeElemento(item)
      if (!next.delete(key)) next.add(key)
      return next
    })

  const toggleAll = () =>
    setSelected(allSelected ? new Set() : new Set(visible.map(claveDeElemento)))

  const saveBlock = async () => {
    setBlockSaving(true)
    setBlockFailure(null)
    setBlockResult(null)
    try {
      const result = await postJson<TratamientoEnBloque>("tratar-bloque", {
        elementos: visibleSelected.map((item) => ({
          objeto: item.objeto,
          clave: item.clave,
        })),
        estado: blockState,
        nota: blockNote,
      })
      setOverrides((current) => {
        const next = new Map(current)
        for (const item of result.elementos)
          next.set(claveDeElemento(item), item)
        return next
      })
      setSelected(new Set())
      setBlockNote("")
      setBlockResult(result)
    } catch (error) {
      setBlockFailure(
        `No se han podido marcar los elementos: ${error instanceof Error ? error.message : String(error)}`
      )
    } finally {
      setBlockSaving(false)
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <Button
        variant="ghost"
        size="sm"
        className="-ml-2 w-fit"
        onClick={() => setCompleta(false)}
      >
        Volver a lo pendiente
      </Button>
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 rounded-lg border bg-card px-4 py-3">
        <p className="text-lg font-semibold tabular-nums">
          {asuntosVisibles.length}{" "}
          {asuntosVisibles.length === 1 ? "asunto" : "asuntos"}
        </p>
        <p className="text-sm text-muted-foreground">
          {visible.length} elementos · {casillasVisibles} comprobaciones de
          casillas · {filter.year === "todos" ? "Todos los años" : filter.year}
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <ToggleGroup
          type="single"
          variant="outline"
          className="w-full flex-wrap justify-start"
          value={filter.treatment}
          aria-label="Estado de las revisiones"
          onValueChange={(value) =>
            value &&
            setFilter((current) => ({
              ...current,
              treatment: value as QueueFilter["treatment"],
            }))
          }
        >
          {filtrosEstado.map((opcion) => (
            <ToggleGroupItem key={opcion.valor} value={opcion.valor}>
              {opcion.etiqueta} ({opcion.cuenta})
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <ToggleGroup
          type="single"
          variant="outline"
          className="w-full flex-wrap justify-start"
          value={filter.objeto}
          aria-label="Tipo de revisión"
          onValueChange={(value) =>
            value &&
            setFilter((current) => ({
              ...current,
              objeto: value as QueueFilter["objeto"],
            }))
          }
        >
          <ToggleGroupItem value="todos">Todo</ToggleGroupItem>
          {OBJECT_FILTERS.map((option) => (
            <ToggleGroupItem key={option.value} value={option.value}>
              {option.label}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <ToggleGroup
          type="single"
          variant="outline"
          className="w-full flex-wrap justify-start"
          value={String(filter.year)}
          aria-label="Ejercicio de las revisiones"
          onValueChange={(value) =>
            value &&
            setFilter((current) => ({
              ...current,
              year: value === "todos" ? "todos" : Number(value),
            }))
          }
        >
          <ToggleGroupItem value="todos">Todos los años</ToggleGroupItem>
          {years.map((year) => (
            <ToggleGroupItem key={year} value={String(year)}>
              {year}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <Select value={code} onValueChange={changeCode}>
          <SelectTrigger className="w-64" aria-label="Filtrar por código">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="todos">Todos los códigos</SelectItem>
            {codes.map((entry) => (
              <SelectItem key={entry.codigo} value={entry.codigo}>
                {entry.codigo} ({entry.recuento})
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="relative w-full max-w-xs">
          <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            aria-label="Buscar revisiones"
            value={filter.query}
            onChange={(event) =>
              setFilter((current) => ({
                ...current,
                query: event.target.value,
              }))
            }
            placeholder="Número, contraparte, casilla o nota"
            className="pl-8"
          />
        </div>
      </div>

      {visibleSelected.length > 0 && (
        <form
          className="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/40 px-4 py-3"
          onSubmit={(event) => {
            event.preventDefault()
            void saveBlock()
          }}
        >
          <div className="flex flex-wrap gap-1">
            {STATES.map((candidate) => (
              <Button
                key={candidate}
                type="button"
                size="sm"
                variant={blockState === candidate ? "default" : "outline"}
                title={TREATMENT_HELP[candidate]}
                onClick={() => setBlockState(candidate)}
              >
                {TREATMENT_LABELS[candidate]}
              </Button>
            ))}
          </div>
          <Input
            value={blockNote}
            onChange={(event) => setBlockNote(event.target.value)}
            placeholder="Nota (opcional)"
            className="max-w-md flex-1"
            maxLength={2000}
          />
          <Button type="submit" size="sm" disabled={blockSaving}>
            {blockSaving
              ? "Guardando…"
              : `Marcar ${visibleSelected.length} seleccionados`}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="ghost"
            onClick={clearSelection}
          >
            Vaciar selección
          </Button>
        </form>
      )}
      {blockFailure && (
        <p className="text-sm text-destructive">{blockFailure}</p>
      )}
      {blockResult && (
        <p className="text-sm text-muted-foreground">
          {blockResult.tratados} tratados
          {blockResult.omitidos.length > 0 &&
            ` · ${blockResult.omitidos.length} no estaban ya en la cola`}
        </p>
      )}

      <p className="text-xs text-muted-foreground">
        Marcar una revisión no iguala los importes. Cada diferencia conserva su
        detalle y tratamiento.
      </p>

      <Card className="py-0">
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-8 pl-4">
                  <input
                    type="checkbox"
                    checked={allSelected}
                    ref={(element) => {
                      if (element)
                        element.indeterminate =
                          visibleSelected.length > 0 && !allSelected
                    }}
                    disabled={visible.length === 0}
                    onChange={toggleAll}
                    aria-label={`Seleccionar los ${visible.length} visibles`}
                    title={`Seleccionar los ${visible.length} visibles`}
                  />
                </TableHead>
                <TableHead>Gravedad</TableHead>
                <TableHead>Qué</TableHead>
                <TableHead>
                  <Termino clave="tratamiento">Tratamiento</Termino>
                </TableHead>
                <TableHead className="pr-4 text-right">Marcar</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {grupos.map((grupo) => {
                const plegado = plegados.has(grupo.clave)
                const marcados = grupo.elementos.filter((item) =>
                  selected.has(claveDeElemento(item))
                ).length
                const sinTratar = grupo.elementos.filter(
                  (item) => treatmentOf(item) === "sin_tratar"
                ).length
                const asuntos = agruparPorAsunto(grupo.elementos)
                return (
                  <Fragment key={grupo.clave}>
                    <TableRow className="bg-muted/40 hover:bg-muted/40">
                      <TableCell className="pl-4">
                        <input
                          type="checkbox"
                          checked={marcados === grupo.elementos.length}
                          ref={(element) => {
                            if (element)
                              element.indeterminate =
                                marcados > 0 &&
                                marcados < grupo.elementos.length
                          }}
                          onChange={() => toggleGrupo(grupo.elementos)}
                          aria-label={`Seleccionar los ${grupo.elementos.length} de ${grupo.etiqueta}`}
                        />
                      </TableCell>
                      <TableCell colSpan={4} className="pr-4">
                        <button
                          type="button"
                          className="flex w-full items-center gap-2 text-left text-sm"
                          onClick={() => plegar(grupo.clave)}
                        >
                          <ChevronDown
                            className={`size-4 text-muted-foreground ${plegado ? "-rotate-90" : ""}`}
                          />
                          <span className="font-medium">{grupo.etiqueta}</span>
                          <span className="text-muted-foreground">
                            {asuntos.length}{" "}
                            {asuntos.length === 1 ? "asunto" : "asuntos"}
                            {` · ${grupo.elementos.length} elementos`}
                            {sinTratar > 0 && ` · ${sinTratar} sin tratar`}
                            {marcados > 0 && ` · ${marcados} seleccionados`}
                          </span>
                        </button>
                      </TableCell>
                    </TableRow>
                    {!plegado &&
                      asuntos.map((asunto) => {
                        if (asunto.elementos.length === 1) {
                          const item = asunto.elementos[0]
                          return (
                            <QueueRow
                              key={asunto.clave}
                              item={item}
                              enfocado={
                                location.elemento === claveDeElemento(item)
                              }
                              selected={selected.has(claveDeElemento(item))}
                              onToggle={toggle}
                              onTreated={onTreated}
                            />
                          )
                        }
                        const primero = asunto.elementos[0]
                        const enfocado = asunto.elementos.some(
                          (item) => location.elemento === claveDeElemento(item)
                        )
                        const etiquetaPeriodo =
                          primero.periodo === "390"
                            ? `anual ${primero.ejercicio}`
                            : `${primero.periodo} ${primero.ejercicio}`
                        const asuntoTitulo =
                          asunto.impacto === "desglose"
                            ? "Desglose de compras y gastos"
                            : asunto.impacto === "sin_determinar"
                              ? "Faltan importes para comparar"
                              : asunto.impacto === "liquidacion"
                                ? "Diferencias en el cálculo"
                                : (CODE_LABELS[primero.estado] ??
                                  primero.estado)
                        const familia =
                          asunto.grupoComparacion === "inversion"
                            ? "bienes de inversión"
                            : asunto.grupoComparacion
                        return (
                          <TableRow key={asunto.clave}>
                            <TableCell
                              colSpan={5}
                              className="p-0 whitespace-normal"
                            >
                              <details
                                open={
                                  enfocado || asuntosAbiertos.has(asunto.clave)
                                }
                                onToggle={(event) => {
                                  const abierto = event.currentTarget.open
                                  setAsuntosAbiertos((actual) => {
                                    const siguiente = new Set(actual)
                                    if (abierto) siguiente.add(asunto.clave)
                                    else siguiente.delete(asunto.clave)
                                    return siguiente
                                  })
                                }}
                              >
                                <summary className="flex max-w-[calc(100vw-3rem)] cursor-pointer flex-wrap items-center gap-2 px-4 py-3 text-sm marker:text-muted-foreground sm:max-w-none">
                                  <SeverityBadge severity={asunto.gravedad} />
                                  <span className="font-medium">
                                    Revisar {familia} del {primero.modelo} ·{" "}
                                    {etiquetaPeriodo} · {asuntoTitulo}
                                  </span>
                                  <span className="text-muted-foreground">
                                    {asunto.elementos.length}{" "}
                                    {asunto.impacto === "sin_determinar"
                                      ? "comprobaciones sin importe"
                                      : "comprobaciones de casillas"}
                                    {asunto.abiertos > 0 &&
                                      ` · ${asunto.abiertos} por revisar`}
                                  </span>
                                  <span className="w-full text-xs text-muted-foreground">
                                    Comparten familia del modelo; cada casilla
                                    conserva su motivo y tratamiento.
                                  </span>
                                </summary>
                                <Table>
                                  <TableBody>
                                    {asunto.elementos.map((item) => (
                                      <QueueRow
                                        key={claveDeElemento(item)}
                                        item={item}
                                        enfocado={
                                          location.elemento ===
                                          claveDeElemento(item)
                                        }
                                        selected={selected.has(
                                          claveDeElemento(item)
                                        )}
                                        onToggle={toggle}
                                        onTreated={onTreated}
                                      />
                                    ))}
                                  </TableBody>
                                </Table>
                              </details>
                            </TableCell>
                          </TableRow>
                        )
                      })}
                  </Fragment>
                )
              })}
              {visible.length === 0 && (
                <TableRow>
                  <TableCell
                    colSpan={5}
                    className="py-8 text-center text-muted-foreground"
                  >
                    Nada en la cola con estos filtros.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
      <Detalle clave="revisiones-criterio" titulo="Cómo funciona la revisión">
        <div className="flex flex-col gap-2">
          {data.resueltas.length > 0 && (
            <p className="text-xs text-muted-foreground">
              {data.resueltas.length} tratamientos de elementos que ya no están
              en la cola se conservan en asistencia/tratamientos.json.
            </p>
          )}
          <p className="text-xs text-muted-foreground">{data.criterio}</p>
        </div>
      </Detalle>
    </div>
  )
}

function QueueRow({
  item,
  enfocado,
  selected,
  onToggle,
  onTreated,
}: {
  item: QueueItem
  enfocado: boolean
  selected: boolean
  onToggle: (item: QueueItem) => void
  onTreated: (item: QueueItem) => void
}) {
  const { ir, openPath } = useArchive()
  const [editing, setEditing] = useState<TreatmentState | null>(null)
  const [note, setNote] = useState(item.tratamiento?.nota ?? "")
  const [saving, setSaving] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  const state = treatmentOf(item)
  const enfoque = useEnfoque(enfocado)

  const go = () => {
    const target = targetOf(item)
    if (!target) {
      openPath(item.clave)
      return
    }
    ir({
      ejercicio: target.year,
      pagina: target.page,
      seccion: target.section,
      elemento: target.elemento,
    })
  }

  const save = async () => {
    if (!editing) return
    setSaving(true)
    setFailure(null)
    try {
      const updated = await postJson<QueueItem>("tratar", {
        objeto: item.objeto,
        clave: item.clave,
        estado: editing,
        nota: note,
      })
      onTreated(updated)
      setEditing(null)
    } catch (error) {
      setFailure(error instanceof Error ? error.message : String(error))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Fragment>
      <TableRow
        ref={enfoque}
        data-state={selected ? "selected" : undefined}
        className={enfocado ? CLASE_ENFOCADO : undefined}
      >
        <TableCell className="pl-4 align-top">
          <input
            type="checkbox"
            checked={selected}
            onChange={() => onToggle(item)}
            aria-label={`Seleccionar ${item.titulo}`}
          />
        </TableCell>
        <TableCell className="align-top">
          <SeverityBadge severity={item.gravedad} />
        </TableCell>
        <TableCell className="max-w-md align-top whitespace-normal">
          <div className="flex flex-col gap-0.5">
            <span className="font-medium">
              {item.titulo}
              <span className="ml-2 font-mono text-xs text-muted-foreground">
                {item.objeto === "aviso"
                  ? item.casilla
                    ? `casilla ${item.casilla}`
                    : item.periodo
                  : item.objeto === "presentacion"
                    ? formatDate(item.fecha)
                    : `${item.ejercicio} · ${formatDate(item.fecha)}`}
              </span>
            </span>
            <span className="text-sm text-muted-foreground">
              {item.detalle}
            </span>
            <Button
              variant="link"
              size="sm"
              className="h-auto w-fit px-0 text-xs"
              onClick={go}
            >
              {item.objeto === "aviso"
                ? "Ver el modelo casilla a casilla"
                : item.objeto === "factura"
                  ? "Abrir la factura"
                  : item.objeto === "presentacion"
                    ? "Ver el expediente"
                    : "Ver en el libro del LROE"}{" "}
              <ArrowRight />
            </Button>
          </div>
        </TableCell>
        <TableCell className="max-w-sm align-top whitespace-normal">
          <div className="flex flex-col gap-1">
            <Badge variant={TREATMENT_VARIANTS[state]}>
              {TREATMENT_LABELS[state]}
            </Badge>
            {item.tratamiento && (
              <span className="text-xs text-muted-foreground">
                {item.desfasado
                  ? `Era «${TREATMENT_LABELS[item.tratamiento.estado]}» el ${formatDate(item.tratamiento.actualizado_el)}; el elemento ha cambiado desde entonces.`
                  : `Desde el ${formatDate(item.tratamiento.actualizado_el)}`}
                {item.tratamiento.nota && (
                  <span className="block">{item.tratamiento.nota}</span>
                )}
              </span>
            )}
          </div>
        </TableCell>
        <TableCell className="pr-4 text-right align-top">
          <div className="flex flex-wrap justify-end gap-1">
            {STATES.map((candidate) => (
              <Button
                key={candidate}
                size="sm"
                variant={
                  editing === candidate
                    ? "default"
                    : item.tratamiento?.estado === candidate && !item.desfasado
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
        </TableCell>
      </TableRow>
      {editing && (
        <TableRow className="bg-muted/40 hover:bg-muted/40">
          <TableCell colSpan={5} className="px-4 py-3">
            <form
              className="flex flex-wrap items-center gap-2"
              onSubmit={(event) => {
                event.preventDefault()
                void save()
              }}
            >
              <span className="text-sm">
                Marcar como <strong>{TREATMENT_LABELS[editing]}</strong>
                <span className="text-muted-foreground">
                  {" "}
                  · {TREATMENT_HELP[editing]}
                </span>
              </span>
              <Input
                value={note}
                onChange={(event) => setNote(event.target.value)}
                placeholder="Nota (opcional)"
                className="max-w-md flex-1"
                maxLength={2000}
              />
              <Button type="submit" size="sm" disabled={saving}>
                {saving ? "Guardando…" : "Guardar"}
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={() => setEditing(null)}
              >
                Cancelar
              </Button>
              {failure && (
                <span className="text-sm text-destructive">{failure}</span>
              )}
            </form>
          </TableCell>
        </TableRow>
      )}
    </Fragment>
  )
}
