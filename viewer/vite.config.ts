import { existsSync, renameSync, rmSync } from "node:fs"
import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import { tanstackRouter } from "@tanstack/router-plugin/vite"
import react from "@vitejs/plugin-react"
import { defineConfig, loadEnv } from "vite"
import { resolveSurface } from "./src/lib/surface.ts"
import type { Surface } from "./src/lib/surface.ts"

/**
 * Base URL do MCP usada pelo proxy do dev server.
 *
 * A porta nunca é hardcoded no código da aplicação: quem decide é a variável
 * de ambiente `VITE_MCP_BASE_URL`. O default aponta para o servidor local do
 * MyMemory (`mem mcp --http`).
 */
const DEFAULT_MCP_BASE_URL = "http://127.0.0.1:38400"

/**
 * Move o HTML do plugin para a raiz do pacote.
 *
 * O Side Panel abre `index.html` (ADR-070), então o pacote da extensão
 * precisa dele na **raiz**. O Vite preserva o diretório do entry, e o entry
 * do plugin mora em `extension/` para não colidir com o `index.html` da PWA;
 * este passo faz a cola.
 */
function pluginIndexHtmlAtRoot() {
  return {
    name: "mymemory:plugin-index-html-at-root",
    apply: "build" as const,
    enforce: "post" as const,
    closeBundle() {
      const outDir = resolve(import.meta.dirname, "dist")
      const from = resolve(outDir, "extension/index.html")
      const to = resolve(outDir, "index.html")
      if (existsSync(from)) {
        renameSync(from, to)
        rmSync(resolve(outDir, "extension"), { recursive: true, force: true })
      }
    },
  }
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "VITE_")
  const mcpBaseUrl = env.VITE_MCP_BASE_URL || DEFAULT_MCP_BASE_URL

  // Superfície do build (ADR-074 §1). A flag `VITE_SURFACE` decide tudo:
  // árvore de rotas, entry HTML, assets estáticos e diretório de saída.
  // O modo do Vite (`--mode plugin`) é o atalho cross-platform para a mesma
  // coisa, usado pelos scripts npm.
  const surface: Surface = resolveSurface(
    env.VITE_SURFACE ?? (mode === "plugin" ? "plugin" : undefined)
  )
  const isPlugin = surface === "plugin"

  return {
    plugins: [
      tanstackRouter({
        target: "react",
        // Cada superfície tem a sua própria árvore de rotas (ADR-074 §1): o
        // plugin expõe apenas `/cortex`; a PWA expõe as seis rotas.
        routesDirectory: isPlugin ? "./src/plugin-routes" : "./src/routes",
        generatedRouteTree: isPlugin
          ? "./src/plugin-routes/routeTree.gen.ts"
          : "./src/routes/routeTree.gen.ts",
        // A árvore de rotas gerada fica versionada, junto das rotas.
        // ...e é ignorada pela varredura de arquivos de rota, para não virar
        // uma rota fantasma.
        routeFileIgnorePattern: "(routeTree\\.gen\\.ts|\\.test\\.tsx?$)",
        autoCodeSplitting: false,
      }),
      react(),
      tailwindcss(),
      ...(isPlugin ? [pluginIndexHtmlAtRoot()] : []),
    ],
    resolve: {
      alias: {
        "@": resolve(import.meta.dirname, "./src"),
      },
    },
    // Os assets estáticos são **mutuamente exclusivos** por natureza: o MV3
    // usa `side_panel`/`background.service_worker`; a PWA usa
    // `start_url`/`display`/`icons` (ADR-074 §1).
    publicDir: isPlugin ? "public/plugin" : "public/pwa",
    build: {
      // Plugin → `dist/` (pacote da extensão). PWA → `dist-pwa/` (SPA
      // publicada pelo transporte MCP).
      outDir: isPlugin ? "dist" : "dist-pwa",
      emptyOutDir: true,
      rolldownOptions: {
        // O plugin precisa do `index.html` na raiz do pacote (o Side Panel
        // abre `index.html`), então a entrada mora num diretório próprio e
        // sai com o nome `index.html`.
        input: isPlugin
          ? { index: resolve(import.meta.dirname, "extension/index.html") }
          : resolve(import.meta.dirname, "index.html"),
        output: {
          // Mantém um único chunk de produção para maximizar o dicionário gzip
          // e respeitar o orçamento estrito de 160 kB gzip-9 (ADR-060).
          codeSplitting: false,
        },
      },
    },
    server: {
      // Em desenvolvimento a SPA roda em outra porta que o MCP: o proxy
      // encaminha /mcp e /health para o servidor real.
      proxy: {
        "/mcp": { target: mcpBaseUrl, changeOrigin: true },
        "/health": { target: mcpBaseUrl, changeOrigin: true },
      },
    },
    preview: {
      // O mesmo encaminhamento vale para `npm run preview`, que serve o build
      // de produção.
      proxy: {
        "/mcp": { target: mcpBaseUrl, changeOrigin: true },
        "/health": { target: mcpBaseUrl, changeOrigin: true },
      },
    },
  }
})
