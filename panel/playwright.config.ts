import { defineConfig, devices } from "@playwright/test"

const baseURL = process.env.KUESTOR_E2E_URL ?? "http://127.0.0.1:5181"
const url = new URL(baseURL)

if (!["127.0.0.1", "localhost", "[::1]"].includes(url.hostname)) {
  throw new Error("La suite de navegador solo admite un servidor local")
}

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 120_000,
  globalTimeout: 300_000,
  expect: { timeout: 15_000 },
  preserveOutput: "never",
  use: {
    baseURL,
    ...devices["Desktop Chrome"],
    trace: "off",
    screenshot: "off",
    video: "off",
  },
})
