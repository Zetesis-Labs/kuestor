import { useState } from "react"
import { RefreshCw } from "lucide-react"

import { AgentesConectados } from "@/components/agentes-conectados"
import { useArchive } from "@/components/archive"
import { CopiaSeguridad } from "@/components/copia-seguridad"
import { LroeSync } from "@/components/lroe-sync"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { postJson } from "@/lib/api"
import { datosCambiados } from "@/lib/importar"
import { formatDate } from "@/lib/text"

export function ConexionesView() {
  const { index, refresh, navigate } = useArchive()
  const [running, setRunning] = useState(false)
  const [lines, setLines] = useState<string[]>([])
  const [failure, setFailure] = useState<string | null>(null)

  const importar = async () => {
    setRunning(true)
    setFailure(null)
    setLines([])
    try {
      const result = await postJson<{ resumen: string[] }>("importar", {})
      setLines(result.resumen)
      if (datosCambiados(result.resumen)) refresh()
    } catch (error) {
      setFailure(error instanceof Error ? error.message : String(error))
    } finally {
      setRunning(false)
    }
  }

  return (
    <div className="grid max-w-4xl gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>Actualizar el archivo</CardTitle>
          <p className="text-sm text-muted-foreground">
            Última importación: {formatDate(index.importaciones.ultima)}
          </p>
        </CardHeader>
        <CardContent className="flex flex-col items-start gap-3">
          <Button
            variant="outline"
            disabled={running}
            onClick={() => void importar()}
          >
            <RefreshCw className={running ? "animate-spin" : undefined} />
            {running ? "Importando…" : "Importar ahora"}
          </Button>
          {failure && (
            <p role="alert" className="text-sm text-destructive">
              {failure}
            </p>
          )}
          {lines.length > 0 && (
            <div role="status" className="flex flex-col gap-1 text-sm">
              {lines.map((line, index) => (
                <span key={`${index}-${line}`}>{line}</span>
              ))}
              {lines.some((line) => line.startsWith("Importación del")) && (
                <Button
                  variant="link"
                  size="sm"
                  className="h-auto justify-start px-0"
                  onClick={() => navigate("discrepancias", "importacion")}
                >
                  Ver el informe de importación
                </Button>
              )}
            </div>
          )}
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Certificado y sincronización</CardTitle>
          <p className="text-sm text-muted-foreground">
            Certificado y sincronización con el libro de Hacienda.
          </p>
        </CardHeader>
        <CardContent className="text-sm">
          <LroeSync
            refresh={refresh}
            verInforme={() => navigate("discrepancias", "importacion")}
          />
        </CardContent>
      </Card>
      <CopiaSeguridad />
      <AgentesConectados />
    </div>
  )
}
