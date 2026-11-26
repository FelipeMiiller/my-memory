# Guia da Interface Web (Viewer Dashboard)

Este arquivo é um espelho de referência para desenvolvimento e redesign de UI.  
O documento mestre detalhado encontra-se em **[`docs/VIEWER_INTERFACE_GUIDE.md`](../docs/VIEWER_INTERFACE_GUIDE.md)**.

Consulte-o para obter a especificação completa de:
- Rotas (`/`, `/graph`, `/notes`, `/drift`, `/code`)
- Layout global, Sidebar shadcn e Topbar com alternador de repositórios ("Cérebro" vs "Repositório")
- Editor FrankMD-style com Split View, Toolbar e Live Preview com wikilinks
- Modal de Configurações protegido por PIN mestre para GitHub PAT (Obsidian Git)
- Estado no Zustand (`viewer-store`, `auth-store`) e Server State no TanStack Query (`queries.ts`)
- Restrição de componentes: manter em `src/components/ui/` apenas os primitivos usados (`button`, `badge`, `input`, `textarea`, `switch`, `scroll-area`) sem `@base-ui/react` nem arquivos órfãos.
- Orçamento de bundle: soma de `dist/assets/*.js` $\le 160$ kB gzip -9 (`163.840` bytes).
