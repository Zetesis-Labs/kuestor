import { useEffect, useState, type ReactNode } from "react"
import { CloudDownload, Upload } from "lucide-react"

import { ElegirFichero } from "@/components/elegir-fichero"
import type { Holder } from "@/components/lroe-sync"
import { BarraSesion } from "@/components/sesion"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { fetchJson, postForm, postJson, subirFichero } from "@/lib/api"
import {
  desdePorDefecto,
  ejerciciosQueTraer,
  problemaDeConexion,
  problemaDeExportaciones,
  reconocerExportacion,
} from "@/lib/primer-ejercicio"
import { formatDate } from "@/lib/text"

function mensaje(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function Resultado({
  paso,
  fallo,
}: {
  paso: string | null
  fallo: string | null
}) {
  return (
    <>
      {paso && (
        <p role="status" className="text-sm text-muted-foreground">
          {paso}
        </p>
      )}
      {fallo && (
        <p role="alert" className="text-sm text-destructive">
          {fallo}
        </p>
      )}
    </>
  )
}

type AlTraer = (resumen: string[]) => void

function Forma({
  titulo,
  recomendada = false,
  descripcion,
  children,
}: {
  titulo: string
  recomendada?: boolean
  descripcion: string
  children: ReactNode
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-2">
          {titulo}
          {recomendada && <Badge variant="outline">Recomendada</Badge>}
        </CardTitle>
        <CardDescription>{descripcion}</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-1 flex-col gap-4 text-sm">
        {children}
      </CardContent>
    </Card>
  )
}

const CERTIFICADO = {
  titulo: "Con tu certificado",
  descripcion:
    "Kuestor consulta en Batuz el libro de los ejercicios que elijas y lo mantiene al día cada vez que sincronizas.",
}

function ConCertificado({ alTraer }: { alTraer: AlTraer }) {
  const [titular, setTitular] = useState<Holder | null | undefined>(undefined)
  const [guardada, setGuardada] = useState(false)
  const [cambiando, setCambiando] = useState(false)
  const [fichero, setFichero] = useState<File | null>(null)
  const [contrasena, setContrasena] = useState("")
  const [guardar, setGuardar] = useState(false)
  const [actual] = useState(() => new Date().getFullYear())
  const [desde, setDesde] = useState(() => desdePorDefecto(actual))
  const [paso, setPaso] = useState<string | null>(null)
  const [fallo, setFallo] = useState<string | null>(null)
  const [intento, setIntento] = useState(0)
  const [falloDeCarga, setFalloDeCarga] = useState<string | null>(null)

  useEffect(() => {
    let vigente = true
    Promise.all([
      fetchJson<{ certificado: Holder | null }>("lroe/certificado"),
      fetchJson<{ guardada: boolean }>("lroe/contrasena"),
    ])
      .then(([certificado, clave]) => {
        if (!vigente) return
        setTitular(certificado.certificado)
        setGuardada(clave.guardada)
      })
      .catch((error: unknown) => {
        if (vigente) setFalloDeCarga(mensaje(error))
      })
    return () => {
      vigente = false
    }
  }, [intento])

  const subeCertificado = !titular || cambiando
  const pideContrasena = subeCertificado || !guardada

  const conectar = async () => {
    const problema = problemaDeConexion({
      subeCertificado,
      fichero: fichero !== null,
      contrasena,
      guardada,
    })
    if (problema) {
      setFallo(problema)
      return
    }
    setFallo(null)
    try {
      if (subeCertificado && fichero) {
        setPaso("Comprobando el certificado…")
        const formulario = new FormData()
        formulario.append("archivo", fichero)
        formulario.append("contrasena", contrasena)
        const estado = await postForm<{ certificado: Holder }>(
          "lroe/certificado",
          formulario
        )
        setTitular(estado.certificado)
        setCambiando(false)
        setFichero(null)
        setGuardada(false)
      }
      if (guardar && contrasena) {
        setPaso("Guardando la contraseña cifrada…")
        const estado = await postJson<{ guardada: boolean }>(
          "lroe/contrasena",
          { contrasena }
        )
        setGuardada(estado.guardada)
        setGuardar(false)
      }
      setPaso(
        desde === actual
          ? `Consultando el LROE de ${actual}…`
          : `Consultando el LROE de ${desde} a ${actual}; puede tardar unos minutos…`
      )
      const resultado = await postJson<{ resumen: string[] }>(
        "lroe/sincronizar",
        { contrasena, desde }
      )
      alTraer(resultado.resumen)
    } catch (error) {
      setFallo(mensaje(error))
    } finally {
      setPaso(null)
      setContrasena("")
    }
  }

  if (falloDeCarga)
    return (
      <Forma {...CERTIFICADO} recomendada>
        <p role="alert" className="text-destructive">
          No se ha podido comprobar si ya hay un certificado guardado:{" "}
          {falloDeCarga}
        </p>
        <Button
          variant="outline"
          className="self-start"
          onClick={() => {
            setFalloDeCarga(null)
            setTitular(undefined)
            setIntento((anterior) => anterior + 1)
          }}
        >
          Reintentar
        </Button>
      </Forma>
    )
  if (titular === undefined)
    return (
      <Forma {...CERTIFICADO} recomendada>
        <p className="text-muted-foreground">
          Comprobando si ya hay un certificado guardado…
        </p>
      </Forma>
    )

  const ocupado = paso !== null
  return (
    <Forma {...CERTIFICADO} recomendada>
      <form
        className="flex flex-1 flex-col gap-4"
        onSubmit={(evento) => {
          evento.preventDefault()
          void conectar()
        }}
      >
        {titular && !cambiando ? (
          <div className="flex flex-col gap-1">
            <span className="font-medium">{titular.sujeto}</span>
            <span className="text-muted-foreground">
              Certificado guardado; caduca el {formatDate(titular.caduca)}.
            </span>
            <Button
              type="button"
              variant="link"
              size="sm"
              className="h-auto self-start px-0"
              disabled={ocupado}
              onClick={() => {
                setCambiando(true)
                setContrasena("")
                setGuardar(false)
                setFallo(null)
              }}
            >
              Cambiar certificado
            </Button>
          </div>
        ) : (
          <div className="flex flex-col gap-1.5">
            <ElegirFichero
              accept=".p12,.pfx,application/x-pkcs12"
              disabled={ocupado}
              onElegir={([elegido]) => {
                setFichero(elegido)
                setFallo(null)
              }}
            >
              Elegir el certificado…
            </ElegirFichero>
            <span className="text-muted-foreground">
              {fichero ? fichero.name : "Fichero .p12 o .pfx"}
            </span>
            {titular && (
              <Button
                type="button"
                variant="link"
                size="sm"
                className="h-auto self-start px-0"
                disabled={ocupado}
                onClick={() => {
                  setCambiando(false)
                  setFichero(null)
                  setContrasena("")
                  setGuardar(false)
                  setFallo(null)
                }}
              >
                Seguir con el certificado guardado
              </Button>
            )}
          </div>
        )}
        <label className="flex flex-col gap-1.5">
          Traer el libro desde
          <Select
            value={String(desde)}
            disabled={ocupado}
            onValueChange={(valor) => setDesde(Number(valor))}
          >
            <SelectTrigger className="w-32" aria-label="Traer el libro desde">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {ejerciciosQueTraer(actual).map((anio) => (
                <SelectItem key={anio} value={String(anio)}>
                  {anio}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <span className="text-muted-foreground">
            Por defecto, los cuatro anteriores: los que Hacienda aún puede
            revisar.
          </span>
        </label>
        {pideContrasena ? (
          <label className="flex flex-col gap-1.5">
            Contraseña del certificado
            <Input
              type="password"
              autoComplete="off"
              value={contrasena}
              disabled={ocupado}
              onChange={(evento) => setContrasena(evento.target.value)}
            />
          </label>
        ) : (
          <span className="text-muted-foreground">
            La contraseña está guardada cifrada en Kuestor.
          </span>
        )}
        {pideContrasena && (
          <label className="flex items-start gap-2 leading-snug">
            <input
              type="checkbox"
              className="mt-0.5"
              checked={guardar}
              disabled={ocupado}
              onChange={(evento) => setGuardar(evento.target.checked)}
            />
            <span>
              Guardar la contraseña cifrada en Kuestor, para no teclearla en
              cada consulta
            </span>
          </label>
        )}
        <Button type="submit" className="mt-auto self-start" disabled={ocupado}>
          <CloudDownload className={ocupado ? "animate-pulse" : undefined} />
          {subeCertificado ? "Conectar y traer el libro" : "Traer el libro"}
        </Button>
        <Resultado paso={paso} fallo={fallo} />
      </form>
    </Forma>
  )
}

function ConExportaciones({ alTraer }: { alTraer: AlTraer }) {
  const [ficheros, setFicheros] = useState<File[]>([])
  const [subidos, setSubidos] = useState<string[]>([])
  const [paso, setPaso] = useState<string | null>(null)
  const [fallo, setFallo] = useState<string | null>(null)

  const elegidos = ficheros.map((f) => f.name)
  const nombres = [
    ...subidos.filter((nombre) => !elegidos.includes(nombre)),
    ...elegidos,
  ]

  const subirEImportar = async () => {
    const problema = problemaDeExportaciones(nombres)
    if (problema) {
      setFallo(problema)
      return
    }
    setFallo(null)
    try {
      const pendientes = ficheros.filter((f) => !subidos.includes(f.name))
      for (const [indice, fichero] of pendientes.entries()) {
        setPaso(`Subiendo ${indice + 1} de ${pendientes.length}…`)
        try {
          await subirFichero("originales/lroe/", fichero)
        } catch (error) {
          throw new Error(
            `No se pudo subir «${fichero.name}»: ${mensaje(error)}`,
            { cause: error }
          )
        }
        setSubidos((anteriores) => [...anteriores, fichero.name])
      }
      setPaso("Importando…")
      const resultado = await postJson<{ resumen: string[] }>("importar", {})
      setFicheros([])
      setSubidos([])
      alTraer(resultado.resumen)
    } catch (error) {
      setFallo(mensaje(error))
    } finally {
      setPaso(null)
    }
  }

  const ocupado = paso !== null
  return (
    <Forma
      titulo="Con las exportaciones de la sede"
      descripcion="Descarga del LROE, en la sede de Bizkaia, las exportaciones de ingresos, gastos y bienes, y súbelas sin cambiarles el nombre. Sirve si no tienes el certificado a mano."
    >
      <div className="flex flex-col gap-1.5">
        <ElegirFichero
          accept=".csv,text/csv"
          multiple
          disabled={ocupado}
          onElegir={(nuevos) => {
            setFicheros(nuevos)
            setFallo(null)
          }}
        >
          Elegir las exportaciones…
        </ElegirFichero>
        {nombres.length === 0 ? (
          <span className="text-muted-foreground">Ficheros .csv</span>
        ) : (
          <ul
            className="flex flex-col gap-2"
            aria-label="Exportaciones elegidas"
          >
            {nombres.map((nombre) => {
              const exportacion = reconocerExportacion(nombre)
              return (
                <li key={nombre} className="flex flex-col">
                  <span className="truncate font-medium">{nombre}</span>
                  <span
                    className={
                      exportacion ? "text-muted-foreground" : "text-destructive"
                    }
                  >
                    {subidos.includes(nombre)
                      ? "Subida; entra en la importación"
                      : exportacion
                        ? `${exportacion.tipo}, exportada el ${formatDate(exportacion.fecha)}`
                        : "No conserva el nombre que le da la sede"}
                  </span>
                </li>
              )
            })}
          </ul>
        )}
      </div>
      <Button
        className="mt-auto self-start"
        disabled={ocupado}
        onClick={() => void subirEImportar()}
      >
        <Upload />
        Subir e importar
      </Button>
      <Resultado paso={paso} fallo={fallo} />
    </Forma>
  )
}

// PrimerEjercicio es la pantalla de una instancia sin ningún ejercicio: trae el libro del LROE con el certificado o con
// las exportaciones descargadas de la sede. El resumen de lo último traído lo guarda quien la monta, porque traer datos
// recarga el archivo y la pantalla se vuelve a montar.
export function PrimerEjercicio({
  ultimo,
  alTraer,
}: {
  ultimo: string[]
  alTraer: AlTraer
}) {
  return (
    <main className="mx-auto flex max-w-4xl flex-col gap-6 p-6">
      <BarraSesion fila />
      <header className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold">Primer ejercicio</h1>
        <p className="text-muted-foreground">
          Trae el libro del LROE de una de estas dos formas. Cuando esté dentro,
          completa el perfil y las obligaciones en Configuración.
        </p>
      </header>
      <div className="grid gap-4 md:grid-cols-2">
        <ConCertificado alTraer={alTraer} />
        <ConExportaciones alTraer={alTraer} />
      </div>
      {ultimo.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Lo último que se ha traído</CardTitle>
          </CardHeader>
          <CardContent>
            <div role="status" className="flex flex-col gap-1 text-sm">
              {ultimo.map((linea, indice) => (
                <span key={`${indice}-${linea}`}>{linea}</span>
              ))}
            </div>
          </CardContent>
        </Card>
      )}
    </main>
  )
}
