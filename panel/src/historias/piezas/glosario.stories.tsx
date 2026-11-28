import type { Meta, StoryObj } from "@storybook/react-vite"

import { Termino } from "@/components/termino"
import { TooltipProvider } from "@/components/ui/tooltip"
import { GLOSARIO, type ClaveTermino } from "@/lib/glosario"

const meta = {
  title: "Piezas/Glosario",
  component: Termino,
  parameters: { layout: "padded" },
  decorators: [
    (Historia) => (
      <TooltipProvider>
        <Historia />
      </TooltipProvider>
    ),
  ],
} satisfies Meta<typeof Termino>

export default meta

type Historia = StoryObj<typeof meta>

export const UnTermino: Historia = {
  name: "Un término",
  args: { clave: "anotacion_esperada" },
}

export const Todos: Historia = {
  args: { clave: "saldo_declarado" },
  render: () => (
    <dl className="grid max-w-3xl gap-4">
      {(Object.keys(GLOSARIO) as ClaveTermino[]).map((clave) => (
        <div key={clave}>
          <dt className="font-medium">
            <Termino clave={clave} />
          </dt>
          <dd className="text-sm text-muted-foreground">
            {GLOSARIO[clave].texto}
          </dd>
        </div>
      ))}
    </dl>
  ),
}
