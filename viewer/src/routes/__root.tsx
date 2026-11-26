import * as React from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
  Outlet,
  createRootRoute,
  useNavigate,
  useRouterState,
} from "@tanstack/react-router"
import type { ErrorComponentProps } from "@tanstack/react-router"
import { CortexTopBar } from "@/components/cortex-topbar"
import { Devtools } from "@/components/devtools"
import { ThemeProvider } from "@/components/theme-provider"
import { ErrorState } from "@/components/ui-kit"
import { useViewerStore } from "@/store/viewer-store"

const SettingsDialog = React.lazy(() =>
  import("@/components/settings-dialog").then((m) => ({ default: m.SettingsDialog }))
)

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
})

export const Route = createRootRoute({
  component: RootComponent,
  errorComponent: RootErrorComponent,
  notFoundComponent: NotFoundComponent,
})

function RootComponent() {
  const navigate = useNavigate()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const { settingsOpen, setSettingsOpen } = useViewerStore()
  const isCortex = pathname.startsWith("/cortex")

  React.useEffect(() => {
    if (
      pathname === "/index.html" ||
      (pathname === "/" &&
        typeof window !== "undefined" &&
        window.location.protocol === "chrome-extension:")
    ) {
      void navigate({ to: "/cortex", replace: true })
    }
  }, [pathname, navigate])

  return (
    <ThemeProvider defaultTheme="dark">
      <QueryClientProvider client={queryClient}>
        <div className="flex flex-col h-screen w-full bg-[#0B0D14] text-[#F9FAFB] overflow-hidden">
          {/* Navegação Horizontal Unificada (Tela 9) em TODAS as rotas */}
          <CortexTopBar />

          {/* Conteúdo Dinâmico da Rota */}
          <main
            className={
              isCortex
                ? "flex-1 flex flex-col min-h-0 overflow-hidden"
                : "flex-1 overflow-auto p-3 md:p-4 max-w-7xl w-full mx-auto space-y-4"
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
      </QueryClientProvider>
    </ThemeProvider>
  )
}

function RootErrorComponent({ error, reset }: ErrorComponentProps) {
  return (
    <div className="mx-auto max-w-2xl space-y-3 p-6">
      <ErrorState
        title="A rota quebrou"
        message={error instanceof Error ? error.message : String(error)}
      />
      <button
        type="button"
        onClick={reset}
        className="rounded-md bg-[#A855F7] px-3 py-1.5 text-xs font-medium text-white hover:bg-[#9333EA]"
      >
        Tentar novamente
      </button>
    </div>
  )
}

function NotFoundComponent() {
  return (
    <div className="mx-auto max-w-xl p-6 text-sm text-[#94A3B8]">
      Rota não encontrada.
    </div>
  )
}
