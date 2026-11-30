import { useEffect, useState } from "react"
import { Copy } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  agentesAjenos,
  configuracionClaudeDesktop,
  ordenClaudeCode,
  type AgentesDelPanel,
} from "@/lib/agentes"
import { activarAgentesLocales, cargarAgentes, retirarAgente } from "@/lib/api"
import { formatDate } from "@/lib/text"

function Copiable({ etiqueta, texto }: { etiqueta: string; texto: string }) {
  const [copiado, setCopiado] = useState<"si" | "no" | null>(null)
  const copiar = () => {
    if (!navigator.clipboard) {
      setCopiado("no")
      return
    }
    navigator.clipboard.writeText(texto).then(
      () => setCopiado("si"),
      () => setCopiado("no")
    )
  }
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm font-medium">{etiqueta}</span>
        <Button variant="ghost" size="sm" onClick={copiar}>
          <Copy />
          {copiado === "si" ? "Copiado" : "Copiar"}
        </Button>
      </div>
      {copiado === "no" && (
        <p role="alert" className="text-xs text-destructive">
          No se ha podido copiar: selecciona el texto y cópialo a mano.
        </p>
      )}
      <pre className="overflow-x-auto rounded-md bg-muted p-3 font-mono text-xs break-all whitespace-pre-wrap">
        {texto}
      </pre>
    </div>
  )
}

export function AgentesConectados() {
  const [lista, setLista] = useState<AgentesDelPanel | null>(null)
  const [fallo, setFallo] = useState<string | null>(null)
  const [ocupado, setOcupado] = useState(false)

  useEffect(() => {
    let vigente = true
    cargarAgentes()
      .then((respuesta) => vigente && setLista(respuesta))
      .catch(
        (error: unknown) =>
          vigente &&
          setFallo(error instanceof Error ? error.message : String(error))
      )
    return () => {
      vigente = false
    }
  }, [])

  const hacer = async (accion: () => Promise<AgentesDelPanel>) => {
    setOcupado(true)
    setFallo(null)
    try {
      setLista(await accion())
    } catch (error) {
      setFallo(error instanceof Error ? error.message : String(error))
    } finally {
      setOcupado(false)
    }
  }

  const local = lista?.local
  const idLocal = local?.id
  const otros = lista ? agentesAjenos(lista) : []

  return (
    <Card>
      <CardHeader>
        <CardTitle>Agentes</CardTitle>
        <p className="text-sm text-muted-foreground">
          Un agente (Claude, Claude Code, Cursor…) trabaja en Kuestor por MCP
          como tú, con tu rol, sin envío real al LROE ni acceso al certificado.
        </p>
      </CardHeader>
      <CardContent className="flex flex-col gap-4 text-sm">
        {lista?.modo === "oauth" && lista.direccion && (
          <>
            <p>
              Añade esta dirección como conector MCP en tu cliente. Te pedirá
              entrar aquí y decidir si se lo permites.
            </p>
            <Copiable etiqueta="Dirección del MCP" texto={lista.direccion} />
          </>
        )}
        {lista?.modo === "" && (
          <p className="text-muted-foreground">
            Este servidor no ofrece MCP: hace falta configurar
            KUESTOR_URL_PUBLICA.
          </p>
        )}
        {lista?.modo === "local" &&
          local &&
          (idLocal ? (
            <>
              <p>
                Los agentes de este equipo están permitidos. Añade Kuestor a tu
                cliente; funciona mientras esta ventana esté abierta.
              </p>
              <Copiable
                etiqueta="Claude Desktop (claude_desktop_config.json)"
                texto={configuracionClaudeDesktop(local)}
              />
              <Copiable etiqueta="Claude Code" texto={ordenClaudeCode(local)} />
              <div>
                <Button
                  variant="outline"
                  disabled={ocupado}
                  onClick={() => void hacer(() => retirarAgente(idLocal))}
                >
                  Dejar de permitirlos
                </Button>
              </div>
            </>
          ) : (
            <>
              <p>
                Permite que los clientes MCP de este equipo usen Kuestor
                mientras esta ventana esté abierta.
              </p>
              <div>
                <Button
                  disabled={ocupado}
                  onClick={() => void hacer(activarAgentesLocales)}
                >
                  Permitir agentes en este equipo
                </Button>
              </div>
            </>
          ))}
        {otros.length > 0 && (
          <ul className="flex flex-col divide-y rounded-md border">
            {otros.map((agente) => (
              <li
                key={agente.id}
                className="flex items-center justify-between gap-3 p-3"
              >
                <div className="flex flex-col">
                  <span className="font-medium">{agente.nombre}</span>
                  <span className="text-xs text-muted-foreground">
                    Desde el {formatDate(agente.creado_el)} · último uso el{" "}
                    {formatDate(agente.ultima_vez)}
                  </span>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={ocupado}
                  onClick={() => void hacer(() => retirarAgente(agente.id))}
                >
                  Retirar
                </Button>
              </li>
            ))}
          </ul>
        )}
        {lista?.modo === "oauth" && otros.length === 0 && (
          <p className="text-muted-foreground">Ningún agente tiene acceso.</p>
        )}
        {fallo && (
          <p role="alert" className="text-destructive">
            {fallo}
          </p>
        )}
      </CardContent>
    </Card>
  )
}
