import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig, loadEnv } from "vite"

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, resolve(import.meta.dirname, ".."), "HTTP_PORT")
  const httpPort = env.HTTP_PORT || "8080"

  return {
    plugins: [react(), tailwindcss()],
    server: {
      proxy: { "/api": `http://127.0.0.1:${httpPort}` },
    },
    resolve: {
      alias: {
        "@": resolve(import.meta.dirname, "./src"),
      },
    },
  }
})
