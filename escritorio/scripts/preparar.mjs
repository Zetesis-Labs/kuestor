import { execFileSync } from "node:child_process"
import { mkdirSync } from "node:fs"
import { resolve } from "node:path"
import { fileURLToPath } from "node:url"

const raiz = fileURLToPath(new URL("../../", import.meta.url))
const escritorio = resolve(raiz, "escritorio")
const objetivo = process.argv[2] || execFileSync("rustc", ["--print", "host-tuple"], { encoding: "utf8" }).trim()
const destinos = {
  "aarch64-apple-darwin": ["darwin", "arm64", ""],
  "x86_64-apple-darwin": ["darwin", "amd64", ""],
  "x86_64-pc-windows-msvc": ["windows", "amd64", ".exe"],
  "x86_64-pc-windows-gnu": ["windows", "amd64", ".exe"],
}
const destino = destinos[objetivo]
if (!destino) throw new Error(`Objetivo no admitido: ${objetivo}`)

execFileSync("pnpm", ["--dir", "panel", "build"], { cwd: raiz, stdio: "inherit", shell: process.platform === "win32" })
const plantillas = resolve(escritorio, "src-tauri/recursos/plantillas")
const python = process.platform === "win32" ? "py" : "python3"
execFileSync(python, [...(process.platform === "win32" ? ["-3"] : []), resolve(raiz, "scripts/plantillas-escritorio.py"), plantillas], {
  cwd: raiz,
  stdio: "inherit",
})
mkdirSync(resolve(escritorio, "src-tauri/binaries"), { recursive: true })
execFileSync("go", ["build", "-tags", "kuestor_escritorio", "-o", resolve(escritorio, `src-tauri/binaries/kuestor-${objetivo}${destino[2]}`), "./cmd/kuestor"], {
  cwd: raiz,
  env: { ...process.env, GOOS: destino[0], GOARCH: destino[1], CGO_ENABLED: "0" },
  stdio: "inherit",
})
