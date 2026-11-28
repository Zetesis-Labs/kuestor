import { useEffect, useState } from "react"
import { FileText, Plus, Upload } from "lucide-react"

import { Euros } from "@/components/status"
import { DatosFicherosIVA } from "@/components/preparacion-iva"
import { useAcceso } from "@/components/sesion"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { fileUrl, postJson } from "@/lib/api"
import { obligadoActivo } from "@/lib/acceso"
import {
  aportarDocumento,
  cargarDetalleDeclaracion,
  prepararDeclaracion,
  type DetalleDeclaracion,
  type DocumentoExpediente,
  type IdentidadExpediente,
  type VersionExpediente,
} from "@/lib/declaraciones"
import { formatDate } from "@/lib/text"

type ClaseAporte =
  "preparado" | "declaracion" | "justificante" | "pago" | "resolucion"

const CLASES: { valor: ClaseAporte; etiqueta: string }[] = [
  { valor: "preparado", etiqueta: "Documento preparado" },
  { valor: "declaracion", etiqueta: "Declaración presentada" },
  { valor: "justificante", etiqueta: "Justificante de presentación" },
  { valor: "pago", etiqueta: "Justificante de pago" },
  { valor: "resolucion", etiqueta: "Resolución de la corrección" },
]

const ESTADOS = {
  preparado: "Preparado para revisar",
  en_preparacion: "Preparación incompleta",
  verificado: "Presentación verificada",
  presentado_pendiente: "Presentación pendiente de contraste",
}

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function fecha(valor: string) {
  return `${formatDate(valor.slice(0, 10))}${valor.includes("T") ? ` · ${valor.slice(11, 16)}` : ""}`
}

function etiquetaCifra(casilla: string) {
  if (casilla === "operadores") return "Operadores"
  if (casilla === "total") return "Importe total"
  if (casilla === "rectificaciones") return "Rectificaciones"
  if (casilla === "base_rectificaciones") return "Base de las rectificaciones"
  return `Casilla ${casilla}`
}

function Cifra({
  casilla,
  valor,
  modelo,
}: {
  casilla: string
  valor: string
  modelo: string
}) {
  if (casilla === "operadores" || casilla === "rectificaciones")
    return <>{valor}</>
  if (
    (modelo === "303" && casilla === "32") ||
    (modelo === "390" && casilla === "88")
  )
    return <>{valor.replace(".", ",")} %</>
  return <Euros value={valor} />
}

function documentoPorClase(version: VersionExpediente, clase: string) {
  return version.documentos.filter((item) => item.documento.clase === clase)
}

function idDocumento(
  version: VersionExpediente,
  documento?: { sha256: string; clase: string }
) {
  if (!documento) return ""
  return (
    version.documentos.find(
      (item) =>
        item.documento.sha256 === documento.sha256 &&
        item.documento.clase === documento.clase
    )?.id ?? ""
  )
}

function EnlaceDocumento({ item }: { item: DocumentoExpediente }) {
  return (
    <a
      className="inline-flex max-w-full items-center gap-1 text-sm text-foreground underline underline-offset-2 hover:text-primary"
      href={item.url}
      target="_blank"
      rel="noreferrer"
    >
      <FileText className="size-3.5 shrink-0" />
      <span className="truncate">{item.nombre}</span>
    </a>
  )
}

export function ExpedienteDeclaracion({
  clave,
  onCambio,
  plegarCalculo = false,
}: {
  clave: IdentidadExpediente
  onCambio?: () => void
  plegarCalculo?: boolean
}) {
  const { sesion } = useAcceso()
  const rol = obligadoActivo(sesion)?.rol
  const puedePreparar = rol === "colaborador" || rol === "titular"
  const titular = rol === "titular"
  const [detalle, setDetalle] = useState<DetalleDeclaracion | null>(null)
  const [cargando, setCargando] = useState(true)
  const [ocupado, setOcupado] = useState(false)
  const [datosIVAPendientes, setDatosIVAPendientes] = useState(false)
  const [error, setError] = useState("")
  const [aviso, setAviso] = useState("")
  const [versionID, setVersionID] = useState("")
  const [requiereResolucion, setRequiereResolucion] = useState(false)
  const [claseAporte, setClaseAporte] = useState<ClaseAporte>("declaracion")
  const [fichero, setFichero] = useState<File | null>(null)
  const [declaracionID, setDeclaracionID] = useState<string | null>(null)
  const [justificanteID, setJustificanteID] = useState<string | null>(null)
  const [mismoPDF, setMismoPDF] = useState(true)
  const [pago, setPago] = useState<"pendiente" | "pagado" | "no_procede">(
    "pendiente"
  )
  const [importe, setImporte] = useState("")
  const [fechaPago, setFechaPago] = useState("")
  const [referencia, setReferencia] = useState("")
  const [pagoID, setPagoID] = useState("")
  const [resolucionID, setResolucionID] = useState("")
  const [resultado, setResultado] = useState<"aceptada" | "rechazada">(
    "aceptada"
  )

  useEffect(() => {
    let activo = true
    cargarDetalleDeclaracion({
      modelo: clave.modelo,
      ejercicio: clave.ejercicio,
      periodo: clave.periodo,
    })
      .then((datos) => {
        if (activo) {
          setDetalle(datos)
          setVersionID(
            datos.vigente_id || datos.versiones.at(-1)?.version.id || ""
          )
          setError("")
        }
      })
      .catch((causa: unknown) => {
        if (activo) setError(mensaje(causa))
      })
      .finally(() => {
        if (activo) setCargando(false)
      })
    return () => {
      activo = false
    }
  }, [clave.modelo, clave.ejercicio, clave.periodo])

  const version = detalle?.versiones.find(
    (item) => item.version.id === versionID
  )
  const vigenteID = detalle?.vigente_id ?? ""
  const corregir = vigenteID !== ""
  const ejecutar = async (
    accion: () => Promise<DetalleDeclaracion>,
    texto: string,
    nuevaVersion = false
  ) => {
    setOcupado(true)
    setError("")
    setAviso("")
    try {
      const actualizado = await accion()
      setDetalle(actualizado)
      if (nuevaVersion)
        setVersionID(actualizado.versiones.at(-1)?.version.id ?? "")
      setAviso(texto)
      onCambio?.()
    } catch (causa) {
      setError(mensaje(causa))
      try {
        setDetalle(await cargarDetalleDeclaracion(clave))
      } catch {
        setAviso(
          "No se pudo actualizar la ficha. Vuelve a abrir el expediente antes de repetir la acción."
        )
      }
    } finally {
      setOcupado(false)
    }
  }

  if (cargando) return <Skeleton className="h-28 w-full" />
  if (!detalle)
    return (
      <Alert variant="destructive">
        <AlertDescription>
          {error || "No se pudo cargar el expediente."}
        </AlertDescription>
      </Alert>
    )

  const pdfDocs = version
    ? version.documentos.filter((item) =>
        item.documento.ruta.toLowerCase().endsWith(".pdf")
      )
    : []
  const declaracionElegida = version
    ? (declaracionID ??
      idDocumento(version, version.estado.ultimo_intento?.declaracion))
    : ""
  const justificanteElegido = version
    ? (justificanteID ??
      idDocumento(version, version.estado.ultimo_intento?.justificante))
    : ""
  const pagoDocs = version ? documentoPorClase(version, "pago") : []
  const resolucionDocs = version ? documentoPorClase(version, "resolucion") : []

  return (
    <section
      aria-label="Preparación y presentación"
      className="min-w-0 space-y-5 border-t px-4 py-5 whitespace-normal"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h3 className="font-semibold">Preparación y presentación</h3>
          <p className="mt-1 max-w-3xl text-sm text-muted-foreground">
            Cada preparación conserva sus cifras y fuentes. La presentación solo
            se contrasta al aportar la declaración y su justificante.
          </p>
        </div>
        {detalle.versiones.length > 0 && (
          <Badge variant="outline">
            {detalle.versiones.length}{" "}
            {detalle.versiones.length === 1 ? "versión" : "versiones"}
          </Badge>
        )}
      </div>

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
      {detalle.problema_actual && (
        <p className="rounded-md border border-destructive/30 p-3 text-sm text-destructive">
          {detalle.problema_actual}
        </p>
      )}

      {(clave.modelo === "303" || clave.modelo === "390") && (
        <DatosFicherosIVA
          key={`${clave.modelo}|${clave.ejercicio}|${clave.periodo}`}
          clave={clave}
          puedeEditar={puedePreparar}
          onEdicion={setDatosIVAPendientes}
          onGuardado={async () => {
            setDetalle(await cargarDetalleDeclaracion(clave))
            onCambio?.()
          }}
        />
      )}

      <div className="grid gap-4 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)]">
        <details
          className="space-y-3 rounded-lg border bg-card p-4"
          open={!plegarCalculo}
        >
          <summary className="cursor-pointer text-sm font-semibold">
            Preparar otra versión desde el cálculo actual
          </summary>
          <div className="flex items-center justify-between gap-2">
            <h4 className="text-sm font-semibold">Cálculo disponible ahora</h4>
            {detalle.actual?.incompleta && (
              <Badge variant="outline">Incompleto</Badge>
            )}
          </div>
          {detalle.actual ? (
            <>
              <dl className="grid gap-x-5 gap-y-2 text-sm sm:grid-cols-[minmax(0,1fr)_auto]">
                {Object.entries(detalle.actual.cifras).map(
                  ([casilla, cifra]) => (
                    <div className="contents" key={casilla}>
                      <dt className="text-muted-foreground">
                        {etiquetaCifra(casilla)}
                      </dt>
                      <dd className="text-right font-mono tabular-nums">
                        <Cifra
                          casilla={casilla}
                          valor={cifra}
                          modelo={clave.modelo}
                        />
                      </dd>
                    </div>
                  )
                )}
              </dl>
              {detalle.actual.advertencias.length > 0 && (
                <ul className="list-inside list-disc text-xs text-muted-foreground">
                  {detalle.actual.advertencias.map((texto, i) => (
                    <li key={i}>{texto}</li>
                  ))}
                </ul>
              )}
              <p className="text-xs text-muted-foreground">
                {detalle.actual.fuentes.length} fuentes conservadas en este
                cálculo.
              </p>
            </>
          ) : (
            <p className="text-sm text-muted-foreground">
              Todavía no hay un cálculo para este período.
            </p>
          )}
          {puedePreparar && detalle.actual && !detalle.problema_actual && (
            <div className="space-y-2 border-t pt-3">
              {corregir && (
                <p className="text-sm text-muted-foreground">
                  Ya hay una presentación vigente. La nueva versión será una
                  corrección histórica de esa presentación.
                </p>
              )}
              {corregir && (
                <label className="flex items-center gap-2 text-sm">
                  <input
                    type="checkbox"
                    checked={requiereResolucion}
                    onChange={(e) => setRequiereResolucion(e.target.checked)}
                  />
                  La vigencia requiere resolución
                </label>
              )}
              <Button
                size="sm"
                disabled={
                  ocupado || !detalle.huella_actual || datosIVAPendientes
                }
                onClick={() =>
                  void ejecutar(
                    () =>
                      prepararDeclaracion(
                        clave,
                        detalle.huella_actual,
                        vigenteID,
                        corregir && requiereResolucion
                      ),
                    "Versión preparada. Sus cifras no cambiarán aunque cambie el cálculo actual.",
                    true
                  )
                }
              >
                <Plus />
                {corregir
                  ? "Preparar corrección histórica"
                  : "Guardar versión preparada"}
              </Button>
              {datosIVAPendientes && (
                <p className="text-xs text-muted-foreground">
                  Guarda los datos de preparación antes de conservar la versión.
                </p>
              )}
            </div>
          )}
        </details>

        <div className="space-y-3 rounded-lg border bg-card p-4">
          <h4 className="text-sm font-semibold">Versiones conservadas</h4>
          {detalle.versiones.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              Aún no hay ninguna versión preparada.
            </p>
          ) : (
            <div className="space-y-2">
              {[...detalle.versiones].reverse().map((item, i) => (
                <button
                  key={item.version.id}
                  type="button"
                  onClick={() => {
                    setVersionID(item.version.id)
                    setDeclaracionID(null)
                    setJustificanteID(null)
                    setPagoID("")
                    setResolucionID("")
                  }}
                  className={`flex w-full items-center justify-between gap-3 rounded-md border px-3 py-2 text-left text-sm ${versionID === item.version.id ? "border-foreground bg-muted/60" : "hover:bg-muted/30"}`}
                >
                  <span>
                    <span className="font-medium">
                      {item.version.corrige_version_id
                        ? "Corrección histórica"
                        : `Versión ${detalle.versiones.length - i}`}
                    </span>
                    <span className="block text-xs text-muted-foreground">
                      {fecha(item.version.momento)} · {item.version.actor}
                    </span>
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {ESTADOS[item.estado.estado]}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>

      {version && (
        <div className="space-y-5 rounded-lg border bg-card p-4">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b pb-3">
            <div>
              <h4 className="font-semibold">
                {version.version.corrige_version_id
                  ? "Corrección histórica"
                  : "Versión preparada"}{" "}
                · {fecha(version.version.momento)}
              </h4>
              <p className="text-xs text-muted-foreground">
                Huella {version.version.sha256.slice(0, 16)}…
              </p>
            </div>
            <Badge
              variant="outline"
              className={
                version.estado.estado === "verificado"
                  ? "border-emerald-500/50 text-emerald-700"
                  : ""
              }
            >
              {ESTADOS[version.estado.estado]}
            </Badge>
          </div>
          {version.estado.actual_difiere && (
            <p className="rounded-md border border-amber-500/30 bg-amber-500/5 p-3 text-sm">
              El cálculo actual ha cambiado. Esta versión conserva las cifras y
              fuentes de su preparación.
            </p>
          )}
          {version.version.corrige_version_id && (
            <p className="text-sm text-muted-foreground">
              Corrige una versión anterior.{" "}
              {version.estado.efectiva
                ? "Corrección vigente."
                : "Sus efectos aún no son vigentes."}
            </p>
          )}
          <div className="grid gap-5 lg:grid-cols-2">
            <div className="space-y-3">
              <h5 className="text-sm font-semibold">
                Cifras y fuentes congeladas
              </h5>
              <dl className="grid gap-x-5 gap-y-1 text-sm sm:grid-cols-[1fr_auto]">
                {Object.entries(version.version.instantanea.cifras).map(
                  ([casilla, cifra]) => (
                    <div className="contents" key={casilla}>
                      <dt className="text-muted-foreground">
                        {etiquetaCifra(casilla)}
                      </dt>
                      <dd className="text-right font-mono tabular-nums">
                        <Cifra
                          casilla={casilla}
                          valor={cifra}
                          modelo={clave.modelo}
                        />
                      </dd>
                    </div>
                  )
                )}
              </dl>
              <details className="text-xs">
                <summary className="cursor-pointer text-muted-foreground">
                  Ver {version.version.instantanea.fuentes.length} fuentes de
                  esta versión
                </summary>
                <ul className="mt-2 space-y-1">
                  {version.version.instantanea.fuentes.map((fuente) => (
                    <li
                      key={`${fuente.ruta}-${fuente.sha256}`}
                      className="break-all"
                    >
                      <a
                        className="underline underline-offset-2"
                        href={fileUrl(fuente.ruta)}
                        target="_blank"
                        rel="noreferrer"
                      >
                        {fuente.ruta}
                      </a>{" "}
                      · {fuente.sha256.slice(0, 12)}…
                    </li>
                  ))}
                </ul>
              </details>
              {version.version.instantanea.advertencias.length > 0 && (
                <ul className="list-inside list-disc text-xs text-muted-foreground">
                  {version.version.instantanea.advertencias.map((texto, i) => (
                    <li key={i}>{texto}</li>
                  ))}
                </ul>
              )}
              <h5 className="pt-2 text-sm font-semibold">Documentos</h5>
              {version.documentos.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                  Aún no hay documentos.
                </p>
              ) : (
                <ul className="space-y-1">
                  {version.documentos.map((item) => (
                    <li
                      key={item.id}
                      className="grid min-w-0 gap-1 sm:grid-cols-[minmax(0,11rem)_minmax(0,1fr)] sm:gap-2"
                    >
                      <span className="text-xs text-muted-foreground">
                        {CLASES.find(
                          (clase) => clase.valor === item.documento.clase
                        )?.etiqueta ?? item.documento.clase}
                      </span>
                      <EnlaceDocumento item={item} />
                    </li>
                  ))}
                </ul>
              )}
              {puedePreparar && (
                <form
                  className="space-y-2 border-t pt-3"
                  onSubmit={(e) => {
                    e.preventDefault()
                    if (fichero)
                      void ejecutar(
                        () =>
                          aportarDocumento(
                            clave,
                            version.version.id,
                            claseAporte,
                            fichero
                          ),
                        "Documento conservado. Selecciónalo en el paso que corresponda."
                      ).then(() => setFichero(null))
                  }}
                >
                  <h5 className="text-sm font-semibold">Aportar un PDF</h5>
                  <div className="flex flex-wrap items-end gap-2">
                    <label className="space-y-1 text-xs">
                      Tipo de documento
                      <select
                        className="block h-8 rounded-md border bg-background px-2 text-sm"
                        value={claseAporte}
                        onChange={(e) =>
                          setClaseAporte(e.target.value as ClaseAporte)
                        }
                      >
                        {CLASES.filter(
                          (clase) =>
                            clave.modelo !== "349" ||
                            clase.valor !== "preparado"
                        ).map((clase) => (
                          <option key={clase.valor} value={clase.valor}>
                            {clase.etiqueta}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label className="space-y-1 text-xs">
                      Fichero
                      <Input
                        type="file"
                        accept="application/pdf,.pdf"
                        onChange={(e) =>
                          setFichero(e.target.files?.[0] ?? null)
                        }
                        className="max-w-64"
                      />
                    </label>
                    <Button
                      type="submit"
                      variant="outline"
                      size="sm"
                      disabled={ocupado || !fichero}
                    >
                      <Upload />
                      Conservar PDF
                    </Button>
                  </div>
                </form>
              )}
            </div>
            <div className="space-y-5">
              <div className="space-y-2">
                <h5 className="text-sm font-semibold">
                  Presentación y contraste
                </h5>
                {version.estado.presentacion?.contraste?.verificado ? (
                  <>
                    <p className="text-sm">
                      Declaración y justificante contrastados.
                    </p>
                    {version.estado.presentacion.justificante?.observado
                      ?.registro && (
                      <p className="text-sm">
                        Registro{" "}
                        {
                          version.estado.presentacion.justificante.observado
                            .registro
                        }
                      </p>
                    )}
                  </>
                ) : (
                  <p className="text-sm text-muted-foreground">
                    Sin presentación verificada. Un borrador preparado no
                    acredita presentación.
                  </p>
                )}
                {version.estado.ultimo_intento &&
                  !version.estado.ultimo_intento.contraste?.verificado && (
                    <div className="rounded-md border border-amber-500/30 p-3 text-sm">
                      <p className="font-medium">
                        Último contraste pendiente ·{" "}
                        {fecha(version.estado.ultimo_intento.momento)}
                      </p>
                      <ul className="mt-1 list-inside list-disc">
                        {version.estado.ultimo_intento.contraste?.pendientes.map(
                          (texto, i) => (
                            <li key={i}>{texto}</li>
                          )
                        )}
                      </ul>
                    </div>
                  )}
                {titular && (
                  <div className="space-y-2 border-t pt-3">
                    <p className="text-xs text-muted-foreground">
                      Cada comprobación queda en el historial. Puedes volver a
                      contrastar los PDF aportados sin subirlos otra vez.
                    </p>
                    <label className="flex items-center gap-2 text-xs">
                      <input
                        type="checkbox"
                        checked={mismoPDF}
                        onChange={(e) => setMismoPDF(e.target.checked)}
                      />
                      El justificante incluye la declaración en el mismo PDF
                    </label>
                    <label className="block space-y-1 text-xs">
                      Justificante
                      <select
                        aria-label="PDF justificante"
                        className="block h-8 w-full rounded-md border bg-background px-2 text-sm"
                        value={justificanteElegido}
                        onChange={(e) => setJustificanteID(e.target.value)}
                      >
                        <option value="">Elegir PDF justificante</option>
                        {pdfDocs.map((doc) => (
                          <option key={doc.id} value={doc.id}>
                            {doc.nombre}
                          </option>
                        ))}
                      </select>
                    </label>
                    {!mismoPDF && (
                      <label className="block space-y-1 text-xs">
                        Declaración
                        <select
                          aria-label="PDF declaración"
                          className="block h-8 w-full rounded-md border bg-background px-2 text-sm"
                          value={declaracionElegida}
                          onChange={(e) => setDeclaracionID(e.target.value)}
                        >
                          <option value="">Elegir PDF de declaración</option>
                          {pdfDocs.map((doc) => (
                            <option key={doc.id} value={doc.id}>
                              {doc.nombre}
                            </option>
                          ))}
                        </select>
                      </label>
                    )}
                    <Button
                      size="sm"
                      disabled={
                        ocupado ||
                        !justificanteElegido ||
                        (!mismoPDF && !declaracionElegida)
                      }
                      onClick={() =>
                        void ejecutar(
                          () =>
                            postJson("expedientes/presentacion", {
                              ...clave,
                              version_id: version.version.id,
                              declaracion_id: mismoPDF
                                ? justificanteElegido
                                : declaracionElegida,
                              justificante_id: justificanteElegido,
                            }),
                          "Comprobación conservada. Revisa el resultado y los pendientes en la ficha."
                        )
                      }
                    >
                      Comprobar documentos
                    </Button>
                  </div>
                )}
              </div>
              <div className="space-y-2 border-t pt-3">
                <h5 className="text-sm font-semibold">Pago</h5>
                <p className="text-sm text-muted-foreground">
                  Estado registrado:{" "}
                  {version.estado.pago.estado === "no_procede"
                    ? "no procede"
                    : version.estado.pago.estado}
                  . El pago se conserva por separado de la presentación.
                </p>
                {titular && (
                  <div className="space-y-2">
                    <select
                      aria-label="Estado del pago"
                      className="h-8 rounded-md border bg-background px-2 text-sm"
                      value={pago}
                      onChange={(e) => setPago(e.target.value as typeof pago)}
                    >
                      <option value="pendiente">Pendiente</option>
                      <option value="pagado">Pagado</option>
                      <option value="no_procede">No procede</option>
                    </select>
                    {pago === "pagado" && (
                      <div className="flex flex-wrap gap-2">
                        <Input
                          aria-label="Importe pagado"
                          placeholder="Importe, p. ej. 123.45"
                          value={importe}
                          onChange={(e) => setImporte(e.target.value)}
                          className="w-40"
                        />
                        <Input
                          aria-label="Fecha de pago"
                          type="date"
                          value={fechaPago}
                          onChange={(e) => setFechaPago(e.target.value)}
                          className="w-40"
                        />
                        <Input
                          aria-label="Referencia del pago"
                          placeholder="Referencia"
                          value={referencia}
                          onChange={(e) => setReferencia(e.target.value)}
                          className="w-40"
                        />
                      </div>
                    )}
                    {pagoDocs.length > 0 && (
                      <select
                        aria-label="Justificante de pago"
                        className="h-8 max-w-full rounded-md border bg-background px-2 text-sm"
                        value={pagoID}
                        onChange={(e) => setPagoID(e.target.value)}
                      >
                        <option value="">Sin documento asociado</option>
                        {pagoDocs.map((doc) => (
                          <option key={doc.id} value={doc.id}>
                            {doc.nombre}
                          </option>
                        ))}
                      </select>
                    )}
                    <div>
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={
                          ocupado ||
                          (pago === "pagado" && (!importe || !fechaPago))
                        }
                        onClick={() =>
                          void ejecutar(
                            () =>
                              postJson("expedientes/pago", {
                                ...clave,
                                version_id: version.version.id,
                                estado: pago,
                                ...(pago === "pagado"
                                  ? { importe, fecha: fechaPago, referencia }
                                  : {}),
                                ...(pagoID ? { documento_id: pagoID } : {}),
                              }),
                            "Estado del pago registrado por separado."
                          )
                        }
                      >
                        Guardar estado del pago
                      </Button>
                    </div>
                  </div>
                )}
              </div>
              {version.version.corrige_version_id && (
                <div className="space-y-2 border-t pt-3">
                  <h5 className="text-sm font-semibold">
                    Resolución de la corrección
                  </h5>
                  <p className="text-sm text-muted-foreground">
                    {version.estado.resolucion
                      ? `Resolución ${version.estado.resolucion.resultado}.`
                      : "Sin resolución. La corrección conserva sus efectos separados de la vigencia."}
                  </p>
                  {titular &&
                    resolucionDocs.length > 0 &&
                    !version.estado.resolucion && (
                      <div className="space-y-2">
                        <select
                          aria-label="Resultado de la resolución"
                          className="h-8 rounded-md border bg-background px-2 text-sm"
                          value={resultado}
                          onChange={(e) =>
                            setResultado(e.target.value as typeof resultado)
                          }
                        >
                          <option value="aceptada">Aceptada</option>
                          <option value="rechazada">Rechazada</option>
                        </select>
                        <select
                          aria-label="Documento de resolución"
                          className="block h-8 max-w-full rounded-md border bg-background px-2 text-sm"
                          value={resolucionID}
                          onChange={(e) => setResolucionID(e.target.value)}
                        >
                          <option value="">Elegir resolución aportada</option>
                          {resolucionDocs.map((doc) => (
                            <option key={doc.id} value={doc.id}>
                              {doc.nombre}
                            </option>
                          ))}
                        </select>
                        <Button
                          size="sm"
                          disabled={ocupado || !resolucionID}
                          onClick={() =>
                            void ejecutar(
                              () =>
                                postJson("expedientes/resolucion", {
                                  ...clave,
                                  version_id: version.version.id,
                                  resultado,
                                  documento_id: resolucionID,
                                }),
                              "Resolución registrada en el historial de la corrección."
                            )
                          }
                        >
                          Registrar resolución
                        </Button>
                      </div>
                    )}
                </div>
              )}
            </div>
          </div>
          <details className="border-t pt-3 text-sm">
            <summary className="cursor-pointer font-medium">
              Historial de esta versión · {version.hechos.length} hechos
            </summary>
            <ol className="mt-2 space-y-2">
              {version.hechos.map((hecho) => (
                <li key={hecho.id} className="border-l-2 pl-3">
                  <span className="font-medium">
                    {hecho.tipo.replaceAll("_", " ")}
                  </span>{" "}
                  · {fecha(hecho.momento)} · {hecho.actor}
                  {hecho.contraste && (
                    <span className="block text-xs text-muted-foreground">
                      {hecho.contraste.verificado
                        ? "Contraste completo"
                        : `${hecho.contraste.pendientes.length} comprobaciones pendientes`}
                    </span>
                  )}
                </li>
              ))}
            </ol>
          </details>
        </div>
      )}
    </section>
  )
}
