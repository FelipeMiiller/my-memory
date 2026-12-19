import * as React from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { ThemeProvider } from "@/components/theme-provider"

/**
 * Providers compartilhados pelas duas superfícies (ADR-074 §1).
 *
 * Este é o **único** pedaço de shell comum: as duas superfícies têm raiz,
 * barra de navegação, entry e roteador próprios. O que sobra aqui é o que é
 * literalmente o mesmo em ambas — o tema e o cache de queries.
 */

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
})

/** Provedores de tema e de cache de queries. */
export function AppProviders({ children }: { children: React.ReactNode }) {
  return (
    <ThemeProvider defaultTheme="dark">
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </ThemeProvider>
  )
}
