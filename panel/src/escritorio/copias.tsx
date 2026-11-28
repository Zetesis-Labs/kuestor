import { useEffect, useState } from "react"
import { invoke } from "@tauri-apps/api/core"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { problemaDeContrasena } from "@/lib/copia"

type Automatica = { carpeta: string; ultima?: string; fallo?: string; fallo_el?: string; aviso?: string; aviso_el?: string }

const DIAS_SIN_COPIA = 7

type EstadoCopias = {
  instalada: boolean
  automatica: Automatica | null
  minimo: number
  nombre: string
}

type CopiaHecha = { fichero: string; obligados: number; documentos: number }

type CopiaRestaurada = CopiaHecha & { apartada?: string; aviso?: string }

type Accion = "copia" | "automatica" | "restaurar" | null

function fecha(instante?: string) {
  if (!instante) return "todavía ninguna"
  const valor = new Date(instante)
  return Number.isNaN(valor.getTime()) ? instante : valor.toLocaleString("es-ES", { dateStyle: "long", timeStyle: "short" })
}

function diasDesde(instante?: string) {
  if (!instante) return null
  const valor = new Date(instante).getTime()
  return Number.isNaN(valor) ? null : Math.floor((Date.now() - valor) / 86_400_000)
}

function plural(cantidad: number, singular: string, varios: string) {
  return `${cantidad} ${cantidad === 1 ? singular : varios}`
}

export function Copias({ ocupado, alCambiar }: { ocupado: boolean; alCambiar: (trabajando: boolean) => void }) {
  const [estado, setEstado] = useState<EstadoCopias | null>(null)
  const [accion, setAccion] = useState<Accion>(null)
  const [contrasena, setContrasena] = useState("")
  const [repetida, setRepetida] = useState("")
  const [origen, setOrigen] = useState("")
  const [cifrar, setCifrar] = useState(false)
  const [trabajando, setTrabajando] = useState(false)
  const [mensaje, setMensaje] = useState("")
  const [error, setError] = useState("")

  function consultar() {
    void invoke<EstadoCopias>("estado_copias")
      .then(setEstado)
      .catch((fallo) => setError(`No se pudo consultar las copias: ${String(fallo)}`))
  }

  useEffect(() => {
    consultar()
  }, [])

  function abrir(nueva: Accion) {
    setAccion(nueva)
    setContrasena("")
    setRepetida("")
    setOrigen("")
    setCifrar(false)
    setMensaje("")
    setError("")
  }

  async function trabajar(tarea: () => Promise<string | null>) {
    setTrabajando(true)
    alCambiar(true)
    setError("")
    setMensaje("")
    try {
      const hecho = await tarea()
      if (hecho !== null) {
        setMensaje(hecho)
        setAccion(null)
        setContrasena("")
        setRepetida("")
      }
    } catch (fallo) {
      setError(String(fallo))
    } finally {
      setTrabajando(false)
      alCambiar(false)
      consultar()
    }
  }

  function comprobarContrasenas() {
    const problema = estado && problemaDeContrasena(contrasena, repetida, estado.minimo)
    if (problema) setError(problema)
    return !problema
  }

  function hacerCopia() {
    if (!estado || !comprobarContrasenas()) return
    void trabajar(async () => {
      const hecha = await invoke<CopiaHecha | null>("hacer_copia", { contrasena, nombre: estado.nombre })
      if (!hecha) return null
      return `Copia guardada en ${hecha.fichero}: ${plural(hecha.obligados, "obligado", "obligados")} y ${plural(hecha.documentos, "documento", "documentos")}.`
    })
  }

  function configurar() {
    if (!comprobarContrasenas()) return
    void trabajar(async () => {
      const nuevo = await invoke<EstadoCopias | null>("configurar_copias", { contrasena })
      if (!nuevo) return null
      return `Al cerrar Kuestor se hará una copia al día en ${nuevo.automatica?.carpeta ?? "la carpeta elegida"}, y se guardan las cinco últimas.`
    })
  }

  function desactivar() {
    void trabajar(async () => {
      await invoke("desactivar_copias")
      return "Copia automática desactivada. Las copias ya hechas siguen en su carpeta."
    })
  }

  function elegirOrigen() {
    setError("")
    void invoke<string | null>("elegir_copia")
      .then((ruta) => {
        if (ruta) {
          abrir("restaurar")
          setOrigen(ruta)
        }
      })
      .catch((fallo) => setError(String(fallo)))
  }

  function restaurar() {
    if (!origen || !contrasena) return
    void trabajar(async () => {
      const hecha = await invoke<CopiaRestaurada>("restaurar_copia", { origen, contrasena, cifrarBase: cifrar })
      const partes = [
        `Copia restaurada: ${plural(hecha.obligados, "obligado", "obligados")} y ${plural(hecha.documentos, "documento", "documentos")}. Entra con el correo y la contraseña que usabas donde se hizo la copia.`,
      ]
      if (hecha.apartada) partes.push(`La instalación anterior quedó en ${hecha.apartada}; bórrala cuando compruebes que todo está bien.`)
      if (hecha.aviso) partes.push(hecha.aviso)
      return partes.join(" ")
    })
  }

  const bloqueado = ocupado || trabajando || !estado
  const automatica = estado?.automatica

  return (
    <section className="copias" aria-labelledby="titulo-copias">
      <h2 id="titulo-copias">Copias de seguridad</h2>
      {estado?.instalada ? (
        <p className="estado-copias">
          {automatica
            ? `Copia automática al cerrar, en ${automatica.carpeta}. Última: ${fecha(automatica.ultima)}.`
            : "Sin copia automática. Una copia lleva tus datos, tus documentos y el certificado, cifrados con tu contraseña."}
        </p>
      ) : (
        <p className="estado-copias">¿Vienes de otro equipo o de un servidor? Restaura una copia de Kuestor para seguir donde lo dejaste.</p>
      )}
      {automatica?.fallo && (
        <p className="aviso-copia" role="alert">La última copia automática falló ({fecha(automatica.fallo_el)}): {automatica.fallo}</p>
      )}
      {automatica?.aviso && (
        <p className="aviso-copia" role="alert">La última copia automática se hizo, pero con un aviso ({fecha(automatica.aviso_el)}): {automatica.aviso}</p>
      )}
      {automatica && !automatica.fallo && (diasDesde(automatica.ultima) ?? 0) >= DIAS_SIN_COPIA && (
        <p className="estado-copias" role="status">
          La última copia automática es de hace {diasDesde(automatica.ultima)} días. Se hace al cerrar Kuestor; si lo has usado desde entonces, comprueba que la carpeta sigue disponible.
        </p>
      )}

      <div className="botones-copias">
        {estado?.instalada && (
          <>
            <Button type="button" variant="outline" disabled={bloqueado} onClick={() => abrir("copia")}>Hacer copia ahora…</Button>
            <Button type="button" variant="outline" disabled={bloqueado} onClick={() => abrir("automatica")}>
              {automatica ? "Cambiar la copia automática…" : "Copia automática…"}
            </Button>
            {automatica && <Button type="button" variant="ghost" disabled={bloqueado} onClick={desactivar}>Desactivar</Button>}
          </>
        )}
        <Button type="button" variant="outline" disabled={bloqueado} onClick={elegirOrigen}>Restaurar una copia…</Button>
      </div>

      {(accion === "copia" || accion === "automatica") && estado && (
        <form className="formulario-copia" onSubmit={(evento) => { evento.preventDefault(); if (accion === "copia") hacerCopia(); else configurar() }}>
          <label className="campo">Contraseña de la copia
            <Input type="password" autoComplete="new-password" value={contrasena} onChange={(evento) => setContrasena(evento.target.value)} />
          </label>
          <label className="campo">Repítela
            <Input type="password" autoComplete="new-password" value={repetida} onChange={(evento) => setRepetida(evento.target.value)} />
          </label>
          <small>
            Al menos {estado.minimo} caracteres. Guárdala bien: sin ella la copia no se puede abrir.
            {accion === "automatica" && " Queda en el llavero de este equipo para hacer las copias al cerrar."}
          </small>
          <div className="botones-copias">
            <Button type="submit" disabled={trabajando}>
              {trabajando ? "Trabajando…" : accion === "copia" ? "Elegir dónde guardarla…" : "Elegir la carpeta…"}
            </Button>
            <Button type="button" variant="ghost" disabled={trabajando} onClick={() => abrir(null)}>Cancelar</Button>
          </div>
        </form>
      )}

      {accion === "restaurar" && origen && (
        <form className="formulario-copia" onSubmit={(evento) => { evento.preventDefault(); restaurar() }}>
          <p className="ruta-copia">{origen}</p>
          <label className="campo">Contraseña de la copia
            <Input type="password" autoComplete="current-password" value={contrasena} onChange={(evento) => setContrasena(evento.target.value)} />
          </label>
          <label className="cifrado">
            <input type="checkbox" checked={cifrar} onChange={(evento) => setCifrar(evento.target.checked)} />
            <span><strong>Cifrar la base de datos</strong><small>La clave queda en el llavero de este equipo.</small></span>
          </label>
          {estado?.instalada && (
            <small>La instalación que hay ahora en este equipo se aparta a una carpeta al lado, sin borrar nada.</small>
          )}
          <div className="botones-copias">
            <Button type="submit" disabled={trabajando || !contrasena}>{trabajando ? "Restaurando…" : "Restaurar"}</Button>
            <Button type="button" variant="ghost" disabled={trabajando} onClick={() => abrir(null)}>Cancelar</Button>
          </div>
        </form>
      )}

      {error && <p className="aviso-copia" role="alert">{error}</p>}
      {mensaje && <p className="mensaje-copia" role="status">{mensaje}</p>}
    </section>
  )
}
