import * as React from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
  Outlet,
  createRootRoute,
  useRouterState,
} from "@tanstack/react-router"
import type { ErrorComponentProps } from "@tanstack/react-router"
import { BookOpen, FolderGit2, Menu } from "lucide-react"
import { Devtools } from "@/components/devtools"
import { ThemeProvider } from "@/components/theme-provider"
import { ErrorState } from "@/components/ui-kit"
import { AppSidebar } from "@/components/app-sidebar"
import { useViewerStore } from "@/store/viewer-store"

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
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const { activeRepoId, activeScope, toggleSidebar } = useViewerStore()

  const routeTitle = React.useMemo(() => {
    if (pathname === "/") return "Overview"
    if (pathname.startsWith("/graph")) return "Grafo Interativo"
    if (pathname.startsWith("/notes")) return "Notas & Vault"
    if (pathname.startsWith("/drift")) return "Desvio de Memória"
    if (pathname.startsWith("/code")) return "Código (AST)"
    return "Dashboard"
  }, [pathname])

  return (
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <div className="flex min-h-screen bg-background text-foreground">
          {/* Menu Lateral Estilo Shadcn/UI com Lista de Repositórios */}
          <AppSidebar />

          {/* Área Principal de Conteúdo */}
          <div className="flex flex-1 flex-col min-w-0">
            {/* Topbar / Header com Breadcrumbs e Status do Repositório */}
            <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-border bg-background/95 px-4 backdrop-blur">
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  onClick={toggleSidebar}
                  className="rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-accent-foreground md:hidden cursor-pointer"
                  title="Alternar Sidebar"
                >
                  <Menu className="h-5 w-5" />
                </button>
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <span className="font-semibold text-foreground">my-memory</span>
                  <span>/</span>
                  <span className="font-mono text-muted-foreground">{activeRepoId}</span>
                  <span>/</span>
                  <span className="font-medium text-foreground">{routeTitle}</span>
                </div>
              </div>

              <div className="flex items-center gap-2.5">
                <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-secondary/50 px-2.5 py-0.5 text-xs font-medium text-secondary-foreground">
                  {activeScope === "central" ? (
                    <>
                      <BookOpen className="h-3 w-3 text-indigo-500" />
                      <span>Cofre Central (Obsidian)</span>
                    </>
                  ) : (
                    <>
                      <FolderGit2 className="h-3 w-3 text-emerald-500" />
                      <span>Repositório (Código AST)</span>
                    </>
                  )}
                </span>
                <span className="hidden sm:inline-block text-xs text-muted-foreground">
                  Leitura apenas
                </span>
              </div>
            </header>

            {/* Conteúdo Dinâmico da Rota */}
            <main className="flex-1 p-4 md:p-6 max-w-7xl w-full mx-auto space-y-6">
              <Outlet />
            </main>
          </div>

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
        hint="O MCP pode estar fora do ar, ou a resposta não bateu com o que a viewer espera."
      />
      <button
        type="button"
        onClick={() => reset()}
        className="rounded-md border border-border px-3 py-1.5 text-sm hover:bg-accent"
      >
        Tentar de novo
      </button>
    </div>
  )
}

function NotFoundComponent() {
  return (
    <div className="mx-auto max-w-2xl p-6">
      <ErrorState
        title="Rota não encontrada"
        message="Esta URL não corresponde a nenhuma tela da viewer."
      />
    </div>
  )
}
