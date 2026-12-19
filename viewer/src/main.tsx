import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { RouterProvider } from "@tanstack/react-router"

import "./index.css"
import { router } from "./router.tsx"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>
)

/**
 * Registra o service worker da **PWA** (ADR-074 §3).
 *
 * Só a PWA registra: o plugin roda em `chrome-extension://`, que não é
 * contexto seguro para service worker, e a extensão não é instalável.
 *
 * O registro é silencioso em falha — o service worker é um *melhoria*, e a
 * aplicação precisa funcionar sem ele.
 */
if ("serviceWorker" in navigator && import.meta.env.PROD) {
  window.addEventListener("load", () => {
    void navigator.serviceWorker.register("/sw.js").catch(() => {
      // Sem service worker a aplicação continua funcionando online.
    })
  })
}
