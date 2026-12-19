/**
 * Contrato de superfície da viewer (ADR-074 §1).
 *
 * A mesma base de código (`viewer/src`) produz **dois artefatos**:
 *
 * | Superfície | Bundle | Rotas | Papel |
 * | :--- | :--- | :--- | :--- |
 * | **Plugin (MV3)** | `viewer/dist/` | `/cortex` | Captura de sites + chat |
 * | **PWA** | `viewer/dist-pwa/` | `/`, `/cortex`, `/notes`, `/graph`, `/code`, `/drift` | Editor e ingestão do Cérebro |
 *
 * A superfície é uma decisão **de build**, não de runtime: a flag
 * `VITE_SURFACE` é lida pelo `vite.config.ts`, que escolhe a árvore de rotas,
 * o entry, a pasta de assets estáticos e o diretório de saída. O código da
 * aplicação **não** consulta a flag — cada superfície já sabe o que é, pela
 * raiz e pelo entry com que foi construída.
 */

/** Superfícies possíveis da viewer. */
export type Surface = "plugin" | "pwa"

/**
 * Normaliza o valor bruto da flag para uma superfície válida.
 *
 * Qualquer valor diferente de `"plugin"` resolve para `"pwa"`: a PWA é a
 * superfície completa e é sempre o fallback seguro (um build sem flag não
 * pode perder rotas).
 */
export function resolveSurface(raw: string | undefined): Surface {
  return raw === "plugin" ? "plugin" : "pwa"
}
