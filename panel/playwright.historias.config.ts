import { defineConfig, devices } from "@playwright/test"

export default defineConfig({
  testDir: "./historias",
  workers: 1,
  retries: 0,
  timeout: 300_000,
  preserveOutput: "never",
  use: {
    baseURL: "http://127.0.0.1:5188",
    ...devices["Desktop Chrome"],
    viewport: { width: 1440, height: 900 },
    trace: "off",
    screenshot: "off",
    video: "off",
  },
  webServer: {
    command:
      "pnpm exec vite preview --outDir storybook-static --host 127.0.0.1 --port 5188 --strictPort",
    url: "http://127.0.0.1:5188/index.json",
    reuseExistingServer: false,
  },
})
