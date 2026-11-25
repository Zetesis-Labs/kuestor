import { Button } from "@/components/ui/button"

export function MostrarMas({
  restantes,
  mostrados,
  onClick,
}: {
  restantes: number
  mostrados: number
  onClick: () => void
}) {
  if (restantes <= 0) return null
  return (
    <div className="flex items-center justify-center gap-3 py-3 text-sm text-muted-foreground">
      <span>
        {mostrados} de {mostrados + restantes}
      </span>
      <Button variant="outline" size="sm" onClick={onClick}>
        Mostrar {Math.min(100, restantes)} más
      </Button>
    </div>
  )
}
