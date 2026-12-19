import { createRootRoute } from "@tanstack/react-router"
import { PwaRoot } from "@/components/pwa-root"
import { NotFoundComponent, RootErrorComponent } from "@/components/root-fallbacks"

/**
 * Rota raiz da **PWA** (ADR-074 §1).
 *
 * A PWA é a superfície completa: Cortex, Notas, Grafo, Code Graph e Drift.
 * A árvore de rotas vive em `viewer/src/routes/routeTree.gen.ts` e é
 * versionada (ADR-060 D-5).
 *
 * Este arquivo é **exclusivo da PWA**: o bundle do plugin tem a raiz dele em
 * `viewer/src/plugin-routes/__root.tsx`.
 */
export const Route = createRootRoute({
  component: PwaRoot,
  errorComponent: RootErrorComponent,
  notFoundComponent: NotFoundComponent,
})
