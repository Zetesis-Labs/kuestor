import type { TonoExpediente } from "@/lib/expedientes"

export const TONO_BADGE: Record<TonoExpediente, string> = {
  rojo: "border-peligro/40 bg-peligro-fondo text-peligro",
  ambar: "border-aviso/40 bg-aviso-fondo text-aviso",
  verde: "border-exito/40 bg-exito-fondo text-exito",
  gris: "text-muted-foreground",
}

export const TONO_PUNTO: Record<TonoExpediente, string> = {
  rojo: "bg-peligro",
  ambar: "bg-aviso",
  verde: "bg-exito",
  gris: "bg-muted-foreground/40",
}

export const TONO_TEXTO: Record<TonoExpediente, string> = {
  rojo: "text-peligro",
  ambar: "text-aviso",
  verde: "text-exito",
  gris: "text-muted-foreground",
}
