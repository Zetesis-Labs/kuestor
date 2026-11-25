import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react"

import {
  escribirRuta,
  leerRuta,
  normalizarRuta,
  type Pagina,
  type Ruta,
} from "@/lib/rutas"
import type {
  DataIndex,
  Sources,
  ViewerRequest,
  YearSummary,
} from "@/lib/types"

export type Page = Pagina

export type Destino = {
  ejercicio?: number
  pagina: Page
  seccion?: string | null
  elemento?: string | null
}

type Location = {
  page: Page
  section: string | null
  elemento: string | null
}

type Archive = {
  index: DataIndex
  dataSources: Sources
  assistanceSources: Sources
  year: YearSummary
  setYear: (year: YearSummary) => void
  location: Location
  navigate: (page: Page, section?: string, elemento?: string) => void
  fijarElemento: (elemento: string | null) => void
  ir: (destino: Destino) => void
  refresh: () => void
  viewer: ViewerRequest | null
  open: (request: ViewerRequest) => void
  close: () => void
  openPath: (ruta: string, title?: string) => void
  resolveSource: (key: string) => string | null
  filtros: Record<string, string>
  guardarFiltro: (clave: string, valor: string) => void
}

const ArchiveContext = createContext<Archive | null>(null)

export function ArchiveProvider({
  index,
  dataSources,
  assistanceSources,
  refresh,
  children,
}: {
  index: DataIndex
  dataSources: Sources
  assistanceSources: Sources
  refresh: () => void
  children: ReactNode
}) {
  const [filtros, setFiltros] = useState<Record<string, string>>({})
  const [viewer, setViewer] = useState<ViewerRequest | null>(null)
  const [ruta, setRuta] = useState<Ruta>(() => leerRuta(window.location.hash))
  const ultimo = index.ejercicios.at(-1) ?? index.ejercicios[0]
  const year =
    index.ejercicios.find((item) => item.ejercicio === ruta.ejercicio) ?? ultimo
  const location: Location = {
    page: ruta.pagina,
    section: ruta.seccion,
    elemento: ruta.elemento,
  }

  const aplicar = (siguiente: Ruta, apilar: boolean) => {
    const normalizada = normalizarRuta(siguiente)
    const hash = escribirRuta(normalizada)
    if (hash !== window.location.hash) {
      const url = `${window.location.pathname}${window.location.search}${hash}`
      if (apilar) window.history.pushState(null, "", url)
      else window.history.replaceState(null, "", url)
    }
    setRuta(normalizada)
  }

  useEffect(() => {
    const canonica = escribirRuta({ ...ruta, ejercicio: year.ejercicio })
    if (canonica !== window.location.hash) {
      const { pathname, search } = window.location
      window.history.replaceState(null, "", `${pathname}${search}${canonica}`)
    }
  }, [ruta, year.ejercicio])

  useEffect(() => {
    const alCambiar = () => setRuta(leerRuta(window.location.hash))
    window.addEventListener("popstate", alCambiar)
    window.addEventListener("hashchange", alCambiar)
    return () => {
      window.removeEventListener("popstate", alCambiar)
      window.removeEventListener("hashchange", alCambiar)
    }
  }, [])

  const setYear = (siguiente: YearSummary) =>
    aplicar({ ...ruta, ejercicio: siguiente.ejercicio }, true)
  const resolveSource = (key: string) =>
    assistanceSources[key]?.ruta ?? dataSources[key]?.ruta ?? null

  return (
    <ArchiveContext.Provider
      value={{
        index,
        dataSources,
        assistanceSources,
        year,
        setYear,
        location,
        navigate: (page, section, elemento) =>
          aplicar(
            {
              ejercicio: year.ejercicio,
              pagina: page,
              seccion: section ?? null,
              elemento: elemento ?? null,
            },
            true
          ),
        fijarElemento: (elemento) => aplicar({ ...ruta, elemento }, false),
        ir: (destino) => {
          const ejercicio =
            destino.ejercicio !== undefined &&
            index.ejercicios.some(
              (item) => item.ejercicio === destino.ejercicio
            )
              ? destino.ejercicio
              : year.ejercicio
          aplicar(
            {
              ejercicio,
              pagina: destino.pagina,
              seccion: destino.seccion ?? null,
              elemento: destino.elemento ?? null,
            },
            true
          )
        },
        refresh,
        viewer,
        open: setViewer,
        close: () => setViewer(null),
        openPath: (ruta, title) =>
          setViewer({
            title: title ?? ruta.split("/").pop() ?? ruta,
            description: ruta,
            files: [{ label: "Documento", ruta }],
          }),
        resolveSource,
        filtros,
        guardarFiltro: (clave, valor) =>
          setFiltros((actuales) => ({ ...actuales, [clave]: valor })),
      }}
    >
      {children}
    </ArchiveContext.Provider>
  )
}

export function useArchive() {
  const archive = useContext(ArchiveContext)
  if (!archive) throw new Error("useArchive fuera de ArchiveProvider")
  return archive
}

export function useFiltroVista(clave: string, inicial: string) {
  const { filtros, guardarFiltro } = useArchive()
  return [
    filtros[clave] ?? inicial,
    (valor: string) => guardarFiltro(clave, valor),
  ] as const
}
