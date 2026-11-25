import { useEffect, useState, type FormEvent } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { avisoDeEntrada, type Sesion } from "@/lib/acceso"
import { entrar, proveedorDeIdentidad } from "@/lib/api"

export function Entrada({
  onEntrada,
}: {
  onEntrada: (sesion: Sesion) => void
}) {
  const [correo, setCorreo] = useState("")
  const [contrasena, setContrasena] = useState("")
  const [enviando, setEnviando] = useState(false)
  const [fallo, setFallo] = useState<string | null>(() =>
    avisoDeEntrada(window.location.search)
  )
  const [proveedor, setProveedor] = useState<string | null>(null)

  useEffect(() => {
    if (window.location.search) {
      window.history.replaceState(
        null,
        "",
        window.location.pathname + window.location.hash
      )
    }
    let vigente = true
    proveedorDeIdentidad()
      .catch(() => null)
      .then((nombre) => vigente && setProveedor(nombre))
    return () => {
      vigente = false
    }
  }, [])

  const enviar = async (event: FormEvent) => {
    event.preventDefault()
    setEnviando(true)
    setFallo(null)
    try {
      onEntrada(await entrar(correo.trim(), contrasena))
    } catch (error) {
      const texto = error instanceof Error ? error.message.trim() : ""
      setFallo(texto || "No se pudo entrar")
      setEnviando(false)
    }
  }

  return (
    <div className="flex min-h-svh items-center justify-center p-6">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle className="text-2xl font-semibold tracking-tight">
            Kuestor
          </CardTitle>
          <CardDescription>
            {proveedor
              ? `Entra con ${proveedor} o con tu correo y tu contraseña.`
              : "Entra con tu correo y tu contraseña."}
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          {proveedor && (
            <>
              <Button asChild>
                <a href="/acceso/oidc/entrar">Entrar con {proveedor}</a>
              </Button>
              <div className="flex items-center gap-3 text-xs text-muted-foreground">
                <span className="h-px flex-1 bg-border" />o
                <span className="h-px flex-1 bg-border" />
              </div>
            </>
          )}
          <form
            className="flex flex-col gap-4"
            onSubmit={(e) => void enviar(e)}
          >
            <div className="flex flex-col gap-1.5">
              <label htmlFor="entrada-correo" className="text-sm font-medium">
                Correo
              </label>
              <Input
                id="entrada-correo"
                type="email"
                autoComplete="username"
                required
                autoFocus
                value={correo}
                onChange={(e) => setCorreo(e.target.value)}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="entrada-contrasena"
                className="text-sm font-medium"
              >
                Contraseña
              </label>
              <Input
                id="entrada-contrasena"
                type="password"
                autoComplete="current-password"
                required
                value={contrasena}
                onChange={(e) => setContrasena(e.target.value)}
              />
            </div>
            {fallo && (
              <p role="alert" className="text-sm text-destructive">
                {fallo}
              </p>
            )}
            <Button
              type="submit"
              variant={proveedor ? "outline" : "default"}
              disabled={enviando}
            >
              {enviando ? "Entrando…" : "Entrar"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
