import { formatEuros, toCents } from "@/lib/importes"

export function Euros({
  value,
  unidad,
}: {
  value: string | null | undefined
  unidad?: "porcentaje"
}) {
  if (value === null || value === undefined) {
    return <span className="text-muted-foreground">—</span>
  }
  const cents = toCents(value)
  if (unidad === "porcentaje") {
    return <span>{formatEuros(cents).replace("€", "%")}</span>
  }
  return <span>{formatEuros(cents)}</span>
}
