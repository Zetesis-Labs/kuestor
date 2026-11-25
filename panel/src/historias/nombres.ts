const CON_EXTENSION = /\.[a-z0-9]{2,5}$/i

export function ficheroDeRespuesta(ruta: string, consulta: string) {
  const segmentos = ruta
    .split("/")
    .filter(Boolean)
    .map((segmento) => encodeURIComponent(decodeURIComponent(segmento)))
  const base = segmentos.join("/")
  const sufijo = consulta ? `@${encodeURIComponent(consulta)}` : ""
  if (!sufijo && CON_EXTENSION.test(base)) return base
  return `${base}${sufijo}.json`
}
