import type { ReactNode } from "react"

import { useArchive } from "@/components/archive"
import { DataView } from "@/components/data-view"
import { ConfiguracionFiscalView } from "@/components/configuracion-fiscal-view"
import { ConexionesView } from "@/components/conexiones-view"
import { BienesView } from "@/components/bienes-view"
import { AjustesView } from "@/components/ajustes-view"
import { GastosSinFacturaView } from "@/components/gastos-sin-factura-view"
import { RecibidasView } from "@/components/recibidas-view"
import { EnviosLroeView } from "@/components/envios-lroe-view"
import { ImportacionView } from "@/components/importacion-view"
import { ExpedientesView } from "@/components/expedientes-view"
import { DocumentsView } from "@/components/documents-view"
import { HomeView } from "@/components/home-view"
import { LedgerView } from "@/components/ledger-view"
import { LroeView } from "@/components/lroe-view"
import { NasView } from "@/components/nas-view"
import { QueueView } from "@/components/queue-view"
import { ResumenLibro } from "@/components/resumen-libro"
import { SituationView } from "@/components/situation-view"
import { SubidaView } from "@/components/subida-view"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { VatView } from "@/components/vat-view"
import { Modelo349View } from "@/components/modelo349-view"

type Section = {
  id: string
  label: string
  group?: string
  render: () => ReactNode
}

function Sections({ sections }: { sections: Section[] }) {
  const { location, navigate } = useArchive()
  const current =
    sections.find((section) => section.id === location.section)?.id ??
    sections[0].id
  const groups = [
    ...new Set(sections.flatMap((section) => section.group ?? [])),
  ]
  const activeGroup = sections.find((section) => section.id === current)?.group
  const visibleSections = activeGroup
    ? sections.filter((section) => section.group === activeGroup)
    : sections
  return (
    <Tabs
      key={location.page}
      value={current}
      onValueChange={(value) => navigate(location.page, value)}
    >
      {groups.length > 0 && (
        <nav
          aria-label="Áreas del libro"
          className="flex flex-wrap gap-1 border-b pb-2"
        >
          {groups.map((group) => (
            <Button
              key={group}
              type="button"
              variant={group === activeGroup ? "secondary" : "ghost"}
              size="sm"
              aria-current={group === activeGroup ? "page" : undefined}
              onClick={() => {
                const first = sections.find(
                  (section) => section.group === group
                )
                if (first) navigate(location.page, first.id)
              }}
            >
              {group}
            </Button>
          ))}
        </nav>
      )}
      <TabsList className="w-full flex-wrap justify-start gap-1 group-data-horizontal/tabs:h-auto">
        {visibleSections.map((section) => (
          <TabsTrigger
            key={section.id}
            value={section.id}
            className="h-auto min-h-8 flex-none px-3 py-1.5 text-left whitespace-normal"
          >
            {section.label}
          </TabsTrigger>
        ))}
      </TabsList>
      {sections.map((section) => (
        <TabsContent key={section.id} value={section.id} className="pt-4">
          {section.render()}
        </TabsContent>
      ))}
    </Tabs>
  )
}

export function LibroPage() {
  const { year } = useArchive()
  return (
    <Sections
      sections={[
        {
          id: "lroe",
          label: "Anotaciones del libro",
          group: "Consultar",
          render: () => <LroeView key={year.ejercicio} year={year} />,
        },
        {
          id: "trimestres",
          label: "Resumen por mes",
          group: "Consultar",
          render: () => <LedgerView key={year.ejercicio} year={year} />,
        },
        {
          id: "resumen",
          label: "Clientes y proveedores",
          group: "Consultar",
          render: () => <ResumenLibro key={year.ejercicio} year={year} />,
        },
        {
          id: "recibidas",
          label: "Añadir facturas",
          group: "Mantener el libro",
          render: () => <RecibidasView key={year.ejercicio} year={year} />,
        },
        {
          id: "ajustes",
          label: "Corregir facturas",
          group: "Mantener el libro",
          render: () => <AjustesView key={year.ejercicio} year={year} />,
        },
        {
          id: "sin-factura",
          label: "Gastos sin factura",
          group: "Mantener el libro",
          render: () => (
            <GastosSinFacturaView key={year.ejercicio} year={year} />
          ),
        },
        {
          id: "bienes",
          label: "Bienes",
          group: "Mantener el libro",
          render: () => <BienesView key={year.ejercicio} year={year} />,
        },
        {
          id: "envios",
          label: "Envíos a Hacienda",
          group: "Seguimiento",
          render: () => <EnviosLroeView />,
        },
      ]}
    />
  )
}

export function DiscrepanciasPage() {
  return (
    <Sections
      sections={[
        {
          id: "cola",
          label: "Pendientes de revisar",
          render: () => <QueueView />,
        },
        {
          id: "importacion",
          label: "Cambios al actualizar",
          render: () => <ImportacionView />,
        },
      ]}
    />
  )
}

export function DeclaracionesPage() {
  const { year, location } = useArchive()
  return (
    <Sections
      sections={[
        {
          id: "iva",
          label: "IVA · 303 y 390",
          render: () => <VatView key={year.ejercicio} year={year} />,
        },
        {
          id: "349",
          label: "Intracomunitarias · 349",
          render: () => (
            <Modelo349View
              key={`${year.ejercicio}|${location.elemento ?? ""}`}
              year={year}
            />
          ),
        },
        {
          id: "expedientes",
          label: "Expedientes",
          render: () => <ExpedientesView />,
        },
      ]}
    />
  )
}

export function ArchivoPage() {
  const { refresh } = useArchive()
  return (
    <Sections
      sections={[
        {
          id: "declaraciones",
          label: "Declaraciones y justificantes",
          render: () => <DocumentsView />,
        },
        {
          id: "nas",
          label: "Archivo de documentos",
          render: () => <NasView />,
        },
        { id: "datos", label: "Datos y fuentes", render: () => <DataView /> },
        {
          id: "subir",
          label: "Añadir documento",
          render: () => <SubidaView refresh={refresh} />,
        },
      ]}
    />
  )
}

export function ConfiguracionPage() {
  return (
    <Sections
      sections={[
        {
          id: "perfil",
          label: "Perfil",
          render: () => <ConfiguracionFiscalView />,
        },
        {
          id: "conexiones",
          label: "Conexiones y actualización",
          render: () => <ConexionesView />,
        },
        {
          id: "antecedentes",
          label: "Antecedentes fiscales",
          render: () => <SituationView />,
        },
      ]}
    />
  )
}

export function InicioPage() {
  const { year } = useArchive()
  return <HomeView key={year.ejercicio} />
}
