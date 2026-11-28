import { useEffect, useState } from "react"
import { ArrowRight, Download, Save, Search } from "lucide-react"

import { Modelo349Datos } from "@/components/modelo349-datos"
import { useArchive } from "@/components/archive"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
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
import { SIN_SESION, postJson } from "@/lib/api"
import { formatEuros, toCents } from "@/lib/importes"
import {
  MESES349,
  CLAVES349,
  datosModeloIniciales349,
  type DatosModelo349,
  clasificacionInicial349,
  type Clasificacion349,
  type Periodo349,
  type ResultadoVIES349,
  type Revision349,
  type RevisionROI349,
} from "@/lib/modelo349"
import type { YearSummary } from "@/lib/types"

const SELECT =
  "h-9 rounded-lg border border-input bg-transparent px-2 text-sm focus-visible:outline-2 focus-visible:outline-ring"
const mensaje = (error: unknown) =>
  error instanceof Error ? error.message : String(error)
const estadosROI: Record<RevisionROI349["estado"], string> = {
  desconocido: "Sin comprobar",
  no_inscrito: "No inscrito",
  solicitado: "Solicitado",
  inscrito: "Inscrito",
  baja: "Baja",
}

function ResultadoVIES({ resultado }: { resultado?: ResultadoVIES349 }) {
  if (!resultado)
    return <p className="text-xs text-muted-foreground">Sin comprobar</p>
  const estados = {
    valido: "Válido",
    no_valido: "No válido",
    no_disponible: "Servicio no disponible",
  }
  return (
    <div className="space-y-1 text-xs text-muted-foreground">
      <p>NIF-IVA consultado: {resultado.nif_iva}</p>
      <p>
        {estados[resultado.estado]} · Consultado: {resultado.consultado_el} ·
        Respuesta: {resultado.fecha_respuesta}
      </p>
      {resultado.referencia && <p>Referencia: {resultado.referencia}</p>}
      {resultado.motivo && <p>{resultado.motivo}</p>}
    </div>
  )
}

export function Modelo349View({
  year,
  modoFicha = false,
}: {
  year: YearSummary
  modoFicha?: boolean
}) {
  const { ir, location } = useArchive()
  const partesRuta = location.elemento?.split("|") ?? []
  const periodoEnRuta =
    partesRuta[0] === "349" &&
    partesRuta[1] === String(year.ejercicio) &&
    (/^(0[1-9]|1[0-2])$/.test(partesRuta[2] ?? "") ||
      /^[1-4]T$/.test(partesRuta[2] ?? ""))
      ? partesRuta[2]
      : "01"
  const codigo = periodoEnRuta
  const [revision, setRevision] = useState<Revision349 | null>(null)
  const [clasificaciones, setClasificaciones] = useState<
    Record<string, Clasificacion349>
  >({})
  const [periodo, setPeriodo] = useState<Periodo349>({
    ejercicio: year.ejercicio,
    codigo: periodoEnRuta,
  })
  const [datosModelo, setDatosModelo] = useState<DatosModelo349>(
    datosModeloIniciales349
  )
  const [contacto, setContacto] = useState("")
  const [telefono, setTelefono] = useState("")
  const [roi, setRoi] = useState<RevisionROI349>({
    estado: "desconocido",
    comprobado_el: "",
    fuente: "",
  })
  const [sucio, setSucio] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState("")
  const [resultado, setResultado] = useState("")
  const [descartes, setDescartes] = useState<Record<string, string>>({})

  useEffect(() => {
    let activo = true
    fetch(
      `/archivo/modelos/349?${new URLSearchParams({ ejercicio: String(year.ejercicio), periodo: codigo })}`
    )
      .then(async (respuesta) => {
        if (respuesta.status === 401)
          window.dispatchEvent(new Event(SIN_SESION))
        if (!respuesta.ok) throw new Error(await respuesta.text())
        return (await respuesta.json()) as Revision349
      })
      .then((datos) => {
        if (!activo) return
        setRevision(datos)
        setDatosModelo({
          ...datosModeloIniciales349(),
          ...datos.datos_modelo,
          operaciones: datos.datos_modelo?.operaciones ?? [],
          rectificaciones: datos.datos_modelo?.rectificaciones ?? [],
        })
        setClasificaciones(datos.clasificaciones)
        setPeriodo(datos.borrador.periodo)
        setContacto(datos.declarante.contacto)
        setTelefono(datos.declarante.telefono)
        setRoi(datos.revision_roi)
        setDescartes({})
        setSucio(false)
        setError("")
      })
      .catch((razon: unknown) => {
        if (activo) setError(mensaje(razon))
      })
    return () => {
      activo = false
    }
  }, [year.ejercicio, codigo])

  const cambiar = (id: string, valor: Clasificacion349) => {
    setClasificaciones((previas) => ({ ...previas, [id]: valor }))
    setSucio(true)
    setResultado("")
  }

  const cambiarROI = (valor: RevisionROI349) => {
    setRoi(valor)
    setSucio(true)
    setResultado("")
  }

  const resultadoVies = (pais: string, nif: string) => {
    const numero = nif.trim().toUpperCase()
    const paisNormalizado =
      pais.trim().toUpperCase() === "GR" ? "EL" : pais.trim().toUpperCase()
    const numeroNormalizado = numero.startsWith("GR")
      ? `EL${numero.slice(2)}`
      : numero
    const verificaciones = revision?.verificaciones_vies ?? {}
    return (
      verificaciones[numeroNormalizado] ??
      verificaciones[`${paisNormalizado}${numeroNormalizado}`]
    )
  }

  const consultarVies = async (
    destino: "declarante" | "operador",
    pais?: string,
    nifIVA?: string
  ) => {
    if (!revision || sucio || ocupado) return
    setOcupado(true)
    setError("")
    setResultado("")
    try {
      const datos = await postJson<Revision349>("modelos/349/vies", {
        periodo,
        huella_libro: revision.huella_libro,
        huella_revision: revision.huella_revision,
        destino,
        ...(destino === "operador" ? { pais, nif_iva: nifIVA } : {}),
      })
      setRevision(datos)
      setResultado("Consulta VIES registrada. Revisa el resultado y su fecha.")
    } catch (razon) {
      setError(mensaje(razon))
    } finally {
      setOcupado(false)
    }
  }

  const guardar = async (formato?: "txt" | "349" | "json" | "pdf") => {
    if (!revision) return
    setOcupado(true)
    setError("")
    setResultado("")
    const peticion = {
      periodo,
      clasificaciones,
      datos_modelo: datosModelo,
      declarante: { contacto, telefono },
      revision_roi: roi,
      huella_libro: revision.huella_libro,
      huella_revision: revision.huella_revision,
      descartar_clasificaciones: descartes,
    }
    try {
      if (formato) {
        const respuesta = await fetch("/archivo/modelos/349/exportar", {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            "X-Archivo-Panel": "1",
          },
          body: JSON.stringify({ ...peticion, formato }),
        })
        if (respuesta.status === 401)
          window.dispatchEvent(new Event(SIN_SESION))
        if (!respuesta.ok) throw new Error(await respuesta.text())
        const url = URL.createObjectURL(await respuesta.blob())
        const enlace = document.createElement("a")
        enlace.href = url
        enlace.download = `349-${year.ejercicio}-${codigo}.${formato}`
        document.body.append(enlace)
        enlace.click()
        enlace.remove()
        window.setTimeout(() => URL.revokeObjectURL(url), 1000)
        setResultado("Fichero descargado. La declaración sigue sin presentar.")
      } else {
        const datos = await postJson<Revision349>("modelos/349", peticion)
        setRevision(datos)
        setDatosModelo({
          ...datosModeloIniciales349(),
          ...datos.datos_modelo,
          operaciones: datos.datos_modelo?.operaciones ?? [],
          rectificaciones: datos.datos_modelo?.rectificaciones ?? [],
        })
        setClasificaciones(datos.clasificaciones)
        setPeriodo(datos.borrador.periodo)
        setRoi(datos.revision_roi)
        setSucio(false)
        setDescartes({})
        setResultado("Criterios guardados y borrador recalculado.")
      }
    } catch (razon) {
      setError(mensaje(razon))
    } finally {
      setOcupado(false)
    }
  }

  if (!revision)
    return error ? (
      <Alert variant="destructive">
        <AlertTitle>No se pudo preparar el 349</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    ) : (
      <Skeleton className="h-72 w-full" />
    )

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="text-xs font-medium tracking-widest text-muted-foreground uppercase">
            Bizkaia · Declaración informativa
          </p>
          <h2 className="mt-1 text-2xl font-semibold tracking-tight">
            {modoFicha ? "Cálculo y revisión del 349" : "Modelo 349"}
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">
            {revision.declarante.nombre} ·{" "}
            {revision.declarante.nif || "Identidad del obligado pendiente"}
          </p>
        </div>
        {!modoFicha && (
          <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={sucio || ocupado}
              onClick={() =>
                ir({
                  ejercicio: year.ejercicio,
                  pagina: "declaraciones",
                  seccion: "expedientes",
                  elemento: `349|${year.ejercicio}|${codigo}`,
                })
              }
            >
              Ficha del período
            </Button>
            <label className="flex items-center gap-3 text-sm">
              Período
              <select
                aria-label="Período del 349"
                className={SELECT}
                value={codigo}
                disabled={sucio || ocupado}
                onChange={(e) => {
                  ir({
                    pagina: "declaraciones",
                    seccion: "349",
                    elemento: `349|${year.ejercicio}|${e.target.value}`,
                  })
                }}
              >
                <optgroup label="Mensual">
                  {MESES349.map((mes) => (
                    <option key={mes.codigo} value={mes.codigo}>
                      {mes.nombre} {year.ejercicio}
                    </option>
                  ))}
                </optgroup>
                <optgroup label="Trimestral">
                  {[1, 2, 3, 4].map((n) => (
                    <option key={n} value={`${n}T`}>
                      {n}T {year.ejercicio}
                    </option>
                  ))}
                </optgroup>
              </select>
            </label>
          </div>
        )}
      </div>
      <p className="max-w-3xl text-sm text-muted-foreground">
        Revisa las compras y ventas comunitarias del libro y confirma su devengo
        con la factura o el documento de transporte. Añade por separado las
        operaciones en consigna y las rectificaciones de períodos anteriores.
        Guardar o descargar no presenta la declaración.
      </p>
      {error && (
        <Alert variant="destructive">
          <AlertTitle>No se completó la operación</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      {resultado && (
        <p role="status" className="text-sm">
          {resultado}
        </p>
      )}
      {(revision.clasificaciones_desfasadas ?? []).length > 0 && (
        <Alert>
          <AlertTitle>El libro ha cambiado</AlertTitle>
          <AlertDescription>
            Revisa las clasificaciones desfasadas antes de exportar: sus datos
            de origen ya no coinciden con los confirmados.
            <div className="mt-3 space-y-3">
              {revision.clasificaciones_desfasadas.map((id) => (
                <label key={id} className="block space-y-1 text-sm">
                  Retirar la clasificación anterior de {id}: motivo
                  <Input
                    value={descartes[id] ?? ""}
                    placeholder="Indica por qué se retira; la decisión quedará en el historial"
                    onChange={(e) => {
                      setDescartes({ ...descartes, [id]: e.target.value })
                      setSucio(true)
                    }}
                  />
                </label>
              ))}
            </div>
          </AlertDescription>
        </Alert>
      )}
      <Card>
        <CardContent className="space-y-4 pt-6">
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="space-y-1 text-sm">
              Persona de contacto
              <Input
                value={contacto}
                maxLength={40}
                onChange={(e) => {
                  setContacto(e.target.value)
                  setSucio(true)
                }}
              />
            </label>
            <label className="space-y-1 text-sm">
              Teléfono de contacto
              <Input
                type="tel"
                value={telefono}
                maxLength={9}
                onChange={(e) => {
                  setTelefono(e.target.value)
                  setSucio(true)
                }}
              />
            </label>
          </div>
          {!datosModelo.sustitutiva && (
            <label className="flex items-start gap-2 text-sm">
              <input
                className="mt-1"
                type="checkbox"
                checked={periodo.declaracion_no_presentada ?? false}
                onChange={(e) => {
                  setPeriodo({
                    ...periodo,
                    declaracion_no_presentada: e.target.checked,
                  })
                  setSucio(true)
                }}
              />
              <span>
                Confirmo que no se ha presentado el 349 de este período. El
                fichero será una declaración ordinaria; para cambiar una
                presentada hace falta una sustitutiva.
              </span>
            </label>
          )}
          <details className="rounded-lg border p-3">
            <summary className="cursor-pointer text-sm font-medium">
              Modalidad de la declaración ·{" "}
              {datosModelo.sustitutiva ? "Sustitutiva" : "Ordinaria"}
            </summary>
            <div className="mt-3 space-y-3">
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="checkbox"
                  checked={datosModelo.sustitutiva}
                  onChange={(e) => {
                    setDatosModelo({
                      ...datosModelo,
                      sustitutiva: e.target.checked,
                    })
                    setSucio(true)
                  }}
                />
                Sustituir una declaración ya presentada de este período
              </label>
              {datosModelo.sustitutiva && (
                <>
                  <p className="text-sm text-muted-foreground">
                    La sustitutiva reemplaza la declaración anterior completa.
                    Comprueba que contiene todas las operaciones que deben
                    permanecer.
                  </p>
                  <label className="block space-y-1 text-sm">
                    Referencia de la declaración anterior
                    <Input
                      value={datosModelo.referencia_anterior}
                      onChange={(e) => {
                        setDatosModelo({
                          ...datosModelo,
                          referencia_anterior: e.target.value,
                        })
                        setSucio(true)
                      }}
                    />
                  </label>
                  <label className="block space-y-1 text-sm">
                    Motivo de la sustitución
                    <Input
                      value={datosModelo.motivo}
                      onChange={(e) => {
                        setDatosModelo({
                          ...datosModelo,
                          motivo: e.target.value,
                        })
                        setSucio(true)
                      }}
                    />
                  </label>
                </>
              )}
            </div>
          </details>
          {codigo.endsWith("T") && (
            <label className="flex items-start gap-2 text-sm">
              <input
                className="mt-1"
                type="checkbox"
                checked={periodo.trimestral_acreditado ?? false}
                onChange={(e) => {
                  setPeriodo({
                    ...periodo,
                    trimestral_acreditado: e.target.checked,
                  })
                  setSucio(true)
                }}
              />
              <span>
                Confirmo que las entregas y prestaciones declarables no superan
                50.000 € en este trimestre ni en ninguno de los cuatro
                anteriores. Las compras no cuentan para este umbral.
              </span>
            </label>
          )}
          {["02", "05", "08", "11"].includes(codigo) && (
            <label className="flex items-start gap-2 text-sm">
              <input
                className="mt-1"
                type="checkbox"
                checked={periodo.bimestre_truncado ?? false}
                onChange={(e) => {
                  setPeriodo({
                    ...periodo,
                    bimestre_truncado: e.target.checked,
                  })
                  setSucio(true)
                }}
              />
              <span>
                Declaración del bimestre por superar el umbral trimestral en el
                segundo mes.
              </span>
            </label>
          )}
        </CardContent>
      </Card>
      <Card>
        <CardContent className="space-y-4 pt-6">
          <div>
            <h3 className="font-medium">Situación ROI y consultas VIES</h3>
            <p className="mt-1 text-sm text-muted-foreground">
              Revisión manual del período. Indica en la fuente las fechas de
              efecto de altas y bajas y los cambios dentro del período; no se
              deduce de VIES. Si no tienes evidencia, deja «Sin comprobar». Una
              solicitud censal no equivale a la inscripción.
            </p>
          </div>
          {revision.perfil_roi && (
            <p className="text-sm text-muted-foreground">
              Perfil actual: {estadosROI[revision.perfil_roi.estado]} ·{" "}
              {revision.perfil_roi.comprobado_el || "fecha sin constar"} ·{" "}
              {revision.perfil_roi.fuente || "fuente sin constar"}. Este dato
              actual no determina la situación histórica del período.
            </p>
          )}
          <div className="grid gap-3 sm:grid-cols-3">
            <label className="space-y-1 text-sm">
              Situación ROI en el período
              <select
                className={`${SELECT} w-full`}
                aria-label="Situación ROI en el período"
                value={roi.estado}
                onChange={(e) =>
                  cambiarROI({
                    ...roi,
                    estado: e.target.value as RevisionROI349["estado"],
                  })
                }
              >
                {Object.entries(estadosROI).map(([clave, nombre]) => (
                  <option key={clave} value={clave}>
                    {nombre}
                  </option>
                ))}
              </select>
            </label>
            <label className="space-y-1 text-sm">
              Fecha comprobación ROI
              <Input
                type="date"
                value={roi.comprobado_el}
                onChange={(e) =>
                  cambiarROI({ ...roi, comprobado_el: e.target.value })
                }
              />
            </label>
            <label className="space-y-1 text-sm">
              Fuente de la situación ROI
              <Input
                value={roi.fuente}
                placeholder="Consulta o resolución y fechas de vigencia"
                onChange={(e) => cambiarROI({ ...roi, fuente: e.target.value })}
              />
            </label>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <Button
              type="button"
              variant="outline"
              disabled={ocupado || sucio || !revision.declarante.nif}
              onClick={() => void consultarVies("declarante")}
            >
              <Search /> Consultar VIES del declarante
            </Button>
            <ResultadoVIES
              resultado={resultadoVies("ES", revision.declarante.nif)}
            />
          </div>
          <p className="text-xs text-muted-foreground">
            Consulta actual; no acredita situación histórica ni la calificación
            fiscal de la factura.
          </p>
        </CardContent>
      </Card>
      {(revision.borrador.posibles ?? []).length > 0 && (
        <section className="space-y-3" aria-label="Gastos para revisar">
          <h3 className="font-medium">
            Gastos con indicios comunitarios para revisar
          </h3>
          <p className="text-sm text-muted-foreground">
            Revisa la factura y el transporte. Si procede, corrige primero la
            anotación en el LROE. Estos indicios no determinan por sí solos la
            inclusión en el 349 ni el tratamiento del IVA.
          </p>
          {revision.borrador.posibles.map((fila) => (
            <Card key={fila.registro_id}>
              <CardContent className="space-y-2 pt-5 text-sm">
                <div className="flex flex-wrap justify-between gap-2">
                  <div>
                    <strong>{fila.nombre || "Operador sin nombre"}</strong>
                    <p className="text-muted-foreground">
                      Factura {fila.numero || "sin número"} · {fila.fecha}
                    </p>
                  </div>
                  <span className="font-mono tabular-nums">
                    Base {formatEuros(toCents(fila.base))}
                  </span>
                </div>
                <p>
                  {fila.pais || "País sin constar"} ·{" "}
                  {fila.nif_iva || "Identificador sin constar"}
                </p>
                <p className="text-muted-foreground">{fila.motivo}</p>
                <Button
                  type="button"
                  variant="outline"
                  disabled={ocupado || sucio || !fila.pais || !fila.nif_iva}
                  onClick={() =>
                    void consultarVies("operador", fila.pais, fila.nif_iva)
                  }
                >
                  <Search /> Consultar VIES del operador {fila.numero}
                </Button>
                <ResultadoVIES
                  resultado={resultadoVies(fila.pais, fila.nif_iva)}
                />
              </CardContent>
            </Card>
          ))}
        </section>
      )}
      <section className="space-y-3">
        <h3 className="font-medium">Operaciones comunitarias detectadas</h3>
        <p className="text-sm text-muted-foreground">
          Se muestran también las pendientes de otros períodos para evitar
          omisiones. Clasifica las compras y ventas según su naturaleza; un
          proveedor comunitario no convierte una compra interior en
          intracomunitaria. El resumen agrupa únicamente el período elegido.
        </p>
        {(revision.borrador.candidatos ?? []).length === 0 && (
          <p className="rounded-lg border p-6 text-sm text-muted-foreground">
            No hay operaciones comunitarias identificadas en los libros
            importados.
          </p>
        )}
        {(revision.borrador.candidatos ?? []).map((fila) => {
          const valor =
            clasificaciones[fila.registro_id] ??
            clasificacionInicial349(fila, year.ejercicio)
          return (
            <Card key={fila.registro_id}>
              <CardContent className="space-y-3 pt-5">
                <div className="flex flex-wrap justify-between gap-2 text-sm">
                  <div>
                    <strong>{fila.nombre || "Operador sin nombre"}</strong>
                    <p className="text-muted-foreground">
                      Factura {fila.numero || "sin número"} · {fila.fecha}
                    </p>
                  </div>
                  <span className="font-mono tabular-nums">
                    Base {formatEuros(toCents(fila.base))}
                  </span>
                </div>
                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                  <label className="space-y-1 text-xs">
                    Operación
                    <select
                      className={`${SELECT} w-full`}
                      aria-label={`Operación ${fila.numero}`}
                      value={valor.clave_operacion}
                      onChange={(e) =>
                        cambiar(fila.registro_id, {
                          ...valor,
                          clave_operacion: e.target.value,
                        })
                      }
                    >
                      <option value="">Seleccionar</option>
                      {CLAVES349.filter(([clave]) =>
                        (fila.tipo === "ingreso"
                          ? ["E", "S", "T", "H", "M"]
                          : ["A", "I"]
                        ).includes(clave)
                      ).map(([clave, nombre]) => (
                        <option key={clave} value={clave}>
                          {clave} · {nombre}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="space-y-1 text-xs">
                    País
                    <Input
                      value={valor.pais}
                      maxLength={2}
                      onChange={(e) =>
                        cambiar(fila.registro_id, {
                          ...valor,
                          pais: e.target.value.toUpperCase(),
                        })
                      }
                    />
                  </label>
                  <label className="space-y-1 text-xs">
                    NIF-IVA completo
                    <Input
                      value={valor.nif_iva}
                      onChange={(e) =>
                        cambiar(fila.registro_id, {
                          ...valor,
                          nif_iva: e.target.value.toUpperCase(),
                        })
                      }
                    />
                  </label>
                  <label className="space-y-1 text-xs">
                    Año de devengo
                    <Input
                      type="number"
                      min={2000}
                      max={9999}
                      value={valor.periodo_devengo.ejercicio}
                      onChange={(e) =>
                        cambiar(fila.registro_id, {
                          ...valor,
                          periodo_devengo: {
                            ...valor.periodo_devengo,
                            ejercicio: Number(e.target.value),
                          },
                        })
                      }
                    />
                  </label>
                  <label className="space-y-1 text-xs">
                    Mes de devengo
                    <select
                      className={`${SELECT} w-full`}
                      aria-label={`Mes de devengo ${fila.numero}`}
                      value={valor.periodo_devengo.codigo}
                      onChange={(e) =>
                        cambiar(fila.registro_id, {
                          ...valor,
                          periodo_devengo: {
                            ejercicio: valor.periodo_devengo.ejercicio,
                            codigo: e.target.value,
                          },
                        })
                      }
                    >
                      <option value="">Confirmar mes</option>
                      {MESES349.map((mes) => (
                        <option key={mes.codigo} value={mes.codigo}>
                          {mes.nombre}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="space-y-1 text-xs sm:col-span-2 lg:col-span-3">
                    Documento o referencia que acredita el devengo
                    <Input
                      placeholder="Factura, fecha de transporte o prestación y referencia del documento"
                      value={valor.fuente_devengo}
                      onChange={(e) =>
                        cambiar(fila.registro_id, {
                          ...valor,
                          fuente_devengo: e.target.value,
                        })
                      }
                    />
                  </label>
                </div>
                {(toCents(fila.base) < 0 || fila.rectificativa) && (
                  <label className="block space-y-1 text-sm">
                    Operación rectificada
                    <select
                      className={`${SELECT} w-full`}
                      aria-label={`Operación rectificada ${fila.numero}`}
                      value={
                        valor.rectificacion_id ??
                        (valor.periodo_rectificado?.ejercicio ===
                          periodo.ejercicio &&
                        valor.periodo_rectificado?.codigo === periodo.codigo &&
                        !!valor.periodo_rectificado?.bimestre_truncado ===
                          !!periodo.bimestre_truncado
                          ? "mismo-periodo"
                          : "")
                      }
                      onChange={(e) => {
                        const rectificacion = datosModelo.rectificaciones.find(
                          (fila) => fila.id === e.target.value
                        )
                        const resto = { ...valor }
                        delete resto.rectificacion_id
                        delete resto.periodo_rectificado
                        cambiar(
                          fila.registro_id,
                          e.target.value === "mismo-periodo"
                            ? { ...resto, periodo_rectificado: { ...periodo } }
                            : rectificacion
                              ? {
                                  ...resto,
                                  rectificacion_id: rectificacion.id,
                                  periodo_rectificado: rectificacion.periodo,
                                }
                              : resto
                        )
                      }}
                    >
                      <option value="">Indicar qué operación modifica</option>
                      <option value="mismo-periodo">
                        Ajusta operaciones de este mismo período
                      </option>
                      {datosModelo.rectificaciones.map((rectificacion, i) => (
                        <option key={rectificacion.id} value={rectificacion.id}>
                          Rectificación {i + 1} · {rectificacion.periodo.codigo}{" "}
                          {rectificacion.periodo.ejercicio} ·{" "}
                          {rectificacion.original.operador.nombre}
                        </option>
                      ))}
                    </select>
                    <span className="text-xs text-muted-foreground">
                      Si ajusta operaciones de este período, se incorpora a su
                      base. Si modifica una declaración anterior, añade la
                      rectificación debajo y vincúlala aquí para no contar dos
                      veces el ajuste.
                    </span>
                  </label>
                )}
                <div className="space-y-2 border-t pt-3">
                  <Button
                    type="button"
                    variant="outline"
                    disabled={ocupado || sucio || !fila.pais || !fila.nif_iva}
                    onClick={() =>
                      void consultarVies("operador", fila.pais, fila.nif_iva)
                    }
                  >
                    <Search /> Consultar VIES del operador {fila.numero}
                  </Button>
                  <ResultadoVIES
                    resultado={resultadoVies(fila.pais, fila.nif_iva)}
                  />
                </div>
              </CardContent>
            </Card>
          )
        })}
      </section>
      <Modelo349Datos
        resultadoVies={(operador) => (
          <ResultadoVIES
            resultado={resultadoVies(operador.pais, operador.nif_iva)}
          />
        )}
        datos={datosModelo}
        ejercicio={year.ejercicio}
        cambiar={(datos) => {
          setDatosModelo(datos)
          setSucio(true)
          setResultado("")
        }}
        bloqueado={ocupado || sucio}
        consultarVies={(operador) =>
          void consultarVies("operador", operador.pais, operador.nif_iva)
        }
      />
      <div className="flex flex-wrap items-center gap-3">
        <Button disabled={ocupado || !sucio} onClick={() => void guardar()}>
          <Save />
          Guardar y recalcular
        </Button>
        <Button
          variant="outline"
          disabled={ocupado || sucio}
          onClick={() =>
            ir({
              ejercicio: year.ejercicio,
              pagina: "declaraciones",
              seccion: "expedientes",
              elemento: `349|${year.ejercicio}|${codigo}`,
            })
          }
        >
          Abrir expediente de este período <ArrowRight />
        </Button>
        {sucio && (
          <span className="text-sm text-muted-foreground">
            Guarda los cambios para actualizar el resumen y abrir el expediente.
          </span>
        )}
      </div>
      <section className="space-y-3" aria-label="Resumen del modelo 349">
        <div className="flex items-baseline justify-between gap-4">
          <h3 className="font-medium">
            Resumen {codigo} · {year.ejercicio}
          </h3>
          <span className="font-mono text-lg tabular-nums">
            {formatEuros(
              revision.declaracion?.Totales.BaseOperaciones ??
                revision.borrador.total_centimos
            )}
          </span>
        </div>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Operador</TableHead>
              <TableHead>NIF-IVA</TableHead>
              <TableHead>Clave</TableHead>
              <TableHead className="text-right">Base declarable</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(
              revision.declaracion?.Operaciones?.map((fila) => ({
                pais: fila.Operador.Pais,
                nif_iva: `${fila.Operador.Pais}${fila.Operador.NIF}`,
                nombre: fila.Operador.Nombre,
                clave_operacion: fila.Clave,
                base_centimos: fila.Base,
                sustituto: fila.Sustituto
                  ? `${fila.Sustituto.Pais}${fila.Sustituto.NIF}`
                  : "",
              })) ??
              revision.borrador.operaciones?.map((fila) => ({
                ...fila,
                sustituto: "",
              })) ??
              []
            ).map((fila, i) => (
              <TableRow
                key={`${fila.pais}|${fila.nif_iva}|${fila.clave_operacion}|${i}`}
              >
                <TableCell>{fila.nombre}</TableCell>
                <TableCell>
                  {fila.nif_iva}
                  {fila.sustituto && (
                    <p className="text-xs text-muted-foreground">
                      Sustituto: {fila.sustituto}
                    </p>
                  )}
                </TableCell>
                <TableCell>{fila.clave_operacion}</TableCell>
                <TableCell className="text-right font-mono">
                  {formatEuros(fila.base_centimos)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {(revision.borrador.avisos ?? []).filter(
          (aviso) =>
            !(
              revision.incidencias_modelo?.length &&
              aviso.codigo.startsWith("modelo349_")
            )
        ).length > 0 && (
          <details className="rounded-lg border p-3">
            <summary className="cursor-pointer text-sm font-medium">
              Revisión del borrador ·{" "}
              {
                (revision.borrador.avisos ?? []).filter(
                  (aviso) =>
                    !(
                      revision.incidencias_modelo?.length &&
                      aviso.codigo.startsWith("modelo349_")
                    )
                ).length
              }{" "}
              comprobaciones
            </summary>
            <ul className="mt-3 list-disc space-y-1 pl-4 text-sm">
              {revision.borrador.avisos
                .filter(
                  (aviso) =>
                    !(
                      revision.incidencias_modelo?.length &&
                      aviso.codigo.startsWith("modelo349_")
                    )
                )
                .map((aviso, i) => (
                  <li key={`${aviso.codigo}|${aviso.registro_id}|${i}`}>
                    {aviso.mensaje}
                  </li>
                ))}
            </ul>
          </details>
        )}
        {!!revision.declaracion?.Totales.NumeroRectificaciones && (
          <p className="text-sm">
            {revision.declaracion.Totales.NumeroRectificaciones} rectificaciones
            · Base rectificada:{" "}
            {formatEuros(revision.declaracion.Totales.BaseRectificaciones)}.
            Consulta los datos originales y correctos en el apartado de
            rectificaciones.
          </p>
        )}
        {(revision.incidencias_modelo ?? []).length > 0 && (
          <details className="rounded-lg border p-3">
            <summary className="cursor-pointer text-sm font-medium">
              {revision.incidencias_modelo?.length} comprobaciones del modelo
              pendientes
            </summary>
            <ul className="mt-3 list-disc space-y-1 pl-4 text-sm">
              {revision.incidencias_modelo?.map((incidencia, i) => (
                <li key={`${incidencia.codigo}|${incidencia.campo}|${i}`}>
                  {incidencia.mensaje}
                  {incidencia.campo && (
                    <span className="text-muted-foreground">
                      {" "}
                      · {incidencia.campo}
                    </span>
                  )}
                </li>
              ))}
            </ul>
          </details>
        )}
        <div className="flex flex-wrap gap-2">
          {(
            [
              "txt",
              ...(revision.paquete_disponible
                ? (["349", "json", "pdf"] as const)
                : []),
            ] as const
          ).map((formato) => (
            <Button
              key={formato}
              variant="outline"
              disabled={
                ocupado ||
                sucio ||
                revision.borrador.bloqueado ||
                (revision.incidencias_modelo ?? []).length > 0 ||
                (revision.clasificaciones_desfasadas ?? []).length > 0 ||
                (!revision.declaracion?.Totales.NumeroOperaciones &&
                  !revision.declaracion?.Totales.NumeroRectificaciones &&
                  !revision.borrador.operaciones?.length) ||
                (formato === "pdf" && !revision.pdf_disponible)
              }
              onClick={() => void guardar(formato)}
            >
              <Download />
              {formato === "txt"
                ? "Descargar fichero 349"
                : formato === "349"
                  ? "Descargar .349"
                  : formato === "json"
                    ? "Guardar intercambio JSON"
                    : "Descargar borrador PDF"}
            </Button>
          ))}
        </div>
        <p className="text-xs text-muted-foreground">
          El TXT contiene el soporte del modelo; el .349 añade la envoltura de
          intercambio. El JSON permite conservar los datos completos. El PDF es
          un borrador. Ninguna descarga firma ni presenta la declaración; la
          aceptación final en Sede sigue pendiente de comprobación.
        </p>
        {revision.paquete_disponible && !revision.pdf_disponible && (
          <p className="text-xs text-muted-foreground">
            El borrador PDF requiere la plantilla oficial del modelo instalada
            en el servidor.
          </p>
        )}
        {revision.paquete_disponible === false && (
          <p className="text-xs text-muted-foreground">
            El paquete completo está disponible para el ejercicio 2026.
          </p>
        )}
      </section>
    </div>
  )
}
