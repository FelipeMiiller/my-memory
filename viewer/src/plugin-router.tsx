import { createHashHistory, createRouter } from "@tanstack/react-router"
import { describeUnknownError } from "./lib/errors"
import { routeTree } from "./plugin-routes/routeTree.gen"
import type { routeTree as PwaRouteTree } from "./routes/routeTree.gen"

/**
 * Roteador do **plugin Chrome** (ADR-074 §1).
 *
 * Árvore de rotas separada da PWA (`src/routes/routeTree.gen.ts`): o plugin
 * expõe **apenas** `/cortex`, porque é um agente de captura no navegador.
 * O editor Markdown, o grafo e o Code Graph pertencem à PWA.
 *
 * A árvore é gerada por `@tanstack/router-plugin` a partir de
 * `src/plugin-routes/` e **versionada** (ADR-060 D-5).
 *
 * > [!note]
 * > O `import type` da árvore da PWA é **apenas de tipo**: ele não entra no
 * > bundle. O cast existe porque o `Register` global do TanStack tem um único
 * > `router`, e a PWA o declara. Confinar o cast a este arquivo mantém a
 * > tipagem estrita em toda a PWA e evita duas declarações conflitantes.
 */
export const router = createRouter({
  routeTree: routeTree as unknown as typeof PwaRouteTree,
  // Histórico por **hash**: o Side Panel abre `index.html`, e o Chrome não
  // tem fallback de SPA para `chrome-extension://<id>/cortex` — recarregar o
  // painel nesse caminho devolvia a página de erro do navegador. Com hash,
  // a URL canônica é `index.html#/cortex` e recarregar funciona.
  history: createHashHistory(),
  defaultPreload: "intent",
  defaultErrorComponent: PluginFallbackError,
})

function PluginFallbackError({ error }: { error: unknown }) {
  return (
    <div className="p-6">
      <p className="text-sm font-semibold text-destructive">Erro na rota</p>
      <p className="mt-1 text-sm">{describeUnknownError(error)}</p>
    </div>
  )
}
