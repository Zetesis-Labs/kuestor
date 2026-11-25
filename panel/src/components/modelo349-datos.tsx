import { useState, type ReactNode } from "react"
import { formatEuros } from "@/lib/importes"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  CLAVES349,
  MESES349,
  type DatosModelo349,
  type DatosOperacion349,
  type OperadorModelo349,
} from "@/lib/modelo349"

const SELECT =
  "h-9 w-full rounded-lg border border-input bg-transparent px-2 text-sm"
const operadorVacio = (): OperadorModelo349 => ({
  pais: "",
  nif_iva: "",
  nombre: "",
})
const operacionVacia = (): DatosOperacion349 => ({
  clave_operacion: "",
  operador: operadorVacio(),
  base_centimos: 0,
})
const textoImporte = (centimos: number) =>
  `${Math.trunc(centimos / 100)},${String(centimos % 100).padStart(2, "0")}`

function Importe({
  valor,
  cambiar,
}: {
  valor: number
  cambiar: (valor: number) => void
}) {
  const [edicion, setEdicion] = useState({ texto: textoImporte(valor), valor })
  return (
    <label className="space-y-1 text-sm">
      Base declarable (€)
      <Input
        inputMode="decimal"
        value={edicion.valor === valor ? edicion.texto : textoImporte(valor)}
        onChange={(e) => {
          if (!/^\d{0,11}([.,]\d{0,2})?$/.test(e.target.value)) return
          const [entero, decimal = ""] = e.target.value
            .replace(",", ".")
            .split(".")
          const centimos = Number(entero) * 100 + Number(decimal.padEnd(2, "0"))
          setEdicion({ texto: e.target.value, valor: centimos })
          cambiar(centimos)
        }}
      />
    </label>
  )
}

function Operador({
  valor,
  cambiar,
}: {
  valor: OperadorModelo349
  cambiar: (valor: OperadorModelo349) => void
}) {
  return (
    <>
      <label className="space-y-1 text-sm">
        País
        <Input
          maxLength={2}
          placeholder="FR"
          value={valor.pais}
          onChange={(e) =>
            cambiar({ ...valor, pais: e.target.value.toUpperCase() })
          }
        />
      </label>
      <label className="space-y-1 text-sm">
        NIF-IVA
        <Input
          value={valor.nif_iva}
          onChange={(e) =>
            cambiar({ ...valor, nif_iva: e.target.value.toUpperCase() })
          }
        />
      </label>
      <label className="space-y-1 text-sm sm:col-span-2">
        Nombre del operador
        <Input
          value={valor.nombre}
          onChange={(e) => cambiar({ ...valor, nombre: e.target.value })}
        />
      </label>
    </>
  )
}

function Operacion({
  valor,
  cambiar,
  soloImporte = false,
  conservarImporte = false,
}: {
  valor: DatosOperacion349
  cambiar: (valor: DatosOperacion349) => void
  soloImporte?: boolean
  conservarImporte?: boolean
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {!soloImporte && (
        <>
          <label className="space-y-1 text-sm sm:col-span-2">
            Clave de operación
            <select
              className={SELECT}
              value={valor.clave_operacion}
              onChange={(e) => {
                const { sustituto: anterior, ...resto } = valor
                cambiar({
                  ...resto,
                  clave_operacion: e.target.value,
                  ...(e.target.value === "C"
                    ? { sustituto: anterior ?? operadorVacio() }
                    : {}),
                })
              }}
            >
              <option value="">Seleccionar</option>
              {CLAVES349.map(([clave, nombre]) => (
                <option key={clave} value={clave}>
                  {clave} · {nombre}
                </option>
              ))}
            </select>
          </label>
          <Operador
            valor={valor.operador}
            cambiar={(operador) => cambiar({ ...valor, operador })}
          />
        </>
      )}
      {conservarImporte ? (
        <p className="text-sm">
          Se conserva la base original: {formatEuros(valor.base_centimos)}
        </p>
      ) : (
        <Importe
          valor={valor.base_centimos}
          cambiar={(base_centimos) => cambiar({ ...valor, base_centimos })}
        />
      )}
      {!soloImporte && valor.clave_operacion === "C" && (
        <fieldset className="grid gap-3 rounded-lg border p-3 sm:col-span-2 sm:grid-cols-2">
          <legend className="px-1 text-sm font-medium">
            Destinatario sustituto
          </legend>
          <Operador
            valor={valor.sustituto ?? operadorVacio()}
            cambiar={(sustituto) => cambiar({ ...valor, sustituto })}
          />
        </fieldset>
      )}
    </div>
  )
}

export function Modelo349Datos({
  datos,
  ejercicio,
  cambiar,
  bloqueado,
  consultarVies,
  resultadoVies,
}: {
  datos: DatosModelo349
  ejercicio: number
  cambiar: (datos: DatosModelo349) => void
  bloqueado: boolean
  consultarVies: (operador: OperadorModelo349) => void
  resultadoVies: (operador: OperadorModelo349) => ReactNode
}) {
  const actualizarOperacion = (
    indice: number,
    valor: DatosModelo349["operaciones"][number]
  ) =>
    cambiar({
      ...datos,
      operaciones: datos.operaciones.map((fila, i) =>
        i === indice ? valor : fila
      ),
    })
  const actualizarRectificacion = (
    indice: number,
    valor: DatosModelo349["rectificaciones"][number]
  ) =>
    cambiar({
      ...datos,
      rectificaciones: datos.rectificaciones.map((fila, i) =>
        i === indice ? valor : fila
      ),
    })
  return (
    <details className="rounded-xl border p-5">
      <summary className="cursor-pointer font-medium">
        Operaciones adicionales y rectificaciones
      </summary>
      <div className="mt-4 space-y-5">
        <p className="text-sm text-muted-foreground">
          Añade únicamente datos que no estén ya incluidos desde el libro. Las
          operaciones en consigna y las correcciones de declaraciones anteriores
          necesitan su documento de respaldo. Se guardan para este período.
        </p>
        {datos.operaciones.map((fila, i) => (
          <fieldset key={fila.id} className="space-y-4 rounded-lg border p-4">
            <legend className="px-1 font-medium">
              Operación adicional {i + 1}
            </legend>
            <Operacion
              valor={fila.datos}
              cambiar={(valor) =>
                actualizarOperacion(i, { ...fila, datos: valor })
              }
            />
            <label className="block space-y-1 text-sm">
              Documento o fuente
              <Input
                value={fila.fuente}
                onChange={(e) =>
                  actualizarOperacion(i, { ...fila, fuente: e.target.value })
                }
              />
            </label>
            {resultadoVies(fila.datos.operador)}
            {fila.datos.sustituto && resultadoVies(fila.datos.sustituto)}
            <div className="flex flex-wrap gap-2">
              <Button
                variant="outline"
                disabled={bloqueado || !fila.datos.operador.nif_iva}
                onClick={() => consultarVies(fila.datos.operador)}
              >
                Consultar VIES del operador adicional {i + 1}
              </Button>
              {fila.datos.sustituto && (
                <Button
                  variant="outline"
                  disabled={bloqueado || !fila.datos.sustituto.nif_iva}
                  onClick={() =>
                    fila.datos.sustituto && consultarVies(fila.datos.sustituto)
                  }
                >
                  Consultar VIES del sustituto {i + 1}
                </Button>
              )}
              <Button
                variant="ghost"
                onClick={() =>
                  cambiar({
                    ...datos,
                    operaciones: datos.operaciones.filter((_, j) => i !== j),
                  })
                }
              >
                Quitar operación adicional {i + 1}
              </Button>
            </div>
          </fieldset>
        ))}
        <Button
          variant="outline"
          onClick={() =>
            cambiar({
              ...datos,
              operaciones: [
                ...datos.operaciones,
                {
                  id: crypto.randomUUID(),
                  datos: operacionVacia(),
                  fuente: "",
                },
              ],
            })
          }
        >
          Añadir operación adicional
        </Button>
        {datos.rectificaciones.map((fila, i) => (
          <fieldset key={fila.id} className="space-y-4 rounded-lg border p-4">
            <legend className="px-1 font-medium">Rectificación {i + 1}</legend>
            <p className="text-sm text-muted-foreground">
              Indica la operación tal como se declaró y cómo debe quedar. El
              importe correcto es el total corregido, no la diferencia del
              abono.
            </p>
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="space-y-1 text-sm">
                Ejercicio original
                <Input
                  type="number"
                  min={2000}
                  max={ejercicio}
                  value={fila.periodo.ejercicio}
                  onChange={(e) =>
                    actualizarRectificacion(i, {
                      ...fila,
                      periodo: {
                        ...fila.periodo,
                        ejercicio: Number(e.target.value),
                      },
                    })
                  }
                />
              </label>
              <label className="space-y-1 text-sm">
                Período original
                <select
                  className={SELECT}
                  value={fila.periodo.codigo}
                  onChange={(e) =>
                    actualizarRectificacion(i, {
                      ...fila,
                      periodo: {
                        ...fila.periodo,
                        codigo: e.target.value,
                        ...(!["02", "05", "08", "11"].includes(
                          e.target.value
                        ) && fila.periodo.bimestre_truncado
                          ? { bimestre_truncado: false }
                          : {}),
                      },
                    })
                  }
                >
                  <option value="">Seleccionar</option>
                  <optgroup label="Mensual">
                    {MESES349.map((mes) => (
                      <option key={mes.codigo} value={mes.codigo}>
                        {mes.nombre}
                      </option>
                    ))}
                  </optgroup>
                  <optgroup label="Trimestral">
                    {[1, 2, 3, 4].map((n) => (
                      <option key={n} value={`${n}T`}>
                        {n}T
                      </option>
                    ))}
                  </optgroup>
                </select>
              </label>
              <label className="space-y-1 text-sm sm:col-span-2">
                Qué se corrige
                <select
                  className={SELECT}
                  value={
                    fila.por_importe
                      ? fila.por_otros_datos
                        ? "ambos"
                        : "importe"
                      : "datos"
                  }
                  onChange={(e) =>
                    actualizarRectificacion(i, {
                      ...fila,
                      por_importe: e.target.value !== "datos",
                      por_otros_datos: e.target.value !== "importe",
                      rectificada:
                        e.target.value === "importe"
                          ? {
                              ...fila.original,
                              base_centimos: fila.rectificada.base_centimos,
                            }
                          : {
                              ...fila.rectificada,
                              ...(e.target.value === "datos"
                                ? { base_centimos: fila.original.base_centimos }
                                : {}),
                            },
                    })
                  }
                >
                  <option value="importe">Solo el importe</option>
                  <option value="datos">
                    Solo los datos del operador o la clave
                  </option>
                  <option value="ambos">Importe y otros datos</option>
                </select>
              </label>
              {["02", "05", "08", "11"].includes(fila.periodo.codigo) && (
                <label className="flex items-center gap-2 text-sm sm:col-span-2">
                  <input
                    type="checkbox"
                    checked={fila.periodo.bimestre_truncado ?? false}
                    onChange={(e) =>
                      actualizarRectificacion(i, {
                        ...fila,
                        periodo: {
                          ...fila.periodo,
                          bimestre_truncado: e.target.checked,
                        },
                      })
                    }
                  />
                  El período original era un bimestre truncado
                </label>
              )}
            </div>
            <div className="grid gap-4 lg:grid-cols-2">
              <fieldset className="space-y-3 rounded-lg border p-3">
                <legend className="px-1 text-sm font-medium">
                  Datos declarados originalmente
                </legend>
                <Operacion
                  valor={fila.original}
                  cambiar={(original) =>
                    actualizarRectificacion(i, {
                      ...fila,
                      original,
                      rectificada: !fila.por_otros_datos
                        ? {
                            ...original,
                            base_centimos: fila.rectificada.base_centimos,
                          }
                        : {
                            ...fila.rectificada,
                            ...(!fila.por_importe
                              ? { base_centimos: original.base_centimos }
                              : {}),
                          },
                    })
                  }
                />
              </fieldset>
              <fieldset className="space-y-3 rounded-lg border p-3">
                <legend className="px-1 text-sm font-medium">
                  Datos correctos
                </legend>
                <Operacion
                  valor={fila.rectificada}
                  soloImporte={!fila.por_otros_datos}
                  conservarImporte={!fila.por_importe}
                  cambiar={(rectificada) =>
                    actualizarRectificacion(i, { ...fila, rectificada })
                  }
                />
              </fieldset>
            </div>
            <label className="block space-y-1 text-sm">
              Documento o fuente
              <Input
                value={fila.fuente}
                onChange={(e) =>
                  actualizarRectificacion(i, {
                    ...fila,
                    fuente: e.target.value,
                  })
                }
              />
            </label>
            <div className="space-y-2">
              {resultadoVies(fila.original.operador)}
              {resultadoVies(fila.rectificada.operador)}
              <Button
                variant="outline"
                disabled={bloqueado || !fila.original.operador.nif_iva}
                onClick={() => consultarVies(fila.original.operador)}
              >
                Consultar VIES del operador original {i + 1}
              </Button>
              {fila.por_otros_datos && (
                <Button
                  variant="outline"
                  disabled={bloqueado || !fila.rectificada.operador.nif_iva}
                  onClick={() => consultarVies(fila.rectificada.operador)}
                >
                  Consultar VIES del operador corregido {i + 1}
                </Button>
              )}
            </div>
            <Button
              variant="ghost"
              onClick={() =>
                cambiar({
                  ...datos,
                  rectificaciones: datos.rectificaciones.filter(
                    (_, j) => i !== j
                  ),
                })
              }
            >
              Quitar rectificación {i + 1}
            </Button>
          </fieldset>
        ))}
        <Button
          variant="outline"
          onClick={() =>
            cambiar({
              ...datos,
              rectificaciones: [
                ...datos.rectificaciones,
                {
                  id: crypto.randomUUID(),
                  periodo: { ejercicio, codigo: "" },
                  original: operacionVacia(),
                  rectificada: operacionVacia(),
                  por_importe: true,
                  por_otros_datos: false,
                  fuente: "",
                },
              ],
            })
          }
        >
          Añadir rectificación
        </Button>
      </div>
    </details>
  )
}
