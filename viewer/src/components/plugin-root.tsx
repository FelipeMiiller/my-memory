import * as React from "react"
import { Outlet, useNavigate, useRouterState } from "@tanstack/react-router"
import { AppProviders } from "@/components/app-providers"
import { Devtools } from "@/components/devtools"
import { PluginTopBar } from "@/components/plugin-topbar"
import { useViewerStore } from "@/store/viewer-store"

const SettingsDialog = React.lazy(() =>
  import("@/components/settings-dialog").then((m) => ({ default: m.SettingsDialog }))
)

/**
 * Raiz do **plugin Chrome** (ADR-074 §1).
 *
 * Superfície de *captura + chat*: a única rota é `/cortex`. Não há barra de
 * navegação de rotas, não há editor, não há grafo — o Side Panel é estreito
 * (360–420 px) e a densidade é o problema, não a falta de espaço.
 *
 * Esta raiz é **exclusiva do plugin**: o bundle da PWA tem a sua própria
 * (`viewer/src/components/pwa-root.tsx`) e não importa este arquivo.
 */
export function PluginRoot() {
  const navigate = useNavigate()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const { settingsOpen, setSettingsOpen } = useViewerStore()

  // O Side Panel abre `index.html` (ADR-070), e o `chrome-extension://` não
  // tem rota `/`. Sem este desvio, o painel abriria em "rota não encontrada".
  React.useEffect(() => {
    if (pathname === "/" || pathname === "/index.html") {
      void navigate({ to: "/cortex", replace: true })
    }
  }, [pathname, navigate])

  return (
    <AppProviders>
      <div className="flex flex-col h-screen w-full bg-[#0B0D14] text-[#F9FAFB] overflow-hidden">
        <PluginTopBar />

        <main className="flex-1 flex flex-col min-h-0 overflow-hidden">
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
