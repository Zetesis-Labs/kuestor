import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { configDefaults, defineConfig } from "vitest/config"

// Solo para desarrollar la interfaz: los datos los sirve Kuestor (`kuestor servir` o `kuestor-demo`) en 127.0.0.1:5180.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    rollupOptions: {
      input: {
        panel: resolve(import.meta.dirname, "index.html"),
        selector: resolve(import.meta.dirname, "selector.html"),
      },
    },
  },
  test: {
    exclude: [
      ...configDefaults.exclude,
      "e2e/**",
      "e2e-local/**",
      "demo/**",
      "historias/**",
    ],
  },
  resolve: {
    alias: {
      "@": resolve(import.meta.dirname, "./src"),
    },
  },
  server: {
    host: "127.0.0.1",
    strictPort: true,
    port: 5181,
    fs: { strict: true, allow: [import.meta.dirname] },
    proxy: Object.fromEntries(
      ["/archivo", "/acceso", "/ficheros", "/copia"].map((ruta) => [
        ruta,
        "http://127.0.0.1:5180",
      ])
    ),
  },
})
