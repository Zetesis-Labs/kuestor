export function problemaDeContrasena(
  primera: string,
  segunda: string,
  minimo: number
) {
  if ([...primera].length < minimo)
    return `La contraseña necesita al menos ${minimo} caracteres.`
  if (primera !== segunda) return "Las dos contraseñas no coinciden."
  return null
}
