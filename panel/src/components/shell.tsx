import { useEffect, useRef, useState } from "react"
import {
  Archive,
  ArrowLeftRight,
  BookOpen,
  FileCheck2,
  House,
  Menu,
  RefreshCw,
  Settings2,
  type LucideIcon,
} from "lucide-react"

import { useArchive, type Page } from "@/components/archive"
import { Buscador } from "@/components/buscador"
import { BarraSesion, useAcceso } from "@/components/sesion"
import {
  ArchivoPage,
  ConfiguracionPage,
  DeclaracionesPage,
  DiscrepanciasPage,
  InicioPage,
  LibroPage,
} from "@/components/pages"
import { Button } from "@/components/ui/button"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { ViewerSheet } from "@/components/viewer-sheet"
import { obligadoActivo } from "@/lib/acceso"
import { MarcaKuestor } from "@/components/marca"

const PAGES: {
  id: Page
  label: string
  question: string
  icon: LucideIcon
  render: () => React.ReactNode
  yearly: boolean
}[] = [
  {
    id: "inicio",
    label: "Inicio",
    question: "Qué toca ahora y qué consta del ejercicio.",
    icon: House,
    render: () => <InicioPage />,
    yearly: true,
  },
  {
    id: "libro",
    label: "Facturas y gastos",
    question:
      "Consulta el libro y gestiona las facturas, gastos y envíos al LROE.",
    icon: BookOpen,
    render: () => <LibroPage />,
    yearly: true,
  },
  {
    id: "declaraciones",
    label: "Impuestos",
    question:
      "Consulta el IVA, las operaciones intracomunitarias y el estado de cada presentación.",
    icon: FileCheck2,
    render: () => <DeclaracionesPage />,
    yearly: true,
  },
  {
    id: "discrepancias",
    label: "Revisiones",
    question:
      "Atiende lo pendiente y revisa los cambios de la última importación.",
    icon: ArrowLeftRight,
    render: () => <DiscrepanciasPage />,
    yearly: true,
  },
  {
    id: "archivo",
    label: "Documentos",
    question: "Consulta originales, fuentes y datos del archivo.",
    icon: Archive,
    render: () => <ArchivoPage />,
    yearly: false,
  },
  {
    id: "configuracion",
    label: "Configuración",
    question: "Perfil fiscal, obligaciones, calendarios y conexiones.",
    icon: Settings2,
    render: () => <ConfiguracionPage />,
    yearly: false,
  },
]

export function Shell() {
  const { index, year, setYear, location, navigate } = useArchive()
  const { sesion } = useAcceso()
  const obligado = obligadoActivo(sesion)
  const [menuAbierto, setMenuAbierto] = useState(false)
  const botonMenu = useRef<HTMLButtonElement>(null)
  const page = PAGES.find((item) => item.id === location.page) ?? PAGES[0]

  useEffect(() => {
    if (!menuAbierto) return
    const cerrarConEscape = (evento: KeyboardEvent) => {
      if (evento.key !== "Escape") return
      evento.preventDefault()
      setMenuAbierto(false)
      botonMenu.current?.focus()
    }
    window.addEventListener("keydown", cerrarConEscape)
    return () => window.removeEventListener("keydown", cerrarConEscape)
  }, [menuAbierto])

  useEffect(() => {
    const cerrar = () => setMenuAbierto(false)
    window.addEventListener("hashchange", cerrar)
    window.addEventListener("popstate", cerrar)
    return () => {
      window.removeEventListener("hashchange", cerrar)
      window.removeEventListener("popstate", cerrar)
    }
  }, [])

  useEffect(() => {
    const frame = window.requestAnimationFrame(() => setMenuAbierto(false))
    return () => window.cancelAnimationFrame(frame)
  }, [location.page, location.section, location.elemento, year.ejercicio])

  const irPagina = (pagina: Page, seccion?: string) => {
    navigate(pagina, seccion)
    setMenuAbierto(false)
  }
  const cambiarEjercicio = (valor: string) => {
    const siguiente = index.ejercicios.find(
      (item) => String(item.ejercicio) === valor
    )
    if (siguiente) setYear(siguiente)
    setMenuAbierto(false)
  }

  return (
    <div className="flex min-h-svh flex-col md:flex-row">
      <aside className="shrink-0 border-b bg-sidebar text-sidebar-foreground md:sticky md:top-0 md:flex md:h-svh md:w-60 md:flex-col md:border-r md:border-b-0">
        <div className="flex items-start justify-between gap-3 px-4 pt-3 md:pt-5">
          <div className="min-w-0">
            <div className="flex items-center gap-2 font-heading text-base font-semibold tracking-tight">
              <MarcaKuestor className="h-5 w-auto shrink-0" />
              Kuestor
            </div>
            <p className="text-xs text-muted-foreground">
              {obligado
                ? `${obligado.nombre} · ${obligado.nif}`
                : "Elige un obligado"}
            </p>
          </div>
          <Button
            ref={botonMenu}
            type="button"
            variant="outline"
            size="sm"
            className="shrink-0 md:hidden"
            aria-label="Menú"
            aria-controls="navegacion-principal"
            aria-expanded={menuAbierto}
            onClick={() => setMenuAbierto((abierto) => !abierto)}
          >
            <Menu /> Menú
          </Button>
        </div>

        <div className="flex items-center gap-2 px-4 py-3 md:block md:py-4">
          <div className="min-w-0 flex-1 md:w-full">
            <Buscador />
          </div>
          <label className="shrink-0 md:hidden">
            <span className="sr-only">Ejercicio</span>
            <select
              className="h-8 rounded-md border border-input bg-background px-2 text-sm"
              value={String(year.ejercicio)}
              onChange={(evento) => cambiarEjercicio(evento.target.value)}
              aria-label="Ejercicio"
            >
              {index.ejercicios.map((item) => (
                <option key={item.ejercicio} value={item.ejercicio}>
                  {item.ejercicio}
                </option>
              ))}
            </select>
          </label>
        </div>

        <div
          id="navegacion-principal"
          className={`${menuAbierto ? "flex" : "hidden"} flex-col gap-5 border-t px-4 pt-3 pb-4 md:flex md:min-h-0 md:flex-1 md:overflow-y-auto md:border-t-0 md:pt-0`}
        >
          <div>
            <BarraSesion />
          </div>
          <nav
            aria-label="Navegación principal"
            className="flex flex-col gap-1"
          >
            {PAGES.map((item) => (
              <Button
                key={item.id}
                type="button"
                variant={item.id === page.id ? "secondary" : "ghost"}
                className="w-full justify-start"
                aria-current={item.id === page.id ? "page" : undefined}
                onClick={() => irPagina(item.id)}
              >
                <item.icon /> {item.label}
              </Button>
            ))}
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="mt-2 w-full justify-start"
              onClick={() => irPagina("configuracion", "conexiones")}
            >
              <RefreshCw /> Actualizar datos
            </Button>
          </nav>
          <div className="hidden flex-col gap-2 px-2 md:flex">
            <span className="text-xs font-medium text-muted-foreground">
              Ejercicio
            </span>
            <ToggleGroup
              type="single"
              variant="outline"
              size="sm"
              value={String(year.ejercicio)}
              onValueChange={cambiarEjercicio}
              className="flex-wrap justify-start"
            >
              {index.ejercicios.map((item) => (
                <ToggleGroupItem
                  key={item.ejercicio}
                  value={String(item.ejercicio)}
                >
                  {item.ejercicio}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          </div>
        </div>
      </aside>

      <main className="flex min-w-0 flex-1 flex-col gap-4 px-4 py-5 sm:px-6 md:gap-6 md:py-6">
        <header className="flex flex-col gap-1">
          <h1 className="text-2xl font-semibold tracking-tight">
            {page.label}
            {page.yearly && (
              <span className="ml-2 font-normal text-muted-foreground">
                {year.ejercicio}
              </span>
            )}
          </h1>
          <p className="text-sm text-muted-foreground">{page.question}</p>
        </header>
        {page.render()}
      </main>
      <ViewerSheet />
    </div>
  )
}
