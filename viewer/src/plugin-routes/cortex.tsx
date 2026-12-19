import * as React from "react"
import { createFileRoute } from "@tanstack/react-router"

const CortexAssistant = React.lazy(() =>
  import("@/components/cortex-assistant").then((m) => ({ default: m.CortexAssistant }))
)

/**
 * Chat do plugin Chrome (ADR-070, ADR-074 §1).
 *
 * É o **mesmo** componente da PWA — o contrato `/api/cortex/chat` e as
 * ferramentas MCP são idênticos nas duas superfícies. O que muda é o chrome:
 * aqui não há editor, grafo nem Code Graph.
 */
export const Route = createFileRoute("/cortex")({
  component: CortexRoute,
})

function CortexRoute() {
  return (
    <div className="w-full flex-1 flex flex-col min-h-0 bg-[#0B0D14]">
      <React.Suspense
        fallback={
          <div className="flex flex-1 items-center justify-center text-xs text-[#94A3B8]">
            Carregando Cortex...
          </div>
        }
      >
        <CortexAssistant mode="sidepanel" />
      </React.Suspense>
    </div>
  )
}
