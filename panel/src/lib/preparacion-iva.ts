import { SIN_SESION, postJson } from "./api.ts"
import type { IdentidadExpediente } from "./declaraciones.ts"

export type CasillaManualIVA = {
  casilla: string
  importe: string
  referencia: string
  motivo: string
}

export type DatosPreparacionIVA = {
  codigo_postal: string
  telefono: string
  correo: string
  actividad_tipo: string
  actividad_epigrafe: string
  actividad_descripcion: string
  fecha_alta: string
  regimen_general_revisado: boolean
  fuente: string
  resultado: "" | "compensar" | "devolver"
  iban: string
  sin_existencias: boolean
  manuales: CasillaManualIVA[]
}

export type PreparacionIVA = IdentidadExpediente & {
  huella: string
  datos: DatosPreparacionIVA
  errores: string[]
  avisos: string[]
  exportable: boolean
  motor: string
}

export async function cargarPreparacionIVA(clave: IdentidadExpediente) {
  const consulta = new URLSearchParams({
    modelo: clave.modelo,
    ejercicio: String(clave.ejercicio),
    periodo: clave.periodo,
  })
  const respuesta = await fetch(`/archivo/modelos/iva?${consulta}`)
  if (respuesta.status === 401) window.dispatchEvent(new Event(SIN_SESION))
  if (!respuesta.ok)
    throw new Error(
      (await respuesta.text()).trim() ||
        "No se pudo cargar la preparación del IVA"
    )
  return (await respuesta.json()) as PreparacionIVA
}

export function guardarPreparacionIVA(
  clave: IdentidadExpediente,
  huella: string,
  datos: DatosPreparacionIVA
) {
  return postJson<PreparacionIVA>("modelos/iva", {
    ...clave,
    huella,
    datos: {
      ...datos,
      manuales: datos.manuales.map((manual) => ({
        ...manual,
        importe: importeManualIVA(manual.importe),
      })),
    },
  })
}

export function importeManualIVA(texto: string) {
  const valor = texto.trim().replace(",", ".")
  if (!/^-?\d+(?:\.\d{1,2})?$/.test(valor))
    throw new Error(
      "Introduce el importe sin separadores de miles y con un máximo de dos decimales."
    )
  const [entero, decimales = ""] = valor.split(".")
  return `${entero}.${decimales.padEnd(2, "0")}`
}
