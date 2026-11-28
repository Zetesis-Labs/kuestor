import { useCallback, useEffect, useState } from "react"

import { ArchiveProvider } from "@/components/archive"
import { LroeSync } from "@/components/lroe-sync"
import { SubidaView } from "@/components/subida-view"
import { Shell } from "@/components/shell"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { AccesoProvider, BarraSesion } from "@/components/sesion"
import { Entrada } from "@/components/entrada"
import type { Sesion } from "@/lib/acceso"
import {
  AccesoError,
  SIN_SESION,
  cambiarObligado,
  cargarSesion,
  clearCache,
  loadIndex,
  loadSources,
  salir,
} from "@/lib/api"

type Estado =
  | { fase: "cargando" }
  | { fase: "entrada" }
  | { fase: "dentro"; sesion: Sesion }
  | { fase: "fallo"; mensaje: string }

export function App() {
  const [estado, setEstado] = useState<Estado>({ fase: "cargando" })

  const aEntrada = useCallback(() => {
    clearCache()
    setEstado({ fase: "entrada" })
  }, [])

  useEffect(() => {
    let activo = true
    cargarSesion()
      .then((sesion) => activo && setEstado({ fase: "dentro", sesion }))
      .catch((error: Error) => {
        if (!activo) return
        if (error instanceof AccesoError && error.status === 401) {
          setEstado({ fase: "entrada" })
        } else {
          setEstado({ fase: "fallo", mensaje: error.message })
        }
      })
    window.addEventListener(SIN_SESION, aEntrada)
    return () => {
      activo = false
      window.removeEventListener(SIN_SESION, aEntrada)
    }
  }, [aEntrada])

  if (estado.fase === "cargando") {
    return (
      <div className="p-6">
        <Skeleton className="h-96 w-full" />
      </div>
    )
  }
  if (estado.fase === "fallo") {
    return (
      <div className="mx-auto max-w-2xl p-6">
        <Alert variant="destructive">
          <AlertTitle>No se ha podido comprobar la sesión</AlertTitle>
          <AlertDescription>{estado.mensaje}</AlertDescription>
        </Alert>
      </div>
    )
  }
  if (estado.fase === "entrada") {
    return (
      <Entrada
        onEntrada={(sesion) => {
          clearCache()
          setEstado({ fase: "dentro", sesion })
        }}
      />
    )
  }

  const { sesion } = estado
  const acceso = {
    sesion,
    elegirObligado: (id: string) => {
      cambiarObligado(id)
        .then((nueva) => {
          clearCache()
          setEstado({ fase: "dentro", sesion: nueva })
        })
        .catch((error: Error) => {
          if (!(error instanceof AccesoError && error.status === 401)) {
            window.alert(error.message || "No se pudo cambiar de obligado")
          }
        })
    },
    salir: () => {
      salir().then(aEntrada, aEntrada)
    },
  }

  return (
    <AccesoProvider value={acceso}>
      <Panel key={`${sesion.usuario.id}|${sesion.obligado_activo}`} />
    </AccesoProvider>
  )
}

function Panel() {
  const [version, setVersion] = useState(0)
  const { data, error } = useLoad(
    () =>
      Promise.all([
        loadIndex(),
        loadSources("datos/fuentes.json"),
        loadSources("asistencia/fuentes.json"),
      ]),
    `archivo|${version}`
  )
  const refresh = () => {
    clearCache()
    setVersion((current) => current + 1)
  }

  if (error) {
    return (
      <div className="mx-auto max-w-2xl p-6">
        <Alert variant="destructive">
          <AlertTitle>No se ha podido abrir el archivo</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      </div>
    )
  }
  if (!data) {
    return (
      <div className="p-6">
        <Skeleton className="h-96 w-full" />
      </div>
    )
  }

  if (data[0].ejercicios.length === 0) {
    return (
      <main className="mx-auto flex max-w-3xl flex-col gap-6 p-6">
        <BarraSesion />
        <header>
          <h1 className="text-2xl font-semibold">Primer ejercicio</h1>
          <p className="text-muted-foreground">
            Sube una exportación del LROE e impórtala, o sincroniza el libro con
            tu certificado.
          </p>
        </header>
        <SubidaView refresh={refresh} />
        <LroeSync refresh={refresh} />
      </main>
    )
  }

  return (
    <ArchiveProvider
      index={data[0]}
      dataSources={data[1]}
      assistanceSources={data[2]}
      refresh={refresh}
    >
      <Shell />
    </ArchiveProvider>
  )
}

export default App
