import { useEffect, useState } from "react"

import { useAcceso } from "@/components/sesion"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { ApiError, fetchJson, postJson } from "@/lib/api"
import { obligadoActivo } from "@/lib/acceso"

type Campo = { clave: string; etiqueta: string; opciones?: string[] }
type DefinicionSeccion = { clave: string; etiqueta: string; campos: Campo[] }
type Seccion = {
  clave: string
  valores: Record<string, string>
  desde: string
  hasta: string
  fuente: string
  comprobado_el: string
  nota: string
}
type Obligacion = {
  modelo: string
  nombre: string
  periodicidad: string
  primer_periodo: string
  ultimo_periodo: string
  fuente: string
}
type PlazoEspecial = {
  modelo: string
  ejercicio_declaracion: number
  periodo: string
  plazo_inicio: string
  plazo_fin: string
  fuente: string
  confirmado: boolean
}
type CalendarioEjercicio = {
  territorio: string
  ejercicio: number
  dias_inhabiles: string[]
  fuente: string
  confirmado: boolean
  plazos_especiales: PlazoEspecial[]
}
type Configuracion = {
  huella: string
  identidad: { nif: string; nombre: string; territorio: string }
  perfil: Seccion[]
  campos: DefinicionSeccion[]
  obligaciones: Obligacion[]
  calendarios: CalendarioEjercicio[]
  avisos: string[]
  historial: { id: string; momento: string; actor: string; motivo: string }[]
  modelos: { modelo: string; nombre: string; periodicidades: string[] }[]
}
type Borrador = Pick<Configuracion, "perfil" | "obligaciones" | "calendarios">

const clonar = <T,>(valor: T): T => structuredClone(valor)
const nuevoBorrador = (dato: Configuracion): Borrador =>
  clonar({
    perfil: dato.perfil,
    obligaciones: dato.obligaciones,
    calendarios: dato.calendarios,
  })
const vacia = (clave: string): Seccion => ({
  clave,
  valores: {},
  desde: "",
  hasta: "",
  fuente: "",
  comprobado_el: "",
  nota: "",
})
const tituloPeriodicidad: Record<string, string> = {
  anual: "Anual",
  trimestral: "Trimestral",
  mensual: "Mensual",
  bimestre_truncado: "Bimestre truncado",
}

function CampoTexto({
  etiqueta,
  valor,
  onChange,
  tipo = "text",
  requerido = false,
  disabled = false,
}: {
  etiqueta: string
  valor: string
  onChange: (valor: string) => void
  tipo?: string
  requerido?: boolean
  disabled?: boolean
}) {
  return (
    <label className="flex min-w-0 flex-col gap-1 text-sm font-medium">
      <span>
        {etiqueta}
        {requerido && <span className="text-destructive"> *</span>}
      </span>
      <Input
        type={tipo}
        value={valor ?? ""}
        onChange={(evento) => onChange(evento.target.value)}
        required={requerido}
        disabled={disabled}
        className="font-normal"
      />
    </label>
  )
}

export function ConfiguracionFiscalView() {
  const { sesion } = useAcceso()
  const titular = obligadoActivo(sesion)?.rol === "titular"
  const [configuracion, setConfiguracion] = useState<Configuracion | null>(null)
  const [borrador, setBorrador] = useState<Borrador | null>(null)
  const [editadas, setEditadas] = useState<string[]>([])
  const [motivo, setMotivo] = useState("")
  const [error, setError] = useState("")
  const [exito, setExito] = useState("")
  const [guardando, setGuardando] = useState(false)

  useEffect(() => {
    let activa = true
    fetchJson<Configuracion>("configuracion-fiscal")
      .then((dato) => {
        if (activa) {
          setConfiguracion(dato)
          setBorrador(nuevoBorrador(dato))
          setError("")
        }
      })
      .catch((fallo: Error) => {
        if (activa) setError(fallo.message)
      })
    return () => {
      activa = false
    }
  }, [])

  const cambiar = (parcial: Partial<Borrador>) => {
    setBorrador((actual) => actual && { ...actual, ...parcial })
    setExito("")
  }
  const cambiarSeccion = (clave: string, cambio: Partial<Seccion>) => {
    if (!borrador) return
    const anterior =
      borrador.perfil.find((item) => item.clave === clave) ?? vacia(clave)
    const perfil = borrador.perfil.filter((item) => item.clave !== clave)
    const indice = borrador.perfil.findIndex((item) => item.clave === clave)
    perfil.splice(indice < 0 ? perfil.length : indice, 0, {
      ...anterior,
      ...cambio,
    })
    cambiar({ perfil })
    setEditadas((actual) =>
      actual.includes(clave) ? actual : [...actual, clave]
    )
  }
  const guardar = async (evento: React.FormEvent) => {
    evento.preventDefault()
    if (!configuracion || !borrador || !titular) return
    setGuardando(true)
    setError("")
    try {
      const actualizado = await postJson<Configuracion>(
        "configuracion-fiscal",
        {
          huella: configuracion.huella,
          ...borrador,
          calendarios: borrador.calendarios.map((calendario) => ({
            ...calendario,
            dias_inhabiles: calendario.dias_inhabiles.filter(Boolean),
          })),
          motivo: motivo.trim(),
        }
      )
      setConfiguracion(actualizado)
      setBorrador(nuevoBorrador(actualizado))
      setEditadas([])
      setMotivo("")
      setExito(
        "Configuración guardada. El calendario y los próximos vencimientos se han actualizado."
      )
    } catch (fallo) {
      if (fallo instanceof ApiError && fallo.status === 409) {
        setError(
          "La configuración cambió desde que abriste este formulario. Tu borrador sigue aquí. Copia los cambios que necesites y recarga para revisar la versión actual antes de guardar."
        )
      } else setError(fallo instanceof Error ? fallo.message : String(fallo))
    } finally {
      setGuardando(false)
    }
  }

  if (!configuracion || !borrador)
    return (
      <div className="text-sm text-muted-foreground">
        {error || "Cargando configuración fiscal…"}
      </div>
    )
  const haCambios =
    JSON.stringify({
      perfil: configuracion.perfil,
      obligaciones: configuracion.obligaciones,
      calendarios: configuracion.calendarios,
    }) !== JSON.stringify(borrador)

  return (
    <form
      onSubmit={(evento) => void guardar(evento)}
      className="flex max-w-5xl flex-col gap-5"
    >
      <div className="rounded-lg border bg-muted/30 px-4 py-3 text-sm">
        <p className="font-medium">
          {configuracion.identidad.nombre} · {configuracion.identidad.nif}
        </p>
        <p className="text-muted-foreground">
          Territorio: {configuracion.identidad.territorio}. Identidad
          registrada; se consulta aquí y no se modifica desde el perfil.
        </p>
      </div>
      {configuracion.avisos?.length > 0 && (
        <Alert>
          <AlertDescription>
            {configuracion.avisos.map((aviso) => (
              <p key={aviso}>{aviso}</p>
            ))}
          </AlertDescription>
        </Alert>
      )}
      {!titular && (
        <Alert>
          <AlertDescription>
            Acceso de lectura. Solo el titular puede cambiar la configuración
            fiscal.
          </AlertDescription>
        </Alert>
      )}
      <Tabs defaultValue="perfil">
        <TabsList className="flex-wrap">
          <TabsTrigger value="perfil">Perfil</TabsTrigger>
          <TabsTrigger value="obligaciones">Obligaciones</TabsTrigger>
          <TabsTrigger value="calendarios">Calendarios</TabsTrigger>
        </TabsList>
        <TabsContent value="perfil" className="pt-4">
          <div className="grid gap-4 xl:grid-cols-2">
            {configuracion.campos.map((definicion) => {
              const seccion =
                borrador.perfil.find(
                  (item) => item.clave === definicion.clave
                ) ?? vacia(definicion.clave)
              const editada = editadas.includes(definicion.clave)
              return (
                <Card key={definicion.clave} className="gap-4">
                  <CardHeader>
                    <CardTitle>{definicion.etiqueta}</CardTitle>
                  </CardHeader>
                  <CardContent className="grid gap-3">
                    {definicion.campos.map((campo) => (
                      <label
                        key={campo.clave}
                        className="flex flex-col gap-1 text-sm font-medium"
                      >
                        <span>{campo.etiqueta}</span>
                        {campo.opciones?.length ? (
                          <select
                            className="h-9 w-full rounded-md border bg-background px-2 font-normal"
                            value={seccion.valores[campo.clave] ?? ""}
                            disabled={!titular}
                            onChange={(e) =>
                              cambiarSeccion(definicion.clave, {
                                valores: {
                                  ...seccion.valores,
                                  [campo.clave]: e.target.value,
                                },
                              })
                            }
                          >
                            <option value="">Sin indicar</option>
                            {campo.opciones.map((opcion) => (
                              <option key={opcion} value={opcion}>
                                {opcion.replaceAll("_", " ")}
                              </option>
                            ))}
                          </select>
                        ) : (
                          <Input
                            value={seccion.valores[campo.clave] ?? ""}
                            disabled={!titular}
                            onChange={(e) =>
                              cambiarSeccion(definicion.clave, {
                                valores: {
                                  ...seccion.valores,
                                  [campo.clave]: e.target.value,
                                },
                              })
                            }
                          />
                        )}
                      </label>
                    ))}
                    <div className="grid gap-3 sm:grid-cols-2">
                      <CampoTexto
                        etiqueta="Desde"
                        tipo="date"
                        valor={seccion.desde}
                        requerido={editada}
                        disabled={!titular}
                        onChange={(valor) =>
                          cambiarSeccion(definicion.clave, { desde: valor })
                        }
                      />
                      <CampoTexto
                        etiqueta="Hasta"
                        tipo="date"
                        valor={seccion.hasta}
                        disabled={!titular}
                        onChange={(valor) =>
                          cambiarSeccion(definicion.clave, { hasta: valor })
                        }
                      />
                      <CampoTexto
                        etiqueta="Fuente"
                        valor={seccion.fuente}
                        requerido={editada}
                        disabled={!titular}
                        onChange={(valor) =>
                          cambiarSeccion(definicion.clave, { fuente: valor })
                        }
                      />
                      <CampoTexto
                        etiqueta="Comprobado el"
                        tipo="date"
                        valor={seccion.comprobado_el}
                        requerido={editada}
                        disabled={!titular}
                        onChange={(valor) =>
                          cambiarSeccion(definicion.clave, {
                            comprobado_el: valor,
                          })
                        }
                      />
                    </div>
                    <CampoTexto
                      etiqueta="Nota"
                      valor={seccion.nota}
                      disabled={!titular}
                      onChange={(valor) =>
                        cambiarSeccion(definicion.clave, { nota: valor })
                      }
                    />
                  </CardContent>
                </Card>
              )
            })}
          </div>
        </TabsContent>
        <TabsContent value="obligaciones" className="space-y-4 pt-4">
          <p className="text-sm text-muted-foreground">
            Cada fila representa un tramo. Para cambiar la periodicidad, cierra
            el tramo anterior y añade otro desde el período en que empezó el
            cambio. Las filas anteriores se conservan al guardar.
          </p>
          {borrador.obligaciones.map((obligacion, indice) => {
            const historica = indice < configuracion.obligaciones.length
            return (
              <Card key={indice} className="gap-3">
                <CardContent className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                  <label className="flex flex-col gap-1 text-sm font-medium">
                    <span>Modelo</span>
                    <select
                      aria-label={`Modelo de obligación ${indice + 1}`}
                      className="h-9 rounded-md border bg-background px-2"
                      disabled={!titular || historica}
                      value={obligacion.modelo}
                      onChange={(e) => {
                        const modelo = configuracion.modelos.find(
                          (item) => item.modelo === e.target.value
                        )
                        const filas = [...borrador.obligaciones]
                        filas[indice] = {
                          ...obligacion,
                          modelo: e.target.value,
                          nombre: modelo?.nombre ?? "",
                          periodicidad: modelo?.periodicidades[0] ?? "",
                        }
                        cambiar({ obligaciones: filas })
                      }}
                    >
                      <option value="">Elige modelo</option>
                      {configuracion.modelos.map((modelo) => (
                        <option key={modelo.modelo} value={modelo.modelo}>
                          {modelo.modelo} · {modelo.nombre}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="flex flex-col gap-1 text-sm font-medium">
                    <span>Periodicidad</span>
                    <select
                      aria-label={`Periodicidad de obligación ${indice + 1}`}
                      className="h-9 rounded-md border bg-background px-2"
                      disabled={!titular || historica}
                      value={obligacion.periodicidad}
                      onChange={(e) => {
                        const filas = [...borrador.obligaciones]
                        filas[indice] = {
                          ...obligacion,
                          periodicidad: e.target.value,
                        }
                        cambiar({ obligaciones: filas })
                      }}
                    >
                      <option value="">Elige periodicidad</option>
                      {(
                        configuracion.modelos.find(
                          (item) => item.modelo === obligacion.modelo
                        )?.periodicidades ?? [obligacion.periodicidad]
                      ).map((periodicidad) => (
                        <option key={periodicidad} value={periodicidad}>
                          {tituloPeriodicidad[periodicidad] ?? periodicidad}
                        </option>
                      ))}
                    </select>
                  </label>
                  {(
                    ["primer_periodo", "ultimo_periodo", "fuente"] as const
                  ).map((clave) => (
                    <CampoTexto
                      key={clave}
                      etiqueta={
                        {
                          primer_periodo: "Primer período",
                          ultimo_periodo: "Último período",
                          fuente: "Fuente",
                        }[clave]
                      }
                      valor={obligacion[clave]}
                      disabled={
                        !titular || (historica && clave === "primer_periodo")
                      }
                      requerido={clave !== "ultimo_periodo"}
                      onChange={(valor) => {
                        const filas = [...borrador.obligaciones]
                        filas[indice] = { ...obligacion, [clave]: valor }
                        cambiar({ obligaciones: filas })
                      }}
                    />
                  ))}
                  {titular &&
                    (historica ? (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        className="w-fit"
                        onClick={() =>
                          cambiar({
                            obligaciones: [
                              ...borrador.obligaciones,
                              {
                                modelo: obligacion.modelo,
                                nombre: obligacion.nombre,
                                periodicidad: "",
                                primer_periodo: "",
                                ultimo_periodo: "",
                                fuente: obligacion.fuente,
                              },
                            ],
                          })
                        }
                      >
                        Añadir cambio de periodicidad
                      </Button>
                    ) : (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        className="w-fit"
                        onClick={() =>
                          cambiar({
                            obligaciones: borrador.obligaciones.filter(
                              (_, i) => i !== indice
                            ),
                          })
                        }
                      >
                        Quitar fila del borrador
                      </Button>
                    ))}
                </CardContent>
              </Card>
            )
          })}
          {titular && (
            <Button
              type="button"
              variant="outline"
              onClick={() =>
                cambiar({
                  obligaciones: [
                    ...borrador.obligaciones,
                    {
                      modelo: "",
                      nombre: "",
                      periodicidad: "",
                      primer_periodo: "",
                      ultimo_periodo: "",
                      fuente: "",
                    },
                  ],
                })
              }
            >
              Añadir tramo
            </Button>
          )}
          <p className="text-xs text-muted-foreground">
            Formato: anual 2026; trimestral 2026-1T; mensual 2026-01. El
            bimestre truncado del 349 usa 2026-02, 2026-05, 2026-08 o 2026-11 y
            exige primer y último período iguales.
          </p>
        </TabsContent>
        <TabsContent value="calendarios" className="space-y-4 pt-4">
          <p className="text-sm text-muted-foreground">
            Configura los años en que vencen las declaraciones. Son datos
            confirmados por el titular con la fuente indicada; el producto no
            comprueba automáticamente el calendario oficial.
          </p>
          {borrador.calendarios.map((calendario, indice) => (
            <Card key={indice} className="gap-4">
              <CardHeader>
                <CardTitle>
                  {calendario.ejercicio} · {calendario.territorio}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid gap-3 sm:grid-cols-3">
                  <CampoTexto
                    etiqueta="Ejercicio de vencimiento"
                    tipo="number"
                    valor={String(calendario.ejercicio)}
                    disabled={!titular}
                    onChange={(valor) => {
                      const filas = [...borrador.calendarios]
                      filas[indice] = {
                        ...calendario,
                        ejercicio: Number(valor),
                      }
                      cambiar({ calendarios: filas })
                    }}
                  />
                  <CampoTexto
                    etiqueta="Territorio"
                    valor={calendario.territorio}
                    disabled={!titular}
                    onChange={(valor) => {
                      const filas = [...borrador.calendarios]
                      filas[indice] = { ...calendario, territorio: valor }
                      cambiar({ calendarios: filas })
                    }}
                  />
                  <CampoTexto
                    etiqueta="Fuente del calendario"
                    valor={calendario.fuente}
                    requerido
                    disabled={!titular}
                    onChange={(valor) => {
                      const filas = [...borrador.calendarios]
                      filas[indice] = { ...calendario, fuente: valor }
                      cambiar({ calendarios: filas })
                    }}
                  />
                </div>
                <label className="flex flex-col gap-1 text-sm font-medium">
                  <span>Días inhábiles · una fecha por línea</span>
                  <textarea
                    className="min-h-24 rounded-md border bg-background p-2 font-mono text-sm"
                    value={calendario.dias_inhabiles.join("\n")}
                    disabled={!titular}
                    onChange={(e) => {
                      const filas = [...borrador.calendarios]
                      filas[indice] = {
                        ...calendario,
                        dias_inhabiles: e.target.value
                          .split("\n")
                          .map((dia) => dia.trim()),
                      }
                      cambiar({ calendarios: filas })
                    }}
                    placeholder="2027-01-01"
                  />
                </label>
                <label className="flex items-center gap-2 text-sm">
                  <input
                    type="checkbox"
                    checked={calendario.confirmado}
                    disabled={!titular}
                    onChange={(e) => {
                      const filas = [...borrador.calendarios]
                      filas[indice] = {
                        ...calendario,
                        confirmado: e.target.checked,
                      }
                      cambiar({ calendarios: filas })
                    }}
                  />
                  Confirmado por el titular
                </label>
                <div className="space-y-3 border-t pt-4">
                  <h3 className="font-medium">Plazos especiales</h3>
                  {calendario.plazos_especiales.map((plazo, numero) => (
                    <div
                      key={numero}
                      className="grid gap-3 rounded-md border p-3 sm:grid-cols-2 lg:grid-cols-3"
                    >
                      {(
                        [
                          "modelo",
                          "ejercicio_declaracion",
                          "periodo",
                          "plazo_inicio",
                          "plazo_fin",
                          "fuente",
                        ] as const
                      ).map((clave) => (
                        <CampoTexto
                          key={clave}
                          etiqueta={
                            {
                              modelo: "Modelo",
                              ejercicio_declaracion: "Ejercicio declarado",
                              periodo: "Período",
                              plazo_inicio: "Inicio del plazo",
                              plazo_fin: "Fin del plazo",
                              fuente: "Fuente del plazo",
                            }[clave]
                          }
                          tipo={
                            clave.startsWith("plazo_")
                              ? "date"
                              : clave === "ejercicio_declaracion"
                                ? "number"
                                : "text"
                          }
                          valor={String(plazo[clave] ?? "")}
                          requerido
                          disabled={!titular}
                          onChange={(valor) => {
                            const calendarios = clonar(borrador.calendarios)
                            const fila =
                              calendarios[indice].plazos_especiales[numero]
                            if (clave === "ejercicio_declaracion")
                              fila[clave] = Number(valor)
                            else fila[clave] = valor
                            cambiar({ calendarios })
                          }}
                        />
                      ))}
                      <label className="flex items-center gap-2 text-sm">
                        <input
                          type="checkbox"
                          checked={plazo.confirmado}
                          disabled={!titular}
                          onChange={(e) => {
                            const calendarios = clonar(borrador.calendarios)
                            calendarios[indice].plazos_especiales[
                              numero
                            ].confirmado = e.target.checked
                            cambiar({ calendarios })
                          }}
                        />
                        Confirmado por el titular
                      </label>
                      {titular && (
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          onClick={() => {
                            const calendarios = clonar(borrador.calendarios)
                            calendarios[indice].plazos_especiales.splice(
                              numero,
                              1
                            )
                            cambiar({ calendarios })
                          }}
                        >
                          Quitar plazo del borrador
                        </Button>
                      )}
                    </div>
                  ))}
                  {titular && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => {
                        const calendarios = clonar(borrador.calendarios)
                        calendarios[indice].plazos_especiales.push({
                          modelo: "",
                          ejercicio_declaracion: calendario.ejercicio - 1,
                          periodo: "",
                          plazo_inicio: "",
                          plazo_fin: "",
                          fuente: "",
                          confirmado: false,
                        })
                        cambiar({ calendarios })
                      }}
                    >
                      Añadir plazo especial
                    </Button>
                  )}
                </div>
                {titular && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() =>
                      cambiar({
                        calendarios: borrador.calendarios.filter(
                          (_, i) => i !== indice
                        ),
                      })
                    }
                  >
                    Quitar calendario del borrador
                  </Button>
                )}
              </CardContent>
            </Card>
          ))}
          {titular && (
            <Button
              type="button"
              variant="outline"
              onClick={() =>
                cambiar({
                  calendarios: [
                    ...borrador.calendarios,
                    {
                      territorio: configuracion.identidad.territorio,
                      ejercicio: new Date().getFullYear() + 1,
                      dias_inhabiles: [],
                      fuente: "",
                      confirmado: false,
                      plazos_especiales: [],
                    },
                  ],
                })
              }
            >
              Añadir año de vencimiento
            </Button>
          )}
        </TabsContent>
      </Tabs>
      {titular && (
        <div className="sticky bottom-0 flex flex-col gap-3 rounded-lg border bg-background/95 p-4 shadow-sm backdrop-blur-sm sm:flex-row sm:items-end">
          <div className="min-w-0 flex-1">
            <CampoTexto
              etiqueta="Motivo del cambio"
              valor={motivo}
              requerido={haCambios}
              onChange={setMotivo}
            />
          </div>
          <Button
            type="submit"
            disabled={!haCambios || guardando || !motivo.trim()}
          >
            {guardando ? "Guardando…" : "Guardar configuración"}
          </Button>
        </div>
      )}
      {error && (
        <Alert variant="destructive" role="alert">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      {exito && (
        <Alert>
          <AlertDescription>{exito}</AlertDescription>
        </Alert>
      )}
      <Card className="gap-3">
        <CardHeader>
          <CardTitle>Historial de configuración</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2 text-sm">
          {configuracion.historial?.length ? (
            configuracion.historial.map((cambio) => (
              <p key={cambio.id}>
                <span className="font-medium">{cambio.momento}</span> ·{" "}
                {cambio.actor} · {cambio.motivo}
              </p>
            ))
          ) : (
            <p className="text-muted-foreground">
              Aún no hay cambios registrados.
            </p>
          )}
        </CardContent>
      </Card>
    </form>
  )
}
