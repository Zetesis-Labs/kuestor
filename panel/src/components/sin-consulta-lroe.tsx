import { useArchive } from "@/components/archive"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"

// SinConsultaLroe explica qué falta cuando una pantalla del libro necesita una consulta del LROE que todavía no se ha hecho.
export function SinConsultaLroe({
  ejercicio,
  que,
}: {
  ejercicio: number
  que: string
}) {
  const { ir } = useArchive()
  return (
    <Alert>
      <AlertTitle>Todavía no has consultado el LROE</AlertTitle>
      <AlertDescription className="flex flex-col items-start gap-3">
        <p>
          {que} se leen de la última consulta del LROE en Batuz, y este obligado
          aún no tiene ninguna. Guarda el certificado y sincroniza el libro en
          Conexiones y actualización; después vuelve aquí.
        </p>
        <Button
          type="button"
          variant="outline"
          onClick={() =>
            ir({ ejercicio, pagina: "configuracion", seccion: "conexiones" })
          }
        >
          Ir a Conexiones y actualización
        </Button>
      </AlertDescription>
    </Alert>
  )
}
