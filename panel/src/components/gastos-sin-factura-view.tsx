import { useCallback, useEffect, useState } from "react"

import { useArchive } from "@/components/archive"
import { GastoPuntualForm } from "@/components/gasto-puntual"
import { useAcceso } from "@/components/sesion"
import { LoteLroeView } from "@/components/lote-lroe-view"
import { SinConsultaLroe } from "@/components/sin-consulta-lroe"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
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
import { obligadoActivo } from "@/lib/acceso"
import { momentoDeConsulta } from "@/lib/ajustes"
import { ApiError, esSinConsultaLroe, fetchJson, postJson } from "@/lib/api"
import { formatEuros, toCents } from "@/lib/importes"
import { formatDate } from "@/lib/text"
import type { YearSummary } from "@/lib/types"

type Gasto = {
  clave: string
  huella: string
  estado: string
  gasto: {
    fecha_operacion: string
    epigrafe: string
    concepto: string
    linea: number
    importe: string
  }
}

type Consulta = { ejercicio: string; consulta: string; gastos: Gasto[] }
type Preparado = {
  semilla: { carpeta: string }
  modificacion: { carpeta: string }
}
type AnulacionPreparada = {
  semilla: { carpeta: string }
  anulacion: { carpeta: string }
}

function importeDecimal(texto: string) {
  const valor = texto.trim()
  if (!/^-?(?:0|[1-9]\d*)(?:[.,]\d{1,2})?$/.test(valor)) return null
  const [entero, centimos = ""] = valor.replace(",", ".").split(".")
  return `${entero}.${centimos.padEnd(2, "0")}`
}

function epigrafeHabitual(gastos: Gasto[]) {
  const veces = new Map<string, number>()
  for (const item of gastos)
    veces.set(item.gasto.epigrafe, (veces.get(item.gasto.epigrafe) ?? 0) + 1)
  return [...veces].sort((a, b) => b[1] - a[1])[0]?.[0] ?? ""
}

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

// GastosSinFacturaView permite preparar la modificación del importe IRPF de una anotación vigente del 2.2.
export function GastosSinFacturaView({ year }: { year: YearSummary }) {
  const { location } = useArchive()
  const [consulta, setConsulta] = useState<Consulta | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [sinConsulta, setSinConsulta] = useState(false)
  const [abierto, setAbierto] = useState<string | null>(location.elemento)
  const [anadiendo, setAnadiendo] = useState(false)
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const recargar = useCallback(async () => {
    try {
      const actual = await fetchJson<Consulta>(
        `lroe/gastos-sin-factura/${year.ejercicio}`
      )
      setConsulta(actual)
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
    fetchJson<Consulta>(`lroe/gastos-sin-factura/${year.ejercicio}`)
      .then((actual) => {
        setConsulta(actual)
        setError(null)
        setSinConsulta(false)
      })
      .catch((reason: unknown) => {
        setError(mensaje(reason))
        setSinConsulta(esSinConsultaLroe(reason))
      })
  }, [year.ejercicio])

  if (sinConsulta && !consulta)
    return (
      <SinConsultaLroe
        ejercicio={year.ejercicio}
        que="Los gastos sin factura del 2.2"
      />
    )
  if (error && !consulta)
    return (
      <Alert variant="destructive">
        <AlertTitle>No se pudo leer el 2.2</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  if (!consulta) return <Skeleton className="h-64 w-full" />
  const gasto = consulta.gastos.find((item) => item.clave === abierto) ?? null

  return (
    <section className="flex flex-col gap-4">
      {error && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      <p className="text-sm text-muted-foreground">
        Última consulta: {momentoDeConsulta(consulta.consulta)}. Gastos sin
        factura del 2.2, incluido su estado en el LROE. Solo el importe del
        gasto IRPF de una anotación vigente puede modificarse aquí; la identidad
        permanece fija.
      </p>
      {rol && rol !== "lectura" && (
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={() => setAnadiendo(true)}
        >
          Añadir gasto sin factura
        </Button>
      )}
      <LoteLroeView
        ejercicio={consulta.ejercicio}
        recargar={recargar}
        opciones={[
          {
            operacion: "modificacion_2_2",
            etiqueta: "Modificar gasto IRPF 2.2",
            candidatos: consulta.gastos
              .filter(
                (item) =>
                  item.huella &&
                  (item.estado === "Correcto" ||
                    item.estado === "AceptadoConErrores")
              )
              .map((item) => ({
                clave: item.clave,
                huella: item.huella,
                etiqueta: `${formatDate(item.gasto.fecha_operacion)} · ${item.gasto.epigrafe} · ${item.gasto.concepto} · línea ${item.gasto.linea}`,
                importe: item.gasto.importe,
              })),
          },
          {
            operacion: "anulacion_2_2",
            etiqueta: "Anular anotaciones 2.2",
            candidatos: consulta.gastos
              .filter(
                (item) =>
                  item.huella &&
                  (item.estado === "Correcto" ||
                    item.estado === "AceptadoConErrores")
              )
              .map((item) => ({
                clave: item.clave,
                huella: item.huella,
                etiqueta: `${formatDate(item.gasto.fecha_operacion)} · ${item.gasto.epigrafe} · ${item.gasto.concepto} · línea ${item.gasto.linea}`,
              })),
          },
        ]}
      />
      {consulta.gastos.length === 0 ? (
        <p>No hay anotaciones del 2.2 en esta consulta.</p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Fecha de operación</TableHead>
              <TableHead>Epígrafe</TableHead>
              <TableHead>Concepto</TableHead>
              <TableHead>Línea</TableHead>
              <TableHead className="text-right">Gasto IRPF</TableHead>
              <TableHead>Estado</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {consulta.gastos.map((item) => (
              <TableRow
                key={item.clave}
                className="cursor-pointer"
                onClick={() => setAbierto(item.clave)}
              >
                <TableCell>{formatDate(item.gasto.fecha_operacion)}</TableCell>
                <TableCell className="font-mono">
                  {item.gasto.epigrafe}
                </TableCell>
                <TableCell className="font-mono">
                  {item.gasto.concepto}
                </TableCell>
                <TableCell>{item.gasto.linea}</TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  {formatEuros(toCents(item.gasto.importe))}
                </TableCell>
                <TableCell>
                  <Badge
                    variant={
                      item.estado === "Anulado" ? "outline" : "secondary"
                    }
                  >
                    {item.estado}
                  </Badge>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Sheet
        open={gasto !== null}
        onOpenChange={(open) => !open && setAbierto(null)}
      >
        <SheetContent className="gap-0 overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-xl">
          {gasto && (
            <FichaGasto
              key={gasto.clave}
              gasto={gasto}
              ejercicio={consulta.ejercicio}
              recargar={recargar}
            />
          )}
        </SheetContent>
      </Sheet>
      <Sheet open={anadiendo} onOpenChange={setAnadiendo}>
        <SheetContent className="gap-0 overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-xl">
          {anadiendo && (
            <GastoPuntualForm
              ejercicio={consulta.ejercicio}
              epigrafe={epigrafeHabitual(consulta.gastos)}
            />
          )}
        </SheetContent>
      </Sheet>
    </section>
  )
}

function FichaGasto({
  gasto,
  ejercicio,
  recargar,
}: {
  gasto: Gasto
  ejercicio: string
  recargar: () => Promise<boolean>
}) {
  const { navigate } = useArchive()
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const [importe, setImporte] = useState(gasto.gasto.importe)
  const [nota, setNota] = useState("")
  const [nombre] = useState(() => {
    const hoy = new Date()
    const fecha = [
      hoy.getFullYear(),
      String(hoy.getMonth() + 1).padStart(2, "0"),
      String(hoy.getDate()).padStart(2, "0"),
    ].join("")
    const hora = [hoy.getHours(), hoy.getMinutes(), hoy.getSeconds()]
      .map((parte) => String(parte).padStart(2, "0"))
      .join("")
    return `modificacion-2-2-${ejercicio}-${fecha}-${hora}-${crypto.randomUUID().slice(0, 8)}`
  })
  const [preparando, setPreparando] = useState(false)
  const [origenDesfasado, setOrigenDesfasado] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<Preparado | null>(null)
  const [motivoAnulacion, setMotivoAnulacion] = useState("")
  const [nombreAnulacion] = useState(
    () => `anulacion-2-2-${ejercicio}-${crypto.randomUUID().slice(0, 12)}`
  )
  const [anulando, setAnulando] = useState(false)
  const [anulacionDesfasada, setAnulacionDesfasada] = useState(false)
  const [falloAnulacion, setFalloAnulacion] = useState<string | null>(null)
  const [anulacionHecha, setAnulacionHecha] =
    useState<AnulacionPreparada | null>(null)
  const decimal = importeDecimal(importe)
  const anterior = importeDecimal(gasto.gasto.importe)
  const cero = decimal === "0.00" || decimal === "-0.00"
  const vigente =
    gasto.estado === "Correcto" || gasto.estado === "AceptadoConErrores"
  const editable = !!rol && rol !== "lectura" && vigente && !!gasto.huella

  const preparar = async () => {
    if (!decimal || cero || !nota.trim() || decimal === anterior) return
    setPreparando(true)
    setFallo(null)
    setHecho(null)
    try {
      setHecho(
        await postJson<Preparado>("lroe/preparar", {
          tipo: "modificacion_2_2",
          nombre,
          ejercicio,
          clave: gasto.clave,
          importe: decimal,
          nota: nota.trim(),
          huella: gasto.huella,
        })
      )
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

  const prepararAnulacion = async () => {
    if (!motivoAnulacion.trim()) return
    setAnulando(true)
    setFalloAnulacion(null)
    setAnulacionHecha(null)
    try {
      setAnulacionHecha(
        await postJson<AnulacionPreparada>("lroe/preparar", {
          tipo: "anulacion_2_2",
          nombre: nombreAnulacion,
          ejercicio,
          clave: gasto.clave,
          nota: motivoAnulacion.trim(),
          huella: gasto.huella,
        })
      )
    } catch (error) {
      setFalloAnulacion(mensaje(error))
      if (error instanceof ApiError && error.status === 409) {
        setAnulacionDesfasada(true)
        if (await recargar()) setAnulacionDesfasada(false)
      }
    } finally {
      setAnulando(false)
    }
  }

  return (
    <>
      <SheetHeader className="border-b">
        <SheetTitle>Gasto sin factura del 2.2</SheetTitle>
        <SheetDescription>
          Identidad de la anotación consultada. Estos campos no se modifican en
          este expediente.
        </SheetDescription>
      </SheetHeader>
      <div className="flex flex-col gap-4 p-4 text-sm">
        <dl className="grid grid-cols-2 gap-2 rounded-lg border p-3">
          <div>
            <dt className="text-muted-foreground">Fecha de operación</dt>
            <dd>{formatDate(gasto.gasto.fecha_operacion)}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Epígrafe</dt>
            <dd className="font-mono">{gasto.gasto.epigrafe}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Concepto</dt>
            <dd className="font-mono">{gasto.gasto.concepto}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Línea</dt>
            <dd>{gasto.gasto.linea}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Estado</dt>
            <dd>{gasto.estado}</dd>
          </div>
        </dl>
        <p>
          Importe IRPF anotado: {formatEuros(toCents(gasto.gasto.importe))}.
          Esta modificación no cambia importes de IVA ni rectifica declaraciones
          ya presentadas.
        </p>
        {!vigente && (
          <p role="alert" className="text-destructive">
            La anotación no está vigente en la última consulta y no puede
            modificarse.
          </p>
        )}
        {editable && (
          <>
            <p className="text-muted-foreground">
              Preparar crea una semilla de ensayo y una modificación, sin enviar
              nada. Ensaya primero la semilla y después la modificación en
              pruebas. Solo el titular puede enviar al LROE real desde Envíos.
            </p>
            <form
              className="flex flex-col gap-3"
              onSubmit={(event) => {
                event.preventDefault()
                void preparar()
              }}
            >
              <label className="flex flex-col gap-1">
                Importe del gasto IRPF
                <Input
                  aria-label="Importe del gasto IRPF"
                  inputMode="decimal"
                  value={importe}
                  onChange={(event) => {
                    setImporte(event.target.value)
                    setHecho(null)
                  }}
                />
              </label>
              {!decimal && (
                <p role="alert" className="text-destructive">
                  Escribe un importe decimal válido con hasta dos decimales.
                </p>
              )}
              {cero && (
                <p role="alert" className="text-destructive">
                  El importe de un gasto sin factura no puede ser cero.
                </p>
              )}
              {decimal === anterior && (
                <p className="text-muted-foreground">
                  El importe coincide con el anotado; no hay cambio que
                  preparar.
                </p>
              )}
              <label className="flex flex-col gap-1">
                Motivo de la modificación (obligatorio)
                <Input
                  aria-label="Motivo de la modificación"
                  value={nota}
                  required
                  onChange={(event) => {
                    setNota(event.target.value)
                    setHecho(null)
                  }}
                />
              </label>
              <Button
                type="submit"
                className="self-start"
                disabled={
                  preparando ||
                  origenDesfasado ||
                  !decimal ||
                  cero ||
                  decimal === anterior ||
                  !nota.trim()
                }
              >
                {preparando ? "Preparando…" : "Preparar modificación"}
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
                  Expedientes preparados. Ensaya la semilla y después la
                  modificación en pruebas.
                </p>
                <div className="flex flex-wrap gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() =>
                      navigate("libro", "envios", hecho.semilla.carpeta)
                    }
                  >
                    Ver semilla de pruebas
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() =>
                      navigate("libro", "envios", hecho.modificacion.carpeta)
                    }
                  >
                    Ver modificación
                  </Button>
                </div>
              </div>
            )}
            <section className="flex flex-col gap-3 border-t pt-4">
              <h3 className="font-medium">Anular anotación del 2.2</h3>
              <p>
                Se anula este gasto identificado por fecha, epígrafe, concepto y
                línea. Deja de contribuir al libro; la evidencia original se
                conserva y las declaraciones presentadas no se rectifican.
                Preparar no envía nada.
              </p>
              <form
                className="flex flex-col gap-2"
                onSubmit={(event) => {
                  event.preventDefault()
                  void prepararAnulacion()
                }}
              >
                <label className="flex flex-col gap-1">
                  Motivo de la anulación (obligatorio)
                  <Input
                    aria-label="Motivo de la anulación"
                    value={motivoAnulacion}
                    required
                    onChange={(event) => setMotivoAnulacion(event.target.value)}
                  />
                </label>
                <Button
                  type="submit"
                  variant="outline"
                  className="self-start"
                  disabled={
                    anulando || anulacionDesfasada || !motivoAnulacion.trim()
                  }
                >
                  {anulando ? "Preparando…" : "Preparar anulación"}
                </Button>
              </form>
              {falloAnulacion && (
                <p role="alert" className="text-destructive">
                  {falloAnulacion}
                </p>
              )}
              {anulacionHecha && (
                <div className="flex flex-col gap-2">
                  <p>
                    Expedientes preparados. Ensaya primero la semilla y después
                    la anulación en pruebas. El envío real corresponde al
                    titular.
                  </p>
                  <div className="flex flex-wrap gap-2">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() =>
                        navigate(
                          "libro",
                          "envios",
                          anulacionHecha.semilla.carpeta
                        )
                      }
                    >
                      Ver semilla de pruebas
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() =>
                        navigate(
                          "libro",
                          "envios",
                          anulacionHecha.anulacion.carpeta
                        )
                      }
                    >
                      Ver anulación
                    </Button>
                  </div>
                </div>
              )}
            </section>
          </>
        )}
      </div>
    </>
  )
}
