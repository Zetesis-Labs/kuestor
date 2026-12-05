import { useEffect, useRef, useState } from "react"
import { FileText, Plus, Upload } from "lucide-react"

import { useArchive } from "@/components/archive"
import { useAcceso } from "@/components/sesion"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { InterpretacionDocumento } from "@/components/interpretacion-documento"
import { clearCache, fetchJson, fileUrl, postJson, SIN_SESION } from "@/lib/api"
import { obligadoActivo } from "@/lib/acceso"
import { formatEuros } from "@/lib/importes"
import { cuerpoSubida, type RespuestaSubida } from "@/lib/subida"
import {
  facturaParaGuardar,
  facturaDesdeEntrada,
  facturaVacia,
  lineaVacia,
  resumenRecibida,
  type FacturaEntrada,
  type FacturaRecibida,
  type Rectificativa,
} from "@/lib/recibidas"
import type { YearSummary } from "@/lib/types"

const CAMPO = "flex flex-col gap-1 text-sm"
const SELECT =
  "h-9 w-full rounded-md border border-input bg-transparent px-2 text-sm"

const CLAVES = [
  ["01", "01 · Régimen general"],
  ["02", "02 · Agricultura, ganadería y pesca"],
  ["03", "03 · Bienes usados"],
  ["04", "04 · Oro de inversión"],
  ["05", "05 · Agencias de viajes"],
  ["07", "07 · Criterio de caja"],
  ["08", "08 · IPSI o IGIC"],
  ["09", "09 · Intracomunitaria"],
  ["12", "12 · Arrendamiento de local"],
  ["13", "13 · Importación sin DUA"],
  ["19", "19 · Agricultura, ganadería y pesca"],
]

const TIPOS = [
  ["F1", "F1 · Factura ordinaria"],
  ["F2", "F2 · Factura simplificada"],
  ["F3", "F3 · Sustitución de simplificada"],
  ["F4", "F4 · Asiento resumen"],
  ["F5", "F5 · Importación con DUA"],
  ["F6", "F6 · Otro justificante"],
  ["LC", "LC · Liquidación complementaria"],
]

function errorTexto(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function Campo({
  etiqueta,
  valor,
  cambiar,
  tipo = "text",
  ayuda,
}: {
  etiqueta: string
  valor: string
  cambiar: (valor: string) => void
  tipo?: string
  ayuda?: string
}) {
  return (
    <label className={CAMPO}>
      <span>{etiqueta}</span>
      <Input
        aria-label={etiqueta}
        type={tipo}
        value={valor}
        onChange={(event) => cambiar(event.target.value)}
      />
      {ayuda && <span className="text-xs text-muted-foreground">{ayuda}</span>}
    </label>
  )
}

function Eleccion({
  etiqueta,
  valor,
  cambiar,
  opciones,
}: {
  etiqueta: string
  valor: string
  cambiar: (valor: string) => void
  opciones: string[][]
}) {
  return (
    <label className={CAMPO}>
      <span>{etiqueta}</span>
      <select
        aria-label={etiqueta}
        className={SELECT}
        value={valor}
        onChange={(event) => cambiar(event.target.value)}
      >
        <option value="">Elegir…</option>
        {opciones.map(([codigo, texto]) => (
          <option key={codigo} value={codigo}>
            {texto}
          </option>
        ))}
        {valor && !opciones.some(([codigo]) => codigo === valor) && (
          <option value={valor}>{valor}</option>
        )}
      </select>
    </label>
  )
}

function opcionesDe(
  revision: Record<string, Record<string, string>>,
  campo: string
): string[][] {
  return Object.entries(revision[campo] ?? {})
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([codigo, texto]) => [codigo, `${codigo} · ${texto}`])
}

export function RecibidasView({ year }: { year: YearSummary }) {
  const { navigate, refresh } = useArchive()
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const editable = !!rol && rol !== "lectura"
  const [entradas, setEntradas] = useState<FacturaEntrada[] | null>(null)
  const [activa, setActiva] = useState<FacturaEntrada | null>(null)
  const [factura, setFactura] = useState<FacturaRecibida>(facturaVacia)
  const [opciones, setOpciones] = useState<
    Record<string, Record<string, string>>
  >({})
  const [fichero, setFichero] = useState<File | null>(null)
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState("")
  const [aviso, setAviso] = useState("")
  const [modificada, setModificada] = useState(false)
  const [revisada, setRevisada] = useState(false)
  const selector = useRef<HTMLInputElement>(null)

  useEffect(() => {
    let vivo = true
    fetchJson<{
      facturas: FacturaEntrada[]
      opciones: Record<string, Record<string, string>>
    }>("lroe/recibidas")
      .then((respuesta) => {
        if (vivo) {
          setEntradas(respuesta.facturas)
          setOpciones(respuesta.opciones ?? {})
        }
      })
      .catch((reason: unknown) => {
        if (vivo) setError(errorTexto(reason))
      })
    return () => {
      vivo = false
    }
  }, [year.ejercicio])

  const elegir = (entrada: FacturaEntrada) => {
    if (ocupado) return
    if (activa?.ruta === entrada.ruta) return
    if (
      modificada &&
      !window.confirm("Hay cambios sin guardar. ¿Abrir otra factura?")
    )
      return
    setActiva(entrada)
    setFactura(facturaDesdeEntrada(entrada.factura))
    setModificada(false)
    setRevisada(false)
    setError("")
    setAviso("")
  }

  const cambiar = (campo: keyof FacturaRecibida, valor: string) => {
    setFactura((actual) => ({ ...actual, [campo]: valor }))
    setModificada(true)
    setRevisada(false)
  }

  const cambiarLinea = (indice: number, campo: string, valor: string) => {
    setFactura((actual) => ({
      ...actual,
      lineas: actual.lineas.map((linea, i) =>
        i === indice ? { ...linea, [campo]: valor } : linea
      ),
    }))
    setModificada(true)
    setRevisada(false)
  }

  const cambiarRectificativa = (campo: keyof Rectificativa, valor: string) => {
    setFactura((actual) => ({
      ...actual,
      rectificativa: { ...actual.rectificativa!, [campo]: valor },
    }))
    setModificada(true)
    setRevisada(false)
  }

  const subir = async () => {
    if (!fichero || !editable) return
    if (
      modificada &&
      !window.confirm("Hay cambios sin guardar. ¿Subir otra factura?")
    )
      return
    if (
      fichero.type !== "application/pdf" &&
      !fichero.name.toLowerCase().endsWith(".pdf")
    ) {
      setError("Selecciona un PDF de la factura.")
      return
    }
    setOcupado(true)
    setError("")
    setAviso("")
    try {
      const destino = `originales/facturas-recibidas/${crypto.randomUUID()}.pdf`
      const respuesta = await fetch("/ficheros/subir", {
        method: "POST",
        credentials: "same-origin",
        headers: { "X-Archivo-Panel": "1" },
        body: cuerpoSubida(destino, fichero),
      })
      if (respuesta.status === 401) window.dispatchEvent(new Event(SIN_SESION))
      if (!respuesta.ok)
        throw new Error(
          (await respuesta.text()).trim() || `HTTP ${respuesta.status}`
        )
      const subida = (await respuesta.json()) as RespuestaSubida
      const lista = await fetchJson<{
        facturas: FacturaEntrada[]
        opciones: Record<string, Record<string, string>>
      }>("lroe/recibidas")
      setOpciones(lista.opciones ?? {})
      const nueva = lista.facturas.find(
        (item) => item.ruta === subida.ruta
      ) ?? {
        ruta: subida.ruta,
        sha256: subida.sha256,
        revision: "",
        ejercicio: "",
        factura: null,
        expediente: "",
        estado: "sin_revisar",
        clave: "",
      }
      setEntradas(
        lista.facturas.some((item) => item.ruta === subida.ruta)
          ? lista.facturas
          : [nueva, ...lista.facturas]
      )
      setActiva(nueva)
      setFactura(facturaVacia())
      setModificada(false)
      setRevisada(false)
      setFichero(null)
      if (selector.current) selector.current.value = ""
      setAviso(
        "PDF conservado como original. Completa la revisión y guarda el borrador."
      )
    } catch (reason) {
      setError(errorTexto(reason))
    } finally {
      setOcupado(false)
    }
  }

  const guardar = async (accion: "guardar" | "preparar") => {
    if (!activa || !editable) return
    setOcupado(true)
    setError("")
    setAviso("")
    try {
      const guardada = await postJson<FacturaEntrada>("lroe/recibidas", {
        accion,
        ruta: activa.ruta,
        sha256: activa.sha256,
        revision: activa.revision,
        ejercicio: String(year.ejercicio),
        factura: facturaParaGuardar(factura),
      })
      setActiva(guardada)
      setFactura(
        facturaDesdeEntrada(guardada.factura ?? facturaParaGuardar(factura))
      )
      setEntradas((actual) =>
        (actual ?? []).map((item) =>
          item.ruta === guardada.ruta ? guardada : item
        )
      )
      setModificada(false)
      setRevisada(false)
      clearCache()
      setAviso(
        accion === "preparar"
          ? "Expediente preparado. El PDF queda vinculado; aún no se ha enviado al LROE."
          : "Borrador guardado. Puedes retomarlo más tarde."
      )
    } catch (reason) {
      setError(errorTexto(reason))
    } finally {
      setOcupado(false)
    }
  }

  const visibles = (entradas ?? []).filter(
    (item) => !item.ejercicio || item.ejercicio === String(year.ejercicio)
  )
  const resumen = resumenRecibida(factura)
  const bloqueada = !!activa?.expediente && activa.estado !== "retirado"

  return (
    <section className="space-y-5">
      <p className="max-w-3xl text-sm text-muted-foreground">
        Guarda el PDF original, transcribe la factura y revisa los importes
        antes de preparar el alta en el libro 2.1. Preparar crea un expediente;
        el envío a Hacienda se hace después desde Envíos al LROE.
      </p>
      {error && (
        <Alert variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      {aviso && (
        <Alert>
          <AlertDescription>{aviso}</AlertDescription>
        </Alert>
      )}
      <Card>
        <CardContent className="flex flex-wrap items-end gap-3">
          <label className={CAMPO}>
            <span>PDF de factura recibida</span>
            <Input
              ref={selector}
              type="file"
              accept="application/pdf,.pdf"
              className="w-80"
              disabled={!editable || ocupado}
              onChange={(event) => setFichero(event.target.files?.[0] ?? null)}
            />
          </label>
          <Button
            type="button"
            disabled={!editable || !fichero || ocupado}
            onClick={() => void subir()}
          >
            <Upload /> Subir PDF
          </Button>
          {!editable && (
            <span className="text-sm text-muted-foreground">
              Tu acceso es de lectura.
            </span>
          )}
        </CardContent>
      </Card>
      <div className="grid gap-5 xl:grid-cols-[minmax(220px,280px)_minmax(0,1fr)]">
        <Card className="h-fit">
          <CardHeader>
            <CardTitle className="text-base">
              Facturas de {year.ejercicio}
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-1">
            {entradas === null ? (
              <p className="text-sm text-muted-foreground">
                Cargando facturas…
              </p>
            ) : visibles.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                Todavía no hay facturas recibidas.
              </p>
            ) : (
              visibles.map((entrada) => (
                <button
                  key={entrada.ruta}
                  type="button"
                  onClick={() => elegir(entrada)}
                  disabled={ocupado}
                  className={`flex w-full items-start gap-2 rounded-md p-2 text-left text-sm hover:bg-muted ${activa?.ruta === entrada.ruta ? "bg-muted" : ""}`}
                >
                  <FileText className="mt-0.5 size-4 shrink-0" />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate font-medium">
                      {entrada.factura?.emisor_nombre ||
                        entrada.ruta.split("/").at(-1)}
                    </span>
                    <span className="block truncate text-xs text-muted-foreground">
                      {entrada.factura?.numero || "Pendiente de revisión"}
                    </span>
                  </span>
                  {entrada.estado === "preparado" && (
                    <Badge variant="secondary">Alta preparada</Badge>
                  )}
                </button>
              ))
            )}
          </CardContent>
        </Card>
        {activa ? (
          <div className="min-w-0 space-y-5">
            <Card>
              <CardContent className="space-y-2">
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="font-heading text-base font-medium">
                    {factura.emisor_nombre || "Factura pendiente de completar"}
                    {factura.numero && ` · ${factura.numero}`}
                  </h2>
                  <Badge variant="outline">
                    {activa.estado === "borrador"
                      ? "Guardada localmente"
                      : activa.estado === "preparado"
                        ? "Alta preparada, sin envío real"
                        : activa.estado === "retirado"
                          ? "Expediente retirado"
                          : activa.expediente
                            ? `Expediente: ${activa.estado}`
                            : "Pendiente de completar"}
                  </Badge>
                </div>
                <p className="text-xs text-muted-foreground">
                  Documento original, datos transcritos y tratamiento fiscal de
                  esta factura. Guardar conserva el borrador; preparar crea un
                  expediente y el envío real se decide después en Envíos a
                  Hacienda.
                </p>
                {activa.expediente && (
                  <Button
                    variant="link"
                    className="h-auto p-0"
                    disabled={modificada}
                    onClick={() => {
                      navigate("libro", "envios", activa.expediente)
                      refresh()
                    }}
                  >
                    Abrir expediente de esta factura
                  </Button>
                )}
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Documento original</CardTitle>
              </CardHeader>
              <CardContent className="space-y-2">
                <InterpretacionDocumento ruta={activa.ruta} />
                <a
                  className="text-sm text-primary underline underline-offset-4"
                  href={fileUrl(activa.ruta)}
                  target="_blank"
                  rel="noreferrer"
                >
                  Abrir PDF en otra pestaña
                </a>
                <iframe
                  className="h-[28rem] w-full rounded-md border bg-white"
                  title="PDF de factura recibida"
                  src={fileUrl(activa.ruta)}
                />
              </CardContent>
            </Card>
            <fieldset
              disabled={!editable || ocupado || bloqueada}
              className="space-y-5"
            >
              <Card>
                <CardHeader>
                  <CardTitle className="text-base">
                    Datos de la factura
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-5">
                  <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
                    <Campo
                      etiqueta="Proveedor o emisor"
                      valor={factura.emisor_nombre}
                      cambiar={(v) => cambiar("emisor_nombre", v)}
                    />
                    <Campo
                      etiqueta="NIF español"
                      valor={factura.emisor_nif ?? ""}
                      cambiar={(v) => cambiar("emisor_nif", v)}
                      ayuda="Para emisor extranjero, deja este campo vacío."
                    />
                    <Campo
                      etiqueta="Identificador extranjero"
                      valor={factura.emisor_id ?? ""}
                      cambiar={(v) => cambiar("emisor_id", v)}
                    />
                    <Eleccion
                      etiqueta="Tipo de documento extranjero"
                      valor={factura.emisor_tipo_id ?? ""}
                      cambiar={(v) => cambiar("emisor_tipo_id", v)}
                      opciones={[
                        ["02", "02 · NIF-IVA"],
                        ["03", "03 · Pasaporte"],
                        ["04", "04 · Documento oficial"],
                        ["05", "05 · Certificado de residencia"],
                        ["06", "06 · Otro documento"],
                      ]}
                    />
                    <Campo
                      etiqueta="País del emisor (código de dos letras)"
                      valor={factura.emisor_pais ?? ""}
                      cambiar={(v) => cambiar("emisor_pais", v.toUpperCase())}
                    />
                    <Campo
                      etiqueta="Serie"
                      valor={factura.serie}
                      cambiar={(v) => cambiar("serie", v)}
                    />
                    <Campo
                      etiqueta="Número"
                      valor={factura.numero}
                      cambiar={(v) => cambiar("numero", v)}
                    />
                    <Campo
                      etiqueta="Fecha de expedición"
                      tipo="date"
                      valor={factura.fecha_expedicion}
                      cambiar={(v) => cambiar("fecha_expedicion", v)}
                    />
                    <Campo
                      etiqueta="Fecha de recepción"
                      tipo="date"
                      valor={factura.fecha_recepcion}
                      cambiar={(v) => cambiar("fecha_recepcion", v)}
                      ayuda="Determina el ejercicio del libro."
                    />
                    <Campo
                      etiqueta="Fecha de operación, si figura"
                      tipo="date"
                      valor={factura.fecha_operacion}
                      cambiar={(v) => cambiar("fecha_operacion", v)}
                    />
                    <Eleccion
                      etiqueta="Tipo de factura"
                      valor={factura.tipo_factura}
                      cambiar={(v) => cambiar("tipo_factura", v)}
                      opciones={TIPOS}
                    />
                    <Eleccion
                      etiqueta="Clave de régimen de IVA"
                      valor={factura.clave}
                      cambiar={(v) => cambiar("clave", v)}
                      opciones={CLAVES}
                    />
                    <Campo
                      etiqueta="Importe total de la factura (€)"
                      valor={factura.importe_total}
                      cambiar={(v) => cambiar("importe_total", v)}
                      ayuda="Incluye base e IVA soportado."
                    />
                    <div className="md:col-span-2 lg:col-span-3">
                      <Campo
                        etiqueta="Descripción de la operación"
                        valor={factura.descripcion}
                        cambiar={(v) => cambiar("descripcion", v)}
                      />
                    </div>
                  </div>
                  <label className="flex items-center gap-2 text-sm">
                    <input
                      type="checkbox"
                      checked={!!factura.rectificativa}
                      onChange={(event) => {
                        setFactura((actual) => ({
                          ...actual,
                          rectificativa: event.target.checked
                            ? {
                                codigo: "",
                                tipo: "",
                                rectificadas: [
                                  { serie: "", numero: "", fecha: "" },
                                ],
                              }
                            : undefined,
                        }))
                        setModificada(true)
                        setRevisada(false)
                      }}
                    />
                    Es factura rectificativa o abono
                  </label>
                  {factura.rectificativa && (
                    <div className="space-y-3 rounded-lg border p-3">
                      <p className="text-xs text-muted-foreground">
                        Identifica la factura original. Un abono requiere estos
                        datos y una serie en la factura nueva.
                      </p>
                      <div className="grid gap-3 md:grid-cols-2">
                        <Eleccion
                          etiqueta="Motivo de rectificación"
                          valor={factura.rectificativa.codigo}
                          cambiar={(v) => cambiarRectificativa("codigo", v)}
                          opciones={["R1", "R2", "R3", "R4", "R5"].map((v) => [
                            v,
                            v,
                          ])}
                        />
                        <Eleccion
                          etiqueta="Forma de rectificación"
                          valor={factura.rectificativa.tipo}
                          cambiar={(v) => cambiarRectificativa("tipo", v)}
                          opciones={[
                            ["I", "Por diferencias"],
                            ["S", "Por sustitución"],
                          ]}
                        />
                        {factura.rectificativa.tipo === "S" && (
                          <>
                            <Campo
                              etiqueta="Base rectificada (€)"
                              valor={
                                factura.rectificativa.base_rectificada ?? ""
                              }
                              cambiar={(v) =>
                                cambiarRectificativa("base_rectificada", v)
                              }
                            />
                            <Campo
                              etiqueta="Cuota rectificada (€)"
                              valor={
                                factura.rectificativa.cuota_rectificada ?? ""
                              }
                              cambiar={(v) =>
                                cambiarRectificativa("cuota_rectificada", v)
                              }
                            />
                          </>
                        )}
                      </div>
                      {factura.rectificativa.rectificadas.map(
                        (original, indice) => (
                          <div
                            key={indice}
                            className="grid gap-3 rounded-md bg-muted/40 p-3 md:grid-cols-3"
                          >
                            {(
                              [
                                ["serie", "Serie original"],
                                ["numero", "Número original"],
                                ["fecha", "Fecha original"],
                              ] as const
                            ).map(([campo, etiqueta]) => (
                              <Campo
                                key={campo}
                                etiqueta={etiqueta}
                                tipo={campo === "fecha" ? "date" : "text"}
                                valor={original[campo]}
                                cambiar={(v) => {
                                  setFactura((actual) => ({
                                    ...actual,
                                    rectificativa: {
                                      ...actual.rectificativa!,
                                      rectificadas:
                                        actual.rectificativa!.rectificadas.map(
                                          (r, i) =>
                                            i === indice
                                              ? { ...r, [campo]: v }
                                              : r
                                        ),
                                    },
                                  }))
                                  setModificada(true)
                                  setRevisada(false)
                                }}
                              />
                            ))}
                            {factura.rectificativa!.rectificadas.length > 1 && (
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => {
                                  setFactura((actual) => ({
                                    ...actual,
                                    rectificativa: {
                                      ...actual.rectificativa!,
                                      rectificadas:
                                        actual.rectificativa!.rectificadas.filter(
                                          (_, i) => i !== indice
                                        ),
                                    },
                                  }))
                                  setModificada(true)
                                  setRevisada(false)
                                }}
                              >
                                Quitar factura original
                              </Button>
                            )}
                          </div>
                        )
                      )}
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => {
                          setFactura((actual) => ({
                            ...actual,
                            rectificativa: {
                              ...actual.rectificativa!,
                              rectificadas: [
                                ...actual.rectificativa!.rectificadas,
                                { serie: "", numero: "", fecha: "" },
                              ],
                            },
                          }))
                          setModificada(true)
                          setRevisada(false)
                        }}
                      >
                        <Plus /> Añadir factura original
                      </Button>
                    </div>
                  )}
                </CardContent>
              </Card>
              <Card>
                <CardHeader>
                  <CardTitle className="text-base">
                    Desglose y tratamiento fiscal
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <p className="text-sm text-muted-foreground">
                    Copia base, tipo e IVA soportado del documento. Indica por
                    separado cuánto IVA se deduce y qué gasto se lleva al IRPF;
                    puedes dejarlo pendiente en el borrador.
                  </p>
                  {factura.lineas.map((linea, indice) => (
                    <div
                      key={indice}
                      className="space-y-3 rounded-lg border p-4"
                    >
                      <div className="flex items-center justify-between">
                        <h3 className="text-sm font-medium">
                          Línea {indice + 1}
                        </h3>
                        {factura.lineas.length > 1 && (
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => {
                              setFactura((actual) => ({
                                ...actual,
                                lineas: actual.lineas.filter(
                                  (_, i) => i !== indice
                                ),
                              }))
                              setModificada(true)
                              setRevisada(false)
                            }}
                          >
                            Quitar línea
                          </Button>
                        )}
                      </div>
                      <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
                        <Campo
                          etiqueta="Epígrafe de actividad"
                          valor={linea.Epigrafe ?? ""}
                          cambiar={(v) => cambiarLinea(indice, "Epigrafe", v)}
                        />
                        <Eleccion
                          etiqueta="Bien afecto o de inversión"
                          valor={linea.BienAfectoIRPFYOIVA ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "BienAfectoIRPFYOIVA", v)
                          }
                          opciones={
                            opciones.BienAfectoIRPFYOIVA
                              ? opcionesDe(opciones, "BienAfectoIRPFYOIVA")
                              : [
                                  ["N", "N · No"],
                                  ["R", "R · Bien afecto"],
                                  ["I", "I · Bien de inversión"],
                                ]
                          }
                        />
                        {opciones.Concepto ? (
                          <Eleccion
                            etiqueta="Concepto del IRPF"
                            valor={linea.Concepto ?? ""}
                            cambiar={(v) => cambiarLinea(indice, "Concepto", v)}
                            opciones={opcionesDe(opciones, "Concepto")}
                          />
                        ) : (
                          <Campo
                            etiqueta="Concepto del IRPF (código)"
                            valor={linea.Concepto ?? ""}
                            cambiar={(v) => cambiarLinea(indice, "Concepto", v)}
                          />
                        )}
                        <Campo
                          etiqueta="Referencia del bien"
                          valor={linea.ReferenciaBien ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "ReferenciaBien", v)
                          }
                        />
                        <Eleccion
                          etiqueta="Inversión del sujeto pasivo"
                          valor={linea.InversionSujetoPasivo ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "InversionSujetoPasivo", v)
                          }
                          opciones={[
                            ["N", "No"],
                            ["S", "Sí"],
                          ]}
                        />
                        <Eleccion
                          etiqueta="Recargo de equivalencia o régimen simplificado"
                          valor={
                            linea.OperacionEnRecargoDeEquivalenciaORegimenSimplificado ??
                            ""
                          }
                          cambiar={(v) =>
                            cambiarLinea(
                              indice,
                              "OperacionEnRecargoDeEquivalenciaORegimenSimplificado",
                              v
                            )
                          }
                          opciones={
                            opciones.OperacionEnRecargoDeEquivalenciaORegimenSimplificado
                              ? opcionesDe(
                                  opciones,
                                  "OperacionEnRecargoDeEquivalenciaORegimenSimplificado"
                                )
                              : [
                                  ["N", "No"],
                                  ["E", "Recargo de equivalencia"],
                                  ["S", "Régimen simplificado"],
                                ]
                          }
                        />
                        <Campo
                          etiqueta="Base imponible (€)"
                          valor={linea.BaseImponible ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "BaseImponible", v)
                          }
                        />
                        <Campo
                          etiqueta="Tipo de IVA (%)"
                          valor={linea.TipoImpositivo ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "TipoImpositivo", v)
                          }
                        />
                        <Campo
                          etiqueta="IVA soportado (€)"
                          valor={linea.CuotaIVASoportada ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "CuotaIVASoportada", v)
                          }
                        />
                        <Campo
                          etiqueta="IVA deducible (€)"
                          valor={linea.CuotaIVADeducible ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "CuotaIVADeducible", v)
                          }
                        />
                        <Campo
                          etiqueta="Gasto en el IRPF (€)"
                          valor={linea.ImporteGastoIRPF ?? ""}
                          cambiar={(v) =>
                            cambiarLinea(indice, "ImporteGastoIRPF", v)
                          }
                        />
                      </div>
                    </div>
                  ))}
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={factura.lineas.length >= 100 || !editable}
                    onClick={() => {
                      setFactura((actual) => ({
                        ...actual,
                        lineas: [...actual.lineas, lineaVacia()],
                      }))
                      setModificada(true)
                      setRevisada(false)
                    }}
                  >
                    <Plus /> Añadir línea
                  </Button>
                </CardContent>
              </Card>
            </fieldset>
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Revisión y alta</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid gap-2 text-sm sm:grid-cols-2 lg:grid-cols-5">
                  {(
                    [
                      ["Base", resumen.base],
                      ["IVA soportado", resumen.soportado],
                      ["IVA deducible", resumen.deducible],
                      ["Gasto IRPF", resumen.irpf],
                      ["Total factura", resumen.total],
                    ] as const
                  ).map(([titulo, valor]) => (
                    <div key={titulo} className="rounded-md bg-muted/50 p-3">
                      <span className="block text-xs text-muted-foreground">
                        {titulo}
                      </span>
                      <strong className="font-mono tabular-nums">
                        {valor === null ? "Pendiente" : formatEuros(valor)}
                      </strong>
                    </div>
                  ))}
                </div>
                {resumen.total !== null && !resumen.cuadra && (
                  <Alert variant="destructive">
                    <AlertDescription>
                      El total no coincide con la suma de bases e IVA soportado
                      de las líneas.
                    </AlertDescription>
                  </Alert>
                )}
                <fieldset disabled={!editable || ocupado || bloqueada}>
                  <label className={CAMPO}>
                    <span>Nota de revisión (opcional)</span>
                    <textarea
                      className="min-h-20 w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm"
                      value={factura.nota ?? ""}
                      onChange={(event) => cambiar("nota", event.target.value)}
                    />
                  </label>
                </fieldset>
                <label className="flex items-start gap-2 text-sm">
                  <input
                    type="checkbox"
                    className="mt-1"
                    checked={revisada}
                    onChange={(event) => setRevisada(event.target.checked)}
                    disabled={!editable || ocupado || modificada || bloqueada}
                  />
                  He revisado el PDF, los datos y el tratamiento fiscal de esta
                  factura.
                </label>
                <div className="flex flex-wrap gap-2">
                  <Button
                    variant="outline"
                    disabled={!editable || ocupado || bloqueada}
                    onClick={() => void guardar("guardar")}
                  >
                    Guardar borrador
                  </Button>
                  <Button
                    disabled={
                      !editable ||
                      ocupado ||
                      modificada ||
                      !revisada ||
                      !resumen.cuadra ||
                      bloqueada
                    }
                    onClick={() => void guardar("preparar")}
                  >
                    Preparar alta en el LROE
                  </Button>
                  {activa.expediente && (
                    <Button
                      variant="link"
                      disabled={modificada}
                      onClick={() => {
                        navigate("libro", "envios", activa.expediente)
                        refresh()
                      }}
                    >
                      Ver expediente de envío
                    </Button>
                  )}
                </div>
                {modificada && (
                  <p className="text-xs text-muted-foreground">
                    Guarda el borrador antes de preparar el alta.
                  </p>
                )}
                {bloqueada && (
                  <p className="text-sm text-muted-foreground">
                    Esta factura ya tiene un expediente activo. La prueba y el
                    envío se gestionan en Envíos al LROE.
                  </p>
                )}
              </CardContent>
            </Card>
          </div>
        ) : (
          <Card className="h-fit">
            <CardContent className="py-10 text-center text-sm text-muted-foreground">
              Selecciona una factura de la lista o sube su PDF.
            </CardContent>
          </Card>
        )}
      </div>
    </section>
  )
}
