const TRIMESTRES: Record<string, string> = {
  "1T": "primer trimestre",
  "2T": "segundo trimestre",
  "3T": "tercer trimestre",
  "4T": "cuarto trimestre",
}

const MESES = [
  "enero",
  "febrero",
  "marzo",
  "abril",
  "mayo",
  "junio",
  "julio",
  "agosto",
  "septiembre",
  "octubre",
  "noviembre",
  "diciembre",
]

type Declaracion = { modelo: string; periodo: string; ejercicio: number }

function periodoLlano(periodo: string) {
  if (TRIMESTRES[periodo]) return `del ${TRIMESTRES[periodo]}`
  const mes = Number(periodo)
  if (Number.isInteger(mes) && mes >= 1 && mes <= 12)
    return `de ${MESES[mes - 1]}`
  return periodo === "ANUAL" ? "anual" : periodo
}

// nombreDeclaracion nombra una declaración como la entiende quien no conoce los modelos: «IVA del primer trimestre de
// 2026»; el código del modelo va aparte, con codigoDeclaracion.
export function nombreDeclaracion({ modelo, periodo, ejercicio }: Declaracion) {
  switch (modelo) {
    case "303":
      return `IVA ${periodoLlano(periodo)} de ${ejercicio}`
    case "390":
      return `Resumen anual del IVA de ${ejercicio}`
    case "349":
      return `Operaciones con la UE ${periodoLlano(periodo)} de ${ejercicio}`
    case "IRPF":
      return `Renta de ${ejercicio}`
  }
  return `Modelo ${modelo} ${periodoLlano(periodo)} de ${ejercicio}`
}

// codigoDeclaracion es el nombre técnico que acompaña al llano: «303 · 1T», «390», «Renta».
export function codigoDeclaracion({
  modelo,
  periodo,
}: Omit<Declaracion, "ejercicio">) {
  if (modelo === "IRPF") return "Renta"
  return periodo === "ANUAL" || periodo === "390"
    ? modelo
    : `${modelo} · ${periodo}`
}

// nombreCorto cabe en una casilla pequeña sin el código del modelo: «IVA 1T», «Resumen del IVA», «Renta».
export function nombreCorto({
  modelo,
  periodo,
}: Omit<Declaracion, "ejercicio">) {
  switch (modelo) {
    case "303":
      return `IVA ${periodo}`
    case "390":
      return "Resumen del IVA"
    case "349":
      return `UE ${periodo}`
    case "IRPF":
      return "Renta"
  }
  return `${modelo} ${periodo}`
}
