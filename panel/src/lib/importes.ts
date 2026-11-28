const euros = new Intl.NumberFormat("es-ES", {
  style: "currency",
  currency: "EUR",
  useGrouping: "always",
})

export function toCents(amount: string | null) {
  if (!amount) return 0
  const [units, decimals = ""] = amount.replace("-", "").split(".")
  const cents = Number(units) * 100 + Number(decimals.padEnd(2, "0"))
  return amount.startsWith("-") ? -cents : cents
}

export function formatEuros(cents: number) {
  return euros.format(cents / 100)
}
