import type { ErrorComponentProps } from "@tanstack/react-router"
import { ErrorState } from "@/components/ui-kit"

/**
 * Error boundary e rota não encontrada, compartilhados pelas duas superfícies.
 *
 * São fallbacks de erro — não têm nenhum bearing sobre a navegação, e por
 * isso podem ser o mesmo código nos dois bundles.
 */

/** Error boundary da rota raiz. */
export function RootErrorComponent({ error, reset }: ErrorComponentProps) {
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

/** Rota não encontrada. */
export function NotFoundComponent() {
  return (
    <div className="mx-auto max-w-xl p-6 text-sm text-[#94A3B8]">
      Rota não encontrada.
    </div>
  )
}
