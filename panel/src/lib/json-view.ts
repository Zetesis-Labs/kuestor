import { formatEuros, toCents } from "./importes.ts"
import { formatDate } from "./text.ts"

export type Leaf = {
  kind: "money" | "date" | "text" | "empty" | "path"
  text: string
}

const FILE_PATH =
  /^[\w.-][^\n]*\/[^\n]*\.(pdf|json|md|csv|tsv|txt|png|jpe?g|xlsx)$/i
const ISO_DATE = /^\d{4}-\d{2}-\d{2}$/

export function humanize(key: string) {
  const words = key.replace(/_eur$/, "").replaceAll("_", " ").trim()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

export function leaf(key: string, value: unknown): Leaf {
  if (value === null || value === undefined || value === "") {
    return { kind: "empty", text: "—" }
  }
  if (typeof value === "boolean")
    return { kind: "text", text: value ? "Sí" : "No" }
  const text = String(value)
  if (key.endsWith("_eur") && /^-?\d+(\.\d+)?$/.test(text)) {
    return { kind: "money", text: formatEuros(toCents(text)) }
  }
  if (ISO_DATE.test(text)) return { kind: "date", text: formatDate(text) }
  if (FILE_PATH.test(text)) return { kind: "path", text }
  return { kind: "text", text }
}

function isPlain(value: unknown) {
  return value === null || typeof value !== "object"
}

export function isTable(value: unknown[]) {
  return (
    value.length > 0 &&
    value.every(
      (item) =>
        item !== null &&
        typeof item === "object" &&
        !Array.isArray(item) &&
        Object.values(item).every(isPlain)
    )
  )
}
