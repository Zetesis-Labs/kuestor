import { Fragment, useEffect, useState } from "react"
import { ChevronDown, ChevronRight } from "lucide-react"

import { useArchive } from "@/components/archive"
import {
  DialogoConciliacion,
  type Conciliacion,
} from "@/components/lroe-conciliacion"
import { useAcceso } from "@/components/sesion"
import { obligadoActivo } from "@/lib/acceso"
import {
  destinoRechazados,
  type OperacionLote,
} from "@/components/lote-lroe-view"
import {
  PrepareForm,
  SendDialog,
  type SendTarget,
} from "@/components/lroe-envio"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useLoad } from "@/hooks/use-json"
import { clearCache, fetchJson, fileUrl, getJson } from "@/lib/api"
import { bloqueoReal, type Esperada } from "@/lib/lroe"
import { formatDate } from "@/lib/text"

type Pending = { esperadas: number; pendientes: Esperada[] }

type Shipment = {
  carpeta: string
  nombre: string
  momento: string
  operacion: string
  ejercicio: string
  estado: string
  registros: number
  subcapitulo: string
  cambios: number
  solo_pruebas: boolean
  pruebas: string | null
  ensayo_valido?: string | null
  real: string | null
  verificacion_pruebas: number | null
  requiere_verificacion?: boolean
  bloqueo_real?: string
  verificacion_real: number | null
  conciliacion?: {
    momento: string
    resultado: "coincide" | "difiere"
    discrepancias: number
  }
}

type Cambio = { campo: string; antes: string; despues: string }

type Discrepancia = { clave: string; detalle: string }
type ResultadoRegistro = {
  id: string
  estado: string
  codigo: string
  descripcion: string
}

type Intento = {
  tipo: string
  registros?: ResultadoRegistro[]
  verificacion?: { discrepancias: Discrepancia[] }
}

type Ficha = {
  motivo?: string
  peticion?: string
  reintentables?: string[]
  documento?: { ruta: string; sha256: string }
  registros: {
    clave: string
    titulo: string
    estado: string
    codigo: string
    descripcion: string
    cambios?: Cambio[]
  }[]
  pruebas: Intento | null
  real: Intento | null
  conciliacion?: Conciliacion
  conciliaciones?: Conciliacion[]
}

const OPERATIONS: Record<string, string> = {
  A00: "Alta",
  M00: "Modificación",
  AN0: "Anulación",
}

function operacionDeRechazo(shipment: Shipment): OperacionLote | null {
  if (shipment.subcapitulo === "2.1") {
    if (shipment.operacion === "M00") return "ajustes_2_1"
    if (shipment.operacion === "AN0") return "anulacion_2_1"
  }
  if (shipment.subcapitulo === "2.2") {
    if (shipment.operacion === "M00") return "modificacion_2_2"
    if (shipment.operacion === "AN0") return "anulacion_2_2"
  }
  return null
}

function Verificado({ count }: { count: number | null }) {
  if (count === null) return null
  return (
    <span
      className={`block text-xs ${count ? "text-destructive" : "text-muted-foreground"}`}
    >
      {count
        ? `${count} anotaciones no quedaron como se enviaron`
        : "verificado"}
    </span>
  )
}

// EnviosLroeView lista los expedientes de escritura en el LROE con lo que cambia cada uno y sus envíos.
export function EnviosLroeView() {
  const { index, location, navigate, refresh } = useArchive()
  const { sesion } = useAcceso()
  const titular = obligadoActivo(sesion)?.rol === "titular"
  const [consultar, setConsultar] = useState<Shipment | null>(null)
  const [pending, setPending] = useState<Pending | null>(null)
  const [shipments, setShipments] = useState<Shipment[] | null>(null)
  const [version, setVersion] = useState(0)
  const [target, setTarget] = useState<SendTarget | null>(null)
  const [open, setOpen] = useState<string | null>(location.elemento)

  const reload = () => {
    clearCache()
    setVersion((value) => value + 1)
  }

  useEffect(() => {
    fetchJson<Pending>("lroe/pendientes")
      .then(setPending)
      .catch(() => setPending(null))
    if (index.envios_lroe) {
      getJson<{ envios: Shipment[] }>(index.envios_lroe)
        .then((file) => setShipments(file.envios.slice().reverse()))
        .catch(() => setShipments([]))
    }
  }, [index, version])

  const toTarget = (shipment: Shipment, real: boolean): SendTarget => ({
    carpeta: shipment.carpeta,
    nombre: shipment.nombre,
    registros: shipment.registros,
    operacion: shipment.operacion,
    ejercicio: shipment.ejercicio,
    real,
  })

  return (
    <section className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">
        Cada expediente es una petición al LROE ya preparada y validada contra
        el esquema oficial. En Hacienda no se escribe nada hasta que lo envías
        al real; antes se prueba en el entorno de pruebas de Batuz.
      </p>
      {pending && pending.esperadas > 0 && (
        <div className="flex flex-col gap-2 text-sm">
          <Button
            type="button"
            variant="link"
            className={`h-auto justify-start px-0 ${pending.pendientes.length ? "text-destructive" : "text-exito"}`}
            onClick={() => navigate("discrepancias", "cola")}
          >
            {pending.pendientes.length
              ? `${pending.pendientes.length} de ${pending.esperadas} anotaciones esperadas sin cuadrar`
              : `${pending.esperadas} anotaciones esperadas, todas en el LROE`}
          </Button>
          {pending.pendientes.length > 0 && (
            <div className="max-w-xs">
              <PrepareForm pendientes={pending.pendientes} onDone={reload} />
            </div>
          )}
        </div>
      )}
      {!shipments ? (
        <Skeleton className="h-24 w-full" />
      ) : shipments.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          No hay expedientes de envío.
        </p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-6" />
              <TableHead>Expediente</TableHead>
              <TableHead>Operación</TableHead>
              <TableHead className="text-right">Anotaciones</TableHead>
              <TableHead className="text-right">Cambios</TableHead>
              <TableHead>Pruebas</TableHead>
              <TableHead>Real</TableHead>
              <TableHead />
            </TableRow>
          </TableHeader>
          <TableBody>
            {shipments.map((shipment) => {
              const blocked =
                shipment.bloqueo_real === undefined
                  ? bloqueoReal(shipment)
                  : shipment.bloqueo_real || null
              const expanded = open === shipment.carpeta
              return (
                <Fragment key={shipment.carpeta}>
                  <TableRow
                    className="cursor-pointer"
                    onClick={() => setOpen(expanded ? null : shipment.carpeta)}
                  >
                    <TableCell>
                      {expanded ? (
                        <ChevronDown className="size-4" />
                      ) : (
                        <ChevronRight className="size-4" />
                      )}
                    </TableCell>
                    <TableCell>
                      <span className="font-medium">{shipment.nombre}</span>
                      <span className="block text-xs text-muted-foreground">
                        {formatDate(shipment.momento.slice(0, 10))}
                      </span>
                    </TableCell>
                    <TableCell>
                      {OPERATIONS[shipment.operacion] ?? shipment.operacion}{" "}
                      {shipment.subcapitulo} · {shipment.ejercicio}
                      {shipment.solo_pruebas && (
                        <Badge variant="outline" className="ml-2">
                          solo pruebas
                        </Badge>
                      )}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {shipment.registros}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {shipment.cambios || "—"}
                    </TableCell>
                    <TableCell>
                      {shipment.pruebas ?? "—"}
                      <Verificado count={shipment.verificacion_pruebas} />
                      {shipment.ensayo_valido &&
                        !(shipment.pruebas ?? "").startsWith("Correcto") && (
                          <span className="block text-xs text-muted-foreground">
                            Vale el ensayo correcto del{" "}
                            {formatDate(shipment.ensayo_valido.slice(0, 10))}
                          </span>
                        )}
                    </TableCell>
                    <TableCell>
                      <span>
                        {shipment.estado === "confirmado_por_consulta"
                          ? "Confirmado por consulta"
                          : shipment.estado === "sin_respuesta"
                            ? "Sin respuesta"
                            : (shipment.real ?? "—")}
                      </span>
                      {shipment.conciliacion && (
                        <span className="block text-xs text-muted-foreground">
                          Consulta del{" "}
                          {formatDate(
                            shipment.conciliacion.momento.slice(0, 10)
                          )}
                          {shipment.conciliacion.resultado === "difiere" &&
                            ` · ${shipment.conciliacion.discrepancias} diferencias`}
                        </span>
                      )}
                      <Verificado count={shipment.verificacion_real} />
                    </TableCell>
                    <TableCell onClick={(event) => event.stopPropagation()}>
                      {titular &&
                        !shipment.solo_pruebas &&
                        ["sin_respuesta", "confirmado_por_consulta"].includes(
                          shipment.estado
                        ) && (
                          <Button
                            type="button"
                            variant="outline"
                            size="xs"
                            onClick={() => setConsultar(shipment)}
                          >
                            Consultar resultado
                          </Button>
                        )}
                      {shipment.estado === "preparado" && (
                        <div className="flex flex-col items-start gap-1">
                          {(shipment.solo_pruebas ||
                            !shipment.ensayo_valido) && (
                            <Button
                              type="button"
                              variant="outline"
                              size="xs"
                              onClick={() =>
                                setTarget(toTarget(shipment, false))
                              }
                            >
                              Probar en pruebas
                            </Button>
                          )}
                          {!shipment.solo_pruebas && (
                            <Button
                              type="button"
                              variant="destructive"
                              size="xs"
                              disabled={blocked !== null}
                              title={blocked ?? undefined}
                              onClick={() =>
                                setTarget(toTarget(shipment, true))
                              }
                            >
                              Enviar al LROE real
                            </Button>
                          )}
                        </div>
                      )}
                    </TableCell>
                  </TableRow>
                  {expanded && (
                    <TableRow>
                      <TableCell colSpan={8} className="bg-muted/30">
                        {blocked && shipment.estado === "preparado" && (
                          <p className="mb-2 text-xs text-muted-foreground">
                            {blocked}
                          </p>
                        )}
                        <FichaEnvio
                          carpeta={shipment.carpeta}
                          version={version}
                          copia={shipment.subcapitulo === "2.1"}
                          anulacion={shipment.operacion === "AN0"}
                          muestraMotivo={
                            shipment.operacion === "AN0" ||
                            shipment.operacion === "M00" ||
                            shipment.subcapitulo.startsWith("3.")
                          }
                          reintento={operacionDeRechazo(shipment)}
                          reintentoBien={
                            shipment.subcapitulo.startsWith("3.") &&
                            shipment.operacion !== "A00"
                          }
                          reintentoAltaBien={
                            shipment.subcapitulo.startsWith("3.") &&
                            shipment.operacion === "A00"
                          }
                          subcapitulo={shipment.subcapitulo}
                          ejercicio={shipment.ejercicio}
                        />
                      </TableCell>
                    </TableRow>
                  )}
                </Fragment>
              )
            })}
          </TableBody>
        </Table>
      )}
      {consultar && (
        <DialogoConciliacion
          expediente={consultar}
          onClose={() => setConsultar(null)}
          onConsultado={reload}
        />
      )}
      {target && (
        <SendDialog
          target={target}
          onClose={() => setTarget(null)}
          onSent={(result) => {
            reload()
            if (
              target.real &&
              (result.estado === "enviado" || result.estado === "parcial")
            ) {
              refresh()
            }
          }}
        />
      )}
    </section>
  )
}

function Discrepancias({
  donde,
  intento,
}: {
  donde: string
  intento: Intento | null
}) {
  const list = intento?.verificacion?.discrepancias ?? []
  if (list.length === 0) return null
  return (
    <Alert variant="destructive" className="mb-3">
      <AlertTitle>
        Verificación en {donde}: {list.length} anotaciones no quedaron como se
        enviaron
      </AlertTitle>
      <AlertDescription>
        <ul className="list-disc pl-4">
          {list.map((item) => (
            <li key={item.clave}>
              <span className="font-mono">{item.clave}</span>: {item.detalle}
            </li>
          ))}
        </ul>
      </AlertDescription>
    </Alert>
  )
}

function FichaEnvio({
  carpeta,
  version,
  copia,
  anulacion,
  muestraMotivo,
  reintento,
  reintentoBien,
  reintentoAltaBien,
  subcapitulo,
  ejercicio,
}: {
  carpeta: string
  version: number
  copia: boolean
  anulacion: boolean
  muestraMotivo: boolean
  reintento: OperacionLote | null
  reintentoBien: boolean
  reintentoAltaBien: boolean
  subcapitulo: string
  ejercicio: string
}) {
  const { ir } = useArchive()
  const { data, error } = useLoad(
    () => fetchJson<Ficha>(`lroe/envio/${carpeta.split("/").pop()}`),
    `${carpeta}#${version}`
  )
  if (error) return <span className="text-destructive">{error}</span>
  if (!data) return <Skeleton className="h-16 w-full" />
  const historial =
    data.conciliaciones ?? (data.conciliacion ? [data.conciliacion] : [])
  return (
    <div className="flex flex-col gap-3 text-sm">
      {muestraMotivo && data.motivo && (
        <p>
          <span className="font-medium">Motivo:</span> {data.motivo}
        </p>
      )}
      {data.documento && (
        <a
          href={fileUrl(data.documento.ruta)}
          target="_blank"
          rel="noreferrer"
          className="w-fit underline underline-offset-4"
        >
          Abrir PDF de la factura recibida
        </a>
      )}
      {data.conciliacion && (
        <p className="text-muted-foreground">
          {data.conciliacion.resultado === "coincide"
            ? "La última consulta confirma que todas las anotaciones coinciden con lo enviado."
            : "La última consulta contiene diferencias: el resultado del envío sigue incierto."}{" "}
          El acuse sigue sin recuperarse y el reenvío permanece bloqueado.
        </p>
      )}
      <Discrepancias donde="pruebas" intento={data.pruebas} />
      <Discrepancias donde="el LROE real" intento={data.real} />
      {data.pruebas?.registros && data.pruebas.registros.length > 0 && (
        <section
          aria-label="Resultados del ensayo en pruebas"
          className="flex flex-col gap-2"
        >
          <h3 className="font-medium">Resultados del ensayo en pruebas</h3>
          <table className="w-full max-w-3xl text-xs">
            <thead>
              <tr className="border-b text-left">
                <th className="py-1 pr-3">Anotación</th>
                <th className="py-1">Resultado</th>
              </tr>
            </thead>
            <tbody>
              {data.pruebas.registros.map((resultado, indice) => (
                <tr
                  key={`${resultado.id}-${indice}`}
                  className="border-b last:border-0"
                >
                  <td className="py-1 pr-3">
                    {data.registros.find(
                      (registro) => registro.clave === resultado.id
                    )?.titulo ?? resultado.id}
                  </td>
                  <td
                    className={
                      resultado.estado === "Correcto"
                        ? "py-1"
                        : "py-1 text-destructive"
                    }
                  >
                    {resultado.estado} {resultado.codigo}{" "}
                    {resultado.descripcion}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
      {data.real && <h3 className="font-medium">Resultado en el LROE real</h3>}
      {data.registros.map((registro) => (
        <div key={registro.clave} className="flex flex-col gap-1">
          <span className="font-medium">
            {registro.titulo}
            {registro.estado && (
              <span
                className={`ml-2 text-xs ${registro.estado === "Correcto" ? "text-muted-foreground" : "text-destructive"}`}
              >
                {registro.estado} {registro.codigo} {registro.descripcion}
              </span>
            )}
          </span>
          {data.conciliacion && (
            <span className="text-xs text-muted-foreground">
              {data.conciliacion.discrepancias.some(
                (diferencia) => diferencia.clave === registro.clave
              )
                ? "Difiere en la última consulta"
                : "Coincide con lo enviado"}
            </span>
          )}
          {registro.cambios && registro.cambios.length > 0 ? (
            <table className="w-full max-w-3xl text-xs">
              <tbody>
                {registro.cambios.map((cambio) => (
                  <tr key={cambio.campo} className="border-b last:border-0">
                    <td className="py-0.5 pr-3 text-muted-foreground">
                      {cambio.campo}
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
          ) : copia && !anulacion ? (
            <span className="text-xs text-muted-foreground">
              Se envía tal como está anotada.
            </span>
          ) : null}
        </div>
      ))}
      {reintento && data.reintentables && data.reintentables.length > 0 && (
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={() =>
            ir({
              ejercicio: Number(ejercicio),
              pagina: "libro",
              seccion: reintento.endsWith("2_1") ? "ajustes" : "sin-factura",
              elemento: destinoRechazados(reintento, data.reintentables!),
            })
          }
        >
          Revisar rechazados ({data.reintentables.length})
        </Button>
      )}
      {reintentoBien && data.reintentables && data.reintentables.length > 0 && (
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={() =>
            ir({
              ejercicio: Number(ejercicio),
              pagina: "libro",
              seccion: "bienes",
              elemento: data.reintentables![0],
            })
          }
        >
          Revisar bien rechazado
        </Button>
      )}
      {reintentoAltaBien &&
        data.reintentables &&
        data.reintentables.length > 0 && (
          <div className="flex flex-wrap items-center gap-2">
            {data.peticion && (
              <a
                href={fileUrl(`${carpeta}/${data.peticion}`)}
                target="_blank"
                rel="noreferrer"
                className="underline underline-offset-4"
              >
                Abrir petición original rechazada
              </a>
            )}
            <Button
              type="button"
              variant="outline"
              onClick={() =>
                ir({
                  ejercicio: Number(ejercicio),
                  pagina: "libro",
                  seccion: "bienes",
                })
              }
            >
              Preparar nueva alta del {subcapitulo}
            </Button>
          </div>
        )}
      {historial.length > 0 && (
        <div className="flex flex-col gap-3 border-t pt-3">
          <h3 className="font-medium">Historial de consultas del resultado</h3>
          {historial
            .slice()
            .reverse()
            .map((consulta) => (
              <div key={consulta.momento} className="flex flex-col gap-1">
                <p>
                  {consulta.momento} ·{" "}
                  {consulta.resultado === "coincide"
                    ? "El libro coincide"
                    : "Consulta con diferencias"}
                </p>
                {consulta.discrepancias.length > 0 && (
                  <ul className="list-disc pl-4">
                    {consulta.discrepancias.map((diferencia, indice) => (
                      <li key={`${diferencia.clave}-${indice}`}>
                        <span className="font-mono text-xs">
                          {diferencia.clave}
                        </span>
                        : {diferencia.detalle}
                      </li>
                    ))}
                  </ul>
                )}
                <div className="flex flex-wrap gap-3">
                  {consulta.consultas.map((ruta, indice) => (
                    <a
                      key={ruta}
                      href={fileUrl(`${carpeta}/${ruta}`)}
                      target="_blank"
                      rel="noreferrer"
                      className="underline underline-offset-4"
                    >
                      Consulta {indice + 1}
                    </a>
                  ))}
                </div>
              </div>
            ))}
        </div>
      )}
    </div>
  )
}
