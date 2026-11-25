import type { Meta, StoryObj } from "@storybook/react-vite"

import { WarningList } from "@/components/warnings"

const meta = {
  title: "Piezas/Avisos de un cálculo",
  component: WarningList,
  parameters: { layout: "padded" },
} satisfies Meta<typeof WarningList>

export default meta

type Historia = StoryObj<typeof meta>

export const SinAvisos: Historia = { args: { warnings: [] } }

export const PorGravedad: Historia = {
  name: "Por gravedad",
  args: {
    warnings: [
      {
        codigo: "operacion_no_recompuesta",
        gravedad: "alta",
        texto:
          "1 operación fuera del alcance del régimen general o sin datos suficientes: F2026 019. Se excluye de la liquidación; el resultado está incompleto.",
      },
      {
        codigo: "casilla_difiere",
        gravedad: "media",
        casilla: "30",
        texto:
          "La cuota deducible del libro (538,02 €) no coincide con la declarada (544,11 €).",
      },
      {
        codigo: "redondeo",
        gravedad: "baja",
        casilla: "08",
        texto: "Diferencia de un céntimo por el redondeo de cada factura.",
      },
    ],
  },
}
