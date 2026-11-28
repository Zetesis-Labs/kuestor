import { execFileSync } from "node:child_process"
import { statSync } from "node:fs"
import { resolve } from "node:path"
import { fileURLToPath } from "node:url"

const raiz = fileURLToPath(new URL("../../", import.meta.url))
const objetivo = process.env.TAURI_ENV_TARGET_TRIPLE || execFileSync("rustc", ["--print", "host-tuple"], { encoding: "utf8" }).trim()
const extension = objetivo.includes("windows") ? ".exe" : ""
const archivos = [
  `panel/dist/index.html`,
  `panel/dist/selector.html`,
  `escritorio/src-tauri/binaries/kuestor-${objetivo}${extension}`,
  `escritorio/src-tauri/recursos/plantillas/YB34920.pdf`,
  `escritorio/src-tauri/recursos/plantillas/YBIVA25.PDF`,
  `escritorio/src-tauri/recursos/plantillas/YBIVA25B.PDF`,
]
const faltan = archivos.filter((archivo) => {
  try { return statSync(resolve(raiz, archivo)).size === 0 } catch { return true }
})
if (faltan.length) {
  throw new Error(`Faltan recursos para ${objetivo}:\n${faltan.join("\n")}\nPrepara el panel, las plantillas y el sidecar antes de empaquetar.`)
}
