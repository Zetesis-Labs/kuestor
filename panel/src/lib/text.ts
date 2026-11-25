export function fold(text: string) {
  return text
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase()
}

export function matches(query: string, fields: (string | null | undefined)[]) {
  const needle = fold(query.trim())
  return (
    !needle || fields.some((field) => field && fold(field).includes(needle))
  )
}

const dates = new Intl.DateTimeFormat("es-ES", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
})

export function formatDate(isoDate: string | null | undefined) {
  if (!isoDate) return "—"
  return dates.format(new Date(`${isoDate.slice(0, 10)}T00:00`))
}
