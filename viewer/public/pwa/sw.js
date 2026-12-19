/*
 * Service worker da PWA do My-Memory (ADR-074 §3, Slice 1).
 *
 * Escopo desta versão: **instalabilidade e shell offline**. O service worker
 * faz precache do shell e serve os assets estáticos com cache-first; as
 * chamadas à API e ao transporte MCP nunca são servidas do cache, porque são
 * dinâmicas por natureza.
 *
 * A leitura offline do vault (notas em cache) é a Slice 3 — ela depende de
 * `GET /api/cortex/notes/content`, que ainda não existe.
 */

const CACHE_NAME = "mymemory-pwa-v1"

/** Shell pré-carregado. O nome do bundle é versionado pelo próprio cache. */
const SHELL = ["/", "/manifest.webmanifest", "/icon.svg"]

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(CACHE_NAME)
      .then((cache) => cache.addAll(SHELL))
      .then(() => self.skipWaiting())
  )
})

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(
          keys.filter((key) => key !== CACHE_NAME).map((key) => caches.delete(key))
        )
      )
      .then(() => self.clients.claim())
  )
})

self.addEventListener("fetch", (event) => {
  const request = event.request
  if (request.method !== "GET") return

  const url = new URL(request.url)
  if (url.origin !== self.location.origin) return

  // Transporte MCP e API do Cérebro: sempre rede. O cache do vault é a
  // Slice 3, com endpoint REST próprio.
  if (
    url.pathname.startsWith("/mcp") ||
    url.pathname.startsWith("/api/") ||
    url.pathname.startsWith("/graph/")
  ) {
    return
  }

  // Navegação: rede primeiro, cache como fallback (o shell abre offline).
  if (request.mode === "navigate") {
    event.respondWith(
      fetch(request).catch(() =>
        caches.match("/").then((cached) => cached || Response.error())
      )
    )
    return
  }

  // Assets estáticos: cache primeiro.
  //
  // O bundle da aplicação tem hash no nome (`/assets/index-<hash>.js`) e
  // **não** está no precache — ele só entra no cache depois de ser buscado
  // com sucesso. Por isso o `fetch` precisa de um `catch`: sem rede e sem
  // entrada no cache (primeiro acesso offline), a promessa rejeitada
  // deixaria a página em branco.
  event.respondWith(
    caches.match(request).then((cached) => {
      if (cached) return cached
      return fetch(request)
        .then((response) => {
          if (response.ok && response.type === "basic") {
            const copy = response.clone()
            void caches.open(CACHE_NAME).then((cache) => cache.put(request, copy))
          }
          return response
        })
        .catch(() =>
          // Offline e sem cache: devolve o shell, para que a SPA renderize.
          caches.match("/").then((shell) => shell || Response.error())
        )
    })
  )
})
