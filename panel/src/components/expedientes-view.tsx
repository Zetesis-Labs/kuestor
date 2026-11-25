import { useEffect, useState } from "react"

import { useArchive } from "@/components/archive"
import { Detalle } from "@/components/detalle"
import { useAcceso } from "@/components/sesion"
import { FichaImpuestoPeriodo } from "@/components/ficha-impuesto-periodo"
import { Termino } from "@/components/termino"
import { claveExpediente } from "@/lib/hoy"
import { useDetalle } from "@/hooks/use-detalle"
import { codigoDeclaracion, nombreDeclaracion } from "@/lib/nombres"

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Euros } from "@/components/status"
import { TONO_BADGE } from "@/components/tonos"
import { fetchJson, postJson } from "@/lib/api"
import { obligadoActivo } from "@/lib/acceso"
import {
  agruparPorEjercicio,
  cerrables,
  claveDeclaracion,
  diferenciaResultado,
  ESTADOS,
  etiquetaEstado,
  puedeCerrar,
  puedeReabrir,
  resumen,
  resumenSiguiente,
  sustituirExpediente,
  textoQuedan,
  tonoEstado,
  type Expediente,
  type Expedientes,
} from "@/lib/expedientes"
import { formatDate } from "@/lib/text"

export function ExpedientesView() {
  const [revision, setRevision] = useState(0)
  const [{ data, error }, setResultado] = useState<{
    data: Expedientes | null
    error: string | null
  }>({ data: null, error: null })

  useEffect(() => {
    let activo = true
    fetchJson<Expedientes>("expedientes")
      .then((datos) => {
        if (activo) setResultado({ data: datos, error: null })
      })
      .catch((causa: unknown) => {
        if (activo)
          setResultado({
            data: null,
            error: causa instanceof Error ? causa.message : String(causa),
          })
      })
    return () => {
      activo = false
    }
  }, [revision])

  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold">Expediente por declaración</h2>
      {error ? (
        <Alert variant="destructive">
          <AlertTitle>No se han podido cargar los expedientes</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : !data ? (
        <Skeleton className="h-24 w-full" />
      ) : (
        <Contenido
          datos={data}
          revision={revision}
          onCambio={() => setRevision((n) => n + 1)}
        />
      )}
    </section>
  )
}

function Contenido({
  datos,
  revision,
  onCambio,
}: {
  datos: Expedientes
  revision: number
  onCambio: () => void
}) {
  const { location, fijarElemento } = useArchive()
  const [conCifras, setConCifras] = useDetalle("expedientes-cifras")
  const [local, setLocal] = useState<{
    origen: Expedientes
    lista: Expediente[]
  } | null>(null)
  const lista = local?.origen === datos ? local.lista : datos.expedientes
  const abierto = location.elemento
  const cuenta = resumen(lista)
  const grupos = agruparPorEjercicio(lista)
  const claveDirecta = claveDeclaracion(abierto)
  const seleccionado = lista.find((e) => claveExpediente(e) === abierto)
  const claveFicha = seleccionado
    ? {
        modelo: seleccionado.modelo,
        ejercicio: seleccionado.ejercicio,
        periodo: seleccionado.periodo,
      }
    : claveDirecta

  return (
    <div className="flex flex-col gap-4">
      {datos.avisos.length > 0 && (
        <Alert>
          <AlertDescription>
            {datos.avisos.map((aviso) => (
              <span key={aviso} className="block">
                {aviso}
              </span>
            ))}
          </AlertDescription>
        </Alert>
      )}
      {claveFicha && (
        <div className="space-y-3">
          <Button variant="outline" onClick={() => fijarElemento(null)}>
            Volver a la lista
          </Button>
          <FichaImpuestoPeriodo
            key={abierto}
            clave={claveFicha}
            expediente={seleccionado}
            revision={revision}
            decision={
              seleccionado ? (
                <Decision
                  e={seleccionado}
                  alDecidir={(actualizado) =>
                    setLocal({
                      origen: datos,
                      lista: sustituirExpediente(lista, actualizado),
                    })
                  }
                />
              ) : undefined
            }
            onCambio={onCambio}
          />
        </div>
      )}
      {!claveFicha &&
        (lista.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No hay expedientes que mostrar.
          </p>
        ) : (
          <>
            <div className="flex flex-wrap gap-2">
              {ESTADOS.filter((estado) => cuenta[estado] > 0).map((estado) => (
                <Badge
                  key={estado}
                  variant="outline"
                  className={TONO_BADGE[tonoEstado(estado)]}
                >
                  {etiquetaEstado(estado)}: {cuenta[estado]}
                </Badge>
              ))}
            </div>
            <div className="flex flex-wrap items-start justify-between gap-2">
              <CerrarExpedientes expedientes={lista} onCambio={onCambio} />
              <Button
                variant="ghost"
                size="sm"
                onClick={() => setConCifras(!conCifras)}
              >
                {conCifras
                  ? "Ocultar cifras y detalle"
                  : "Ver cifras y detalle"}
              </Button>
            </div>
            {grupos.map((grupo) => (
              <div key={grupo.ejercicio} className="flex flex-col gap-2">
                <h3 className="text-base font-medium">{grupo.ejercicio}</h3>
                <Tabla
                  expedientes={grupo.expedientes}
                  abierto={abierto}
                  conCifras={conCifras}
                  alAbrir={(clave) => fijarElemento(clave)}
                />
              </div>
            ))}
          </>
        ))}
      {!claveFicha && (datos.criterio || datos.criterio_decisiones) && (
        <Detalle
          clave="expedientes-criterio"
          titulo="Cómo se deduce el estado de cada declaración"
        >
          <div className="flex flex-col gap-2 text-xs text-muted-foreground">
            {datos.criterio && <p>{datos.criterio}</p>}
            {datos.criterio_decisiones && <p>{datos.criterio_decisiones}</p>}
          </div>
        </Detalle>
      )}
    </div>
  )
}

function Tabla({
  expedientes,
  abierto,
  conCifras,
  alAbrir,
}: {
  expedientes: Expediente[]
  abierto: string | null
  conCifras: boolean
  alAbrir: (clave: string) => void
}) {
  return (
    <>
      <ul className="flex flex-col divide-y rounded-lg border md:hidden">
        {expedientes.map((e) => (
          <li key={claveExpediente(e)}>
            <button
              type="button"
              className={`flex w-full flex-col gap-1 px-3 py-2.5 text-left ${abierto === claveExpediente(e) ? "bg-muted/40" : ""}`}
              onClick={() => alAbrir(claveExpediente(e))}
            >
              <span className="flex flex-wrap items-center justify-between gap-2">
                <span className="font-medium">{nombreDeclaracion(e)}</span>
                <Badge
                  variant="outline"
                  className={TONO_BADGE[tonoEstado(e.estado)]}
                >
                  {etiquetaEstado(e.estado)}
                </Badge>
              </span>
              <span className="text-sm">
                {conCifras ? e.siguiente : resumenSiguiente(e.siguiente)}
              </span>
              <span className="text-xs text-muted-foreground">
                Plazo {formatDate(e.plazo_fin)}, {textoQuedan(e.dias)} ·{" "}
                {codigoDeclaracion(e)}
              </span>
            </button>
          </li>
        ))}
      </ul>
      <div className="hidden md:block">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Declaración</TableHead>
              <TableHead>Plazo</TableHead>
              <TableHead>Estado</TableHead>
              {conCifras && (
                <>
                  <TableHead className="text-right">
                    <Termino clave="saldo_declarado">Declarado</Termino>
                  </TableHead>
                  <TableHead className="text-right">
                    <Termino clave="segun_el_libro">Libro</Termino>
                  </TableHead>
                  <TableHead className="text-right">Diferencia</TableHead>
                  <TableHead>Justificante</TableHead>
                </>
              )}
              <TableHead>Qué falta</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {expedientes.map((e) => (
              <Fila
                key={claveExpediente(e)}
                e={e}
                abierto={abierto === claveExpediente(e)}
                conCifras={conCifras}
                alAbrir={() => alAbrir(claveExpediente(e))}
              />
            ))}
          </TableBody>
        </Table>
      </div>
    </>
  )
}

function Fila({
  e,
  abierto,
  conCifras,
  alAbrir,
}: {
  e: Expediente
  abierto: boolean
  conCifras: boolean
  alAbrir: () => void
}) {
  const tono = tonoEstado(e.estado)
  return (
    <TableRow
      className={`${tono === "rojo" ? "bg-destructive/5" : ""} ${abierto ? "bg-muted/40" : ""}`}
    >
      <TableCell className="whitespace-normal">
        <Button
          variant="link"
          className="h-auto p-0 text-left font-medium whitespace-normal"
          onClick={alAbrir}
          aria-label={`Abrir ficha ${e.modelo} ${e.periodo} ${e.ejercicio}`}
        >
          {nombreDeclaracion(e)}
        </Button>
        <span className="block font-mono text-xs text-muted-foreground">
          {codigoDeclaracion(e)}
        </span>
      </TableCell>
      <TableCell>
        {formatDate(e.plazo_fin)}
        <span className="block text-xs text-muted-foreground">
          {textoQuedan(e.dias)}
        </span>
      </TableCell>
      <TableCell className="whitespace-normal">
        <Badge variant="outline" className={TONO_BADGE[tono]}>
          {etiquetaEstado(e.estado)}
        </Badge>
        {e.cierre_desfasado && (
          <Badge variant="outline" className={`ml-1 ${TONO_BADGE.ambar}`}>
            Cierre desfasado
          </Badge>
        )}
        {conCifras && e.decision === "cerrado" && (
          <span className="mt-1 block text-xs text-muted-foreground">
            {e.nota_decision && (
              <span className="block">{e.nota_decision}</span>
            )}
            <span className="block">
              deducido: {etiquetaEstado(e.estado_derivado)}
            </span>
          </span>
        )}
      </TableCell>
      {conCifras && (
        <>
          <TableCell className="text-right">
            <Euros value={e.resultado_declarado} />
          </TableCell>
          <TableCell className="text-right">
            <Euros value={e.resultado_libro} />
          </TableCell>
          <TableCell className="text-right">
            <Euros value={diferenciaResultado(e)} />
          </TableCell>
          <TableCell className="font-mono text-xs">
            {e.registro || "—"}
            {e.fecha_presentacion && (
              <span
                className={`block font-sans ${e.fuera_de_plazo ? "font-medium text-destructive" : "text-muted-foreground"}`}
              >
                {formatDate(e.fecha_presentacion.slice(0, 10))}
                {e.fuera_de_plazo ? " · fuera de plazo" : ""}
              </span>
            )}
          </TableCell>
        </>
      )}
      <TableCell className="max-w-md text-sm whitespace-normal">
        {conCifras ? e.siguiente : resumenSiguiente(e.siguiente)}
      </TableCell>
    </TableRow>
  )
}

function Decision({
  e,
  alDecidir,
}: {
  e: Expediente
  alDecidir: (actualizado: Expediente) => void
}) {
  const { sesion } = useAcceso()
  const titular = obligadoActivo(sesion)?.rol === "titular"
  const [abierto, setAbierto] = useState(false)
  const [nota, setNota] = useState("")
  const [enviando, setEnviando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const cerrando = puedeCerrar(e)
  const notaVacia = nota.trim() === ""

  if (!titular) return null

  function cancelar() {
    setAbierto(false)
    setNota("")
    setFallo(null)
  }

  async function enviar() {
    setEnviando(true)
    setFallo(null)
    try {
      const actualizado = await postJson<Expediente>("expedientes/decidir", {
        modelo: e.modelo,
        ejercicio: e.ejercicio,
        periodo: e.periodo,
        estado: cerrando ? "cerrado" : "abierto",
        nota: nota.trim(),
      })
      alDecidir(actualizado)
      cancelar()
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
    } finally {
      setEnviando(false)
    }
  }

  if (!abierto) {
    return (
      <div className="mt-1">
        {(puedeCerrar(e) || puedeReabrir(e)) && (
          <Button variant="outline" size="xs" onClick={() => setAbierto(true)}>
            {cerrando
              ? e.cierre_desfasado
                ? "Confirmar cierre"
                : "Cerrar"
              : "Reabrir"}
          </Button>
        )}
      </div>
    )
  }

  return (
    <form
      className="mt-2 flex flex-col gap-2"
      onSubmit={(evento) => {
        evento.preventDefault()
        if (cerrando && notaVacia) return
        void enviar()
      }}
    >
      {cerrando && (
        <p className="text-sm text-muted-foreground">
          Al cerrar este expediente confirmas que presentaste la declaración
          de este período. Explica tu decisión en la nota.
        </p>
      )}
      <Input
        value={nota}
        onChange={(evento) => setNota(evento.target.value)}
        placeholder={cerrando ? "Nota obligatoria" : "Nota (opcional)"}
        aria-label={cerrando ? "Nota del cierre" : "Nota de la reapertura"}
        aria-required={cerrando}
        autoFocus
        disabled={enviando}
      />
      {fallo && <p className="text-xs text-destructive">{fallo}</p>}
      <div className="flex gap-2">
        <Button
          type="submit"
          size="xs"
          disabled={enviando || (cerrando && notaVacia)}
        >
          {cerrando ? "Cerrar expediente" : "Reabrir expediente"}
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="xs"
          onClick={cancelar}
          disabled={enviando}
        >
          Cancelar
        </Button>
      </div>
    </form>
  )
}

type RespuestaEnBloque = {
  decididos: number
  omitidos: { clave: string; motivo: string }[]
}

function CerrarExpedientes({
  expedientes,
  onCambio,
}: {
  expedientes: Expediente[]
  onCambio: () => void
}) {
  const { sesion } = useAcceso()
  const titular = obligadoActivo(sesion)?.rol === "titular"
  const candidatos = cerrables(expedientes)
  const [abierto, setAbierto] = useState(false)
  const [seleccionados, setSeleccionados] = useState<Set<string>>(new Set())
  const [nota, setNota] = useState("")
  const [enviando, setEnviando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<RespuestaEnBloque | null>(null)
  const elegidos = candidatos.filter((e) =>
    seleccionados.has(claveExpediente(e))
  )

  if (!titular || (candidatos.length === 0 && !hecho)) return null

  async function enviar() {
    setEnviando(true)
    setFallo(null)
    try {
      const respuesta = await postJson<RespuestaEnBloque>(
        "expedientes/decidir-bloque",
        {
          expedientes: elegidos.map((e) => ({
            modelo: e.modelo,
            ejercicio: e.ejercicio,
            periodo: e.periodo,
          })),
          estado: "cerrado",
          nota: nota.trim(),
        }
      )
      setHecho(respuesta)
      setAbierto(false)
      setNota("")
      setSeleccionados(new Set())
      onCambio()
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
      onCambio()
    } finally {
      setEnviando(false)
    }
  }

  if (!abierto) {
    return (
      <div className="flex flex-col gap-1">
        {hecho && (
          <p className="text-sm text-muted-foreground">
            {hecho.decididos === 1
              ? "1 expediente cerrado."
              : `${hecho.decididos} expedientes cerrados.`}
            {hecho.omitidos.map((o) => (
              <span key={o.clave} className="block">
                {o.clave}: {o.motivo}
              </span>
            ))}
          </p>
        )}
        {candidatos.length > 0 && (
          <Button
            variant="outline"
            size="sm"
            className="w-fit"
            onClick={() => {
              setHecho(null)
              setSeleccionados(new Set())
              setAbierto(true)
            }}
          >
            Cerrar expedientes ({candidatos.length})
          </Button>
        )}
      </div>
    )
  }

  return (
    <form
      className="flex flex-col gap-3 rounded-md border p-3"
      onSubmit={(evento) => {
        evento.preventDefault()
        if (nota.trim() === "" || elegidos.length === 0) return
        void enviar()
      }}
    >
      <p className="text-sm">
        Un <Termino clave="expediente_cerrado">expediente cerrado</Termino> da
        por buena la declaración de cada período que elijas. Al cerrarlo con
        una nota, confirmas que la presentaste y deja de pedir el justificante.
        Sus diferencias con el libro dejan de pedir decisión mientras el
        resultado según el libro no cambie.
      </p>
      <ul className="flex flex-col gap-1 text-sm">
        {candidatos.map((e) => {
          const clave = claveExpediente(e)
          return (
            <li key={clave}>
              <label className="flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={seleccionados.has(clave)}
                  disabled={enviando}
                  onChange={(evento) => {
                    const siguiente = new Set(seleccionados)
                    if (evento.target.checked) siguiente.add(clave)
                    else siguiente.delete(clave)
                    setSeleccionados(siguiente)
                  }}
                />
                <span className="font-medium">
                  {e.modelo} · {e.periodo} {e.ejercicio}
                </span>
                <span className="text-muted-foreground">
                  {etiquetaEstado(e.estado)}
                  {e.cierre_desfasado ? " · cierre desfasado" : ""}
                </span>
              </label>
            </li>
          )
        })}
      </ul>
      <Input
        value={nota}
        onChange={(evento) => setNota(evento.target.value)}
        placeholder="Nota obligatoria: por qué confirmas estas presentaciones"
        aria-label="Nota del cierre"
        aria-required
        disabled={enviando}
      />
      {fallo && <p className="text-xs text-destructive">{fallo}</p>}
      <div className="flex gap-2">
        <Button
          type="submit"
          size="sm"
          disabled={enviando || nota.trim() === "" || elegidos.length === 0}
        >
          Confirmar presentación de{" "}
          {elegidos.length === 1
            ? "1 expediente"
            : `${elegidos.length} expedientes`}
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={() => setAbierto(false)}
          disabled={enviando}
        >
          Cancelar
        </Button>
      </div>
    </form>
  )
}
