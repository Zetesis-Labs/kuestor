import { userEvent, within } from "storybook/test"

import type { Paso } from "./pantallas"

const ESPERA = { timeout: 15_000 }

function patron(texto: string, parcial?: boolean) {
  const literal = texto.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
  return new RegExp(parcial ? literal : `^\\s*${literal}\\s*$`, "i")
}

export async function darPasos(pasos: Paso[] = []) {
  const pagina = within(document.body)
  for (const paso of pasos) {
    if ("escribir" in paso) {
      const [campo] = await pagina
        .findAllByLabelText(patron(paso.etiqueta), {}, ESPERA)
        .catch(() => pagina.findAllByPlaceholderText(patron(paso.etiqueta)))
      await userEvent.type(campo, paso.escribir)
      continue
    }
    if ("elegir" in paso) {
      const [lista] = await pagina.findAllByLabelText(
        patron(paso.etiqueta),
        {},
        ESPERA
      )
      await userEvent.selectOptions(lista, paso.elegir)
      continue
    }
    const controles =
      "texto" in paso
        ? await pagina.findAllByText(
            patron(paso.texto, paso.parcial),
            {},
            ESPERA
          )
        : await pagina.findAllByRole(
            paso.rol,
            { name: patron(paso.nombre, paso.parcial) },
            ESPERA
          )
    await userEvent.click(controles[paso.n ?? 0])
  }
  document.body.dataset.pasos = "dados"
}
