import * as React from "react"
import { createFileRoute } from "@tanstack/react-router"

const CortexAssistant = React.lazy(() =>
  import("@/components/cortex-assistant").then((m) => ({ default: m.CortexAssistant }))
)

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
