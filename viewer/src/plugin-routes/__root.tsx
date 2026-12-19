import { createRootRoute } from "@tanstack/react-router"
import { PluginRoot } from "@/components/plugin-root"
import { NotFoundComponent, RootErrorComponent } from "@/components/root-fallbacks"

/**
 * Rota raiz do **plugin Chrome** (ADR-074 §1).
 *
 * O plugin é a superfície de *captura + chat*: a única rota é `/cortex`. A
 * árvore de rotas vive em `viewer/src/plugin-routes/routeTree.gen.ts` e é
 * versionada (ADR-060 D-5).
 *
 * Este arquivo é **exclusivo do plugin**: o bundle da PWA tem a raiz dele em
 * `viewer/src/routes/__root.tsx`.
 */
export const Route = createRootRoute({
  component: PluginRoot,
  errorComponent: RootErrorComponent,
  notFoundComponent: NotFoundComponent,
})
