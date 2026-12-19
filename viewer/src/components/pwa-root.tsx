import * as React from "react"
import { Outlet, useNavigate, useRouterState } from "@tanstack/react-router"
import { AppProviders } from "@/components/app-providers"
import { CortexTopBar } from "@/components/cortex-topbar"
import { Devtools } from "@/components/devtools"
import { useViewerStore } from "@/store/viewer-store"

const SettingsDialog = React.lazy(() =>
  import("@/components/settings-dialog").then((m) => ({ default: m.SettingsDialog }))
)

/**
 * Raiz da **PWA** (ADR-074 §1).
 *
 * Superfície completa: Cortex, Notas, Grafo, Code Graph e Drift. A barra de
 * navegação é a `CortexTopBar` — a que oferece todas as rotas.
 *
 * Esta raiz é **exclusiva da PWA**: o bundle do plugin tem a sua própria
 * (`viewer/src/components/plugin-root.tsx`) e não importa este arquivo.
 */
export function PwaRoot() {
  const navigate = useNavigate()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const { settingsOpen, setSettingsOpen } = useViewerStore()

  // `/index.html` é a URL com que o servidor estático entrega o shell; o
  // roteador não conhece essa rota e precisa cair no Cortex.
  React.useEffect(() => {
    if (pathname === "/index.html") {
      void navigate({ to: "/cortex", replace: true })
    }
  }, [pathname, navigate])

  const isCortex = pathname.startsWith("/cortex")

  return (
    <AppProviders>
      {/* As cores do shell vêm das variáveis do tema: com cores fixas, o
          "tema claro" deixava o canvas escuro sob painéis claros (D8 da
          auditoria black-box). */}
      <div className="flex flex-col h-screen w-full bg-background text-foreground overflow-hidden">
        {/* Navegação Horizontal Unificada (Tela 9) em TODAS as rotas */}
        <CortexTopBar />

        <main
          className={
            isCortex
              ? "flex-1 flex flex-col min-h-0 min-w-0 overflow-hidden"
              : "flex-1 min-w-0 overflow-auto p-3 md:p-4 max-w-7xl w-full mx-auto space-y-4"
          }
        >
          <Outlet />
        </main>

        {/* Modal de Configurações do Cérebro protegido por PIN */}
        {settingsOpen && (
          <React.Suspense fallback={null}>
            <SettingsDialog
              open={settingsOpen}
              onClose={() => setSettingsOpen(false)}
            />
          </React.Suspense>
        )}

        <Devtools />
      </div>
    </AppProviders>
  )
}
