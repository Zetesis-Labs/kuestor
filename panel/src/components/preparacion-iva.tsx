import { useEffect, useState } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { IdentidadExpediente } from "@/lib/declaraciones"
import {
  cargarPreparacionIVA,
  guardarPreparacionIVA,
  type DatosPreparacionIVA,
  type PreparacionIVA,
} from "@/lib/preparacion-iva"

export function DatosFicherosIVA({
  clave,
  puedeEditar,
  onGuardado,
  onEdicion,
}: {
  clave: IdentidadExpediente
  puedeEditar: boolean
  onGuardado: () => Promise<void>
  onEdicion: (pendiente: boolean) => void
}) {
  const [vista, setVista] = useState<PreparacionIVA | null>(null)
  const [datos, setDatos] = useState<DatosPreparacionIVA | null>(null)
  const [pendiente, setPendiente] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState("")
  const [guardado, setGuardado] = useState(false)
  const [recargaPendiente, setRecargaPendiente] = useState(false)

  useEffect(() => () => onEdicion(false), [onEdicion])

  useEffect(() => {
    let activo = true
    cargarPreparacionIVA({
      modelo: clave.modelo,
      ejercicio: clave.ejercicio,
      periodo: clave.periodo,
    })
      .then((actual) => {
        if (activo) {
          setVista(actual)
          setDatos({ ...actual.datos, manuales: actual.datos.manuales ?? [] })
        }
      })
      .catch((causa: unknown) => {
        if (activo)
          setError(causa instanceof Error ? causa.message : String(causa))
      })
    return () => {
      activo = false
    }
  }, [clave.modelo, clave.ejercicio, clave.periodo])

  function cambiar(cambio: Partial<DatosPreparacionIVA>) {
    if (!datos) return
    setDatos({ ...datos, ...cambio })
    setPendiente(true)
    setGuardado(false)
    onEdicion(true)
  }

  async function guardar() {
    if (!vista || !datos) return
    setOcupado(true)
    setError("")
    setGuardado(false)
    try {
      const actual = await guardarPreparacionIVA(clave, vista.huella, datos)
      setVista(actual)
      setDatos({ ...actual.datos, manuales: actual.datos.manuales ?? [] })
      setPendiente(false)
      onEdicion(false)
      setGuardado(true)
      await refrescar()
    } catch (causa) {
      setError(causa instanceof Error ? causa.message : String(causa))
    } finally {
      setOcupado(false)
    }
  }

  async function refrescar() {
    try {
      await onGuardado()
      setRecargaPendiente(false)
      setError("")
    } catch (causa) {
      setRecargaPendiente(true)
      setError(
        `Los datos están guardados, pero no se pudo actualizar el expediente: ${causa instanceof Error ? causa.message : String(causa)}`
      )
    }
  }

  const campos: {
    clave: keyof Pick<
      DatosPreparacionIVA,
      | "codigo_postal"
      | "telefono"
      | "correo"
      | "actividad_epigrafe"
      | "actividad_descripcion"
      | "fecha_alta"
    >
    nombre: string
    tipo?: string
  }[] = [
    { clave: "actividad_epigrafe", nombre: "Epígrafe de la actividad" },
    { clave: "actividad_descripcion", nombre: "Descripción de la actividad" },
    { clave: "fecha_alta", nombre: "Fecha de alta", tipo: "date" },
    { clave: "codigo_postal", nombre: "Código postal" },
    { clave: "telefono", nombre: "Teléfono", tipo: "tel" },
    { clave: "correo", nombre: "Correo electrónico", tipo: "email" },
  ]

  return (
    <details
      className="rounded-lg border bg-card p-4"
      aria-label="Datos para generar ficheros de IVA"
    >
      <summary className="cursor-pointer text-sm font-semibold">
        Datos para generar los ficheros del {clave.modelo}
        <span className="ml-2 text-xs font-normal text-muted-foreground">
          {pendiente
            ? "Cambios sin guardar"
            : vista
              ? vista.exportable
                ? "Listos"
                : "Requiere revisión"
              : ""}
        </span>
      </summary>
      <div className="mt-3 space-y-4 text-sm">
        <p className="max-w-3xl text-muted-foreground">
          Completa estos datos y guarda una versión preparada. Sus documentos
          incluirán el fichero de declaración y un PDF para revisarlo. Después
          podrás descargar el fichero para subirlo a la Sede; Kuestor no lo
          presenta al generarlo.
        </p>
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        {recargaPendiente && (
          <Button variant="outline" onClick={() => void refrescar()}>
            Reintentar actualización del expediente
          </Button>
        )}
        {!vista && !error && <p>Cargando datos de preparación…</p>}
        {vista && datos && (
          <>
            {vista.errores.length > 0 && (
              <div className="space-y-1 rounded-md bg-muted/50 p-3">
                <p className="font-medium">Antes de generar los ficheros</p>
                <ul className="list-inside list-disc text-muted-foreground">
                  {vista.errores.map((texto, i) => (
                    <li key={i}>{texto}</li>
                  ))}
                </ul>
              </div>
            )}
            <fieldset
              disabled={!puedeEditar || ocupado}
              className="space-y-4 disabled:opacity-70"
            >
              <div className="grid gap-3 sm:grid-cols-2">
                <label className="space-y-1 text-xs">
                  Tipo de actividad
                  <select
                    aria-label="Tipo de actividad"
                    className="h-9 w-full rounded-md border bg-background px-2 text-sm"
                    value={datos.actividad_tipo}
                    onChange={(e) =>
                      cambiar({ actividad_tipo: e.target.value })
                    }
                  >
                    <option value="">Selecciona el tipo documentado</option>
                    <option value="1">Empresarial</option>
                    <option value="2">Profesional</option>
                    <option value="3">Artística</option>
                  </select>
                </label>
                {campos.map((campo) => (
                  <label className="space-y-1 text-xs" key={campo.clave}>
                    {campo.nombre}
                    <Input
                      type={campo.tipo ?? "text"}
                      value={datos[campo.clave]}
                      onChange={(e) =>
                        cambiar({ [campo.clave]: e.target.value })
                      }
                    />
                  </label>
                ))}
              </div>
              <label className="flex items-start gap-2">
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={datos.regimen_general_revisado}
                  onChange={(e) =>
                    cambiar({ regimen_general_revisado: e.target.checked })
                  }
                />
                He revisado que corresponde el régimen general para este
                período.
              </label>
              <label className="block space-y-1 text-xs">
                Documento o comprobación que respalda estos datos
                <Input
                  value={datos.fuente}
                  onChange={(e) => cambiar({ fuente: e.target.value })}
                  placeholder="Identifica la fuente de la actividad y el régimen"
                />
              </label>
              <div className="grid gap-3 sm:grid-cols-2">
                <label className="space-y-1 text-xs">
                  Si el resultado es negativo
                  <select
                    aria-label="Si el resultado es negativo"
                    className="h-9 w-full rounded-md border bg-background px-2 text-sm"
                    value={datos.resultado}
                    onChange={(e) =>
                      cambiar({
                        resultado: e.target
                          .value as DatosPreparacionIVA["resultado"],
                      })
                    }
                  >
                    <option value="">Selecciona una opción</option>
                    <option value="compensar">
                      Compensar en períodos siguientes
                    </option>
                    <option value="devolver">
                      Solicitar devolución, si corresponde
                    </option>
                  </select>
                </label>
                <label className="space-y-1 text-xs">
                  IBAN para ingreso o devolución
                  <Input
                    value={datos.iban}
                    onChange={(e) => cambiar({ iban: e.target.value })}
                    placeholder="Solo cuando corresponda al documento"
                    autoComplete="off"
                  />
                </label>
              </div>
              {clave.modelo === "390" && (
                <label className="flex items-start gap-2">
                  <input
                    type="checkbox"
                    className="mt-1"
                    checked={datos.sin_existencias}
                    onChange={(e) =>
                      cambiar({ sin_existencias: e.target.checked })
                    }
                  />
                  No hay existencias que declarar: las casillas 140 y 141
                  quedan a cero.
                </label>
              )}
              <details className="space-y-3 border-t pt-3">
                <summary className="cursor-pointer font-medium">
                  Ajustes de casillas (opcional)
                </summary>
                <p className="text-xs text-muted-foreground">
                  Un ajuste modifica esta preparación y recalcula las casillas
                  dependientes. Conserva su fuente y motivo; no modifica el
                  libro ni lo presentado.
                </p>
                {clave.modelo === "390" && (
                  <p className="text-xs text-muted-foreground">
                    Los resultados de los 303 no acreditan su pago. Revisa los
                    ingresos y devoluciones de las casillas 99 y 100 con su
                    documentación.
                  </p>
                )}
                {datos.manuales.map((manual, i) => (
                  <div className="space-y-2 rounded-md border p-3" key={i}>
                    <div className="grid gap-2 sm:grid-cols-2">
                      {(
                        [
                          ["casilla", "Casilla"],
                          ["importe", "Importe (€)"],
                          ["referencia", "Fuente del ajuste"],
                          ["motivo", "Motivo del ajuste"],
                        ] as const
                      ).map(([campo, etiqueta]) => (
                        <label key={campo} className="space-y-1 text-xs">
                          {etiqueta}
                          <Input
                            value={manual[campo]}
                            inputMode={campo === "importe" ? "decimal" : "text"}
                            onChange={(e) =>
                              cambiar({
                                manuales: datos.manuales.map(
                                  (fila, posicion) =>
                                    posicion === i
                                      ? { ...fila, [campo]: e.target.value }
                                      : fila
                                ),
                              })
                            }
                          />
                        </label>
                      ))}
                    </div>
                    {puedeEditar && (
                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        onClick={() =>
                          cambiar({
                            manuales: datos.manuales.filter(
                              (_, posicion) => posicion !== i
                            ),
                          })
                        }
                      >
                        Quitar ajuste {manual.casilla || i + 1}
                      </Button>
                    )}
                  </div>
                ))}
                {puedeEditar && (
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() =>
                      cambiar({
                        manuales: [
                          ...datos.manuales,
                          {
                            casilla: "",
                            importe: "",
                            referencia: "",
                            motivo: "",
                          },
                        ],
                      })
                    }
                  >
                    Añadir ajuste de casilla
                  </Button>
                )}
              </details>
              {puedeEditar && (
                <Button
                  size="sm"
                  disabled={!pendiente || ocupado}
                  onClick={() => void guardar()}
                >
                  {ocupado ? "Guardando…" : "Guardar datos de preparación"}
                </Button>
              )}
            </fieldset>
            {guardado && (
              <p role="status">
                Datos guardados. Revisa el cálculo y guarda una nueva versión
                preparada.
              </p>
            )}
            {vista.avisos.length > 0 && (
              <details className="text-xs text-muted-foreground">
                <summary className="cursor-pointer">
                  Observaciones de la preparación · {vista.avisos.length}
                </summary>
                <ul className="mt-2 list-inside list-disc">
                  {vista.avisos.map((texto, i) => (
                    <li key={i}>{texto}</li>
                  ))}
                </ul>
              </details>
            )}
          </>
        )}
      </div>
    </details>
  )
}
