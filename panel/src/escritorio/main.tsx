import { StrictMode, useEffect, useState } from "react"
import { createRoot } from "react-dom/client"
import { invoke } from "@tauri-apps/api/core"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import "@/index.css"
import { Copias } from "./copias"
import "./selector.css"

function Selector() {
  const [modo, setModo] = useState<"local" | "remoto">("local")
  const [direccion, setDireccion] = useState("")
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState("")
  const [primeraInstalacion, setPrimeraInstalacion] = useState<boolean | null>(null)
  const [cifrarBase, setCifrarBase] = useState(false)
  const [copiando, setCopiando] = useState(false)

  function comprobarInstalacion() {
    void invoke<boolean>("primera_instalacion")
      .then(setPrimeraInstalacion)
      .catch((fallo) => setError(`No se pudo comprobar la instalación local: ${String(fallo)}`))
  }

  function reintentarComprobacion() {
    setError("")
    comprobarInstalacion()
  }

  useEffect(() => {
    comprobarInstalacion()
  }, [])

  async function abrir() {
    if (ocupado || copiando || (modo === "local" && primeraInstalacion === null)) return
    setOcupado(true)
    setError("")
    try {
      if (modo === "local") await invoke("iniciar_local", { cifrarBase: primeraInstalacion === true && cifrarBase })
      else await invoke("abrir_remoto", { direccion: direccion.trim() })
    } catch (fallo) {
      setError(String(fallo))
      setOcupado(false)
    }
  }

  return (
    <main className="marco">
      <h1>Elegir instancia</h1>
      <p className="intro">Abre tus datos en este equipo o entra en una instancia que ya tengas en un servidor.</p>

      <div className="opciones" role="radiogroup" aria-label="Ubicación de la instancia">
        <label className={modo === "local" ? "opcion activa" : "opcion"}>
          <input type="radio" name="modo" checked={modo === "local"} onChange={() => setModo("local")} />
          <span className="texto"><strong>En este equipo</strong><small>Los datos se guardan en la carpeta de Kuestor del usuario.</small></span>
        </label>
        <label className={modo === "remoto" ? "opcion activa" : "opcion"}>
          <input type="radio" name="modo" checked={modo === "remoto"} onChange={() => setModo("remoto")} />
          <span className="texto"><strong>En un servidor</strong><small>Conecta con una instalación existente mediante HTTPS.</small></span>
        </label>
      </div>

      {modo === "local" && primeraInstalacion === true && (
        <label className="cifrado">
          <input type="checkbox" checked={cifrarBase} onChange={(event) => setCifrarBase(event.target.checked)} />
          <span><strong>Cifrar la base de datos</strong><small>Los documentos se guardan por separado. La clave queda en el llavero de este equipo.</small></span>
        </label>
      )}

      {modo === "remoto" && (
        <label className="campo">Dirección del servidor
          <Input type="url" value={direccion} onChange={(event) => setDireccion(event.target.value)} placeholder="https://kuestor.ejemplo.com" autoComplete="url" />
        </label>
      )}
      {error && <p className="error" role="alert">{error}{modo === "local" && primeraInstalacion === null && <button className="reintentar" type="button" onClick={reintentarComprobacion}>Reintentar comprobación</button>}</p>}
      <Button className="continuar" type="button" onClick={abrir} disabled={ocupado || copiando || (modo === "local" && primeraInstalacion === null) || (modo === "remoto" && !direccion.trim())}>
        {ocupado ? "Abriendo…" : "Abrir Kuestor"}
      </Button>
      <p className="pie">Una instancia local se detiene al cerrar la ventana.</p>
      {modo === "local" && primeraInstalacion !== null && (
        <Copias
          ocupado={ocupado}
          alCambiar={(trabajando) => {
            setCopiando(trabajando)
            if (!trabajando) comprobarInstalacion()
          }}
        />
      )}
    </main>
  )
}

createRoot(document.getElementById("root")!).render(<StrictMode><Selector /></StrictMode>)
