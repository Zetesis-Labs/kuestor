import { useEffect, useState } from "react"
import { ExternalLink } from "lucide-react"

import { FichaAjuste } from "@/components/ajustes-view"
import { useArchive, type Destino } from "@/components/archive"
import { destinoRechazados } from "@/components/lote-lroe-view"
import { useAcceso } from "@/components/sesion"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { obligadoActivo } from "@/lib/acceso"
import { columnas, type FacturaAjustable, type Revision } from "@/lib/ajustes"
import { fetchJson, getJson } from "@/lib/api"
import { formatEuros, toCents } from "@/lib/importes"
import { claveAjusteFactura, estadoEnvioFactura, lroeSummary, subcapituloDe } from "@/lib/lroe"
import { formatDate } from "@/lib/text"
import type { LroeRecord, ViewerRequest } from "@/lib/types"

type Envio = {
  carpeta: string
  nombre: string
  momento: string
  ejercicio: string
  subcapitulo: string
  operacion: string
  estado: string
  real: string | null
  solo_pruebas?: boolean
  verificacion_real: number | null
  conciliacion?: { resultado: "coincide" | "difiere" }
}

type DetalleEnvio = {
  registros: {
    clave: string
    estado: string
    codigo: string
    descripcion: string
    cambios?: { campo: string; antes: string; despues: string }[]
  }[]
  real?: {
    registros?: { id: string; estado: string; codigo: string; descripcion: string }[]
    verificacion?: { discrepancias: { clave: string }[] }
  } | null
}

type EnvioFactura = { envio: Envio; detalle: DetalleEnvio; clave: string }

function Valor({ etiqueta, valor }: { etiqueta: string; valor: string }) {
  return (
    <div className="flex flex-col gap-0.5 border-b py-2 last:border-0">
      <dt className="text-xs text-muted-foreground">{etiqueta}</dt>
      <dd className="font-medium">{valor || "—"}</dd>
    </div>
  )
}

function Tratamiento({ factura }: { factura: FacturaAjustable }) {
  const actual = columnas({ ...factura, ajuste: null })
  const propuesto = columnas(factura)
  const filas = [
    { etiqueta: "Concepto en el IRPF", actual: actual.concepto, propuesto: propuesto.concepto },
    { etiqueta: "Gasto en el IRPF", actual: formatEuros(actual.irpf), propuesto: formatEuros(propuesto.irpf) },
    { etiqueta: "IVA deducible", actual: formatEuros(actual.deducible), propuesto: formatEuros(propuesto.deducible) },
    { etiqueta: "Bien afecto o de inversión", actual: actual.bien, propuesto: propuesto.bien },
    { etiqueta: "Epígrafe", actual: actual.epigrafe, propuesto: propuesto.epigrafe },
  ]
  return (
    <section className="space-y-3" aria-label="Tratamiento fiscal">
      <div>
        <h3 className="font-heading text-base font-medium">Tratamiento fiscal</h3>
        <p className="text-xs text-muted-foreground">
          Lo anotado procede de la última consulta del LROE. La propuesta es el ajuste guardado localmente; no cambia el libro hasta su envío y comprobación.
        </p>
      </div>
      <div className="overflow-x-auto rounded-lg border">
        <table className="w-full min-w-96 text-sm">
          <thead className="bg-muted/40 text-left text-xs text-muted-foreground">
            <tr><th className="px-3 py-2">Dato</th><th className="px-3 py-2">Anotado en LROE</th><th className="px-3 py-2">Con ajuste local</th></tr>
          </thead>
          <tbody>
            {filas.map((fila) => (
              <tr key={fila.etiqueta} className="border-t">
                <th scope="row" className="px-3 py-2 text-left font-normal">{fila.etiqueta}</th>
                <td className="px-3 py-2">{fila.actual || "—"}</td>
                <td className="px-3 py-2">{fila.propuesto || "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="text-xs text-muted-foreground">
        IVA soportado y deducible son distintos: el segundo es la cuota que se lleva al cálculo del IVA. Revisa la factura original y la justificación antes de guardarlo.
      </p>
    </section>
  )
}

export function FacturaFicha({
  record,
  ejercicio,
  viewer,
  abrirDocumento,
}: {
  record: LroeRecord
  ejercicio: number
  viewer: ViewerRequest
  abrirDocumento: () => void
}) {
  const { index, ir, close } = useArchive()
  const { sesion } = useAcceso()
  const editable = !!obligadoActivo(sesion) && obligadoActivo(sesion)?.rol !== "lectura"
  const clave = claveAjusteFactura(record)
  const esFactura21 = subcapituloDe(record) === "2.1" && clave !== null
  const [revision, setRevision] = useState<Revision | null>(null)
  const [cargando, setCargando] = useState(esFactura21)
  const [error, setError] = useState<string | null>(null)
  const [version, setVersion] = useState(0)
  const [envios, setEnvios] = useState<EnvioFactura[] | null>(null)
  const [errorEnvios, setErrorEnvios] = useState<string | null>(null)
  const [historialAbierto, setHistorialAbierto] = useState(false)
  const [editar, setEditar] = useState(false)
  const resumen = lroeSummary(record)

  useEffect(() => {
    if (!esFactura21) return
    let vivo = true
    fetchJson<Revision>(`lroe/ajustes/${ejercicio}`)
      .then((respuesta) => {
        if (!vivo) return
        setRevision(respuesta)
        setError(null)
      })
      .catch((reason: unknown) => {
        if (vivo) setError(reason instanceof Error ? reason.message : String(reason))
      })
      .finally(() => {
        if (vivo) setCargando(false)
      })
    return () => { vivo = false }
  }, [ejercicio, esFactura21, version])

  useEffect(() => {
    if (!historialAbierto) return
    if (!clave || !index.envios_lroe) return
    let vivo = true
    getJson<{ envios: Envio[] }>(index.envios_lroe)
      .then(async ({ envios: lista }) => {
        const candidatos = lista.filter((envio) => envio.ejercicio === String(ejercicio) && envio.subcapitulo === "2.1")
        const respuestas = await Promise.allSettled(candidatos.map(async (envio) => ({
          envio,
          detalle: await fetchJson<DetalleEnvio>(`lroe/envio/${envio.carpeta.split("/").pop()}`),
        })))
        if (!vivo) return
        const fallidos = respuestas.some((resultado) => resultado.status === "rejected")
        setErrorEnvios(fallidos ? "No se pudieron leer todos los expedientes. Consulta Envíos a Hacienda para revisar el historial completo." : null)
        setEnvios(respuestas.flatMap((resultado) => {
          if (resultado.status !== "fulfilled" || !resultado.value.detalle.registros.some((item) => item.clave === clave)) return []
          return [{ ...resultado.value, clave }]
        }).toSorted((a, b) => b.envio.momento.localeCompare(a.envio.momento)))
      })
      .catch((reason: unknown) => {
        if (!vivo) return
        setErrorEnvios(reason instanceof Error ? reason.message : String(reason))
        setEnvios([])
      })
    return () => { vivo = false }
  }, [clave, ejercicio, historialAbierto, index.envios_lroe])

  const coincidentes = revision?.facturas.filter((factura) => factura.clave === clave) ?? []
  const factura = coincidentes.length === 1 ? coincidentes[0] : null
  const alGuardar = () => {
    setEditar(false)
    setRevision(null)
    setError(null)
    setCargando(true)
    setVersion((actual) => actual + 1)
  }
  const irDesdeFicha = (destino: Destino) => { close(); ir(destino) }
  const primerDocumento = viewer.files.find((archivo) => archivo.label === "Factura")

  return (
    <div className="space-y-5 overflow-y-auto p-4 text-sm">
      <div className="flex flex-wrap items-center gap-2">
        <Badge variant="outline">{record.tipo === "gasto" ? "Gasto" : record.tipo === "ingreso" ? "Ingreso" : "Bien"}</Badge>
        <Badge variant="outline">LROE: {record.estado_lroe || "sin estado"}</Badge>
        {factura?.ajuste && <Badge variant="secondary">Ajuste local: {factura.estado}</Badge>}
      </div>
      <dl className="grid gap-x-5 rounded-lg border px-3 sm:grid-cols-2">
        <Valor etiqueta="Factura o referencia" valor={resumen.number} />
        <Valor etiqueta="Contraparte" valor={resumen.counterpart ?? ""} />
        <Valor etiqueta="Fecha de expedición" valor={record.fecha ? formatDate(record.fecha) : ""} />
        <Valor etiqueta="Total de la exportación" valor={resumen.total === null ? "" : formatEuros(toCents(resumen.total))} />
      </dl>
      <section className="space-y-2">
        <h3 className="font-heading text-base font-medium">Documento y origen</h3>
        {primerDocumento ? (
          <Button variant="outline" size="sm" onClick={abrirDocumento}>Ver PDF de la factura</Button>
        ) : (
          <p className="text-muted-foreground">No hay factura original enlazada a esta anotación. Los datos siguientes proceden de la exportación del LROE.</p>
        )}
        <p className="text-xs text-muted-foreground">{viewer.description}. La pestaña Datos conserva todos los campos de la exportación.</p>
      </section>
      {esFactura21 && (
        <>
          {cargando && <Skeleton className="h-24 w-full" />}
          {error && <Alert variant="destructive"><AlertDescription>No se pudo consultar el estado actual de la factura: {error}. El PDF y la exportación siguen disponibles.</AlertDescription></Alert>}
          {!cargando && !error && coincidentes.length !== 1 && (
            <Alert><AlertDescription>La última consulta del LROE no permite identificar de forma única esta factura para editarla. Revisa la consulta y los ajustes del ejercicio antes de guardar cambios.</AlertDescription></Alert>
          )}
          {factura && (
            <>
              <p className="text-xs text-muted-foreground">Última consulta del LROE: {revision?.consulta || "sin fecha indicada"}. El ajuste {factura.estado === "aplicado" ? "figura aplicado en esa consulta" : factura.estado === "pendiente" ? "está guardado localmente y aún no consta aplicado" : factura.ajuste ? `tiene estado ${factura.estado}` : "aún no se ha guardado"}.</p>
              <Tratamiento factura={factura} />
              {factura.avisos.length > 0 && <Alert><AlertDescription>{factura.avisos.join(" · ")}</AlertDescription></Alert>}
              {editable && (
                <section className="rounded-lg border">
                  <Button variant="ghost" className="w-full justify-start" aria-expanded={editar} onClick={() => setEditar((actual) => !actual)}>{editar ? "Cerrar edición" : factura.ajuste ? "Modificar ajuste" : "Completar tratamiento fiscal"}</Button>
                  {revision && <div hidden={!editar}><FichaAjuste key={`${factura.clave}#${JSON.stringify(factura.ajuste)}`} factura={factura} revision={revision} onSaved={alGuardar} cabecera={false} /></div>}
                </section>
              )}
              {editable && factura.estado === "pendiente" && factura.huella && (
                <Button onClick={() => irDesdeFicha({ ejercicio, pagina: "libro", seccion: "ajustes", elemento: destinoRechazados("ajustes_2_1", [factura.clave]) })}>
                  Preparar modificación de esta factura
                </Button>
              )}
              <Button variant="link" className="h-auto p-0" onClick={() => irDesdeFicha({ ejercicio, pagina: "libro", seccion: "ajustes", elemento: factura.clave })}>Ver acciones avanzadas sobre esta factura</Button>
            </>
          )}
        </>
      )}
      {!esFactura21 && record.tipo === "gasto" && <Button variant="outline" size="sm" onClick={() => irDesdeFicha({ ejercicio, pagina: "libro", seccion: "sin-factura" })}>Ir a Gastos sin factura</Button>}
      {record.tipo === "bien" && <Button variant="outline" size="sm" onClick={() => irDesdeFicha({ ejercicio, pagina: "libro", seccion: "bienes" })}>Ir a Bienes</Button>}
      <section className="space-y-2 border-t pt-4">
        <h3 className="font-heading text-base font-medium">Expedientes y versiones comunicadas</h3>
        {clave && <Button variant="outline" size="sm" aria-expanded={historialAbierto} onClick={() => setHistorialAbierto((actual) => !actual)}>{historialAbierto ? "Ocultar historial" : "Consultar historial de la factura"}</Button>}
        {historialAbierto && (!clave || !index.envios_lroe ? <p className="text-muted-foreground">Consulta el historial de esta anotación en Envíos a Hacienda.</p> : envios === null ? <Skeleton className="h-12 w-full" /> : envios.length === 0 ? <p className="text-muted-foreground">No se ha encontrado un expediente vinculado a esta factura en el historial disponible.</p> : (
          <ul className="space-y-2">
            {envios.map((item) => {
              const registro = item.detalle.registros.find((fila) => fila.clave === clave)
              return <li key={item.envio.carpeta} className="rounded-lg border p-3">
                <div className="flex flex-wrap items-center justify-between gap-2"><span className="font-medium">{item.envio.nombre}</span><span className="text-xs text-muted-foreground">{formatDate(item.envio.momento.slice(0, 10))}</span></div>
                <p className="text-muted-foreground">{estadoEnvioFactura(item.envio, item.detalle, item.clave)}</p>
                {registro?.cambios && registro.cambios.length > 0 && <p className="text-xs text-muted-foreground">{registro.cambios.length} campos en la petición preparada de {item.envio.operacion}. Consulta el expediente para ver la petición, los intentos y las respuestas disponibles.</p>}
                <Button variant="link" className="h-auto p-0" onClick={() => irDesdeFicha({ ejercicio, pagina: "libro", seccion: "envios", elemento: item.envio.carpeta })}>Abrir expediente <ExternalLink className="size-3" /></Button>
              </li>
            })}
          </ul>
        ))}
        {historialAbierto && errorEnvios && <Alert variant="destructive"><AlertDescription>{errorEnvios}</AlertDescription></Alert>}
        <Button variant="outline" size="sm" onClick={() => irDesdeFicha({ ejercicio, pagina: "libro", seccion: "envios" })}>Ver todos los envíos</Button>
      </section>
    </div>
  )
}
