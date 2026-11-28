import { defineConfig, devices } from "@playwright/test"

const baseURL = process.env.KUESTOR_DEMO_URL ?? "http://127.0.0.1:5187"

if (!["127.0.0.1", "localhost"].includes(new URL(baseURL).hostname)) {
  throw new Error("La captura solo admite un servidor local")
}

export default defineConfig({
  testDir: "./demo",
  workers: 1,
  retries: 0,
  timeout: 600_000,
  preserveOutput: "never",
  use: {
    baseURL,
    ...devices["Desktop Chrome"],
    viewport: { width: 1440, height: 900 },
    trace: "off",
    screenshot: "off",
    video: "off",
  },
})
