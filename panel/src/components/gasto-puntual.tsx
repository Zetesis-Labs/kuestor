import { useEffect, useRef, useState } from "react"

import { useArchive } from "@/components/archive"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { fetchJson, postJson, SIN_SESION } from "@/lib/api"
import { destinoJustificante, revisarGastoPuntual } from "@/lib/sin-factura"
import { cuerpoSubida, type RespuestaSubida } from "@/lib/subida"

const CAMPO = "flex flex-col gap-1 text-sm"
const SELECT =
  "h-9 w-full rounded-md border border-input bg-transparent px-2 text-sm"

type Preparado = { carpeta: string; registros: { clave: string }[] }

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

async function subirJustificante(destino: string, fichero: File) {
  const respuesta = await fetch("/ficheros/subir", {
    method: "POST",
    credentials: "same-origin",
    headers: { "X-Archivo-Panel": "1" },
    body: cuerpoSubida(destino, fichero),
  })
  if (respuesta.status === 401) window.dispatchEvent(new Event(SIN_SESION))
  if (!respuesta.ok)
    throw new Error(
      `${fichero.name}: ${(await respuesta.text()).trim() || `HTTP ${respuesta.status}`}`
    )
  const subida = (await respuesta.json()) as RespuestaSubida
  return { ruta: subida.ruta, sha256: subida.sha256 }
}

// GastoPuntualForm sube los justificantes de un gasto sin factura y prepara su alta en el 2.2, sin enviarla.
export function GastoPuntualForm({
  ejercicio,
  epigrafe,
}: {
  ejercicio: string
  epigrafe: string
}) {
  const { navigate } = useArchive()
  const [fecha, setFecha] = useState("")
  const [epigrafeElegido, setEpigrafe] = useState(epigrafe)
  const [concepto, setConcepto] = useState("")
  const [importe, setImporte] = useState("")
  const [descripcion, setDescripcion] = useState("")
  const [ficheros, setFicheros] = useState<File[]>([])
  const [conceptos, setConceptos] = useState<string[][] | null>(null)
  const [intentado, setIntentado] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [fallo, setFallo] = useState<string | null>(null)
  const [hecho, setHecho] = useState<Preparado | null>(null)
  const subidos = useRef(new Map<File, { ruta: string; sha256: string }>())

  useEffect(() => {
    fetchJson<{ opciones?: Record<string, Record<string, string>> }>(
      "lroe/recibidas"
    )
      .then((lista) =>
        setConceptos(
          Object.entries(lista.opciones?.Concepto ?? {}).sort(([a], [b]) =>
            a.localeCompare(b)
          )
        )
      )
      .catch((error: unknown) => {
        setConceptos([])
        setFallo(
          `No se pudo leer la lista de conceptos (${mensaje(error)}); escribe el código.`
        )
      })
  }, [])

  const revision = revisarGastoPuntual(
    {
      ejercicio,
      fecha,
      epigrafe: epigrafeElegido,
      concepto,
      importe,
      descripcion,
    },
    ficheros.map((fichero) => fichero.name)
  )

  const preparar = async () => {
    setIntentado(true)
    if (!revision.pedido) return
    setOcupado(true)
    setFallo(null)
    try {
      const justificantes = []
      for (const fichero of ficheros) {
        let subido = subidos.current.get(fichero)
        if (!subido) {
          subido = await subirJustificante(
            destinoJustificante(fecha, fichero.name, crypto.randomUUID()),
            fichero
          )
          subidos.current.set(fichero, subido)
        }
        justificantes.push(subido)
      }
      setHecho(
        await postJson<Preparado>("lroe/preparar", {
          ...revision.pedido,
          justificantes,
        })
      )
    } catch (error) {
      setFallo(mensaje(error))
    } finally {
      setOcupado(false)
    }
  }

  return (
    <>
      <SheetHeader className="border-b">
        <SheetTitle>Añadir un gasto sin factura</SheetTitle>
        <SheetDescription>
          Para un gasto que no tiene factura y no sale de un gasto recurrente,
          como una compra a un particular. Adjunta lo que lo acredita: el
          resguardo de la compra, el cargo del pago o un recibí del vendedor.
        </SheetDescription>
      </SheetHeader>
      <div className="flex flex-col gap-4 p-4 text-sm">
        {hecho ? (
          <div className="flex flex-col gap-3">
            <p>
              Alta preparada en {hecho.carpeta}, como{" "}
              <span className="font-mono">{hecho.registros[0]?.clave}</span>. No
              se ha enviado nada: ensáyala en pruebas y envíala al LROE real
              desde Envíos a Hacienda. Aparecerá en esta lista después de la
              siguiente sincronización.
            </p>
            <Button
              type="button"
              className="self-start"
              onClick={() => navigate("libro", "envios", hecho.carpeta)}
            >
              Ir a Envíos a Hacienda
            </Button>
          </div>
        ) : (
          <form
            className="flex flex-col gap-3"
            onSubmit={(event) => {
              event.preventDefault()
              void preparar()
            }}
          >
            <label className={CAMPO}>
              Fecha de la compra o del pago
              <Input
                type="date"
                aria-label="Fecha de la compra o del pago"
                value={fecha}
                min={`${ejercicio}-01-01`}
                max={`${ejercicio}-12-31`}
                onChange={(event) => setFecha(event.target.value)}
              />
            </label>
            <label className={CAMPO}>
              Concepto
              {conceptos && conceptos.length > 0 ? (
                <select
                  aria-label="Concepto"
                  className={SELECT}
                  value={concepto}
                  onChange={(event) => setConcepto(event.target.value)}
                >
                  <option value="">Elegir…</option>
                  {conceptos.map(([codigo, texto]) => (
                    <option key={codigo} value={codigo}>
                      {codigo} · {texto}
                    </option>
                  ))}
                </select>
              ) : (
                <Input
                  aria-label="Concepto"
                  value={concepto}
                  onChange={(event) => setConcepto(event.target.value)}
                />
              )}
            </label>
            <label className={CAMPO}>
              Epígrafe
              <Input
                aria-label="Epígrafe"
                inputMode="numeric"
                value={epigrafeElegido}
                onChange={(event) => setEpigrafe(event.target.value)}
              />
            </label>
            <label className={CAMPO}>
              Importe del gasto
              <Input
                aria-label="Importe del gasto"
                inputMode="decimal"
                placeholder="45,00"
                value={importe}
                onChange={(event) => setImporte(event.target.value)}
              />
            </label>
            <label className={CAMPO}>
              Descripción
              <Input
                aria-label="Descripción"
                placeholder="Qué compraste, a quién y cómo lo pagaste"
                maxLength={250}
                value={descripcion}
                onChange={(event) => setDescripcion(event.target.value)}
              />
            </label>
            <label className={CAMPO}>
              Justificantes (PDF, PNG o JPEG)
              <Input
                type="file"
                aria-label="Justificantes"
                multiple
                accept=".pdf,.png,.jpg,.jpeg,application/pdf,image/png,image/jpeg"
                onChange={(event) =>
                  setFicheros([...(event.target.files ?? [])])
                }
              />
            </label>
            <p className="text-muted-foreground">
              Un gasto sin factura solo cuenta en el IRPF: no lleva IVA
              deducible. Kuestor usa la primera línea libre de esa fecha,
              epígrafe y concepto.
            </p>
            {intentado && revision.errores.length > 0 && (
              <ul role="alert" className="list-disc pl-5 text-destructive">
                {revision.errores.map((error) => (
                  <li key={error}>{error}</li>
                ))}
              </ul>
            )}
            {fallo && (
              <p role="alert" className="text-destructive">
                {fallo}
              </p>
            )}
            <Button type="submit" className="self-start" disabled={ocupado}>
              {ocupado ? "Subiendo y preparando…" : "Preparar el alta"}
            </Button>
          </form>
        )}
      </div>
    </>
  )
}
