import type { TonoExpediente } from "./expedientes.ts"
import { formatEuros, toCents } from "./importes.ts"
import { resultOf } from "./models.ts"
import type { Simulation } from "./vat.ts"

type DatosComparacion = {
  simulation: Simulation
  declaredResult: string | null
  bookResult?: string | null
  bookIncomplete?: boolean
  hayDeclaracion: boolean
}

export type ResumenComparacion = {
  resultadoProvisional?: boolean
  estadoResultado: "igual" | "distinto" | "sin_datos" | "incompleto"
  casillasDistintas: number
  casillasSinDatos: number
  casillasDesglose: number
  texto: string
  tono: "normal" | "aviso" | "error"
}

const REDONDEO_CENTIMOS = 2

export function resumirComparacion({
  simulation,
  declaredResult,
  bookResult,
  bookIncomplete,
  hayDeclaracion,
}: DatosComparacion): ResumenComparacion {
  const casillasDistintas = new Set(
    simulation.diferencias
      .filter(
        (item) =>
          item.clase !== "redondeo" &&
          item.clase !== "sin_dato" &&
          item.clase !== "desglose"
      )
      .map((item) => item.casilla)
  ).size
  const casillasSinDatos = new Set(
    simulation.diferencias
      .filter((item) => item.clase === "sin_dato")
      .map((item) => item.casilla)
  ).size
  const casillasDesglose = new Set(
    simulation.diferencias
      .filter((item) => item.clase === "desglose")
      .map((item) => item.casilla)
  ).size
  const conteo = { casillasDistintas, casillasSinDatos, casillasDesglose }
  const detalle = [
    casillasDistintas
      ? `${casillasDistintas} ${casillasDistintas === 1 ? "casilla distinta" : "casillas distintas"}`
      : null,
    casillasSinDatos ? `${casillasSinDatos} sin datos comparables` : null,
    casillasDesglose
      ? `${casillasDesglose} ${casillasDesglose === 1 ? "diferencia de desglose" : "diferencias de desglose"}`
      : null,
  ]
    .filter(Boolean)
    .join("; ")
  if (bookResult === undefined ? simulation.incompleta : bookIncomplete) {
    return {
      estadoResultado: "incompleto",
      ...conteo,
      texto: `Cálculo incompleto; comparación pendiente${detalle ? `; ${detalle}` : ""}`,
      tono: "aviso",
    }
  }
  if (!hayDeclaracion) {
    return {
      estadoResultado: "sin_datos",
      ...conteo,
      texto: `Sin declaración disponible para comparar${detalle ? `; ${detalle}` : ""}`,
      tono: "aviso",
    }
  }
  if (declaredResult === null) {
    return {
      estadoResultado: "sin_datos",
      ...conteo,
      texto:
        "La declaración está disponible, pero falta su resultado para comparar",
      tono: "aviso",
    }
  }
  if (
    simulation.casillas_propuestas?.includes(
      simulation.modelo === "390" ? "110" : "36"
    )
  ) {
    return {
      estadoResultado: "sin_datos",
      ...conteo,
      resultadoProvisional: true,
      texto: `Resultado provisional; falta comprobar los pagos y devoluciones${detalle ? `; ${detalle}` : ""}`,
      tono: "aviso",
    }
  }
  const calculado = bookResult === undefined ? resultOf(simulation) : bookResult
  if (calculado === null) {
    return {
      estadoResultado: "sin_datos",
      ...conteo,
      texto: "Falta el resultado calculado para comparar",
      tono: "aviso",
    }
  }
  const diferencia = Math.abs(toCents(calculado) - toCents(declaredResult))
  if (!Number.isFinite(diferencia)) {
    return {
      estadoResultado: "sin_datos",
      ...conteo,
      texto: "El resultado no se puede comparar",
      tono: "aviso",
    }
  }
  if (diferencia > REDONDEO_CENTIMOS) {
    return {
      estadoResultado: "distinto",
      ...conteo,
      texto: `Resultado distinto de lo presentado${detalle ? `; ${detalle}` : ""}`,
      tono: "error",
    }
  }
  return {
    estadoResultado: "igual",
    ...conteo,
    texto: `Resultado igual${detalle ? `; ${detalle}` : ""}`,
    tono: detalle ? "aviso" : "normal",
  }
}

// fraseComparacion dice en llano si el cálculo coincide con lo presentado; el resumen técnico queda para el detalle.
export function fraseComparacion(
  resumen: Pick<ResumenComparacion, "estadoResultado" | "resultadoProvisional">,
  declarado: string | null,
  libro: string | null,
  hayDeclaracion: boolean,
  revisado: "aceptado" | "cerrado" | null = null
): { texto: string; tono: TonoExpediente } {
  const frase = fraseSinRevision(resumen, declarado, libro, hayDeclaracion)
  if (!revisado || frase.tono === "verde" || frase.tono === "gris") return frase
  return {
    texto: `${frase.texto.replace(/\.$/, "")}; ${revisado === "cerrado" ? "cerraste el expediente" : "lo diste por bueno"}.`,
    tono: "gris",
  }
}

function fraseSinRevision(
  resumen: Pick<ResumenComparacion, "estadoResultado" | "resultadoProvisional">,
  declarado: string | null,
  libro: string | null,
  hayDeclaracion: boolean
): { texto: string; tono: TonoExpediente } {
  if (resumen.resultadoProvisional)
    return {
      texto: "Resultado provisional: falta comprobar los pagos y devoluciones.",
      tono: "ambar",
    }
  switch (resumen.estadoResultado) {
    case "igual":
      return { texto: "Coincide con lo presentado.", tono: "verde" }
    case "distinto":
      return {
        texto:
          declarado === null || libro === null
            ? "No coincide con lo presentado."
            : `No coincide con lo presentado: la diferencia es de ${formatEuros(Math.abs(toCents(declarado) - toCents(libro)))}.`,
        tono: "rojo",
      }
    case "incompleto":
      return {
        texto: "Falta un dato para comprobarlo del todo.",
        tono: "ambar",
      }
  }
  return hayDeclaracion
    ? {
        texto: "Falta el resultado de la declaración para comparar.",
        tono: "ambar",
      }
    : { texto: "Todavía no hay declaración presentada.", tono: "gris" }
}
