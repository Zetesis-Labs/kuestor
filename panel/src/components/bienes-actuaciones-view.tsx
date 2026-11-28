import { useCallback, useEffect, useState } from "react"

import { useArchive } from "@/components/archive"
import { useAcceso } from "@/components/sesion"
import { SinConsultaLroe } from "@/components/sin-consulta-lroe"
import { Alert, AlertDescription } from "@/components/ui/alert"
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
import { formatDate } from "@/lib/text"
import type { YearSummary } from "@/lib/types"

type Operacion = "A00" | "M00" | "AN0"
type CampoBien = {
  nombre: string
  etiqueta: string
  tipo: "texto" | "fecha" | "importe" | "porcentaje" | "opcion"
  obligatorio: boolean
  opciones?: Record<string, string>
  editable?: boolean
}
type Anotacion = {
  subcapitulo: string
  clave: string
  referencia: string
  estado: string
  huella: string
  campos: Record<string, string>
  facturas?: { clave: string; titulo: string; ejercicio: string }[]
}
type Consulta = {
  ejercicio: string
  consulta: string
  anotaciones: Anotacion[]
  campos: Record<string, CampoBien[]>
  operaciones: Record<string, Operacion[]>
}
type Resultado = {
  semillas: { carpeta: string }[]
  expediente: { carpeta: string }
}
type Seleccion = { subcapitulo: string; operacion: Operacion; clave?: string }

const SUBCAPITULOS = ["3.1", "3.2", "3.3", "3.4"]
const OPERACION: Record<Operacion, string> = {
  A00: "Alta",
  M00: "Modificación",
  AN0: "Anulación",
}

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function normalizarValor(campo: CampoBien, valor: string) {
  const texto = valor.trim()
  if (texto === "" || (campo.tipo !== "importe" && campo.tipo !== "porcentaje"))
    return texto
  const decimal = texto.replace(",", ".")
  const partes = /^(-?\d{1,12})(?:\.(\d{1,2}))?$/.exec(decimal)
  return partes ? `${partes[1]}.${(partes[2] ?? "").padEnd(2, "0")}` : texto
}

function valorValido(campo: CampoBien, valor: string) {
  if (valor === "") return !campo.obligatorio
  if (campo.tipo === "importe") return /^-?\d{1,12}\.\d{2}$/.test(valor)
  if (campo.tipo === "porcentaje") return /^\d{1,3}\.\d{2}$/.test(valor)
  if (campo.tipo === "fecha") {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(valor)) return false
    const fecha = new Date(`${valor}T12:00:00Z`)
    return (
      !Number.isNaN(fecha.getTime()) &&
      fecha.toISOString().slice(0, 10) === valor
    )
  }
  if (campo.tipo === "opcion" && campo.opciones) return valor in campo.opciones
  return true
}

export function BienesActuacionesView({ year }: { year: YearSummary }) {
  const { location, fijarElemento } = useArchive()
  const [data, setData] = useState<Consulta | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [sinConsulta, setSinConsulta] = useState(false)
  const [subcapituloElegido, setSubcapituloElegido] = useState("3.1")
  const [seleccionElegida, setSeleccionElegida] = useState<Seleccion | null>(
    null
  )
  const recargar = useCallback(async () => {
    try {
      const actual = await fetchJson<Consulta>(`lroe/bienes/${year.ejercicio}`)
      setData(actual)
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
    fetchJson<Consulta>(`lroe/bienes/${year.ejercicio}`)
      .then((actual) => {
        setData(actual)
        setError(null)
        setSinConsulta(false)
      })
      .catch((reason: unknown) => {
        setError(mensaje(reason))
        setSinConsulta(esSinConsultaLroe(reason))
      })
  }, [year.ejercicio])

  const enfocada = data?.anotaciones.find(
    (item) => item.clave === location.elemento
  )
  const seleccion =
    seleccionElegida ??
    (enfocada
      ? {
          subcapitulo: enfocada.subcapitulo,
          clave: enfocada.clave,
          operacion: "M00" as const,
        }
      : null)
  const subcapitulo = enfocada?.subcapitulo ?? subcapituloElegido

  return (
    <section className="flex flex-col gap-4">
      <div>
        <h2 className="font-medium">Actuaciones de bienes en el LROE</h2>
        <p className="text-sm text-muted-foreground">
          Consulta y prepara altas, modificaciones y anulaciones de los
          subcapítulos 3.1 a 3.4. Preparar conserva el expediente; no realiza
          ningún envío.
        </p>
      </div>
      {sinConsulta && !data ? (
        <SinConsultaLroe
          ejercicio={year.ejercicio}
          que="Los bienes de inversión del capítulo 3"
        />
      ) : (
        error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )
      )}
      {sinConsulta && !data ? null : !data ? (
        <Skeleton className="h-40 w-full" />
      ) : (
        <>
          <p className="text-sm text-muted-foreground">
            Última consulta: {momentoDeConsulta(data.consulta)}. Los campos e
            importes vacíos no se infieren de otras fuentes.
          </p>
          <div className="flex flex-wrap gap-2">
            {SUBCAPITULOS.map((sub) => (
              <Button
                type="button"
                key={sub}
                variant={sub === subcapitulo ? "default" : "outline"}
                onClick={() => {
                  fijarElemento(null)
                  setSubcapituloElegido(sub)
                  setSeleccionElegida(null)
                }}
              >
                Subcapítulo {sub}
              </Button>
            ))}
          </div>
          <AccionAlta
            subcapitulo={subcapitulo}
            operaciones={data.operaciones[subcapitulo] ?? []}
            onClick={() => {
              fijarElemento(null)
              setSeleccionElegida({ subcapitulo, operacion: "A00" })
            }}
          />
          <TablaBienes
            anotaciones={data.anotaciones.filter(
              (item) => item.subcapitulo === subcapitulo
            )}
            onSelect={(item) => {
              fijarElemento(null)
              setSeleccionElegida({
                subcapitulo: item.subcapitulo,
                clave: item.clave,
                operacion: "M00",
              })
            }}
          />
          <Sheet
            open={seleccion !== null}
            onOpenChange={(open) => {
              if (!open) {
                fijarElemento(null)
                setSeleccionElegida(null)
              }
            }}
          >
            <SheetContent className="gap-0 overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-2xl">
              {seleccion && (
                <FormularioBien
                  key={`${seleccion.subcapitulo}|${seleccion.clave ?? "nueva"}|${seleccion.operacion}`}
                  ejercicio={data.ejercicio}
                  seleccion={seleccion}
                  anotacion={
                    data.anotaciones.find(
                      (item) =>
                        item.clave === seleccion.clave &&
                        item.subcapitulo === seleccion.subcapitulo
                    ) ?? null
                  }
                  descriptores={data.campos[seleccion.subcapitulo] ?? []}
                  operaciones={data.operaciones[seleccion.subcapitulo] ?? []}
                  onOperacion={(operacion) => {
                    fijarElemento(null)
                    setSeleccionElegida({ ...seleccion, operacion })
                  }}
                  recargar={recargar}
                />
              )}
            </SheetContent>
          </Sheet>
        </>
      )}
    </section>
  )
}

function AccionAlta({
  subcapitulo,
  operaciones,
  onClick,
}: {
  subcapitulo: string
  operaciones: Operacion[]
  onClick: () => void
}) {
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  if (!rol || rol === "lectura" || !operaciones.includes("A00")) return null
  return (
    <Button type="button" className="self-start" onClick={onClick}>
      Preparar alta del {subcapitulo}
    </Button>
  )
}

function TablaBienes({
  anotaciones,
  onSelect,
}: {
  anotaciones: Anotacion[]
  onSelect: (item: Anotacion) => void
}) {
  if (anotaciones.length === 0)
    return (
      <p className="text-sm text-muted-foreground">
        No hay anotaciones de este subcapítulo en la última consulta.
      </p>
    )
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Referencia</TableHead>
          <TableHead>Fecha de operación</TableHead>
          <TableHead>Descripción</TableHead>
          <TableHead>Estado</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {anotaciones.map((item) => (
          <TableRow
            key={item.clave}
            className="cursor-pointer"
            onClick={() => onSelect(item)}
          >
            <TableCell className="font-mono">{item.referencia}</TableCell>
            <TableCell>
              {formatDate(item.campos.FechaOperacion ?? "")}
            </TableCell>
            <TableCell>
              {item.campos["DatosBien/Otro/DescripcionAdicional"] ??
                item.campos.ReferenciaBienOriginal ??
                item.campos.DescripcionMotivoBaja ??
                "—"}
            </TableCell>
            <TableCell>
              <Badge
                variant={item.estado === "Anulado" ? "outline" : "secondary"}
              >
                {item.estado}
              </Badge>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

function FormularioBien({
  ejercicio,
  seleccion,
  anotacion,
  descriptores,
  operaciones,
  onOperacion,
  recargar,
}: {
  ejercicio: string
  seleccion: Seleccion
  anotacion: Anotacion | null
  descriptores: CampoBien[]
  operaciones: Operacion[]
  onOperacion: (operacion: Operacion) => void
  recargar: () => Promise<boolean>
}) {
  const { ir, navigate } = useArchive()
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const escribible = !!rol && rol !== "lectura"
  const vigente =
    anotacion?.estado === "Correcto" ||
    anotacion?.estado === "AceptadoConErrores"
  const [cambios, setCambios] = useState<Record<string, string>>({})
  const [nota, setNota] = useState("")
  const [revisando, setRevisando] = useState(false)
  const [preparando, setPreparando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [recuperable, setRecuperable] = useState(false)
  const [hecho, setHecho] = useState<Resultado | null>(null)
  const [nombre, setNombre] = useState(
    () =>
      `bien-${seleccion.subcapitulo.replace(".", "")}-${seleccion.operacion.toLowerCase()}-${ejercicio}-${crypto.randomUUID().slice(0, 10)}`
  )
  const accion = seleccion.operacion
  const entrada = Object.fromEntries(
    descriptores.map((campo) => [
      campo.nombre,
      cambios[campo.nombre] ?? anotacion?.campos[campo.nombre] ?? "",
    ])
  )
  const normalizados = Object.fromEntries(
    descriptores.map((campo) => [
      campo.nombre,
      normalizarValor(campo, entrada[campo.nombre]),
    ])
  )
  const editables = descriptores.filter(
    (campo) => accion === "A00" || campo.editable !== false
  )
  const invalidos =
    accion === "AN0"
      ? []
      : editables.filter(
          (campo) =>
            (accion === "A00" || cambios[campo.nombre] !== undefined) &&
            !valorValido(campo, normalizados[campo.nombre])
        )
  const modificados = editables.filter(
    (campo) =>
      cambios[campo.nombre] !== undefined &&
      normalizados[campo.nombre] !==
        normalizarValor(campo, anotacion?.campos[campo.nombre] ?? "")
  )
  const valido =
    escribible &&
    descriptores.length > 0 &&
    operaciones.includes(accion) &&
    (accion === "A00" || (!!anotacion && vigente && !!anotacion.huella)) &&
    nota.trim() !== "" &&
    invalidos.length === 0 &&
    (accion !== "M00" || modificados.length > 0)

  const preparar = async () => {
    if (!valido) return
    setPreparando(true)
    setFallo(null)
    setRecuperable(false)
    setHecho(null)
    const campos =
      accion === "AN0"
        ? {}
        : accion === "M00"
          ? Object.fromEntries(
              modificados.map((campo) => [
                campo.nombre,
                normalizados[campo.nombre],
              ])
            )
          : Object.fromEntries(
              editables
                .filter((campo) => normalizados[campo.nombre] !== "")
                .map((campo) => [campo.nombre, normalizados[campo.nombre]])
            )
    try {
      setHecho(
        await postJson<Resultado>("lroe/preparar", {
          tipo: "bien",
          nombre,
          ejercicio,
          subcapitulo: seleccion.subcapitulo,
          operacion: accion,
          ...(anotacion
            ? { clave: anotacion.clave, huella: anotacion.huella }
            : {}),
          campos,
          nota: nota.trim(),
        })
      )
      setNombre(
        `bien-${seleccion.subcapitulo.replace(".", "")}-${accion.toLowerCase()}-${ejercicio}-${crypto.randomUUID().slice(0, 10)}`
      )
      setRevisando(false)
    } catch (error) {
      setFallo(mensaje(error))
      setRecuperable(error instanceof ApiError && error.status === 500)
      if (error instanceof ApiError && error.status === 409) {
        setRevisando(false)
        await recargar()
      }
    } finally {
      setPreparando(false)
    }
  }

  return (
    <>
      <SheetHeader className="border-b">
        <SheetTitle>
          {OPERACION[accion]} de bien · {seleccion.subcapitulo}
        </SheetTitle>
        <SheetDescription>
          {anotacion
            ? `Referencia ${anotacion.referencia} · ${anotacion.estado}`
            : "Nueva anotación"}
          . La identidad de una anotación existente permanece fija.
        </SheetDescription>
      </SheetHeader>
      <div className="flex flex-col gap-4 p-4 text-sm">
        {anotacion && (
          <dl className="grid grid-cols-2 gap-2 rounded-lg border p-3">
            <div>
              <dt className="text-muted-foreground">Referencia</dt>
              <dd className="font-mono">{anotacion.referencia}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Estado LROE</dt>
              <dd>{anotacion.estado}</dd>
            </div>
          </dl>
        )}
        {seleccion.subcapitulo !== "3.1" && (
          <p className="text-muted-foreground">
            El bien debe estar dado de alta en el 3.1 de este ejercicio. Si
            viene de otro año, incorpora su alta y revisa los datos de
            amortización antes de continuar.
          </p>
        )}
        {anotacion?.facturas && anotacion.facturas.length > 0 && (
          <div className="flex flex-col gap-1">
            <h3 className="font-medium">Facturas relacionadas</h3>
            {anotacion.facturas.map((factura) => (
              <Button
                key={factura.clave}
                type="button"
                variant="link"
                className="h-auto justify-start p-0"
                onClick={() =>
                  ir({
                    ejercicio: Number(factura.ejercicio),
                    pagina: "libro",
                    seccion: "ajustes",
                    elemento: factura.clave,
                  })
                }
              >
                {factura.titulo}
              </Button>
            ))}
          </div>
        )}
        {anotacion && !vigente && (
          <p role="alert" className="text-destructive">
            Esta anotación no está vigente. La última consulta no permite
            modificarla ni anularla.
          </p>
        )}
        {escribible && (
          <div className="flex flex-wrap gap-2">
            {operaciones
              .filter((op) => op !== "A00" && anotacion)
              .map((op) => (
                <Button
                  key={op}
                  type="button"
                  variant={accion === op ? "default" : "outline"}
                  onClick={() => onOperacion(op)}
                >
                  {OPERACION[op]}
                </Button>
              ))}
          </div>
        )}
        {accion !== "AN0" && (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {descriptores.map((campo) => {
              const fijo =
                !escribible ||
                (anotacion !== null && !vigente) ||
                (accion !== "A00" && campo.editable === false)
              const valor = entrada[campo.nombre]
              return (
                <label key={campo.nombre} className="flex flex-col gap-1">
                  {campo.etiqueta}
                  {campo.obligatorio && !fijo ? " *" : ""}
                  {fijo ? (
                    <span className="rounded-lg border bg-muted/30 px-3 py-2">
                      {valor || "—"}
                    </span>
                  ) : campo.tipo === "opcion" && campo.opciones ? (
                    <select
                      className="h-9 rounded-lg border border-input bg-transparent px-2"
                      value={valor}
                      onChange={(event) => {
                        setCambios((actual) => ({
                          ...actual,
                          [campo.nombre]: event.target.value,
                        }))
                        setRevisando(false)
                        setHecho(null)
                      }}
                    >
                      <option value="">Elegir…</option>
                      {Object.entries(campo.opciones).map(([clave, texto]) => (
                        <option key={clave} value={clave}>
                          {texto}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <Input
                      type={campo.tipo === "fecha" ? "date" : "text"}
                      inputMode={
                        campo.tipo === "importe" || campo.tipo === "porcentaje"
                          ? "decimal"
                          : "text"
                      }
                      value={valor}
                      onChange={(event) => {
                        setCambios((actual) => ({
                          ...actual,
                          [campo.nombre]: event.target.value,
                        }))
                        setRevisando(false)
                        setHecho(null)
                      }}
                    />
                  )}
                </label>
              )
            })}
          </div>
        )}
        {invalidos.length > 0 && (
          <p role="alert" className="text-destructive">
            Revisa los campos obligatorios o su formato:{" "}
            {invalidos.map((campo) => campo.etiqueta).join(", ")}.
          </p>
        )}
        {accion === "M00" && modificados.length === 0 && (
          <p className="text-muted-foreground">No hay cambios que preparar.</p>
        )}
        {accion === "AN0" && (
          <p>
            Anular retira esta anotación del LROE. La evidencia original se
            conserva y las declaraciones ya presentadas no se rectifican.
          </p>
        )}
        <label className="flex flex-col gap-1">
          Motivo de la actuación (obligatorio)
          <Input
            aria-label="Motivo de la actuación"
            value={nota}
            onChange={(event) => {
              setNota(event.target.value)
              setRevisando(false)
              setHecho(null)
            }}
          />
        </label>
        {!escribible ? (
          <p>Tu acceso es de lectura; no puedes preparar expedientes.</p>
        ) : !revisando ? (
          <Button
            type="button"
            className="self-start"
            disabled={!valido}
            onClick={() => setRevisando(true)}
          >
            Revisar actuación
          </Button>
        ) : (
          <div className="flex flex-col gap-2 rounded-lg border bg-muted/30 p-3">
            <h3 className="font-medium">Revisión antes de preparar</h3>
            <p>
              {OPERACION[accion]} · {seleccion.subcapitulo} · ejercicio{" "}
              {ejercicio}
              {anotacion ? ` · ${anotacion.referencia}` : ""}
            </p>
            <ul className="list-disc pl-5">
              {(accion === "M00"
                ? modificados
                : accion === "AN0"
                  ? []
                  : editables.filter(
                      (campo) => normalizados[campo.nombre] !== ""
                    )
              ).map((campo) => (
                <li key={campo.nombre}>
                  {campo.etiqueta}:{" "}
                  {accion === "M00"
                    ? `${anotacion?.campos[campo.nombre] || "—"} → `
                    : ""}
                  {normalizados[campo.nombre] || "—"}
                </li>
              ))}
            </ul>
            <p>Motivo: {nota.trim()}</p>
            <p>
              Preparar conserva expedientes revisables y no envía nada a
              Hacienda.
            </p>
            <Button
              type="button"
              className="self-start"
              disabled={preparando || !valido}
              onClick={() => void preparar()}
            >
              {preparando ? "Preparando…" : "Preparar expediente"}
            </Button>
          </div>
        )}
        {fallo && (
          <p role="alert" className="text-destructive">
            {fallo}
            {recuperable &&
              " Reintenta con el mismo nombre: la preparación recupera el expediente si ya quedó guardado."}
          </p>
        )}
        {hecho && (
          <div className="flex flex-col gap-2">
            <p>
              Expedientes preparados, sin envío. Ensaya las semillas en orden y
              después la actuación en pruebas desde Envíos; solo el titular
              puede enviarla al LROE real.
            </p>
            <div className="flex flex-wrap gap-2">
              {hecho.semillas.map((semilla, indice) => (
                <Button
                  key={semilla.carpeta}
                  type="button"
                  variant="outline"
                  onClick={() => navigate("libro", "envios", semilla.carpeta)}
                >
                  Ver semilla {indice + 1}
                </Button>
              ))}
              <Button
                type="button"
                variant="outline"
                onClick={() =>
                  navigate("libro", "envios", hecho.expediente.carpeta)
                }
              >
                Ver actuación
              </Button>
            </div>
          </div>
        )}
      </div>
    </>
  )
}
