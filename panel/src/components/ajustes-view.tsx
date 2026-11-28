import { useCallback, useEffect, useState } from "react"
import { TriangleAlert } from "lucide-react"

import { useArchive } from "@/components/archive"
import { useAcceso } from "@/components/sesion"
import { LoteLroeView } from "@/components/lote-lroe-view"
import { SinConsultaLroe } from "@/components/sin-consulta-lroe"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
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
import {
  ETIQUETA_CAMPO,
  ETIQUETA_ESTADO,
  columnas,
  fechasIniciales,
  filtrarAjustes,
  momentoDeConsulta,
  pedidoCompletoDeAjuste,
  revisarFechas,
  resumenAjustes,
  textoOpcion,
  valoresIniciales,
  type EstadoAjuste,
  type FacturaAjustable,
  type FiltroAjustes,
  type Revision,
} from "@/lib/ajustes"
import { ApiError, esSinConsultaLroe, fetchJson, postJson } from "@/lib/api"
import { obligadoActivo } from "@/lib/acceso"
import { formatEuros, toCents } from "@/lib/importes"
import { formatDate } from "@/lib/text"
import type { YearSummary } from "@/lib/types"

const NATIVE_SELECT =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"

const VARIANTE: Record<
  EstadoAjuste,
  "default" | "secondary" | "destructive" | "outline"
> = {
  pendiente: "default",
  aplicado: "secondary",
  sin_ajuste: "outline",
  no_vale: "destructive",
  sin_factura: "destructive",
}

type AnulacionPreparada = {
  semilla: { carpeta: string }
  anulacion: { carpeta: string }
}

type TrasladoPreparado = AnulacionPreparada & { alta: { carpeta: string } }

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

// AjustesView enseña las facturas recibidas del 2.1 de un ejercicio con lo que el titular decide cambiar de cada una,
// para editarlo y preparar con los ajustes pendientes el expediente que los envía.
export function AjustesView({ year }: { year: YearSummary }) {
  const { location } = useArchive()
  const [data, setData] = useState<Revision | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [sinConsulta, setSinConsulta] = useState(false)
  const [filtro, setFiltro] = useState<FiltroAjustes>("todas")
  const [abierta, setAbierta] = useState<string | null>(location.elemento)
  const recargar = useCallback(async () => {
    try {
      const revision = await fetchJson<Revision>(
        `lroe/ajustes/${year.ejercicio}`
      )
      setData(revision)
      setError(null)
      setSinConsulta(false)
      return true
    } catch (reason) {
      setError(mensaje(reason))
      setSinConsulta(esSinConsultaLroe(reason))
      return false
    }
  }, [year.ejercicio])
  useEffect(() => {
    fetchJson<Revision>(`lroe/ajustes/${year.ejercicio}`)
      .then((revision) => {
        setData(revision)
        setError(null)
        setSinConsulta(false)
      })
      .catch((reason: unknown) => {
        setError(mensaje(reason))
        setSinConsulta(esSinConsultaLroe(reason))
      })
  }, [year.ejercicio])

  if (sinConsulta && !data)
    return (
      <SinConsultaLroe
        ejercicio={year.ejercicio}
        que="Las facturas recibidas que se pueden corregir"
      />
    )
  if (error && !data)
    return (
      <Alert variant="destructive">
        <AlertTitle>
          No se pudieron leer los ajustes del {year.ejercicio}
        </AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  if (!data) return <Skeleton className="h-64 w-full" />

  const resumen = resumenAjustes(data.facturas)
  const visibles = filtrarAjustes(data.facturas, filtro)
  const factura = data.facturas.find((f) => f.clave === abierta) ?? null

  return (
    <div className="flex flex-col gap-4">
      {error && <p className="text-destructive">{error}</p>}
      <p className="max-w-3xl text-sm text-muted-foreground">
        Lo que decides cambiar de cada factura recibida ya anotada en el 2.1 del{" "}
        {data.ejercicio}: fechas de recepción y operación, concepto y gasto en
        el IRPF, bien afecto, IVA deducible y epígrafe. Se compara con la última
        consulta del LROE ({momentoDeConsulta(data.consulta)}): un ajuste está
        pendiente mientras el LROE no lo recoge. Se guarda en{" "}
        <span className="font-mono text-xs">{data.fichero}</span>.
      </p>
      <LoteLroeView
        ejercicio={data.ejercicio}
        recargar={recargar}
        opciones={[
          {
            operacion: "ajustes_2_1",
            etiqueta: "Modificar ajustes 2.1",
            candidatos: data.facturas
              .filter((item) => item.estado === "pendiente" && item.huella)
              .map((item) => ({
                clave: item.clave,
                huella: item.huella!,
                etiqueta: `${item.factura.emisor} · ${item.factura.numero}`,
              })),
          },
          {
            operacion: "anulacion_2_1",
            etiqueta: "Anular anotaciones 2.1",
            candidatos: data.facturas
              .filter(
                (item) =>
                  item.huella &&
                  (item.estado_lroe === "Correcto" ||
                    item.estado_lroe === "AceptadoConErrores")
              )
              .map((item) => ({
                clave: item.clave,
                huella: item.huella!,
                etiqueta: `${item.factura.emisor} · ${item.factura.numero}`,
              })),
          },
        ]}
      />
      <ToggleGroup
        type="single"
        variant="outline"
        value={filtro}
        onValueChange={(value) => value && setFiltro(value as FiltroAjustes)}
        className="self-start"
      >
        <ToggleGroupItem value="todas">
          Todas ({data.facturas.length})
        </ToggleGroupItem>
        <ToggleGroupItem value="pendientes">
          Pendientes ({resumen.pendientes + resumen.noValen})
        </ToggleGroupItem>
        <ToggleGroupItem value="avisos">
          Con avisos ({resumen.avisos})
        </ToggleGroupItem>
      </ToggleGroup>
      <Card className="py-0">
        <CardContent className="px-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">Recepción</TableHead>
                <TableHead>Factura</TableHead>
                <TableHead className="text-right">Total</TableHead>
                <TableHead>Concepto</TableHead>
                <TableHead className="text-right">Gasto IRPF</TableHead>
                <TableHead>Bien</TableHead>
                <TableHead className="text-right">IVA deducible</TableHead>
                <TableHead className="pr-4">Ajuste</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visibles.map((f) => {
                const c = columnas(f)
                return (
                  <TableRow
                    key={f.clave}
                    className="cursor-pointer"
                    onClick={() => setAbierta(f.clave)}
                  >
                    <TableCell className="pl-4 font-mono tabular-nums">
                      {f.factura.recepcion
                        ? formatDate(f.factura.recepcion)
                        : "—"}
                    </TableCell>
                    <TableCell className="max-w-72 truncate" title={f.clave}>
                      {f.factura.emisor
                        ? `${f.factura.emisor} · ${f.factura.numero}`
                        : f.clave}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {f.factura.total
                        ? formatEuros(toCents(f.factura.total))
                        : "—"}
                    </TableCell>
                    <TableCell
                      className="max-w-40 truncate"
                      title={
                        c.concepto &&
                        textoOpcion(c.concepto, data.opciones.Concepto)
                      }
                    >
                      {c.concepto || "—"}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {c.irpf ? formatEuros(c.irpf) : "—"}
                    </TableCell>
                    <TableCell className="font-mono text-xs">
                      {c.bien || "—"}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {formatEuros(c.deducible)}
                    </TableCell>
                    <TableCell className="pr-4">
                      <span className="flex items-center gap-1.5">
                        <Badge variant={VARIANTE[f.estado]}>
                          {ETIQUETA_ESTADO[f.estado]}
                        </Badge>
                        {f.avisos.length > 0 && (
                          <TriangleAlert
                            className="size-4 text-muted-foreground"
                            aria-label={f.avisos.join("; ")}
                          />
                        )}
                      </span>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
      <Sheet
        open={factura !== null}
        onOpenChange={(open) => !open && setAbierta(null)}
      >
        <SheetContent className="gap-0 overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-2xl">
          {factura && (
            <>
              <FichaAjuste
                key={`${factura.clave}#${JSON.stringify(factura.ajuste)}`}
                factura={factura}
                revision={data}
                onSaved={recargar}
              />
              <AnularFactura
                key={factura.clave}
                factura={factura}
                ejercicio={data.ejercicio}
                recargar={recargar}
              />
              <TrasladarFactura
                key={`traslado-${factura.clave}`}
                factura={factura}
                ejercicio={data.ejercicio}
                recargar={recargar}
              />
            </>
          )}
        </SheetContent>
      </Sheet>
    </div>
  )
}

function TrasladarFactura({
  factura,
  ejercicio,
  recargar,
}: {
  factura: FacturaAjustable
  ejercicio: string
  recargar: () => Promise<boolean>
}) {
  const { navigate } = useArchive()
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const vigente =
    factura.estado_lroe === "Correcto" ||
    factura.estado_lroe === "AceptadoConErrores"
  const [fecha, setFecha] = useState("")
  const [nota, setNota] = useState("")
  const [nombre] = useState(
    () => `traslado-2-1-${ejercicio}-${crypto.randomUUID().slice(0, 12)}`
  )
  const [preparando, setPreparando] = useState(false)
  const [desfasado, setDesfasado] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<TrasladoPreparado | null>(null)
  if (!factura.huella || !vigente || !rol || rol === "lectura") return null
  const anio = /^\d{4}-(\d{2})-(\d{2})$/.test(fecha)
    ? Number(fecha.slice(0, 4))
    : 0
  const fechaValida =
    anio !== 0 &&
    !Number.isNaN(Date.parse(`${fecha}T12:00:00Z`)) &&
    new Date(`${fecha}T12:00:00Z`).toISOString().slice(0, 10) === fecha &&
    anio !== Number(ejercicio) &&
    fecha >= factura.factura.expedicion

  const preparar = async () => {
    if (!fechaValida || !nota.trim()) return
    setPreparando(true)
    setFallo(null)
    setHecho(null)
    try {
      setHecho(
        await postJson<TrasladoPreparado>("lroe/preparar", {
          tipo: "traslado_2_1",
          nombre,
          ejercicio,
          clave: factura.clave,
          fecha_recepcion_destino: fecha,
          nota: nota.trim(),
          huella: factura.huella,
        })
      )
    } catch (error) {
      setFallo(mensaje(error))
      if (error instanceof ApiError && error.status === 409) {
        setDesfasado(true)
        if (await recargar()) setDesfasado(false)
      }
    } finally {
      setPreparando(false)
    }
  }
  return (
    <section className="flex flex-col gap-3 border-t p-4 text-sm">
      <h3 className="font-medium">Trasladar recepción a otro ejercicio</h3>
      <p>
        La recepción de {factura.factura.numero} está anotada en {ejercicio}. El
        traslado prepara una anulación en el origen y un alta en el ejercicio de
        destino. Son operaciones independientes: confirma la anulación antes de
        enviar el alta. Los expedientes y la evidencia se conservan aunque
        alguna operación falle.
      </p>
      <p className="text-muted-foreground">
        Preparar no envía nada. Ensaya primero la semilla, la anulación de
        origen y el alta de destino en pruebas. Solo después envía la anulación
        real y verifica que el origen figura Anulado; entonces envía el alta
        real. El servidor bloquea un envío real prematuro.
      </p>
      <form
        className="flex flex-col gap-2"
        onSubmit={(event) => {
          event.preventDefault()
          void preparar()
        }}
      >
        <label className="flex flex-col gap-1">
          Nueva fecha de recepción
          <Input
            type="date"
            aria-label="Nueva fecha de recepción"
            value={fecha}
            onChange={(event) => setFecha(event.target.value)}
            required
          />
        </label>
        {fechaValida && (
          <p>
            Origen: {ejercicio} · Destino: {anio}
          </p>
        )}
        {fecha && !fechaValida && (
          <p role="alert" className="text-destructive">
            Elige una fecha válida en otro ejercicio, posterior a la expedición.
          </p>
        )}
        <label className="flex flex-col gap-1">
          Motivo del traslado (obligatorio)
          <Input
            aria-label="Motivo del traslado"
            value={nota}
            onChange={(event) => setNota(event.target.value)}
            required
          />
        </label>
        <Button
          type="submit"
          variant="outline"
          className="self-start"
          disabled={preparando || desfasado || !fechaValida || !nota.trim()}
        >
          {preparando ? "Preparando…" : "Preparar traslado"}
        </Button>
      </form>
      {fallo && (
        <p role="alert" className="text-destructive">
          {fallo}
        </p>
      )}
      {hecho && (
        <div className="flex flex-col gap-2">
          <p>
            Expedientes preparados, sin envío. Semilla de pruebas → anulación de
            origen en pruebas → alta de destino en pruebas → anulación de origen
            real verificada → alta de destino real.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => navigate("libro", "envios", hecho.semilla.carpeta)}
            >
              Ver semilla de pruebas
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() =>
                navigate("libro", "envios", hecho.anulacion.carpeta)
              }
            >
              Ver anulación de origen
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => navigate("libro", "envios", hecho.alta.carpeta)}
            >
              Ver alta de destino
            </Button>
          </div>
        </div>
      )}
    </section>
  )
}

function AnularFactura({
  factura,
  ejercicio,
  recargar,
}: {
  factura: FacturaAjustable
  ejercicio: string
  recargar: () => Promise<boolean>
}) {
  const { navigate } = useArchive()
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const vigente =
    factura.estado_lroe === "Correcto" ||
    factura.estado_lroe === "AceptadoConErrores"
  const [nota, setNota] = useState("")
  const [nombre] = useState(() => {
    const momento = new Date()
    const fecha = [
      momento.getFullYear(),
      String(momento.getMonth() + 1).padStart(2, "0"),
      String(momento.getDate()).padStart(2, "0"),
    ].join("")
    const hora = [
      momento.getHours(),
      momento.getMinutes(),
      momento.getSeconds(),
    ]
      .map((n) => String(n).padStart(2, "0"))
      .join("")
    return `anulacion-2-1-${ejercicio}-${fecha}-${hora}-${crypto.randomUUID().slice(0, 8)}`
  })
  const [preparando, setPreparando] = useState(false)
  const [origenDesfasado, setOrigenDesfasado] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<AnulacionPreparada | null>(null)

  if (!factura.huella || !vigente || !rol || rol === "lectura") return null

  const preparar = async () => {
    setPreparando(true)
    setFallo(null)
    setHecho(null)
    try {
      const preparado = await postJson<AnulacionPreparada>("lroe/preparar", {
        tipo: "anulacion_2_1",
        nombre,
        ejercicio,
        clave: factura.clave,
        nota: nota.trim(),
        huella: factura.huella,
      })
      setHecho(preparado)
    } catch (error) {
      setFallo(mensaje(error))
      if (error instanceof ApiError && error.status === 409) {
        setOrigenDesfasado(true)
        if (await recargar()) setOrigenDesfasado(false)
      }
    } finally {
      setPreparando(false)
    }
  }

  const f = factura.factura
  return (
    <section className="flex flex-col gap-3 border-t p-4 text-sm">
      <h3 className="font-medium">Anular anotación del 2.1</h3>
      <p>
        {f.emisor} · {f.id} · factura {f.serie ? `${f.serie}/` : ""}
        {f.numero} · expedida el {formatDate(f.expedicion)}. La anulación retira
        esta anotación del LROE y sus importes dejan de contribuir al libro. No
        cancela la factura del proveedor, no borra el PDF original ni rectifica
        declaraciones ya presentadas.
      </p>
      <p className="text-muted-foreground">
        Preparar crea dos expedientes y no envía nada. Primero ensaya la semilla
        en pruebas; después la anulación en pruebas. El envío al LROE real
        corresponde al titular desde Envíos al LROE.
      </p>
      <form
        onSubmit={(event) => {
          event.preventDefault()
          void preparar()
        }}
        className="flex flex-col gap-2"
      >
        <label className="flex flex-col gap-1">
          Motivo de la anulación (obligatorio)
          <Input
            aria-label="Motivo de la anulación"
            value={nota}
            required
            onChange={(event) => setNota(event.target.value)}
          />
        </label>
        <Button
          type="submit"
          variant="outline"
          className="self-start"
          disabled={preparando || origenDesfasado || !nota.trim()}
        >
          {preparando ? "Preparando…" : "Preparar anulación"}
        </Button>
      </form>
      {fallo && (
        <p role="alert" className="whitespace-pre-line text-destructive">
          {fallo}
        </p>
      )}
      {hecho && (
        <div className="flex flex-col gap-2 text-muted-foreground">
          <p>
            Expedientes preparados. Ensaya primero la semilla y después la
            anulación en pruebas; el envío real corresponde al titular.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => navigate("libro", "envios", hecho.semilla.carpeta)}
            >
              Ver semilla de pruebas
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() =>
                navigate("libro", "envios", hecho.anulacion.carpeta)
              }
            >
              Ver anulación
            </Button>
          </div>
        </div>
      )}
    </section>
  )
}

function Campo({
  campo,
  valor,
  opciones,
  onChange,
}: {
  campo: string
  valor: string
  opciones?: Record<string, string>
  onChange: (valor: string) => void
}) {
  const id = `campo-${campo}`
  return (
    <label
      className="flex flex-col gap-1 text-xs text-muted-foreground"
      htmlFor={id}
    >
      {ETIQUETA_CAMPO[campo] ?? campo}
      {opciones ? (
        <select
          id={id}
          className={NATIVE_SELECT}
          value={valor}
          onChange={(event) => onChange(event.target.value)}
        >
          <option value="">—</option>
          {Object.keys(opciones)
            .sort()
            .map((codigo) => (
              <option key={codigo} value={codigo}>
                {textoOpcion(codigo, opciones)}
              </option>
            ))}
        </select>
      ) : (
        <Input
          id={id}
          className="h-8 font-mono text-sm"
          inputMode={
            campo === "Epigrafe" || campo === "ReferenciaBien"
              ? "text"
              : "decimal"
          }
          value={valor}
          onChange={(event) => onChange(event.target.value)}
        />
      )}
    </label>
  )
}

export function FichaAjuste({
  factura,
  revision,
  onSaved,
  cabecera = true,
}: {
  factura: FacturaAjustable
  revision: Revision
  onSaved: () => void
  cabecera?: boolean
}) {
  const [formulario, setFormulario] = useState(() =>
    valoresIniciales(factura, revision)
  )
  const [fechas, setFechas] = useState(() => fechasIniciales(factura))
  const [nota, setNota] = useState(factura.ajuste?.nota ?? "")
  const [correccion, setCorreccion] = useState(
    factura.ajuste?.correccion ?? false
  )
  const [importeTotal, setImporteTotal] = useState(
    factura.ajuste?.importe_total ?? factura.factura.total
  )
  const [importesLinea, setImportesLinea] = useState(() =>
    factura.lineas.map((linea, indice) => {
      const ajustada =
        factura.ajuste?.lineas?.find((item) => item.linea === indice + 1)
          ?.campos ?? {}
      return Object.fromEntries(
        ["BaseImponible", "TipoImpositivo", "CuotaIVASoportada"]
          .filter((campo) => campo in linea)
          .map((campo) => [campo, ajustada[campo] ?? linea[campo] ?? ""])
      )
    })
  )
  const [guardando, setGuardando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)

  const revisionFechas = revisarFechas(factura, fechas, revision.ejercicio)
  const formularioCompleto = formulario.map((linea, indice) =>
    correccion ? { ...linea, ...importesLinea[indice] } : linea
  )
  let errorCorreccion: string | null = null
  if (correccion) {
    try {
      pedidoCompletoDeAjuste(
        factura,
        formularioCompleto,
        fechas,
        nota,
        revision.ejercicio,
        { correccion, importeTotal }
      )
    } catch (error) {
      errorCorreccion = mensaje(error)
    }
  }
  const guardar = async (quitar = false) => {
    setGuardando(true)
    setFallo(null)
    try {
      const pedido = quitar
        ? {
            clave: factura.clave,
            lineas: [],
            nota,
            correccion: false,
            importe_total: "",
          }
        : pedidoCompletoDeAjuste(
            factura,
            formularioCompleto,
            fechas,
            nota,
            revision.ejercicio,
            { correccion, importeTotal }
          )
      await postJson(`lroe/ajustes/${revision.ejercicio}`, pedido)
      onSaved()
    } catch (error) {
      setFallo(mensaje(error))
    } finally {
      setGuardando(false)
    }
  }

  const poner = (indice: number, campo: string, valor: string) =>
    setFormulario((actual) =>
      actual.map((linea, i) =>
        i === indice ? { ...linea, [campo]: valor } : linea
      )
    )

  const ponerImporte = (indice: number, campo: string, valor: string) =>
    setImportesLinea((actual) =>
      actual.map((linea, i) =>
        i === indice ? { ...linea, [campo]: valor } : linea
      )
    )

  const f = factura.factura
  return (
    <>
      {cabecera && (
        <SheetHeader className="border-b">
          <SheetTitle>
            {f.emisor ? `${f.emisor} · ${f.numero}` : factura.clave}
          </SheetTitle>
          <SheetDescription>
            {f.emisor
              ? `${f.id}${f.pais ? ` (${f.pais})` : ""} · expedida el ${formatDate(f.expedicion)}, recibida el ${formatDate(f.recepcion)} · ${f.tipo} · ${formatEuros(toCents(f.total))} · ${f.descripcion}`
              : factura.motivo}
          </SheetDescription>
        </SheetHeader>
      )}
      <div className="flex flex-col gap-4 p-4 text-sm">
        <div className="flex flex-col gap-1">
          <span>
            <Badge variant={VARIANTE[factura.estado]}>
              {ETIQUETA_ESTADO[factura.estado]}
            </Badge>
            {factura.motivo && (
              <span className="ml-2 text-destructive">{factura.motivo}</span>
            )}
          </span>
          {factura.avisos.map((aviso) => (
            <span
              key={aviso}
              className="flex items-center gap-1.5 text-muted-foreground"
            >
              <TriangleAlert className="size-4" /> {aviso}
            </span>
          ))}
        </div>
        {factura.estado !== "sin_factura" && (
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={correccion}
              onChange={(event) => setCorreccion(event.target.checked)}
            />
            Corregir importes ya anotados en el 2.1
          </label>
        )}
        {correccion && (
          <div className="flex flex-col gap-2 rounded-lg border p-3 text-sm">
            <p>
              Base, tipo y cuota soportada ya anotados solo cambian si marcas
              esta corrección. Comprueba la factura original; esto no rectifica
              declaraciones presentadas.
            </p>
            <label className="flex flex-col gap-1">
              Importe total de la factura
              <Input
                aria-label="Importe total corregido"
                inputMode="decimal"
                value={importeTotal}
                onChange={(event) => setImporteTotal(event.target.value)}
              />
              <span className="text-xs text-muted-foreground">
                Anotado: {formatEuros(toCents(factura.factura.total))}
              </span>
            </label>
            {errorCorreccion && (
              <p role="alert" className="text-destructive">
                {errorCorreccion}
              </p>
            )}
          </div>
        )}
        {factura.cambios.length > 0 && (
          <div className="flex flex-col gap-1">
            <span className="font-medium">Lo que cambia en el LROE</span>
            <table className="w-full text-xs">
              <tbody>
                {factura.cambios.map((cambio) => (
                  <tr key={cambio.campo} className="border-b last:border-0">
                    <td className="py-0.5 pr-3 text-muted-foreground">
                      {ETIQUETA_CAMPO[cambio.campo] ?? cambio.campo}
                    </td>
                    <td className="py-0.5 pr-3 font-mono tabular-nums">
                      {cambio.antes || "—"}
                    </td>
                    <td className="py-0.5 font-mono tabular-nums">
                      → {cambio.despues || "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {factura.estado !== "sin_factura" && (
          <fieldset
            className="flex flex-col gap-3 rounded-lg border p-3"
            disabled={guardando}
          >
            <legend className="px-1 text-xs text-muted-foreground">
              Fechas de la factura
            </legend>
            <p className="text-xs text-muted-foreground">
              Anotadas: recepción {formatDate(f.recepcion)} · operación{" "}
              {f.operacion
                ? formatDate(f.operacion)
                : "sin fecha distinta de expedición"}
              . La recepción es cuando recibiste la factura o justificante, no
              cuando la registraste en el LROE.
            </p>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <label className="flex flex-col gap-1 text-xs text-muted-foreground">
                Fecha de recepción
                <Input
                  aria-label="Fecha de recepción"
                  type="date"
                  value={fechas.recepcion}
                  required
                  onChange={(event) =>
                    setFechas((actual) => ({
                      ...actual,
                      recepcion: event.target.value,
                    }))
                  }
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-muted-foreground">
                Fecha de operación
                <Input
                  aria-label="Fecha de operación"
                  type="date"
                  value={fechas.operacion}
                  onChange={(event) =>
                    setFechas((actual) => ({
                      ...actual,
                      operacion: event.target.value,
                    }))
                  }
                />
              </label>
            </div>
            <p className="text-xs text-muted-foreground">
              Deja la operación vacía si no tiene una fecha distinta de
              expedición.
            </p>
            <p aria-live="polite">
              Período del IVA: {revisionFechas.antes}
              {revisionFechas.antes !== revisionFechas.despues &&
                ` → ${revisionFechas.despues}`}
            </p>
            {revisionFechas.cambia && (
              <p className="text-xs text-muted-foreground">
                Cambiar estas fechas puede trasladar el IVA entre trimestres.
                Las declaraciones ya presentadas no se modifican.
              </p>
            )}
            {revisionFechas.error && (
              <p role="alert" className="text-destructive">
                {revisionFechas.error}
              </p>
            )}
          </fieldset>
        )}
        {factura.lineas.map((linea, indice) => (
          <fieldset
            key={indice}
            className="flex flex-col gap-2 rounded-lg border p-3"
          >
            <legend className="px-1 text-xs text-muted-foreground">
              Línea {indice + 1}: base{" "}
              {formatEuros(toCents(linea.BaseImponible ?? null))}
              {linea.TipoImpositivo && ` al ${linea.TipoImpositivo} %`}
              {linea.CuotaIVASoportada &&
                `, IVA soportado ${formatEuros(toCents(linea.CuotaIVASoportada))}`}
            </legend>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              {Object.keys(formulario[indice])
                .filter(
                  (campo) => !correccion || !(campo in importesLinea[indice])
                )
                .map((campo) => (
                  <Campo
                    key={campo}
                    campo={campo}
                    valor={formulario[indice][campo]}
                    opciones={revision.opciones[campo]}
                    onChange={(valor) => poner(indice, campo, valor)}
                  />
                ))}
              {correccion &&
                Object.keys(importesLinea[indice]).map((campo) => (
                  <Campo
                    key={campo}
                    campo={campo}
                    valor={importesLinea[indice][campo]}
                    onChange={(valor) => ponerImporte(indice, campo, valor)}
                  />
                ))}
            </div>
          </fieldset>
        ))}
        {factura.estado !== "sin_factura" && (
          <label className="flex flex-col gap-1 text-xs text-muted-foreground">
            Motivo del ajuste
            {revisionFechas.cambia || correccion ? " (obligatorio)" : ""}
            <Input
              aria-label="Motivo del ajuste"
              value={nota}
              required={revisionFechas.cambia || correccion}
              onChange={(event) => setNota(event.target.value)}
            />
            {revisionFechas.cambia && (
              <span>
                Indica qué documento o comprobación respalda las fechas
                corregidas.
              </span>
            )}
          </label>
        )}
        {fallo && (
          <p className="whitespace-pre-line text-destructive">{fallo}</p>
        )}
        <div className="flex gap-2">
          {factura.estado !== "sin_factura" && (
            <Button
              type="button"
              disabled={
                guardando ||
                revisionFechas.error !== null ||
                (revisionFechas.cambia && !nota.trim()) ||
                (correccion && errorCorreccion !== null)
              }
              onClick={() => void guardar()}
            >
              {guardando ? "Guardando…" : "Guardar ajuste"}
            </Button>
          )}
          {factura.ajuste && (
            <Button
              type="button"
              variant="outline"
              disabled={guardando}
              onClick={() => void guardar(true)}
            >
              Quitar ajuste
            </Button>
          )}
        </div>
      </div>
    </>
  )
}
