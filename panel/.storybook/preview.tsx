import type { Preview } from "@storybook/react-vite"

import "../src/index.css"
import { ThemeProvider } from "../src/components/theme-provider"
import { instalarServidor } from "../src/historias/servidor"

instalarServidor()

const preview: Preview = {
  parameters: {
    layout: "fullscreen",
    options: {
      storySort: {
        order: [
          "Presentación",
          "Pantallas",
          [
            "Inicio",
            "Facturas y gastos",
            "Impuestos",
            "Revisiones",
            "Documentos",
            "Configuración",
            "Acceso y permisos",
          ],
          "Piezas",
        ],
      },
    },
  },
  decorators: [
    (Historia) => (
      <ThemeProvider defaultTheme="light" storageKey="kuestor-historias-tema">
        <Historia />
      </ThemeProvider>
    ),
  ],
}

export default preview
