import type { TonoExpediente } from "@/lib/expedientes"

export const TONO_BADGE: Record<TonoExpediente, string> = {
  rojo: "border-destructive/50 bg-destructive/10 text-destructive",
  ambar:
    "border-amber-500/50 bg-amber-500/10 text-amber-700 dark:text-amber-400",
  verde:
    "border-emerald-500/50 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400",
  gris: "text-muted-foreground",
}

export const TONO_PUNTO: Record<TonoExpediente, string> = {
  rojo: "bg-destructive",
  ambar: "bg-amber-500",
  verde: "bg-emerald-500",
  gris: "bg-muted-foreground/40",
}

export const TONO_TEXTO: Record<TonoExpediente, string> = {
  rojo: "text-destructive",
  ambar: "text-amber-700 dark:text-amber-400",
  verde: "text-emerald-700 dark:text-emerald-400",
  gris: "text-muted-foreground",
}
