import { ArrowRight, FileText } from "lucide-react"
import type { ReactNode } from "react"

import { useArchive } from "@/components/archive"
import { ExpedienteDeclaracion } from "@/components/expediente-declaracion"
import { Euros } from "@/components/status"
import { Termino } from "@/components/termino"
import { TONO_PUNTO, TONO_TEXTO } from "@/components/tonos"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { useLoad } from "@/hooks/use-json"
import { loadRecords } from "@/lib/api"
import { CLASS_LABELS } from "@/lib/documents"
import {
  diferenciaResultado,
  etiquetaEstado,
  textoQuedan,
  casillasPorRevisar,
  type Expediente,
  type TonoExpediente,
} from "@/lib/expedientes"
import { claveExpediente } from "@/lib/hoy"
import { formatDate } from "@/lib/text"
import type { TaxDocument } from "@/lib/types"
import { declarationViewer } from "@/lib/vat"

type Paso = {
  nombre: ReactNode
  tono: TonoExpediente
  resumen: ReactNode
  detalle?: ReactNode
  accion?: ReactNode
}

export function ExpedienteFicha({
  e,
  decision,
  onCambio,
  mostrarPreparacion = true,
  soloDocumentos = false,
  onCalculo,
}: {
  e: Expediente
  decision: ReactNode
  onCambio?: () => void
  mostrarPreparacion?: boolean
  soloDocumentos?: boolean
  onCalculo?: () => void
}) {
  const { index, dataSources, open, ir } = useArchive()
  const ruta = index.ejercicios.find((y) => y.ejercicio === e.ejercicio)
    ?.archivos.documentos
  const { data, error } = useLoad(
    ruta ? () => loadRecords<TaxDocument>(ruta) : null,
    ruta ?? ""
  )
  if (ruta && !data && !error) return <Skeleton className="h-40 w-full" />
  const porId = new Map((data ?? []).map((d) => [d.id, d]))
  const declaracion = e.declaracion ? porId.get(e.declaracion) : undefined
  const justificante = e.justificante ? porId.get(e.justificante) : undefined
  const avisos = e.avisos_altos + e.avisos_medios
  const casillas = casillasPorRevisar(e)
  const informativas = [
    casillas.desglose > 0
      ? `${casillas.desglose} de desglose, informativas`
      : null,
    casillas.sinDato > 0 ? `${casillas.sinDato} sin importe declarado` : null,
  ]
    .filter(Boolean)
    .join(" · ")
  const esIva = e.modelo === "303" || e.modelo === "390"
  const abrir = (doc: TaxDocument, titulo: string) =>
    open(declarationViewer(doc, dataSources, titulo))
  const cerrado = e.dias < 0

  const pasos: Paso[] = [
    {
      nombre: "Periodo",
      tono:
        e.estado === "vencido"
          ? "rojo"
          : cerrado || e.registro
            ? "verde"
            : "gris",
      resumen: `${e.periodo === "ANUAL" ? "Anual" : e.periodo} ${e.ejercicio}`,
      detalle: `Plazo del ${formatDate(e.plazo_inicio)} al ${formatDate(e.plazo_fin)}, ${textoQuedan(e.dias)}`,
    },
    {
      nombre: <Termino clave="segun_el_libro">Libro</Termino>,
      tono:
        e.resultado_libro === null
          ? "gris"
          : avisos > 0 || casillas.distintas > 0
            ? "ambar"
            : "verde",
      resumen:
        e.resultado_libro === null ? (
          "Sin cifra del libro"
        ) : (
          <span className="font-mono tabular-nums">
            <Euros value={e.resultado_libro} />
          </span>
        ),
      detalle:
        avisos > 0 || casillas.distintas > 0
          ? `${avisos} avisos (${e.avisos_altos} prioritarios) · ${casillas.distintas} casillas distintas${informativas ? ` · ${informativas}` : ""}`
          : informativas || "Sin avisos ni diferencias",
      accion: esIva ? (
        <Button
          variant="outline"
          size="xs"
          onClick={() =>
            onCalculo
              ? onCalculo()
              : ir({
                  ejercicio: e.ejercicio,
                  pagina: "declaraciones",
                  seccion: "iva",
                  elemento: claveExpediente(e),
                })
          }
        >
          Casilla a casilla <ArrowRight />
        </Button>
      ) : undefined,
    },
    {
      nombre: <Termino clave="saldo_declarado">Declaración</Termino>,
      tono: declaracion
        ? "verde"
        : e.declaracion
          ? "ambar"
          : e.estado === "vencido"
            ? "rojo"
            : "gris",
      resumen: declaracion ? (
        <span className="font-mono tabular-nums">
          <Euros value={e.resultado_declarado} />
        </span>
      ) : e.declaracion ? (
        `Documento ${e.declaracion} sin catalogar`
      ) : (
        "No consta"
      ),
      detalle: declaracion
        ? [
            CLASS_LABELS[declaracion.clase_documental] ??
              declaracion.clase_documental,
            declaracion.validacion
              ? declaracion.validacion.cumple
                ? "cálculo interno cumple"
                : "cálculo interno no cumple"
              : null,
            e.resultado_declarado !== null && e.resultado_libro !== null
              ? `diferencia con el libro ${diferenciaResultado(e) ?? "—"} €`
              : null,
          ]
            .filter(Boolean)
            .join(" · ")
        : undefined,
      accion: declaracion ? (
        <Button
          variant="outline"
          size="xs"
          onClick={() =>
            abrir(declaracion, `${e.modelo} ${e.periodo} ${e.ejercicio}`)
          }
        >
          <FileText /> Ver la declaración
        </Button>
      ) : undefined,
    },
    {
      nombre: <Termino clave="presentacion_verificada">Justificante</Termino>,
      tono: e.registro ? "verde" : justificante ? "ambar" : "gris",
      resumen: e.registro ? (
        <span className="font-mono text-xs">{e.registro}</span>
      ) : justificante ? (
        "Justificante sin número de registro"
      ) : (
        "No consta"
      ),
      detalle: justificante
        ? [
            CLASS_LABELS[justificante.clase_documental] ??
              justificante.clase_documental,
            justificante.observaciones,
          ]
            .filter(Boolean)
            .join(" · ")
        : undefined,
      accion: justificante ? (
        <Button
          variant="outline"
          size="xs"
          onClick={() =>
            abrir(
              justificante,
              `Justificante ${e.modelo} ${e.periodo} ${e.ejercicio}`
            )
          }
        >
          <FileText /> Ver el justificante
        </Button>
      ) : undefined,
    },
    {
      nombre: <Termino clave="decision_del_titular">Decisión</Termino>,
      tono: "gris",
      resumen:
        e.decision === "cerrado"
          ? `Cerrado el ${formatDate(e.decidido_el)}`
          : `Deducido: ${etiquetaEstado(e.estado_derivado)}`,
      detalle:
        e.nota_decision || (e.decision === "cerrado" ? undefined : e.siguiente),
      accion: decision,
    },
  ]

  return (
    <div className="flex flex-col gap-3">
      {error && <p className="text-xs text-destructive">{error}</p>}
      <ol
        className={`grid gap-3 p-4 ${soloDocumentos ? "md:grid-cols-2" : "md:grid-cols-5"}`}
      >
        {(soloDocumentos ? pasos.slice(2, 4) : pasos).map((paso, i) => (
          <li
            key={i}
            className="flex min-w-0 flex-col gap-1 rounded-lg border bg-card p-3 whitespace-normal"
          >
            <span className="flex items-center gap-2 text-xs font-medium text-muted-foreground">
              <span
                className={`size-2 rounded-full ${TONO_PUNTO[paso.tono]}`}
                aria-hidden
              />
              {paso.nombre}
            </span>
            <span
              className={`text-sm font-medium break-words ${TONO_TEXTO[paso.tono]}`}
            >
              {paso.resumen}
            </span>
            {paso.detalle && (
              <span className="text-xs text-muted-foreground">
                {paso.detalle}
              </span>
            )}
            {paso.accion && <span className="mt-auto pt-1">{paso.accion}</span>}
          </li>
        ))}
      </ol>
      {mostrarPreparacion && ["303", "390", "349"].includes(e.modelo) && (
        <ExpedienteDeclaracion
          onCambio={onCambio}
          key={`${e.modelo}|${e.ejercicio}|${e.periodo}`}
          clave={{
            modelo: e.modelo,
            ejercicio: e.ejercicio,
            periodo: e.periodo,
          }}
        />
      )}
    </div>
  )
}
