import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { RouterProvider } from "@tanstack/react-router"

import "./index.css"
import { router } from "./plugin-router.tsx"

/**
 * Entry do **plugin Chrome** (ADR-074 §1).
 *
 * Diferente da PWA, o plugin não registra service worker: a extensão não é
 * instalável e o `chrome-extension://` não é contexto seguro para SW.
 */
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>
)
