import { describe, expect, it } from "vitest"

import {
  agentesAjenos,
  configuracionClaudeDesktop,
  consultaDeAutorizacion,
  ordenClaudeCode,
} from "./agentes.ts"

describe("consultaDeAutorizacion", () => {
  it("recupera la petición de autorización que el servidor deja en el fragmento", () => {
    const consulta =
      "client_id=abc.def&redirect_uri=https%3A%2F%2Fclaude.ai%2Fcb&state=x"
    expect(
      consultaDeAutorizacion("#autorizar=" + encodeURIComponent(consulta))
    ).toBe(consulta)
  })

  it("ignora cualquier otro fragmento o una petición sin cliente", () => {
    expect(consultaDeAutorizacion("#/2026/inicio")).toBeNull()
    expect(consultaDeAutorizacion("#alta-local=abc")).toBeNull()
    expect(
      consultaDeAutorizacion("#autorizar=" + encodeURIComponent("state=x"))
    ).toBeNull()
    expect(consultaDeAutorizacion("#autorizar=%E0%A4%A")).toBeNull()
  })
})

const local = {
  id: "agente:1",
  orden: "/Applications/Kuestor.app/Contents/MacOS/kuestor",
  argumentos: [
    "mcp",
    "-datos",
    "/Users/ana/Library/Application Support/dev.zetesis.kuestor",
  ],
}

describe("configuración del puente local", () => {
  it("da el bloque de Claude Desktop con la orden y sus argumentos", () => {
    expect(JSON.parse(configuracionClaudeDesktop(local))).toEqual({
      mcpServers: {
        kuestor: { command: local.orden, args: local.argumentos },
      },
    })
  })

  it("da la orden de Claude Code con cada parte entre comillas", () => {
    expect(ordenClaudeCode(local)).toBe(
      'claude mcp add kuestor -- "/Applications/Kuestor.app/Contents/MacOS/kuestor" "mcp" "-datos" "/Users/ana/Library/Application Support/dev.zetesis.kuestor"'
    )
    expect(ordenClaudeCode({ orden: 'C:\\a"b$c', argumentos: ["mcp"] })).toBe(
      'claude mcp add kuestor -- "C:\\\\a\\"b\\$c" "mcp"'
    )
  })

  it("separa de la lista el agente de este equipo", () => {
    const otro = {
      id: "agente:2",
      nombre: "Claude",
      creado_el: "",
      ultima_vez: "",
      caduca_el: "",
    }
    expect(
      agentesAjenos({
        modo: "local",
        local,
        agentes: [{ ...otro, id: "agente:1", nombre: "Este equipo" }, otro],
      })
    ).toEqual([otro])
  })
})
